package infrastructure

import (
	"slices"
	"strings"
	"testing"
)

func TestDraftPullRequestsSayTheOwnerHasNotReviewed(test *testing.T) {
	draft := createArguments("openet/bc-101-ab", "[BC-101] Add notes", "BC-101", true)
	if !slices.Contains(draft, "--draft") || !strings.Contains(draft[len(draft)-1], "has not reviewed") {
		test.Fatalf("draft arguments: %v", draft)
	}
	manual := createArguments("openet/bc-101-ab", "[BC-101] Add notes", "BC-101", false)
	if slices.Contains(manual, "--draft") || !strings.Contains(manual[len(manual)-1], "Review requested for BC-101") {
		test.Fatalf("manual arguments: %v", manual)
	}
	for _, arguments := range [][]string{draft, manual} {
		if strings.Join(arguments[:6], " ") != "pr create --head openet/bc-101-ab --title [BC-101] Add notes" {
			test.Fatalf("unexpected start: %v", arguments)
		}
	}
}
