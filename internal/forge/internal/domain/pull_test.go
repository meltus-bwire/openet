package domain

import (
	"strings"
	"testing"
)

func TestPullSummary(test *testing.T) {
	pullData := PullData{Number: 20, Mergeable: "CONFLICTING", ReviewDecision: "CHANGES_REQUESTED", State: "OPEN"}
	msg := reviewBody{Body: "Please add tests."}
	msg.Author.Login = "coderabbitai[bot]"
	pullData.Reviews = []reviewBody{msg}
	pull := pullData.Summary("CodeRabbit")
	if !pull.Matched || !pull.Conflict || pull.Decision != "Changes requested" || !strings.Contains(pull.Notes, "tests") {
		test.Fatal("missed review state")
	}
}
