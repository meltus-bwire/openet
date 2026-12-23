package infrastructure

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/meltus-bwire/openet/internal/shared"
)

func TestDraftPullRequestsSayTheOwnerHasNotReviewed(test *testing.T) {
	draft := createArguments("openet/bc-101-ab", "[BC-101] Add notes", "BC-101", true, 0)
	if !slices.Contains(draft, "--draft") || !strings.Contains(draft[len(draft)-1], "has not reviewed") {
		test.Fatalf("draft arguments: %v", draft)
	}
	manual := createArguments("openet/bc-101-ab", "[BC-101] Add notes", "BC-101", false, 0)
	if slices.Contains(manual, "--draft") || !strings.Contains(manual[len(manual)-1], "Review requested for BC-101") {
		test.Fatalf("manual arguments: %v", manual)
	}
	for _, arguments := range [][]string{draft, manual} {
		if strings.Join(arguments[:6], " ") != "pr create --head openet/bc-101-ab --title [BC-101] Add notes" {
			test.Fatalf("unexpected start: %v", arguments)
		}
	}
}

func TestPullRequestClosesTheIssueOfItsTask(test *testing.T) {
	for _, draft := range []bool{true, false} {
		arguments := createArguments("openet/bc-101-ab", "[BC-101] Add notes", "BC-101", draft, 12)
		if !strings.HasSuffix(arguments[len(arguments)-1], "\n\nCloses #12") {
			test.Fatalf("the body does not close the issue: %v", arguments)
		}
	}
}

func TestNewIssueIsReadFromTheAddressGhPrints(test *testing.T) {
	number, url, err := created("Creating issue in acme/app\n\nhttps://github.com/acme/app/issues/34\n", "/issues/")
	if err != nil || number != 34 || url != "https://github.com/acme/app/issues/34" {
		test.Fatalf("number=%d url=%q err=%v", number, url, err)
	}
	for _, output := range []string{"", "done", "https://github.com/acme/app/pull/34", "https://example.com/acme/app/issues/34", "https://github.com/acme/app/issues/x"} {
		if _, _, failure := created(output, "/issues/"); failure == nil {
			test.Fatalf("accepted %q", output)
		}
	}
}

func gitIn(test *testing.T, folder string, arguments ...string) string {
	test.Helper()
	output, err := shared.Git(folder, arguments...)
	if err != nil {
		test.Fatal(err)
	}
	return output
}

func TestDocumentIsPushedAsOneNewFileWithoutTouchingTheCheckout(test *testing.T) {
	origin, repo := filepath.Join(test.TempDir(), "origin.git"), test.TempDir()
	gitIn(test, test.TempDir(), "init", "--bare", origin)
	gitIn(test, repo, "init", "-b", "main")
	gitIn(test, repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-m", "initial")
	gitIn(test, repo, "config", "commit.gpgsign", "false")
	gitIn(test, repo, "remote", "add", "origin", origin)
	head := gitIn(test, repo, "rev-parse", "HEAD")
	if err := pushDocument(context.Background(), repo, "openet/spec-notes-ab", "docs/specs/notes.md", "# Notes\n", "Spec: Notes"); err != nil {
		test.Fatal(err)
	}
	if gitIn(test, origin, "show", "openet/spec-notes-ab:docs/specs/notes.md") != "# Notes" || gitIn(test, origin, "rev-parse", "openet/spec-notes-ab^") != head {
		test.Fatal("the branch does not hold the file on top of HEAD")
	}
	if changed := gitIn(test, origin, "diff", "--name-only", head, "openet/spec-notes-ab"); changed != "docs/specs/notes.md" {
		test.Fatalf("changed files: %q", changed)
	}
	if gitIn(test, repo, "rev-parse", "HEAD") != head || gitIn(test, repo, "status", "--porcelain") != "" || strings.Count(gitIn(test, repo, "worktree", "list"), "\n") != 0 {
		test.Fatal("the checkout or its worktree list changed")
	}
	gitIn(test, repo, "fetch", "origin", "openet/spec-notes-ab")
	gitIn(test, repo, "merge", "--ff-only", "FETCH_HEAD")
	if err := pushDocument(context.Background(), repo, "openet/spec-notes-cd", "docs/specs/notes.md", "# Other\n", "Spec: Other"); err == nil || !strings.Contains(err.Error(), "already exists") {
		test.Fatalf("an existing file was overwritten: %v", err)
	}
}

func TestOriginMayUseAnyGitHubAddressIncludingSSHOverPort443(test *testing.T) {
	for _, remote := range []string{
		"git@github.com:acme/app.git",
		"git@github.com:acme/app",
		"https://github.com/acme/app.git",
		"https://github.com/acme/app/",
		"ssh://git@github.com/acme/app.git",
		"ssh://git@github.com:22/acme/app.git",
		"ssh://git@ssh.github.com:443/acme/app.git\n",
	} {
		if name, hosted := repository(remote); !hosted || name != "acme/app" {
			test.Fatalf("%q: name=%q hosted=%v", remote, name, hosted)
		}
	}
	for _, remote := range []string{
		"",
		"https://gitlab.com/acme/app.git",
		"https://github.com.evil.example/acme/app.git",
		"ssh://git@ssh.github.com:443.evil.example/acme/app.git",
		"ssh://git@ssh.github.com:8443/acme/app.git",
		"https://github.com/acme",
		"https://github.com/acme/app/extra",
		"git@github.com:/app.git",
		"../origin.git",
	} {
		if name, hosted := repository(remote); hosted {
			test.Fatalf("%q was accepted as %q", remote, name)
		}
	}
}

func TestEveryPushAddressOfTheOriginMustBeTheSameGitHubRepository(test *testing.T) {
	both := "ssh://git@ssh.github.com:443/acme/app.git\nhttps://github.com/Acme/App.git\n"
	if repo, err := destination(both); err != nil || repo != "Acme/App" {
		test.Fatalf("two addresses of one repository: repo=%q err=%v", repo, err)
	}
	for name, remotes := range map[string]string{
		"second repository": "ssh://git@ssh.github.com:443/acme/app.git\nhttps://github.com/other/app.git",
		"second host":       "https://github.com/acme/app.git\nhttps://gitlab.com/acme/app.git",
		"first host":        "https://example.com/acme/app.git\nhttps://github.com/acme/app.git",
		"none":              "",
	} {
		if repo, err := destination(remotes); err == nil {
			test.Fatalf("%s: accepted as %q", name, repo)
		}
	}
}

func TestOriginCheckReadsEveryPushAddress(test *testing.T) {
	repo := test.TempDir()
	gitIn(test, repo, "init", "-b", "main")
	gitIn(test, repo, "remote", "add", "origin", "https://github.com/acme/app.git")
	gitIn(test, repo, "remote", "set-url", "--add", "--push", "origin", "https://github.com/acme/app.git")
	gitIn(test, repo, "remote", "set-url", "--add", "--push", "origin", "https://example.com/elsewhere/app.git")
	if err := matchOrigin(context.Background(), repo); err == nil || !strings.Contains(err.Error(), "expected a GitHub origin") {
		test.Fatalf("a second push address outside GitHub was not refused: %v", err)
	}
}
