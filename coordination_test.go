package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPortableStackAndLocalAssignment(t *testing.T) {
	p, repo, store := fixture(t)
	file := filepath.Join(repo, "guide.md")
	check(t, os.WriteFile(file, []byte("Read the versioned client contract."), 0600))
	b := Binding{Technology: Technology{Name: "Custom SDK", Category: "In-house", Version: "4.2", Skills: []string{"guide.md"}, Domains: []string{"api.example.com"}, Credentials: []string{"github=BITCREW_SECRET_DEV"}}, Agents: []int{2}}
	id := act(t, p, command{Action: "stack-save", Binding: b}).(string)
	if _, e := p.apply(command{Action: "stack-save", Binding: b}); e == nil {
		t.Fatal("overwrote concurrent stack")
	}
	b.ID = id
	b.Grants = []int{2}
	if _, e := p.apply(command{Action: "stack-save", Binding: b, Revision: p.StackRevision}); e == nil {
		t.Fatal("authorized native services")
	}
	a := *p.agent(2)
	a.Sandbox = Sandbox{Mode: "sbx", Network: "policy"}
	act(t, p, command{Action: "agent", Profile: a})
	act(t, p, command{Action: "stack-save", Binding: b, Revision: p.StackRevision})
	configured := p.equipped(a)
	if _, e := configured.accessPlan(); e == nil {
		t.Fatal("missing credential did not fail")
	}
	doc, err := p.agentContext(configured)
	check(t, err)
	if !strings.Contains(doc, "Read the versioned client") || strings.Contains(doc, "SECRET") {
		t.Fatal("wrong prompt or leaked reference")
	}
	other, e := p.agentContext(p.equipped(*p.agent(1)))
	check(t, e)
	if strings.Contains(other, "client contract") {
		t.Fatal("agent received another's instructions")
	}
	a.Access = "read"
	act(t, p, command{Action: "agent", Profile: a})
	if len(p.Stack[0].Grants) > 0 || len(configured.tools[0].Domains) == 0 {
		t.Fatal("revocation or snapshot failure")
	}
	p.close()
	next, err := localProject(repo, store, 2)
	check(t, err)
	defer next.close()
	if len(next.Stack) != 1 || next.Stack[0].ID != id || len(next.Stack[0].Grants) > 0 {
		t.Fatal("invalid restored stack")
	}
	for _, bad := range []Technology{
		{Name: "x", Category: "a", Skills: []string{"../outside.md"}},
		{Name: "x", Category: "a", Domains: []string{"*"}},
		{Name: "x", Category: "a", Credentials: []string{"plain-value"}},
		{Name: "x", Category: "a", MCP: []string{"--shell"}},
		{Name: "x", Category: "a", Documentation: "https://example.com/path?secret=key"},
	} {
		if bad.check() == nil {
			t.Fatal("accepted invalid entry", bad)
		}
	}
}
func TestStackDetection(t *testing.T) {
	var d discovery
	d.manifest("frontend/package.json", `{"dependencies":{"mystack":"~2.0","private":"https://token@host/path"}}`)
	d.manifest("backend/go.mod", "module test\ngo 1.23\nrequire example.org/client v1.4.0")
	d.manifest("mix.exs", `{:phoenix, "~> 1.7.0"}`)
	d.manifest(".bitcrew/stack.json", `{"format":1,"stack":[{"name":"Rare","category":"Storage","grants":[1]}]}`)
	encoded, _ := json.Marshal(d)
	for _, piece := range []string{"mystack", "~2.0", "1.23", "example.org/client", "v1.4.0", "phoenix", "Rare"} {
		if !strings.Contains(string(encoded), piece) {
			t.Fatal(piece, string(encoded))
		}
	}
	if strings.Contains(string(encoded), "token@") || strings.Contains(string(encoded), "grants") {
		t.Fatal("sensitive URI or external grant")
	}
}
func TestBlockedHandoffResumesOnlyOnce(t *testing.T) {
	p := demoWorkspace(true)
	defer p.closeWorkspace()
	q := p.project("api")
	p.Paused = true
	q.Paused = true
	t1 := p.add(Assignment{Agent: 2, Title: "Add integration"})
	t1.State = "blocked"
	t1.Commit = "saved"
	route, e := p.request(2, q.slug, "Need endpoint", t1.ID)
	check(t, e)
	t1.Waiting = route
	p.Handoffs[0].Status = "answered"
	p.AutoResume = true
	first := q.add(Assignment{Agent: 2, Title: "Backend"})
	first.Route = route
	first.State = "done"
	second := q.add(Assignment{Agent: 3, Title: "Verify"})
	second.Route = route
	second.State = "review"
	p.schedule()
	if t1.State != "blocked" {
		t.Fatal("resumed during review")
	}
	act(t, q, command{Action: "route-update", Key: key(route), Body: "Updated schema"})
	act(t, q, command{Action: "done", Key: key(second.ID)})
	if t1.State != "continued" || p.task(t1.Next) == nil || p.task(t1.Next).Previous != t1.ID || !strings.Contains(t1.Feedback, "Updated schema") {
		t.Fatal(t1)
	}
	size := len(p.Tasks)
	p.schedule()
	if len(p.Tasks) != size {
		t.Fatal("duplicate continuation")
	}
}
func TestManualActionContinuation(t *testing.T) {
	p := simulator(true)
	defer p.close()
	p.Paused = true
	task := p.add(Assignment{Agent: 2, Title: "Configure service"})
	p.workerRequest(*p.agent(2), task, "BITCREW_ACTION Create a development account")
	if task.Need == "" {
		t.Fatal("lost action")
	}
	task.State = "blocked"
	id := act(t, p, command{Action: "resume-task", Key: key(task.ID), Body: "Ready"}).(string)
	if task.Next != id || p.task(id).Previous != task.ID {
		t.Fatal("broken continuation")
	}
}
func TestPhaseAndAutoDelegation(t *testing.T) {
	p := demoWorkspace(true)
	defer p.closeWorkspace()
	q := p.project("api")
	act(t, p, command{Action: "phase", Body: "Unify accounts", Targets: []string{"api"}})
	wait(t, p, func() bool { return p.busyCount() == 0 })
	if len(p.Handoffs) != 1 || len(q.Tasks) != 0 {
		t.Fatal("expected planning only")
	}
	m := q.message(p.Handoffs[0].Message)
	if m == nil || m.Decision != "" {
		t.Fatal("missing proposal")
	}
	q.AutoAssign = true
	q.delegate(m)
	q.delegate(m)
	if m.Decision != "accept" || len(q.Tasks) != 1 || q.Tasks[0].Route != p.Handoffs[0].ID {
		t.Fatal("incorrect auto-assignment")
	}
}
func TestConversationBudget(t *testing.T) {
	p, _, _ := fixture(t)
	p.TalkBudget = 2
	c := command{Scene: "coffee", Assignments: []int{1, 2}, Turns: 2, Automatic: true}
	_, err := p.beginTalk(c)
	check(t, err)
	p.TalkSpent = 2
	p.TalkDay = "2000-01-01"
	if p.remainingTalk() != 2 {
		t.Fatal("stale daily budget")
	}
	p.endTalk("Stopped")
	if _, err = p.beginTalk(c); err == nil {
		t.Fatal("ignored cooldown")
	}
	c.Automatic = false
	c.Assignments = []int{1, 1}
	if _, err = p.beginTalk(c); err == nil {
		t.Fatal("same agent twice")
	}
}
func TestUnknownAdaptersFailClosed(t *testing.T) {
	p, dir, _ := fixture(t)
	for _, mode := range []string{"provider", "runtime"} {
		a := *p.agent(2)
		if mode == "provider" {
			a.Provider = "ext-absent"
		} else {
			a.Sandbox.Mode = "ext-absent"
		}
		_, e := provider(context.Background(), a, dir, "fail", true, func(string) {})
		if e == nil || !strings.Contains(e.Error(), "--adapters") {
			t.Fatal(e)
		}
	}
}
