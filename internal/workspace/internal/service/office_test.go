package service

import (
	conversationapi "github.com/meltus-bwire/openet/internal/conversation/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	reviewflowapi "github.com/meltus-bwire/openet/internal/reviewflow/api"

	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	brandapi "github.com/meltus-bwire/openet/internal/brand/api"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func TestUpgradeClaudeSBXProfiles(test *testing.T) {
	project, repo, store := fixture(test)
	sbx := agentapi.Sandbox{Mode: "sbx", Network: "policy"}
	project.Agents[0].Provider, project.Agents[0].Sandbox = "claude", sbx
	project.Agents[1].Provider, project.Agents[1].Sandbox = "claude", sbx
	project.Agents[1].Sandbox.Permissions = "acceptEdits"
	project.Agents[2].Sandbox = sbx
	project.Tasks = []*projectapi.Task{{ID: "BC-101", State: "done", Provider: "claude", Access: "edit", Sandbox: sbx}}
	testkit.Check(test, project.Save())
	project.Close()
	restored, err := projectapi.OpenProject(testEnv(), repo, store, 2)
	testkit.Check(test, err)
	defer restored.Close()
	for index, want := range []string{"full", "acceptEdits", ""} {
		if got := restored.Agents[index].Sandbox.Permissions; got != want {
			test.Fatalf("agent %d restored %q, want %q", index, got, want)
		}
	}
	if restored.Tasks[0].Sandbox.Permissions != "" {
		test.Fatal("rewrote historical permissions")
	}
}

func TestLargeRoster(test *testing.T) {
	project := projectapi.Simulator(testEnv(), false)
	defer project.Close()
	agent := agentapi.Agent{Role: "Engineer", Provider: "claude", Access: "edit", Timeout: 5}
	agent.SetAppearance()
	const total = 1000
	for index := 1; index <= total; index++ {
		agent.Name = fmt.Sprintf("Engineer %d", index)
		act(test, project, domain.Command{Action: "agent", Profile: agent})
		if project.Agents[index-1].Desk != index {
			test.Fatalf("wrong desk for agent %d", index)
		}
	}
	if len(project.Agents) != total || !project.Agents[0].Lead {
		test.Fatal("large team invalid")
	}
	entry := project.Agents[total-1]
	entry.Desk = 99
	if _, err := Apply(project, context.Background(), domain.Command{Action: "agent", Profile: entry}); err == nil {
		test.Fatal("duplicate desk")
	}
	entry.Desk = 1000000001
	act(test, project, domain.Command{Action: "agent", Profile: entry})
	act(test, project, domain.Command{Action: "remove", Key: json.RawMessage("48")})
	agent.Name = "New joiner"
	act(test, project, domain.Command{Action: "agent", Profile: agent})
	if project.Agents[total-1].Desk != 48 {
		test.Fatal("skipped first vacancy")
	}
	agent.Desk = -1
	agent.Name = "Invalid"
	if _, err := Apply(project, context.Background(), domain.Command{Action: "agent", Profile: agent}); err == nil {
		test.Fatal("negative desk")
	}
	roster := project.RosterID
	task := project.Add(projectapi.Assignment{Agent: total, Title: "Track this change"})
	task.State = "review"
	patch := snapshot(project, false, project.BrandID, roster)
	if _, ok := patch["agents"]; ok {
		test.Fatal("resent entire roster for activity")
	}
	if patch["activity"].(map[int]activity)[total].Status != "Review" {
		test.Fatal("lost review status")
	}
	task.State = "done"
	if len(snapshot(project, false, project.BrandID, roster)["activity"].(map[int]activity)) != 0 {
		test.Fatal("stale status")
	}
	entry.Name = "Renamed"
	act(test, project, domain.Command{Action: "agent", Profile: entry})
	if snapshot(project, false, project.BrandID, roster)["agents"] == nil {
		test.Fatal("rename did not invalidate cached profiles")
	}
}

func TestOfficePersistence(test *testing.T) {
	project, root, store := fixture(test)
	projectapi.Connect(project)
	other := filepath.Join(test.TempDir(), "second")
	_, err := shared.Git(filepath.Dir(other), "init", "-b", "main", other)
	testkit.Check(test, err)
	_, err = shared.Git(other, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-m", "initial")
	testkit.Check(test, err)
	old := &brandapi.Brand{Name: "Old project", Color: "#983232"}
	act(test, project, domain.Command{Action: "brand", Brand: old})
	office := &brandapi.Brand{Name: "Office", Color: "#02996a", Finish: "graphite", Uniform: true}
	act(test, project, domain.Command{Action: "brand", Scope: "office", Brand: office})
	id, err := project.Mount(other)
	testkit.Check(test, err)
	otherProject := project.Project(id)
	if project.ActiveBrand() != office || otherProject.ActiveBrand() != office || project.ProjectBrand() {
		test.Fatal("new project did not inherit")
	}
	local := &brandapi.Brand{Name: "Local project", Color: "#229988", Finish: "oak"}
	act(test, otherProject, domain.Command{Action: "brand", Brand: local, Scope: "project"})
	if project.ActiveBrand() != office || otherProject.ActiveBrand() != local {
		test.Fatal("did not isolate override")
	}
	entry := project.Agents[2]
	entry.Desk = 217
	entry.Outfit = "hoodie"
	entry.Fabric = "#cd6543"
	act(test, project, domain.Command{Action: "agent", Profile: entry})
	project.CloseWorkspace()
	next, err := projectapi.OpenProject(testEnv(), root, store, 1)
	testkit.Check(test, err)
	defer next.Close()
	side, err := projectapi.OpenProject(testEnv(), other, store, 1)
	testkit.Check(test, err)
	if next.ActiveBrand().Name != office.Name || !next.ActiveBrand().Uniform || next.ActiveBrand().Finish != "graphite" ||
		side.ActiveBrand().Name != local.Name || next.Agents[2].Desk != 217 || next.Agents[2].Fabric != entry.Fabric {
		test.Fatal("restart lost state")
	}
	side.Close()
	act(test, next, domain.Command{Action: "brand", Scope: "office", Brand: old})
	side, err = projectapi.OpenProject(testEnv(), other, store, 1)
	testkit.Check(test, err)
	defer side.Close()
	if side.ProjectBrand() || side.ActiveBrand().Name != old.Name {
		test.Fatal("stale project branding")
	}
}

func TestOfficeScope(test *testing.T) {
	project := projectapi.DemoWorkspace(testEnv(), true)
	defer project.CloseWorkspace()
	otherProject := project.Project("api")
	previous := otherProject.BrandID
	brand := &brandapi.Brand{Name: "Jade", Color: "#00ba98", Finish: "brand"}
	act(test, project, domain.Command{Action: "brand", Scope: "office", Brand: brand})
	if previous == otherProject.BrandID || snapshot(otherProject, false, previous, "")["brand"] != brand {
		test.Fatal("other project did not refresh")
	}
	for _, cmd := range []domain.Command{
		{Action: "brand", Scope: "all", Brand: brand},
		{Action: "brand", Scope: "office", Brand: &brandapi.Brand{Name: "Bad", Color: "#122332", Finish: "unknown"}},
	} {
		if _, err := Apply(otherProject, context.Background(), cmd); err == nil {
			test.Fatal("accepted invalid branding")
		}
	}
	act(test, otherProject, domain.Command{Action: "brand", Scope: "project", Brand: &brandapi.Brand{Name: "Other", Color: "#642278"}})
	act(test, otherProject, domain.Command{Action: "brand", Scope: "project"})
	if otherProject.ActiveBrand() != brand || otherProject.ProjectBrand() {
		test.Fatal("failed to rejoin office")
	}
	other := projectapi.DemoWorkspace(testEnv(), false)
	defer other.CloseWorkspace()
	if other.ActiveBrand() != nil {
		test.Fatal("demo branding crossed sessions")
	}
}

func TestSpeakerContext(test *testing.T) {
	project := projectapi.Simulator(testEnv(), true)
	conversation := &projectapi.Conversation{ID: "chat", Topic: "How should we handle expired links?", Scene: "talk", Speakers: []int{1, 2}, Turns: 2}
	lead := conversationapi.LocalTurn(project, project.Agents[0], conversation)
	if !strings.Contains(lead, "Kai") || !strings.Contains(lead, conversation.Topic) || strings.Contains(lead, "session endpoints") {
		test.Fatal(lead)
	}
	project.Say(3, "Different conversation").Room = "unrelated"
	project.Say(1, "What should the user see?").Room = conversation.ID
	conversation.Next++
	answer := conversationapi.LocalTurn(project, project.Agents[1], conversation)
	if !strings.Contains(answer, "What should the user see?") || !strings.Contains(answer, "Build sign-in page") || !strings.Contains(answer, "on screen") || strings.Contains(answer, "Different conversation") {
		test.Fatal(answer)
	}
	prompt := conversationapi.TalkPrompt(project, project.Agents[1], conversation)
	if strings.Contains(prompt, "Different conversation") || !strings.Contains(prompt, "What should the user see?") {
		test.Fatal(prompt)
	}
	conversation.Scene = "stand"
	stand := conversationapi.LocalTurn(project, project.Agents[1], conversation)
	if !strings.Contains(stand, "(running)") || !strings.Contains(stand, conversation.Topic) {
		test.Fatal(stand)
	}
	conversation.Scene = "coffee"
	conversation.Topic = ""
	if strings.Contains(conversationapi.LocalTurn(project, project.Agents[1], conversation), "Build sign-in page") {
		test.Error("idle break forced project context")
	}
}

func TestDemoRefusesGitHubAndReview(test *testing.T) {
	project := projectapi.Simulator(testEnv(), true)
	defer project.Close()
	if reviewflowapi.Github(project, context.Background(), "rabbit-pr", "BC-103") == nil {
		test.Fatal("preview allowed a GitHub request")
	}
	if _, err := Apply(project, context.Background(), domain.Command{Action: "review-cli", Key: key("BC-103")}); err == nil {
		test.Fatal("demo invoked local review")
	}
}
