package service

import (
	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/meltus-bwire/openet/internal/shared"
)

// Live reads the uncommitted diff of a running edit task.
// @param project the project
// @param ctx bounds the run
// @param id the task ID
// @returns the diff limited to 100000 bytes, an empty string when the task is not a
// running edit task, and an error when its worktree path is unexpected or Git fails.
func Live(project *projectapi.Project, ctx context.Context, id string) (string, error) {
	project.Mu.Lock()
	task := project.Task(id)
	if project.Simulated || task == nil || task.State != projectapi.StateRunning || task.Folder == "" || task.Access != agentapi.AccessEdit {
		project.Mu.Unlock()
		return "", nil
	}
	root, dir := filepath.Join(project.Folder, folderTrees), task.Folder
	project.Mu.Unlock()
	path, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", nil
	}
	if filepath.Dir(path) != root || !strings.HasPrefix(filepath.Base(path), strings.ToLower(id)+"-") {
		return "", errors.New("unexpected worktree path")
	}
	ctx, cancel := context.WithTimeout(ctx, liveTimeoutSeconds*time.Second)
	defer cancel()
	patch, err := shared.CLIAt(ctx, path, toolGit, argumentDiff, flagNoColor, flagNoExtDiff, flagNoTextconv, argumentHEAD, "--")
	if err != nil {
		return "", err
	}
	return shared.Limit(patch, maximumPatchBytes), nil
}
