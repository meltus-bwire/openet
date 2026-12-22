package service

import (
	"github.com/meltus-bwire/openet/internal/project/internal/domain"

	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	brandapi "github.com/meltus-bwire/openet/internal/brand/api"
	dialogueapi "github.com/meltus-bwire/openet/internal/dialogue/api"
	extensionapi "github.com/meltus-bwire/openet/internal/extension/api"
	reviewapi "github.com/meltus-bwire/openet/internal/review/api"
	runnerapi "github.com/meltus-bwire/openet/internal/runner/api"
	"github.com/meltus-bwire/openet/internal/shared"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
)

type job struct {
	Key    string             `json:"-"`
	Cancel context.CancelFunc `json:"-"`
}

type Env struct {
	Extensions extensionapi.Registry
	Dialogue   *dialogueapi.Model
	Runner     *runnerapi.Runner
	Schedule   func(*Project)
}

type Project struct {
	Env            *Env `json:"-"`
	Talk           *domain.Conversation
	label          string
	unsaved        bool
	Space          *workspace            `json:"-"`
	Slug           string                `json:"-"`
	Syncing        bool                  `json:"-"`
	BrandID        string                `json:"-"`
	RosterID       string                `json:"-"`
	Office         brandapi.OfficeBrand  `json:"-"`
	OfficeStack    stackapi.OfficeStack  `json:"-"`
	OfficeSettings domain.OfficeSettings `json:"-"`
	Mu             *sync.Mutex           `json:"-"`
	Workers        sync.WaitGroup        `json:"-"`
	domain.State
	Jobs                 int    `json:"-"`
	Folder, Root, Branch string `json:"-"`
	Simulated, Closing   bool   `json:"-"`
	Failure              error  `json:"-"`
	lock                 *os.File
	Active               map[int]job   `json:"-"`
	Changed              chan struct{} `json:"-"`
	Version              string        `json:"-"`
}

func newProject(env *Env, jobs int) *Project {
	if env == nil {
		env = &Env{}
	}
	if env.Runner == nil {
		env.Runner = &runnerapi.Runner{Extensions: env.Extensions}
	}
	project := &Project{Env: env, Mu: &sync.Mutex{}, BrandID: shared.Nonce(), RosterID: shared.Nonce(), State: domain.State{Format: stateFormat, Agents: []agentapi.Agent{}, Tasks: []*domain.Task{}, Events: []*domain.Message{}, Messages: []*domain.Message{}, Former: map[int]string{}}, Jobs: jobs, Active: map[int]job{}, Version: shared.Nonce(), Changed: make(chan struct{})}
	return project
}

// Agent finds an agent on the project roster.
// @param id the agent ID
// @returns a pointer to the roster entry, or nil when no agent has that ID.
func (project *Project) Agent(id int) *agentapi.Agent {
	for index := range project.Agents {
		if project.Agents[index].ID == id {
			return &project.Agents[index]
		}
	}
	return nil
}

// Task finds a task in the project.
// @param id the task ID
// @returns the task, or nil when no task has that ID.
func (project *Project) Task(id string) *domain.Task {
	for _, task := range project.Tasks {
		if task.ID == id {
			return task
		}
	}
	return nil
}

// Message finds a chat message in the project.
// @param id the message ID
// @returns the message, or nil when no message has that ID.
func (project *Project) Message(id string) *domain.Message {
	for _, message := range project.Messages {
		if message.ID == id {
			return message
		}
	}
	return nil
}

// Event appends an entry to the project activity log and drops the oldest entries past
// the limit.
// @param agentID the agent the event is about, or zero for the project itself
// @param text the event text
func (project *Project) Event(agentID int, text string) {
	project.Events = append(project.Events, &domain.Message{Agent: agentID, Body: text, Time: shared.Now()})
	if len(project.Events) > maximumEventsLength {
		project.Events = project.Events[len(project.Events)-maximumEvents:]
	}
}

// Say appends a chat message to the project.
// @param agentID the agent speaking, or zero for the user
// @param text the message body
// @returns the new message.
func (project *Project) Say(agentID int, text string) *domain.Message {
	message := &domain.Message{ID: shared.Nonce(), Agent: agentID, Body: text, Time: shared.Now()}
	project.Messages = append(project.Messages, message)
	return message
}

// Notify wakes every listener of every project in the workspace and gives each project a
// new version.
func (project *Project) Notify() {
	for _, otherProject := range project.All() {
		close(otherProject.Changed)
		otherProject.Changed = make(chan struct{})
		otherProject.Version = shared.Nonce()
	}
}

