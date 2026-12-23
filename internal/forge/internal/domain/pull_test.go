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

func TestAutomaticPublishingNeedsGitHubSync(test *testing.T) {
	if err := (Workflow{Reviewer: "You", AutoPublish: true}).Check(false); err == nil {
		test.Fatal("automatic publishing was accepted without GitHub sync")
	}
	if err := (Workflow{Reviewer: "You"}).Check(false); err != nil {
		test.Fatalf("plain settings were rejected: %v", err)
	}
}

func TestAutomaticRevisionsNeedAutomaticPublishing(test *testing.T) {
	if err := (Workflow{Reviewer: "You", Github: true, AutoRevise: true}).Check(false); err == nil {
		test.Fatal("automatic revisions were accepted without automatic publishing")
	}
}

func TestPlanIssuesNeedGitHubSync(test *testing.T) {
	if err := (Workflow{Reviewer: "You", PlanIssues: true}).Check(false); err == nil {
		test.Fatal("issues for planned tasks were accepted without GitHub sync")
	}
}
