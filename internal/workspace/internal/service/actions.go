package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	forgeapi "github.com/meltus-bwire/openet/internal/forge/api"

	conversationapi "github.com/meltus-bwire/openet/internal/conversation/api"
	extensionapi "github.com/meltus-bwire/openet/internal/extension/api"
	handoffapi "github.com/meltus-bwire/openet/internal/handoff/api"
	planningapi "github.com/meltus-bwire/openet/internal/planning/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	reviewflowapi "github.com/meltus-bwire/openet/internal/reviewflow/api"
	"github.com/meltus-bwire/openet/internal/shared"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

const (
	maximumDailyTalkCalls     = 64
	maximumFeedbackCharacters = 3000
	officeScope               = "office"
	actionRemoveOfficeCTO     = "office-cto-remove"
	projectScope              = "project"
	providerAdapter           = "provider"
	runtimeAdapter            = "runtime"
	acceptDecision            = "accept"
)

var errTalkBudget = fmt.Errorf("choose 0–%d automatic model calls per day", maximumDailyTalkCalls)

type request struct {
	ctx     context.Context
	project *projectapi.Project
	command domain.Command
	key     string
}

type outcome struct {
	id      any
	settled bool
}

type action struct {
	run            func(request) (outcome, error)
	lockFree       bool
	acknowledges   bool
	waitsForReview bool
	replyBudget    time.Duration
}

var actions = map[string]action{
	"mount":               {run: mountProject, lockFree: true},
	"sync":                {run: runGitHubAction, lockFree: true, acknowledges: true},
	"publish":             {run: runGitHubAction, lockFree: true, acknowledges: true, replyBudget: reviewflowapi.PublishLimit + time.Minute},
	"rabbit-pr":           {run: runGitHubAction, lockFree: true, acknowledges: true},
	"stack-save":          {run: changeStack},
	"stack-remove":        {run: changeStack},
	"conversation":        {run: beginConversation},
	"talk-budget":         {run: setTalkBudget},
	"end-talk":            {run: endConversation},
	"phase":               {run: startPhase},
	"resume-task":         {run: resumeTask},
	"automation":          {run: setAutomation},
	"review-cli":          {run: startLocalReview},
	"stop-review":         {run: stopLocalReview},
	"context":             {run: setContextFiles},
	"route-update":        {run: sendRouteUpdate},
	"handoff":             {run: requestHandoff},
	"resend":              {run: resendHandoff},
	"workflow":            {run: setWorkflow},
	"office-rules":        {run: setOfficeInstructions},
	"office-cto":          {run: setOfficeCTO},
	actionRemoveOfficeCTO: {run: setOfficeCTO},
	"brief":               {run: briefOffice},
	"revise":              {run: reviseTask, waitsForReview: true},
	"brand":               {run: setBrand},
	"agent":               {run: saveAgent},
	"remove":              {run: removeAgent},
	"pause":               {run: togglePause},
	"task":                {run: queueTask},
	"done":                {run: finishTask, waitsForReview: true},
	"retry":               {run: retryTask},
	"cancel":              {run: cancelTask, waitsForReview: true},
	"chat":                {run: startChat},
	"stop-chat":           {run: stopChat},
	"accept":              {run: decidePlan},
	"dismiss":             {run: decidePlan},
}

// Acknowledges reports whether a dashboard action answers with a plain acknowledgement
// instead of an ID.
// @param name the action name sent by the dashboard
// @returns true for actions that reply with an acknowledgement.
func Acknowledges(name string) bool {
	return actions[name].acknowledges
}

// ReplyBudget gives the extra time a dashboard action may take to answer.
// @param name the action name sent by the dashboard
// @returns the budget, or zero when the action answers within the normal limit.
func ReplyBudget(name string) time.Duration {
	return actions[name].replyBudget
}

