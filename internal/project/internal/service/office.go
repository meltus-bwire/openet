package service

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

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
	return settings, nil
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
// @returns an error when the office settings or a project cannot be saved.
func (project *Project) SetOfficeWorkflow(workflow forgeapi.Workflow) error {
	settings := project.OfficeSettings
	settings.Workflow = &workflow
	if err := project.storeOfficeSettings(settings); err != nil {
		return err
	}
	for _, otherProject := range project.All() {
		if !workflow.ReviewNew {
			for _, task := range otherProject.Tasks {
				task.AwaitReview = false
			}
		}
		otherProject.Workflow = workflow
		if otherProject != project {
			if err := otherProject.Save(); err != nil {
				return err
			}
		}
	}
	project.Event(0, "Applied the review workflow to the whole office")
	return nil
}

func (project *Project) withOfficeInstructions(own string) string {
	common := project.OfficeSettings.Instructions
	if common == "" {
		return own
	}
	return strings.TrimSpace(officeInstructionsHeading + common + "\n" + own)
}
