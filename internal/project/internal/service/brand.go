package service

import (
	"path/filepath"

	brandapi "github.com/meltus-bwire/openet/internal/brand/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

// ProjectBrand reports whether the project's own brand is in force for the current office
// brand revision.
// @returns true when the project has a brand saved against the current office revision.
func (project *Project) ProjectBrand() bool {
	return project.Brand != nil && project.BrandRevision == project.Office.Revision
}

// ActiveBrand picks the brand the project displays.
// @returns the project's own brand when it is in force, otherwise the office brand, which
// may be nil.
func (project *Project) ActiveBrand() *brandapi.Brand {
	if project.ProjectBrand() {
		return project.Brand
	}
	return project.Office.Brand
}

// SetOffice replaces the office brand for every project in the workspace, saves it beside
// the project folder and notifies listeners.
// @param brand the new office brand, or nil to clear it
// @returns an error when the office brand cannot be saved.
func (project *Project) SetOffice(brand *brandapi.Brand) error {
	officeBrand := brandapi.OfficeBrand{Revision: shared.Nonce(), Brand: brand}
	if !project.Simulated {
		if err := brandapi.SaveOffice(filepath.Dir(project.Folder), officeBrand); err != nil {
			return err
		}
	}
	for _, otherProject := range project.All() {
		otherProject.Office = officeBrand
		otherProject.BrandID = shared.Nonce()
	}
	project.Notify()
	return nil
}
