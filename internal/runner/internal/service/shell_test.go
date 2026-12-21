package service

import (
	"context"
	"strings"
	"testing"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
)

func TestOpenShellUsesTheHostWithoutIsolation(test *testing.T) {
	folder := test.TempDir()
	shell, err := OpenShell(context.Background(), agentapi.Agent{ID: 1}, folder)
	if err != nil {
		test.Fatal(err)
	}
	if shell.Program != HostShell(folder).Program || shell.Folder != folder || shell.SharedWithRuns || shell.Release != nil {
		test.Fatalf("unexpected host shell %+v", shell)
	}
}

func TestSandboxShellNeedsADedicatedMachine(test *testing.T) {
	agent := agentapi.Agent{ID: 1, Access: agentapi.AccessEdit, DeskRoot: test.TempDir(), Sandbox: agentapi.Sandbox{Mode: "sbx"}}
	if _, err := sbxShell(context.Background(), agent, ""); err == nil || !strings.Contains(err.Error(), "dedicated machine") {
		test.Fatalf("a sandbox that exists only during a run should be refused, got %v", err)
	}
	agent.Sandbox.Reuse = true
	agent.Sandbox.Machine = strings.Repeat("ab", 16)
	if _, err := sbxShell(context.Background(), agent, ""); err == nil || !strings.Contains(err.Error(), "first edit task") {
		test.Fatalf("a machine that was never created should be refused, got %v", err)
	}
}
