package service

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/runner/internal/infrastructure"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/testkit"
)

func TestDockerIsolation(test *testing.T) {
	if os.Getenv("OPENET_TEST_DOCKER") != "1" {
		test.Skip("set OPENET_TEST_DOCKER=1 with a local openet-runner:2 image")
	}
	test.Setenv("ANTHROPIC_API_KEY", "fixture-token")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	for _, mode := range []string{"restricted", "offline"} {
		test.Run(mode, func(otherTest *testing.T) {
			root := otherTest.TempDir()
			src := filepath.Join(root, "source")
			testkit.Check(otherTest, os.Mkdir(src, 0700))
			testkit.Check(otherTest, os.WriteFile(filepath.Join(src, "seed"), []byte("present"), 0600))
			image := os.Getenv("OPENET_TEST_IMAGE")
			if image == "" {
				image = runnerImage
			}
			currentGuest := guest{image: image, ctx: ctx, base: root, name: "openet-test-" + shared.Nonce()[:12], write: mode == "restricted", agent: agentapi.Agent{Provider: "claude", Sandbox: agentapi.Sandbox{Mode: "docker", Network: mode}}}
			defer func() { testkit.Check(otherTest, currentGuest.finish()) }()
			flags, err := currentGuest.docker(nil)
			testkit.Check(otherTest, err)
			flags[len(flags)-2] = "node"
			script := `const fs=require("fs"),assert=require("assert");
   (async()=>{
    assert(!process.env.OPENET_PROVIDER_KEY);
    assert(!fs.existsSync("/var/run/docker.sock"));
    assert(!fs.existsSync("/project/.git"));
    assert.equal(fs.readFileSync("seed","utf8"),"present");
    assert.throws(()=>fs.writeFileSync("/etc/test","abc"));
    if(process.env.ANTHROPIC_BASE_URL){
      assert.equal(process.env.ANTHROPIC_API_KEY,"openet-proxy");
      assert.equal(await (await fetch(process.env.ANTHROPIC_BASE_URL+"/health")).text(),"ready");
      assert.equal((await fetch(process.env.ANTHROPIC_BASE_URL+"/not-allowed",{method:"POST"})).status,403);
      fs.writeFileSync("out","edited");
    }else{
      assert.throws(()=>fs.writeFileSync("out","edited"));
      assert.deepEqual(Object.keys(require("os").networkInterfaces()),["lo"]);
    }
    })().catch(e=>{console.error(e);process.exit(1)})`
			command := exec.CommandContext(ctx, "docker", append(flags, "-e", script)...)
			out, err := command.CombinedOutput()
			if err != nil {
				otherTest.Fatalf("docker error: %v %s", err, out)
			}
			_, err = os.Stat(filepath.Join(src, "out"))
			if (err == nil) != currentGuest.write {
				otherTest.Fatal("write policy failed")
			}
		})
	}
}
func TestSnapshotBoundaries(test *testing.T) {
	_, repo := testkit.Repo(test)
	testkit.Check(test, os.WriteFile(filepath.Join(repo, "tracked"), []byte("before"), 0600))
	_, err := shared.Git(repo, "add", "tracked")
	testkit.Check(test, err)
	_, err = shared.Git(repo, "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-m", "seed")
	testkit.Check(test, err)
	testkit.Check(test, os.WriteFile(filepath.Join(repo, ".env"), []byte("private"), 0600))
	testkit.Check(test, os.WriteFile(filepath.Join(repo, "tracked"), []byte("uncommitted"), 0600))
	ctx := context.Background()
	scratch := test.TempDir()
	testkit.Check(test, infrastructure.Snapshot(ctx, repo, scratch))
	source := filepath.Join(scratch, "source")
	for _, text := range []string{".git", ".env"} {
		if _, failure := os.Stat(filepath.Join(source, text)); !os.IsNotExist(failure) {
			test.Fatalf("%s leaked", text)
		}
	}
	file := filepath.Join(source, "tracked")
	data, err := os.ReadFile(file)
	testkit.Check(test, err)
	if string(data) != "before" {
		test.Fatal("dirty checkout leaked")
	}
	tree := filepath.Join(test.TempDir(), "tree")
	_, err = shared.Git(repo, "worktree", "add", "--detach", tree, "HEAD")
	testkit.Check(test, err)
	testkit.Check(test, os.WriteFile(file, []byte("submitted"), 0644))
	testkit.Check(test, infrastructure.ImportSnapshot(ctx, tree, scratch))
	diff, err := shared.Git(tree, "diff")
	testkit.Check(test, err)
	if !strings.Contains(diff, "+submitted") {
		test.Fatal("missing changes")
	}
	other := test.TempDir()
	testkit.Check(test, infrastructure.Snapshot(ctx, repo, other))
	testkit.Check(test, os.WriteFile(filepath.Join(other, "source", ".git"), []byte("unexpected pointer"), 0644))
	if infrastructure.ImportSnapshot(ctx, tree, other) == nil {
		test.Fatal("accepted git override")
	}
}
func TestSandboxRestrictions(test *testing.T) {
	for _, sandbox := range []agentapi.Sandbox{{Mode: "unknown"}, {Mode: "docker", Network: "host"}, {Mode: "docker", Network: "restricted", Memory: 500}, {Mode: "sbx", Network: "policy", CPU: 99}, {Mode: "native", CPU: 4}} {
		if sandbox.Check() == nil {
			test.Fatal("invalid policy")
		}
	}
	currentDockerHost := dockerHost{OSType: "linux"}
	if currentDockerHost.check(agentapi.Sandbox{CPU: 1, Memory: 512}) == nil {
		test.Fatal("silently dropped limits")
	}
}