// Save notifies listeners and writes the project state to its state file, recording a
// failure that stops dispatch when the write fails.
// @returns an error when the state cannot be encoded or written.
func (project *Project) Save() error {
	project.Notify()
	if project.Simulated {
		return nil
	}
	data, err := json.Marshal(project.State)
	if err == nil {
		err = shared.SaveFile(project.Folder, stateFile, data)
	}
	if err != nil {
		project.Failure = fmt.Errorf("save failed, dispatch stopped: %w", err)
		log.Print(project.Failure)
		return project.Failure
	}
	return nil
}

func legacy(path string) ([]byte, error) {
	script := "import sqlite3,sys,pathlib;db=sqlite3.connect(pathlib.Path(sys.argv[1]).as_uri()+'?mode=ro',uri=True);sys.stdout.buffer.write(db.execute('select data from state where id=1').fetchone()[0].encode())"
	for _, name := range []string{toolPython3, toolPython, toolPy} {
		if exe, err := exec.LookPath(name); err == nil {
			if data, failure := exec.Command(exe, flagI, flagS, flagC, script, path).Output(); failure == nil {
				return data, nil
			}
		}
	}
	return nil, fmt.Errorf("close v0.1 and make Python 3 available for the one-time import of %s", path)
}

// OpenProject loads or creates the saved state of a repository and takes its exclusive
// lock.
// @param env carries the shared services
// @param repo a path inside the repository
// @param base the state directory
// @param jobs the concurrent job limit
// @returns the project, and an error when the repository, lock or saved state is invalid.
func OpenProject(env *Env, repo, base string, jobs int) (*Project, error) {
	root, err := shared.Git(repo, argumentRevParse, flagShowToplevel)
	if err != nil {
		return nil, err
	}
	root, err = filepath.EvalSymlinks(filepath.FromSlash(root))
	if err != nil {
		return nil, err
	}
	branch, err := shared.Git(root, argumentRevParse, flagAbbrevRef, argumentHEAD)
	if err != nil {
		return nil, errors.New("repository needs a first commit")
	}
	abs, err := filepath.Abs(base)
	if err != nil {
		return nil, err
	}
	if resolved, failure := filepath.EvalSymlinks(abs); failure == nil {
		abs = resolved
	}
	folder := filepath.Join(abs, fmt.Sprintf("%x", sha256.Sum256([]byte(root)))[:projectKeyLength])
	if rel, problem := filepath.Rel(root, folder); problem == nil && filepath.IsLocal(rel) {
		return nil, errors.New("use a state directory outside the repository")
	}
	if err = os.MkdirAll(folder, privateDirectoryMode); err != nil {
		return nil, err
	}
	if resolved, failure := filepath.EvalSymlinks(folder); failure == nil {
		folder = resolved
	}
	lock, err := shared.ProjectLock(filepath.Join(folder, fileActiveLock))
	if err != nil {
		return nil, fmt.Errorf("cannot lock project, check for another Openet window: %w", err)
	}
	project := newProject(env, jobs)
	project.Root = root
	project.Folder = folder
	project.Branch = branch
	project.lock = lock
	ok := false
	defer func() {
		if !ok {
			lock.Close()
		}
	}()
	if project.Office, err = brandapi.LoadOffice(filepath.Dir(project.Folder)); err != nil {
		return nil, fmt.Errorf("load office branding: %w", err)
	}
	if project.OfficeStack, err = stackapi.LoadOffice(filepath.Dir(project.Folder)); err != nil {
		return nil, fmt.Errorf("load office stack: %w", err)
	}
	if project.OfficeSettings, err = loadOfficeSettings(filepath.Dir(project.Folder)); err != nil {
		return nil, fmt.Errorf("load office settings: %w", err)
	}
	data, err := os.ReadFile(filepath.Join(folder, fileStateJson))
	upgrade := false
	if os.IsNotExist(err) {
		path := filepath.Join(folder, fileProjectDb)
		if _, fault := os.Stat(path); fault == nil {
			data, err = legacy(path)
			upgrade = true
		} else if os.IsNotExist(fault) {
			err = nil
		} else {
			err = fault
		}
	}
	if err != nil {
		return nil, err
	}
	project.unsaved = data == nil
	if project.unsaved && project.OfficeSettings.Workflow != nil {
		project.Workflow = *project.OfficeSettings.Workflow
	}
	if data != nil {
		if err = json.Unmarshal(data, &project.State); err != nil {
			return nil, fmt.Errorf("invalid project file, original left intact: %w", err)
		}
		if err = project.Brand.Validate(); err != nil {
			return nil, err
		}
		if project.Format != expectedFormat {
			return nil, errors.New("unsupported state version")
		}
		occupied := make(map[int]bool, len(project.Agents))
		for _, agent := range project.Agents {
			if agent.Desk != 0 {
				if occupied[agent.Desk] {
					return nil, fmt.Errorf("duplicate saved desk %d", agent.Desk)
				}
				occupied[agent.Desk] = true
			}
		}
		free := 1
		for index, otherAgent := range project.Agents {
			if upgrade {
				otherAgent.SetAppearance()
				otherAgent.Timeout = upgradedTimeoutMinutes
				otherAgent.Access = agentapi.AccessEdit
			}
			if otherAgent.Desk == 0 {
				for occupied[free] {
					free++
				}
				otherAgent.Desk = free
				free++
			}
			if err := otherAgent.Prepare(); err != nil {
				return nil, fmt.Errorf("invalid saved agent %d: %w", otherAgent.ID, err)
			}
			project.Agents[index] = otherAgent
		}
		for _, binding := range project.Stack {
			if err := project.checkBinding(binding); err != nil || !shared.KeyPattern.MatchString(binding.ID) {
				return nil, fmt.Errorf("invalid stack settings for %s", binding.Name)
			}
		}
		for _, task := range project.Tasks {
			if task.Report != nil && task.Report.Status == reviewapi.ReportRunning {
				task.Report = &reviewapi.Report{Status: reviewapi.ReportIncomplete, Message: "Review interrupted at shutdown."}
			}
			if task.State == domain.StateRunning {
				task.State = domain.StateFailed
				task.Result = "Interrupted at shutdown. Inspect the worktree before retrying."
			}
			if task.State != domain.StateQueued {
				project.Archive(task)
			}
			if task.State == domain.StateQueued {
				project.Paused = true
			}
		}
		for _, message := range project.Messages {
			if message.Pending {
				message.Pending = false
				message.Body = "Interrupted. Send again to retry."
			}
		}
	}
	for _, handoff := range project.Handoffs {
		switch handoff.Status {
		case domain.HandoffLead, domain.HandoffRelaying, domain.HandoffPlanning, domain.HandoffSent:
			handoff.Status = domain.HandoffError
			handoff.Reply = "Interrupted. Retry when both projects are open."
		}
	}
	if err = project.Save(); err != nil {
		return nil, err
	}
	ok = true
	return project, nil
}

