package service

const (
	accessReadOnly                 = "read-only"
	accessWorkspaceWrite           = "workspace-write"
	argumentExec                   = "exec"
	argumentStreamJson             = "stream-json"
	effortSettingPrefix            = "model_reasoning_effort="
	flagC                          = "-c"
	flagDangerouslySkipPermissions = "--dangerously-skip-permissions"
	flagEffort                     = "--effort"
	flagEphemeral                  = "--ephemeral"
	flagJson                       = "--json"
	flagModel                      = "--model"
	flagOutputFormat               = "--output-format"
	flagP                          = "-p"
	flagPermissionMode             = "--permission-mode"
	flagSandbox                    = "--sandbox"
	flagSkipGitRepoCheck           = "--skip-git-repo-check"
	flagTools                      = "--tools"
	flagVerbose                    = "--verbose"
)

const (
	flagSettings    = "--settings"
	hookStop        = "Stop"
	hookTypeCommand = "command"
	keyCommand      = "command"
	keyHooks        = "hooks"
	keyType         = "type"
	openingPrompt   = "Read the file %s in the project root and carry out the task it describes. Do not edit, move or delete that file."
	stopHookCommand = `cat > "$CLAUDE_PROJECT_DIR/%s"`
)
