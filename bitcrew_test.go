package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Copy the test executable into a temporary PATH as each provider. Its argument
// validation and stream output exercise the real process boundary with no account.
func TestMain(m *testing.M) {
	if os.Getenv("BITCREW_TEST_CLI") == "1" {
		prompt, _ := io.ReadAll(os.Stdin)
		line := string(prompt)
		argv := strings.Join(os.Args[1:], " ")
		codex := strings.Contains(filepath.Base(os.Args[0]), "codex")
		read := strings.Contains(argv, "read-only") || strings.Contains(argv, "Read,Glob,Grep")
		emit := func(obj any) { _ = json.NewEncoder(os.Stdout).Encode(obj) }
		reply := "Changes tested"
		if strings.Contains(line, "Read-only chat") {
			if !read {
				os.Exit(4)
			}
			reply = `{"reply":"Plan ready","tasks":[{"agent":2,"title":"Implement"},{"agent":3,"title":"Review"}]}`
		} else {
			if _, e := os.Stat(".git"); e != nil {
				os.Exit(5)
			}
			fmt.Println("Fixture started")
			if strings.Contains(line, "slow-task") {
				time.Sleep(30 * time.Second)
			}
			if strings.Contains(line, "fail-task") {
				os.Exit(6)
			}
			if !read {
				if err := os.WriteFile("notes.txt", prompt, 0600); err != nil {
					os.Exit(7)
				}
				time.Sleep(90 * time.Millisecond)
				emit(map[string]any{"type": "item.completed", "item": map[string]any{"type": "file_change", "changes": []any{map[string]string{"path": "notes.txt"}}}})
			} else {
				reply = "Read-only findings"
			}
		}
		if codex {
			emit(map[string]any{"type": "item.completed", "item": map[string]string{"type": "agent_message", "text": reply}})
		} else {
			emit(map[string]any{"type": "result", "result": reply})
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func act(t *testing.T, p *Project, c command) any {
	t.Helper()
	id, e := p.apply(c)
	check(t, e)
	return id
}
func key(s string) json.RawMessage { b, _ := json.Marshal(s); return b }
func wait(t *testing.T, p *Project, ok func() bool) {
	t.Helper()
	end := time.After(10 * time.Second)
	for {
		p.mu.Lock()
		ready := ok()
		ch := p.changed
		p.mu.Unlock()
		if ready {
			return
		}
		select {
		case <-end:
			t.Fatal("timed out waiting for scheduler")
		case <-ch:
		}
	}
}
func fixture(t *testing.T) (*Project, string, string) {
	t.Helper()
	d := t.TempDir()
	repo := filepath.Join(d, "source project")
	store := filepath.Join(d, "state")
	check(t, os.Mkdir(repo, 0700))
	_, e := git(repo, "init", "-b", "main")
	check(t, e)
	_, e = git(repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-m", "initial")
	check(t, e)
	self, e := os.Executable()
	check(t, e)
	data, e := os.ReadFile(self)
	check(t, e)
	for _, n := range []string{"codex", "claude"} {
		if runtime.GOOS == "windows" {
			n += ".exe"
		}
		check(t, os.WriteFile(filepath.Join(d, n), data, 0700))
	}
	t.Setenv("PATH", d+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("BITCREW_TEST_CLI", "1")
	p, e := localProject(repo, store, 2)
	check(t, e)
	t.Cleanup(p.close)
	if len(p.Agents) != 0 {
		t.Fatal("new repository has preset agents")
	}
	for i, name := range []string{"Sam", "Taylor", "Casey"} {
		a := Agent{Name: name, Role: "Developer", Provider: "codex", Access: "edit", Timeout: 5, Avatar: i}
		if i == 2 {
			a.Provider = "claude"
			a.Access = "read"
		}
		a.setAppearance()
		act(t, p, command{Action: "agent", Profile: a})
	}
	return p, repo, store
}
func TestManualTeamAndSettings(t *testing.T) {
	p := simulator(false)
	defer p.close()
	for i := 0; i < 8; i++ {
		a := Agent{Avatar: i, Name: fmt.Sprint(i), Role: "Developer", Timeout: 10, Access: "read", Provider: "codex", Effort: "high", Lead: i == 4}
		a.setAppearance()
		act(t, p, command{Action: "agent", Profile: a})
		if _, err := p.apply(command{Action: "agent", Profile: a}); err == nil {
			t.Fatal("duplicate accepted")
		}
	}
	count := 0
	for _, a := range p.Agents {
		if a.Lead {
			count++
			if a.ID != 5 {
				t.Fatal("promotion failed")
			}
		}
	}
	if count != 1 {
		t.Fatal("expected one lead")
	}
	bad := p.Agents[0]
	bad.Model = "--no-such-flag"
	if _, err := p.apply(command{Action: "agent", Profile: bad}); err == nil {
		t.Fatal("invalid ID accepted")
	}
	if !strings.Contains(strings.Join(args(p.Agents[0], false), " "), "read-only") {
		t.Fatal("chat needs read-only mode")
	}
}
func TestRealWorktreesAndApproval(t *testing.T) {
	p, repo, folder := fixture(t)
	head, e := git(repo, "rev-parse", "HEAD")
	check(t, e)
	id := act(t, p, command{Action: "chat", Assignment: Assignment{Agent: 1}, Body: "Plan the work"}).(string)
	wait(t, p, func() bool { return len(p.active) == 0 })
	if len(p.Tasks) != 0 || len(p.message(id).Plan) != 2 {
		t.Fatal("incorrect proposal")
	}
	c := command{Action: "accept", Key: key(id), Assignments: []int{2, 123}}
	if _, e := p.apply(c); e == nil || len(p.Tasks) > 0 {
		t.Fatal("invalid assignment was partly accepted")
	}
	c.Assignments = []int{2, 3}
	act(t, p, c)
	if _, e := p.apply(c); e == nil {
		t.Fatal("duplicate approval accepted")
	}
	wait(t, p, func() bool { return len(p.active) == 0 })
	a, b := p.details(p.Tasks[0]), p.details(p.Tasks[1])
	if a.Folder == b.Folder || a.State != "review" || b.State != "review" || a.Commit == "" || b.Commit != "" || !strings.Contains(a.Diff, "notes.txt") || b.Result != "Read-only findings" {
		t.Fatalf("edit=%+v review=%+v", a, b)
	}
	act(t, p, command{Action: "done", Key: key(a.ID)})
	if actual, _ := git(repo, "rev-parse", "HEAD"); actual != head {
		t.Fatal("main was changed")
	}
	if _, e := os.Stat(filepath.Join(repo, "notes.txt")); !os.IsNotExist(e) {
		t.Fatal("leaked project edits")
	}
	if _, e := localProject(repo, folder, 2); e == nil {
		t.Fatal("project lock absent")
	}
	p.close()
	q, e := localProject(repo, folder, 2)
	check(t, e)
	defer q.close()
	if q.details(q.Tasks[0]).Diff != a.Diff || q.Tasks[0].State != "done" || q.Agents[2].Access != "read" {
		t.Fatal("snapshot did not survive restart")
	}
}
func TestQueueCancellationAndRecovery(t *testing.T) {
	p, repo, folder := fixture(t)
	act(t, p, command{Action: "pause"})
	for _, title := range []string{"slow-task", "next-task", "fail-task"} {
		act(t, p, command{Action: "task", Assignment: Assignment{Agent: 2, Title: title}})
	}
	p.close()
	q, e := localProject(repo, folder, 2)
	check(t, e)
	defer q.close()
	if !q.Paused {
		t.Fatal("queue must pause on restart")
	}
	act(t, q, command{Action: "pause"})
	wait(t, q, func() bool { return strings.Contains(strings.Join(q.Tasks[0].Log, " "), "Fixture started") })
	q.mu.Lock()
	s := q.Tasks[1].State
	q.mu.Unlock()
	if s != "queued" {
		t.Fatal("concurrent assignments on one worker")
	}
	act(t, q, command{Action: "cancel", Key: key("BC-101")})
	wait(t, q, func() bool { return len(q.active) == 0 })
	if q.Tasks[0].State != "canceled" || q.Tasks[1].State != "review" || q.Tasks[2].State != "failed" {
		t.Fatal("wrong terminal states")
	}
}
func TestPrivateAPI(t *testing.T) {
	p := simulator(false)
	s := &service{project: p, host: "127.0.0.1:7330", token: nonce()}
	for _, test := range []struct {
		key, origin string
		status      int
	}{{"", "", 403}, {s.token, "https://example.org", 403}, {s.token, "", 200}} {
		req := httptest.NewRequest("GET", "http://"+s.host+"/api/state", nil)
		req.Header.Set("X-Bitcrew", test.key)
		req.Header.Set("Origin", test.origin)
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, req)
		if w.Code != test.status {
			t.Fatalf("status %d", w.Code)
		}
	}
}
func TestBoundedOutput(t *testing.T) {
	b := &capped{max: 8}
	_, e := io.Copy(b, bytes.NewBufferString("a long diff that must be truncated"))
	check(t, e)
	if !b.cut || b.buf.Len() != 8 {
		t.Fatal("output limit not applied")
	}
}
func TestLegacyImport(t *testing.T) {
	if _, e := exec.LookPath("python3"); e != nil {
		t.Skip("Python only needed by this legacy import test")
	}
	p, repo, base := fixture(t)
	p.close()
	file := filepath.Join(p.folder, "state.json")
	check(t, os.Remove(file))
	data := `{"agents":[{"id":1,"name":"Sam","role":"Lead","avatar":2,"provider":"codex","lead":true}],"tasks":[],"events":[],"messages":[],"serial":1}`
	cmd := exec.Command("python3", "-I", "-S", "-c", "import sqlite3,sys;db=sqlite3.connect(sys.argv[1]);db.execute('create table state (id integer primary key,data text)');db.execute('insert into state values (1,?)',(sys.argv[2],));db.commit()", filepath.Join(p.folder, "project.db"), data)
	check(t, cmd.Run())
	q, e := localProject(repo, base, 2)
	check(t, e)
	defer q.close()
	if q.Agents[0].Name != "Sam" || q.Agents[0].Timeout != 30 {
		t.Fatal("legacy project lost")
	}
}

func TestProjectBrand(t *testing.T) {
	p, repo, store := fixture(t)
	original := p.brandID
	for _, b := range []*Brand{{Name: " ", Color: "#009975"}, {Name: "X", Color: "red"}, {Name: "X", Color: "#00acdf", Logo: []byte("not a PNG")}} {
		if _, err := p.apply(command{Action: "brand", Brand: b}); err == nil {
			t.Fatal("accepted invalid brand")
		}
	}
	act(t, p, command{Action: "brand", Brand: &Brand{Name: "  Juniper  ", Color: "#12ba79"}})
	if original == p.brandID || p.state(false, p.brandID).(map[string]any)["brand"] != nil {
		t.Fatal("brand caching")
	}
	p.close()
	next, err := localProject(repo, store, 1)
	check(t, err)
	defer next.close()
	if next.Brand == nil || next.Brand.Name != "Juniper" || next.Brand.Color != "#12ba79" {
		t.Fatal("brand lost on restart")
	}
	act(t, next, command{Action: "brand"})
	if next.Brand != nil {
		t.Fatal("brand reset failed")
	}
}
