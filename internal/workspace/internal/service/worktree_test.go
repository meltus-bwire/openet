package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func missing(path string) bool {
	_, err := os.Stat(path)
	return os.IsNotExist(err)
}

func waitUntilMissing(test *testing.T, path string) {
	test.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if missing(path) {
			return
		}
	}
	test.Fatalf("%s was not removed", path)
}

func TestReadOnlyTaskLeavesNoCheckoutOrBranch(test *testing.T) {
	project, repo, _ := fixture(test)
	act(test, project, domain.Command{Action: "task", Assignment: projectapi.Assignment{Agent: 3, Title: "Audit the handlers"}})
	wait(test, project, func() bool { return len(project.Active) == 0 })
	task := project.Details(project.Tasks[0])
	if task.State != "review" || task.Result != "Read-only findings" {
		test.Fatalf("%+v", task)
	}
	if task.Branch != "" || !missing(task.Folder) {
		test.Fatalf("read-only task kept branch %q or checkout %s", task.Branch, task.Folder)
	}
	branches, err := shared.Git(repo, "branch", "--list", "openet/*")
	testkit.Check(test, err)
	if branches != "" {
		test.Fatalf("read-only task created branches: %s", branches)
	}
}

func TestSupersededCheckoutIsRemovedAndItsBranchKept(test *testing.T) {
	project, repo, _ := fixture(test)
	act(test, project, domain.Command{Action: "task", Assignment: projectapi.Assignment{Agent: 2, Title: "Add notes"}})
	wait(test, project, func() bool { return len(project.Active) == 0 })
	first := project.Details(project.Tasks[0])
	if first.State != "review" || missing(first.Folder) {
		test.Fatalf("a submission awaiting review must keep its checkout: %+v", first)
	}
	next := act(test, project, domain.Command{Action: "revise", Key: key(first.ID), Body: "Cover timeouts"}).(string)
	wait(test, project, func() bool { return len(project.Active) == 0 })
	waitUntilMissing(test, first.Folder)
	head, err := shared.Git(repo, "rev-parse", "--verify", first.Branch)
	testkit.Check(test, err)
	if head != first.Commit {
		test.Fatal("the superseded submission's commit is no longer reachable from its branch")
	}
	follow := project.Task(next)
	if follow.State != "review" || missing(follow.Folder) {
		test.Fatalf("revision lost its checkout: %+v", follow)
	}
}

func TestRejectedCommitExplainsWhereTheEditsAre(test *testing.T) {
	project, repo, _ := fixture(test)
	hook := filepath.Join(repo, ".git", "hooks", "pre-commit")
	testkit.Check(test, os.MkdirAll(filepath.Dir(hook), 0700))
	testkit.Check(test, os.WriteFile(hook, []byte("#!/bin/sh\necho 'house rule: no commits today' >&2\nexit 1\n"), 0700))
	act(test, project, domain.Command{Action: "task", Assignment: projectapi.Assignment{Agent: 2, Title: "Add notes"}})
	wait(test, project, func() bool { return len(project.Active) == 0 })
	task := project.Details(project.Tasks[0])
	if task.State != "failed" {
		test.Fatalf("%+v", task)
	}
	for _, expected := range []string{"could not record the edits", "house rule: no commits today", task.Folder, "commit hooks and signing"} {
		if !strings.Contains(task.Result, expected) {
			test.Fatalf("result %q does not mention %q", task.Result, expected)
		}
	}
	if missing(filepath.Join(task.Folder, "notes.txt")) {
		test.Fatal("the agent's edits were not preserved")
	}
}
