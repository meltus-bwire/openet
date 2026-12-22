package service

import (
	conversationapi "github.com/meltus-bwire/openet/internal/conversation/api"
	environmentapi "github.com/meltus-bwire/openet/internal/environment/api"
	handoffapi "github.com/meltus-bwire/openet/internal/handoff/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	providerapi "github.com/meltus-bwire/openet/internal/provider/api"
	reviewapi "github.com/meltus-bwire/openet/internal/review/api"
	reviewflowapi "github.com/meltus-bwire/openet/internal/reviewflow/api"

	"strings"

	"github.com/meltus-bwire/openet"
	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/shared"
	speechapi "github.com/meltus-bwire/openet/internal/speech/api"
)

func state(project *projectapi.Project, download bool, knownBrand string) any {
	return snapshot(project, download, knownBrand, "")
}

type activity struct {
	Status   string `json:"status"`
	Current  string `json:"current"`
	Latest   string `json:"latest,omitempty"`
	Thinking bool   `json:"thinking"`
}

func snapshot(project *projectapi.Project, download bool, knownBrand, knownRoster string) map[string]any {
	current := make(map[int]*projectapi.Task)
	tasks := make([]any, 0, len(project.Tasks))
	for _, task := range project.Tasks {
		prev := current[task.Agent]
		if (task.State == projectapi.StateRunning || task.State == projectapi.StateReview || task.State == projectapi.StateBlocked) && (prev == nil || prev.State != projectapi.StateRunning && (prev.State != projectapi.StateBlocked || task.State != projectapi.StateReview)) {
			current[task.Agent] = task
		}
		tasks = append(tasks, map[string]any{keyId: task.ID, keyAgent: task.Agent, keyTitle: task.Title, keyTime: task.Time, keyState: task.State, keyNext: task.Next, keyPrevious: task.Previous, keyPr: task.PR.Summary(), keyRequested: task.Requested, keyReportStatus: reviewflowapi.ReviewStatus(task)})
	}
	type profile struct {
		agentapi.Agent
		activity
	}
	cached := knownRoster != "" && project.RosterID == knownRoster
	updates := make(map[int]activity)
	var profiles []profile
	if !cached {
		profiles = make([]profile, 0, len(project.Agents))
	}
	for _, agent := range project.Agents {
		currentActivity := activity{Status: statusIdle}
		if otherTask := current[agent.ID]; otherTask != nil {
			currentActivity.Status, currentActivity.Current = statusReview, otherTask.Title
			if otherTask.State == projectapi.StateBlocked {
				currentActivity.Status = statusBlocked
			}
			if otherTask.State == projectapi.StateRunning {
				if len(otherTask.Log) > 0 {
					currentActivity.Latest = shared.Limit(otherTask.Log[len(otherTask.Log)-1], maximumLogBytes)
				}
				currentActivity.Status = statusWorking
				if agent.Lead {
					currentActivity.Status = projectapi.HandoffPlanning
				}
			}
		}
		if job := project.Active[agent.ID]; job.Key != "" && !strings.HasPrefix(job.Key, prefixBC) {
			currentActivity.Thinking, currentActivity.Status = true, statusThinking
		}
		if !cached {
			profiles = append(profiles, profile{agent, currentActivity})
		} else if currentActivity.Status != statusIdle {
			updates[agent.ID] = currentActivity
		}
	}
	repo := project.ProjectName()
	providers := map[string]bool{}
	if !project.Simulated {
		for _, definition := range providerapi.All() {
			providers[definition.ID] = shared.Installed(definition.Executable)
		}
		for _, name := range supportingTools {
			providers[name] = shared.Installed(name)
		}
		for _, definition := range environmentapi.All() {
			if definition.Executable != "" {
				providers[definition.Executable] = shared.Installed(definition.Executable)
			}
		}
		for _, reviewer := range reviewapi.Reviewers() {
			if reviewer.Local != nil {
				providers[reviewer.Local.Executable] = shared.Installed(reviewer.Local.Executable)
			}
		}
	}
	response := map[string]any{keyRelease: openet.Version(), keyWorkspace: summaries(project), keySelected: project.Slug, keyHandoffs: handoffapi.Routes(project), keyContextFiles: project.ContextFiles, keyWorkflow: project.Workflow, keyOfficeRules: project.OfficeSettings, keyBrandID: project.BrandID, keyRosterID: project.RosterID, keyProjectBrand: project.ProjectBrand(), keyFormer: project.Former, keyTasks: tasks, keyMessages: project.Messages, keyEvents: project.Events, keyPaused: project.Paused, keyDemo: project.Simulated, keyDownloads: download, keyRoot: project.Root, keyRepo: repo, keyBranch: project.Branch, keyJobs: project.Jobs, keyProviders: providers, keyVersion: project.Version}
	if !project.Simulated {
		voiceTools := map[string]bool{}
		for _, name := range speechapi.Tools() {
			voiceTools[name] = shared.Installed(name)
		}
		response[keyVoiceTools] = voiceTools
	}
	response[keyCatalog] = providerCatalog()
	response[keyReviewers] = reviewerCatalog()
	response[keyEnvironments] = environmentapi.All()
	response[keyStackRevision] = project.StackRevision
	response[keyStackSize] = len(project.Stack)
	response[keyConversation] = project.Talk
	response[keyDialogueModel] = project.Env.Dialogue.Name()
	response[keyTalkBudget] = project.TalkBudget
	response[keyTalkRemaining] = conversationapi.RemainingTalk(project)
	response[keyLastTalk] = project.LastTalk
	response[keyAutoAssign] = project.AutoAssign
	response[keyAutoResume] = project.AutoResume
	response[keyExtensions] = project.ExtensionKinds()
	if cached {
		response[keyActivity] = updates
	} else {
		response[keyAgents] = profiles
	}
	if project.BrandID != knownBrand {
		response[keyBrand] = project.ActiveBrand()
	}
	return response
}

var supportingTools = []string{"gh"}

func reviewerCatalog() []reviewapi.ReviewerSummary {
	var catalog []reviewapi.ReviewerSummary
	for _, reviewer := range reviewapi.Reviewers() {
		catalog = append(catalog, reviewer.Summarize())
	}
	return catalog
}

func providerCatalog() []providerapi.Summary {
	var catalog []providerapi.Summary
	for _, definition := range providerapi.All() {
		catalog = append(catalog, definition.Summarize())
	}
	return catalog
}
