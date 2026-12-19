package service

import (
	"github.com/meltus-bwire/openet/internal/environment/internal/domain"
)

const DefaultID = "native"

var builtIn = []domain.Definition{
	{
		ID:      DefaultID,
		Label:   "Native",
		Summary: "Native · Host permissions",
		Help:    "Runs with your host permissions. Git worktrees separate changes but do not restrict access.",
	},
	{
		ID:         "docker",
		Label:      "Docker container",
		Help:       "Build with openet --build-runner. A private gateway uses the provider's API key from the Openet process.",
		Executable: "docker",
		Isolated:   true,
		Networks: []domain.Network{
			{ID: "restricted", Label: "Provider only"},
			{ID: "offline", Label: "Offline", Help: "No networking. Cloud models cannot respond in this mode."},
		},
	},
	{
		ID:          "sbx",
		Label:       "Docker Sandboxes · SBX",
		Help:        "Local microVM for each call. Configure credentials and network policy in sbx. Requires virtualization.",
		Executable:  "sbx",
		Isolated:    true,
		Reuse:       true,
		Grants:      true,
		SlowStart:   true,
		Corrections: true,
		Networks: []domain.Network{
			{ID: "policy", Label: "SBX policy"},
		},
	},
}

// Lookup finds a built-in execution environment by its ID.
// @param id the environment ID stored in the sandbox settings; an empty ID means the
// default environment
// @returns the definition, and false when no built-in environment has that ID.
func Lookup(id string) (domain.Definition, bool) {
	if id == "" {
		id = DefaultID
	}
	for _, definition := range builtIn {
		if definition.ID == id {
			return definition, true
		}
	}
	return domain.Definition{}, false
}

// All lists every built-in execution environment.
// @returns the definitions in display order.
func All() []domain.Definition {
	return append([]domain.Definition{}, builtIn...)
}
