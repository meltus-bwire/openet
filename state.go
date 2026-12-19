package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type Agent struct {
	deskRoot     string
	conversation bool
	tools        []Technology
	Sandbox      Sandbox `json:"sandbox"`
	Desk         int     `json:"desk"`
	Outfit       string  `json:"outfit,omitempty"`
	Fabric       string  `json:"fabric,omitempty"`
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Role         string  `json:"role"`
	Lead         bool    `json:"lead"`
	Provider     string  `json:"provider"`
	Model        string  `json:"model"`
	Instructions string  `json:"instructions"`
	Avatar       int     `json:"avatar"`
	Gender       string  `json:"gender"`
	Tone         int     `json:"tone"`
	Access       string  `json:"access"`
	Effort       string  `json:"effort"`
	Timeout      int     `json:"timeout"`
}
type Assignment struct {
	Agent   int    `json:"agent"`
	Title   string `json:"title"`
	Details string `json:"details"`
}
type Task struct {
	AwaitReview  bool     `json:"awaitReview,omitempty"`
	Corrected    bool     `json:"corrected,omitempty"`
	Need         string   `json:"need,omitempty"`
	Resumes      int      `json:"resumes,omitempty"`
	Technologies []string `json:"technologies,omitempty"`
	Waiting      string   `json:"waiting,omitempty"`
	Report       *Report  `json:"report,omitempty"`
	Requested    bool     `json:"requested,omitempty"`
	stopReview   context.CancelFunc
	Sandbox      Sandbox `json:"sandbox"`
	Route        string  `json:"route,omitempty"`
	Previous     string  `json:"previous,omitempty"`
	Next         string  `json:"next,omitempty"`
	Feedback     string  `json:"feedback,omitempty"`
	PR           *Pull   `json:"pr,omitempty"`
	Assignment
	ID       string   `json:"id"`
	State    string   `json:"state"`
	Time     int64    `json:"time"`
	Log      []string `json:"log"`
	Branch   string   `json:"branch"`
	Base     string   `json:"base"`
	Folder   string   `json:"folder"`
	Commit   string   `json:"commit"`
	Diff     string   `json:"diff"`
	Result   string   `json:"result"`
	Provider string   `json:"provider"`
	Model    string   `json:"model"`
	Access   string   `json:"access"`
	Stored   bool     `json:"stored,omitempty"`
	Sample   bool     `json:"sample,omitempty"`
}
type Message struct {
	Room     string       `json:"room,omitempty"`
	Scene    string       `json:"scene,omitempty"`
	Model    string       `json:"model,omitempty"`
	Route    string       `json:"route,omitempty"`
	ID       string       `json:"id"`
	Agent    int          `json:"agent,omitempty"`
	To       int          `json:"to,omitempty"`
	Time     int64        `json:"time"`
	Body     string       `json:"body"`
	Task     string       `json:"task,omitempty"`
	Pending  bool         `json:"pending,omitempty"`
	Decision string       `json:"decision,omitempty"`
	Plan     []Assignment `json:"plan,omitempty"`
}
type State struct {
	TalkBudget    int            `json:"talkBudget,omitempty"`
	TalkSpent     int            `json:"talkSpent,omitempty"`
	TalkDay       string         `json:"talkDay,omitempty"`
	LastTalk      int64          `json:"lastTalk,omitempty"`
	Stack         []Binding      `json:"stack,omitempty"`
	StackRevision string         `json:"stackRevision,omitempty"`
	AutoAssign    bool           `json:"autoAssign,omitempty"`
	AutoResume    bool           `json:"autoResume,omitempty"`
	ContextFiles  []string       `json:"contextFiles,omitempty"`
	Handoffs      []*Handoff     `json:"handoffs,omitempty"`
	Workflow      Workflow       `json:"workflow"`
	BrandRevision string         `json:"brandRevision,omitempty"`
	Brand         *Brand         `json:"brand,omitempty"`
	Format        int            `json:"format"`
	Agents        []Agent        `json:"agents"`
	Former        map[int]string `json:"former"`
	Serial        int            `json:"serial"`
	Messages      []*Message     `json:"messages"`
	Events        []*Message     `json:"events"`
	Tasks         []*Task        `json:"tasks"`
	Paused        bool           `json:"paused"`
}

