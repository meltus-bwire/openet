package service

import (
	"context"
	"strings"
	"testing"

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
	if !strings.Contains(equipped.Instructions, "Always run the tests before you finish.") || !strings.HasSuffix(equipped.Instructions, "You own the API.") {
		test.Fatalf("office instructions should come before the agent's own: %q", equipped.Instructions)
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
	if got := reopened.Equipped(reopened.Agents[0]).Instructions; strings.Contains(got, "Always run") {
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
