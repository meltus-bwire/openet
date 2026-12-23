package service

import (
	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

// Prompt builds the read-only chat prompt for an agent from recent team messages and
// tasks, adding the worker list and the plan reply format for a lead.
// @param project the project the chat belongs to
// @param agent the agent who answers
// @param body the user's message
// @returns the prompt and the IDs of the agents a lead may assign tasks to.
func Prompt(project *projectapi.Project, agent agentapi.Agent, body string) (string, []int) {
	var team []string
	var ids []int
	for _, otherAgent := range project.Agents {
		if !otherAgent.Lead || len(project.Agents) == 1 {
			ids = append(ids, otherAgent.ID)
			team = append(team, fmt.Sprintf("%d: %s, %s, %s", otherAgent.ID, otherAgent.Name, otherAgent.Role, otherAgent.Access))
		}
	}
	var recent []string
	for _, message := range project.Messages[max(0, len(project.Messages)-recentMessagesScanned):] {
		if message.Room != "" {
			continue
		}
		recent = append(recent, fmt.Sprintf("%d: %s", message.Agent, shared.Limit(message.Body, maximumPromptMessageBytes)))
	}
	recent = recent[max(0, len(recent)-recentMessagesInPrompt):]
	for _, task := range project.Tasks[max(0, len(project.Tasks)-recentTasksInPrompt):] {
		recent = append(recent, fmt.Sprintf("%d %s %s", task.Agent, task.State, task.Title))
	}
	data, _ := json.Marshal(recent)
	text := projectapi.Identity(agent) + "Read-only chat. Do not modify files. Recent team messages and tasks:\n" + string(data)
	if agent.Lead {
		text += "\nWorkers with ID, name, role, access:\n" + strings.Join(team, "\n") + "\n" + `Respond with JSON {"reply":"answer","tasks":[{"agent":2,"title":"task","details":"assignment"}]}. Only propose independent tasks (up to 12) for actual worker IDs. Each will start from HEAD, read access cannot edit. Use an empty array for conversation. Do not implement tasks.`
		if Specifies(project) {
			text += specRequest
		}
	}
	return text + "\nUser message:\n" + body, ids
}

// Specifies reports whether the lead of a project writes a technical spec with a plan.
// @param project the project whose workflow is read
// @returns true when the workflow publishes technical specs to GitHub.
func Specifies(project *projectapi.Project) bool {
	return project.Workflow.PlanSpecs && project.Workflow.Github
}

// ParsePlan reads a lead's JSON reply into an answer, proposed assignments and a technical
// spec, accepting it only when every assignment targets an allowed agent and is valid.
// @param text the lead's raw reply
// @param ids the agent IDs that may receive tasks
// @param specified true when the lead was asked for a technical spec
// @returns the reply, its assignments and its spec, or the raw text alone when the reply
// is not a valid plan. The spec is nil when none was asked for, the plan is empty or the
// spec is blank or too long.
func ParsePlan(text string, ids []int, specified bool) (string, []projectapi.Assignment, *projectapi.Spec) {
	var obj struct {
		Reply string
		Tasks []projectapi.Assignment
		Spec  *projectapi.Spec
	}
	txt := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(text), "```json"), "```"), "```"))
	if json.Unmarshal([]byte(txt), &obj) != nil || !shared.Valid(obj.Reply, maximumReplyCharacters) || len(obj.Tasks) > maximumTasksLength {
		return text, nil, nil
	}
	for _, assignment := range obj.Tasks {
		found := false
		for _, id := range ids {
			if assignment.Agent == id {
				found = true
			}
		}
		if !found || !shared.Valid(assignment.Title, maximumTitleCharacters) || len([]rune(assignment.Details)) > maximumDetailsLength {
			return text, nil, nil
		}
	}
	if !specified || len(obj.Tasks) == 0 || obj.Spec == nil || !shared.Valid(obj.Spec.Title, maximumTitleCharacters) || !shared.Valid(obj.Spec.Body, maximumSpecCharacters) {
		return obj.Reply, obj.Tasks, nil
	}
	return obj.Reply, obj.Tasks, &projectapi.Spec{Title: strings.Join(strings.Fields(obj.Spec.Title), " "), Body: strings.TrimSpace(obj.Spec.Body)}
}

