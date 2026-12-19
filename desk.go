package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Keep the microVM and its home between edits. Each job starts with a new
// tracked snapshot. Preserve the host mount's inode for the life of the VM.
func moveContents(src, dst string) error {
	stat, e := os.Lstat(src)
	if e != nil || !stat.IsDir() {
		return errors.New("missing dedicated workspace directory")
	}
	entries, e := os.ReadDir(src)
	if e != nil {
		return e
	}
	dest, e := os.ReadDir(dst)
	if e != nil || len(dest) > 0 {
		return errors.New("expected an empty workspace. Inspect the previous run first")
	}
	for _, d := range entries {
		if err := os.Rename(filepath.Join(src, d.Name()), filepath.Join(dst, d.Name())); err != nil {
			return err
		}
	}
	return nil
}
func (a Agent) deskName() string {
	if !a.Sandbox.Reuse || !keyPattern.MatchString(a.Sandbox.Machine) {
		return ""
	}
	return "bitcrew-desk-" + a.Sandbox.Machine[:18]
}
func (p *Project) provision(a *Agent, old *Agent) {
	// Machine IDs always originate here. A browser cannot attach arbitrary VMs.
	a.Sandbox.Machine = ""
	if old != nil && old.deskName() != "" {
		if a.Sandbox.Reuse && a.Provider == old.Provider && a.Sandbox.CPU == old.Sandbox.CPU && a.Sandbox.Memory == old.Sandbox.Memory && a.Sandbox.ClaudePermissions == old.Sandbox.ClaudePermissions {
			a.Sandbox.Machine = old.Sandbox.Machine
		} else {
			p.event(old.ID, "Detached "+old.deskName()+" · inspect and remove manually with sbx rm")
		}
	}
	if a.Sandbox.Reuse && a.Sandbox.Machine == "" {
		a.Sandbox.Machine = nonce()
	}
}
func deskProvider(ctx context.Context, a Agent, dir, prompt string, log func(string)) (out string, err error) {
	name := a.deskName()
	if name == "" || a.deskRoot == "" || a.Sandbox.Mode != "sbx" || a.Access != "edit" {
		return "", errors.New("missing SBX desk. Re-save the agent profile")
	}
	base := filepath.Join(a.deskRoot, name)
	if strings.ContainsAny(filepath.ToSlash(base)[len(filepath.VolumeName(base)):], ":\r\n") {
		return "", errors.New("unsupported SBX mount path")
	}
	if err = os.MkdirAll(a.deskRoot, 0700); err != nil {
		return "", err
	}
	source := filepath.Join(base, "source")
	ready := filepath.Join(base, "stopped")
	_, e := os.Lstat(base)
	fresh := os.IsNotExist(e)
	if !fresh {
		stat, e := os.Lstat(source)
		marker, readErr := os.ReadFile(ready)
		if e != nil || !stat.IsDir() || readErr != nil || string(marker) != name {
			return "", fmt.Errorf("inspect interrupted SBX desk %s at %s. Switch reuse off, save, then re-enable to allocate a new machine", name, base)
		}
	}
	staging, err := os.MkdirTemp(filepath.Dir(dir), "desk-run-*")
	if err != nil {
		return "", err
	}
	if err = snapshot(ctx, dir, staging); err != nil {
		os.RemoveAll(staging)
		return "", err
	}
	tmp := filepath.Join(staging, "source")
	defer func() {
		if err == nil {
			os.RemoveAll(staging)
		} else {
			log("Inspect " + name + " · " + base + " · " + staging)
		}
	}()
	if fresh {
		if err = os.Mkdir(base, 0700); err != nil {
			return "", err
		}
		if err = os.Mkdir(source, 0700); err != nil {
			return "", err
		}
	} else if err = os.Remove(ready); err != nil {
		return "", err
	}
	if err = moveContents(tmp, source); err != nil {
		return "", err
	}
	g := guest{ctx: ctx, base: base, name: name, write: true, a: a}
	if fresh {
		log("Creating dedicated SBX · " + name)
		flags := []string{"--no-input", "create", "--name", name, "--no-progress", "--skills", "off", "--static-mcp", "none"}
		flags = append(flags, a.Sandbox.limits()...)
		flags = append(flags, a.Provider, source)
		if _, err = g.call(ctx, "sbx", flags...); err != nil {
			if ctx.Err() != nil {
				g.later("sbx", "--no-input", "stop", name)
				err = errors.Join(err, g.finish())
			}
			return "", fmt.Errorf("create dedicated SBX failed, inspect %s before resetting it: %w", name, err)
		}
	} else {
		log("Resuming dedicated SBX · " + name)
	}
	g.later("sbx", "--no-input", "stop", name)
	if a.claudeSBXEdit() {
		log("Claude Code · SBX permissions · " + a.Sandbox.ClaudePermissions)
	}
	argv := args(a, true)
	if a.Provider == "codex" {
		argv = append(argv[:len(argv)-1], "--skip-git-repo-check", "-")
	}
	out, runErr := runStream(ctx, "sbx", append([]string{"--no-input", "exec", "-i", "--no-progress", name, "--", a.Provider}, argv...), base, prompt, log)
	if e := g.finish(); e != nil {
		return "", errors.Join(runErr, e)
	}
	if err = moveContents(source, tmp); err != nil {
		return "", err
	}
	if err = saveFile(base, "stopped", []byte(name)); err != nil {
		return "", err
	}
	log("Stopped " + name + " · VM retained")
	if runErr != nil {
		return "", runErr
	}
	if err = importSnapshot(ctx, dir, staging); err != nil {
		return "", err
	}
	return out, nil
}
