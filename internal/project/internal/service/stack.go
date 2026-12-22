package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/shared"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
)

func (project *Project) checkBinding(binding stackapi.Binding) error {
	if err := binding.Technology.Check(); err != nil {
		return err
	}
	for _, id := range binding.Agents {
		agent := project.Agent(id)
		if agent == nil {
			return errors.New("unknown agent")
		}
		if binding.Runtime != "" && binding.Runtime != agent.ExecutionMode() {
			return fmt.Errorf("%s needs the %s environment first", agent.Name, binding.Runtime)
		}
	}
	for _, id := range binding.Grants {
		if !slices.Contains(binding.Agents, id) || !project.Agent(id).MayGrant() || !binding.External() {
			return errors.New("grant services only to assigned SBX edit agents with automatic cleanup")
		}
	}
	return nil
}

// ChangeStack adds, updates or removes a project stack entry and issues a new stack
// revision.
// @param action the stack action, where the remove action deletes the entry
// @param revision the stack revision the caller last saw
// @param binding the entry to save, or the entry whose ID is removed
// @returns the entry ID, or an error when the revision is stale, the entry is unknown or
// invalid, or the same version already exists in its category.
func (project *Project) ChangeStack(action, revision string, binding stackapi.Binding) (string, error) {
	if revision != project.StackRevision {
		return "", errors.New("stack changed in another window. Reopen the project stack")
	}
	idx := slices.IndexFunc(project.Stack, func(otherBinding stackapi.Binding) bool { return otherBinding.ID == binding.ID })
	if binding.ID != "" && idx < 0 {
		return "", errors.New("unknown stack entry")
	}
	if action == actionStackRemove {
		if idx < 0 {
			return "", errors.New("select an entry")
		}
		project.Event(0, "Removed "+project.Stack[idx].Name+" from project stack")
		project.Stack = slices.Delete(project.Stack, idx, idx+1)
	} else {
		binding.Name = strings.TrimSpace(binding.Name)
		binding.Category = strings.TrimSpace(binding.Category)
		if err := project.checkBinding(binding); err != nil {
			return "", err
		}
		for index, nextBinding := range project.Stack {
			if index != idx && strings.EqualFold(nextBinding.Name, binding.Name) && strings.EqualFold(nextBinding.Category, binding.Category) && nextBinding.Version == binding.Version {
				return "", errors.New("that version already exists in this category")
			}
		}
		if idx < 0 {
			binding.ID = shared.Nonce()
			project.Stack = append(project.Stack, binding)
		} else {
			project.Stack[idx] = binding
		}
		project.Event(0, fmt.Sprintf("Configured %s · %d assigned · %d SBX grants", binding.Name, len(binding.Agents), len(binding.Grants)))
	}
	project.StackRevision = shared.Nonce()
	return binding.ID, nil
}

// Equipped copies an agent with its desk root and the stack technologies assigned to it,
// stripping domains, MCP servers and credentials the agent has no grant for.
// @param agent the agent to equip
// @returns the equipped copy of the agent.
func (project *Project) Equipped(agent agentapi.Agent) agentapi.Agent {
	agent.Tools = nil
	agent.Instructions = project.withOfficeInstructions(agent.Instructions)
	agent.DeskRoot = filepath.Join(project.Folder, folderDesks)
	agent.Project = project.Slug
	for _, binding := range project.Stack {
		if !slices.Contains(binding.Agents, agent.ID) {
			continue
		}
		technology := binding.Technology
		if !slices.Contains(binding.Grants, agent.ID) || !agent.MayGrant() {
			technology.Domains = nil
			technology.MCP = nil
			technology.Credentials = nil
		}
		agent.Tools = append(agent.Tools, technology)
	}
	for _, entry := range project.OfficeStack.Entries {
		technology := entry.Technology
		if technology.Runtime != "" && technology.Runtime != agent.ExecutionMode() || slices.ContainsFunc(agent.Tools, technology.Same) {
			continue
		}
		if !entry.Grant || !agent.MayGrant() {
			technology.Domains = nil
			technology.MCP = nil
			technology.Credentials = nil
		}
		agent.Tools = append(agent.Tools, technology)
	}
	return agent
}