func TestSBXStartupDiagnosis(test *testing.T) {
	killed := errors.New("sbx: signal: killed info: resolving docker.io/sbx/claude:latest")
	currentGuest := guest{agent: agentapi.Agent{Provider: "claude", Timeout: 5}, ctx: context.Background()}
	if msg := currentGuest.startupError(killed).Error(); !strings.Contains(msg, "host memory") || strings.Contains(msg, "timed out") {
		test.Fatal(msg)
	}
	if msg := currentGuest.startupError(errors.New("sbx: denied")).Error(); !strings.Contains(msg, "sbx: denied") || strings.Contains(msg, "killed") {
		test.Fatal(msg)
	}
	canceled, stop := context.WithCancel(context.Background())
	stop()
	currentGuest.ctx = canceled
	if err := currentGuest.startupError(killed); !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "timed out") {
		test.Fatal(err)
	}
}

func TestInterruptedSBXCleanup(test *testing.T) {
	if runtime.GOOS == "windows" {
		test.Skip("uses a POSIX shell fixture")
	}
	base := test.TempDir()
	test.Setenv("PATH", base+string(os.PathListSeparator)+os.Getenv("PATH"))
	const script = `#!/bin/sh
case "$2" in
  create) echo 'info: "claude" now ships as a kit; resolving docker.io/sbx/claude:latest' >&2
          exec sleep 30 ;;
  rm) test "$3" = "--force" || exit 2
      echo "$4" > removed
      echo "error: sandbox '${MISSING:-$4}' not found" >&2
      exit 1 ;;
  *) exit 2 ;;
esac
`
	testkit.Check(test, os.WriteFile(filepath.Join(base, "sbx"), []byte(script), 0700))
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	currentGuest := guest{ctx: ctx, base: base, name: "openet-1-sample", agent: agentapi.Agent{Provider: "claude", Timeout: 5}}
	_, err := currentGuest.sbx(nil)
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "SBX startup timed out") || strings.Contains(err.Error(), "signal: killed") {
		test.Fatal(err)
	}
	testkit.Check(test, currentGuest.finish())
	name, failure := os.ReadFile(filepath.Join(base, "removed"))
	testkit.Check(test, failure)
	if strings.TrimSpace(string(name)) != currentGuest.name {
		test.Fatalf("unexpected removal %s", name)
	}
	test.Setenv("MISSING", "other-sandbox")
	if err := currentGuest.finish(); err == nil || !strings.Contains(err.Error(), "cleanup failed") {
		test.Fatal("dropped unexpected cleanup failure", err)
	}
	test.Setenv("MISSING", "")
	currentGuest.ctx = context.Background()
	currentGuest.cleanup = nil
	currentGuest.later("sbx", "--no-input", "rm", "--force", currentGuest.name)
	if err := currentGuest.finish(); err == nil {
		test.Fatal("lost unexpected sandbox disappearance")
	}
}

