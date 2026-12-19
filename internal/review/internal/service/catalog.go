package service

import (
	"strings"

	"github.com/meltus-bwire/openet/internal/review/internal/domain"
)

const botSuffix = "[bot]"

var reviewers = []domain.Reviewer{
	{Name: "You"},
	{
		Name:           "CodeRabbit",
		Accounts:       []string{"coderabbitai"},
		RequestComment: "@coderabbitai review",
		Local: &domain.LocalReview{
			Executable: "coderabbit",
			Arguments: func(base string) []string {
				return []string{"review", "--agent", "--committed", "--base-commit", base}
			},
			Parse:     ParseReview,
			SetupHint: "install the CodeRabbit CLI and run coderabbit auth login",
		},
	},
	{Name: "Greptile", Accounts: []string{"greptile-apps", "greptile"}},
	{Name: "Copilot", Accounts: []string{"copilot", "copilot-pull-request-reviewer"}},
}

// LookupReviewer finds a known reviewer by name.
// @param name the reviewer name stored in the workflow settings
// @returns the reviewer, and false when the name is a custom account.
func LookupReviewer(name string) (domain.Reviewer, bool) {
	for _, reviewer := range reviewers {
		if reviewer.Name == name {
			return reviewer, true
		}
	}
	return domain.Reviewer{}, false
}

// Reviewers lists every known reviewer.
// @returns the reviewers in display order.
func Reviewers() []domain.Reviewer {
	return append([]domain.Reviewer{}, reviewers...)
}

// ReviewerMatches reports whether a GitHub login belongs to the configured reviewer.
// @param tool the configured reviewer name
// @param login the GitHub account, with or without the [bot] suffix
// @returns true when the login is one of the reviewer's known accounts or equals a custom
// reviewer name.
func ReviewerMatches(tool, login string) bool {
	account := strings.ToLower(strings.TrimSuffix(login, botSuffix))
	if tool == "" {
		return false
	}
	if reviewer, known := LookupReviewer(tool); known {
		return reviewer.Owns(account)
	}
	return strings.EqualFold(account, strings.TrimSuffix(tool, botSuffix))
}
