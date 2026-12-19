package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewCompletion(t *testing.T) {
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
		r := parseReview(first+tc.end, tc.err)
		if r.Status != tc.status || len(r.Items) != 1 || r.Items[0].Line != 8 {
			t.Fatalf("%+v", r)
		}
	}
	if reviewerMatches("CodeRabbit", "fake-coderabbitai") || !reviewerMatches("CodeRabbit", "coderabbitai[bot]") {
		t.Fatal("reviewer matching")
	}
}
func TestPRNotesAndGuards(t *testing.T) {
	raw := `[[{"user":{"login":"coderabbitai[bot]"},"path":"main.go","line":8,"commit_id":"new","body":"Current"},{"path":"main.go","line":8,"commit_id":"before","body":"Stale"}]]`
	items, err := inlineNotes(raw, "new")
	check(t, err)
	if len(items) != 1 || items[0].Body != "Current" {
		t.Fatal("out of date findings")
	}
	p := simulator(true)
	defer p.close()
	if p.github(context.Background(), "rabbit-pr", "BC-103") == nil {
		t.Fatal("preview allowed a GitHub request")
	}
	if _, err = p.apply(command{Action: "review-cli", Key: key("BC-103")}); err == nil {
		t.Fatal("demo invoked local review")
	}
}
func TestIsolatedAgentDoesNotFallBack(t *testing.T) {
	p, _, _ := fixture(t)
	a := *p.agent(2)
	a.Sandbox = Sandbox{Mode: "sbx", Network: "policy"}
	dir := t.TempDir()
	// The fixture provider would write notes.txt if invoked on the host.
	t.Setenv("PATH", filepath.Dir(filepath.Dir(p.root))+"-no-runtime")
	_, err := provider(context.Background(), a, dir, "test", true, func(string) {})
	if err == nil || !strings.Contains(err.Error(), "install sbx") {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(dir, "notes.txt")); !os.IsNotExist(err) {
		t.Fatal("ran host provider")
	}
}
