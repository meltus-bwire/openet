package service

import (
	"context"
	"os"
	"strings"
	"testing"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func appoint(test *testing.T, project *projectapi.Project) {
	test.Helper()
	profile := agentapi.Agent{Name: " Ada ", Role: "CTO", Provider: "claude", Timeout: 5, Access: "edit", Lead: true, Interactive: true, ID: 2, Sandbox: agentapi.Sandbox{Mode: "native"}}
	act(test, project, domain.Command{Action: "office-cto", Revision: project.OfficeSettings.Revision, Profile: profile})
}

func TestOfficeCTOIsAReadOnlyAgentOutsideEveryTeam(test *testing.T) {
	project, _, store := fixture(test)
	appoint(test, project)
	cto := project.OfficeSettings.CTO
	if cto == nil || cto.ID != projectapi.OfficeCTOID || cto.Name != "Ada" || cto.Access != "read" || cto.Lead || cto.Interactive || project.Agent(cto.ID) != nil {
		test.Fatalf("the CTO must be read-only and outside the team: %+v", cto)
	}
	stale := domain.Command{Action: "office-cto", Revision: "stale", Profile: *cto}
	if _, err := Apply(project, context.Background(), stale); err == nil {
		test.Fatal("a stale revision was accepted")
	}
	bad := domain.Command{Action: "office-cto", Revision: project.OfficeSettings.Revision, Profile: agentapi.Agent{Name: "Ada", Role: "CTO", Provider: "claude", Model: "--flag", Timeout: 5, Sandbox: agentapi.Sandbox{Mode: "native"}}}
	if _, err := Apply(project, context.Background(), bad); err == nil || project.OfficeSettings.CTO.Name != "Ada" {
		test.Fatal("an invalid CTO replaced the valid one")
	}
	project.Close()
	reopened, err := projectapi.OpenProject(testEnv(), project.Root, store, 2)
	if err != nil {
		test.Fatal(err)
	}
	defer reopened.Close()
	if reopened.OfficeSettings.CTO == nil || reopened.OfficeSettings.CTO.Name != "Ada" {
		test.Fatalf("the CTO was not kept: %+v", reopened.OfficeSettings.CTO)
	}
	act(test, reopened, domain.Command{Action: "office-cto-remove", Revision: reopened.OfficeSettings.Revision})
	if reopened.OfficeSettings.CTO != nil {
		test.Fatal("the CTO was not removed")
	}
}

func TestBriefingNeedsACTOAnObjectiveAndProjectsWithLeads(test *testing.T) {
	project, _, _ := fixture(test)
	command := domain.Command{Action: "brief", Body: "Ship notes", Targets: []string{project.Slug}}
	if _, err := Apply(project, context.Background(), command); err == nil {
		test.Fatal("briefing worked without a CTO")
	}
	appoint(test, project)
	for name, bad := range map[string]domain.Command{
		"no objective": {Action: "brief", Body: " ", Targets: []string{project.Slug}},
		"no projects":  {Action: "brief", Body: "Ship notes"},
		"unknown":      {Action: "brief", Body: "Ship notes", Targets: []string{"missing"}},
		"twice":        {Action: "brief", Body: "Ship notes", Targets: []string{project.Slug, project.Slug}},
	} {
		if _, err := Apply(project, context.Background(), bad); err == nil {
			test.Fatalf("%s: accepted", name)
		}
	}
	if len(project.Messages) != 0 || len(project.Briefs) != 0 {
		test.Fatal("a rejected briefing left messages or briefs behind")
	}
}

func TestCTOBriefReachesTheLeadWhoPlansForTheTeam(test *testing.T) {
	project, _, _ := fixture(test)
	record := testkit.RecordPrompts(test)
	appoint(test, project)
	id := act(test, project, domain.Command{Action: "brief", Body: "Ship notes", Targets: []string{project.Slug}}).(string)
	project.Mu.Lock()
	if message := project.Message(id); message == nil || message.Agent != projectapi.OfficeCTOID || !message.Pending {
		project.Mu.Unlock()
		test.Fatalf("the CTO must answer in a pending message: %+v", message)
	}
	project.Mu.Unlock()
	wait(test, project, func() bool { return !project.Message(id).Pending })
	wait(test, project, func() bool { return len(project.Active) == 0 && planned(project) != nil })
	project.Mu.Lock()
	defer project.Mu.Unlock()
	if body := project.Message(id).Body; !strings.HasPrefix(body, "Sent briefs to the leads of 1 project") {
		test.Fatalf("CTO message: %q", body)
	}
	delivered := false
	for _, message := range project.Messages {
		if message.Agent == 0 && message.To == 1 && strings.HasPrefix(message.Body, "Brief from the office CTO Ada.") && strings.Contains(message.Body, "Ship the notes feature in") {
			delivered = true
		}
	}
	plan := planned(project)
	if !delivered || len(project.Briefs) != 0 || plan.Agent != 1 || len(plan.Plan) != 2 || plan.Decision != "" || len(project.Tasks) != 0 {
		test.Fatalf("delivered=%v briefs=%d plan=%+v tasks=%d", delivered, len(project.Briefs), plan, len(project.Tasks))
	}
	if prompt, _ := os.ReadFile(record); !strings.Contains(string(prompt), "Brief from the office CTO Ada.") {
		test.Fatalf("the lead was not asked to plan the brief: %q", prompt)
	}
}

func TestBriefWaitsWhileTheLeadIsBusy(test *testing.T) {
	project, _, _ := fixture(test)
	project.Mu.Lock()
	defer project.Mu.Unlock()
	project.Briefs = append(project.Briefs, &projectapi.Brief{ID: "one", From: "Ada", Body: "Ship notes"})
	project.Paused = true
	Schedule(project)
	if len(project.Briefs) != 1 || len(project.Messages) != 0 {
		test.Fatal("a brief was delivered while the queue was paused")
	}
}

func TestOfficeCTOGetsTheStandardNetworkOfAnIsolatedEnvironment(test *testing.T) {
	project, _, _ := fixture(test)
	for mode, network := range map[string]string{"sbx": "policy", "docker": "restricted", "native": ""} {
		profile := agentapi.Agent{Name: "Ada", Role: "CTO", Provider: "claude", Timeout: 5, Sandbox: agentapi.Sandbox{Mode: mode}}
		act(test, project, domain.Command{Action: "office-cto", Revision: project.OfficeSettings.Revision, Profile: profile})
		if cto := project.OfficeSettings.CTO; cto == nil || cto.Sandbox.Mode != mode || cto.Sandbox.Network != network {
			test.Fatalf("%s: %+v", mode, cto)
		}
	}
	offline := agentapi.Agent{Name: "Ada", Role: "CTO", Provider: "claude", Timeout: 5, Sandbox: agentapi.Sandbox{Mode: "docker", Network: "offline"}}
	act(test, project, domain.Command{Action: "office-cto", Revision: project.OfficeSettings.Revision, Profile: offline})
	if project.OfficeSettings.CTO.Sandbox.Network != "offline" {
		test.Fatal("a network mode that was chosen explicitly was replaced")
	}
	wrong := agentapi.Agent{Name: "Ada", Role: "CTO", Provider: "claude", Timeout: 5, Sandbox: agentapi.Sandbox{Mode: "sbx", Network: "restricted"}}
	if _, err := Apply(project, context.Background(), domain.Command{Action: "office-cto", Revision: project.OfficeSettings.Revision, Profile: wrong}); err == nil {
		test.Fatal("a network mode the environment does not offer was accepted")
	}
}