type job struct {
	key    string
	cancel context.CancelFunc
}
type Project struct {
	Talk     *Conversation
	label    string
	space    *workspace
	slug     string
	syncing  bool
	brandID  string
	rosterID string
	office   officeBrand
	mu       *sync.Mutex
	workers  sync.WaitGroup
	State
	jobs                 int
	folder, root, branch string
	demo, closing        bool
	failure              error
	lock                 *os.File
	active               map[int]job
	changed              chan struct{}
	version              string
}

func nonce() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf[:])
}
func now() int64 { return time.Now().UnixMilli() }
func limit(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}
func valid(s string, n int) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= n && !strings.ContainsRune(s, 0)
}
func newProject(jobs int) *Project {
	p := &Project{mu: &sync.Mutex{}, brandID: nonce(), rosterID: nonce(), State: State{Format: 2, Agents: []Agent{}, Tasks: []*Task{}, Events: []*Message{}, Messages: []*Message{}, Former: map[int]string{}}, jobs: jobs, active: map[int]job{}, version: nonce(), changed: make(chan struct{})}
	return p
}
func (p *Project) agent(id int) *Agent {
	for i := range p.Agents {
		if p.Agents[i].ID == id {
			return &p.Agents[i]
		}
	}
	return nil
}
func (p *Project) task(id string) *Task {
	for _, t := range p.Tasks {
		if t.ID == id {
			return t
		}
	}
	return nil
}
func (p *Project) message(id string) *Message {
	for _, m := range p.Messages {
		if m.ID == id {
			return m
		}
	}
	return nil
}
func (p *Project) event(a int, s string) {
	p.Events = append(p.Events, &Message{Agent: a, Body: s, Time: now()})
	if len(p.Events) > 400 {
		p.Events = p.Events[len(p.Events)-400:]
	}
}
func (p *Project) say(a int, s string) *Message {
	m := &Message{ID: nonce(), Agent: a, Body: s, Time: now()}
	p.Messages = append(p.Messages, m)
	return m
}
func (p *Project) notify() {
	for _, q := range p.all() {
		close(q.changed)
		q.changed = make(chan struct{})
		q.version = nonce()
	}
}

// Changes are serialized under mu. Only durable transitions are written to disk.
// A failed write halts dispatch instead of launching work that cannot be recovered.
func (p *Project) save() error {
	p.notify()
	if p.demo {
		return nil
	}
	b, err := json.Marshal(p.State)
	if err == nil {
		err = atomicWrite(p.folder, b)
	}
	if err != nil {
		p.failure = fmt.Errorf("save failed, dispatch stopped: %w", err)
		log.Print(p.failure)
		return p.failure
	}
	return nil
}
func atomicWrite(folder string, b []byte) error { return saveFile(folder, "state.json", b) }
func saveFile(folder, name string, b []byte) error {
	f, err := os.CreateTemp(folder, ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(folder, name))
}

