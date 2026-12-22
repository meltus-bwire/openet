package service

import (
	"context"
	"path/filepath"
	"testing"

	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func officeCommand(revision string, grant bool, binding stackapi.Binding) domain.Command {
	return domain.Command{Action: "stack-save", Scope: "office", Revision: revision, Grant: grant, Binding: binding}
}

func TestOfficeStackEntryReachesEveryAgentAndGrantsOnlyWhereAllowed(test *testing.T) {
	project, _, _ := fixture(test)
	tracker := stackapi.Binding{Technology: stackapi.Technology{Name: "Issue tracker", Category: "Service", MCP: []string{"tracker"}, Domains: []string{"api.tracker.example"}}}
	act(test, project, officeCommand("", true, tracker))
	project.Mu.Lock()
	if len(project.OfficeStack.Entries) != 1 || !project.OfficeStack.Entries[0].Grant || project.OfficeStack.Revision == "" {
		test.Fatalf("office stack not stored: %+v", project.OfficeStack)
	}
	native := project.Equipped(project.Agents[0])
	if len(native.Tools) != 1 || native.Tools[0].Name != "Issue tracker" || len(native.Tools[0].MCP) != 0 || len(native.Tools[0].Domains) != 0 {
		test.Fatalf("an agent that cannot be granted services should get the entry as context only: %+v", native.Tools)
	}
	sandboxed := project.Agents[1]
	sandboxed.Sandbox.Mode = "sbx"
	sandboxed.Sandbox.Network = "policy"
	granted := project.Equipped(sandboxed)
	if len(granted.Tools) != 1 || len(granted.Tools[0].MCP) != 1 || len(granted.Tools[0].Domains) != 1 {
		test.Fatalf("a grantable agent should receive the services: %+v", granted.Tools)
	}
	revision := project.OfficeStack.Revision
	folder := filepath.Dir(project.Folder)
	project.Mu.Unlock()
	saved, err := stackapi.LoadOffice(folder)
	if err != nil || len(saved.Entries) != 1 || saved.Revision != revision {
		test.Fatalf("office stack not saved beside the projects: %+v %v", saved, err)
	}
	if _, err = Apply(project, context.Background(), officeCommand("stale", false, tracker)); err == nil {
		test.Fatal("a stale revision was accepted")
	}
	if _, err = Apply(project, context.Background(), officeCommand(revision, false, tracker)); err == nil {
		test.Fatal("the same technology was added to the office twice")
	}
	guide := stackapi.Binding{Technology: stackapi.Technology{Name: "Guide", Category: "Docs", Documentation: "docs/guide.md"}}
	if _, err = Apply(project, context.Background(), officeCommand(revision, false, guide)); err == nil {
		test.Fatal("an office entry that points at a project file was accepted")
	}
	plain := stackapi.Binding{Technology: stackapi.Technology{Name: "Style", Category: "Docs", Documentation: "https://example.com/style"}}
	if _, err = Apply(project, context.Background(), officeCommand(revision, true, plain)); err == nil {
		test.Fatal("services were allowed on an entry that defines none")
	}
	project.Mu.Lock()
	id := project.OfficeStack.Entries[0].ID
	project.Mu.Unlock()
	act(test, project, domain.Command{Action: "stack-remove", Scope: "office", Revision: revision, Binding: stackapi.Binding{ID: id}})
	project.Mu.Lock()
	defer project.Mu.Unlock()
	if len(project.OfficeStack.Entries) != 0 || len(project.Equipped(project.Agents[0]).Tools) != 0 {
		test.Fatalf("removed office entry still applies: %+v", project.OfficeStack)
	}
}

func TestProjectEntryTakesThePlaceOfTheSameOfficeEntry(test *testing.T) {
	project, _, _ := fixture(test)
	sdk := stackapi.Technology{Name: "SDK", Category: "Library", Version: "2"}
	act(test, project, officeCommand("", false, stackapi.Binding{Technology: sdk}))
	project.Mu.Lock()
	revision, agent := project.StackRevision, project.Agents[0].ID
	project.Mu.Unlock()
	own := sdk
	own.Install = "make sdk"
	act(test, project, domain.Command{Action: "stack-save", Revision: revision, Binding: stackapi.Binding{Technology: own, Agents: []int{agent}}})
	project.Mu.Lock()
	defer project.Mu.Unlock()
	tools := project.Equipped(project.Agents[0]).Tools
	if len(tools) != 1 || tools[0].Install != "make sdk" {
		test.Fatalf("the project's own entry should replace the office one: %+v", tools)
	}
}
