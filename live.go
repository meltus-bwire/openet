package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"
)

// Only the authenticated local dashboard can request in-progress edits. Read
// tracked changes using the assigned worktree. Never accept paths from the UI.
func (p *Project) live(ctx context.Context, id string) (string, error) {
	p.mu.Lock()
	t := p.task(id)
	if p.demo || t == nil || t.State != "running" || t.Folder == "" || t.Access != "edit" {
		p.mu.Unlock()
		return "", nil
	}
	root, dir := filepath.Join(p.folder, "trees"), t.Folder
	p.mu.Unlock()
	path, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", nil
	}
	if filepath.Dir(path) != root || !strings.HasPrefix(filepath.Base(path), strings.ToLower(id)+"-") {
		return "", errors.New("unexpected worktree path")
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	patch, err := cliAt(ctx, path, "git", "diff", "--no-color", "--no-ext-diff", "--no-textconv", "HEAD", "--")
	if err != nil {
		return "", err
	}
	return limit(patch, 100000), nil
}
