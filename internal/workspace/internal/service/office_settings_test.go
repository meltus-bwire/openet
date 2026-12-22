package service

import (
	"context"
	"os"
	"strings"
	"testing"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	forgeapi "github.com/meltus-bwire/openet/internal/forge/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func TestOfficeInstructionsReachEveryAgentBeforeItsOwn(test *testing.T) {
	project, repo, store := fixture(test)
	act(test, project, domain.Command{Action: "office-rules", Body: "  Always run the tests before you finish.  "})
	project.Mu.Lock()
	project.Agents[0].Instructions = "You own the API."
	equipped := project.Equipped(project.Agents[0])
	revision := project.OfficeSettings.Revision
	stored := project.Agents[0].Instructions
	project.Mu.Unlock()
	identity := projectapi.Identity(equipped)
	if office, own := strings.Index(identity, "Always run the tests before you finish."), strings.Index(identity, "You own the API."); office < 0 || own < office {
		test.Fatalf("office instructions should come before the agent's own: %q", identity)
	}
	if equipped.Instructions != "You own the API." {
		test.Fatalf("equipping an agent changed its own instructions: %q", equipped.Instructions)
	}
	if stored != "You own the API." {
		test.Fatalf("the saved profile was changed: %q", stored)
	}
	if _, err := Apply(project, context.Background(), domain.Command{Action: "office-rules", Revision: "stale", Body: "x"}); err == nil {
		test.Fatal("a stale revision was accepted")
	}
	if _, err := Apply(project, context.Background(), domain.Command{Action: "office-rules", Revision: revision, Body: strings.Repeat("a", 4001)}); err == nil {
		test.Fatal("over-long instructions were accepted")
	}
	project.Close()
	reopened, err := projectapi.OpenProject(testEnv(), repo, store, 2)
	if err != nil {
		test.Fatal(err)
	}
	defer reopened.Close()
	if reopened.OfficeSettings.Instructions != "Always run the tests before you finish." {
		test.Fatalf("office instructions were not saved: %+v", reopened.OfficeSettings)
	}
	act(test, reopened, domain.Command{Action: "office-rules", Revision: reopened.OfficeSettings.Revision, Body: ""})
	reopened.Mu.Lock()
	defer reopened.Mu.Unlock()
	if got := projectapi.Identity(reopened.Equipped(reopened.Agents[0])); strings.Contains(got, "Always run") {
		test.Fatalf("cleared office instructions still apply: %q", got)
	}
}

func TestOfficeWorkflowAppliesNowAndToProjectsAddedLater(test *testing.T) {
	project, _, store := fixture(test)
	act(test, project, domain.Command{Action: "workflow", Scope: "office", Workflow: forgeapi.Workflow{Reviewer: "Greptile"}})
	project.Mu.Lock()
	applied := project.Workflow.Reviewer
	project.Mu.Unlock()
	if applied != "Greptile" {
		test.Fatalf("office workflow was not applied to the open project: %q", applied)
	}
	_, other := testkit.Repo(test)
	fresh, err := projectapi.OpenProject(testEnv(), other, store, 2)
	if err != nil {
		test.Fatal(err)
	}
	defer fresh.Close()
	if fresh.Workflow.Reviewer != "Greptile" {
		test.Fatalf("a project added later did not start from the office workflow: %+v", fresh.Workflow)
	}
}

func TestLongestOfficeInstructionsDoNotInvalidateAnAgent(test *testing.T) {
	project, repo, _ := fixture(test)
	rules := strings.Repeat("r", 4000)
	act(test, project, domain.Command{Action: "office-rules", Body: rules})
	project.Mu.Lock()
	project.Agents[0].Instructions = strings.Repeat("a", 4000)
	full := project.Equipped(project.Agents[0])
	project.Agents[1].Instructions = ""
	bare := project.Equipped(project.Agents[1])
	runner := project.Env.Runner
	project.Mu.Unlock()
	for name, agent := range map[string]agentapi.Agent{"longest own instructions": full, "no own instructions": bare} {
		if err := agent.Prepare(); err != nil {
			test.Fatalf("%s: office instructions made a valid profile invalid: %v", name, err)
		}
		identity := projectapi.Identity(agent)
		if !strings.Contains(identity, rules) || !strings.Contains(identity, agent.Instructions) {
			test.Fatalf("%s: the prompt lost part of the instructions", name)
		}
		if _, err := runner.Run(context.Background(), agent, repo, "Say hello.", false, func(string) {}); err != nil && strings.Contains(err.Error(), "invalid instructions") {
			test.Fatalf("%s: the run was refused: %v", name, err)
		}
	}
}

func TestTeamChatPromptCarriesTheOfficeInstructions(test *testing.T) {
	project, _, _ := fixture(test)
	record := testkit.RecordPrompts(test)
	act(test, project, domain.Command{Action: "office-rules", Body: "Always run the tests before you finish."})
	project.Mu.Lock()
	lead := project.Lead().ID
	project.Mu.Unlock()
	act(test, project, domain.Command{Action: "chat", Assignment: projectapi.Assignment{Agent: lead}, Body: "Plan the release"})
	wait(test, project, func() bool { return len(project.Active) == 0 })
	sent, err := os.ReadFile(record)
	if err != nil {
		test.Fatal(err)
	}
	if !strings.Contains(string(sent), "Read-only chat") || !strings.Contains(string(sent), "Always run the tests before you finish.") {
		test.Fatalf("the prompt sent for team chat lacks the office instructions: %q", sent)
	}
}

func TestTaskPromptCarriesTheOfficeInstructions(test *testing.T) {
	project, _, _ := fixture(test)
	record := testkit.RecordPrompts(test)
	act(test, project, domain.Command{Action: "office-rules", Body: "Never commit generated files."})
	act(test, project, domain.Command{Action: "task", Assignment: projectapi.Assignment{Agent: 2, Title: "Add notes"}})
	wait(test, project, func() bool { return len(project.Active) == 0 && project.Tasks[0].State == "review" })
	sent, err := os.ReadFile(record)
	if err != nil {
		test.Fatal(err)
	}
	if !strings.Contains(string(sent), "Never commit generated files.") || !strings.Contains(string(sent), "Add notes") {
		test.Fatalf("the prompt sent for a task lacks the office instructions: %q", sent)
	}
}