// Close cancels running jobs and reviews, waits for them to end and releases the project
// lock.
func (project *Project) Close() {
	project.Mu.Lock()
	project.Closing = true
	for _, task := range project.Tasks {
		if task.StopReview != nil {
			task.StopReview()
		}
	}
	for _, job := range project.Active {
		job.Cancel()
	}
	project.Notify()
	project.Mu.Unlock()
	project.Workers.Wait()
	if project.lock != nil {
		project.lock.Close()
	}
}

type runDetail struct {
	Log    []string
	Diff   string
	Result string
}

var taskID = regexp.MustCompile(`^BC-[0-9]+$`)

// Archive moves a task's log, diff and result out of the project state into a run file in
// the project folder.
// @param task the task to archive
func (project *Project) Archive(task *domain.Task) {
	if project.Simulated || task.Stored || !taskID.MatchString(task.ID) {
		return
	}
	data, err := json.Marshal(runDetail{task.Log, task.Diff, task.Result})
	if err != nil {
		return
	}
	root := filepath.Join(project.Folder, folderRuns)
	if os.MkdirAll(root, privateDirectoryMode) != nil || shared.SaveFile(root, task.ID+".json", data) != nil {
		return
	}
	task.Log = nil
	task.Diff = ""
	task.Result = ""
	task.Stored = true
}

// Details copies a task with its log, diff and result restored from its run file when
// they were archived.
// @param task the task to read
// @returns the task copy, whose result explains that run details are unavailable when the
// run file cannot be read.
func (project *Project) Details(task *domain.Task) domain.Task {
	out := *task
	if !task.Stored || !taskID.MatchString(task.ID) {
		return out
	}
	data, err := os.ReadFile(filepath.Join(project.Folder, folderRuns, task.ID+".json"))
	var currentRunDetail runDetail
	if err != nil || json.Unmarshal(data, &currentRunDetail) != nil {
		out.Result = "Run details unavailable. Check the task worktree and local history."
		return out
	}
	out.Log = currentRunDetail.Log
	out.Diff = currentRunDetail.Diff
	out.Result = currentRunDetail.Result
	return out
}

// ExtensionKinds lists the installed extensions by kind.
// @returns a map from extension ID to kind, empty for a simulated project.
func (project *Project) ExtensionKinds() map[string]string {
	if project.Simulated {
		return map[string]string{}
	}
	return project.Env.Extensions.Kinds()
}

// Schedule runs the scheduling hook set in the project environment, when there is one.
func (project *Project) Schedule() {
	if project.Env.Schedule != nil {
		project.Env.Schedule(project)
	}
}
