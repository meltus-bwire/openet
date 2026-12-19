package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
)

func worker() agentapi.Agent {
	agent := agentapi.Agent{Name: "Taylor", Role: "Developer", Provider: "codex", Access: "edit", Timeout: 5, Desk: 2, Avatar: 1}
	agent.SetAppearance()
	return agent
}

func TestChatArgumentsAreReadOnly(test *testing.T) {
	if !strings.Contains(strings.Join(args(worker(), false, false), " "), "read-only") {
		test.Fatal("chat needs read-only mode")
	}
}

func TestUnknownAdaptersFailClosed(test *testing.T) {
	for _, mode := range []string{"provider", "runtime"} {
		agent := worker()
		if mode == "provider" {
			agent.Provider = "ext-absent"
		} else {
			agent.Sandbox.Mode = "ext-absent"
		}
		_, err := (&Runner{}).Run(context.Background(), agent, test.TempDir(), "fail", true, func(string) {})
		if err == nil || !strings.Contains(err.Error(), "--adapters") {
			test.Fatal(err)
		}
	}
}

func TestIsolatedAgentDoesNotFallBack(test *testing.T) {
	agent := worker()
	agent.Sandbox = agentapi.Sandbox{Mode: "sbx", Network: "policy"}
	dir := test.TempDir()
	test.Setenv("PATH", filepath.Join(dir, "no-runtime"))
	_, err := (&Runner{}).Run(context.Background(), agent, dir, "test", true, func(string) {})
	if err == nil || !strings.Contains(err.Error(), "install sbx") {
		test.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(dir, "notes.txt")); !os.IsNotExist(err) {
		test.Fatal("ran host provider")
	}
}

func TestMissingCredentialFails(test *testing.T) {
	agent := worker()
	agent.Sandbox = agentapi.Sandbox{Mode: "sbx", Network: "policy"}
	agent.Tools = []stackapi.Technology{{Name: "Custom SDK", Category: "In-house", Credentials: []string{"github=OPENET_SECRET_DEV"}}}
	if _, err := planAccess(agent, nil); err == nil {
		test.Fatal("missing credential did not fail")
	}
}
