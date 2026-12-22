package service

import (
	"strings"
	"testing"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func eventsContaining(project *projectapi.Project, text string) int {
	count := 0
	for _, event := range project.Events {
		if strings.Contains(event.Body, text) {
			count++
		}
	}
	return count
}

func TestFinishedTaskIsPublishedAutomaticallyOnce(test *testing.T) {
	project, _, _ := fixture(test)
	project.Mu.Lock()
	project.Workflow.Github = true
	project.Workflow.AutoPublish = true
	project.Mu.Unlock()
	act(test, project, domain.Command{Action: "task", Assignment: projectapi.Assignment{Agent: 2, Title: "Add notes"}})
	wait(test, project, func() bool { return len(project.Tasks) == 1 && project.Tasks[0].PublishNote != "" })
	project.Mu.Lock()
	defer project.Mu.Unlock()
	task := project.Tasks[0]
	if task.State != "review" || task.AwaitPublish || task.PR != nil {
		test.Fatalf("a failed automatic publish must leave the task in review, unpublished and not waiting: %+v", task)
	}
	if eventsContaining(project, "Automatic publishing failed") != 1 {
		test.Fatalf("the failure should be reported once: %d", eventsContaining(project, "Automatic publishing failed"))
	}
	Schedule(project)
	Schedule(project)
	if attempts := eventsContaining(project, "Publishing "+task.ID); attempts != 1 {
		test.Fatalf("publishing was attempted %d times, want once", attempts)
	}
}

func TestFinishedTaskStaysLocalWhenAutomaticPublishingIsOff(test *testing.T) {
	project, _, _ := fixture(test)
	project.Mu.Lock()
	project.Workflow.Github = true
	project.Mu.Unlock()
	act(test, project, domain.Command{Action: "task", Assignment: projectapi.Assignment{Agent: 2, Title: "Add notes"}})
	wait(test, project, func() bool { return len(project.Active) == 0 && project.Tasks[0].State == "review" })
	project.Mu.Lock()
	defer project.Mu.Unlock()
	task := project.Tasks[0]
	if task.AwaitPublish || task.PublishNote != "" || eventsContaining(project, "Publishing ") != 0 {
		test.Fatalf("a task was offered for publishing with the setting off: %+v", task)
	}
}
