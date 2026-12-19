package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type command struct {
	Scene        string          `json:"scene"`
	Turns        int             `json:"turns"`
	Automatic    bool            `json:"automatic"`
	Targets      []string        `json:"targets"`
	Binding      Binding         `json:"binding"`
	Revision     string          `json:"revision"`
	AutoAssign   bool            `json:"autoAssign"`
	AutoResume   bool            `json:"autoResume"`
	Destination  string          `json:"destination"`
	ContextFiles []string        `json:"contextFiles"`
	Workflow     Workflow        `json:"workflow"`
	Scope        string          `json:"scope"`
	Brand        *Brand          `json:"brand"`
	Action       string          `json:"action"`
	Key          json.RawMessage `json:"id"`
	Assignment
	Profile     Agent  `json:"profile"`
	Body        string `json:"body"`
	Assignments []int  `json:"assignments"`
}

func (p *Project) edit(a Agent, remove bool) (int, error) {
	if p.Talk != nil && slices.Contains(p.Talk.Speakers, a.ID) {
		return 0, errors.New("end the conversation before updating this agent")
	}
	if p.active[a.ID].key != "" {
		return 0, errors.New("wait for the agent to finish before editing")
	}
	old := p.agent(a.ID)
	if old == nil && a.ID != 0 {
		return 0, errors.New("agent not found")
	}
	if remove {
		if old == nil {
			return 0, errors.New("choose an agent")
		}
		if old.Lead && len(p.Agents) > 1 {
			return 0, errors.New("choose another team lead first")
		}
		for _, t := range p.Tasks {
			if t.Agent == a.ID && (t.State == "running" || t.State == "queued" || t.State == "review" || t.State == "blocked") {
				return 0, errors.New("finish or cancel open tasks first")
			}
		}
		for i, b := range p.Stack {
			if slices.Contains(b.Agents, a.ID) {
				p.Stack[i].Agents = slices.DeleteFunc(b.Agents, func(id int) bool { return id == a.ID })
				p.Stack[i].Grants = slices.DeleteFunc(b.Grants, func(id int) bool { return id == a.ID })
				p.StackRevision = nonce()
			}
		}
		if old.deskName() != "" {
			p.event(old.ID, "Detached "+old.deskName()+" · inspect and remove manually with sbx rm")
		}
		p.Former[a.ID] = old.Name
		p.event(0, "Removed "+old.Name)
		for i, t := range p.Agents {
			if t.ID == a.ID {
				p.Agents = append(p.Agents[:i], p.Agents[i+1:]...)
				break
			}
		}
		return a.ID, nil
	}
	taken := make(map[int]bool, len(p.Agents))
	for _, other := range p.Agents {
		if a.ID != other.ID {
			taken[other.Desk] = true
		}
	}
	if a.Desk == 0 && old != nil {
		a.Desk = old.Desk
	}
	if a.Desk == 0 {
		// Reuse a vacancy before expanding. A sparse desk number never
		// allocates a slice proportional to the highest assigned desk.
		a.Desk = 1
		for taken[a.Desk] {
			a.Desk++
		}
	}
	if taken[a.Desk] {
		return 0, errors.New("desk is already assigned")
	}
	a.Name = strings.TrimSpace(a.Name)
	a.Role = strings.TrimSpace(a.Role)
	a.Model = strings.TrimSpace(a.Model)
	if err := a.prepare(); err != nil {
		return 0, err
	}
	for _, other := range p.Agents {
		if other.ID != a.ID && strings.EqualFold(other.Name, a.Name) {
			return 0, errors.New("choose a unique agent name")
		}
	}
	if len(p.Agents) == 0 || old != nil && old.Lead {
		a.Lead = true
	}
	p.provision(&a, old)
	if old == nil {
		p.Serial++
		a.ID = p.Serial
		p.Agents = append(p.Agents, a)
		p.event(a.ID, "Joined as "+a.Role)
	} else {
		for _, b := range p.Stack {
			if b.Runtime != "" && b.Runtime != a.executionMode() && slices.Contains(b.Agents, a.ID) {
				return 0, fmt.Errorf("unassign %s in Project stack before changing environment", b.Name)
			}
		}
		if a.Provider != old.Provider || !a.mayGrant() {
			for i, b := range p.Stack {
				if slices.Contains(b.Grants, a.ID) {
					p.Stack[i].Grants = slices.DeleteFunc(b.Grants, func(id int) bool { return id == a.ID })
					p.StackRevision = nonce()
					p.event(a.ID, "Revoked "+b.Name+" sandbox access")
				}
			}
		}
		*old = a
		p.event(a.ID, "Updated profile")
	}
	if a.Lead {
		for i := range p.Agents {
			p.Agents[i].Lead = p.Agents[i].ID == a.ID
		}
	}
	return a.ID, nil
}
func (p *Project) verify(a Assignment) error {
	if p.agent(a.Agent) == nil {
		return errors.New("choose an existing agent")
	}
	if !valid(a.Title, 120) || len([]rune(a.Details)) > 6000 || strings.ContainsRune(a.Details, 0) {
		return errors.New("invalid title or instructions")
	}
	return nil
}
func (p *Project) add(a Assignment) *Task {
	t := &Task{Assignment: a, ID: fmt.Sprintf("BC-%d", 101+len(p.Tasks)), Time: now(), State: "queued", Log: []string{}}
	p.Tasks = append(p.Tasks, t)
	p.event(a.Agent, "Queued "+t.ID+" · "+t.Title)
	return t
}
func (p *Project) apply(c command) (any, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closing {
		return nil, errors.New("server shutting down")
	}
	if p.failure != nil {
		return nil, p.failure
	}
	var key string
	_ = json.Unmarshal(c.Key, &key)
	var id any
	if t := p.task(key); t != nil && t.stopReview != nil && (c.Action == "cancel" || c.Action == "done" || c.Action == "revise") {
		return nil, errors.New("wait for CodeRabbit or cancel the review before changing this task")
	}
	switch c.Action {
	case "stack-save", "stack-remove":
		value, err := p.changeStack(c)
		if err != nil {
			return nil, err
		}
		id = value
	case "conversation":
		value, e := p.beginTalk(c)
		if e != nil {
			return nil, e
		}
		id = value
	case "talk-budget":
		if p.demo && localDialogue.File == "" || c.Turns < 0 || c.Turns > 64 {
			return nil, errors.New("choose 0–64 automatic model calls per day")
		}
		p.TalkBudget = c.Turns
		if p.Talk != nil && p.Talk.Automatic && p.remainingTalk() == 0 {
			p.endTalk("Automatic conversation stopped")
		}
	case "end-talk":
		if p.Talk == nil || p.Talk.ID != key {
			return nil, errors.New("conversation already finished")
		}
		p.endTalk("Conversation stopped")
	case "phase":
		return p.phase(c.Body, c.Targets)
	case "resume-task":
		value, err := p.resumeTask(p.task(key), c.Body)
		if err != nil {
			return nil, err
		}
		id = value
	case "automation":
		p.AutoAssign = c.AutoAssign
		p.AutoResume = c.AutoResume
		p.event(0, "Updated team automation")
	case "review-cli", "stop-review":
		return nil, p.reviewCLI(key, c.Action == "stop-review")
	case "context":
		if _, _, err := p.contextDocs(c.ContextFiles); err != nil {
			return nil, err
		}
		if len(p.active) > 0 {
			return nil, errors.New("wait for active jobs before changing context")
		}
		p.ContextFiles = c.ContextFiles
	case "route-update":
		if err := p.sendUpdate(key, c.Body); err != nil {
			return nil, err
		}
	case "handoff":
		value, err := p.request(c.Agent, c.Destination, c.Body, "")
		if err != nil {
			return nil, err
		}
		id = value
	case "resend":
		ok := false
		for _, h := range p.Handoffs {
			if h.ID == key && h.Status == "error" && p.project(h.Target) != nil {
				h.Status = "lead"
				if h.Brief != "" {
					h.Status = "sent"
				}
				h.Reply = ""
				ok = true
				break
			}
		}
		if !ok {
			return nil, errors.New("request cannot be retried")
		}
	case "workflow":
		if err := c.Workflow.check(p.demo); err != nil {
			return nil, err
		}
		if !c.Workflow.ReviewNew {
			for _, t := range p.Tasks {
				t.AwaitReview = false
			}
		}
		p.Workflow = c.Workflow
	case "revise":
		t := p.task(key)
		if t == nil || t.State != "review" || !valid(c.Body, 3000) || p.agent(t.Agent) == nil {
			return nil, errors.New("select a pending review and enter feedback")
		}
		if t.PR != nil && t.PR.State == "MERGED" {
			return nil, errors.New("already merged")
		}
		next := p.add(t.Assignment)
		next.Previous = t.ID
		next.Route = t.Route
		t.State = "canceled"
		t.Next = next.ID
		t.Feedback = strings.TrimSpace(c.Body)
		p.say(0, t.ID+" · Changes requested · "+t.Feedback).To = t.Agent
		p.event(t.Agent, "Changes requested on "+t.ID+" · "+next.ID)
		id = next.ID
	case "brand":
		if err := c.Brand.validate(); err != nil {
			return nil, err
		}
		switch c.Scope {
		case "office":
			return nil, p.setOffice(c.Brand)
		case "", "project":
			p.Brand = c.Brand
			p.BrandRevision = p.office.Revision
			p.brandID = nonce()
		default:
			return nil, errors.New("choose office or project branding")
		}
	case "agent", "remove":
		if c.Action == "remove" {
			if json.Unmarshal(c.Key, &c.Profile.ID) != nil {
				return nil, errors.New("missing agent ID")
			}
		}
		if c.Action == "agent" && (extensionID.MatchString(c.Profile.Provider) && extensions[c.Profile.Provider].Kind != "provider" || extensionID.MatchString(c.Profile.Sandbox.Mode) && extensions[c.Profile.Sandbox.Mode].Kind != "runtime") {
			return nil, errors.New("unavailable adapter")
		}
		a, err := p.edit(c.Profile, c.Action == "remove")
		if err != nil {
			return nil, err
		}
		id = a
		p.rosterID = nonce()
	case "pause":
		p.Paused = !p.Paused
		if p.Paused {
			p.event(0, "Paused queue")
		} else {
			p.event(0, "Resumed queue")
		}
	case "task":
		if err := p.verify(c.Assignment); err != nil {
			return nil, err
		}
		id = p.add(c.Assignment).ID
	case "done", "retry", "cancel":
		t := p.task(key)
		if t == nil {
			return nil, errors.New("task not found")
		}
		switch {
		case c.Action == "done" && t.State == "review":
			if t.PR != nil && t.PR.State == "OPEN" && !p.demo && p.Workflow.Github {
				return nil, errors.New("merge on GitHub first or disconnect the pull request")
			}
			t.State = "done"
			p.reportTask(t)
			p.event(t.Agent, "Marked "+key+" done")
		case c.Action == "retry" && t.Next == "" && (t.State == "canceled" || t.State == "failed"):
			if err := p.verify(t.Assignment); err != nil {
				return nil, err
			}
			replacement := p.add(t.Assignment)
			replacement.Previous = t.Previous
			replacement.Route = t.Route
			replacement.Resumes = t.Resumes
			replacement.Corrected = t.Corrected
			t.Next = replacement.ID
			id = replacement.ID
		case c.Action == "cancel" && (t.State == "queued" || t.State == "review" || t.State == "running" || t.State == "blocked"):
			if j := p.active[t.Agent]; j.key == key {
				j.cancel()
			}
			t.State = "canceled"
			p.event(t.Agent, "Canceled "+key)
		default:
			return nil, errors.New("task status changed")
		}
	case "chat":
		a := p.agent(c.Agent)
		if a == nil || !valid(c.Body, 6000) {
			return nil, errors.New("select an agent and enter a message")
		}
		if p.busyCount() >= p.jobs || p.active[c.Agent].key != "" {
			return nil, errors.New("this agent or team is busy")
		}
		prompt, workers := p.prompt(*a, c.Body)
		p.say(0, c.Body).To = c.Agent
		m := p.say(a.ID, "Thinking…")
		m.Pending = true
		if err := p.save(); err != nil {
			return nil, err
		}
		profile := p.equipped(*a)
		p.start(profile, m.ID, func(ctx context.Context) { p.chat(ctx, profile, m, prompt, c.Body, workers) })
		return m.ID, nil
	case "stop-chat", "accept", "dismiss":
		m := p.message(key)
		if m == nil {
			return nil, errors.New("message unavailable")
		}
		if c.Action == "stop-chat" {
			j := p.active[m.Agent]
			if !m.Pending || j.key != key {
				return nil, errors.New("already finished")
			}
			j.cancel()
		} else {
			if len(m.Plan) == 0 || m.Decision != "" {
				return nil, errors.New("plan already handled")
			}
			if c.Action == "accept" {
				if len(c.Assignments) != len(m.Plan) {
					return nil, errors.New("assign every task")
				}
				plan := append([]Assignment{}, m.Plan...)
				for i := range plan {
					plan[i].Agent = c.Assignments[i]
					if err := p.verify(plan[i]); err != nil {
						return nil, err
					}
				}
				for _, item := range plan {
					p.add(item).Route = m.Route
				}
				m.Plan = plan
			}
			m.Decision = c.Action
		}
	default:
		return nil, errors.New("unknown command")
	}
	if err := p.save(); err != nil {
		return nil, err
	}
	p.schedule()
	return id, p.failure
}

