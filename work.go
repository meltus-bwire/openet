package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

func identity(a Agent) string {
	return "You are " + a.Name + ", the " + a.Role + ".\n" + a.Instructions + "\n"
}
func (p *Project) prompt(a Agent, body string) (string, []int) {
	var team []string
	var ids []int
	for _, b := range p.Agents {
		if !b.Lead || len(p.Agents) == 1 {
			ids = append(ids, b.ID)
			team = append(team, fmt.Sprintf("%d: %s, %s, %s", b.ID, b.Name, b.Role, b.Access))
		}
	}
	var recent []string
	for _, m := range p.Messages[max(0, len(p.Messages)-24):] {
		if m.Room != "" {
			continue
		}
		recent = append(recent, fmt.Sprintf("%d: %s", m.Agent, limit(m.Body, 1500)))
	}
	recent = recent[max(0, len(recent)-8):]
	for _, t := range p.Tasks[max(0, len(p.Tasks)-24):] {
		recent = append(recent, fmt.Sprintf("%d %s %s", t.Agent, t.State, t.Title))
	}
	h, _ := json.Marshal(recent)
	s := identity(a) + "Read-only chat. Do not modify files. Recent team messages and tasks:\n" + string(h)
	if a.Lead {
		s += "\nWorkers with ID, name, role, access:\n" + strings.Join(team, "\n") + "\n" + `Respond with JSON {"reply":"answer","tasks":[{"agent":2,"title":"task","details":"assignment"}]}. Only propose independent tasks (up to 12) for actual worker IDs. Each will start from HEAD, read access cannot edit. Use an empty array for conversation. Do not implement tasks.`
	}
	return s + "\nUser message:\n" + body, ids
}
func parsePlan(s string, ids []int) (string, []Assignment) {
	var obj struct {
		Reply string
		Tasks []Assignment
	}
	txt := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(s), "```json"), "```"), "```"))
	if json.Unmarshal([]byte(txt), &obj) != nil || !valid(obj.Reply, 12000) || len(obj.Tasks) > 12 {
		return s, nil
	}
	for _, t := range obj.Tasks {
		found := false
		for _, id := range ids {
			if t.Agent == id {
				found = true
			}
		}
		if !found || !valid(t.Title, 120) || len([]rune(t.Details)) > 6000 {
			return s, nil
		}
	}
	return obj.Reply, obj.Tasks
}

