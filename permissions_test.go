package main

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestClaudeSBXPermissions(t *testing.T) {
	const (
		full  = "--dangerously-skip-permissions"
		edits = "--permission-mode acceptEdits"
		read  = "--tools Read,Glob,Grep"
	)
	for _, tt := range []struct {
		name, mode, access, setting string
		write                       bool
		want                        string
	}{
		{"SBX default", "sbx", "edit", "", true, full},
		{"SBX explicit", "sbx", "edit", "full", true, full},
		{"SBX opt out", "sbx", "edit", "acceptEdits", true, edits},
		{"lead planning and chat", "sbx", "edit", "full", false, read},
		{"restricted lead", "sbx", "edit", "acceptEdits", false, read},
		{"read-only agent", "sbx", "read", "", false, read},
		{"Docker", "docker", "edit", "", true, edits},
		{"native", "native", "edit", "", true, edits},
		{"legacy native", "", "edit", "", true, edits},
		{"native chat", "native", "edit", "", false, read},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := Agent{Name: "Nora", Role: "Developer", Desk: 1, Timeout: 5, Provider: "claude", Access: tt.access, Model: "sonnet", Effort: "high"}
			a.setAppearance()
			a.Sandbox = Sandbox{Mode: tt.mode, Network: map[string]string{"sbx": "policy", "docker": "restricted"}[tt.mode], ClaudePermissions: tt.setting}
			check(t, a.prepare())
			want := "-p --output-format stream-json --verbose " + tt.want + " --effort high --model sonnet"
			if got := strings.Join(args(a, tt.write), " "); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestRejectOutOfScopePermissions(t *testing.T) {
	a := Agent{Name: "Nora", Role: "Developer", Desk: 1, Timeout: 5, Provider: "claude", Access: "edit"}
	a.setAppearance()
	a.Sandbox = Sandbox{Mode: "sbx", Network: "policy", ClaudePermissions: "full"}
	check(t, a.prepare())
	for _, change := range []func(*Agent){
		func(b *Agent) { b.Sandbox.Mode, b.Sandbox.Network = "native", "" },
		func(b *Agent) { b.Sandbox.Mode, b.Sandbox.Network = "docker", "restricted" },
		func(b *Agent) { b.Access = "read" },
		func(b *Agent) { b.Provider = "codex" },
		func(b *Agent) { b.Sandbox.ClaudePermissions = "--other-flag" },
	} {
		b := a
		change(&b)
		if b.prepare() == nil || slices.Contains(args(b, true), "--dangerously-skip-permissions") {
			t.Fatalf("accepted invalid permission override %+v", b)
		}
	}
	a.Sandbox.ClaudePermissions = ""
	a.Provider = "codex"
	check(t, a.prepare())
	if got := strings.Join(args(a, true), " "); got != "exec --json --ephemeral --sandbox workspace-write -" {
		t.Fatal(got)
	}
	a.Provider, a.Access = "claude", "read"
	_, err := provider(context.Background(), a, t.TempDir(), "", true, func(string) {})
	if err == nil || !strings.Contains(err.Error(), "read-only agent") {
		t.Fatalf("write request for read-only profile returned %v", err)
	}
}

func TestUpgradeClaudeSBXProfiles(t *testing.T) {
	p, repo, store := fixture(t)
	// State written by 0.5.1 has no Claude permissions field.
	sbx := Sandbox{Mode: "sbx", Network: "policy"}
	p.Agents[0].Provider, p.Agents[0].Sandbox = "claude", sbx
	p.Agents[1].Provider, p.Agents[1].Sandbox = "claude", sbx
	p.Agents[1].Sandbox.ClaudePermissions = "acceptEdits"
	p.Agents[2].Sandbox = sbx // read only
	p.Tasks = []*Task{{ID: "BC-101", State: "done", Provider: "claude", Access: "edit", Sandbox: sbx}}
	check(t, p.save())
	p.close()
	restored, err := localProject(repo, store, 2)
	check(t, err)
	defer restored.close()
	for i, want := range []string{"full", "acceptEdits", ""} {
		if got := restored.Agents[i].Sandbox.ClaudePermissions; got != want {
			t.Fatalf("agent %d restored %q, want %q", i, got, want)
		}
	}
	if restored.Tasks[0].Sandbox.ClaudePermissions != "" {
		t.Fatal("rewrote historical permissions")
	}
}