// Apply runs one dashboard command against a project, saves the result and runs the
// scheduler.
// @param project the project
// @param ctx bounds actions that call outside services
// @param command the decoded dashboard action
// @returns the ID the command created or affected, and an error when the command is
// unknown, invalid or cannot be saved.
func Apply(project *projectapi.Project, ctx context.Context, command domain.Command) (any, error) {
	chosen, known := actions[command.Action]
	asked := request{ctx: ctx, project: project, command: command}
	_ = json.Unmarshal(command.Key, &asked.key)
	if known && chosen.lockFree {
		result, err := chosen.run(asked)
		return result.id, err
	}
	project.Mu.Lock()
	defer project.Mu.Unlock()
	if project.Closing {
		return nil, errors.New("server shutting down")
	}
	if project.Failure != nil {
		return nil, project.Failure
	}
	if task := project.Task(asked.key); task != nil && task.StopReview != nil && chosen.waitsForReview {
		return nil, errors.New("wait for the running review or cancel it before changing this task")
	}
	if !known {
		return nil, errors.New("unknown command")
	}
	result, err := chosen.run(asked)
	if err != nil || result.settled {
		return result.id, err
	}
	if err := project.Save(); err != nil {
		return nil, err
	}
	project.Schedule()
	return result.id, project.Failure
}

func mountProject(asked request) (outcome, error) {
	id, err := asked.project.Mount(asked.command.Body)
	return outcome{id: id}, err
}

func runGitHubAction(asked request) (outcome, error) {
	return outcome{}, reviewflowapi.Github(asked.project, asked.ctx, asked.command.Action, asked.key)
}

func changeStack(asked request) (outcome, error) {
	if asked.command.Scope == officeScope {
		entry := stackapi.OfficeEntry{Technology: asked.command.Binding.Technology, ID: asked.command.Binding.ID, Grant: asked.command.Grant}
		id, err := asked.project.ChangeOfficeStack(asked.command.Action, asked.command.Revision, entry)
		return outcome{id: id}, err
	}
	id, err := asked.project.ChangeStack(asked.command.Action, asked.command.Revision, asked.command.Binding)
	return outcome{id: id}, err
}

func beginConversation(asked request) (outcome, error) {
	command := asked.command
	id, err := conversationapi.BeginTalk(asked.project, command.Scene, command.Assignments, command.Turns, command.Automatic, command.Body)
	return outcome{id: id}, err
}

func setTalkBudget(asked request) (outcome, error) {
	project, turns := asked.project, asked.command.Turns
	if project.Simulated && !project.Env.Dialogue.Enabled() || turns < 0 || turns > maximumDailyTalkCalls {
		return outcome{}, errTalkBudget
	}
	project.TalkBudget = turns
	if project.Talk != nil && project.Talk.Automatic && conversationapi.RemainingTalk(project) == 0 {
		conversationapi.EndTalk(project, "Automatic conversation stopped")
	}
	return outcome{}, nil
}

func endConversation(asked request) (outcome, error) {
	if asked.project.Talk == nil || asked.project.Talk.ID != asked.key {
		return outcome{}, errors.New("conversation already finished")
	}
	conversationapi.EndTalk(asked.project, "Conversation stopped")
	return outcome{}, nil
}

func startPhase(asked request) (outcome, error) {
	id, err := handoffapi.Phase(asked.project, asked.command.Body, asked.command.Targets)
	return outcome{id: id, settled: true}, err
}

func resumeTask(asked request) (outcome, error) {
	id, err := handoffapi.ResumeTask(asked.project, asked.project.Task(asked.key), asked.command.Body)
	return outcome{id: id}, err
}

func setAutomation(asked request) (outcome, error) {
	asked.project.AutoAssign = asked.command.AutoAssign
	asked.project.AutoResume = asked.command.AutoResume
	asked.project.Event(0, "Updated team automation")
	return outcome{}, nil
}

func startLocalReview(asked request) (outcome, error) {
	return outcome{settled: true}, reviewflowapi.ReviewCLI(asked.project, asked.key, false)
}

func stopLocalReview(asked request) (outcome, error) {
	return outcome{settled: true}, reviewflowapi.ReviewCLI(asked.project, asked.key, true)
}

func setContextFiles(asked request) (outcome, error) {
	if _, _, err := asked.project.ContextDocs(asked.command.ContextFiles); err != nil {
		return outcome{}, err
	}
	if len(asked.project.Active) > 0 {
		return outcome{}, errors.New("wait for active jobs before changing context")
	}
	asked.project.ContextFiles = asked.command.ContextFiles
	return outcome{}, nil
}

func sendRouteUpdate(asked request) (outcome, error) {
	return outcome{}, handoffapi.SendUpdate(asked.project, asked.key, asked.command.Body)
}

