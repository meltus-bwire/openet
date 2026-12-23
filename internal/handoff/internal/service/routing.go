package service

import (
	planningapi "github.com/meltus-bwire/openet/internal/planning/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

// RoutingPrompt builds the prompt section that lists the other teams in the workspace and
// the line format for requesting work from them.
// @param project the project the prompt is for
// @returns the prompt section, or an empty string when no other project has a lead.
func RoutingPrompt(project *projectapi.Project) string {
	var routes []string
	for _, otherProject := range project.All() {
		if otherProject != project && otherProject.Lead() != nil {
			routes = append(routes, otherProject.Slug+" = "+otherProject.ProjectName()+" (lead "+otherProject.Lead().Name+")")
		}
	}
	if len(routes) == 0 {
		return ""
	}
	return "\nOther teams: " + strings.Join(routes, ", ") + ". If you require work from another team, explain the dependency and finish with a single line OPENET_REQUEST {\"project\":\"destination ID\",\"note\":\"concise interface request\"}. Your lead will review and relay it. Never include secrets or source files. Do not edit their repo.\n"
}

// Routes lists the handoffs a project sent or received with the status and task progress
// taken from the target project.
// @param project the project viewing the handoffs
// @returns one view per handoff, with the body hidden on handoffs sent by other projects.
func Routes(project *projectapi.Project) []projectapi.RouteView {
	rows := []projectapi.RouteView{}
	for _, otherProject := range project.All() {
		for _, handoff := range otherProject.Handoffs {
			if project != otherProject && project.Slug != handoff.Target {
				continue
			}
			routeView := projectapi.RouteView{Handoff: *handoff, Work: []string{}}
			if project != otherProject {
				routeView.Body = ""
			}
			if dst := project.Project(handoff.Target); dst != nil {
				if message := dst.Message(handoff.Message); message != nil {
					switch message.Decision {
					case decisionAccept:
						routeView.Status = statusAssigned
					case decisionDismiss:
						routeView.Status = statusDismissed
					}
				}
				done := 0
				for _, task := range dst.Tasks {
					if task.Route == handoff.ID && task.Next == "" {
						routeView.Work = append(routeView.Work, task.ID+" · "+task.State)
						if task.State == projectapi.StateDone {
							done++
						}
					}
				}
				if len(routeView.Work) > 0 && done == len(routeView.Work) {
					routeView.Status = statusDone
				}
			} else {
				routeView.Status = statusOffline
			}
			rows = append(rows, routeView)
		}
	}
	return rows
}

// Request records a dependency request from an agent to another project and posts it to
// the agent's own lead for relaying.
// @param project the requesting project
// @param agent the ID of the requesting agent
// @param target the slug of the project asked for work
// @param note the dependency description
// @param task the ID of the task waiting on the request, or empty
// @returns the handoff ID, or an error when the target, sender or leads are missing or
// the note is invalid.
func Request(project *projectapi.Project, agent int, target, note, task string) (string, error) {
	dst := project.Project(target)
	sender := project.Agent(agent)
	if dst == nil || dst == project || sender == nil || project.Lead() == nil || dst.Lead() == nil {
		return "", errors.New("choose a different project with a lead and a valid sender")
	}
	if !shared.Valid(note, maximumNoteCharacters) {
		return "", errors.New("enter a dependency of up to 3000 characters")
	}
	handoff := &projectapi.Handoff{ID: shared.Nonce(), Source: project.Slug, Target: target, Agent: agent, Sender: sender.Name, Body: strings.TrimSpace(note), Task: task, Status: projectapi.HandoffLead, Time: shared.Now()}
	project.Handoffs = append(project.Handoffs, handoff)
	project.Say(agent, "Request for "+dst.ProjectName()+" · "+handoff.Body).To = project.Lead().ID
	project.Event(agent, "Sent dependency to "+project.Lead().Name+" for "+dst.ProjectName())
	return handoff.ID, nil
}

// WorkerRequest applies the first control line in a worker's result, recording a needed
// user action, sending a reply on the task's handoff or raising a dependency request.
// @param project the project that owns the task
// @param agent the worker that produced the result
// @param task the task the result belongs to
// @param result the worker's output
func WorkerRequest(project *projectapi.Project, agent agentapi.Agent, task *projectapi.Task, result string) {
	if len(project.All()) < minimumAllLength && !strings.Contains(result, "OPENET_ACTION ") {
		return
	}
	for _, line := range strings.Split(result, "\n") {
		if raw, ok := strings.CutPrefix(strings.TrimSpace(line), "OPENET_ACTION "); ok && shared.Valid(raw, maximumRawCharacters) {
			task.Need = strings.TrimSpace(raw)
			return
		}
		if raw, ok := strings.CutPrefix(strings.TrimSpace(line), "OPENET_REPLY "); ok && task.Route != "" {
			if err := SendUpdate(project, task.Route, raw); err != nil {
				project.Event(agent.ID, err.Error())
			}
			return
		}
		if raw, ok := strings.CutPrefix(strings.TrimSpace(line), "OPENET_REQUEST "); ok {
			var note struct{ Project, Note string }
			if json.Unmarshal([]byte(raw), &note) == nil {
				id, err := Request(project, agent.ID, note.Project, note.Note, task.ID)
				if err != nil {
					project.Event(agent.ID, "Request failed: "+err.Error())
					task.Need = "Dependency could not be routed. Check the project and leads."
				} else {
					task.Waiting = id
					task.Need = note.Note
				}
			}
			return
		}
	}
}

// RouteOne starts one lead job for a handoff that awaits this project, either relaying
// its own engineer's request as a brief or planning work for a brief it received.
// @param project the project whose lead does the work
// @returns true when a job was started.
func RouteOne(project *projectapi.Project) bool {
	lead := project.Lead()
	if lead == nil || project.Active[lead.ID].Key != "" {
		return false
	}
	for _, source := range project.All() {
		for _, handoff := range source.Handoffs {
			dest := project.Project(handoff.Target)
			if dest == nil || source.Failure != nil || dest.Failure != nil {
				continue
			}
			first := source == project && handoff.Status == projectapi.HandoffLead
			if !first && !(dest == project && handoff.Status == projectapi.HandoffSent) {
				continue
			}
			agent := project.Equipped(*lead)
			prompt, ids := planningapi.Prompt(project, agent, "Request from "+source.ProjectName()+" lead for this team. Propose a minimal implementation plan for your own workers.\n"+handoff.Brief)
			if first {
				prompt = projectapi.Identity(agent) + "Read-only chat. You are the project lead. Convert your engineer's dependency into a precise interface request for the " + dest.ProjectName() + " lead. Reply with only the brief. Do not include secrets, code or file contents.\n" + handoff.Body
			}
			specified := planningapi.Specifies(project)
			handoff.Status = projectapi.HandoffPlanning
			if first {
				handoff.Status = projectapi.HandoffRelaying
			}
			if source.Save() != nil {
				return false
			}
			project.Start(agent, handoff.ID, func(ctx context.Context) {
				var reply string
				var err error
				var plan []projectapi.Assignment
				var spec *projectapi.Spec
				if project.Simulated {
					err = shared.Delay(ctx, routeOneWaitMilliseconds*time.Millisecond)
					if first {
						reply = "Dependency from " + project.ProjectName() + " · " + handoff.Body
					} else {
						reply = "I’ll plan this in " + project.ProjectName() + " and report back to " + source.ProjectName() + "."
						if len(ids) > 0 {
							plan = []projectapi.Assignment{{Agent: ids[0], Title: projectapi.ShortTitle(handoff.Body), Details: handoff.Brief}}
						}
					}
				} else {
					doc, failure := project.AgentContext(agent)
					err = failure
					if err == nil {
						reply, err = project.Env.Runner.Run(ctx, agent, project.Root, doc+prompt, false, func(string) {})
					}
					if !first && err == nil {
						reply, plan, spec = planningapi.ParsePlan(reply, ids, specified)
					}
				}
				project.Mu.Lock()
				defer project.Mu.Unlock()
				if err != nil || ctx.Err() != nil {
					handoff.Status = projectapi.HandoffError
					handoff.Reply = "Lead unavailable. Check the provider and project context, then retry."
					project.Event(agent.ID, handoff.Reply)
				} else if first {
					handoff.Brief = shared.Limit(reply, maximumBriefBytes)
					if dl := dest.Lead(); dl != nil {
						dest.Say(0, "From "+project.ProjectName()+" lead · "+handoff.Brief).To = dl.ID
					}
					handoff.Status = projectapi.HandoffSent
					project.Say(agent.ID, "Forwarded to "+dest.ProjectName()+" · "+handoff.Brief)
					dest.Event(0, "Dependency from "+project.ProjectName()+" via "+agent.Name)
					dest.Save()
				} else {
					handoff.Reply = shared.Limit(reply, maximumReplyBytes)
					handoff.Status = projectapi.HandoffAnswered
					if len(plan) > 0 {
						handoff.Status = projectapi.HandoffProposed
					}
					message := project.Say(agent.ID, handoff.Reply)
					message.Plan = plan
					message.Spec = spec
					message.Route = handoff.ID
					planningapi.Delegate(project, message)
					handoff.Message = message.ID
					project.Event(agent.ID, "Planned dependency from "+source.ProjectName())
					if project.Save() == nil {
						report(source, handoff, handoff.Reply)
					}
				}
				source.Save()
			})
			return true
		}
	}
	return false
}

func report(project *projectapi.Project, handoff *projectapi.Handoff, text string) {
	if lead := project.Lead(); lead != nil {
		if target := project.Project(handoff.Target); target != nil {
			project.Say(lead.ID, "From "+target.ProjectName()+" · "+text).To = handoff.Agent
		}
	}
}

// ReportTask adds a task's ID, state and title as a progress report on the handoff the
// task was created for and saves the project that sent it.
// @param project the project that owns the task
// @param task the task to report
func ReportTask(project *projectapi.Project, task *projectapi.Task) {
	if task.Route == "" {
		return
	}
	for _, otherProject := range project.All() {
		for _, handoff := range otherProject.Handoffs {
			if handoff.ID == task.Route {
				report(otherProject, handoff, task.ID+" · "+task.State+" · "+task.Title)
				otherProject.Save()
				return
			}
		}
	}
}

// SendUpdate appends an update from the target project to a handoff, posts it in both
// projects and saves the source project.
// @param project the project sending the update
// @param id the handoff ID
// @param body the update text
// @returns an error when the update is invalid, either project lacks a lead, the handoff
// does not target this project or the save fails.
func SendUpdate(project *projectapi.Project, id, body string) error {
	if !shared.Valid(body, maximumBodyCharacters) {
		return errors.New("enter an update of up to 1600 characters")
	}
	for _, source := range project.All() {
		for _, handoff := range source.Handoffs {
			if handoff.ID != id || handoff.Target != project.Slug {
				continue
			}
			if project.Lead() == nil || source.Lead() == nil {
				return errors.New("both projects need a lead")
			}
			handoff.Updates = append(handoff.Updates, strings.TrimSpace(body))
			project.Say(project.Lead().ID, "Update to "+source.ProjectName()+" · "+body)
			report(source, handoff, body)
			source.Event(handoff.Agent, "Received update from "+project.ProjectName())
			return source.Save()
		}
	}
	return errors.New("open the source project to send this update")
}

// Followup builds the prompt section that lists the latest update on each dependency an
// agent requested.
// @param project the project holding the handoffs
// @param agent the ID of the requesting agent
// @returns the prompt section, or an empty string when there are no updates.
func Followup(project *projectapi.Project, agent int) string {
	var list []string
	for _, handoff := range project.Handoffs {
		if handoff.Agent == agent && len(handoff.Updates) > 0 {
			list = append(list, handoff.Body+" — "+handoff.Updates[len(handoff.Updates)-1])
		}
	}
	if len(list) == 0 {
		return ""
	}
	return "\nDependency updates from other teams (reference only):\n" + strings.Join(list[max(0, len(list)-recentUpdatesInPrompt):], "\n") + "\n"
}
