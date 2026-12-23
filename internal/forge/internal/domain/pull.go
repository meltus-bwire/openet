package domain

import (
	"errors"
	"regexp"
	"slices"
	"strings"

	reviewapi "github.com/meltus-bwire/openet/internal/review/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

type Workflow struct {
	ReviewNew   bool   `json:"reviewNew,omitempty"`
	Correct     bool   `json:"correct,omitempty"`
	Reviewer    string `json:"reviewer"`
	Github      bool   `json:"github"`
	AutoPublish bool   `json:"autoPublish,omitempty"`
	AutoRevise  bool   `json:"autoRevise,omitempty"`
	PlanIssues  bool   `json:"planIssues,omitempty"`
	PlanSpecs   bool   `json:"planSpecs,omitempty"`
	SpecFolder  string `json:"specFolder,omitempty"`
}

// Check validates the review and GitHub settings against the installed tools.
// @param demo true for a simulated project
// @returns an error describing the first unsupported setting, or nil when the settings
// are valid.
func (workflow Workflow) Check(demo bool) error {
	if workflow.Correct && !workflow.ReviewNew {
		return errors.New("enable automatic reviews before automatic corrections")
	}
	reviewer, _ := reviewapi.LookupReviewer(workflow.Reviewer)
	if workflow.ReviewNew && (demo || reviewer.Local == nil || !shared.Installed(reviewer.Local.Executable)) {
		return errors.New("automatic review needs a reviewer with a local CLI, and that CLI installed")
	}
	if !shared.Valid(workflow.Reviewer, maximumReviewerCharacters) || strings.ContainsAny(workflow.Reviewer, "\r\n\t") {
		return errors.New("select a reviewer")
	}
	if workflow.Github && (demo || !shared.Installed(toolGh)) {
		return errors.New("GitHub sync requires the local GitHub CLI (gh)")
	}
	if workflow.AutoPublish && !workflow.Github {
		return errors.New("enable GitHub sync before automatic publishing")
	}
	if workflow.AutoRevise && !workflow.AutoPublish {
		return errors.New("enable automatic publishing before automatic revisions")
	}
	if workflow.PlanIssues && !workflow.Github {
		return errors.New("enable GitHub sync before creating issues for planned tasks")
	}
	if workflow.PlanSpecs && !workflow.Github {
		return errors.New("enable GitHub sync before publishing technical specs")
	}
	if !folderPattern.MatchString(workflow.SpecsFolder()) || strings.Contains(workflow.SpecsFolder(), "..") || slices.Contains(strings.Split(strings.ToLower(workflow.SpecsFolder()), "/"), folderGit) {
		return errors.New("the spec folder must be a path inside the repository, such as " + defaultSpecFolder)
	}
	return nil
}

var folderPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+){0,7}$`)

// SpecsFolder names the repository folder that receives technical specs.
// @returns the configured folder, or the default when none is set.
func (workflow Workflow) SpecsFolder() string {
	if workflow.SpecFolder == "" {
		return defaultSpecFolder
	}
	return workflow.SpecFolder
}

type Pull struct {
	Revision    string              `json:"-"`
	Inline      []reviewapi.Finding `json:"inline,omitempty"`
	InlineError bool                `json:"inlineError,omitempty"`
	Stale       bool                `json:"stale,omitempty"`
	Number      int                 `json:"number"`
	State       string              `json:"state"`
	Branch      string              `json:"branch"`
	URL         string              `json:"url"`
	Checks      string              `json:"checks"`
	Decision    string              `json:"decision"`
	Notes       string              `json:"notes,omitempty"`
	Conflict    bool                `json:"conflict"`
	Matched     bool                `json:"matched"`
}

// Summary builds the compact form of the pull request sent with every dashboard poll.
// @returns a map with the number, decision, conflict flag, state and revision, or nil for
// a nil receiver.
func (pull *Pull) Summary() any {
	if pull == nil {
		return nil
	}
	return map[string]any{keyNumber: pull.Number, keyDecision: pull.Decision, keyConflict: pull.Conflict, keyState: pull.State, keyRevision: pull.Revision}
}

type Remark struct {
	Key  string
	Text string
}

type reviewBody struct {
	ID          string
	Author      struct{ Login string }
	Body, State string
	Commit      struct{ Oid string }
}

type PullData struct {
	Number                                                                int
	Title, HeadRefName, HeadRefOid, State, URL, ReviewDecision, Mergeable string
	StatusCheckRollup                                                     []struct{ Conclusion, Status, State string }
	Reviews, Comments                                                     []reviewBody
}

// RequestedChanges collects what trusted accounts asked to be changed on the current commit.
// @param trusted reports whether a GitHub login's reviews count
// @returns one remark per change-request review a trusted account made on the head commit,
// with a key that identifies the review and a line that names the account, using a
// placeholder for a review that has no text, or nil when there is none.
func (pullData PullData) RequestedChanges(trusted func(login string) bool) []Remark {
	var requests []Remark
	for _, review := range pullData.Reviews {
		if review.State != reviewChangesRequested || review.Commit.Oid != pullData.HeadRefOid || !trusted(review.Author.Login) {
			continue
		}
		body := strings.TrimSpace(review.Body)
		if body == "" {
			body = "See the inline comments."
		}
		requests = append(requests, Remark{Key: review.key(), Text: review.Author.Login + " requested changes: " + shared.Limit(body, maximumBodyBytes)})
	}
	return requests
}

// Remarks collects what trusted accounts wrote in comment reviews on the current commit.
// @param trusted reports whether a GitHub login's reviews count
// @returns one remark per comment review with text that a trusted account made on the head
// commit, with a key that identifies the review and a line that names the account, or nil
// when there is none.
func (pullData PullData) Remarks(trusted func(login string) bool) []Remark {
	var remarks []Remark
	for _, review := range pullData.Reviews {
		body := strings.TrimSpace(review.Body)
		if review.State != reviewCommented || review.Commit.Oid != pullData.HeadRefOid || body == "" || !trusted(review.Author.Login) {
			continue
		}
		remarks = append(remarks, Remark{Key: review.key(), Text: review.Author.Login + " commented: " + shared.Limit(body, maximumBodyBytes)})
	}
	return remarks
}

func (review reviewBody) key() string {
	if review.ID != "" {
		return keyReviewPrefix + review.ID
	}
	return keyReviewPrefix + review.Author.Login + "@" + review.Commit.Oid + ":" + review.State + ":" + review.Body
}

// Summary converts a pull request listed by the GitHub CLI into the stored form.
// @param tool the configured reviewer name used to flag matching feedback
// @returns the pull request with its checks, decision, conflict flag and collected notes.
func (pullData PullData) Summary(tool string) Pull {
	pull := Pull{Number: pullData.Number, Branch: pullData.HeadRefName, State: pullData.State, URL: pullData.URL, Conflict: pullData.Mergeable == mergeableCONFLICTING, Decision: "Review required", Checks: "No checks"}
	switch pullData.ReviewDecision {
	case reviewDecisionAPPROVED:
		pull.Decision = decisionApproved
	case reviewDecisionCHANGESREQUESTED:
		pull.Decision = "Changes requested"
	}
	if len(pullData.StatusCheckRollup) > 0 {
		pull.Checks = checksPassing
	}
	for _, entry := range pullData.StatusCheckRollup {
		switch entry.Conclusion + entry.State {
		case checkSuccess, checkSkipped, checkNeutral:
		case "", checkPending, checkExpected:
			pull.Checks = checksPending
		default:
			pull.Checks = checksFailed
		}
		if pull.Checks == checksFailed {
			break
		}
	}
	for _, list := range [][]reviewBody{pullData.Reviews, pullData.Comments} {
		for _, currentReviewBody := range list {
			if reviewapi.ReviewerMatches(tool, currentReviewBody.Author.Login) {
				pull.Matched = true
			}
			if currentReviewBody.Body != "" {
				pull.Notes += currentReviewBody.Author.Login + " · " + shared.Limit(currentReviewBody.Body, maximumBodyBytes) + "\n"
			}
		}
	}
	if len(pull.Notes) > maximumNotesLength {
		pull.Notes = shared.Limit(pull.Notes, maximumNotesBytes)
	}
	return pull
}