func TestClaudeSBXPermissions(test *testing.T) {
	const (
		full  = "--dangerously-skip-permissions"
		edits = "--permission-mode acceptEdits"
		read  = "--tools Read,Glob,Grep"
	)
	for _, tt := range []struct {
		name, mode, access, setting string
		write                       bool
		want                        string
	}{
		{"SBX default", "sbx", "edit", "", true, full},
		{"SBX explicit", "sbx", "edit", "full", true, full},
		{"SBX opt out", "sbx", "edit", "acceptEdits", true, edits},
		{"lead planning and chat", "sbx", "edit", "full", false, read},
		{"restricted lead", "sbx", "edit", "acceptEdits", false, read},
		{"read-only agent", "sbx", "read", "", false, read},
		{"Docker", "docker", "edit", "", true, edits},
		{"native", "native", "edit", "", true, edits},
		{"legacy native", "", "edit", "", true, edits},
		{"native chat", "native", "edit", "", false, read},
	} {
		test.Run(tt.name, func(otherTest *testing.T) {
			agent := agentapi.Agent{Name: "Nora", Role: "Developer", Desk: 1, Timeout: 5, Provider: "claude", Access: tt.access, Model: "sonnet", Effort: "high"}
			agent.SetAppearance()
			agent.Sandbox = agentapi.Sandbox{Mode: tt.mode, Network: map[string]string{"sbx": "policy", "docker": "restricted"}[tt.mode], Permissions: tt.setting}
			testkit.Check(otherTest, agent.Prepare())
			want := "-p --output-format stream-json --verbose " + tt.want + " --effort high --model sonnet"
			if got := strings.Join(args(agent, tt.write, false), " "); got != want {
				otherTest.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestRejectOutOfScopePermissions(test *testing.T) {
	agent := agentapi.Agent{Name: "Nora", Role: "Developer", Desk: 1, Timeout: 5, Provider: "claude", Access: "edit"}
	agent.SetAppearance()
	agent.Sandbox = agentapi.Sandbox{Mode: "sbx", Network: "policy", Permissions: "full"}
	testkit.Check(test, agent.Prepare())
	for _, change := range []func(*agentapi.Agent){
		func(otherAgent *agentapi.Agent) { otherAgent.Sandbox.Mode, otherAgent.Sandbox.Network = "native", "" },
		func(nextAgent *agentapi.Agent) {
			nextAgent.Sandbox.Mode, nextAgent.Sandbox.Network = "docker", "restricted"
		},
		func(extraAgent *agentapi.Agent) { extraAgent.Access = "read" },
		func(agent2 *agentapi.Agent) { agent2.Provider = "codex" },
		func(agent3 *agentapi.Agent) { agent3.Sandbox.Permissions = "--other-flag" },
	} {
		agent4 := agent
		change(&agent4)
		if agent4.Prepare() == nil || slices.Contains(args(agent4, true, false), "--dangerously-skip-permissions") {
			test.Fatalf("accepted invalid permission override %+v", agent4)
		}
	}
	agent.Sandbox.Permissions = ""
	agent.Provider = "codex"
	testkit.Check(test, agent.Prepare())
	if got := strings.Join(args(agent, true, false), " "); got != "exec --json --ephemeral --sandbox workspace-write -" {
		test.Fatal(got)
	}
	agent.Provider, agent.Access = "claude", "read"
	_, err := (&Runner{}).Run(context.Background(), agent, test.TempDir(), "", true, func(string) {})
	if err == nil || !strings.Contains(err.Error(), "read-only agent") {
		test.Fatalf("write request for read-only profile returned %v", err)
	}
}
