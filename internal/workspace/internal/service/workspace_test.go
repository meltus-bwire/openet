package service

import (
	handoffapi "github.com/meltus-bwire/openet/internal/handoff/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	reviewflowapi "github.com/meltus-bwire/openet/internal/reviewflow/api"
	tasksapi "github.com/meltus-bwire/openet/internal/tasks/api"

	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func TestSeparateProjectsAndHandoff(test *testing.T) {
	web, webRoot, _ := fixture(test)
	api, apiRoot, _ := fixture(test)
	web.Jobs = 1
	projectapi.Connect(web, api)
	defer web.CloseWorkspace()
	testkit.Check(test, os.WriteFile(filepath.Join(webRoot, "AGENTS.md"), []byte("web-only-reference"), 0600))
	testkit.Check(test, os.WriteFile(filepath.Join(apiRoot, "API.md"), []byte("backend-only-reference"), 0600))
	act(test, api, domain.Command{Action: "context", ContextFiles: []string{"API.md"}})
	if _, err := Apply(web, context.Background(), domain.Command{Action: "context", ContextFiles: []string{"../API.md"}}); err == nil {
		test.Fatal("context traversal")
	}
	if _, err := Apply(web, context.Background(), domain.Command{Action: "handoff", Assignment: projectapi.Assignment{Agent: 2}, Destination: web.Slug, Body: "me"}); err == nil {
		test.Fatal("routed to self")
	}
	act(test, api, domain.Command{Action: "pause"})
	act(test, web, domain.Command{Action: "handoff", Assignment: projectapi.Assignment{Agent: 2}, Destination: api.Slug, Body: "Need a new endpoint"})
	wait(test, web, func() bool { return web.BusyCount() == 0 })
	if len(api.Tasks) > 0 || len(web.Handoffs) != 1 || web.Handoffs[0].Status != "sent" {
		test.Fatalf("lost queued handoff: %+v", web.Handoffs)
	}
	act(test, api, domain.Command{Action: "pause"})
	wait(test, web, func() bool { return web.BusyCount() == 0 })
	handoff := web.Handoffs[0]
	if handoff.Status != "proposed" || handoff.Message == "" || len(api.Tasks) != 0 || handoffapi.Routes(api)[0].Body != "" {
		test.Fatalf("invalid proposal: %+v", handoff)
	}
	act(test, api, domain.Command{Action: "accept", Key: key(handoff.Message), Assignments: []int{2, 3}})
	wait(test, web, func() bool { return web.BusyCount() == 0 })
	if len(web.Tasks) > 0 || len(api.Tasks) != 2 || api.Tasks[0].State != "review" || len(handoffapi.Routes(web)[0].Work) != 2 {
		test.Fatal("task misrouted")
	}
	first := api.Tasks[0]
	data, err := os.ReadFile(filepath.Join(first.Folder, "notes.txt"))
	testkit.Check(test, err)
	if !strings.Contains(string(data), "backend-only-reference") || strings.Contains(string(data), "web-only-reference") {
		test.Fatal("mixed project context")
	}
	if _, err = os.Stat(filepath.Join(webRoot, "notes.txt")); !os.IsNotExist(err) {
		test.Fatal("leaked file")
	}
	id := act(test, api, domain.Command{Action: "revise", Key: key(first.ID), Body: "Cover timeouts"}).(string)
	wait(test, web, func() bool { return web.BusyCount() == 0 })
	follow := api.Task(id)
	if follow.Base != first.Base || follow.Route != handoff.ID || follow.State != "review" {
		test.Fatal("revision lost base or route")
	}
	prev, err := shared.Git(follow.Folder, "rev-parse", "HEAD^")
	testkit.Check(test, err)
	if prev != first.Commit {
		test.Fatal("revision did not build on previous commit")
	}
	act(test, api, domain.Command{Action: "done", Key: key(id)})
	act(test, api, domain.Command{Action: "done", Key: key(api.Tasks[1].ID)})
	if handoffapi.Routes(web)[0].Status != "done" || !strings.Contains(web.Messages[len(web.Messages)-1].Body, "done") {
		test.Fatal("source did not receive result")
	}
}

func TestWorkerInitiatesDependency(test *testing.T) {
	project := projectapi.DemoWorkspace(testEnv(), true)
	defer project.CloseWorkspace()
	handoffapi.WorkerRequest(project, project.Agents[1], project.Tasks[1], "Implementation blocked\nOPENET_REQUEST {\"project\":\"api\",\"note\":\"Need endpoint\"}")
	if len(project.Handoffs) != 1 || project.Handoffs[0].Task != project.Tasks[1].ID {
		test.Fatal("unable to route agent request")
	}
}
func TestDeskAndReviewGuards(test *testing.T) {
	project := projectapi.DemoWorkspace(testEnv(), true)
	defer project.CloseWorkspace()
	agent := project.Agents[1]
	agent.Desk = 1
	if _, err := Apply(project, context.Background(), domain.Command{Action: "agent", Profile: agent}); err == nil {
		test.Fatal("desk shared")
	}
	agent.Desk = 12
	agent.Outfit = "branded"
	agent.Fabric = "#aa7099"
	act(test, project, domain.Command{Action: "agent", Profile: agent})
	if err := reviewflowapi.Github(project, context.Background(), "publish", project.Tasks[2].ID); err == nil {
		test.Fatal("demo allowed publishing")
	}

}
func TestMountExistingProjectAndLiveDiff(test *testing.T) {
	project, repo, _ := fixture(test)
	projectapi.Connect(project)
	defer project.CloseWorkspace()
	sibling := filepath.Join(filepath.Dir(repo), "second")
	_, err := shared.Git(repo, "clone", "-q", repo, sibling)
	testkit.Check(test, err)
	key, err := project.Mount(sibling)
	testkit.Check(test, err)
	if key == project.Slug || project.Project(key) == nil || len(summaries(project)) != 2 {
		test.Fatal("mount failed")
	}
	if _, err = project.Mount(sibling); err == nil {
		test.Fatal("mounted duplicate")
	}
	path := filepath.Join(sibling, "doc.md")
	testkit.Check(test, os.WriteFile(path, []byte("first\n"), 0600))
	_, err = shared.Git(sibling, "add", "--", "doc.md")
	testkit.Check(test, err)
	_, err = shared.Git(sibling, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-m", "Seed")
	testkit.Check(test, err)
	otherProject := project.Project(key)
	folder := filepath.Join(otherProject.Folder, "trees", "bc-101-test")
	_, err = shared.Git(otherProject.Root, "worktree", "add", "--detach", folder, "HEAD")
	testkit.Check(test, err)
	t1 := otherProject.Add(projectapi.Assignment{Agent: 1, Title: "Test"})
	t1.Folder = folder
	t1.State = "running"
	t1.Access = "edit"
	testkit.Check(test, os.WriteFile(filepath.Join(folder, "doc.md"), []byte("second\n"), 0600))
	patch, err := tasksapi.Live(otherProject, context.Background(), t1.ID)
	testkit.Check(test, err)
	if !strings.Contains(patch, "+second") {
		test.Fatal("live diff was empty")
	}
	t1.Folder = sibling
	if _, err = tasksapi.Live(otherProject, context.Background(), t1.ID); err == nil {
		test.Fatal("unexpected checkout accepted")
	}
}
