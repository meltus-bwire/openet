package service

import (
	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"context"
	"strings"
)

// Dispatch starts queued tasks whose agents are idle until the job limit is reached, or a
// single task when the project shares a workspace.
// @param project the project whose queue is dispatched
func Dispatch(project *projectapi.Project) {
	if project.Paused || project.Closing || project.Failure != nil {
		return
	}
	for _, task := range project.Tasks {
		if project.BusyCount() >= project.Jobs {
			break
		}
		if task.State != projectapi.StateQueued || task.Sample || project.Active[task.Agent].Key != "" {
			continue
		}
		agent := project.Agent(task.Agent)
		if agent == nil {
			continue
		}
		profile := project.Equipped(*agent)
		for _, sample := range project.Tasks {
			if sample.Sample && sample.Agent == agent.ID && sample.State == projectapi.StateRunning {
				sample.State = projectapi.StateReview
				sample.Diff = projectapi.SampleDiff(sample)
				sample.Result = "Example task ready for review."
			}
		}
		task.State = projectapi.StateRunning
		task.Provider = agent.Provider
		task.Model = agent.Model
		task.Access = agent.Access
		task.Sandbox = agent.Sandbox
		for _, tech := range profile.Tools {
			task.Technologies = append(task.Technologies, strings.TrimSpace(tech.Name+" "+tech.Version))
		}
		project.Event(task.Agent, "Started "+task.ID+" · "+task.Title)
		if project.Save() != nil {
			return
		}
		project.Start(profile, task.ID, func(ctx context.Context) { execute(project, ctx, profile, task) })
		if project.Space != nil {
			return
		}
	}
}
