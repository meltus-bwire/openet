package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"time"
)

type Workflow struct {
	ReviewNew bool   `json:"reviewNew,omitempty"`
	Correct   bool   `json:"correct,omitempty"`
	Reviewer  string `json:"reviewer"`
	Github    bool   `json:"github"`
}

func (w Workflow) check(demo bool) error {
	if w.Correct && !w.ReviewNew {
		return errors.New("enable automatic reviews before automatic corrections")
	}
	if w.ReviewNew && (demo || w.Reviewer != "CodeRabbit" || !installed("coderabbit")) {
		return errors.New("automatic review needs a local CodeRabbit CLI and CodeRabbit as the reviewer")
	}
	if !valid(w.Reviewer, 64) || strings.ContainsAny(w.Reviewer, "\r\n\t") {
		return errors.New("select a reviewer")
	}
	if w.Github && (demo || !installed("gh")) {
		return errors.New("GitHub sync requires the local GitHub CLI (gh)")
	}
	return nil
}

type Pull struct {
	revision    string
	Inline      []Finding `json:"inline,omitempty"`
	InlineError bool      `json:"inlineError,omitempty"`
	Stale       bool      `json:"stale,omitempty"`
	Number      int       `json:"number"`
	State       string    `json:"state"`
	Branch      string    `json:"branch"`
	URL         string    `json:"url"`
	Checks      string    `json:"checks"`
	Decision    string    `json:"decision"`
	Notes       string    `json:"notes,omitempty"`
	Conflict    bool      `json:"conflict"`
	Matched     bool      `json:"matched"`
}

// Omit large comment bodies from each long poll. The UI uses the revision
// to reload full task details only when the PR itself changes.
func (r *Pull) summary() any {
	if r == nil {
		return nil
	}
	return map[string]any{"number": r.Number, "decision": r.Decision, "conflict": r.Conflict, "state": r.State, "revision": r.revision}
}

type reviewBody struct {
	Author      struct{ Login string }
	Body, State string
}
type prData struct {
	Number                                                                int
	Title, HeadRefName, HeadRefOid, State, URL, ReviewDecision, Mergeable string
	StatusCheckRollup                                                     []struct{ Conclusion, Status, State string }
	Reviews, Comments                                                     []reviewBody
}

func (d prData) summary(tool string) Pull {
	r := Pull{Number: d.Number, Branch: d.HeadRefName, State: d.State, URL: d.URL, Conflict: d.Mergeable == "CONFLICTING", Decision: "Review required", Checks: "No checks"}
	switch d.ReviewDecision {
	case "APPROVED":
		r.Decision = "Approved"
	case "CHANGES_REQUESTED":
		r.Decision = "Changes requested"
	}
	if len(d.StatusCheckRollup) > 0 {
		r.Checks = "Passing"
	}
	for _, c := range d.StatusCheckRollup {
		switch c.Conclusion + c.State {
		case "SUCCESS", "SKIPPED", "NEUTRAL":
		case "", "PENDING", "EXPECTED":
			r.Checks = "Pending"
		default:
			r.Checks = "Failed"
		}
		if r.Checks == "Failed" {
			break
		}
	}
	for _, list := range [][]reviewBody{d.Reviews, d.Comments} {
		for _, c := range list {
			if reviewerMatches(tool, c.Author.Login) {
				r.Matched = true
			}
			if c.Body != "" {
				r.Notes += c.Author.Login + " · " + limit(c.Body, 900) + "\n"
			}
		}
	}
	if len(r.Notes) > 5400 {
		r.Notes = limit(r.Notes, 5400)
	}
	return r
}
func cliAt(ctx context.Context, dir, name string, argv ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, argv...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "GIT_TERMINAL_PROMPT=0")
	prepareProcess(cmd)
	cmd.WaitDelay = 2 * time.Second
	o, e := &capped{max: 4 << 20}, &capped{max: 1400}
	cmd.Stdout = o
	cmd.Stderr = e
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s: %w %s", name, err, e.buf.String())
	}
	if o.cut {
		return "", errors.New("GitHub response too large")
	}
	return strings.TrimSpace(o.buf.String()), nil
}

