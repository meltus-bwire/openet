package domain

import "slices"

type LocalReview struct {
	Executable string
	Arguments  func(base string) []string
	Parse      func(output string, runErr error) Report
	SetupHint  string
}

type Reviewer struct {
	Name           string
	Accounts       []string
	Local          *LocalReview
	RequestComment string
}

type ReviewerSummary struct {
	Name           string `json:"name"`
	Local          bool   `json:"local"`
	Executable     string `json:"executable"`
	SetupHint      string `json:"setupHint"`
	RequestComment string `json:"requestComment"`
}

// Owns reports whether a GitHub account belongs to the reviewer.
// @param account the lower-case GitHub login without a bot suffix
// @returns true when the account is one of the reviewer's known accounts.
func (reviewer Reviewer) Owns(account string) bool {
	return slices.Contains(reviewer.Accounts, account)
}

// Summarize reduces the reviewer to the fields the dashboard may see.
// @returns the summary.
func (reviewer Reviewer) Summarize() ReviewerSummary {
	summary := ReviewerSummary{Name: reviewer.Name, RequestComment: reviewer.RequestComment}
	if reviewer.Local != nil {
		summary.Local = true
		summary.Executable = reviewer.Local.Executable
		summary.SetupHint = reviewer.Local.SetupHint
	}
	return summary
}
