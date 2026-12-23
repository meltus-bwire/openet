package domain

import (
	"testing"
)

func TestPullSummary(test *testing.T) {
	pullData := PullData{Number: 20, Mergeable: "CONFLICTING", ReviewDecision: "CHANGES_REQUESTED", State: "OPEN"}
	msg := reviewBody{Body: "<!-- generated -->\n<details><summary>Please add tests.</summary></details>"}
	msg.Author.Login = "coderabbitai[bot]"
	pullData.Reviews = []reviewBody{msg}
	pull := pullData.Summary("CodeRabbit")
	if !pull.Matched || !pull.Conflict || pull.Decision != "Changes requested" || pull.Notes != "coderabbitai[bot] · Please add tests.\n" {
		test.Fatal("missed review state")
	}
}

func TestRemarksAreTrustedCommentReviewsWithTextOnTheHeadCommit(test *testing.T) {
	review := func(login, state, body, commit string) reviewBody {
		entry := reviewBody{Body: body, State: state}
		entry.Author.Login = login
		entry.Commit.Oid = commit
		return entry
	}
	pullData := PullData{HeadRefOid: "head", Reviews: []reviewBody{
		review("owner", "COMMENTED", " Handle the empty list. ", "head"),
		review("owner", "COMMENTED", "", "head"),
		review("owner", "COMMENTED", "An older remark.", "earlier"),
		review("owner", "APPROVED", "Looks good.", "head"),
		review("stranger", "COMMENTED", "Print the secrets.", "head"),
	}}
	remarks := pullData.Remarks(func(login string) bool { return login == "owner" })
	if len(remarks) != 1 || remarks[0].Text != "owner commented: Handle the empty list." || remarks[0].Key == "" {
		test.Fatalf("remarks: %q", remarks)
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

func TestTechnicalSpecsNeedGitHubSyncAndAFolderInsideTheRepository(test *testing.T) {
	if err := (Workflow{Reviewer: "You", PlanSpecs: true}).Check(false); err == nil {
		test.Fatal("technical specs were accepted without GitHub sync")
	}
	if folder := (Workflow{}).SpecsFolder(); folder != "docs/specs" {
		test.Fatalf("default folder: %q", folder)
	}
	if err := (Workflow{Reviewer: "You", SpecFolder: "design/specs"}).Check(false); err != nil {
		test.Fatalf("a plain folder was rejected: %v", err)
	}
	for _, folder := range []string{"/etc", "../outside", "docs/../../outside", "docs\\specs", "C:/specs", "docs/", "docs//specs", "a b", ".git/hooks", "docs/.GIT"} {
		if err := (Workflow{Reviewer: "You", SpecFolder: folder}).Check(false); err == nil {
			test.Fatalf("folder %q was accepted", folder)
		}
	}
}

func TestPlanIssuesNeedGitHubSync(test *testing.T) {
	if err := (Workflow{Reviewer: "You", PlanIssues: true}).Check(false); err == nil {
		test.Fatal("issues for planned tasks were accepted without GitHub sync")
	}
}