func requestHandoff(asked request) (outcome, error) {
	id, err := handoffapi.Request(asked.project, asked.command.Agent, asked.command.Destination, asked.command.Body, "")
	return outcome{id: id}, err
}

func resendHandoff(asked request) (outcome, error) {
	for _, handoff := range asked.project.Handoffs {
		if handoff.ID == asked.key && handoff.Status == projectapi.HandoffError && asked.project.Project(handoff.Target) != nil {
			handoff.Status = projectapi.HandoffLead
			if handoff.Brief != "" {
				handoff.Status = projectapi.HandoffSent
			}
			handoff.Reply = ""
			return outcome{}, nil
		}
	}
	return outcome{}, errors.New("request cannot be retried")
}

func setWorkflow(asked request) (outcome, error) {
	workflow := asked.command.Workflow
	if err := workflow.Check(asked.project.Simulated); err != nil {
		return outcome{}, err
	}
	if asked.command.Scope == officeScope {
		return outcome{}, asked.project.SetOfficeWorkflow(workflow)
	}
	if !workflow.ReviewNew {
		for _, task := range asked.project.Tasks {
			task.AwaitReview = false
		}
	}
	asked.project.Workflow = workflow
	return outcome{}, nil
}

func reviseTask(asked request) (outcome, error) {
	project, feedback := asked.project, asked.command.Body
	reviewed := project.Task(asked.key)
	if reviewed == nil || reviewed.State != projectapi.StateReview || !shared.Valid(feedback, maximumFeedbackCharacters) || project.Agent(reviewed.Agent) == nil {
		return outcome{}, errors.New("select a pending review and enter feedback")
	}
	if reviewed.PR != nil && reviewed.PR.State == forgeapi.PullMerged {
		return outcome{}, errors.New("already merged")
	}
	revision := project.Revise(reviewed, feedback)
	project.Say(0, reviewed.ID+" · Changes requested · "+reviewed.Feedback).To = reviewed.Agent
	project.Event(reviewed.Agent, "Changes requested on "+reviewed.ID+" · "+revision.ID)
	return outcome{id: revision.ID}, nil
}

func setOfficeInstructions(asked request) (outcome, error) {
	return outcome{}, asked.project.SetOfficeInstructions(asked.command.Revision, asked.command.Body)
}

func setBrand(asked request) (outcome, error) {
	project, brand := asked.project, asked.command.Brand
	if err := brand.Validate(); err != nil {
		return outcome{}, err
	}
	switch asked.command.Scope {
	case officeScope:
		return outcome{settled: true}, project.SetOffice(brand)
	case "", projectScope:
		project.Brand = brand
		project.BrandRevision = project.Office.Revision
		project.BrandID = shared.Nonce()
		return outcome{}, nil
	}
	return outcome{}, errors.New("choose office or project branding")
}

func adapterAvailable(project *projectapi.Project, id, kind string) bool {
	return !extensionapi.IDPattern.MatchString(id) || project.Env.Extensions[id].Kind == kind
}

func saveAgent(asked request) (outcome, error) {
	project, profile := asked.project, asked.command.Profile
	if !adapterAvailable(project, profile.Provider, providerAdapter) || !adapterAvailable(project, profile.Sandbox.Mode, runtimeAdapter) {
		return outcome{}, errors.New("unavailable adapter")
	}
	id, err := project.Edit(profile, false)
	if err != nil {
		return outcome{}, err
	}
	project.RosterID = shared.Nonce()
	return outcome{id: id}, nil
}

func removeAgent(asked request) (outcome, error) {
	profile := asked.command.Profile
	if json.Unmarshal(asked.command.Key, &profile.ID) != nil {
		return outcome{}, errors.New("missing agent ID")
	}
	id, err := asked.project.Edit(profile, true)
	if err != nil {
		return outcome{}, err
	}
	asked.project.RosterID = shared.Nonce()
	return outcome{id: id}, nil
}

func togglePause(asked request) (outcome, error) {
	project := asked.project
	project.Paused = !project.Paused
	if project.Paused {
		project.Event(0, "Paused queue")
	} else {
		project.Event(0, "Resumed queue")
	}
	return outcome{}, nil
}

