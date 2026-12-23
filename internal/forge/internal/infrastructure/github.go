package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/meltus-bwire/openet/internal/forge/internal/domain"
	reviewapi "github.com/meltus-bwire/openet/internal/review/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

// RequestReview posts a reviewer's request comment on an open pull request after
// confirming it is unchanged.
// @param ctx bounds the calls
// @param root the repository
// @param number the pull request number
// @param commit the head commit the pull request is expected to have
// @param url the pull request address
// @param comment the text that asks the reviewer for a review
// @returns an error when the pull request changed, is unavailable or the comment fails.
func RequestReview(ctx context.Context, root string, number int, commit, url, comment string) error {
	raw, err := shared.CLIAt(ctx, root, toolGh, argumentPr, argumentView, fmt.Sprint(number), flagJson, "headRefOid,state,url")
	var head domain.PullData
	if err != nil || json.Unmarshal([]byte(raw), &head) != nil || head.State != domain.PullOpen || head.HeadRefOid != commit || head.URL != url {
		return errors.New("GitHub PR changed or unavailable. Sync PRs and check the latest head.")
	}
	_, err = shared.CLIAt(ctx, root, toolGh, argumentPr, argumentComment, url, flagBody, comment)
	return err
}

// PublishBranch pushes a commit to the GitHub origin and opens a pull request when none
// is open for the branch.
// @param ctx bounds the calls
// @param root the repository
// @param branch the remote branch to push to
// @param commit the commit to push
// @param title the pull request title
// @param id the task ID named in the pull request body
// @param draft true to open the pull request as a draft that says the owner has not
// reviewed it
// @param issue the number of the issue the pull request closes, or 0 for none
// @returns an error when the origin is not GitHub, does not match the gh repository, or
// the push or pull request creation fails.
func PublishBranch(ctx context.Context, root, branch, commit, title, id string, draft bool, issue int) error {
	if err := matchOrigin(ctx, root); err != nil {
		return err
	}
	existing, err := shared.CLIAt(ctx, root, toolGh, argumentPr, argumentList, flagHead, branch, flagState, argumentOpen, flagJson, argumentNumber)
	if err != nil {
		return err
	}
	if _, err = shared.CLIAt(ctx, root, toolGit, argumentPush, argumentOrigin, commit+":refs/heads/"+branch); err != nil {
		return err
	}
	if existing == "[]" {
		if _, err = shared.CLIAt(ctx, root, toolGh, createArguments(branch, title, id, draft, issue)...); err != nil {
			return fmt.Errorf("branch pushed, PR creation failed: %w", err)
		}
	}
	return nil
}

// Viewer names the GitHub account the local GitHub CLI is signed in as.
// @param ctx bounds the call
// @param root the repository the call runs in
// @returns the login, and an error when the CLI is not signed in or fails.
func Viewer(ctx context.Context, root string) (string, error) {
	login, err := shared.CLIAt(ctx, root, toolGh, argumentApi, argumentUser, flagJq, ".login")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(login), nil
}

// CreateIssue opens an issue on the GitHub repository of the origin.
// @param ctx bounds the calls
// @param root the repository
// @param title the issue title
// @param body the issue text
// @returns the issue number and address, and an error when the origin is not GitHub, does
// not match the gh repository, or the issue cannot be created.
func CreateIssue(ctx context.Context, root, title, body string) (int, string, error) {
	if err := matchOrigin(ctx, root); err != nil {
		return 0, "", err
	}
	output, err := shared.CLIAt(ctx, root, toolGh, argumentIssue, argumentCreate, flagTitle, title, flagBody, body)
	if err != nil {
		return 0, "", err
	}
	return created(output, pathIssues)
}

// PublishDocument commits one new file on top of HEAD in a temporary worktree, pushes it
// as a new branch of the GitHub origin and opens a draft pull request for it.
// @param ctx bounds the calls
// @param root the repository
// @param branch the remote branch to create
// @param path the slash-separated path of the new file inside the repository
// @param content the text of the file
// @param title the commit subject and pull request title
// @param body the pull request text
// @returns the pull request address, and an error when the origin is not GitHub, the
// file already exists, or a Git or GitHub call fails.
func PublishDocument(ctx context.Context, root, branch, path, content, title, body string) (string, error) {
	if err := matchOrigin(ctx, root); err != nil {
		return "", err
	}
	if err := pushDocument(ctx, root, branch, path, content, title); err != nil {
		return "", err
	}
	output, err := shared.CLIAt(ctx, root, toolGh, argumentPr, argumentCreate, flagHead, branch, flagTitle, title, flagDraft, flagBody, body)
	if err != nil {
		return "", fmt.Errorf("branch pushed, PR creation failed: %w", err)
	}
	_, url, err := created(output, pathPull)
	return url, err
}

