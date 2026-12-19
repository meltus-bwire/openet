package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Lead delegation is opt-in per destination. Validate the whole proposal
// before creating any tasks. Review and release stay independent decisions.
func (p *Project) delegate(m *Message) {
	if !p.AutoAssign || m.Decision != "" || len(m.Plan) == 0 || p.lead() == nil || p.lead().ID != m.Agent {
		return
	}
	for _, item := range m.Plan {
		if p.verify(item) != nil || item.Agent == m.Agent {
			return
		}
	}
	for _, item := range m.Plan {
		p.add(item).Route = m.Route
	}
	m.Decision = "accept"
	p.event(m.Agent, fmt.Sprintf("Lead assigned %d tasks", len(m.Plan)))
}

func (p *Project) resumeTask(t *Task, note string) (string, error) {
	if t == nil || t.State != "blocked" || t.Next != "" || !valid(note, 3000) {
		return "", errors.New("select a blocked task and provide an update")
	}
	if err := p.verify(t.Assignment); err != nil {
		return "", err
	}
	next := p.add(t.Assignment)
	next.Previous = t.ID
	next.Route = t.Route
	next.Resumes = t.Resumes + 1
	next.Corrected = t.Corrected
	t.Next = next.ID
	t.Feedback = note
	t.State = "continued"
	p.say(0, "Continuing "+t.ID+" · "+note).To = t.Agent
	p.event(t.Agent, "Resumed "+t.ID+" as "+next.ID)
	return next.ID, nil
}

// Only finished destination tasks unblock a request. Reviews, partial replies,
// closed PRs or canceled tasks do not satisfy the dependency.
func (p *Project) resolveDependencies() {
	if !p.AutoResume || p.failure != nil || p.closing {
		return
	}
	for _, h := range p.Handoffs {
		if h.Task == "" {
			continue
		}
		t := p.task(h.Task)
		if t == nil || t.Waiting != h.ID || t.State != "blocked" || t.Resumes >= 3 {
			continue
		}
		dst := p.project(h.Target)
		if dst == nil || dst.failure != nil {
			continue
		}
		count := 0
		ready := true
		for _, other := range dst.Tasks {
			if other.Route == h.ID && other.Next == "" {
				count++
				if other.State != "done" {
					ready = false
					break
				}
			}
		}
		if count == 0 || !ready {
			continue
		}
		note := "The " + dst.projectName() + " team marked all work for this dependency done. Verify the interface before continuing. " + h.Body
		if len(h.Updates) > 0 {
			note += "\nLatest update: " + h.Updates[len(h.Updates)-1]
		}
		if _, e := p.resumeTask(t, limit(note, 2900)); e == nil {
			if p.save() != nil {
				return
			}
		}
	}
}

// One chosen lead coordinates a phase across the selected repositories.
// The coordinator only sees target names and lead identities. Each local
// lead applies its own context and controls its team's delegation policy.
func (p *Project) phase(goal string, targets []string) (string, error) {
	lead := p.lead()
	if lead == nil || !valid(goal, 4000) || len(targets) == 0 || len(targets) > 16 {
		return "", errors.New("choose a coordinator, objective and up to 16 other projects")
	}
	if p.active[lead.ID].key != "" || p.busyCount() >= p.jobs || p.Paused {
		return "", errors.New("coordinator is busy or the queue is paused")
	}
	names := map[string]string{}
	for _, id := range targets {
		q := p.project(id)
		if q == nil || q == p || q.lead() == nil || names[id] != "" {
			return "", errors.New("choose separate projects with leads")
		}
		names[id] = q.projectName() + " · " + q.lead().Name
	}
	a := p.equipped(*lead)
	msg := p.say(a.ID, "Coordinating "+goal)
	msg.Pending = true
	p.say(0, goal).To = a.ID
	if e := p.save(); e != nil {
		return "", e
	}
	p.start(a, msg.ID, func(ctx context.Context) {
		var result struct {
			Briefs map[string]string `json:"briefs"`
		}
		var err error
		if p.demo {
			err = delay(ctx, 600*time.Millisecond)
			result.Briefs = map[string]string{}
			for id, name := range names {
				result.Briefs[id] = name + " · " + goal
			}
		} else {
			var docs, answer string
			docs, err = p.agentContext(a)
			if err == nil {
				team, _ := json.Marshal(names)
				prompt := identity(a) + "Read-only planning. You are coordinating a phase. Return JSON only " + `{"briefs":{"projectID":"objective, contract and acceptance criteria"}}` + ". Provide a brief for every listed project, no others. Each must be under 3000 characters. Exclude secrets, source code and local file contents.\nProjects " + string(team) + "\nPhase " + goal
				answer, err = provider(ctx, a, p.root, docs+prompt, false, func(string) {})
				if err == nil {
					err = json.Unmarshal([]byte(strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(answer), "```json"), "```"))), &result)
				}
			}
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		msg.Pending = false
		for id := range names {
			if !valid(result.Briefs[id], 3000) || p.project(id).lead() == nil {
				err = errors.New("missing brief")
			}
		}
		if err != nil || ctx.Err() != nil || len(result.Briefs) != len(names) {
			msg.Body = "Coordination failed. Check the lead, provider output and project context. No briefs sent."
			return
		}
		for _, id := range targets {
			if _, e := p.request(a.ID, id, result.Briefs[id], ""); e != nil {
				msg.Body = e.Error()
				return
			}
		}
		msg.Body = fmt.Sprintf("Sent %d project briefs. Follow the plans in Projects.", len(names))
		p.event(a.ID, msg.Body)
	})
	return msg.ID, nil
}