func queueTask(asked request) (outcome, error) {
	if err := asked.project.Verify(asked.command.Assignment); err != nil {
		return outcome{}, err
	}
	return outcome{id: asked.project.Add(asked.command.Assignment).ID}, nil
}

var errTaskMissing = errors.New("task not found")
var errTaskMoved = errors.New("task status changed")

func finishTask(asked request) (outcome, error) {
	project := asked.project
	task := project.Task(asked.key)
	if task == nil {
		return outcome{}, errTaskMissing
	}
	if task.State != projectapi.StateReview {
		return outcome{}, errTaskMoved
	}
	if task.PR != nil && task.PR.State == forgeapi.PullOpen && !project.Simulated && project.Workflow.Github {
		return outcome{}, errors.New("merge on GitHub first or disconnect the pull request")
	}
	task.State = projectapi.StateDone
	handoffapi.ReportTask(project, task)
	project.Event(task.Agent, "Marked "+asked.key+" done")
	return outcome{}, nil
}

func retryTask(asked request) (outcome, error) {
	project := asked.project
	task := project.Task(asked.key)
	if task == nil {
		return outcome{}, errTaskMissing
	}
	if task.Next != "" || task.State != projectapi.StateCanceled && task.State != projectapi.StateFailed {
		return outcome{}, errTaskMoved
	}
	if err := project.Verify(task.Assignment); err != nil {
		return outcome{}, err
	}
	replacement := project.Add(task.Assignment)
	replacement.Previous = task.Previous
	replacement.Route = task.Route
	replacement.Resumes = task.Resumes
	replacement.Corrected = task.Corrected
	task.Next = replacement.ID
	return outcome{id: replacement.ID}, nil
}

func cancelTask(asked request) (outcome, error) {
	project := asked.project
	task := project.Task(asked.key)
	if task == nil {
		return outcome{}, errTaskMissing
	}
	if task.State != projectapi.StateQueued && task.State != projectapi.StateReview && task.State != projectapi.StateRunning && task.State != projectapi.StateBlocked {
		return outcome{}, errTaskMoved
	}
	if job := project.Active[task.Agent]; job.Key == asked.key {
		job.Cancel()
	}
	task.State = projectapi.StateCanceled
	project.Event(task.Agent, "Canceled "+asked.key)
	return outcome{}, nil
}

func startChat(asked request) (outcome, error) {
	id, err := planningapi.Ask(asked.project, asked.command.Agent, asked.command.Body)
	return outcome{id: id, settled: err == nil}, err
}

func setOfficeCTO(asked request) (outcome, error) {
	if asked.command.Action == actionRemoveOfficeCTO {
		return outcome{}, asked.project.SetOfficeCTO(asked.command.Revision, nil)
	}
	return outcome{}, asked.project.SetOfficeCTO(asked.command.Revision, &asked.command.Profile)
}

func briefOffice(asked request) (outcome, error) {
	id, err := planningapi.Brief(asked.project, asked.command.Body, asked.command.Targets)
	return outcome{id: id, settled: err == nil}, err
}

func stopChat(asked request) (outcome, error) {
	message := asked.project.Message(asked.key)
	if message == nil {
		return outcome{}, errors.New("message unavailable")
	}
	job := asked.project.Active[message.Agent]
	if !message.Pending || job.Key != asked.key {
		return outcome{}, errors.New("already finished")
	}
	job.Cancel()
	return outcome{}, nil
}

func decidePlan(asked request) (outcome, error) {
	project, command := asked.project, asked.command
	message := project.Message(asked.key)
	if message == nil {
		return outcome{}, errors.New("message unavailable")
	}
	if len(message.Plan) == 0 || message.Decision != "" {
		return outcome{}, errors.New("plan already handled")
	}
	if command.Action == acceptDecision {
		if len(command.Assignments) != len(message.Plan) {
			return outcome{}, errors.New("assign every task")
		}
		plan := append([]projectapi.Assignment{}, message.Plan...)
		for index := range plan {
			plan[index].Agent = command.Assignments[index]
			if err := project.Verify(plan[index]); err != nil {
				return outcome{}, err
			}
		}
		for _, assignment := range plan {
			project.Plan(assignment, message)
		}
		message.Plan = plan
	}
	message.Decision = command.Action
	return outcome{}, nil
}
