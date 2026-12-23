package service

import (
	"testing"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func acceptPlan(test *testing.T, project *projectapi.Project) {
	test.Helper()
	id := act(test, project, domain.Command{Action: "chat", Assignment: projectapi.Assignment{Agent: 1}, Body: "Plan the work"}).(string)
	wait(test, project, func() bool { return len(project.Active) == 0 })
	act(test, project, domain.Command{Action: "accept", Key: key(id), Assignments: []int{2, 3}})
}

func TestAcceptedPlanAsksForOneIssuePerTaskAndStillRuns(test *testing.T) {
	project, _, _ := fixture(test)
	project.Mu.Lock()
	project.Workflow.Github = true
	project.Workflow.PlanIssues = true
	project.Mu.Unlock()
	acceptPlan(test, project)
	wait(test, project, func() bool {
		return len(project.Tasks) == 2 && project.Tasks[0].IssueNote != "" && project.Tasks[1].IssueNote != "" && len(project.Active) == 0
	})
	project.Mu.Lock()
	defer project.Mu.Unlock()
	for _, task := range project.Tasks {
		if task.AwaitIssue || task.Issue != 0 || task.State != "review" {
			test.Fatalf("a failed issue must leave the task running without an issue: %+v", task)
		}
	}
	if failures := eventsContaining(project, "Issue creation failed"); failures != 2 {
		test.Fatalf("issue creation was attempted %d times, want once per task", failures)
	}
	Schedule(project)
	if failures := eventsContaining(project, "Issue creation failed"); failures != 2 {
		test.Fatalf("issue creation was retried: %d", failures)
	}
}

func TestAcceptedPlanCreatesNoIssuesWhenTheSettingIsOff(test *testing.T) {
	project, _, _ := fixture(test)
	project.Mu.Lock()
	project.Workflow.Github = true
	project.Mu.Unlock()
	acceptPlan(test, project)
	wait(test, project, func() bool { return len(project.Tasks) == 2 && len(project.Active) == 0 })
	project.Mu.Lock()
	defer project.Mu.Unlock()
	for _, task := range project.Tasks {
		if task.AwaitIssue || task.IssueNote != "" {
			test.Fatalf("a task was offered for an issue with the setting off: %+v", task)
		}
	}
}

func TestRevisionKeepsTheIssueOfItsTask(test *testing.T) {
	project, _, _ := fixture(test)
	project.Mu.Lock()
	defer project.Mu.Unlock()
	task := project.Add(projectapi.Assignment{Agent: 2, Title: "Add notes"})
	task.Issue, task.IssueURL = 7, "https://github.com/acme/app/issues/7"
	revision := project.Revise(task, "Rename the file")
	if revision.Issue != task.Issue || revision.IssueURL != task.IssueURL {
		test.Fatalf("the revision lost its issue: %+v", revision)
	}
}
