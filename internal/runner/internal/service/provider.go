package service

import (
	"context"
	"errors"
	"fmt"
	"os/exec"

	providerapi "github.com/meltus-bwire/openet/internal/provider/api"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	extensionapi "github.com/meltus-bwire/openet/internal/extension/api"
	"github.com/meltus-bwire/openet/internal/runner/internal/infrastructure"
)

const permissionLogLabel = " · SBX permissions · "

func args(agent agentapi.Agent, write, isolated bool) []string {
	definition, _ := providerapi.Lookup(agent.Provider)
	edit := agent.Access == agentapi.AccessEdit
	permission, allowed := definition.CheckPermission(agent.ExecutionMode(), edit, agent.Sandbox.Permissions)
	if !allowed {
		permission = ""
	}
	return definition.Arguments(providerapi.Run{
		Write:        write,
		EditAccess:   edit,
		Conversation: agent.Conversation,
		Isolated:     isolated,
		Effort:       agent.Effort,
		Model:        agent.Model,
		Permission:   permission,
	})
}

func logPermission(agent agentapi.Agent, log func(string)) {
	if agent.Sandbox.Permissions == "" {
		return
	}
	definition, _ := providerapi.Lookup(agent.Provider)
	log(definition.Label + permissionLogLabel + agent.Sandbox.Permissions)
}

type Runner struct {
	Extensions extensionapi.Registry
	Secrets    map[string]string
	Sessions   SessionHost
}

// Run executes one prompt as an agent through its configured provider, adapter or
// sandbox.
// @param ctx bounds the run
// @param agent the profile
// @param dir the working directory
// @param prompt the input
// @param write true for an edit run
// @param log receives progress lines
// @returns the final answer, and an error when the profile is invalid, the runtime is
// missing or the run fails.
func (runner *Runner) Run(ctx context.Context, agent agentapi.Agent, dir, prompt string, write bool, log func(string)) (string, error) {
	if err := agent.Prepare(); err != nil {
		return "", err
	}
	if write && agent.Access != agentapi.AccessEdit {
		return "", errors.New("cannot run an edit task with a read-only agent")
	}
	if extensionapi.IDPattern.MatchString(agent.Provider) || extensionapi.IDPattern.MatchString(agent.Sandbox.Mode) {
		return runner.extension(ctx, agent, dir, prompt, write, log)
	}
	if agent.Sandbox.Isolated() {
		return runner.sandbox(ctx, agent, dir, prompt, write, log)
	}
	definition, _ := providerapi.Lookup(agent.Provider)
	path, err := exec.LookPath(definition.Executable)
	if err != nil {
		return "", fmt.Errorf("install %s and sign in, or change the provider", definition.Executable)
	}
	log("Starting " + agent.Provider + " · " + agent.Role)
	if runner.attended(agent, write) {
		launch := interactiveLaunch(agent, false)
		return runner.attend(ctx, agent, path, launch.Arguments, dir, dir, prompt, launch.Files, log)
	}
	return infrastructure.RunStream(ctx, path, args(agent, write, false), dir, prompt, log)
}
