package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	providerapi "github.com/meltus-bwire/openet/internal/provider/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

type Hosted interface {
	Typed() bool
	Quiet(span time.Duration) bool
	Ended() <-chan struct{}
	Finished() <-chan struct{}
	Close()
}

type SessionHost interface {
	Host(key, title string, shell Shell) (Hosted, error)
}

// LiveKey names the terminal session that carries an agent's interactive run.
// @param agent the equipped agent
// @returns the session key, unique to the agent within its project.
func LiveKey(agent agentapi.Agent) string {
	return agent.Project + ":" + strconv.Itoa(agent.ID) + liveKeySuffix
}

func (runner *Runner) attended(agent agentapi.Agent, write bool) bool {
	definition, _ := providerapi.Lookup(agent.Provider)
	return runner.Sessions != nil && agent.Interactive && write && !agent.Conversation && definition.SupportsInteractive()
}

func interactiveLaunch(agent agentapi.Agent, isolated bool) providerapi.Launch {
	definition, _ := providerapi.Lookup(agent.Provider)
	permission, allowed := definition.CheckPermission(agent.ExecutionMode(), true, agent.Sandbox.Permissions)
	if !allowed {
		permission = ""
	}
	run := providerapi.Run{Write: true, EditAccess: true, Isolated: isolated, Effort: agent.Effort, Model: agent.Model, Permission: permission}
	return definition.Interactive(run, providerapi.Session{TaskFile: taskFile, SignalFile: signalFile, SettingsFile: settingsFile})
}

func createControlFile(workspace, name string, content []byte) error {
	file, err := os.OpenFile(filepath.Join(workspace, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, privateFileMode)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("the task folder already has %s, a name an interactive run keeps for itself. Remove or rename it, or switch Interactive runs off", name)
	}
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Close())
}

func readRegularFile(path string) ([]byte, bool) {
	listed, err := os.Lstat(path)
	if err != nil || !listed.Mode().IsRegular() {
		return nil, false
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(listed, opened) {
		return nil, false
	}
	data := make([]byte, maximumSignalBytes+1)
	count, _ := io.ReadFull(file, data)
	if count > maximumSignalBytes {
		return nil, false
	}
	return data[:count], true
}

func readSignal(agent agentapi.Agent, workspace string) (string, bool) {
	path := filepath.Join(workspace, signalFile)
	data, regular := readRegularFile(path)
	if !regular {
		return "", false
	}
	definition, _ := providerapi.Lookup(agent.Provider)
	message, complete := definition.LastMessage(data)
	if !complete {
		return "", false
	}
	_ = os.Remove(path)
	return message, true
}

func (runner *Runner) attend(ctx context.Context, agent agentapi.Agent, program string, arguments []string, folder, workspace, prompt string, files map[string][]byte, log func(string)) (string, error) {
	extension := strings.ToLower(filepath.Ext(program))
	if extension == shimCommand || extension == shimBatch {
		return "", errors.New("interactive runs need the provider's native executable, not a .cmd shim. Install the native build or switch Interactive runs off")
	}
	if _, err := os.Lstat(filepath.Join(workspace, signalFile)); err == nil {
		return "", fmt.Errorf("the task folder already has %s, a name an interactive run keeps for itself. Remove or rename it, or switch Interactive runs off", signalFile)
	}
	var created []string
	defer func() {
		for _, name := range created {
			_ = os.Remove(filepath.Join(workspace, name))
		}
	}()
	contents := map[string][]byte{taskFile: []byte(prompt)}
	for name, content := range files {
		contents[name] = content
	}
	for name, content := range contents {
		if err := createControlFile(workspace, name, content); err != nil {
			return "", err
		}
		created = append(created, name)
	}
	created = append(created, signalFile)
	hosted, err := runner.Sessions.Host(LiveKey(agent), agent.Name, Shell{Program: program, Arguments: arguments, Folder: folder})
	if err != nil {
		return "", err
	}
	defer hosted.Close()
	log("Interactive run · open the agent's Terminal to watch or type")
	ticker := time.NewTicker(signalPollMilliseconds * time.Millisecond)
	defer ticker.Stop()
	answer := ""
	signalled := false
	for waiting := true; waiting; {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-hosted.Ended():
			waiting = false
		case <-hosted.Finished():
			waiting = false
		case <-ticker.C:
		}
		if message, complete := readSignal(agent, workspace); complete {
			answer = message
			signalled = true
			if hosted.Typed() {
				log("The agent finished a turn · press Finish task when you are done")
			}
		}
		if signalled && !hosted.Typed() && hosted.Quiet(settleSeconds*time.Second) {
			waiting = false
		}
	}
	if strings.TrimSpace(answer) == "" {
		return "", errors.New("the interactive session ended before the agent finished a turn")
	}
	return shared.Limit(answer, maximumInteractiveAnswerBytes), nil
}
