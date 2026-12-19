package service

import (
	"github.com/meltus-bwire/openet/internal/project/internal/domain"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	forgeapi "github.com/meltus-bwire/openet/internal/forge/api"
	reviewapi "github.com/meltus-bwire/openet/internal/review/api"
)

// Simulator builds an in-memory demo project.
// @param env carries the shared services
// @param example true to include the sample team, tasks and messages
// @returns the demo project.
func Simulator(env *Env, example bool) *Project {
	project := newProject(env, demoJobs)
	project.Simulated = true
	project.Root = "Sample project"
	if example {
		project.Workflow.Reviewer = reviewerCodeRabbit
	}
	project.Branch = branchMain
	if !example {
		return project
	}
	for index, name := range []string{argumentNova, argumentKai, argumentMilo, argumentLuna} {
		agent := agentapi.Agent{Desk: index + 1, ID: index + 1, Name: name, Lead: index == 0, Provider: providerCodex, Role: []string{"Team lead", "Frontend developer", "Backend developer", "QA engineer"}[index], Timeout: sampleTimeoutMinutes, Access: agentapi.AccessEdit, Avatar: index}
		agent.SetAppearance()
		project.Agents = append(project.Agents, agent)
		project.Serial++
		task := project.Add(domain.Assignment{Agent: index + 1, Title: []string{"Plan authentication flow", "Build sign-in page", "Add session endpoints", "Test password reset"}[index], Details: "Authentication milestone"})
		task.State = []string{argumentRunning, argumentRunning, argumentReview, argumentQueued}[index]
		task.Time -= int64(sampleTaskAgeMilliseconds - index*sampleTaskSpacingMilliseconds)
		task.Sample = true
		task.Log = []string{"Sample task · " + task.Title}
		if index == expectedIndex {
			task.PR = &forgeapi.Pull{Number: samplePullNumber, State: forgeapi.PullOpen, Checks: checksPassing, Decision: "Review required", Branch: branchSessionEndpoints}
			task.PR.Matched = true
			task.PR.Inline = []reviewapi.Finding{{Author: "coderabbitai[bot]", Path: pathApiSessionGo, Line: sampleFindingLine, Body: "Sample finding · Add a test for repeated sign-outs so the session handler has a defined response when the cookie is already gone."}}
			task.Log = append(task.Log, "$ go test ./...", "ok   orbit/api   0.42s", "Edited api/session.go")
			task.Result = "Example only. Ready for review."
			task.Diff = SampleDiff(task)
		}
	}
	project.Say(1, "I’ve split the auth work into four tasks. Kai, you’re on sign-in.").Time -= firstMessageAgeMilliseconds
	project.Say(secondSpeaker, "I’m working on the form and validation states.").Time -= secondMessageAgeMilliseconds
	project.Say(thirdSpeaker, "Session endpoints are ready for review.").Time -= thirdMessageAgeMilliseconds
	return project
}

// SampleDiff builds the example diff shown for a sample task.
// @param task the sample task
// @returns a fixed session API diff for the expected demo agent, otherwise a one-line
// checklist diff of the task title.
func SampleDiff(task *domain.Task) string {
	if task.Sample && task.Agent == expectedAgent {
		return `diff --git a/api/session.go b/api/session.go
--- a/api/session.go
+++ b/api/session.go
@@ -12,4 +12,6 @@ func routes(mux *http.ServeMux) {
     mux.HandleFunc("GET /health", health)
-    mux.HandleFunc("/login", login)
+    mux.HandleFunc("POST /session", login)
+    mux.HandleFunc("GET /session", session)
+    mux.HandleFunc("DELETE /session", logout)
     mux.HandleFunc("GET /profile", profile)
 }
diff --git a/api/session_test.go b/api/session_test.go
new file mode 100644
--- /dev/null
+++ b/api/session_test.go
@@ -0,0 +1,10 @@
+package api
+
+import "testing"
+
+func TestSession(t *testing.T) {
+    got := request("GET", "/session")
+    if got.StatusCode != 401 {
+        t.Fatal("missing credentials should return 401")
+    }
+}`
	}
	return "Example only · no files changed\n- [ ] " + task.Title + "\n+ [x] " + task.Title
}