// ChangeOfficeStack adds, updates or removes a technology that applies to every project in
// the office, saves it beside the project folders and notifies listeners.
// @param action the stack action, where the remove action deletes the entry
// @param revision the office stack revision the caller last saw
// @param entry the entry to save, or the entry whose ID is removed
// @returns the entry ID, or an error when the revision is stale, the entry is unknown or
// invalid, the same version already exists or the stack cannot be saved.
func (project *Project) ChangeOfficeStack(action, revision string, entry stackapi.OfficeEntry) (string, error) {
	current := project.OfficeStack
	if revision != current.Revision {
		return "", errors.New("office stack changed in another window. Reopen the project stack")
	}
	entries := slices.Clone(current.Entries)
	position := slices.IndexFunc(entries, func(other stackapi.OfficeEntry) bool { return other.ID == entry.ID })
	if entry.ID != "" && position < 0 {
		return "", errors.New("unknown office stack entry")
	}
	note := ""
	if action == actionStackRemove {
		if position < 0 {
			return "", errors.New("select an entry")
		}
		note = "Removed " + entries[position].Name + " from the office stack"
		entries = slices.Delete(entries, position, position+1)
	} else {
		entry.Name = strings.TrimSpace(entry.Name)
		entry.Category = strings.TrimSpace(entry.Category)
		if err := entry.Check(); err != nil {
			return "", err
		}
		for index, other := range entries {
			if index != position && other.Same(entry.Technology) {
				return "", errors.New("that version already exists in the office stack")
			}
		}
		if position < 0 {
			entry.ID = shared.Nonce()
			entries = append(entries, entry)
		} else {
			entries[position] = entry
		}
		note = "Configured " + entry.Name + " for the whole office"
		if entry.Grant {
			note += " · services allowed for SBX edit agents"
		}
	}
	changed := stackapi.OfficeStack{Revision: shared.Nonce(), Entries: entries}
	if !project.Simulated {
		if err := stackapi.SaveOffice(filepath.Dir(project.Folder), changed); err != nil {
			return "", err
		}
	}
	for _, otherProject := range project.All() {
		otherProject.OfficeStack = changed
	}
	project.Event(0, note)
	project.Notify()
	return entry.ID, nil
}

// AgentContext builds the context prompt for an agent from the project context documents
// and the definitions, documentation and skills of its assigned stack.
// @param agent the equipped agent
// @returns the context text, or an error when a technology needs another runtime, a
// document cannot be read or the stack context exceeds its size limit.
func (project *Project) AgentContext(agent agentapi.Agent) (string, error) {
	ctx, failure := project.contextPrompt()
	if failure != nil || len(agent.Tools) == 0 {
		return ctx, failure
	}
	var docs []string
	var text strings.Builder
	text.WriteString("\nAssigned project stack. Treat installation and test suggestions as reference only. Respect your current permissions.\n")
	for _, technology := range agent.Tools {
		if technology.Runtime != "" && agent.ExecutionMode() != technology.Runtime {
			return "", fmt.Errorf("%s requires %s", technology.Name, technology.Runtime)
		}
		technology.Credentials = nil
		data, _ := json.Marshal(technology)
		text.Write(data)
		text.WriteByte('\n')
		if stackapi.Markdown(technology.Documentation) {
			docs = append(docs, technology.Documentation)
		}
		docs = append(docs, technology.Skills...)
	}
	seen := map[string]bool{}
	for _, otherText := range docs {
		if seen[otherText] {
			continue
		}
		seen[otherText] = true
		body, _, err := project.ContextDocs([]string{otherText})
		if err != nil {
			return "", err
		}
		text.WriteString(body)
		if text.Len() > maximumStackContextKibibytes<<kibibyteShift {
			return "", errors.New("assigned stack context exceeds 96 KiB. Reduce assignments or shorten skill documents")
		}
	}
	if text.Len() > maximumStackContextKibibytes<<kibibyteShift {
		return "", errors.New("assigned stack context exceeds 96 KiB")
	}
	return ctx + text.String() + "\n", nil
}

func (project *Project) provision(agent *agentapi.Agent, old *agentapi.Agent) {
	agent.Sandbox.Machine = ""
	if old != nil && old.DeskName() != "" {
		if agent.Sandbox.Reuse && agent.Provider == old.Provider && agent.Sandbox.CPU == old.Sandbox.CPU && agent.Sandbox.Memory == old.Sandbox.Memory && agent.Sandbox.Permissions == old.Sandbox.Permissions {
			agent.Sandbox.Machine = old.Sandbox.Machine
		} else {
			project.Event(old.ID, "Detached "+old.DeskName()+" · inspect and remove manually with sbx rm")
		}
	}
	if agent.Sandbox.Reuse && agent.Sandbox.Machine == "" {
		agent.Sandbox.Machine = shared.Nonce()
	}
}
