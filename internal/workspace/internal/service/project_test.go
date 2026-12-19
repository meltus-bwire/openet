package service

import (
	"context"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	brandapi "github.com/meltus-bwire/openet/internal/brand/api"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func TestMain(suite *testing.M) {
	testkit.FakeProvider()
	os.Exit(suite.Run())
}
func act(test *testing.T, project *projectapi.Project, command domain.Command) any {
	test.Helper()
	id, err := Apply(project, context.Background(), command)
	testkit.Check(test, err)
	return id
}
func key(text string) json.RawMessage { data, _ := json.Marshal(text); return data }
func wait(test *testing.T, project *projectapi.Project, ok func() bool) {
	test.Helper()
	end := time.After(10 * time.Second)
	for {
		project.Mu.Lock()
		ready := ok()
		ch := project.Changed
		project.Mu.Unlock()
		if ready {
			return
		}
		select {
		case <-end:
			test.Fatal("timed out waiting for scheduler")
		case <-ch:
		}
	}
}

func fixture(test *testing.T) (*projectapi.Project, string, string) {
	test.Helper()
	text, repo := testkit.Repo(test)
	store := filepath.Join(text, "state")
	testkit.InstallProviders(test, text)
	project, err := projectapi.OpenProject(testEnv(), repo, store, 2)
	testkit.Check(test, err)
	test.Cleanup(project.Close)
	if len(project.Agents) != 0 {
		test.Fatal("new repository has preset agents")
	}
	for index, name := range []string{"Sam", "Taylor", "Casey"} {
		agent := agentapi.Agent{Name: name, Role: "Developer", Provider: "codex", Access: "edit", Timeout: 5, Avatar: index}
		if index == 2 {
			agent.Provider = "claude"
			agent.Access = "read"
		}
		agent.SetAppearance()
		act(test, project, domain.Command{Action: "agent", Profile: agent})
	}
	return project, repo, store
}
func TestManualTeamAndSettings(test *testing.T) {
	project := projectapi.Simulator(testEnv(), false)
	defer project.Close()
	for index := 0; index < 8; index++ {
		agent := agentapi.Agent{Avatar: index, Name: fmt.Sprint(index), Role: "Developer", Timeout: 10, Access: "read", Provider: "codex", Effort: "high", Lead: index == 4}
		agent.SetAppearance()
		act(test, project, domain.Command{Action: "agent", Profile: agent})
		if _, err := Apply(project, context.Background(), domain.Command{Action: "agent", Profile: agent}); err == nil {
			test.Fatal("duplicate accepted")
		}
	}
	count := 0
	for _, otherAgent := range project.Agents {
		if otherAgent.Lead {
			count++
			if otherAgent.ID != 5 {
				test.Fatal("promotion failed")
			}
		}
	}
	if count != 1 {
		test.Fatal("expected one lead")
	}
	bad := project.Agents[0]
	bad.Model = "--no-such-flag"
	if _, err := Apply(project, context.Background(), domain.Command{Action: "agent", Profile: bad}); err == nil {
		test.Fatal("invalid ID accepted")
	}

}
func TestRealWorktreesAndApproval(test *testing.T) {
	project, repo, folder := fixture(test)
	head, err := shared.Git(repo, "rev-parse", "HEAD")
	testkit.Check(test, err)
	id := act(test, project, domain.Command{Action: "chat", Assignment: projectapi.Assignment{Agent: 1}, Body: "Plan the work"}).(string)
	wait(test, project, func() bool { return len(project.Active) == 0 })
	if len(project.Tasks) != 0 || len(project.Message(id).Plan) != 2 {
		test.Fatal("incorrect proposal")
	}
	command := domain.Command{Action: "accept", Key: key(id), Assignments: []int{2, 123}}
	if _, failure := Apply(project, context.Background(), command); failure == nil || len(project.Tasks) > 0 {
		test.Fatal("invalid assignment was partly accepted")
	}
	command.Assignments = []int{2, 3}
	act(test, project, command)
	if _, problem := Apply(project, context.Background(), command); problem == nil {
		test.Fatal("duplicate approval accepted")
	}
	wait(test, project, func() bool { return len(project.Active) == 0 })
	task, otherTask := project.Details(project.Tasks[0]), project.Details(project.Tasks[1])
	if task.Folder == otherTask.Folder || task.State != "review" || otherTask.State != "review" || task.Commit == "" || otherTask.Commit != "" || !strings.Contains(task.Diff, "notes.txt") || otherTask.Result != "Read-only findings" {
		test.Fatalf("edit=%+v review=%+v", task, otherTask)
	}
	act(test, project, domain.Command{Action: "done", Key: key(task.ID)})
	if actual, _ := shared.Git(repo, "rev-parse", "HEAD"); actual != head {
		test.Fatal("main was changed")
	}
	if _, fault := os.Stat(filepath.Join(repo, "notes.txt")); !os.IsNotExist(fault) {
		test.Fatal("leaked project edits")
	}
	if _, err2 := projectapi.OpenProject(testEnv(), repo, folder, 2); err2 == nil {
		test.Fatal("project lock absent")
	}
	project.Close()
	otherProject, err := projectapi.OpenProject(testEnv(), repo, folder, 2)
	testkit.Check(test, err)
	defer otherProject.Close()
	if otherProject.Details(otherProject.Tasks[0]).Diff != task.Diff || otherProject.Tasks[0].State != "done" || otherProject.Agents[2].Access != "read" {
		test.Fatal("snapshot did not survive restart")
	}
}
func TestQueueCancellationAndRecovery(test *testing.T) {
	project, repo, folder := fixture(test)
	act(test, project, domain.Command{Action: "pause"})
	for _, title := range []string{"slow-task", "next-task", "fail-task"} {
		act(test, project, domain.Command{Action: "task", Assignment: projectapi.Assignment{Agent: 2, Title: title}})
	}
	project.Close()
	otherProject, err := projectapi.OpenProject(testEnv(), repo, folder, 2)
	testkit.Check(test, err)
	defer otherProject.Close()
	if !otherProject.Paused {
		test.Fatal("queue must pause on restart")
	}
	act(test, otherProject, domain.Command{Action: "pause"})
	wait(test, otherProject, func() bool { return strings.Contains(strings.Join(otherProject.Tasks[0].Log, " "), "Fixture started") })
	otherProject.Mu.Lock()
	state := otherProject.Tasks[1].State
	otherProject.Mu.Unlock()
	if state != "queued" {
		test.Fatal("concurrent assignments on one worker")
	}
	act(test, otherProject, domain.Command{Action: "cancel", Key: key("BC-101")})
	wait(test, otherProject, func() bool { return len(otherProject.Active) == 0 })
	if otherProject.Tasks[0].State != "canceled" || otherProject.Tasks[1].State != "review" || otherProject.Tasks[2].State != "failed" {
		test.Fatal("wrong terminal states")
	}
}

func TestLegacyImport(test *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		test.Skip("Python only needed by this legacy import test")
	}
	project, repo, base := fixture(test)
	project.Close()
	file := filepath.Join(project.Folder, "state.json")
	testkit.Check(test, os.Remove(file))
	data := `{"agents":[{"id":1,"name":"Sam","role":"Lead","avatar":2,"provider":"codex","lead":true}],"tasks":[],"events":[],"messages":[],"serial":1}`
	cmd := exec.Command("python3", "-I", "-S", "-c", "import sqlite3,sys;db=sqlite3.connect(sys.argv[1]);db.execute('create table state (id integer primary key,data text)');db.execute('insert into state values (1,?)',(sys.argv[2],));db.commit()", filepath.Join(project.Folder, "project.db"), data)
	testkit.Check(test, cmd.Run())
	otherProject, failure := projectapi.OpenProject(testEnv(), repo, base, 2)
	testkit.Check(test, failure)
	defer otherProject.Close()
	if otherProject.Agents[0].Name != "Sam" || otherProject.Agents[0].Timeout != 30 {
		test.Fatal("legacy project lost")
	}
}

