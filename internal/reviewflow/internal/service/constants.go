package service

const (
	actionPublish             = "publish"
	botSuffix                 = "[bot]"
	maximumFeedbackBytes      = 6000
	maximumFeedbackPointBytes = 1200
	maximumIssueBodyBytes     = 60000
	maximumIssueNoteBytes     = 500
	maximumSlugCharacters     = 60
	maximumSpecNoteBytes      = 500
	prefixSpecBranch          = "openet/spec-"
	slugFallback              = "spec"
	specBranchNonceCharacters = 8
	specExtension             = ".md"
	specPullBody              = "Technical spec written by the team lead in Openet for a plan the owner accepted. Review the text before merging."
	maximumPublishNoteBytes   = 500
	maximumRevisions          = 3
	actionRabbitPr            = "rabbit-pr"
	decisionApproved          = "Approved"
	keyCommentPrefix          = "comment:"
	folderTrees               = "trees"
	maximumStringBytes        = 2800
	prefixHttpsGithubCom      = "https://github.com/"
	prefixOpenet              = "openet/"
	reviewCLITimeoutMinutes   = 20
)
