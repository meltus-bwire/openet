package service

import (
	handoffapi "github.com/meltus-bwire/openet/internal/handoff/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	forgeapi "github.com/meltus-bwire/openet/internal/forge/api"
	reviewapi "github.com/meltus-bwire/openet/internal/review/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

// Github runs a GitHub action for a project: sync pull requests, publish a task or
// request a CodeRabbit review.
// @param project the project
// @param ctx bounds the calls
// @param action sync, publish or rabbit-pr
// @param id the task for the last two
// @returns an error when GitHub is not enabled, a sync is running, the task does not
// qualify or a GitHub call fails.
func Github(project *projectapi.Project, ctx context.Context, action, id string) error {
	return github(project, ctx, action, id, false)
}

func github(project *projectapi.Project, ctx context.Context, action, id string, draft bool) error {
	project.Mu.Lock()
	if project.Simulated || !project.Workflow.Github || project.Failure != nil || project.Closing || project.Syncing {
		project.Mu.Unlock()
		return errors.New("enable GitHub in Workflow or wait for the current sync")
	}
	var branch, title, commit string
	var number int
	var url string
	pending := map[string]bool{}
	chosen := configuredReviewer(project)
	requestComment, reviewerName := chosen.RequestComment, chosen.Name
	for _, task := range project.Tasks {
		if task.State == projectapi.StateReview && task.Commit != "" {
			pending[task.Commit] = true
		}
	}
	if action == actionRabbitPr {
		otherTask := project.Task(id)
		if otherTask == nil || otherTask.State != projectapi.StateReview || otherTask.PR == nil || otherTask.PR.State != forgeapi.PullOpen || otherTask.PR.Stale || otherTask.Requested || otherTask.Commit == "" || configuredReviewer(project).RequestComment == "" || otherTask.PR.Number <= 0 || !strings.HasPrefix(otherTask.PR.URL, prefixHttpsGithubCom) {
			project.Mu.Unlock()
			return errors.New("choose a reviewer that accepts review requests and an open, current PR that has not been requested")
		}
		number, commit, url = otherTask.PR.Number, otherTask.Commit, otherTask.PR.URL
	}
	if action == actionPublish {
		nextTask := project.Task(id)
		if nextTask == nil || nextTask.State != projectapi.StateReview || nextTask.PR != nil || nextTask.Commit == "" || nextTask.Commit == nextTask.Base || !strings.HasPrefix(nextTask.Branch, prefixOpenet) {
			project.Mu.Unlock()
			return errors.New("select an unpublished branch with changes")
		}
		branch, title, commit = nextTask.Branch, "["+nextTask.ID+"] "+nextTask.Title, nextTask.Commit
		if prev := project.Task(nextTask.Previous); prev != nil && prev.PR != nil && prev.PR.State == forgeapi.PullOpen && strings.HasPrefix(prev.PR.Branch, prefixOpenet) {
			branch = prev.PR.Branch
		}
	}
	project.Syncing = true
	root := project.Root
	project.Workers.Add(1)
	project.Mu.Unlock()
	defer func() {
		project.Mu.Lock()
		project.Syncing = false
		project.Schedule()
		project.Mu.Unlock()
		project.Workers.Done()
	}()
	if action == actionPublish {
		publishing, stop := context.WithTimeout(ctx, PublishLimit)
		failure := forgeapi.PublishBranch(publishing, root, branch, commit, title, id, draft)
		stop()
		if failure != nil {
			return failure
		}
	}
	ctx, cancel := context.WithTimeout(ctx, syncLimit)
	defer cancel()
	if action == actionRabbitPr {
		text := fmt.Sprint(number)
		if problem := forgeapi.RequestReview(ctx, root, number, commit, url, requestComment); problem != nil {
			return problem
		}
		project.Mu.Lock()
		defer project.Mu.Unlock()
		extraTask := project.Task(id)
		extraTask.Requested = true
		project.Event(extraTask.Agent, id+" · Requested "+reviewerName+" review on PR #"+text)
		return project.Save()
	}
	list, err := forgeapi.ListPulls(ctx, root)
	if err != nil {
		return err
	}
	notes := make(map[int][]reviewapi.Finding)
	unread := make(map[int]bool)
	for _, pullData := range list {
		if !pending[pullData.HeadRefOid] || pullData.Number <= 0 {
			continue
		}
		found, fault := forgeapi.InlineComments(ctx, root, pullData)
		notes[pullData.Number] = found
		unread[pullData.Number] = fault != nil
	}
	project.Mu.Lock()
	defer project.Mu.Unlock()
	if !project.Workflow.Github || project.Closing {
		return nil
	}
	changed := false
	for _, task2 := range project.Tasks {
		if task2.State != projectapi.StateReview || task2.Commit == "" {
			continue
		}
		for _, otherPullData := range list {
			if task2.PR != nil && otherPullData.Number == task2.PR.Number && otherPullData.HeadRefOid != task2.Commit && !task2.PR.Stale {
				task2.PR.Stale = true
				task2.PR.Revision = shared.Nonce()
				changed = true
			}
			if otherPullData.HeadRefOid != task2.Commit || !(otherPullData.HeadRefName == task2.Branch || strings.HasPrefix(otherPullData.Title, "["+task2.ID+"]") || otherPullData.HeadRefName == branch && id == task2.ID || task2.PR != nil && task2.PR.Number == otherPullData.Number || revises(project, task2, otherPullData.Number)) {
				continue
			}
			info := otherPullData.Summary(project.Workflow.Reviewer)
			info.Inline = notes[otherPullData.Number]
			info.InlineError = unread[otherPullData.Number]
			if info.InlineError && task2.PR != nil && task2.PR.Number == otherPullData.Number {
				info.Inline = task2.PR.Inline
			}
			for _, note := range info.Inline {
				if reviewapi.ReviewerMatches(project.Workflow.Reviewer, note.Author) {
					info.Matched = true
				}
			}
			if task2.PR != nil {
				info.Revision = task2.PR.Revision
			}
			if !reflect.DeepEqual(task2.PR, &info) {
				info.Revision = shared.Nonce()
				changed = true
				task2.PR = &info
				event := fmt.Sprintf("%s · PR #%d · %s · %s", task2.ID, otherPullData.Number, info.Decision, info.Checks)
				if info.State == forgeapi.PullMerged {
					task2.State = projectapi.StateDone
					handoffapi.ReportTask(project, task2)
					event = fmt.Sprintf("%s merged · PR #%d", task2.ID, otherPullData.Number)
				} else if info.Conflict {
					event += " · Merge conflict"
				}
				project.Event(task2.Agent, event)
				if info.Decision == decisionApproved || info.State == forgeapi.PullMerged || info.Conflict {
					project.Say(task2.Agent, event).Task = task2.ID
				}
			}
			break
		}
	}
	if changed {
		if err2 := project.Save(); err2 != nil {
			return err2
		}
		project.Schedule()
		return project.Failure
	}
	return nil
}

const PublishLimit = 5 * time.Minute

const syncLimit = 27 * time.Second

// NextPublish publishes, as a draft pull request, the first finished task that is waiting for
// automatic publishing. It does nothing while another GitHub call is in progress.
// @param project the project whose finished tasks are checked
func NextPublish(project *projectapi.Project) {
	if project.Simulated || project.Closing || project.Failure != nil || project.Syncing || !project.Workflow.Github || !project.Workflow.AutoPublish {
		return
	}
	for _, task := range project.Tasks {
		if !task.AwaitPublish {
			continue
		}
		task.AwaitPublish = false
		if task.State != projectapi.StateReview || task.PR != nil {
			continue
		}
		id, owner := task.ID, task.Agent
		project.Event(owner, "Publishing "+id+" as a draft pull request")
		project.Workers.Add(1)
		go func() {
			defer project.Workers.Done()
			failure := github(project, context.Background(), actionPublish, id, true)
			project.Mu.Lock()
			defer project.Mu.Unlock()
			published := project.Task(id)
			if published == nil {
				return
			}
			if failure != nil {
				published.PublishNote = shared.Limit(failure.Error(), maximumPublishNoteBytes)
				project.Event(owner, "Automatic publishing failed · "+id+" · "+published.PublishNote)
			} else {
				published.PublishNote = ""
				project.Event(owner, "Published "+id+" as a draft pull request")
			}
			if project.Save() == nil {
				project.Schedule()
			}
		}()
		return
	}
}

func revises(project *projectapi.Project, task *projectapi.Task, number int) bool {
	previous := project.Task(task.Previous)
	return previous != nil && previous.PR != nil && previous.PR.Number == number
}