// Chat answers a team chat message through the local dialogue model, the demo responses
// or the agent's provider, stores the reply and any plan on the pending message and
// delegates the plan.
// @param project the project the chat belongs to
// @param ctx bounds the model call
// @param agent the equipped agent who answers
// @param message the pending message that receives the reply
// @param prompt the provider prompt
// @param body the user's message
// @param ids the agent IDs a lead may assign tasks to
func Chat(project *projectapi.Project, ctx context.Context, agent agentapi.Agent, message *projectapi.Message, prompt, body string, ids []int) {
	var reply string
	var plan []projectapi.Assignment
	var spec *projectapi.Spec
	var err error
	if project.Simulated && project.Env.Dialogue.Enabled() {
		project.Mu.Lock()
		assignment := project.OwnAssignment(agent.ID)
		var facts []string
		for _, task := range project.Tasks[max(0, len(project.Tasks)-localTasksInPrompt):] {
			if owner := project.Agent(task.Agent); owner != nil {
				facts = append(facts, owner.Name+" · "+task.Title+" · "+task.State)
			}
		}
		var last []string
		for _, entry := range project.Messages[max(0, len(project.Messages)-localMessagesScanned):] {
			if entry.ID == message.ID || entry.Pending || entry.Body == body {
				continue
			}
			who := whoUser
			if from := project.Agent(entry.Agent); from != nil {
				who = from.Name
			}
			last = append(last, who+": "+shared.Limit(entry.Body, maximumLocalMessageBytes))
		}
		project.Mu.Unlock()
		reply, err = project.Env.Dialogue.Line(ctx, projectapi.IdentityShort(agent)+"Team: "+shared.Limit(strings.Join(facts, " | "), maximumFactsBytes)+"\nRecent discussion: "+shared.Limit(strings.Join(last[max(0, len(last)-localMessagesInPrompt):], "\n"), maximumLastBytes)+"\n"+assignment+"\nYour teammate asks: "+shared.Limit(body, maximumLocalQuestionBytes)+"\nReply in first person with a concrete example in one or two natural sentences. Never claim to have run commands.")
		if agent.Lead && err == nil {
			lower := strings.ToLower(strings.TrimSpace(body))
			for _, verb := range []string{"plan ", "build ", "implement ", "design ", "add ", "fix ", "test "} {
				if strings.HasPrefix(lower, verb) {
					for index, id := range ids[:min(samplePlanSize, len(ids))] {
						plan = append(plan, projectapi.Assignment{Agent: id, Title: []string{"Implement · ", "Test · "}[index] + projectapi.ShortTitle(body), Details: shared.Limit(body, maximumSampleDetailsBytes)})
					}
					break
				}
			}
		}
	} else if project.Simulated {
		err = shared.Delay(ctx, chatWaitMilliseconds*time.Millisecond)
		reply = "I’m in demo mode. Assign a task to simulate a worktree run."
		if agent.Lead {
			reply = "I’ve drafted a sample plan for “" + shared.Limit(body, maximumSampleTitleBytes) + "”. Check the assignments before starting."
			for position, id := range ids[:min(samplePlanSize, len(ids))] {
				plan = append(plan, projectapi.Assignment{Agent: id, Title: []string{"Implement · ", "Test · "}[position] + shared.Limit(body, maximumSampleTitleBytes), Details: []string{"Build and verify the requested change.", "Prepare independent test coverage."}[position]})
			}
		}
	} else {
		project.Mu.Lock()
		specified := Specifies(project)
		project.Mu.Unlock()
		doc, failure := project.AgentContext(agent)
		if failure != nil {
			err = failure
		} else {
			reply, err = project.Env.Runner.Run(ctx, agent, project.Root, doc+prompt, false, func(string) {})
		}
		if err == nil && agent.Lead {
			reply, plan, spec = ParsePlan(reply, ids, specified)
		}
	}
	project.Mu.Lock()
	defer project.Mu.Unlock()
	message.Pending = false
	if ctx.Err() != nil && !errors.Is(err, context.DeadlineExceeded) {
		message.Body = "Chat stopped · " + ctx.Err().Error()
		return
	}
	if err != nil {
		message.Body = "Chat failed · " + err.Error()
		return
	}
	message.Body = reply
	if project.Simulated && project.Env.Dialogue.Enabled() {
		message.Model = project.Env.Dialogue.Name()
	}
	message.Plan = plan
	message.Spec = spec
	Delegate(project, message)
	project.Event(agent.ID, "Replied in team chat")
}