// Explicit local opt-in. Never run a command or a model prompt from a review comment.
// Fetch outside the project lock. Only a matching reviewed commit may close a task.
func (p *Project) github(ctx context.Context, action, id string) error {
	p.mu.Lock()
	if p.demo || !p.Workflow.Github || p.failure != nil || p.closing || p.syncing {
		p.mu.Unlock()
		return errors.New("enable GitHub in Workflow or wait for the current sync")
	}
	var branch, title, commit string
	var number int
	var url string
	pending := map[string]bool{}
	for _, t := range p.Tasks {
		if t.State == "review" && t.Commit != "" {
			pending[t.Commit] = true
		}
	}
	if action == "rabbit-pr" {
		t := p.task(id)
		if t == nil || t.State != "review" || t.PR == nil || t.PR.State != "OPEN" || t.PR.Stale || t.Requested || t.Commit == "" || p.Workflow.Reviewer != "CodeRabbit" || t.PR.Number <= 0 || !strings.HasPrefix(t.PR.URL, "https://github.com/") {
			p.mu.Unlock()
			return errors.New("choose CodeRabbit and an open, current PR that has not been requested")
		}
		number, commit, url = t.PR.Number, t.Commit, t.PR.URL
	}
	if action == "publish" {
		t := p.task(id)
		if t == nil || t.State != "review" || t.PR != nil || t.Commit == "" || t.Commit == t.Base || !strings.HasPrefix(t.Branch, "bitcrew/") {
			p.mu.Unlock()
			return errors.New("select an unpublished branch with changes")
		}
		branch, title, commit = t.Branch, "["+t.ID+"] "+t.Title, t.Commit
		if prev := p.task(t.Previous); prev != nil && prev.PR != nil && prev.PR.State == "OPEN" && strings.HasPrefix(prev.PR.Branch, "bitcrew/") {
			branch = prev.PR.Branch
		}
	}
	p.syncing = true
	root := p.root
	p.workers.Add(1)
	p.mu.Unlock()
	defer func() { p.mu.Lock(); p.syncing = false; p.mu.Unlock(); p.workers.Done() }()
	ctx, cancel := context.WithTimeout(ctx, 27*time.Second)
	defer cancel()
	gh := func(argv ...string) (string, error) { return cliAt(ctx, root, "gh", argv...) }
	if action == "rabbit-pr" {
		n := fmt.Sprint(number)
		raw, e := gh("pr", "view", n, "--json", "headRefOid,state,url")
		var head prData
		if e != nil || json.Unmarshal([]byte(raw), &head) != nil || head.State != "OPEN" || head.HeadRefOid != commit || head.URL != url {
			return errors.New("GitHub PR changed or unavailable. Sync PRs and check the latest head.")
		}
		if _, e = gh("pr", "comment", url, "--body", "@coderabbitai review"); e != nil {
			return e
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		t := p.task(id)
		t.Requested = true
		p.event(t.Agent, id+" · Requested CodeRabbit review on PR #"+n)
		return p.save()
	}
	if action == "publish" {
		remote, e := cliAt(ctx, root, "git", "remote", "get-url", "--push", "origin")
		if e != nil {
			return e
		}
		repo := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(remote, "git@github.com:"), "https://github.com/"), ".git")
		if !strings.HasPrefix(remote, "git@github.com:") && !strings.HasPrefix(remote, "https://github.com/") || strings.Count(repo, "/") != 1 {
			return errors.New("expected a GitHub origin")
		}
		target, e := gh("repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner")
		if e != nil || !strings.EqualFold(repo, target) {
			return errors.New("gh repository must match the origin push URL")
		}
		existing, e := gh("pr", "list", "--head", branch, "--state", "open", "--json", "number")
		if e != nil {
			return e
		}
		if _, e = cliAt(ctx, root, "git", "push", "origin", commit+":refs/heads/"+branch); e != nil {
			return e
		}
		if existing == "[]" {
			if _, e = gh("pr", "create", "--head", branch, "--title", title, "--body", "Review requested for "+id+"."); e != nil {
				return fmt.Errorf("branch pushed, PR creation failed: %w", e)
			}
		}
	}
	data, err := gh("pr", "list", "--state", "all", "--limit", "60", "--json", "number,title,state,url,headRefName,headRefOid,mergeable,reviewDecision,statusCheckRollup,reviews,comments")
	if err != nil {
		return err
	}
	var list []prData
	if err = json.Unmarshal([]byte(data), &list); err != nil {
		return err
	}
	notes := make(map[int][]Finding)
	unread := make(map[int]bool)
	for _, d := range list {
		if !pending[d.HeadRefOid] || d.Number <= 0 {
			continue
		}
		raw, e := gh("api", "--paginate", "--slurp", fmt.Sprintf("repos/{owner}/{repo}/pulls/%d/comments?per_page=100", d.Number))
		if e == nil {
			notes[d.Number], e = inlineNotes(raw, d.HeadRefOid)
		}
		unread[d.Number] = e != nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.Workflow.Github || p.closing {
		return nil
	}
	changed := false
	for _, t := range p.Tasks {
		if t.State != "review" || t.Commit == "" {
			continue
		}
		for _, d := range list {
			if t.PR != nil && d.Number == t.PR.Number && d.HeadRefOid != t.Commit && !t.PR.Stale {
				t.PR.Stale = true
				t.PR.revision = nonce()
				changed = true
			}
			if d.HeadRefOid != t.Commit || !(d.HeadRefName == t.Branch || strings.HasPrefix(d.Title, "["+t.ID+"]") || d.HeadRefName == branch && id == t.ID || t.PR != nil && t.PR.Number == d.Number || p.revises(t, d.Number)) {
				continue
			}
			info := d.summary(p.Workflow.Reviewer)
			info.Inline = notes[d.Number]
			info.InlineError = unread[d.Number]
			if info.InlineError && t.PR != nil && t.PR.Number == d.Number {
				info.Inline = t.PR.Inline
			}
			for _, note := range info.Inline {
				if reviewerMatches(p.Workflow.Reviewer, note.Author) {
					info.Matched = true
				}
			}
			if t.PR != nil {
				info.revision = t.PR.revision
			}
			if !reflect.DeepEqual(t.PR, &info) {
				info.revision = nonce()
				changed = true
				t.PR = &info
				event := fmt.Sprintf("%s · PR #%d · %s · %s", t.ID, d.Number, info.Decision, info.Checks)
				if info.State == "MERGED" {
					t.State = "done"
					p.reportTask(t)
					event = fmt.Sprintf("%s merged · PR #%d", t.ID, d.Number)
				} else if info.Conflict {
					event += " · Merge conflict"
				}
				p.event(t.Agent, event)
				if info.Decision == "Approved" || info.State == "MERGED" || info.Conflict {
					p.say(t.Agent, event).Task = t.ID
				}
			}
			break
		}
	}
	if changed {
		if e := p.save(); e != nil {
			return e
		}
		p.schedule()
		return p.failure
	}
	return nil
}
func (p *Project) revises(t *Task, number int) bool {
	previous := p.task(t.Previous)
	return previous != nil && previous.PR != nil && previous.PR.Number == number
}
