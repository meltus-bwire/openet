package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/meltus-bwire/openet/internal/review/internal/domain"
)

func withCatalog(test *testing.T) {
	test.Helper()
	original := reviewers
	test.Cleanup(func() { reviewers = original })
}

func TestRegisterAddsACustomReviewerToTheCatalog(test *testing.T) {
	withCatalog(test)
	err := Register([]domain.Definition{{
		Name:           "Semgrep",
		Accounts:       []string{"semgrep-app"},
		RequestComment: "@semgrep review",
		Local:          &domain.LocalDefinition{Executable: "semgrep", Arguments: []string{"scan", "--sarif", "--baseline-commit", "{base}"}, Format: "sarif"},
	}})
	if err != nil {
		test.Fatal(err)
	}
	reviewer, known := LookupReviewer("Semgrep")
	if !known || reviewer.Local == nil || !ReviewerMatches("Semgrep", "semgrep-app[bot]") {
		test.Fatalf("custom reviewer not usable: %+v", reviewer)
	}
	if got := strings.Join(reviewer.Local.Arguments("abc123"), " "); got != "scan --sarif --baseline-commit abc123" {
		test.Fatalf("base commit not filled in: %s", got)
	}
	if summary := reviewer.Summarize(); !summary.Local || summary.SetupHint == "" || summary.RequestComment != "@semgrep review" {
		test.Fatalf("unexpected summary %+v", summary)
	}
}

func TestRegisterRejectsInvalidDefinitionsAndAddsNothing(test *testing.T) {
	withCatalog(test)
	valid := domain.Definition{Name: "Linter", Local: &domain.LocalDefinition{Executable: "lint", Format: "text"}}
	for label, broken := range map[string]domain.Definition{
		"blank name":       {Name: " ", Accounts: []string{"bot"}},
		"built-in name":    {Name: "coderabbit", Accounts: []string{"bot"}},
		"unknown format":   {Name: "Tool", Local: &domain.LocalDefinition{Executable: "tool", Format: "xml"}},
		"no executable":    {Name: "Tool", Local: &domain.LocalDefinition{Format: "text"}},
		"upper account":    {Name: "Tool", Accounts: []string{"Bot"}},
		"nothing to do":    {Name: "Tool"},
		"multi-line reply": {Name: "Tool", Accounts: []string{"bot"}, RequestComment: "a\nb"},
	} {
		before := len(reviewers)
		if err := Register([]domain.Definition{valid, broken}); err == nil {
			test.Errorf("%s: accepted", label)
		}
		if len(reviewers) != before {
			test.Fatalf("%s: a rejected file still changed the catalog", label)
		}
	}
	if err := Register([]domain.Definition{valid, valid}); err == nil {
		test.Error("a duplicate name was accepted")
	}
}

func TestTextFormatTreatsAFailingExitAsIssues(test *testing.T) {
	read := textFormat("Linter")
	clean := read("all good\n", nil)
	if clean.Status != domain.ReportCompleted || len(clean.Items) != 0 || clean.Message != "all good" {
		test.Fatalf("clean run: %+v", clean)
	}
	if silent := read("", nil); silent.Message != "No findings." {
		test.Fatalf("silent clean run: %+v", silent)
	}
	issues := read("main.go:3 unused variable\n", errors.New("exit status 1"))
	if issues.Status != domain.ReportCompleted || len(issues.Items) != 1 || issues.Items[0].Author != "Linter" || issues.Items[0].Body != "main.go:3 unused variable" {
		test.Fatalf("issues: %+v", issues)
	}
	if broken := read("", errors.New("exit status 2")); broken.Status != domain.ReportIncomplete {
		test.Fatalf("a tool that fails without output must not count as a review: %+v", broken)
	}
}

func TestSarifFormatReadsFindingsPerFileAndLine(test *testing.T) {
	read := sarifFormat("Semgrep")
	log := `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"semgrep"}},"results":[
		{"ruleId":"go.sql-injection","level":"error","message":{"text":"Query built from input"},
		 "locations":[{"physicalLocation":{"artifactLocation":{"uri":"./api/users.go"},"region":{"startLine":42}}}]},
		{"ruleId":"go.todo","level":"note","message":{"text":"Leftover note"}}]}]}`
	report := read(log, errors.New("exit status 1"))
	if report.Status != domain.ReportCompleted || len(report.Items) != 2 {
		test.Fatalf("%+v", report)
	}
	first := report.Items[0]
	if first.Path != "api/users.go" || first.Line != 42 || first.Severity != "error" || first.Author != "Semgrep" || !strings.Contains(first.Body, "go.sql-injection") || !strings.Contains(first.Body, "Query built from input") {
		test.Fatalf("first finding: %+v", first)
	}
	if empty := read(`{"runs":[{"results":[]}]}`, nil); empty.Status != domain.ReportCompleted || len(empty.Items) != 0 || empty.Message != "No findings." {
		test.Fatalf("empty log: %+v", empty)
	}
	if invalid := read("not json", nil); invalid.Status != domain.ReportIncomplete {
		test.Fatalf("invalid output must not count as a review: %+v", invalid)
	}
	var many strings.Builder
	many.WriteString(`{"runs":[{"results":[`)
	for index := 0; index < 70; index++ {
		if index > 0 {
			many.WriteString(",")
		}
		many.WriteString(`{"ruleId":"rule","message":{"text":"finding"}}`)
	}
	many.WriteString(`]}]}`)
	if capped := read(many.String(), nil); len(capped.Items) != 60 || capped.Message == "" {
		test.Fatalf("findings must be capped with a notice: %d %q", len(capped.Items), capped.Message)
	}
}
