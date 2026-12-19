package infrastructure

const (
	argumentCheckoutIndex = "checkout-index"
	argumentHEAD          = "HEAD"
	argumentReadTree      = "read-tree"
	argumentStatus        = "status"
	executableBits        = 0111
	flagAll               = "--all"
	flagIgnored           = "--ignored"
	flagPorcelain         = "--porcelain"
	folderIndex           = "index"
	folderNext            = "next"
	folderPrevious        = "previous"
	folderSource          = "source"
	indexFileVariable     = "GIT_INDEX_FILE="
	keyMessage            = "message"
	maximumAnswerBytes    = 24000
	maximumBufBytes       = 1600
	maximumCommandBytes   = 1400
	maximumOutputBytes    = 1800
	maximumReasonBytes    = 1000
	maximumTextBytes      = 2000
	mebibyteShift         = 20
	prefixFlag            = "--prefix="
	prefixOPENETSECRET    = "OPENET_SECRET_"
	privateDirectoryMode  = 0700
	privateExecutableMode = 0700
	privateFileMode       = 0600
	toolGit               = "git"
	typeAgentMessage      = "agent_message"
	typeCommandExecution  = "command_execution"
	typeError             = "error"
	typeFileChange        = "file_change"
	typeItemCompleted     = "item.completed"
	typeItemStarted       = "item.started"
	typeResult            = "result"
	typeTurnFailed        = "turn.failed"
	waitDelaySeconds      = 3
)
