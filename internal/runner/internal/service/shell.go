package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

type Shell struct {
	Program        string
	Arguments      []string
	Folder         string
	SharedWithRuns bool
	Release        func()
}

var shells = map[string]func(context.Context, agentapi.Agent, string) (Shell, error){
	"sbx":    sbxShell,
	"docker": dockerShell,
}

// HostShell describes the user's own interactive shell on this machine.
// @param folder the directory the shell starts in
// @returns PowerShell on Windows, otherwise the login shell named by SHELL or /bin/sh.
func HostShell(folder string) Shell {
	if runtime.GOOS == goosWindows {
		return Shell{Program: windowsShell, Arguments: []string{flagNoLogo}, Folder: folder}
	}
	program := os.Getenv(variableShell)
	if program == "" {
		program = fallbackShell
	}
	return Shell{Program: program, Arguments: []string{flagLogin}, Folder: folder}
}

// OpenShell describes the interactive shell that runs where an agent runs.
// @param ctx bounds the checks made on the environment before the shell starts
// @param agent the equipped agent
// @param folder the agent's working folder on the host
// @returns a host shell for an environment without isolation, otherwise a shell inside the
// agent's sandbox, or an error when the environment has no shell, is not installed or has
// no sandbox to enter.
func OpenShell(ctx context.Context, agent agentapi.Agent, folder string) (Shell, error) {
	definition := environmentOf(agent)
	if !definition.Isolated {
		return HostShell(folder), nil
	}
	open, supported := shells[definition.ID]
	if !supported {
		return Shell{}, fmt.Errorf("no shell is registered for the %s environment", definition.ID)
	}
	if !shared.Installed(definition.Executable) {
		return Shell{}, fmt.Errorf("install %s to open a shell in this agent's sandbox", definition.Executable)
	}
	return open(ctx, agent, folder)
}

func sbxShell(_ context.Context, agent agentapi.Agent, _ string) (Shell, error) {
	name := agent.DeskName()
	if name == "" || agent.DeskRoot == "" {
		return Shell{}, errors.New("this agent's sandbox exists only while a run is in progress. Turn on the dedicated machine in the agent profile to keep a sandbox you can open a shell in")
	}
	base := filepath.Join(agent.DeskRoot, name)
	if _, err := os.Stat(base); err != nil {
		return Shell{}, errors.New("the dedicated machine is created by the agent's first edit task. Run one task, then open the shell")
	}
	release := func() {
		ctx, cancel := context.WithTimeout(context.Background(), laterTimeoutSeconds*time.Second)
		defer cancel()
		_, _ = shared.CLIAt(ctx, base, toolSbx, flagNoInput, argumentStop, name)
	}
	return Shell{
		Program:        toolSbx,
		Arguments:      []string{argumentExec, flagI, flagT, name, sandboxShell, flagCommand, sandboxShellScript},
		Folder:         base,
		SharedWithRuns: true,
		Release:        release,
	}, nil
}

func dockerShell(ctx context.Context, agent agentapi.Agent, folder string) (Shell, error) {
	host, err := inspectDocker(ctx, folder, runnerImage, agent.Sandbox)
	if err != nil {
		return Shell{}, err
	}
	if strings.ContainsAny(folder, ",\r\n\"") {
		return Shell{}, errors.New("unsupported Docker mount path")
	}
	name := shellNamePrefix + strconv.Itoa(agent.ID) + "-" + shared.Nonce()[:sandboxNameIDLength]
	mount := "type=bind,src=" + folder + ",dst=/project"
	if agent.Access != agentapi.AccessEdit {
		mount += ",readonly"
	}
	flags := append([]string{argumentRun, flagI, flagT, flagRm, flagName, name}, dockerHardening...)
	if host.PidsLimit {
		flags = append(flags, flagPidsLimit, argument256)
	}
	flags = append(flags, agent.Sandbox.Limits()...)
	flags = append(flags, flagNetwork, netNone, flagMount, mount, flagUser, host.user(), flagWorkdir, "/project", flagTmpfs, "/tmp:rw,nosuid,nodev,size=256m,mode=1777", flagE, argumentHOMETmp, flagEntrypoint, sandboxShell, runnerImage, flagCommand, sandboxShellScript)
	release := func() {
		removal, cancel := context.WithTimeout(context.Background(), laterTimeoutSeconds*time.Second)
		defer cancel()
		_, _ = shared.CLIAt(removal, folder, toolDocker, argumentRm, flagForce, name)
	}
	return Shell{Program: toolDocker, Arguments: flags, Folder: folder, Release: release}, nil
}
