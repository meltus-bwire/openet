package service

// Select finds a connected project by ID.
// @param id the project ID; an empty ID selects the receiver
// @returns the project, or nil when the ID is unknown.
func (project *Project) Select(id string) *Project {
	if id == "" {
		return project
	}
	project.Mu.Lock()
	defer project.Mu.Unlock()
	return project.Project(id)
}

// Demo reports whether the project is simulated.
// @returns true for a demo project.
func (project *Project) Demo() bool { return project.Simulated }
