package service

const (
	chatWaitMilliseconds      = 800
	decisionAccept            = "accept"
	localMessagesInPrompt     = 3
	localMessagesScanned      = 8
	localTasksInPrompt        = 8
	maximumDetailsLength      = 6000
	maximumFactsBytes         = 380
	maximumLastBytes          = 400
	maximumLocalMessageBytes  = 150
	maximumLocalQuestionBytes = 880
	maximumPromptMessageBytes = 1500
	maximumReplyCharacters    = 12000
	maximumSampleDetailsBytes = 1200
	maximumSpecCharacters     = 20000
	maximumSampleTitleBytes   = 75
	maximumTasksLength        = 12
	maximumTitleCharacters    = 120
	recentMessagesInPrompt    = 8
	recentMessagesScanned     = 24
	recentTasksInPrompt       = 24
	samplePlanSize            = 2
	specRequest               = "\n" + `When you propose tasks, also add "spec":{"title":"short title","body":"Markdown"} to the JSON: a technical specification of the whole change that covers the goal, the scope and what is out of scope, the design, the affected files and how the result is verified. Leave it out for conversation.`
	whoUser                   = "User"
)
