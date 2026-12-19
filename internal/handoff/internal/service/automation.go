package service

import (
	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/meltus-bwire/openet/internal/shared"
)

// ResumeTask continues a blocked task as a new queued task with the same assignment,
// linking the two and discarding the old worktree.
// @param project the project that owns the task
// @param task the blocked task
// @param note the update that unblocks the task
// @returns the ID of the new task, or an error when the task is not blocked, was already
// continued, or the note or assignment is invalid.
func ResumeTask(project *projectapi.Project, task *projectapi.Task, note string) (string, error) {
	if task == nil || task.State != projectapi.StateBlocked || task.Next != "" || !shared.Valid(note, maximumNoteCharacters) {
		return "", errors.New("select a blocked task and provide an update")
	}
	if err := project.Verify(task.Assignment); err != nil {
		return "", err
	}
	next := project.Add(task.Assignment)
	next.Previous = task.ID
	next.Route = task.Route
	next.Resumes = task.Resumes + 1
	next.Corrected = task.Corrected
	task.Next = next.ID
	task.Feedback = note
	task.State = projectapi.StateContinued
	project.DiscardSupersededWorktree(task)
	project.Say(0, "Continuing "+task.ID+" · "+note).To = task.Agent
	project.Event(task.Agent, "Resumed "+task.ID+" as "+next.ID)
	return next.ID, nil
}

// ResolveDependencies resumes each blocked task whose handoff work in the target project
// is entirely done, when the project resumes automatically.
// @param project the project whose blocked tasks are checked
func ResolveDependencies(project *projectapi.Project) {
	if !project.AutoResume || project.Failure != nil || project.Closing {
		return
	}
	for _, handoff := range project.Handoffs {
		if handoff.Task == "" {
			continue
		}
		task := project.Task(handoff.Task)
		if task == nil || task.Waiting != handoff.ID || task.State != projectapi.StateBlocked || task.Resumes >= maximumResumes {
			continue
		}
		dst := project.Project(handoff.Target)
		if dst == nil || dst.Failure != nil {
			continue
		}
		count := 0
		ready := true
		for _, other := range dst.Tasks {
			if other.Route == handoff.ID && other.Next == "" {
				count++
				if other.State != projectapi.StateDone {
					ready = false
					break
				}
			}
		}
		if count == 0 || !ready {
			continue
		}
		note := "The " + dst.ProjectName() + " team marked all work for this dependency done. Verify the interface before continuing. " + handoff.Body
		if len(handoff.Updates) > 0 {
			note += "\nLatest update: " + handoff.Updates[len(handoff.Updates)-1]
		}
		if _, err := ResumeTask(project, task, shared.Limit(note, maximumNoteBytes)); err == nil {
			if project.Save() != nil {
				return
			}
		}
	}
}

// Phase starts a background job in which the lead writes a brief for each target project
// and sends each as a handoff request.
// @param project the coordinating project
// @param goal the phase objective
// @param targets the slugs of the projects to brief
// @returns the ID of the pending coordination message, or an error when the lead,
// objective or targets are invalid, the lead is busy, the queue is paused or the state
// cannot be saved.
func Phase(project *projectapi.Project, goal string, targets []string) (string, error) {
	lead := project.Lead()
	if lead == nil || !shared.Valid(goal, maximumGoalCharacters) || len(targets) == 0 || len(targets) > maximumTargetsLength {
		return "", errors.New("choose a coordinator, objective and up to 16 other projects")
	}
	if project.Active[lead.ID].Key != "" || project.BusyCount() >= project.Jobs || project.Paused {
		return "", errors.New("coordinator is busy or the queue is paused")
	}
	names := map[string]string{}
	for _, id := range targets {
		otherProject := project.Project(id)
		if otherProject == nil || otherProject == project || otherProject.Lead() == nil || names[id] != "" {
			return "", errors.New("choose separate projects with leads")
		}
		names[id] = otherProject.ProjectName() + " · " + otherProject.Lead().Name
	}
	agent := project.Equipped(*lead)
	msg := project.Say(agent.ID, "Coordinating "+goal)
	msg.Pending = true
	project.Say(0, goal).To = agent.ID
	if failure := project.Save(); failure != nil {
		return "", failure
	}
	project.Start(agent, msg.ID, func(ctx context.Context) {
		var result struct {
			Briefs map[string]string `json:"briefs"`
		}
		var err error
		if project.Simulated {
			err = shared.Delay(ctx, phaseWaitMilliseconds*time.Millisecond)
			result.Briefs = map[string]string{}
			for id, name := range names {
				result.Briefs[id] = name + " · " + goal
			}
		} else {
			var docs, answer string
			docs, err = project.AgentContext(agent)
			if err == nil {
				team, _ := json.Marshal(names)
				prompt := projectapi.Identity(agent) + "Read-only planning. You are coordinating a phase. Return JSON only " + `{"briefs":{"projectID":"objective, contract and acceptance criteria"}}` + ". Provide a brief for every listed project, no others. Each must be under 3000 characters. Exclude secrets, source code and local file contents.\nProjects " + string(team) + "\nPhase " + goal
				answer, err = project.Env.Runner.Run(ctx, agent, project.Root, docs+prompt, false, func(string) {})
				if err == nil {
					err = json.Unmarshal([]byte(strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(answer), "```json"), "```"))), &result)
				}
			}
		}
		project.Mu.Lock()
		defer project.Mu.Unlock()
		msg.Pending = false
		for id := range names {
			if !shared.Valid(result.Briefs[id], maximumBriefsCharacters) || project.Project(id).Lead() == nil {
				err = errors.New("missing brief")
			}
		}
		if err != nil || ctx.Err() != nil || len(result.Briefs) != len(names) {
			msg.Body = "Coordination failed. Check the lead, provider output and project context. No briefs sent."
			return
		}
		for _, id := range targets {
			if _, problem := Request(project, agent.ID, id, result.Briefs[id], ""); problem != nil {
				msg.Body = problem.Error()
				return
			}
		}
		msg.Body = fmt.Sprintf("Sent %d project briefs. Follow the plans in Projects.", len(names))
		project.Event(agent.ID, msg.Body)
	})
	return msg.ID, nil
}
