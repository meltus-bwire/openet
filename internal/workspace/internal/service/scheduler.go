package service

import (
	conversationapi "github.com/meltus-bwire/openet/internal/conversation/api"
	handoffapi "github.com/meltus-bwire/openet/internal/handoff/api"
	planningapi "github.com/meltus-bwire/openet/internal/planning/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	reviewflowapi "github.com/meltus-bwire/openet/internal/reviewflow/api"
	tasksapi "github.com/meltus-bwire/openet/internal/tasks/api"
)

// Schedule fills free job slots with reviews, handoff routing, queued tasks and
// conversation turns, taking the workspace's projects in turn.
// @param project the project whose state changed
func Schedule(project *projectapi.Project) {
	if project.Space == nil {
		reviewflowapi.NextReview(project)
		reviewflowapi.NextPublish(project)
		reviewflowapi.NextSpec(project)
		reviewflowapi.NextIssue(project)
		planningapi.NextBrief(project)
		tasksapi.Dispatch(project)
		conversationapi.TalkOne(project)
		return
	}
	workspace := project.Space
	if workspace.Closed {
		return
	}
	for _, otherProject := range workspace.Projects {
		handoffapi.ResolveDependencies(otherProject)
		reviewflowapi.NextReview(otherProject)
		reviewflowapi.NextPublish(otherProject)
		reviewflowapi.NextSpec(otherProject)
		reviewflowapi.NextIssue(otherProject)
	}
	for project.BusyCount() < workspace.Slots {
		before := project.BusyCount()
		for range workspace.Projects {
			nextProject := workspace.Projects[workspace.Cursor]
			workspace.Cursor = (workspace.Cursor + 1) % len(workspace.Projects)
			if nextProject.Paused || nextProject.Closing || nextProject.Failure != nil {
				continue
			}
			if !handoffapi.RouteOne(nextProject) && !planningapi.NextBrief(nextProject) {
				tasksapi.Dispatch(nextProject)
			}
			if project.BusyCount() > before {
				break
			}
		}
		if project.BusyCount() == before {
			for _, extraProject := range workspace.Projects {
				if conversationapi.TalkOne(extraProject) {
					break
				}
			}
			if project.BusyCount() == before {
				return
			}
		}
	}
}