// Only run on the first upgrade of a v0.1 project. No Python dependencies on new installs.
func legacy(path string) ([]byte, error) {
	script := "import sqlite3,sys,pathlib;db=sqlite3.connect(pathlib.Path(sys.argv[1]).as_uri()+'?mode=ro',uri=True);sys.stdout.buffer.write(db.execute('select data from state where id=1').fetchone()[0].encode())"
	for _, name := range []string{"python3", "python", "py"} {
		if exe, e := exec.LookPath(name); e == nil {
			if b, e := exec.Command(exe, "-I", "-S", "-c", script, path).Output(); e == nil {
				return b, nil
			}
		}
	}
	return nil, fmt.Errorf("close v0.1 and make Python 3 available for the one-time import of %s", path)
}
func localProject(repo, base string, jobs int) (*Project, error) {
	root, err := git(repo, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	root, err = filepath.EvalSymlinks(filepath.FromSlash(root))
	if err != nil {
		return nil, err
	}
	branch, err := git(root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return nil, errors.New("repository needs a first commit")
	}
	abs, err := filepath.Abs(base)
	if err != nil {
		return nil, err
	}
	if resolved, e := filepath.EvalSymlinks(abs); e == nil {
		abs = resolved
	}
	folder := filepath.Join(abs, fmt.Sprintf("%x", sha256.Sum256([]byte(root)))[:20])
	if rel, e := filepath.Rel(root, folder); e == nil && filepath.IsLocal(rel) {
		return nil, errors.New("use a state directory outside the repository")
	}
	if err = os.MkdirAll(folder, 0700); err != nil {
		return nil, err
	}
	lock, err := projectLock(filepath.Join(folder, "active.lock"))
	if err != nil {
		return nil, fmt.Errorf("cannot lock project, check for another Bitcrew window: %w", err)
	}
	p := newProject(jobs)
	p.root = root
	p.folder = folder
	p.branch = branch
	p.lock = lock
	ok := false
	defer func() {
		if !ok {
			lock.Close()
		}
	}()
	if err = p.loadOffice(); err != nil {
		return nil, fmt.Errorf("load office branding: %w", err)
	}
	b, err := os.ReadFile(filepath.Join(folder, "state.json"))
	upgrade := false
	if os.IsNotExist(err) {
		path := filepath.Join(folder, "project.db")
		if _, e := os.Stat(path); e == nil {
			b, err = legacy(path)
			upgrade = true
		} else if os.IsNotExist(e) {
			err = nil
		} else {
			err = e
		}
	}
	if err != nil {
		return nil, err
	}
	if b != nil {
		if err = json.Unmarshal(b, &p.State); err != nil {
			return nil, fmt.Errorf("invalid project file, original left intact: %w", err)
		}
		if err = p.Brand.validate(); err != nil {
			return nil, err
		}
		if p.Format != 2 {
			return nil, errors.New("unsupported state version")
		}
		occupied := make(map[int]bool, len(p.Agents))
		for _, a := range p.Agents {
			if a.Desk != 0 {
				if occupied[a.Desk] {
					return nil, fmt.Errorf("duplicate saved desk %d", a.Desk)
				}
				occupied[a.Desk] = true
			}
		}
		free := 1
		for i, a := range p.Agents {
			if upgrade {
				a.setAppearance()
				a.Timeout = 30
				a.Access = "edit"
			}
			if a.Desk == 0 {
				for occupied[free] {
					free++
				}
				a.Desk = free
				free++
			}
			if err := a.prepare(); err != nil {
				return nil, fmt.Errorf("invalid saved agent %d: %w", a.ID, err)
			}
			p.Agents[i] = a
		}
		for _, b := range p.Stack {
			if err := p.checkBinding(b); err != nil || !keyPattern.MatchString(b.ID) {
				return nil, fmt.Errorf("invalid stack settings for %s", b.Name)
			}
		}
		for _, t := range p.Tasks {
			if t.Report != nil && t.Report.Status == "Running" {
				t.Report = &Report{Status: "Incomplete", Message: "Review interrupted at shutdown."}
			}
			if t.State == "running" {
				t.State = "failed"
				t.Result = "Interrupted at shutdown. Inspect the worktree before retrying."
			}
			if t.State != "queued" {
				p.archive(t)
			}
			if t.State == "queued" {
				p.Paused = true
			}
		}
		for _, m := range p.Messages {
			if m.Pending {
				m.Pending = false
				m.Body = "Interrupted. Send again to retry."
			}
		}
	}
	for _, h := range p.Handoffs {
		switch h.Status {
		case "lead", "relaying", "planning", "sent":
			h.Status = "error"
			h.Reply = "Interrupted. Retry when both projects are open."
		}
	}
	if err = p.save(); err != nil {
		return nil, err
	}
	ok = true
	return p, nil
}
func (p *Project) close() {
	p.mu.Lock()
	p.closing = true
	for _, t := range p.Tasks {
		if t.stopReview != nil {
			t.stopReview()
		}
	}
	for _, j := range p.active {
		j.cancel()
	}
	p.notify()
	p.mu.Unlock()
	p.workers.Wait()
	if p.lock != nil {
		p.lock.Close()
	}
}

var models = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./:+-]{0,99}$`)
var looks = map[string][4]int{"woman": {3, 0, 5, 6}, "man": {4, 1, 7, 2}}

func (a *Agent) setAppearance() {
	for gender, ids := range looks {
		for tone, id := range ids {
			if a.Avatar == id {
				a.Gender = gender
				a.Tone = tone
				return
			}
		}
	}
}

// Resolve defaults before saving profiles or starting providers. Old task
// snapshots keep their original settings, even when the profile changes.
func (a *Agent) prepare() error {
	if err := a.Sandbox.check(); err != nil {
		return err
	}
	if a.Sandbox.Reuse && a.Access != "edit" {
		return errors.New("dedicated SBX is for edit agents only")
	}
	if a.claudeSBXEdit() {
		switch a.Sandbox.ClaudePermissions {
		case "":
			a.Sandbox.ClaudePermissions = "full"
		case "full", "acceptEdits":
		default:
			return errors.New("choose a supported Claude permissions mode")
		}
	} else if a.Sandbox.ClaudePermissions != "" {
		return errors.New("Claude permissions require Claude Code, Edit worktree and Docker Sandboxes")
	}
	// Desk numbers must round-trip through the browser as exact integers.
	if a.Desk < 1 || int64(a.Desk) > 1<<53-1 {
		return errors.New("choose a desk")
	}
	switch a.Outfit {
	case "", "original", "hoodie", "branded":
	default:
		return errors.New("choose an outfit")
	}
	if a.Fabric != "" && !regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`).MatchString(a.Fabric) {
		return errors.New("invalid fabric color")
	}
	if !valid(a.Name, 22) || !valid(a.Role, 48) {
		return errors.New("enter a name and role")
	}
	if extensionID.MatchString(a.Provider) && a.Sandbox.isolated() {
		return errors.New("choose Native or a trusted runtime adapter for a custom provider")
	}
	if a.Provider != "codex" && a.Provider != "claude" && !extensionID.MatchString(a.Provider) {
		return errors.New("choose a provider")
	}
	if a.Model != "" && !models.MatchString(a.Model) {
		return errors.New("invalid model ID")
	}
	if a.Timeout < 1 || a.Timeout > 180 {
		return errors.New("timeout must be 1–180 minutes")
	}
	if a.Access != "edit" && a.Access != "read" {
		return errors.New("choose task permissions")
	}
	if a.Effort != "" && a.Effort != "low" && a.Effort != "medium" && a.Effort != "high" {
		return errors.New("choose a supported reasoning level")
	}
	if len([]rune(a.Instructions)) > 4000 || strings.ContainsRune(a.Instructions, 0) {
		return errors.New("invalid instructions")
	}
	ids, ok := looks[a.Gender]
	if !ok || a.Tone < 0 || a.Tone > 3 || ids[a.Tone] != a.Avatar {
		return errors.New("choose a valid appearance")
	}
	return nil
}

