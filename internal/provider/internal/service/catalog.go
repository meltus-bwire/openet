package service

import (
	"encoding/json"
	"fmt"

	"github.com/meltus-bwire/openet/internal/provider/internal/domain"
)

const (
	proxyCredential   = "openet-proxy"
	permissionRuntime = "sbx"
	fullPermission    = "full"
	acceptEdits       = "acceptEdits"
	standardInput     = "-"
)

var forwardedHeaders = []string{"accept", "anthropic-version", "anthropic-beta", "user-agent"}

var codex = domain.Definition{
	ID:                  "codex",
	Label:               "Codex",
	Executable:          "codex",
	Arguments:           codexArguments,
	CredentialVariables: []string{"CODEX_API_KEY", "OPENAI_API_KEY"},
	GatewayEnvironment: func(endpoint string) []string {
		return []string{"OPENAI_BASE_URL=" + endpoint + "/v1", "CODEX_API_KEY=" + proxyCredential}
	},
	GatewayArguments: func(endpoint string) []string {
		return []string{"-c", `openai_base_url="` + endpoint + `/v1"`}
	},
	Upstream: domain.Upstream{
		Host:           "api.openai.com",
		Paths:          []string{"/v1/responses", "/v1/responses/compact", "/v1/chat/completions"},
		KeyHeader:      "authorization",
		KeyPrefix:      "Bearer ",
		ForwardHeaders: forwardedHeaders,
	},
}

var claudeCode = domain.Definition{
	ID:              "claude",
	Label:           "Claude Code",
	Executable:      "claude",
	Arguments:       claudeCodeArguments,
	Interactive:     claudeCodeSession,
	LastMessage:     claudeCodeLastMessage,
	PermissionModes: []string{fullPermission, acceptEdits},
	PermissionLabels: map[string]string{
		fullPermission: "Full permissions in SBX",
		acceptEdits:    "Accept edits (acceptEdits)",
	},
	PermissionNotes: map[string]string{
		fullPermission: "Claude can run commands and tests without approval inside the microVM. SBX network policy and configured credentials still apply.",
		acceptEdits:    "Claude can edit files automatically. Commands that need approval may be blocked in unattended runs.",
	},
	DefaultPermission:   fullPermission,
	PermissionRuntime:   permissionRuntime,
	CredentialVariables: []string{"ANTHROPIC_API_KEY"},
	GatewayEnvironment: func(endpoint string) []string {
		return []string{"ANTHROPIC_BASE_URL=" + endpoint, "ANTHROPIC_API_KEY=" + proxyCredential, "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1"}
	},
	GatewayArguments: func(string) []string { return nil },
	Upstream: domain.Upstream{
		Host:           "api.anthropic.com",
		Paths:          []string{"/v1/messages", "/v1/messages/count_tokens"},
		KeyHeader:      "x-api-key",
		ForwardHeaders: forwardedHeaders,
	},
}

var builtIn = []domain.Definition{codex, claudeCode}

func claudeCodeSession(run domain.Run, session domain.Session) domain.Launch {
	hook := map[string]string{keyType: hookTypeCommand, keyCommand: fmt.Sprintf(stopHookCommand, session.SignalFile)}
	settings, _ := json.Marshal(map[string]any{keyHooks: map[string]any{hookStop: []any{map[string]any{keyHooks: []any{hook}}}}})
	arguments := []string{flagSettings, session.SettingsFile}
	if run.Permission == fullPermission {
		arguments = append(arguments, flagDangerouslySkipPermissions)
	} else {
		arguments = append(arguments, flagPermissionMode, acceptEdits)
	}
	if run.Effort != "" {
		arguments = append(arguments, flagEffort, run.Effort)
	}
	if run.Model != "" {
		arguments = append(arguments, flagModel, run.Model)
	}
	return domain.Launch{Arguments: append(arguments, fmt.Sprintf(openingPrompt, session.TaskFile)), Files: map[string][]byte{session.SettingsFile: settings}}
}

func claudeCodeLastMessage(signal []byte) (string, bool) {
	var payload struct {
		Message string `json:"last_assistant_message"`
	}
	if json.Unmarshal(signal, &payload) != nil {
		return "", false
	}
	return payload.Message, true
}

func codexArguments(run domain.Run) []string {
	access := accessReadOnly
	if run.Write {
		access = accessWorkspaceWrite
	}
	arguments := []string{argumentExec, flagJson, flagEphemeral, flagSandbox, access}
	if run.Effort != "" {
		arguments = append(arguments, flagC, effortSettingPrefix+run.Effort)
	}
	if run.Model != "" {
		arguments = append(arguments, flagModel, run.Model)
	}
	if run.Isolated {
		arguments = append(arguments, flagSkipGitRepoCheck)
	}
	return append(arguments, standardInput)
}

func claudeCodeArguments(run domain.Run) []string {
	arguments := []string{flagP, flagOutputFormat, argumentStreamJson, flagVerbose}
	switch {
	case run.Conversation:
		arguments = append(arguments, flagTools, "")
	case !run.Write || !run.EditAccess:
		arguments = append(arguments, flagTools, "Read,Glob,Grep")
	case run.Permission == fullPermission:
		arguments = append(arguments, flagDangerouslySkipPermissions)
	default:
		arguments = append(arguments, flagPermissionMode, acceptEdits)
	}
	if run.Effort != "" {
		arguments = append(arguments, flagEffort, run.Effort)
	}
	if run.Model != "" {
		arguments = append(arguments, flagModel, run.Model)
	}
	return arguments
}

// Lookup finds a built-in provider by its ID.
// @param id the provider ID stored in an agent profile
// @returns the definition, and false when no built-in provider has that ID.
func Lookup(id string) (domain.Definition, bool) {
	for _, definition := range builtIn {
		if definition.ID == id {
			return definition, true
		}
	}
	return domain.Definition{}, false
}

// All lists every built-in provider.
// @returns the definitions in display order.
func All() []domain.Definition {
	return append([]domain.Definition{}, builtIn...)
}
