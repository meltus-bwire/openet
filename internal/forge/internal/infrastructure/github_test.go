package infrastructure

import (
	"slices"
	"strings"
	"testing"
)

func TestDraftPullRequestsSayTheOwnerHasNotReviewed(test *testing.T) {
	draft := createArguments("openet/bc-101-ab", "[BC-101] Add notes", "BC-101", true, 0)
	if !slices.Contains(draft, "--draft") || !strings.Contains(draft[len(draft)-1], "has not reviewed") {
		test.Fatalf("draft arguments: %v", draft)
	}
	manual := createArguments("openet/bc-101-ab", "[BC-101] Add notes", "BC-101", false, 0)
	if slices.Contains(manual, "--draft") || !strings.Contains(manual[len(manual)-1], "Review requested for BC-101") {
		test.Fatalf("manual arguments: %v", manual)
	}
	for _, arguments := range [][]string{draft, manual} {
		if strings.Join(arguments[:6], " ") != "pr create --head openet/bc-101-ab --title [BC-101] Add notes" {
			test.Fatalf("unexpected start: %v", arguments)
		}
	}
}

func TestPullRequestClosesTheIssueOfItsTask(test *testing.T) {
	for _, draft := range []bool{true, false} {
		arguments := createArguments("openet/bc-101-ab", "[BC-101] Add notes", "BC-101", draft, 12)
		if !strings.HasSuffix(arguments[len(arguments)-1], "\n\nCloses #12") {
			test.Fatalf("the body does not close the issue: %v", arguments)
		}
	}
}

func TestNewIssueIsReadFromTheAddressGhPrints(test *testing.T) {
	number, url, err := issueCreated("Creating issue in acme/app\n\nhttps://github.com/acme/app/issues/34\n")
	if err != nil || number != 34 || url != "https://github.com/acme/app/issues/34" {
		test.Fatalf("number=%d url=%q err=%v", number, url, err)
	}
	for _, output := range []string{"", "done", "https://github.com/acme/app/pull/34", "https://example.com/acme/app/issues/34", "https://github.com/acme/app/issues/x"} {
		if _, _, failure := issueCreated(output); failure == nil {
			test.Fatalf("accepted %q", output)
		}
	}
}
