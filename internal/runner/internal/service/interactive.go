package service

import (
	"context"
	"errors"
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

func readSignal(agent agentapi.Agent, workspace string) (string, bool) {
	path := filepath.Join(workspace, signalFile)
	data, err := os.ReadFile(path)
	if err != nil {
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
	written := []string{taskFile, signalFile}
	defer func() {
		for _, name := range written {
			_ = os.Remove(filepath.Join(workspace, name))
		}
	}()
	if err := os.WriteFile(filepath.Join(workspace, taskFile), []byte(prompt), privateFileMode); err != nil {
		return "", err
	}
	for name, content := range files {
		written = append(written, name)
		if err := os.WriteFile(filepath.Join(workspace, name), content, privateFileMode); err != nil {
			return "", err
		}
	}
	hosted, err := runner.Sessions.Host(LiveKey(agent), agent.Name, Shell{Program: program, Arguments: arguments, Folder: folder})
	if err != nil {
		return "", err
	}
	defer hosted.Close()
	log("Interactive run · open Live terminal in the agent's details to watch or type")
	ticker := time.NewTicker(signalPollMilliseconds * time.Millisecond)
	defer ticker.Stop()
	answer := ""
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
			if !hosted.Typed() {
				waiting = false
			} else {
				log("The agent finished a turn · press Finish task when you are done")
			}
		}
	}
	if strings.TrimSpace(answer) == "" {
		return "", errors.New("the interactive session ended before the agent finished a turn")
	}
	return shared.Limit(answer, maximumInteractiveAnswerBytes), nil
}
