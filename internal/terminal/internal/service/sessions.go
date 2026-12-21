package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	runnerapi "github.com/meltus-bwire/openet/internal/runner/api"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/terminal/internal/infrastructure"
)

type Request struct {
	Key   string
	Title string
	Shell runnerapi.Shell
	Idle  func() bool
}

type Session struct {
	ID      string
	Title   string
	request Request
	console infrastructure.Console
	mutex   sync.Mutex
	output  []byte
	dropped int64
	changed chan struct{}
	closed  bool
	done    chan struct{}
}

type Registry struct {
	mutex    sync.Mutex
	sessions map[string]*Session
}

func clamp(value, minimum, maximum int) int {
	return min(max(value, minimum), maximum)
}

func (session *Session) pump() {
	buffer := make([]byte, readBufferBytes)
	for {
		count, err := session.console.Read(buffer)
		session.mutex.Lock()
		if count > 0 {
			session.output = append(session.output, buffer[:count]...)
			if excess := len(session.output) - retainedBytes; excess > 0 {
				session.output = append([]byte{}, session.output[excess:]...)
				session.dropped += int64(excess)
			}
		}
		if err != nil {
			session.closed = true
		}
		close(session.changed)
		session.changed = make(chan struct{})
		session.mutex.Unlock()
		if err != nil {
			break
		}
	}
	_ = session.console.Close()
	release := session.request.Shell.Release
	if release != nil && (!session.request.Shell.SharedWithRuns || session.request.Idle == nil || session.request.Idle()) {
		release()
	}
	close(session.done)
}

// Read copies the output produced after a position.
// @param offset the count of output bytes the reader already has, or a negative value to
// begin at the oldest output still retained
// @returns the new output, the position after it, whether the shell has ended, and a channel
// that closes when more output or the end arrives.
func (session *Session) Read(offset int64) ([]byte, int64, bool, <-chan struct{}) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	offset = min(max(offset, session.dropped), session.dropped+int64(len(session.output)))
	data := append([]byte{}, session.output[offset-session.dropped:]...)
	return data, offset + int64(len(data)), session.closed, session.changed
}

// Write sends keystrokes to the shell.
// @param data the bytes typed
// @returns an error when the shell has ended.
func (session *Session) Write(data []byte) error {
	_, err := session.console.Write(data)
	return err
}

// Resize changes the terminal size, kept within the supported range.
// @param columns the width in characters
// @param rows the height in characters
// @returns an error when the shell has ended.
func (session *Session) Resize(columns, rows int) error {
	return session.console.Resize(clamp(columns, minimumColumns, maximumColumns), clamp(rows, minimumRows, maximumRows))
}

// Close ends the shell and waits a bounded time for its sandbox to be released.
func (session *Session) Close() {
	_ = session.console.Close()
	select {
	case <-session.done:
	case <-time.After(releaseWaitSeconds * time.Second):
	}
}

// NewRegistry creates an empty set of shell sessions.
// @returns the registry.
func NewRegistry() *Registry {
	return &Registry{sessions: map[string]*Session{}}
}

// Open returns the running shell for a request key, or starts one.
// @param request the shell to run and the key that identifies it
// @param columns the terminal width in characters
// @param rows the terminal height in characters
// @param fresh true to end a running shell with the same key and start a new one
// @returns the session, or an error when the shell cannot start.
func (registry *Registry) Open(request Request, columns, rows int, fresh bool) (*Session, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	for id, session := range registry.sessions {
		if session.request.Key != request.Key {
			continue
		}
		session.mutex.Lock()
		ended := session.closed
		session.mutex.Unlock()
		if !ended && !fresh {
			return session, nil
		}
		session.Close()
		delete(registry.sessions, id)
	}
	shell := request.Shell
	console, err := infrastructure.Start(shell.Program, shell.Arguments, shell.Folder, append(os.Environ(), terminalVariable, colorVariable), clamp(columns, minimumColumns, maximumColumns), clamp(rows, minimumRows, maximumRows))
	if err != nil {
		if shell.Release != nil && !shell.SharedWithRuns {
			shell.Release()
		}
		return nil, err
	}
	session := &Session{ID: shared.Nonce(), Title: request.Title, request: request, console: console, changed: make(chan struct{}), done: make(chan struct{})}
	registry.sessions[session.ID] = session
	go session.pump()
	return session, nil
}

