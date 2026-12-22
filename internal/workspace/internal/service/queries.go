package service

import (
	"net/http"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	runnerapi "github.com/meltus-bwire/openet/internal/runner/api"
	"github.com/meltus-bwire/openet/internal/shared"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
)

const ExtensionLimit = 5 * time.Minute

// Poll encodes the dashboard state of a project, optionally waiting for a change.
// @param project the project
// @param ctx ends the wait
// @param known the version the client has
// @param wait true to block up to 24 seconds
// @param downloads true when release archives are offered
// @param brand the brand revision the client already has
// @param roster the roster revision the client already has
// @returns the JSON body, an HTTP status (200, 204 or 500, or 0 when the context ended)
// and the error for a 500.
func Poll(project *projectapi.Project, ctx context.Context, known string, wait, downloads bool, brand, roster string) ([]byte, int, error) {
	project.Mu.Lock()
	if wait && known == project.Version {
		ch := project.Changed
		project.Mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return nil, 0, ctx.Err()
		case <-time.After(pollWaitSeconds * time.Second):
		}
		project.Mu.Lock()
	}
	defer project.Mu.Unlock()
	if project.Failure != nil {
		return nil, http.StatusInternalServerError, project.Failure
	}
	if known == project.Version {
		return nil, http.StatusNoContent, nil
	}
	data, err := json.Marshal(snapshot(project, downloads, brand, roster))
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return data, http.StatusOK, nil
}

// StackView reads the stack of a project.
// @param project the project
// @returns a map with the stack revision and its entries.
func StackView(project *projectapi.Project) map[string]any {
	project.Mu.Lock()
	defer project.Mu.Unlock()
	return map[string]any{keyRevision: project.StackRevision, keyEntries: project.Stack, keyOffice: project.OfficeStack}
}

// ContextNames lists the context files of a project that are sent to providers.
// @param project the project
// @returns the file names, and an error when a configured path is invalid.
func ContextNames(project *projectapi.Project) ([]string, error) {
	project.Mu.Lock()
	defer project.Mu.Unlock()
	_, names, err := project.ContextDocs(project.ContextFiles)
	return names, err
}

// TaskDetails loads a task together with its log, diff and result.
// @param project the project
// @param key the task ID
// @returns the task, and false when the ID is unknown.
func TaskDetails(project *projectapi.Project, key string) (projectapi.Task, bool) {
	project.Mu.Lock()
	defer project.Mu.Unlock()
	task := project.Task(key)
	if task == nil {
		return projectapi.Task{}, false
	}
	return project.Details(task), true
}

// Discover suggests stack entries for a project.
// @param project the project
// @param ctx bounds the scan
// @returns the suggestions, and an error when the scan fails.
func Discover(project *projectapi.Project, ctx context.Context) (stackapi.Discovery, error) {
	return stackapi.Scan(ctx, project.Root, project.Simulated)
}

// RunExtension runs a review, forge or deploy adapter in the worktree of a task.
// @param project the project
// @param ctx bounds the run
// @param id the adapter
// @param task the task ID
// @param commit the commit the user confirmed
// @returns the adapter's result, and an error when the adapter is unknown, the task does
// not qualify, the worktree moved or the adapter fails.
func RunExtension(project *projectapi.Project, ctx context.Context, id, task, commit string) (string, error) {
	if project.Simulated {
		return "", errors.New("confirm a local adapter action")
	}
	ext := project.Env.Extensions[id]
	if !slices.Contains([]string{argumentForge, argumentDeploy, argumentReview}, ext.Kind) {
		return "", errors.New("unknown task adapter")
	}
	project.Mu.Lock()
	otherTask := project.Task(task)
	if otherTask == nil || otherTask.State != projectapi.StateReview && otherTask.State != projectapi.StateDone || otherTask.Commit == "" || otherTask.Commit != commit || project.Syncing || project.Closing || project.Failure != nil || otherTask.StopReview != nil || ext.Kind == kindDeploy && otherTask.State != projectapi.StateDone {
		project.Mu.Unlock()
		return "", errors.New("wait for review, check the commit and mark deployments done first")
	}
	project.Syncing = true
	data, _ := json.Marshal(map[string]any{keyProtocol: 1, keyKind: ext.Kind, keyTask: otherTask.ID, keyBase: otherTask.Base, keyCommit: otherTask.Commit, keyBranch: otherTask.Branch, keyTitle: otherTask.Title})
	folder, name := otherTask.Folder, otherTask.ID
	project.Mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, ExtensionLimit)
	defer cancel()
	head, err := shared.Git(folder, argumentRevParse, argumentHEAD)
	var result string
	if err == nil && head == commit {
		result, err = runnerapi.RunAdapter(ctx, ext, folder, string(data))
	} else {
		err = errors.New("worktree no longer matches this commit")
	}
	project.Mu.Lock()
	project.Syncing = false
	status := statusFinished
	if err != nil {
		status = statusFailed
	}
	project.Event(0, ext.ID+" "+status+" · "+name)
	if failure := project.Save(); failure != nil && err == nil {
		err = failure
	}
	project.Mu.Unlock()
	return result, err
}
