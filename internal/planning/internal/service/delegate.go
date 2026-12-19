package service

import (
	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"fmt"
)

// Delegate queues the tasks of a lead's plan and marks the plan accepted when the project
// assigns automatically and every item is valid and targets another agent.
// @param project the project that receives the tasks
// @param message the lead's message holding the plan
func Delegate(project *projectapi.Project, message *projectapi.Message) {
	if !project.AutoAssign || message.Decision != "" || len(message.Plan) == 0 || project.Lead() == nil || project.Lead().ID != message.Agent {
		return
	}
	for _, item := range message.Plan {
		if project.Verify(item) != nil || item.Agent == message.Agent {
			return
		}
	}
	for _, item := range message.Plan {
		project.Add(item).Route = message.Route
	}
	message.Decision = decisionAccept
	project.Event(message.Agent, fmt.Sprintf("Lead assigned %d tasks", len(message.Plan)))
}
