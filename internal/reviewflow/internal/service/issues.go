package service

import (
	"context"
	"fmt"

	forgeapi "github.com/meltus-bwire/openet/internal/forge/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

type plannedIssue struct {
	id, title, body string
	owner           int
}

// NextIssue creates a GitHub issue for every planned task that is waiting for one,
// one after another in the background, and records each issue on its task.
// @param project the project whose planned tasks are checked
func NextIssue(project *projectapi.Project) {
	if project.Simulated || project.Closing || project.Failure != nil || !project.Workflow.Github || !project.Workflow.PlanIssues {
		return
	}
	var planned []plannedIssue
	for _, task := range project.Tasks {
		if !task.AwaitIssue {
			continue
		}
		task.AwaitIssue = false
		if task.Issue != 0 {
			continue
		}
		spec := specOf(project, task)
		if spec != nil && (spec.Await || spec.Publishing) {
			task.AwaitIssue = true
			continue
		}
		planned = append(planned, plannedIssue{id: task.ID, title: task.Title, body: issueBody(task, spec), owner: task.Agent})
	}
	if len(planned) == 0 {
		return
	}
	root := project.Root
	project.Workers.Add(1)
	go func() {
		defer project.Workers.Done()
		for _, issue := range planned {
			ctx, cancel := context.WithTimeout(context.Background(), syncLimit)
			number, url, failure := forgeapi.CreateIssue(ctx, root, issue.title, issue.body)
			cancel()
			project.Mu.Lock()
			recordIssue(project, issue, number, url, failure)
			stop := project.Closing || project.Save() != nil
			project.Mu.Unlock()
			if stop {
				return
			}
		}
	}()
}

func specOf(project *projectapi.Project, task *projectapi.Task) *projectapi.Spec {
	if message := project.Message(task.Planned); message != nil {
		return message.Spec
	}
	return nil
}

func issueBody(task *projectapi.Task, spec *projectapi.Spec) string {
	body := shared.Limit(task.Details, maximumIssueBodyBytes) + "\n\nPlanned by the team lead in Openet as task " + task.ID + "."
	if spec != nil && spec.URL != "" {
		body += "\nTechnical spec: " + spec.URL
	}
	return body
}

func recordIssue(project *projectapi.Project, issue plannedIssue, number int, url string, failure error) {
	task := project.Task(issue.id)
	if task == nil {
		return
	}
	if failure != nil {
		task.IssueNote = shared.Limit(failure.Error(), maximumIssueNoteBytes)
		project.Event(issue.owner, "Issue creation failed · "+issue.id+" · "+task.IssueNote)
		return
	}
	task.Issue, task.IssueURL, task.IssueNote = number, url, ""
	project.Event(issue.owner, fmt.Sprintf("Created issue #%d for %s", number, issue.id))
}
