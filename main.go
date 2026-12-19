package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
)

const version = "0.6.1"

//go:embed web
var assets embed.FS

type service struct {
	project                *Project
	host, token, downloads string
	mu                     sync.Mutex
	speechMu               sync.Mutex
	sessions               map[string]*Project
	order                  []string
}

var keyPattern = regexp.MustCompile("^[a-f0-9]{32}$")
var packages = regexp.MustCompile(`^bitcrew-(source|(linux|windows|darwin)-(arm64|amd64))\.zip$`)

func (s *service) lookup(r *http.Request) *Project {
	p := s.session(r)
	if p == nil {
		return nil
	}
	if id := r.Header.Get("X-Project"); id != "" {
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.project(id)
	}
	return p
}
func (s *service) session(r *http.Request) *Project {
	key := r.Header.Get("X-Bitcrew")
	if s.project != nil {
		if subtle.ConstantTimeCompare([]byte(key), []byte(s.token)) != 1 {
			return nil
		}
		return s.project
	}
	if !keyPattern.MatchString(key) {
		return nil
	}
	sample := r.Header.Get("X-Team") != "custom"
	if sample {
		key += "-sample"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if p := s.sessions[key]; p != nil {
		return p
	}
	if len(s.order) >= 24 {
		victim := s.order[0]
		s.order = s.order[1:]
		old := s.sessions[victim]
		delete(s.sessions, victim)
		go old.closeWorkspace()
	}
	s.sessions[key] = demoWorkspace(sample)
	s.order = append(s.order, key)
	return s.sessions[key]
}
func reply(w http.ResponseWriter, status int, data any) {
	if err, ok := data.(error); ok {
		data = map[string]string{"error": err.Error()}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}
func installed(name string) bool { _, err := exec.LookPath(name); return err == nil }
func (p *Project) state(download bool, knownBrand string) any {
	return p.snapshot(download, knownBrand, "")
}

type activity struct {
	Status   string `json:"status"`
	Current  string `json:"current"`
	Latest   string `json:"latest,omitempty"`
	Thinking bool   `json:"thinking"`
}

func (p *Project) snapshot(download bool, knownBrand, knownRoster string) map[string]any {
	// Select the first running job, otherwise the latest pending review.
	// Keep the cost linear in agents + tasks and omit unchanged profiles.
	current := make(map[int]*Task)
	tasks := make([]any, 0, len(p.Tasks))
	for _, t := range p.Tasks {
		prev := current[t.Agent]
		if (t.State == "running" || t.State == "review" || t.State == "blocked") && (prev == nil || prev.State != "running" && (prev.State != "blocked" || t.State != "review")) {
			current[t.Agent] = t
		}
		tasks = append(tasks, map[string]any{"id": t.ID, "agent": t.Agent, "title": t.Title, "time": t.Time, "state": t.State, "next": t.Next, "previous": t.Previous, "pr": t.PR.summary(), "requested": t.Requested, "reportStatus": reviewStatus(t)})
	}
	type profile struct {
		Agent
		activity
	}
	cached := knownRoster != "" && p.rosterID == knownRoster
	updates := make(map[int]activity)
	var profiles []profile
	if !cached {
		profiles = make([]profile, 0, len(p.Agents))
	}
	for _, a := range p.Agents {
		v := activity{Status: "Idle"}
		if t := current[a.ID]; t != nil {
			v.Status, v.Current = "Review", t.Title
			if t.State == "blocked" {
				v.Status = "Blocked"
			}
			if t.State == "running" {
				if len(t.Log) > 0 {
					v.Latest = limit(t.Log[len(t.Log)-1], 180)
				}
				v.Status = "Working"
				if a.Lead {
					v.Status = "Planning"
				}
			}
		}
		if j := p.active[a.ID]; j.key != "" && !strings.HasPrefix(j.key, "BC-") {
			v.Thinking, v.Status = true, "Thinking"
		}
		if !cached {
			profiles = append(profiles, profile{a, v})
		} else if v.Status != "Idle" {
			updates[a.ID] = v
		}
	}
	repo := p.projectName()
	providers := map[string]bool{}
	if !p.demo {
		providers["codex"] = installed("codex")
		for _, name := range []string{"claude", "sbx", "docker", "coderabbit", "gh"} {
			providers[name] = installed(name)
		}
	}
	response := map[string]any{"release": version, "workspace": p.summaries(), "selected": p.slug, "handoffs": p.routes(), "contextFiles": p.ContextFiles, "workflow": p.Workflow, "brandID": p.brandID, "rosterID": p.rosterID, "projectBrand": p.projectBrand(), "former": p.Former, "tasks": tasks, "messages": p.Messages, "events": p.Events, "paused": p.Paused, "demo": p.demo, "downloads": download, "root": p.root, "repo": repo, "branch": p.branch, "jobs": p.jobs, "providers": providers, "version": p.version}
	if !p.demo {
		voiceTools := map[string]bool{}
		for _, name := range speechTools() {
			voiceTools[name] = installed(name)
		}
		response["voiceTools"] = voiceTools
	}
	response["stackRevision"] = p.StackRevision
	response["stackSize"] = len(p.Stack)
	response["conversation"] = p.Talk
	response["dialogueModel"] = localDialogue.Label
	response["talkBudget"] = p.TalkBudget
	response["talkRemaining"] = p.remainingTalk()
	response["lastTalk"] = p.LastTalk
	response["autoAssign"] = p.AutoAssign
	response["autoResume"] = p.AutoResume
	response["extensions"] = extensionList(p.demo)
	if cached {
		response["activity"] = updates
	} else {
		response["agents"] = profiles
	}
	if p.brandID != knownBrand {
		response["brand"] = p.activeBrand()
	}
	return response
}
func (s *service) api(w http.ResponseWriter, r *http.Request) {
	p := s.lookup(r)
	if p == nil {
		reply(w, 403, errors.New("reopen the complete URL printed by Bitcrew"))
		return
	}
	path := r.URL.Path
	if r.Method == "GET" && path == "/api/discover" {
		d, e := scan(r.Context(), p.root, p.demo)
		if e != nil {
			reply(w, 400, e)
			return
		}
		reply(w, 200, d)
		return
	}
	if r.Method == "POST" && path == "/api/extension" {
		p.extensionRequest(w, r)
		return
	}
	if r.Method == "POST" && path == "/api/speech" {
		s.speech(w, r)
		return
	}
	if r.Method == "POST" && path == "/api/action" {
		r.Body = http.MaxBytesReader(w, r.Body, 64000)
		var c command
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || json.NewDecoder(r.Body).Decode(&c) != nil {
			reply(w, 400, errors.New("invalid request"))
			return
		}
		if c.Action == "mount" {
			id, err := p.mount(c.Body)
			if err != nil {
				reply(w, 400, err)
				return
			}
			reply(w, 200, map[string]any{"id": id})
			return
		}
		if c.Action == "rabbit-pr" || c.Action == "publish" || c.Action == "sync" {
			var id string
			_ = json.Unmarshal(c.Key, &id)
			if err := p.github(r.Context(), c.Action, id); err != nil {
				reply(w, 400, err)
				return
			}
			reply(w, 200, map[string]any{"ok": true})
			return
		}
		id, err := p.apply(c)
		if err != nil {
			reply(w, 400, err)
			return
		}
		reply(w, 200, map[string]any{"id": id})
		return
	}
	if id, ok := strings.CutPrefix(path, "/api/live/"); ok && r.Method == "GET" {
		patch, err := p.live(r.Context(), id)
		if err != nil {
			reply(w, 400, err)
			return
		}
		reply(w, 200, map[string]string{"diff": patch})
		return
	}
	if r.Method != "GET" {
		reply(w, 405, errors.New("method not allowed"))
		return
	}
	p.mu.Lock()
	if path == "/api/state" && r.URL.Query().Get("v") == p.version && r.URL.Query().Get("wait") == "1" {
		ch := p.changed
		p.mu.Unlock()
		select {
		case <-ch:
		case <-r.Context().Done():
			return
		case <-time.After(24 * time.Second):
		}
		p.mu.Lock()
	}
	defer p.mu.Unlock()
	if path == "/api/state" {
		if p.failure != nil {
			reply(w, 500, p.failure)
			return
		}
		if r.URL.Query().Get("v") == p.version {
			reply(w, 204, nil)
			return
		}
		b, err := json.Marshal(p.snapshot(s.downloads != "", r.URL.Query().Get("brand"), r.URL.Query().Get("roster")))
		if err != nil {
			reply(w, 500, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
		return
	}
	if path == "/api/stack" {
		reply(w, 200, map[string]any{"revision": p.StackRevision, "entries": p.Stack})
		return
	}
	if path == "/api/context" {
		_, names, err := p.contextDocs(p.ContextFiles)
		if err != nil {
			reply(w, 400, err)
			return
		}
		reply(w, 200, map[string]any{"names": names})
		return
	}
	if key, ok := strings.CutPrefix(path, "/api/tasks/"); ok {
		if t := p.task(key); t != nil {
			reply(w, 200, p.details(t))
			return
		}
	}
	reply(w, 404, errors.New("unknown resource"))
}
func (s *service) handler() http.Handler {
	sub, _ := fs.Sub(assets, "web")
	files := http.FileServerFS(sub)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		policy := "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'"
		if s.project != nil {
			if r.Host != s.host || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+s.host) {
				http.Error(w, "local access only", 403)
				return
			}
			policy += "; frame-ancestors 'none'"
		}
		h.Set("Content-Security-Policy", policy)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			s.api(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "method not allowed", 405)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		if s.downloads != "" && (packages.MatchString(name) || name == "SHA256SUMS.txt") {
			h.Set("Content-Disposition", "attachment; filename="+name)
			http.ServeFile(w, r, filepath.Join(s.downloads, name))
			return
		}
		switch filepath.Ext(name) {
		case ".mp3":
			h.Set("Content-Type", "audio/mpeg")
		case ".webp":
			h.Set("Content-Type", "image/webp")
		case ".js":
			h.Set("Content-Type", "text/javascript; charset=utf-8")
		case ".css":
			h.Set("Content-Type", "text/css; charset=utf-8")
		}
		files.ServeHTTP(w, r)
	})
}
func run() error {
	var repos []string
	flag.Func("repo", "Git repository, repeat for multiple projects (default current directory)", func(v string) error { repos = append(repos, v); return nil })
	port := flag.Int("port", 7432, "local port, 0 for a free one")
	demo := flag.Bool("demo", false, "use temporary simulated data")
	noOpen := flag.Bool("no-open", false, "only print the private link")
	jobs := flag.Int("jobs", 2, "simultaneous local jobs, 1–16")
	dir := flag.String("state-dir", "", "data directory outside the repository")
	preview := flag.String("preview", "", "host simulator only, with release archive directory")
	v := flag.Bool("version", false, "print version")
	doctor := flag.Bool("doctor", false, "check local executables")
	build := flag.Bool("build-runner", false, "build the optional local Docker provider image")
	discover := flag.Bool("scan-stack", false, "inspect the selected Git project and print suggestions as JSON")
	adapters := flag.String("adapters", "", "trusted local extension definitions (absolute JSON path)")
	llama := flag.String("llama-cli", "", "absolute path to the optional llama.cpp command")
	model := flag.String("dialogue-model", "", "optional local GGUF chat model for office conversations only")
	label := flag.String("dialogue-label", "Local GGUF", "display name of the office conversation model")
	flag.Parse()
	if err := configureDialogue(*llama, *model, *label); err != nil {
		return err
	}
	protectSecrets()
	if *adapters != "" {
		if err := loadExtensions(*adapters); err != nil {
			return err
		}
	}
	if *discover {
		if len(repos) > 1 || *demo {
			return errors.New("select one local repository")
		}
		root := "."
		if len(repos) == 1 {
			root = repos[0]
		}
		d, err := scan(context.Background(), root, false)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(d)
	}
	if *build {
		return buildRunner()
	}
	if *v {
		fmt.Println("bitcrew", version)
		return nil
	}
	if *doctor {
		fmt.Println("speech  built-in English voices")
		for _, name := range append([]string{"git", "codex", "claude", "docker", "sbx", "gh", "coderabbit"}, speechTools()...) {
			path, err := exec.LookPath(name)
			if err != nil {
				path = "missing"
			}
			fmt.Printf("%s  %s\n", name, path)
		}
		diagnoseDocker()
		return nil
	}
	if flag.NArg() > 0 || *demo && len(repos) > 0 || *preview != "" && !*demo || *jobs < 1 || *jobs > 16 {
		return errors.New("invalid options, see bitcrew --help. Hosted preview requires --demo")
	}
	host := "127.0.0.1"
	if *preview != "" {
		host = "0.0.0.0"
	}
	listener, err := net.Listen("tcp4", fmt.Sprintf("%s:%d", host, *port))
	if err != nil {
		return err
	}
	defer listener.Close()
	s := &service{host: listener.Addr().String(), downloads: *preview, sessions: map[string]*Project{}}
	url := "http://" + s.host + "/"
	if !*demo {
		if len(repos) == 0 {
			repos = []string{"."}
		}
		if *dir == "" {
			home, e := os.UserHomeDir()
			if e != nil {
				return e
			}
			*dir = filepath.Join(home, ".bitcrew")
		}
		var ps []*Project
		for _, path := range repos {
			p, err := localProject(path, *dir, *jobs)
			if err != nil {
				for _, q := range ps {
					q.close()
				}
				return fmt.Errorf("%s: %w. Use --demo to explore without a project", path, err)
			}
			ps = append(ps, p)
		}
		s.project = connect(ps...)
		defer s.project.closeWorkspace()
		s.token = nonce()
		url += "#" + s.token
	}
	srv := &http.Server{Handler: s.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 50 * time.Second, MaxHeaderBytes: 16384}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); srv.Close() }()
	fmt.Printf("Bitcrew %s\n%s\nPress Ctrl+C to stop. Keep this link private.\n", version, url)
	if !*noOpen && *preview == "" {
		go func() {
			if err := openBrowser(url); err != nil {
				log.Print("Open the URL above in your browser.")
			}
		}()
	}
	if err = srv.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