func TestProjectBrand(test *testing.T) {
	project, repo, store := fixture(test)
	original := project.BrandID
	for _, brand := range []*brandapi.Brand{{Name: " ", Color: "#009975"}, {Name: "X", Color: "red"}, {Name: "X", Color: "#00acdf", Logo: []byte("not a PNG")}} {
		if _, err := Apply(project, context.Background(), domain.Command{Action: "brand", Brand: brand}); err == nil {
			test.Fatal("accepted invalid brand")
		}
	}
	act(test, project, domain.Command{Action: "brand", Brand: &brandapi.Brand{Name: "  Juniper  ", Color: "#12ba79"}})
	if original == project.BrandID || state(project, false, project.BrandID).(map[string]any)["brand"] != nil {
		test.Fatal("brand caching")
	}
	project.Close()
	next, err := projectapi.OpenProject(testEnv(), repo, store, 1)
	testkit.Check(test, err)
	defer next.Close()
	if next.Brand == nil || next.Brand.Name != "Juniper" || next.Brand.Color != "#12ba79" {
		test.Fatal("brand lost on restart")
	}
	act(test, next, domain.Command{Action: "brand"})
	if next.Brand != nil {
		test.Fatal("brand reset failed")
	}
}

func testEnv() *projectapi.Env { return &projectapi.Env{Schedule: Schedule} }
