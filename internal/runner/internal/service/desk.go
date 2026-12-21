package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/runner/internal/infrastructure"
	"github.com/meltus-bwire/openet/internal/shared"
)

func moveContents(src, dst string) error {
	stat, failure := os.Lstat(src)
	if failure != nil || !stat.IsDir() {
		return errors.New("missing dedicated workspace directory")
	}
	entries, failure := os.ReadDir(src)
	if failure != nil {
		return failure
	}
	dest, failure := os.ReadDir(dst)
	if failure != nil || len(dest) > 0 {
		return errors.New("expected an empty workspace. Inspect the previous run first")
	}
	for _, dirEntry := range entries {
		if err := os.Rename(filepath.Join(src, dirEntry.Name()), filepath.Join(dst, dirEntry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func (runner *Runner) desk(ctx context.Context, agent agentapi.Agent, dir, prompt string, log func(string)) (out string, err error) {
	name := agent.DeskName()
	if name == "" || agent.DeskRoot == "" || !environmentOf(agent).Reuse || agent.Access != agentapi.AccessEdit {
		return "", errors.New("missing SBX desk. Re-save the agent profile")
	}
	base := filepath.Join(agent.DeskRoot, name)
	if strings.ContainsAny(filepath.ToSlash(base)[len(filepath.VolumeName(base)):], ":\r\n") {
		return "", errors.New("unsupported SBX mount path")
	}
	if err = os.MkdirAll(agent.DeskRoot, privateDirectoryMode); err != nil {
		return "", err
	}
	source := filepath.Join(base, folderSource)
	ready := filepath.Join(base, folderStopped)
	_, failure := os.Lstat(base)
	fresh := os.IsNotExist(failure)
	if !fresh {
		stat, problem := os.Lstat(source)
		marker, readErr := os.ReadFile(ready)
		if problem != nil || !stat.IsDir() || readErr != nil || string(marker) != name {
			return "", fmt.Errorf("inspect interrupted SBX desk %s at %s. Switch reuse off, save, then re-enable to allocate a new machine", name, base)
		}
	}
	staging, err := os.MkdirTemp(filepath.Dir(dir), deskRunPattern)
	if err != nil {
		return "", err
	}
	if err = infrastructure.Snapshot(ctx, dir, staging); err != nil {
		os.RemoveAll(staging)
		return "", err
	}
	tmp := filepath.Join(staging, folderSource)
	defer func() {
		if err == nil {
			os.RemoveAll(staging)
		} else {
			log("Inspect " + name + " · " + base + " · " + staging)
		}
	}()
	if fresh {
		if err = os.Mkdir(base, privateDirectoryMode); err != nil {
			return "", err
		}
		if err = os.Mkdir(source, privateDirectoryMode); err != nil {
			return "", err
		}
	} else if err = os.Remove(ready); err != nil {
		return "", err
	}
	if err = moveContents(tmp, source); err != nil {
		return "", err
	}
	currentGuest := guest{ctx: ctx, base: base, name: name, write: true, agent: agent, secrets: runner.Secrets}
	if fresh {
		log("Creating dedicated SBX · " + name)
		flags := []string{flagNoInput, argumentCreate, flagName, name, flagNoProgress, flagSkills, argumentOff, flagStaticMcp, argumentNone}
		flags = append(flags, agent.Sandbox.Limits()...)
		flags = append(flags, agent.Provider, source)
		if _, err = currentGuest.call(ctx, toolSbx, flags...); err != nil {
			if ctx.Err() != nil {
				currentGuest.later(toolSbx, flagNoInput, argumentStop, name)
				err = errors.Join(err, currentGuest.finish())
			}
			return "", fmt.Errorf("create dedicated SBX failed, inspect %s before resetting it: %w", name, err)
		}
	} else {
		log("Resuming dedicated SBX · " + name)
	}
	currentGuest.later(toolSbx, flagNoInput, argumentStop, name)
	logPermission(agent, log)
	var runErr error
	if runner.attended(agent, true) {
		session := interactiveLaunch(agent, true)
		out, runErr = runner.attend(ctx, agent, toolSbx, append([]string{flagNoInput, argumentExec, flagI, flagT, flagNoProgress, name, "--", agent.Provider}, session.Arguments...), base, source, prompt, session.Files, log)
	} else {
		out, runErr = infrastructure.RunStream(ctx, toolSbx, append([]string{flagNoInput, argumentExec, flagI, flagNoProgress, name, "--", agent.Provider}, args(agent, true, true)...), base, prompt, log)
	}
	if fault := currentGuest.finish(); fault != nil {
		return "", errors.Join(runErr, fault)
	}
	if err = moveContents(source, tmp); err != nil {
		return "", err
	}
	if err = shared.SaveFile(base, stoppedMarker, []byte(name)); err != nil {
		return "", err
	}
	log("Stopped " + name + " · VM retained")
	if runErr != nil {
		return "", runErr
	}
	if err = infrastructure.ImportSnapshot(ctx, dir, staging); err != nil {
		return "", err
	}
	return out, nil
}
