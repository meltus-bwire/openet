package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
)

func TestLargeRoster(t *testing.T) {
	p := simulator(false)
	defer p.close()
	a := Agent{Role: "Engineer", Provider: "claude", Access: "edit", Timeout: 5}
	a.setAppearance()
	const total = 1000
	for i := 1; i <= total; i++ {
		a.Name = fmt.Sprintf("Engineer %d", i)
		act(t, p, command{Action: "agent", Profile: a})
		if p.Agents[i-1].Desk != i {
			t.Fatalf("wrong desk for agent %d", i)
		}
	}
	if len(p.Agents) != total || !p.Agents[0].Lead {
		t.Fatal("large team invalid")
	}
	entry := p.Agents[total-1]
	entry.Desk = 99
	if _, err := p.apply(command{Action: "agent", Profile: entry}); err == nil {
		t.Fatal("duplicate desk")
	}
	entry.Desk = 1000000001
	act(t, p, command{Action: "agent", Profile: entry})
	act(t, p, command{Action: "remove", Key: json.RawMessage("48")})
	a.Name = "New joiner"
	act(t, p, command{Action: "agent", Profile: a})
	if p.Agents[total-1].Desk != 48 {
		t.Fatal("skipped first vacancy")
	}
	a.Desk = -1
	a.Name = "Invalid"
	if _, err := p.apply(command{Action: "agent", Profile: a}); err == nil {
		t.Fatal("negative desk")
	}
	roster := p.rosterID
	task := p.add(Assignment{Agent: total, Title: "Track this change"})
	task.State = "review"
	patch := p.snapshot(false, p.brandID, roster)
	if _, ok := patch["agents"]; ok {
		t.Fatal("resent entire roster for activity")
	}
	if patch["activity"].(map[int]activity)[total].Status != "Review" {
		t.Fatal("lost review status")
	}
	task.State = "done"
	if len(p.snapshot(false, p.brandID, roster)["activity"].(map[int]activity)) != 0 {
		t.Fatal("stale status")
	}
	entry.Name = "Renamed"
	act(t, p, command{Action: "agent", Profile: entry})
	if p.snapshot(false, p.brandID, roster)["agents"] == nil {
		t.Fatal("rename did not invalidate cached profiles")
	}
}

func TestOfficePersistence(t *testing.T) {
	p, root, store := fixture(t)
	connect(p)
	other := filepath.Join(t.TempDir(), "second")
	_, err := git(filepath.Dir(other), "init", "-b", "main", other)
	check(t, err)
	_, err = git(other, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-m", "initial")
	check(t, err)
	old := &Brand{Name: "Old project", Color: "#983232"}
	act(t, p, command{Action: "brand", Brand: old})
	office := &Brand{Name: "Office", Color: "#02996a", Finish: "graphite", Uniform: true}
	act(t, p, command{Action: "brand", Scope: "office", Brand: office})
	id, err := p.mount(other)
	check(t, err)
	q := p.project(id)
	if p.activeBrand() != office || q.activeBrand() != office || p.projectBrand() {
		t.Fatal("new project did not inherit")
	}
	local := &Brand{Name: "Local project", Color: "#229988", Finish: "oak"}
	act(t, q, command{Action: "brand", Brand: local, Scope: "project"})
	if p.activeBrand() != office || q.activeBrand() != local {
		t.Fatal("did not isolate override")
	}
	entry := p.Agents[2]
	entry.Desk = 217
	entry.Outfit = "hoodie"
	entry.Fabric = "#cd6543"
	act(t, p, command{Action: "agent", Profile: entry})
	p.closeWorkspace()
	next, err := localProject(root, store, 1)
	check(t, err)
	defer next.close()
	side, err := localProject(other, store, 1)
	check(t, err)
	if next.activeBrand().Name != office.Name || !next.activeBrand().Uniform || next.activeBrand().Finish != "graphite" ||
		side.activeBrand().Name != local.Name || next.Agents[2].Desk != 217 || next.Agents[2].Fabric != entry.Fabric {
		t.Fatal("restart lost state")
	}
	side.close()
	// Saving across the office also supersedes an override in a closed checkout.
	act(t, next, command{Action: "brand", Scope: "office", Brand: old})
	side, err = localProject(other, store, 1)
	check(t, err)
	defer side.close()
	if side.projectBrand() || side.activeBrand().Name != old.Name {
		t.Fatal("stale project branding")
	}
}

func TestOfficeScope(t *testing.T) {
	p := demoWorkspace(true)
	defer p.closeWorkspace()
	q := p.project("api")
	previous := q.brandID
	b := &Brand{Name: "Jade", Color: "#00ba98", Finish: "brand"}
	act(t, p, command{Action: "brand", Scope: "office", Brand: b})
	if previous == q.brandID || q.snapshot(false, previous, "")["brand"] != b {
		t.Fatal("other project did not refresh")
	}
	for _, cmd := range []command{
		{Action: "brand", Scope: "all", Brand: b},
		{Action: "brand", Scope: "office", Brand: &Brand{Name: "Bad", Color: "#122332", Finish: "unknown"}},
	} {
		if _, err := q.apply(cmd); err == nil {
			t.Fatal("accepted invalid branding")
		}
	}
	act(t, q, command{Action: "brand", Scope: "project", Brand: &Brand{Name: "Other", Color: "#642278"}})
	act(t, q, command{Action: "brand", Scope: "project"})
	if q.activeBrand() != b || q.projectBrand() {
		t.Fatal("failed to rejoin office")
	}
	other := demoWorkspace(false)
	defer other.closeWorkspace()
	if other.activeBrand() != nil {
		t.Fatal("demo branding crossed sessions")
	}
}
