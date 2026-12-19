package infrastructure

import (
	"context"
	"os/exec"
	"time"

	"github.com/meltus-bwire/openet/internal/review/internal/domain"
	"github.com/meltus-bwire/openet/internal/shared"
)

const (
	reviewWaitDelay       = 2 * time.Second
	maximumReviewBytes    = 4 << 20
	headRevision          = "HEAD"
	revisionParseCommand  = "rev-parse"
	oversizedReviewNotice = "Review exceeded 4 MiB. Narrow the change and retry."
)

func incomplete(message string) domain.Report {
	return domain.Report{Status: domain.ReportIncomplete, Message: message}
}

// RunReview runs a reviewer's local CLI on a task worktree and checks that the worktree
// stays on the reviewed commit.
// @param ctx bounds the run
// @param local the reviewer's local review definition
// @param dir the worktree
// @param base the commit the change starts from
// @param commit the commit under review
// @returns the report, marked Incomplete when the run fails, is cancelled, is too large
// or the worktree changed.
func RunReview(ctx context.Context, local domain.LocalReview, dir, base, commit string) domain.Report {
	current, err := shared.Git(dir, revisionParseCommand, headRevision)
	if err != nil || current != commit {
		return incomplete("The worktree no longer matches the submission.")
	}
	command := exec.CommandContext(ctx, local.Executable, local.Arguments(base)...)
	command.Dir = dir
	command.WaitDelay = reviewWaitDelay
	shared.PrepareProcess(command)
	output := &shared.Capped{Max: maximumReviewBytes}
	command.Stdout = output
	err = command.Run()
	if ctx.Err() != nil {
		return incomplete("Review canceled or timed out.")
	}
	if output.Cut {
		return incomplete(oversizedReviewNotice)
	}
	current, headErr := shared.Git(dir, revisionParseCommand, headRevision)
	if headErr != nil || current != commit {
		return incomplete("The worktree changed during review.")
	}
	return local.Parse(output.Buf.String(), err)
}
