package service

import (
	"github.com/meltus-bwire/openet/internal/project/internal/domain"

	"errors"
	"path/filepath"
	"strings"

	"github.com/meltus-bwire/openet/internal/shared"
)

// RemoveWorktree removes a task worktree from a repository after checking that the folder
// sits in the worktree directory and is named after the task.
// @param root the repository
// @param trees the directory that holds the project's worktrees
// @param folder the worktree folder to remove
// @param taskID the ID of the task that owns the worktree
// @returns an error when the path is not the task's worktree or Git fails, and nil when
// the folder no longer exists.
func RemoveWorktree(root, trees, folder, taskID string) error {
	path, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return nil
	}
	if filepath.Dir(path) != trees || !strings.HasPrefix(filepath.Base(path), strings.ToLower(taskID)+"-") {
		return errors.New("unexpected worktree path")
	}
	_, err = shared.Git(root, argumentWorktree, argumentRemove, flagForce, path)
	return err
}

// DiscardSupersededWorktree removes, in the background, the worktree of a committed task
// that a newer task has replaced.
// @param task the superseded task
func (project *Project) DiscardSupersededWorktree(task *domain.Task) {
	if project.Simulated || project.Closing || project.Syncing || task.Commit == "" || task.Folder == "" {
		return
	}
	root, trees, folder, taskID := project.Root, filepath.Join(project.Folder, folderTrees), task.Folder, task.ID
	project.Workers.Add(1)
	go func() {
		defer project.Workers.Done()
		_ = RemoveWorktree(root, trees, folder, taskID)
	}()
}
