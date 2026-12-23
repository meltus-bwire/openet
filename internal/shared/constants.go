package shared

const (
	nonBreakingSpace              = "\u00a0"
	codeTick                      = "`"
	fenceBackticks                = "```"
	fenceTildes                   = "~~~"
	indentSpaces                  = "    "
	argumentGHPROMPTDISABLED1     = "GH_PROMPT_DISABLED=1"
	argumentGITTERMINALPROMPT0    = "GIT_TERMINAL_PROMPT=0"
	browserLauncherProgram        = "rundll32.exe"
	commandInterpreter            = "cmd.exe"
	commandWaitDelaySeconds       = 2
	flagC                         = "-C"
	folderSystem32                = "System32"
	gitTimeoutSeconds             = 90
	gitWaitDelaySeconds           = 3
	headerContentType             = "Content-Type"
	keyError                      = "error"
	killTreeProgram               = "taskkill.exe"
	maximumCommandErrorBytes      = 1400
	maximumCommandOutputMebibytes = 4
	maximumGitErrorBytes          = 4096
	maximumGitOutputBytes         = 100000
	mebibyteShift                 = 20
	nonceBytes                    = 16
	toolGit                       = "git"
	variableSystemRoot            = "SystemRoot"
)

const (
	linuxBrowserOpener = "xdg-open"
	macBrowserOpener   = "open"
	macSystem          = "darwin"
	privateFileMode    = 0600
)