func pushDocument(ctx context.Context, root, branch, path, content, title string) error {
	holder, err := os.MkdirTemp("", temporaryFolderPattern)
	if err != nil {
		return err
	}
	defer os.RemoveAll(holder)
	tree := filepath.Join(holder, folderTree)
	if _, err = shared.CLIAt(ctx, root, toolGit, argumentWorktree, argumentAdd, flagDetach, tree, argumentHEAD); err != nil {
		return err
	}
	defer shared.Git(root, argumentWorktree, argumentRemove, flagForce, tree)
	file := filepath.Join(tree, filepath.FromSlash(path))
	if _, missing := os.Lstat(file); missing == nil {
		return errors.New(path + " already exists")
	}
	if err = os.MkdirAll(filepath.Dir(file), folderMode); err != nil {
		return err
	}
	if err = os.WriteFile(file, []byte(content), fileMode); err != nil {
		return err
	}
	if _, err = shared.CLIAt(ctx, tree, toolGit, argumentAdd, separatorPaths, path); err != nil {
		return err
	}
	if _, err = shared.CLIAt(ctx, tree, toolGit, flagC, argumentUserNameOpenet, flagC, argumentUserEmailOpenetLocalhost, argumentCommit, flagM, title); err != nil {
		return err
	}
	_, err = shared.CLIAt(ctx, tree, toolGit, argumentPush, argumentOrigin, argumentHEAD+":refs/heads/"+branch)
	return err
}

func matchOrigin(ctx context.Context, root string) error {
	remotes, err := shared.CLIAt(ctx, root, toolGit, argumentRemote, argumentGetUrl, flagPush, flagAll, argumentOrigin)
	if err != nil {
		return err
	}
	repo, err := destination(remotes)
	if err != nil {
		return err
	}
	target, err := shared.CLIAt(ctx, root, toolGh, argumentRepo, argumentView, flagJson, argumentNameWithOwner, flagJq, ".nameWithOwner")
	if err != nil || !strings.EqualFold(repo, target) {
		return errors.New("gh repository must match the origin push URL")
	}
	return nil
}

func destination(remotes string) (string, error) {
	repo := ""
	for _, remote := range strings.Fields(remotes) {
		name, hosted := repository(remote)
		if !hosted {
			return "", errors.New("expected a GitHub origin")
		}
		if repo != "" && !strings.EqualFold(repo, name) {
			return "", errors.New("every push URL of the origin must point at the same GitHub repository")
		}
		repo = name
	}
	if repo == "" {
		return "", errors.New("expected a GitHub origin")
	}
	return repo, nil
}

var originPrefixes = []string{prefixGitGithubCom, prefixHttpsGithubCom, prefixSshGithubCom, prefixSshGithubCom22, prefixSshGithubCom443}

func repository(remote string) (string, bool) {
	for _, prefix := range originPrefixes {
		name, found := strings.CutPrefix(strings.TrimSpace(remote), prefix)
		if !found {
			continue
		}
		name = strings.TrimSuffix(strings.TrimSuffix(name, "/"), ".git")
		owner, project, split := strings.Cut(name, "/")
		if split && owner != "" && project != "" && !strings.Contains(project, "/") {
			return name, true
		}
	}
	return "", false
}

func created(output, kind string) (int, string, error) {
	lines := strings.Fields(output)
	if len(lines) == 0 {
		return 0, "", errors.New("gh did not report the new address")
	}
	url := lines[len(lines)-1]
	number, err := strconv.Atoi(url[strings.LastIndex(url, "/")+1:])
	if err != nil || number <= 0 || !strings.HasPrefix(url, prefixHttpsGithubCom) || !strings.Contains(url, kind) {
		return 0, "", errors.New("gh did not report the new address")
	}
	return number, url, nil
}

func createArguments(branch, title, id string, draft bool, issue int) []string {
	arguments := []string{argumentPr, argumentCreate, flagHead, branch, flagTitle, title}
	closes := ""
	if issue > 0 {
		closes = fmt.Sprintf("\n\nCloses #%d", issue)
	}
	if draft {
		return append(arguments, flagDraft, flagBody, "Opened automatically by Openet when "+id+" finished. The owner has not reviewed it yet."+closes)
	}
	return append(arguments, flagBody, "Review requested for "+id+"."+closes)
}

// ListPulls reads the 60 most recent pull requests of a repository through the GitHub
// CLI.
// @param ctx bounds the call
// @param root the repository
// @returns the pull requests, and an error when the CLI fails or its output cannot be
// decoded.
func ListPulls(ctx context.Context, root string) ([]domain.PullData, error) {
	data, err := shared.CLIAt(ctx, root, toolGh, argumentPr, argumentList, flagState, argumentAll, flagLimit, argument60, flagJson, "number,title,state,url,headRefName,headRefOid,mergeable,reviewDecision,statusCheckRollup,reviews,comments")
	if err != nil {
		return nil, err
	}
	var list []domain.PullData
	if err = json.Unmarshal([]byte(data), &list); err != nil {
		return nil, err
	}
	return list, nil
}

// InlineComments reads the inline review comments made on the head commit of a pull
// request.
// @param ctx bounds the call
// @param root the repository
// @param pullData identifies the pull request and its head commit
// @returns up to 60 findings, and an error when the comments cannot be read or decoded.
func InlineComments(ctx context.Context, root string, pullData domain.PullData) ([]reviewapi.Finding, error) {
	raw, err := shared.CLIAt(ctx, root, toolGh, argumentApi, flagPaginate, flagSlurp, fmt.Sprintf("repos/{owner}/{repo}/pulls/%d/comments?per_page=100", pullData.Number))
	if err != nil {
		return nil, err
	}
	return reviewapi.InlineNotes(raw, pullData.HeadRefOid)
}
