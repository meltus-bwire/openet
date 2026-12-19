package service

import (
	"context"

	conversationapi "github.com/meltus-bwire/openet/internal/conversation/api"
	handoffapi "github.com/meltus-bwire/openet/internal/handoff/api"
	planningapi "github.com/meltus-bwire/openet/internal/planning/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"os"
	"path/filepath"
	"strings"
	"testing"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func TestPortableStackAndLocalAssignment(test *testing.T) {
	project, repo, store := fixture(test)
	file := filepath.Join(repo, "guide.md")
	testkit.Check(test, os.WriteFile(file, []byte("Read the versioned client contract."), 0600))
	binding := stackapi.Binding{Technology: stackapi.Technology{Name: "Custom SDK", Category: "In-house", Version: "4.2", Skills: []string{"guide.md"}, Domains: []string{"api.example.com"}, Credentials: []string{"github=OPENET_SECRET_DEV"}}, Agents: []int{2}}
	id := act(test, project, domain.Command{Action: "stack-save", Binding: binding}).(string)
	if _, failure := Apply(project, context.Background(), domain.Command{Action: "stack-save", Binding: binding}); failure == nil {
		test.Fatal("overwrote concurrent stack")
	}
	binding.ID = id
	binding.Grants = []int{2}
	if _, problem := Apply(project, context.Background(), domain.Command{Action: "stack-save", Binding: binding, Revision: project.StackRevision}); problem == nil {
		test.Fatal("authorized native services")
	}
	agent := *project.Agent(2)
	agent.Sandbox = agentapi.Sandbox{Mode: "sbx", Network: "policy"}
	act(test, project, domain.Command{Action: "agent", Profile: agent})
	act(test, project, domain.Command{Action: "stack-save", Binding: binding, Revision: project.StackRevision})
	configured := project.Equipped(agent)
	doc, err := project.AgentContext(configured)
	testkit.Check(test, err)
	if !strings.Contains(doc, "Read the versioned client") || strings.Contains(doc, "SECRET") {
		test.Fatal("wrong prompt or leaked reference")
	}
	other, fault := project.AgentContext(project.Equipped(*project.Agent(1)))
	testkit.Check(test, fault)
	if strings.Contains(other, "client contract") {
		test.Fatal("agent received another's instructions")
	}
	agent.Access = "read"
	act(test, project, domain.Command{Action: "agent", Profile: agent})
	if len(project.Stack[0].Grants) > 0 || len(configured.Tools[0].Domains) == 0 {
		test.Fatal("revocation or snapshot failure")
	}
	project.Close()
	next, err := projectapi.OpenProject(testEnv(), repo, store, 2)
	testkit.Check(test, err)
	defer next.Close()
	if len(next.Stack) != 1 || next.Stack[0].ID != id || len(next.Stack[0].Grants) > 0 {
		test.Fatal("invalid restored stack")
	}
	for _, bad := range []stackapi.Technology{
		{Name: "x", Category: "a", Skills: []string{"../outside.md"}},
		{Name: "x", Category: "a", Domains: []string{"*"}},
		{Name: "x", Category: "a", Credentials: []string{"plain-value"}},
		{Name: "x", Category: "a", MCP: []string{"--shell"}},
		{Name: "x", Category: "a", Documentation: "https://example.com/path?secret=key"},
	} {
		if bad.Check() == nil {
			test.Fatal("accepted invalid entry", bad)
		}
	}
}

func TestBlockedHandoffResumesOnlyOnce(test *testing.T) {
	project := projectapi.DemoWorkspace(testEnv(), true)
	defer project.CloseWorkspace()
	otherProject := project.Project("api")
	project.Paused = true
	otherProject.Paused = true
	t1 := project.Add(projectapi.Assignment{Agent: 2, Title: "Add integration"})
	t1.State = "blocked"
	t1.Commit = "saved"
	route, err := handoffapi.Request(project, 2, otherProject.Slug, "Need endpoint", t1.ID)
	testkit.Check(test, err)
	t1.Waiting = route
	project.Handoffs[0].Status = "answered"
	project.AutoResume = true
	first := otherProject.Add(projectapi.Assignment{Agent: 2, Title: "Backend"})
	first.Route = route
	first.State = "done"
	second := otherProject.Add(projectapi.Assignment{Agent: 3, Title: "Verify"})
	second.Route = route
	second.State = "review"
	project.Schedule()
	if t1.State != "blocked" {
		test.Fatal("resumed during review")
	}
	act(test, otherProject, domain.Command{Action: "route-update", Key: key(route), Body: "Updated schema"})
	act(test, otherProject, domain.Command{Action: "done", Key: key(second.ID)})
	if t1.State != "continued" || project.Task(t1.Next) == nil || project.Task(t1.Next).Previous != t1.ID || !strings.Contains(t1.Feedback, "Updated schema") {
		test.Fatal(t1)
	}
	size := len(project.Tasks)
	project.Schedule()
	if len(project.Tasks) != size {
		test.Fatal("duplicate continuation")
	}
}
func TestManualActionContinuation(test *testing.T) {
	project := projectapi.Simulator(testEnv(), true)
	defer project.Close()
	project.Paused = true
	task := project.Add(projectapi.Assignment{Agent: 2, Title: "Configure service"})
	handoffapi.WorkerRequest(project, *project.Agent(2), task, "OPENET_ACTION Create a development account")
	if task.Need == "" {
		test.Fatal("lost action")
	}
	task.State = "blocked"
	id := act(test, project, domain.Command{Action: "resume-task", Key: key(task.ID), Body: "Ready"}).(string)
	if task.Next != id || project.Task(id).Previous != task.ID {
		test.Fatal("broken continuation")
	}
}
func TestPhaseAndAutoDelegation(test *testing.T) {
	project := projectapi.DemoWorkspace(testEnv(), true)
	defer project.CloseWorkspace()
	otherProject := project.Project("api")
	act(test, project, domain.Command{Action: "phase", Body: "Unify accounts", Targets: []string{"api"}})
	wait(test, project, func() bool { return project.BusyCount() == 0 })
	if len(project.Handoffs) != 1 || len(otherProject.Tasks) != 0 {
		test.Fatal("expected planning only")
	}
	message := otherProject.Message(project.Handoffs[0].Message)
	if message == nil || message.Decision != "" {
		test.Fatal("missing proposal")
	}
	otherProject.AutoAssign = true
	planningapi.Delegate(otherProject, message)
	planningapi.Delegate(otherProject, message)
	if message.Decision != "accept" || len(otherProject.Tasks) != 1 || otherProject.Tasks[0].Route != project.Handoffs[0].ID {
		test.Fatal("incorrect auto-assignment")
	}
}
func TestConversationBudget(test *testing.T) {
	project, _, _ := fixture(test)
	project.TalkBudget = 2
	command := domain.Command{Scene: "coffee", Assignments: []int{1, 2}, Turns: 2, Automatic: true}
	_, err := conversationapi.BeginTalk(project, command.Scene, command.Assignments, command.Turns, command.Automatic, command.Body)
	testkit.Check(test, err)
	project.TalkSpent = 2
	project.TalkDay = "2000-01-01"
	if conversationapi.RemainingTalk(project) != 2 {
		test.Fatal("stale daily budget")
	}
	conversationapi.EndTalk(project, "Stopped")
	if _, err = conversationapi.BeginTalk(project, command.Scene, command.Assignments, command.Turns, command.Automatic, command.Body); err == nil {
		test.Fatal("ignored cooldown")
	}
	command.Automatic = false
	command.Assignments = []int{1, 1}
	if _, err = conversationapi.BeginTalk(project, command.Scene, command.Assignments, command.Turns, command.Automatic, command.Body); err == nil {
		test.Fatal("same agent twice")
	}
}