func delay(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
func (p *Project) chat(ctx context.Context, a Agent, m *Message, prompt, body string, ids []int) {
	var reply string
	var plan []Assignment
	var err error
	if p.demo && localDialogue.File != "" {
		p.mu.Lock()
		assignment := p.ownAssignment(a.ID)
		var facts []string
		for _, task := range p.Tasks[max(0, len(p.Tasks)-8):] {
			if owner := p.agent(task.Agent); owner != nil {
				facts = append(facts, owner.Name+" · "+task.Title+" · "+task.State)
			}
		}
		var last []string
		for _, entry := range p.Messages[max(0, len(p.Messages)-8):] {
			if entry.ID == m.ID || entry.Pending || entry.Body == body {
				continue
			}
			who := "User"
			if from := p.agent(entry.Agent); from != nil {
				who = from.Name
			}
			last = append(last, who+": "+limit(entry.Body, 150))
		}
		p.mu.Unlock()
		reply, err = generateLine(ctx, identityShort(a)+"Team: "+limit(strings.Join(facts, " | "), 380)+"\nRecent discussion: "+limit(strings.Join(last[max(0, len(last)-3):], "\n"), 400)+"\n"+assignment+"\nYour teammate asks: "+limit(body, 880)+"\nReply in first person with a concrete example in one or two natural sentences. Never claim to have run commands.")
		if a.Lead && err == nil {
			lower := strings.ToLower(strings.TrimSpace(body))
			for _, verb := range []string{"plan ", "build ", "implement ", "design ", "add ", "fix ", "test "} {
				if strings.HasPrefix(lower, verb) {
					for i, id := range ids[:min(2, len(ids))] {
						plan = append(plan, Assignment{id, []string{"Implement · ", "Test · "}[i] + shortTitle(body), limit(body, 1200)})
					}
					break
				}
			}
		}
	} else if p.demo {
		err = delay(ctx, 800*time.Millisecond)
		reply = "I’m in demo mode. Assign a task to simulate a worktree run."
		if a.Lead {
			reply = "I’ve drafted a sample plan for “" + limit(body, 75) + "”. Check the assignments before starting."
			for i, id := range ids[:min(2, len(ids))] {
				plan = append(plan, Assignment{id, []string{"Implement · ", "Test · "}[i] + limit(body, 75), []string{"Build and verify the requested change.", "Prepare independent test coverage."}[i]})
			}
		}
	} else {
		doc, e := p.agentContext(a)
		if e != nil {
			err = e
		} else {
			reply, err = provider(ctx, a, p.root, doc+prompt, false, func(string) {})
		}
		if err == nil && a.Lead {
			reply, plan = parsePlan(reply, ids)
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	m.Pending = false
	if ctx.Err() != nil && !errors.Is(err, context.DeadlineExceeded) {
		m.Body = "Chat stopped · " + ctx.Err().Error()
		return
	}
	if err != nil {
		m.Body = "Chat failed · " + err.Error()
		return
	}
	m.Body = reply
	if p.demo && localDialogue.File != "" {
		m.Model = localDialogue.Label
	}
	m.Plan = plan
	p.delegate(m)
	p.event(a.ID, "Replied in team chat")
}
func (p *Project) execute(ctx context.Context, a Agent, t *Task) {
	record := func(line string) {
		p.mu.Lock()
		defer p.mu.Unlock()
		t.Log = append(t.Log, limit(line, 1800))
		if len(t.Log) > 60 {
			t.Log = t.Log[len(t.Log)-60:]
		}
		p.notify()
	}
	var result, diff, commit string
	var err error
	if p.demo {
		for _, line := range []string{"Preparing simulated workspace…", "Reading assignment…", "Simulating work…", "Preparing review…"} {
			record(line)
			if err = delay(ctx, 1450*time.Millisecond); err != nil {
				break
			}
		}
		result = "Simulation completed. No files changed."
		if a.Access == "edit" {
			diff = sampleDiff(t)
		}
	} else {
		result, diff, commit, err = p.run(ctx, a, t, record)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	defer p.archive(t)
	defer p.reportTask(t)
	if t.State == "canceled" {
		return
	}
	if ctx.Err() != nil && !errors.Is(err, context.DeadlineExceeded) {
		err = ctx.Err()
	}
	if err != nil {
		t.State = "failed"
		t.Result = limit(err.Error(), 3000)
		p.event(a.ID, t.ID+" failed · "+limit(t.Result, 170))
		p.say(a.ID, t.ID+" needs attention. Check the run log.").Task = t.ID
		return
	}
	p.workerRequest(a, t, result)
	t.Result = result
	t.Diff = diff
	t.Commit = commit
	if t.Need != "" {
		t.State = "blocked"
		p.event(a.ID, "Blocked · "+t.ID+" · "+t.Need)
		p.say(a.ID, "Waiting for help · "+t.Need).Task = t.ID
		return
	}
	t.State = "review"
	t.AwaitReview = p.Workflow.ReviewNew && t.Commit != "" && t.Commit != t.Base
	p.event(a.ID, "Submitted "+t.ID+" for review")
	p.say(a.ID, t.Title+" is ready for review.").Task = t.ID
}
func (p *Project) run(ctx context.Context, a Agent, t *Task, record func(string)) (string, string, string, error) {
	fail := func(e error) (string, string, string, error) { return "", "", "", e }
	base, err := git(p.root, "rev-parse", "HEAD")
	if err != nil {
		return fail(err)
	}
	start := base
	feedback := ""
	if t.Previous != "" {
		p.mu.Lock()
		prev := p.task(t.Previous)
		if prev != nil {
			if prev.Commit != "" {
				start = prev.Commit
				base = prev.Base
			}
			feedback = "\nReview feedback for " + prev.ID + ": " + prev.Feedback
			if prev.Need != "" {
				feedback = "\nResuming " + prev.ID + " after blocker: " + prev.Need + "\nUpdate: " + prev.Feedback
			}
		}
		p.mu.Unlock()
		if prev == nil {
			return fail(errors.New("previous review is unavailable"))
		}
	}
	name := strings.ToLower(t.ID) + "-" + nonce()[:8]
	branch := "bitcrew/" + name
	folder := filepath.Join(p.folder, "trees", name)
	p.mu.Lock()
	t.Base = base
	t.Folder = folder
	t.Branch = branch
	err = p.save()
	p.mu.Unlock()
	if err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	record("Creating local branch " + branch)
	if _, err = git(p.root, "worktree", "add", "-b", branch, folder, start); err != nil {
		return fail(err)
	}
	write := a.Access == "edit"
	rule := "Read-only analysis. Do not modify files. Return findings with file references."
	if write {
		rule = "Work only in this assigned worktree. Do not switch branches, commit, push or open PRs. Implement and verify the task. Summarize edits, tests and remaining concerns."
	}
	doc, e := p.agentContext(a)
	if e != nil {
		return fail(e)
	}
	p.mu.Lock()
	route := p.routingPrompt() + "\nIf blocked on a human action such as account setup, finish with one line BITCREW_ACTION followed by the exact steps needed. Never ask for secret values.\n"
	route += p.followup(a.ID)
	if t.Route != "" {
		route += "\nFor this dependency, include BITCREW_REPLY followed by one short plain-text line summarizing the interface or blockers to relay back through the leads. No secrets or raw file contents.\n"
	}
	p.mu.Unlock()
	answer, err := provider(ctx, a, folder, doc+identity(a)+rule+route+"\n"+t.Title+"\n"+t.Details+feedback, write, record)
	if err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	if !write {
		return answer, "", "", nil
	}
	current, err := git(folder, "branch", "--show-current")
	if err != nil || current != branch {
		return fail(errors.New("branch changed, inspect the worktree"))
	}
	record("Recording local changes…")
	if _, err = git(folder, "add", "-A", "--", "."); err != nil {
		return fail(err)
	}
	files, err := git(folder, "diff", "--cached", "--name-only")
	if err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	if files != "" {
		if _, err = git(folder, "-c", "user.name=Bitcrew", "-c", "user.email=bitcrew@localhost", "commit", "-m", "["+t.ID+"] "+t.Title); err != nil {
			return fail(err)
		}
	}
	commit, err := git(folder, "rev-parse", "HEAD")
	if err != nil {
		return fail(err)
	}
	diff, err := git(folder, "diff", "--no-ext-diff", "--no-textconv", base, "HEAD", "--")
	return answer, diff, commit, err
}