func (p *Project) start(a Agent, key string, fn func(context.Context)) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(a.Timeout)*time.Minute)
	p.active[a.ID] = job{key, cancel}
	p.workers.Add(1)
	go func() {
		defer p.workers.Done()
		defer cancel()
		fn(ctx)
		p.mu.Lock()
		defer p.mu.Unlock()
		delete(p.active, a.ID)
		if p.save() == nil {
			p.schedule()
		}
	}()
}
func (p *Project) dispatch() {
	if p.Paused || p.closing || p.failure != nil {
		return
	}
	for _, t := range p.Tasks {
		if p.busyCount() >= p.jobs {
			break
		}
		if t.State != "queued" || t.Sample || p.active[t.Agent].key != "" {
			continue
		}
		a := p.agent(t.Agent)
		if a == nil {
			continue
		}
		profile := p.equipped(*a)
		for _, sample := range p.Tasks {
			if sample.Sample && sample.Agent == a.ID && sample.State == "running" {
				sample.State = "review"
				sample.Diff = sampleDiff(sample)
				sample.Result = "Example task ready for review."
			}
		}
		t.State = "running"
		t.Provider = a.Provider
		t.Model = a.Model
		t.Access = a.Access
		t.Sandbox = a.Sandbox
		for _, tech := range profile.tools {
			t.Technologies = append(t.Technologies, strings.TrimSpace(tech.Name+" "+tech.Version))
		}
		p.event(t.Agent, "Started "+t.ID+" · "+t.Title)
		if p.save() != nil {
			return
		}
		p.start(profile, t.ID, func(ctx context.Context) { p.execute(ctx, profile, t) })
		if p.space != nil {
			return
		}
	}
}