// Find looks a session up.
// @param id the session ID
// @returns the session, or nil when no session has that ID.
func (registry *Registry) Find(id string) *Session {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	return registry.sessions[id]
}

// End closes one session and forgets it.
// @param id the session ID
// @returns false when no session has that ID.
func (registry *Registry) End(id string) bool {
	registry.mutex.Lock()
	session := registry.sessions[id]
	delete(registry.sessions, id)
	registry.mutex.Unlock()
	if session == nil {
		return false
	}
	session.Close()
	return true
}

// Shutdown closes every session.
func (registry *Registry) Shutdown() {
	registry.mutex.Lock()
	sessions := registry.sessions
	registry.sessions = map[string]*Session{}
	registry.mutex.Unlock()
	var group sync.WaitGroup
	for _, session := range sessions {
		group.Add(1)
		go func() {
			defer group.Done()
			session.Close()
		}()
	}
	group.Wait()
}

func agentFolder(project *projectapi.Project, id int) string {
	for index := len(project.Tasks) - 1; index >= 0; index-- {
		task := project.Tasks[index]
		if task.Agent != id || task.Folder == "" {
			continue
		}
		if stat, err := os.Stat(task.Folder); err == nil && stat.IsDir() {
			return task.Folder
		}
	}
	return project.Root
}

// AgentShell describes the shell that runs where an agent runs.
// @param ctx bounds the checks made on the agent's environment
// @param project the agent's project
// @param id the agent ID
// @returns the request for a shell in the agent's sandbox, or in its newest task worktree on
// the host when it has no isolation, and an error when the agent or sandbox is missing.
func AgentShell(ctx context.Context, project *projectapi.Project, id int) (Request, error) {
	if project.Simulated {
		return Request{}, errors.New("shells need a local project")
	}
	project.Mu.Lock()
	agent := project.Agent(id)
	if agent == nil {
		project.Mu.Unlock()
		return Request{}, errors.New("choose an existing agent")
	}
	equipped := project.Equipped(*agent)
	folder := agentFolder(project, id)
	project.Mu.Unlock()
	shell, err := runnerapi.OpenShell(ctx, equipped, folder)
	if err != nil {
		return Request{}, err
	}
	idle := func() bool {
		project.Mu.Lock()
		defer project.Mu.Unlock()
		return project.Active[id].Key == ""
	}
	return Request{Key: project.Slug + ":" + strconv.Itoa(id), Title: equipped.Name, Shell: shell, Idle: idle}, nil
}

// HostShell describes the user's own shell on this machine.
// @param project the project whose repository is the default folder
// @param folder the directory to start in, where an empty value means the repository and a
// leading tilde means the home directory
// @returns the request, or an error when the folder is not an existing absolute directory.
func HostShell(project *projectapi.Project, folder string) (Request, error) {
	if project.Simulated {
		return Request{}, errors.New("shells need a local project")
	}
	folder = strings.TrimSpace(folder)
	if folder == "" {
		folder = project.Root
	}
	if rest, found := strings.CutPrefix(folder, homePrefix); found {
		home, err := os.UserHomeDir()
		if err != nil {
			return Request{}, err
		}
		folder = filepath.Join(home, rest)
	}
	stat, err := os.Stat(folder)
	if err != nil || !stat.IsDir() || !filepath.IsAbs(folder) {
		return Request{}, errors.New("enter the full path of an existing folder")
	}
	return Request{Key: hostKey, Title: hostTitle, Shell: runnerapi.HostShell(folder)}, nil
}
