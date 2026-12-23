package service

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	environmentapi "github.com/meltus-bwire/openet/internal/environment/api"
	forgeapi "github.com/meltus-bwire/openet/internal/forge/api"
	"github.com/meltus-bwire/openet/internal/project/internal/domain"
	"github.com/meltus-bwire/openet/internal/shared"
)

func loadOfficeSettings(dir string) (domain.OfficeSettings, error) {
	var settings domain.OfficeSettings
	data, err := os.ReadFile(filepath.Join(dir, officeSettingsFile))
	if os.IsNotExist(err) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	if err = json.Unmarshal(data, &settings); err != nil {
		return domain.OfficeSettings{}, err
	}
	if !shared.KeyPattern.MatchString(settings.Revision) || len([]rune(settings.Instructions)) > maximumOfficeInstructions || strings.ContainsRune(settings.Instructions, 0) {
		return domain.OfficeSettings{}, errors.New("invalid office settings")
	}
	if settings.CTO != nil {
		if settings.CTO, err = officeCTO(*settings.CTO); err != nil {
			return domain.OfficeSettings{}, errors.New("invalid office CTO")
		}
	}
	return settings, nil
}

func officeCTO(profile agentapi.Agent) (*agentapi.Agent, error) {
	cto := agentapi.Agent{
		ID:           domain.OfficeCTOID,
		Name:         strings.TrimSpace(profile.Name),
		Role:         strings.TrimSpace(profile.Role),
		Provider:     profile.Provider,
		Model:        profile.Model,
		Effort:       profile.Effort,
		Timeout:      profile.Timeout,
		Instructions: strings.TrimSpace(profile.Instructions),
		Avatar:       profile.Avatar,
		Access:       agentapi.AccessRead,
		Desk:         officeCTODesk,
		Sandbox:      agentapi.Sandbox{Mode: profile.Sandbox.Mode, Network: profile.Sandbox.Network},
	}
	if environment, _ := environmentapi.Lookup(cto.Sandbox.Mode); cto.Sandbox.Network == "" && len(environment.Networks) > 0 {
		cto.Sandbox.Network = environment.Networks[0].ID
	}
	cto.SetAppearance()
	if err := cto.Prepare(); err != nil {
		return nil, err
	}
	return &cto, nil
}

// SetOfficeCTO appoints, replaces or removes the office CTO, the read-only agent that
// briefs the lead of every project, saves it beside the project folders and notifies
// listeners.
// @param revision the office settings revision the caller last saw
// @param profile the name, role, provider, model, reasoning level, timeout, instructions,
// portrait and environment of the CTO, or nil to remove the CTO
// @returns an error when the revision is stale, the profile is invalid, the CTO is at work
// or the settings cannot be saved.
func (project *Project) SetOfficeCTO(revision string, profile *agentapi.Agent) error {
	if revision != project.OfficeSettings.Revision {
		return errors.New("office settings changed in another window. Reopen them")
	}
	for _, otherProject := range project.All() {
		if otherProject.Active[domain.OfficeCTOID].Key != "" {
			return errors.New("the office CTO is writing briefs. Try again when it has finished")
		}
	}
	settings := project.OfficeSettings
	settings.CTO = nil
	if profile != nil {
		cto, err := officeCTO(*profile)
		if err != nil {
			return err
		}
		settings.CTO = cto
	}
	if err := project.storeOfficeSettings(settings); err != nil {
		return err
	}
	if settings.CTO == nil {
		project.Event(0, "Removed the office CTO")
	} else {
		project.Event(0, "Appointed "+settings.CTO.Name+" as the office CTO")
	}
	return nil
}

func (project *Project) storeOfficeSettings(settings domain.OfficeSettings) error {
	settings.Revision = shared.Nonce()
	if !project.Simulated {
		data, err := json.Marshal(settings)
		if err != nil {
			return err
		}
		if err = shared.SaveFile(filepath.Dir(project.Folder), officeSettingsFile, data); err != nil {
			return err
		}
	}
	for _, otherProject := range project.All() {
		otherProject.OfficeSettings = settings
	}
	project.Notify()
	return nil
}

// SetOfficeInstructions replaces the instructions every agent in the office receives, saves
// them beside the project folders and notifies listeners.
// @param revision the office settings revision the caller last saw
// @param instructions the shared instructions, or an empty text to clear them
// @returns an error when the revision is stale, the text is too long or the settings cannot
// be saved.
func (project *Project) SetOfficeInstructions(revision, instructions string) error {
	if revision != project.OfficeSettings.Revision {
		return errors.New("office settings changed in another window. Reopen them")
	}
	instructions = strings.TrimSpace(instructions)
	if len([]rune(instructions)) > maximumOfficeInstructions || strings.ContainsRune(instructions, 0) {
		return errors.New("keep office instructions under 4000 characters")
	}
	settings := project.OfficeSettings
	settings.Instructions = instructions
	if err := project.storeOfficeSettings(settings); err != nil {
		return err
	}
	if instructions == "" {
		project.Event(0, "Cleared the office-wide instructions")
	} else {
		project.Event(0, "Updated the office-wide instructions")
	}
	return nil
}

// SetOfficeWorkflow applies review and GitHub settings to every project in the office and
// keeps them as the starting settings of projects added later.
// @param workflow the validated settings
// @returns an error when the office settings cannot be saved, or the joined errors of every
// project that could not be saved after all of them were attempted.
func (project *Project) SetOfficeWorkflow(workflow forgeapi.Workflow) error {
	settings := project.OfficeSettings
	settings.Workflow = &workflow
	if err := project.storeOfficeSettings(settings); err != nil {
		return err
	}
	project.Event(0, "Applied the review workflow to the whole office")
	var failures error
	for _, otherProject := range project.All() {
		if !workflow.ReviewNew {
			for _, task := range otherProject.Tasks {
				task.AwaitReview = false
			}
		}
		otherProject.Workflow = workflow
		failures = errors.Join(failures, otherProject.Save())
	}
	return failures
}
