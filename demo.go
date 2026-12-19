package main

func simulator(example bool) *Project {
	p := newProject(2)
	p.demo = true
	p.root = "Sample project"
	if example {
		p.Workflow.Reviewer = "CodeRabbit"
	}
	p.branch = "main"
	if !example {
		return p
	}
	for i, name := range []string{"Nova", "Kai", "Milo", "Luna"} {
		a := Agent{Desk: i + 1, ID: i + 1, Name: name, Lead: i == 0, Provider: "codex", Role: []string{"Team lead", "Frontend developer", "Backend developer", "QA engineer"}[i], Timeout: 30, Access: "edit", Avatar: i}
		a.setAppearance()
		p.Agents = append(p.Agents, a)
		p.Serial++
		t := p.add(Assignment{i + 1, []string{"Plan authentication flow", "Build sign-in page", "Add session endpoints", "Test password reset"}[i], "Authentication milestone"})
		t.State = []string{"running", "running", "review", "queued"}[i]
		t.Time -= int64(240000 - i*50000)
		t.Sample = true
		t.Log = []string{"Sample task · " + t.Title}
		if i == 2 {
			t.PR = &Pull{Number: 18, State: "OPEN", Checks: "Passing", Decision: "Review required", Branch: "session-endpoints"}
			t.PR.Matched = true
			t.PR.Inline = []Finding{{Author: "coderabbitai[bot]", Path: "api/session.go", Line: 15, Body: "Sample finding · Add a test for repeated sign-outs so the session handler has a defined response when the cookie is already gone."}}
			t.Log = append(t.Log, "$ go test ./...", "ok   orbit/api   0.42s", "Edited api/session.go")
			t.Result = "Example only. Ready for review."
			t.Diff = sampleDiff(t)
		}
	}
	p.say(1, "I’ve split the auth work into four tasks. Kai, you’re on sign-in.").Time -= 190000
	p.say(2, "I’m working on the form and validation states.").Time -= 123000
	p.say(3, "Session endpoints are ready for review.").Time -= 49000
	return p
}
func sampleDiff(t *Task) string {
	if t.Sample && t.Agent == 3 {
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
	return "Example only · no files changed\n- [ ] " + t.Title + "\n+ [x] " + t.Title
}
