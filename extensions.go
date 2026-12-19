package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Adapter binaries are owner-installed and selected at CLI startup. A browser
// or project file can only refer to a known ID. No shell expansion is used.
var extensionID = regexp.MustCompile(`^ext-[a-z0-9][a-z0-9-]{0,39}$`)

type Extension struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Executable string   `json:"executable"`
	Args       []string `json:"args"`
}

var extensions = map[string]Extension{}

func loadExtensions(file string) error {
	if !filepath.IsAbs(file) {
		return errors.New("provide an absolute path to your trusted adapters file")
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	var defs []Extension
	dec := json.NewDecoder(io.LimitReader(f, 256<<10))
	dec.DisallowUnknownFields()
	if dec.Decode(&defs) != nil || dec.Decode(new(any)) != io.EOF {
		return errors.New("expected a JSON array of adapter definitions")
	}
	result := map[string]Extension{}
	for _, e := range defs {
		if !extensionID.MatchString(e.ID) || result[e.ID].ID != "" || !slices.Contains([]string{"provider", "runtime", "review", "forge", "deploy"}, e.Kind) || !filepath.IsAbs(e.Executable) {
			return fmt.Errorf("invalid or duplicate adapter %q", e.ID)
		}
		info, err := os.Stat(e.Executable)
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("missing adapter executable for %s", e.ID)
		}
		result[e.ID] = e
	}
	extensions = result
	return nil
}
func extensionList(demo bool) map[string]string {
	out := map[string]string{}
	if !demo {
		for k, v := range extensions {
			out[k] = v.Kind
		}
	}
	return out
}
func extensionProvider(ctx context.Context, a Agent, dir, prompt string, write bool, log func(string)) (string, error) {
	ext := extensions[a.Provider]
	mode := "provider"
	if extensionID.MatchString(a.Sandbox.Mode) {
		ext = extensions[a.Sandbox.Mode]
		mode = "runtime"
	}
	if ext.Kind != mode {
		return "", fmt.Errorf("configure %s using --adapters before running this agent", mode)
	}
	data, _ := json.Marshal(map[string]any{"protocol": 1, "kind": mode, "provider": a.Provider, "model": a.Model, "effort": a.Effort, "write": write, "prompt": prompt})
	log("Starting trusted " + mode + " adapter · " + ext.ID)
	if mode == "provider" {
		return runStream(ctx, ext.Executable, ext.Args, dir, string(data), log)
	}
	// Runtime adapters receive the same isolated file copy as Docker. It is
	// the adapter's responsibility to isolate the child process.
	parent := ""
	if write {
		parent = filepath.Dir(dir)
	}
	base, err := os.MkdirTemp(parent, "bitcrew-adapter-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(base)
	if err = snapshot(ctx, dir, base); err != nil {
		return "", err
	}
	out, err := runStream(ctx, ext.Executable, ext.Args, filepath.Join(base, "source"), string(data), log)
	if err == nil && write {
		err = importSnapshot(ctx, dir, base)
	}
	return out, err
}
func (p *Project) extensionRequest(w http.ResponseWriter, r *http.Request) {
	var c struct {
		ID, Task, Commit string
		Confirm          bool
	}
	if p.demo || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&c) != nil || !c.Confirm {
		reply(w, 400, errors.New("confirm a local adapter action"))
		return
	}
	ext := extensions[c.ID]
	if !slices.Contains([]string{"forge", "deploy", "review"}, ext.Kind) {
		reply(w, 400, errors.New("unknown task adapter"))
		return
	}
	p.mu.Lock()
	t := p.task(c.Task)
	if t == nil || t.State != "review" && t.State != "done" || t.Commit == "" || t.Commit != c.Commit || p.syncing || p.closing || p.failure != nil || t.stopReview != nil || ext.Kind == "deploy" && t.State != "done" {
		p.mu.Unlock()
		reply(w, 400, errors.New("wait for review, check the commit and mark deployments done first"))
		return
	}
	p.syncing = true
	data, _ := json.Marshal(map[string]any{"protocol": 1, "kind": ext.Kind, "task": t.ID, "base": t.Base, "commit": t.Commit, "branch": t.Branch, "title": t.Title})
	folder, id := t.Folder, t.ID
	p.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	head, err := git(folder, "rev-parse", "HEAD")
	var result string
	if err == nil && head == c.Commit {
		result, err = runStream(ctx, ext.Executable, ext.Args, folder, string(data), func(string) {})
	} else {
		err = errors.New("worktree no longer matches this commit")
	}
	p.mu.Lock()
	p.syncing = false
	status := "finished"
	if err != nil {
		status = "failed"
	}
	p.event(0, ext.ID+" "+status+" · "+id)
	if e := p.save(); e != nil && err == nil {
		err = e
	}
	p.mu.Unlock()
	if err != nil {
		reply(w, 400, err)
		return
	}
	reply(w, 200, map[string]string{"result": result})
}
