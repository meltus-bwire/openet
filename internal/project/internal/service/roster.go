package service

import (
	"github.com/meltus-bwire/openet/internal/project/internal/domain"

	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

// Edit adds, updates or removes an agent on the project roster, assigning a free desk,
// keeping exactly one lead and revoking stack grants the agent may no longer hold.
// @param agent the agent profile, with ID zero for a new agent
// @param remove true to remove the agent instead of saving it
// @returns the agent ID, or an error when the agent is busy, in a conversation, unknown,
// invalid, a duplicate name or desk, or still holds open tasks or the lead role.
func (project *Project) Edit(agent agentapi.Agent, remove bool) (int, error) {
	if project.Talk != nil && slices.Contains(project.Talk.Speakers, agent.ID) {
		return 0, errors.New("end the conversation before updating this agent")
	}
	if project.Active[agent.ID].Key != "" {
		return 0, errors.New("wait for the agent to finish before editing")
	}
	old := project.Agent(agent.ID)
	if old == nil && agent.ID != 0 {
		return 0, errors.New("agent not found")
	}
	if remove {
		if old == nil {
			return 0, errors.New("choose an agent")
		}
		if old.Lead && len(project.Agents) > 1 {
			return 0, errors.New("choose another team lead first")
		}
		for _, task := range project.Tasks {
			if task.Agent == agent.ID && (task.State == domain.StateRunning || task.State == domain.StateQueued || task.State == domain.StateReview || task.State == domain.StateBlocked) {
				return 0, errors.New("finish or cancel open tasks first")
			}
		}
		for index, binding := range project.Stack {
			if slices.Contains(binding.Agents, agent.ID) {
				project.Stack[index].Agents = slices.DeleteFunc(binding.Agents, func(id int) bool { return id == agent.ID })
				project.Stack[index].Grants = slices.DeleteFunc(binding.Grants, func(id int) bool { return id == agent.ID })
				project.StackRevision = shared.Nonce()
			}
		}
		if old.DeskName() != "" {
			project.Event(old.ID, "Detached "+old.DeskName()+" · inspect and remove manually with sbx rm")
		}
		project.Former[agent.ID] = old.Name
		project.Event(0, "Removed "+old.Name)
		for position, otherAgent := range project.Agents {
			if otherAgent.ID == agent.ID {
				project.Agents = append(project.Agents[:position], project.Agents[position+1:]...)
				break
			}
		}
		return agent.ID, nil
	}
	taken := make(map[int]bool, len(project.Agents))
	for _, other := range project.Agents {
		if agent.ID != other.ID {
			taken[other.Desk] = true
		}
	}
	if agent.Desk == 0 && old != nil {
		agent.Desk = old.Desk
	}
	if agent.Desk == 0 {
		agent.Desk = 1
		for taken[agent.Desk] {
			agent.Desk++
		}
	}
	if taken[agent.Desk] {
		return 0, errors.New("desk is already assigned")
	}
	agent.Name = strings.TrimSpace(agent.Name)
	agent.Role = strings.TrimSpace(agent.Role)
	agent.Model = strings.TrimSpace(agent.Model)
	if err := agent.Prepare(); err != nil {
		return 0, err
	}
	for _, other := range project.Agents {
		if other.ID != agent.ID && strings.EqualFold(other.Name, agent.Name) {
			return 0, errors.New("choose a unique agent name")
		}
	}
	if len(project.Agents) == 0 || old != nil && old.Lead {
		agent.Lead = true
	}
	project.provision(&agent, old)
	if old == nil {
		project.Serial++
		agent.ID = project.Serial
		project.Agents = append(project.Agents, agent)
		project.Event(agent.ID, "Joined as "+agent.Role)
	} else {
		for _, otherBinding := range project.Stack {
			if otherBinding.Runtime != "" && otherBinding.Runtime != agent.ExecutionMode() && slices.Contains(otherBinding.Agents, agent.ID) {
				return 0, fmt.Errorf("unassign %s in Project stack before changing environment", otherBinding.Name)
			}
		}
		if agent.Provider != old.Provider || !agent.MayGrant() {
			for offset, nextBinding := range project.Stack {
				if slices.Contains(nextBinding.Grants, agent.ID) {
					project.Stack[offset].Grants = slices.DeleteFunc(nextBinding.Grants, func(id int) bool { return id == agent.ID })
					project.StackRevision = shared.Nonce()
					project.Event(agent.ID, "Revoked "+nextBinding.Name+" sandbox access")
				}
			}
		}
		*old = agent
		project.Event(agent.ID, "Updated profile")
	}
	if agent.Lead {
		for cursor := range project.Agents {
			project.Agents[cursor].Lead = project.Agents[cursor].ID == agent.ID
		}
	}
	return agent.ID, nil
}

// Verify checks that an assignment names an existing agent and carries a valid title and
// details.
// @param assignment the assignment to check
// @returns an error when the agent does not exist or the title or details are invalid.
func (project *Project) Verify(assignment domain.Assignment) error {
	if project.Agent(assignment.Agent) == nil {
		return errors.New("choose an existing agent")
	}
	if !shared.Valid(assignment.Title, maximumTitleCharacters) || len([]rune(assignment.Details)) > maximumDetailsLength || strings.ContainsRune(assignment.Details, 0) {
		return errors.New("invalid title or instructions")
	}
	return nil
}

// Add appends a queued task for an assignment and records the event.
// @param assignment the agent, title and details of the task
// @returns the new task.
func (project *Project) Add(assignment domain.Assignment) *domain.Task {
	task := &domain.Task{Assignment: assignment, ID: fmt.Sprintf("BC-%d", firstTaskNumber+len(project.Tasks)), Time: shared.Now(), State: domain.StateQueued, Log: []string{}}
	project.Tasks = append(project.Tasks, task)
	project.Event(assignment.Agent, "Queued "+task.ID+" · "+task.Title)
	return task
}

// Plan queues a task from an accepted plan, marks it for a GitHub issue when the workflow
// creates issues for planned tasks, and marks the technical spec of the plan for
// publishing when the workflow publishes specs.
// @param assignment the planned task
// @param message the lead's message that carried the plan
// @returns the queued task.
func (project *Project) Plan(assignment domain.Assignment, message *domain.Message) *domain.Task {
	task := project.Add(assignment)
	task.Route = message.Route
	task.Planned = message.ID
	task.AwaitIssue = project.Workflow.PlanIssues && project.Workflow.Github
	if spec := message.Spec; spec != nil && spec.URL == "" && spec.Note == "" && !spec.Publishing {
		spec.Await = project.Workflow.PlanSpecs && project.Workflow.Github
	}
	return task
}

// Revise replaces a submission that is in review with a queued follow-up task for the same
// assignment, carrying the feedback to the agent and discarding the old worktree.
// @param reviewed the submission the feedback is about
// @param feedback what should change
// @returns the follow-up task.
func (project *Project) Revise(reviewed *domain.Task, feedback string) *domain.Task {
	revision := project.Add(reviewed.Assignment)
	revision.Previous = reviewed.ID
	revision.Route = reviewed.Route
	revision.Revisions = reviewed.Revisions
	revision.Answered = slices.Clone(reviewed.Answered)
	revision.Issue, revision.IssueURL = reviewed.Issue, reviewed.IssueURL
	reviewed.State = domain.StateCanceled
	reviewed.Next = revision.ID
	project.DiscardSupersededWorktree(reviewed)
	reviewed.Feedback = strings.TrimSpace(feedback)
	return revision
}

// Start runs a job for an agent in the background under the agent's timeout, then clears
// the agent's active job, saves the project and schedules more work.
// @param agent the agent the job belongs to
// @param key the ID of the task, message, handoff or conversation the job serves
// @param fn the job, given a context that ends at the timeout or on cancellation
func (project *Project) Start(agent agentapi.Agent, key string, fn func(context.Context)) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(agent.Timeout)*time.Minute)
	project.Active[agent.ID] = job{key, cancel}
	project.Workers.Add(1)
	go func() {
		defer project.Workers.Done()
		defer cancel()
		fn(ctx)
		project.Mu.Lock()
		defer project.Mu.Unlock()
		delete(project.Active, agent.ID)
		if project.Save() == nil {
			project.Schedule()
		}
	}()
}
