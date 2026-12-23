package service

import (
	"strings"
	"testing"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func planned(project *projectapi.Project) *projectapi.Message {
	for _, message := range project.Messages {
		if len(message.Plan) > 0 {
			return message
		}
	}
	return nil
}

func TestAcceptedPlanPublishesItsSpecOnceBeforeItsIssues(test *testing.T) {
	project, _, _ := fixture(test)
	project.Mu.Lock()
	project.Workflow.Github = true
	project.Workflow.PlanSpecs = true
	project.Workflow.PlanIssues = true
	project.Mu.Unlock()
	id := act(test, project, domain.Command{Action: "chat", Assignment: projectapi.Assignment{Agent: 1}, Body: "Plan the work"}).(string)
	wait(test, project, func() bool { return len(project.Active) == 0 })
	project.Mu.Lock()
	spec := project.Message(id).Spec
	if spec == nil || spec.Title != "Notes: a first version!" || spec.Await || spec.Note != "" || eventsContaining(project, "Spec publishing") != 0 {
		project.Mu.Unlock()
		test.Fatalf("a proposed plan must carry an unpublished spec: %+v", spec)
	}
	project.Mu.Unlock()
	act(test, project, domain.Command{Action: "accept", Key: key(id), Assignments: []int{2, 3}})
	wait(test, project, func() bool {
		return len(project.Tasks) == 2 && project.Tasks[0].IssueNote != "" && project.Tasks[1].IssueNote != "" && len(project.Active) == 0
	})
	project.Mu.Lock()
	defer project.Mu.Unlock()
	if spec.Note == "" || spec.URL != "" || spec.Await || spec.Publishing {
		test.Fatalf("a failed publication must be noted on the spec: %+v", spec)
	}
	failed, firstIssue := -1, -1
	for index, event := range project.Events {
		if failed < 0 && strings.Contains(event.Body, "Spec publishing failed") {
			failed = index
		}
		if firstIssue < 0 && strings.Contains(event.Body, "Issue creation failed") {
			firstIssue = index
		}
	}
	if eventsContaining(project, "Spec publishing failed") != 1 || failed < 0 || firstIssue < failed {
		test.Fatalf("the spec must be tried once, before the issues: failed=%d firstIssue=%d", failed, firstIssue)
	}
	Schedule(project)
	if eventsContaining(project, "Spec publishing failed") != 1 {
		test.Fatal("spec publishing was retried")
	}
}

func TestPlanCarriesNoSpecWhenTheSettingIsOff(test *testing.T) {
	project, _, _ := fixture(test)
	acceptPlan(test, project)
	project.Mu.Lock()
	defer project.Mu.Unlock()
	if message := planned(project); message == nil || message.Spec != nil {
		test.Fatalf("a spec appeared with the setting off: %+v", message)
	}
}