// Keep bulky completed output out of the queue and state snapshots. A write
// failure leaves the full details inline, preserving data on the next save.
type runDetail struct {
	Log    []string
	Diff   string
	Result string
}

var taskID = regexp.MustCompile(`^BC-[0-9]+$`)

func (p *Project) archive(t *Task) {
	if p.demo || t.Stored || !taskID.MatchString(t.ID) {
		return
	}
	data, e := json.Marshal(runDetail{t.Log, t.Diff, t.Result})
	if e != nil {
		return
	}
	root := filepath.Join(p.folder, "runs")
	if os.MkdirAll(root, 0700) != nil || saveFile(root, t.ID+".json", data) != nil {
		return
	}
	t.Log = nil
	t.Diff = ""
	t.Result = ""
	t.Stored = true
}
func (p *Project) details(t *Task) Task {
	out := *t
	if !t.Stored || !taskID.MatchString(t.ID) {
		return out
	}
	b, e := os.ReadFile(filepath.Join(p.folder, "runs", t.ID+".json"))
	var d runDetail
	if e != nil || json.Unmarshal(b, &d) != nil {
		out.Result = "Run details unavailable. Check the task worktree and local history."
		return out
	}
	out.Log = d.Log
	out.Diff = d.Diff
	out.Result = d.Result
	return out
}
