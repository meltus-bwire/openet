package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

type briefedProject struct {
	Name   string   `json:"name"`
	Lead   string   `json:"lead"`
	Team   []string `json:"team"`
	Recent []string `json:"recentTasks"`
}

// Ask sends a user message to an agent in team chat and starts the job that answers it.
// @param project the project the chat belongs to
// @param recipient the ID of the agent who answers
// @param body the message
// @returns the ID of the pending reply, or an error when the agent or message is invalid,
// the agent or team is busy or the state cannot be saved.
func Ask(project *projectapi.Project, recipient int, body string) (string, error) {
	agent := project.Agent(recipient)
	if agent == nil || !shared.Valid(body, maximumChatCharacters) {
		return "", errors.New("select an agent and enter a message")
	}
	if project.BusyCount() >= project.Jobs || project.Active[recipient].Key != "" {
		return "", errors.New("this agent or team is busy")
	}
	profile := project.Equipped(*agent)
	prompt, workers := Prompt(project, profile, body)
	project.Say(0, body).To = recipient
	message := project.Say(agent.ID, "Thinking…")
	message.Pending = true
	if err := project.Save(); err != nil {
		return "", err
	}
	project.Start(profile, message.ID, func(ctx context.Context) {
		Chat(project, ctx, profile, message, prompt, body, workers)
	})
	return message.ID, nil
}

// Brief starts a background job in which the office CTO reads the status of the chosen
// projects, writes one brief for each and queues every brief for that project's lead.
// @param project the project the CTO is briefed from, whose repository the CTO runs in
// @param goal the objective for the office
// @param targets the slugs of the projects to brief, which may include this project
// @returns the ID of the pending CTO message, or an error when no CTO is appointed, the
// objective or targets are invalid, the CTO or team is busy, the queue is paused or the
// state cannot be saved.
func Brief(project *projectapi.Project, goal string, targets []string) (string, error) {
	cto := project.OfficeSettings.CTO
	if cto == nil {
		return "", errors.New("appoint an office CTO in Settings first")
	}
	if !shared.Valid(goal, maximumGoalCharacters) || len(targets) == 0 || len(targets) > maximumBriefedProjects {
		return "", fmt.Errorf("enter an objective and choose up to %d projects", maximumBriefedProjects)
	}
	for _, otherProject := range project.All() {
		if otherProject.Active[projectapi.OfficeCTOID].Key != "" {
			return "", errors.New("the office CTO is already writing briefs")
		}
	}
	if project.BusyCount() >= project.Jobs || project.Paused {
		return "", errors.New("the team is busy or the queue is paused")
	}
	office := map[string]briefedProject{}
	for _, id := range targets {
		otherProject := project.Project(id)
		if otherProject == nil || otherProject.Lead() == nil || otherProject.Failure != nil || office[id].Name != "" {
			return "", errors.New("choose separate projects with leads")
		}
		office[id] = status(otherProject)
	}
	agent := project.Equipped(*cto)
	goal = strings.TrimSpace(goal)
	project.Say(0, goal).To = agent.ID
	message := project.Say(agent.ID, "Writing briefs for "+plural(len(targets))+"…")
	message.Pending = true
	if err := project.Save(); err != nil {
		return "", err
	}
	project.Start(agent, message.ID, func(ctx context.Context) {
		var result struct {
			Briefs map[string]string `json:"briefs"`
		}
		var err error
		if project.Simulated {
			err = shared.Delay(ctx, briefWaitMilliseconds*time.Millisecond)
			result.Briefs = map[string]string{}
			for id, entry := range office {
				result.Briefs[id] = entry.Name + " · " + goal
			}
		} else {
			var docs, answer string
			docs, err = project.AgentContext(agent)
			if err == nil {
				digest, _ := json.Marshal(office)
				prompt := projectapi.Identity(agent) + "Read-only planning. You are the CTO of an office of software teams. Return JSON only " + `{"briefs":{"projectID":"objective, contract with the other teams and acceptance criteria"}}` + ". Write a brief for every listed project and no others, each addressed to that project's lead and under 3000 characters. Leave the choice of tasks to the lead. Exclude secrets, source code and local file contents.\nProjects " + string(digest) + "\nObjective " + goal
				answer, err = project.Env.Runner.Run(ctx, agent, project.Root, docs+prompt, false, func(string) {})
				if err == nil {
					err = json.Unmarshal([]byte(strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(answer), "```json"), "```"), "```"))), &result)
				}
			}
		}
		project.Mu.Lock()
		defer project.Mu.Unlock()
		message.Pending = false
		for id, entry := range office {
			target := project.Project(id)
			switch {
			case err != nil:
			case strings.TrimSpace(result.Briefs[id]) == "":
				err = errors.New("no brief for " + entry.Name)
			case !shared.Valid(result.Briefs[id], maximumBriefCharacters):
				err = fmt.Errorf("the brief for %s is longer than %d characters", entry.Name, maximumBriefCharacters)
			case target == nil || target.Lead() == nil:
				err = errors.New(entry.Name + " no longer has a lead")
			}
		}
		if err == nil && ctx.Err() != nil {
			err = ctx.Err()
		}
		if err == nil && len(result.Briefs) != len(office) {
			err = errors.New("briefs for other projects")
		}
		if err != nil {
			message.Body = "Briefing failed. Check the CTO's provider and its output. No briefs were sent."
			project.Event(agent.ID, message.Body+" · "+shared.Limit(err.Error(), maximumBriefErrorBytes))
			return
		}
		for _, id := range targets {
			target := project.Project(id)
			target.Briefs = append(target.Briefs, &projectapi.Brief{ID: shared.Nonce(), From: agent.Name, Body: strings.TrimSpace(result.Briefs[id]), Time: shared.Now()})
			target.Event(target.Lead().ID, "Brief from the office CTO "+agent.Name+" is waiting for "+target.Lead().Name)
			if target != project {
				_ = target.Save()
			}
		}
		message.Body = "Sent briefs to the leads of " + plural(len(targets)) + ". Each lead plans in its own team chat."
		project.Event(agent.ID, message.Body)
	})
	return message.ID, nil
}

// NextBrief hands the oldest waiting brief from the office CTO to the project's lead as a
// planning request in team chat, when the lead and a job slot are free.
// @param project the project whose briefs are checked
// @returns true when a planning job was started.
func NextBrief(project *projectapi.Project) bool {
	lead := project.Lead()
	if len(project.Briefs) == 0 || lead == nil || project.Paused || project.Closing || project.Failure != nil {
		return false
	}
	brief := project.Briefs[0]
	if _, err := Ask(project, lead.ID, "Brief from the office CTO "+brief.From+". Plan this for your team.\n"+brief.Body); err != nil {
		return false
	}
	project.Briefs = project.Briefs[1:]
	project.Event(lead.ID, "Planning the brief from the office CTO "+brief.From)
	return project.Save() == nil
}

func status(project *projectapi.Project) briefedProject {
	entry := briefedProject{Name: project.ProjectName(), Lead: project.Lead().Name, Team: []string{}, Recent: []string{}}
	for _, agent := range project.Agents {
		if !agent.Lead {
			entry.Team = append(entry.Team, agent.Name+", "+agent.Role+", "+agent.Access)
		}
	}
	for _, task := range project.Tasks[max(0, len(project.Tasks)-recentTasksInBrief):] {
		entry.Recent = append(entry.Recent, task.ID+" "+task.State+" "+shared.Limit(task.Title, maximumTitleCharacters))
	}
	return entry
}

func plural(count int) string {
	if count == 1 {
		return "1 project"
	}
	return fmt.Sprintf("%d projects", count)
}
