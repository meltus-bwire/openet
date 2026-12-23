package service

import (
	"errors"
	"testing"

	"github.com/meltus-bwire/openet/internal/testkit"
)

func TestReviewCompletion(test *testing.T) {
	first := `{"type":"finding","severity":"major","fileName":"file.js","startLine":8,"comment":"first"}` + "\n"
	for _, tc := range []struct {
		end    string
		err    error
		status string
	}{
		{`{"type":"complete","status":"review_completed","outcome":"completed"}`, nil, "Completed"},
		{`{"type":"complete","status":"review_completed","outcome":"failed"}`, nil, "Incomplete"},
		{`{"type":"complete","status":"review_completed","unreviewedFileCount":1}`, nil, "Incomplete"},
		{`{"type":"complete"}`, errors.New("interrupted"), "Incomplete"},
		{"", nil, "Incomplete"},
	} {
		report := ParseReview(first+tc.end, tc.err)
		if report.Status != tc.status || len(report.Items) != 1 || report.Items[0].Line != 8 {
			test.Fatalf("%+v", report)
		}
	}
	if ReviewerMatches("CodeRabbit", "fake-coderabbitai") || !ReviewerMatches("CodeRabbit", "coderabbitai[bot]") {
		test.Fatal("reviewer matching")
	}
}

func TestInlineNotes(test *testing.T) {
	raw := `[[{"user":{"login":"coderabbitai[bot]"},"path":"main.go","line":8,"commit_id":"new","original_commit_id":"new","body":"Current"},{"path":"main.go","line":8,"commit_id":"before","original_commit_id":"before","body":"Stale"},{"path":"main.go","line":9,"commit_id":"new","original_commit_id":"before","body":"Carried"}]]`
	items, err := InlineNotes(raw, "new")
	testkit.Check(test, err)
	if len(items) != 1 || items[0].Body != "Current" {
		test.Fatal("out of date findings")
	}

}
