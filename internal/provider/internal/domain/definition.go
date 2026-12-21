package domain

import (
	"slices"
	"strings"
)

const credentialSeparator = " or "

type Run struct {
	Write        bool
	EditAccess   bool
	Conversation bool
	Isolated     bool
	Effort       string
	Model        string
	Permission   string
}

type Session struct {
	TaskFile     string
	SignalFile   string
	SettingsFile string
}

type Launch struct {
	Arguments []string
	Files     map[string][]byte
}

type Upstream struct {
	Host           string   `json:"host"`
	Paths          []string `json:"paths"`
	KeyHeader      string   `json:"keyHeader"`
	KeyPrefix      string   `json:"keyPrefix"`
	ForwardHeaders []string `json:"forwardHeaders"`
}

type Definition struct {
	ID                  string
	Label               string
	Executable          string
	Arguments           func(Run) []string
	Interactive         func(Run, Session) Launch
	LastMessage         func(signal []byte) (string, bool)
	PermissionModes     []string
	PermissionLabels    map[string]string
	PermissionNotes     map[string]string
	DefaultPermission   string
	PermissionRuntime   string
	CredentialVariables []string
	GatewayEnvironment  func(endpoint string) []string
	GatewayArguments    func(endpoint string) []string
	Upstream            Upstream
}

type Summary struct {
	ID                  string            `json:"id"`
	Label               string            `json:"label"`
	Executable          string            `json:"executable"`
	PermissionModes     []string          `json:"permissionModes"`
	PermissionLabels    map[string]string `json:"permissionLabels"`
	PermissionNotes     map[string]string `json:"permissionNotes"`
	DefaultPermission   string            `json:"defaultPermission"`
	PermissionRuntime   string            `json:"permissionRuntime"`
	CredentialVariables []string          `json:"credentialVariables"`
	Interactive         bool              `json:"interactive"`
}

// ModesFor lists the permission modes the provider offers for a run.
// @param runtime the execution mode of the agent
// @param edit true when the agent may edit files
// @returns the selectable modes, or nil when the provider offers none for that runtime
// and access level.
func (definition Definition) ModesFor(runtime string, edit bool) []string {
	if !edit || len(definition.PermissionModes) == 0 || runtime != definition.PermissionRuntime {
		return nil
	}
	return definition.PermissionModes
}

// CheckPermission validates a permission mode for a run and supplies the default.
// @param runtime the execution mode of the agent
// @param edit true when the agent may edit files
// @param chosen the mode stored in the profile, possibly empty
// @returns the mode to store, and false when the chosen mode is not allowed.
func (definition Definition) CheckPermission(runtime string, edit bool, chosen string) (string, bool) {
	modes := definition.ModesFor(runtime, edit)
	if len(modes) == 0 {
		return chosen, chosen == ""
	}
	if chosen == "" {
		return definition.DefaultPermission, true
	}
	return chosen, slices.Contains(modes, chosen)
}

// Credential finds the provider's API key among its credential variables.
// @param lookup reads one environment variable
// @returns the first non-empty value, or an empty string when none is set.
func (definition Definition) Credential(lookup func(string) string) string {
	for _, variable := range definition.CredentialVariables {
		if value := lookup(variable); value != "" {
			return value
		}
	}
	return ""
}

// CredentialHint names the variables that can hold the provider's API key.
// @returns the variable names joined for display in a message.
func (definition Definition) CredentialHint() string {
	return strings.Join(definition.CredentialVariables, credentialSeparator)
}

// Summarize reduces the definition to the fields the dashboard may see.
// @returns the summary.
func (definition Definition) Summarize() Summary {
	return Summary{
		ID:                  definition.ID,
		Label:               definition.Label,
		Executable:          definition.Executable,
		PermissionModes:     definition.PermissionModes,
		PermissionLabels:    definition.PermissionLabels,
		PermissionNotes:     definition.PermissionNotes,
		DefaultPermission:   definition.DefaultPermission,
		PermissionRuntime:   definition.PermissionRuntime,
		CredentialVariables: definition.CredentialVariables,
		Interactive:         definition.SupportsInteractive(),
	}
}

// SupportsInteractive reports whether the provider's own terminal interface can carry a
// task run.
// @returns true when the provider declares both how to start an interactive session and how
// to read the end of a turn.
func (definition Definition) SupportsInteractive() bool {
	return definition.Interactive != nil && definition.LastMessage != nil
}
