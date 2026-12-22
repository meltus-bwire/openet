package service

import (
	"github.com/meltus-bwire/openet/internal/project/internal/domain"

	"strings"
	"unicode/utf8"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

// OwnAssignment describes an agent's most relevant task, preferring running over blocked,
// review and queued work and newer tasks over older ones.
// @param id the agent ID
// @returns a prompt fact with the task title, state, blocker and review status, or a
// sentence saying the agent has no assignment.
func (project *Project) OwnAssignment(id int) string {
	var current *domain.Task
	weight := map[string]int{keyRunning: runningWeight, keyBlocked: blockedWeight, keyReview: reviewWeight, keyQueued: queuedWeight}
	for index := len(project.Tasks) - 1; index >= 0; index-- {
		task := project.Tasks[index]
		if task.Agent != id || (current != nil && weight[task.State] <= weight[current.State]) {
			continue
		}
		current = task
		if task.State == domain.StateRunning {
			break
		}
	}
	if current == nil {
		return "You have no assignment yet."
	}
	fact := current.Title + " (" + current.State + ")"
	if current.State == domain.StateBlocked {
		fact += ". Waiting for: " + current.Need
	}
	if current.PR != nil {
		fact += ". Review: " + current.PR.Decision + " " + current.PR.Checks
	}
	return "Your assignment: " + shared.Limit(fact, maximumFactBytes) + "."
}

// IdentityShort builds an agent's identity prompt with its instructions cut to the
// short-prompt limit.
// @param agent the agent to describe
// @returns the identity text ending in a single newline.
func IdentityShort(agent agentapi.Agent) string {
	agent.Instructions = shared.Limit(agent.Instructions, maximumInstructionsBytes)
	agent.OfficeRules = shared.Limit(agent.OfficeRules, maximumInstructionsBytes)
	return strings.TrimSpace(Identity(agent)) + "\n"
}

// Identity builds the prompt opening that tells an agent its name, role and instructions.
// @param agent the agent to describe
// @returns the identity text ending in a newline.
func Identity(agent agentapi.Agent) string {
	rules := ""
	if agent.OfficeRules != "" {
		rules = officeInstructionsHeading + agent.OfficeRules + "\n"
	}
	return "You are " + agent.Name + ", the " + agent.Role + ".\n" + rules + agent.Instructions + "\n"
}

// ShortTitle collapses whitespace in a text and shortens it to title length.
// @param text the text to shorten
// @returns the text on one line, cut and ended with an ellipsis when it exceeds the title
// limit.
func ShortTitle(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) > maximumText {
		return string([]rune(text)[:shortTitleCharacters]) + "…"
	}
	return text
}
