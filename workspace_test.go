package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeparateProjectsAndHandoff(t *testing.T) {
	web, webRoot, _ := fixture(t)
	api, apiRoot, _ := fixture(t)
	web.jobs = 1
	connect(web, api)
	defer web.closeWorkspace()
	check(t, os.WriteFile(filepath.Join(webRoot, "AGENTS.md"), []byte("web-only-reference"), 0600))
	check(t, os.WriteFile(filepath.Join(apiRoot, "API.md"), []byte("backend-only-reference"), 0600))
	act(t, api, command{Action: "context", ContextFiles: []string{"API.md"}})
	if _, err := web.apply(command{Action: "context", ContextFiles: []string{"../API.md"}}); err == nil {
		t.Fatal("context traversal")
	}
	if _, err := web.apply(command{Action: "handoff", Assignment: Assignment{Agent: 2}, Destination: web.slug, Body: "me"}); err == nil {
		t.Fatal("routed to self")
	}
	act(t, api, command{Action: "pause"})
	act(t, web, command{Action: "handoff", Assignment: Assignment{Agent: 2}, Destination: api.slug, Body: "Need a new endpoint"})
	wait(t, web, func() bool { return web.busyCount() == 0 })
	if len(api.Tasks) > 0 || len(web.Handoffs) != 1 || web.Handoffs[0].Status != "sent" {
		t.Fatalf("lost queued handoff: %+v", web.Handoffs)
	}
	act(t, api, command{Action: "pause"})
	wait(t, web, func() bool { return web.busyCount() == 0 })
	h := web.Handoffs[0]
	if h.Status != "proposed" || h.Message == "" || len(api.Tasks) != 0 || api.routes()[0].Body != "" {
		t.Fatalf("invalid proposal: %+v", h)
	}
	act(t, api, command{Action: "accept", Key: key(h.Message), Assignments: []int{2, 3}})
	wait(t, web, func() bool { return web.busyCount() == 0 })
	if len(web.Tasks) > 0 || len(api.Tasks) != 2 || api.Tasks[0].State != "review" || len(web.routes()[0].Work) != 2 {
		t.Fatal("task misrouted")
	}
	first := api.Tasks[0]
	data, err := os.ReadFile(filepath.Join(first.Folder, "notes.txt"))
	check(t, err)
	if !strings.Contains(string(data), "backend-only-reference") || strings.Contains(string(data), "web-only-reference") {
		t.Fatal("mixed project context")
	}
	if _, err = os.Stat(filepath.Join(webRoot, "notes.txt")); !os.IsNotExist(err) {
		t.Fatal("leaked file")
	}
	id := act(t, api, command{Action: "revise", Key: key(first.ID), Body: "Cover timeouts"}).(string)
	wait(t, web, func() bool { return web.busyCount() == 0 })
	follow := api.task(id)
	if follow.Base != first.Base || follow.Route != h.ID || follow.State != "review" {
		t.Fatal("revision lost base or route")
	}
	prev, err := git(follow.Folder, "rev-parse", "HEAD^")
	check(t, err)
	if prev != first.Commit {
		t.Fatal("revision did not build on previous commit")
	}
	act(t, api, command{Action: "done", Key: key(id)})
	act(t, api, command{Action: "done", Key: key(api.Tasks[1].ID)})
	if web.routes()[0].Status != "done" || !strings.Contains(web.Messages[len(web.Messages)-1].Body, "done") {
		t.Fatal("source did not receive result")
	}
}

func TestWorkerInitiatesDependency(t *testing.T) {
	p := demoWorkspace(true)
	defer p.closeWorkspace()
	p.workerRequest(p.Agents[1], p.Tasks[1], "Implementation blocked\nBITCREW_REQUEST {\"project\":\"api\",\"note\":\"Need endpoint\"}")
	if len(p.Handoffs) != 1 || p.Handoffs[0].Task != p.Tasks[1].ID {
		t.Fatal("unable to route agent request")
	}
}
func TestDeskAndReviewGuards(t *testing.T) {
	p := demoWorkspace(true)
	defer p.closeWorkspace()
	a := p.Agents[1]
	a.Desk = 1
	if _, err := p.apply(command{Action: "agent", Profile: a}); err == nil {
		t.Fatal("desk shared")
	}
	a.Desk = 12
	a.Outfit = "branded"
	a.Fabric = "#aa7099"
	act(t, p, command{Action: "agent", Profile: a})
	if err := p.github(context.Background(), "publish", p.Tasks[2].ID); err == nil {
		t.Fatal("demo allowed publishing")
	}
	d := prData{Number: 20, Mergeable: "CONFLICTING", ReviewDecision: "CHANGES_REQUESTED", State: "OPEN"}
	msg := reviewBody{Body: "Please add tests."}
	msg.Author.Login = "coderabbitai[bot]"
	d.Reviews = []reviewBody{msg}
	r := d.summary("CodeRabbit")
	if !r.Matched || !r.Conflict || r.Decision != "Changes requested" || !strings.Contains(r.Notes, "tests") {
		t.Fatal("missed review state")
	}
}

func TestMountExistingProjectAndLiveDiff(t *testing.T) {
	p, repo, _ := fixture(t)
	connect(p)
	defer p.closeWorkspace()
	sibling := filepath.Join(filepath.Dir(repo), "second")
	_, err := git(repo, "clone", "-q", repo, sibling)
	check(t, err)
	key, err := p.mount(sibling)
	check(t, err)
	if key == p.slug || p.project(key) == nil || len(p.summaries()) != 2 {
		t.Fatal("mount failed")
	}
	if _, err = p.mount(sibling); err == nil {
		t.Fatal("mounted duplicate")
	}
	path := filepath.Join(sibling, "doc.md")
	check(t, os.WriteFile(path, []byte("first\n"), 0600))
	_, err = git(sibling, "add", "--", "doc.md")
	check(t, err)
	_, err = git(sibling, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-m", "Seed")
	check(t, err)
	q := p.project(key)
	folder := filepath.Join(q.folder, "trees", "bc-101-test")
	_, err = git(q.root, "worktree", "add", "--detach", folder, "HEAD")
	check(t, err)
	t1 := q.add(Assignment{Agent: 1, Title: "Test"})
	t1.Folder = folder
	t1.State = "running"
	t1.Access = "edit"
	check(t, os.WriteFile(filepath.Join(folder, "doc.md"), []byte("second\n"), 0600))
	patch, err := q.live(context.Background(), t1.ID)
	check(t, err)
	if !strings.Contains(patch, "+second") {
		t.Fatal("live diff was empty")
	}
	t1.Folder = sibling
	if _, err = q.live(context.Background(), t1.ID); err == nil {
		t.Fatal("unexpected checkout accepted")
	}
}
