package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestDockerIsolation(t *testing.T) {
	if os.Getenv("BITCREW_TEST_DOCKER") != "1" {
		t.Skip("set BITCREW_TEST_DOCKER=1 with a local bitcrew-runner:1 image")
	}
	t.Setenv("ANTHROPIC_API_KEY", "fixture-token")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	for _, mode := range []string{"restricted", "offline"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			src := filepath.Join(root, "source")
			check(t, os.Mkdir(src, 0700))
			check(t, os.WriteFile(filepath.Join(src, "seed"), []byte("present"), 0600))
			image := os.Getenv("BITCREW_TEST_IMAGE")
			if image == "" {
				image = runnerImage
			}
			g := guest{image: image, ctx: ctx, base: root, name: "bitcrew-test-" + nonce()[:12], write: mode == "restricted", a: Agent{Provider: "claude", Sandbox: Sandbox{Mode: "docker", Network: mode}}}
			defer func() { check(t, g.finish()) }()
			flags, err := g.docker(nil)
			check(t, err)
			flags[len(flags)-2] = "node"
			script := `const fs=require("fs"),assert=require("assert");
   (async()=>{
    assert(!process.env.BITCREW_PROVIDER_KEY);
    assert(!fs.existsSync("/var/run/docker.sock"));
    assert(!fs.existsSync("/project/.git"));
    assert.equal(fs.readFileSync("seed","utf8"),"present");
    assert.throws(()=>fs.writeFileSync("/etc/test","abc"));
    if(process.env.ANTHROPIC_BASE_URL){
      assert.equal(process.env.ANTHROPIC_API_KEY,"bitcrew-proxy");
      assert.equal(await (await fetch(process.env.ANTHROPIC_BASE_URL+"/health")).text(),"ready");
      assert.equal((await fetch(process.env.ANTHROPIC_BASE_URL+"/not-allowed",{method:"POST"})).status,403);
      fs.writeFileSync("out","edited");
    }else{
      assert.throws(()=>fs.writeFileSync("out","edited"));
      assert.deepEqual(Object.keys(require("os").networkInterfaces()),["lo"]);
    }
    })().catch(e=>{console.error(e);process.exit(1)})`
			c := exec.CommandContext(ctx, "docker", append(flags, "-e", script)...)
			out, err := c.CombinedOutput()
			if err != nil {
				t.Fatalf("docker error: %v %s", err, out)
			}
			_, err = os.Stat(filepath.Join(src, "out"))
			if (err == nil) != g.write {
				t.Fatal("write policy failed")
			}
		})
	}
}
func TestSnapshotBoundaries(t *testing.T) {
	_, repo, _ := fixture(t)
	check(t, os.WriteFile(filepath.Join(repo, "tracked"), []byte("before"), 0600))
	_, err := git(repo, "add", "tracked")
	check(t, err)
	_, err = git(repo, "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-m", "seed")
	check(t, err)
	check(t, os.WriteFile(filepath.Join(repo, ".env"), []byte("private"), 0600))
	check(t, os.WriteFile(filepath.Join(repo, "tracked"), []byte("uncommitted"), 0600))
	ctx := context.Background()
	scratch := t.TempDir()
	check(t, snapshot(ctx, repo, scratch))
	source := filepath.Join(scratch, "source")
	for _, f := range []string{".git", ".env"} {
		if _, e := os.Stat(filepath.Join(source, f)); !os.IsNotExist(e) {
			t.Fatalf("%s leaked", f)
		}
	}
	file := filepath.Join(source, "tracked")
	data, err := os.ReadFile(file)
	check(t, err)
	if string(data) != "before" {
		t.Fatal("dirty checkout leaked")
	}
	tree := filepath.Join(t.TempDir(), "tree")
	_, err = git(repo, "worktree", "add", "--detach", tree, "HEAD")
	check(t, err)
	check(t, os.WriteFile(file, []byte("submitted"), 0644))
	check(t, importSnapshot(ctx, tree, scratch))
	diff, err := git(tree, "diff")
	check(t, err)
	if !strings.Contains(diff, "+submitted") {
		t.Fatal("missing changes")
	}
	other := t.TempDir()
	check(t, snapshot(ctx, repo, other))
	check(t, os.WriteFile(filepath.Join(other, "source", ".git"), []byte("unexpected pointer"), 0644))
	if importSnapshot(ctx, tree, other) == nil {
		t.Fatal("accepted git override")
	}
}
func TestSandboxRestrictions(t *testing.T) {
	for _, s := range []Sandbox{{Mode: "unknown"}, {Mode: "docker", Network: "host"}, {Mode: "docker", Network: "restricted", Memory: 500}, {Mode: "sbx", Network: "policy", CPU: 99}, {Mode: "native", CPU: 4}} {
		if s.check() == nil {
			t.Fatal("invalid policy")
		}
	}
	d := dockerHost{OSType: "linux"}
	if d.check(Sandbox{CPU: 1, Memory: 512}) == nil {
		t.Fatal("silently dropped limits")
	}
}

func TestSBXStartupDiagnosis(t *testing.T) {
	killed := errors.New("sbx: signal: killed info: resolving docker.io/sbx/claude:latest")
	g := guest{a: Agent{Provider: "claude", Timeout: 5}, ctx: context.Background()}
	if msg := g.startupError(killed).Error(); !strings.Contains(msg, "host memory") || strings.Contains(msg, "timed out") {
		t.Fatal(msg)
	}
	if msg := g.startupError(errors.New("sbx: denied")).Error(); !strings.Contains(msg, "sbx: denied") || strings.Contains(msg, "killed") {
		t.Fatal(msg)
	}
	canceled, stop := context.WithCancel(context.Background())
	stop()
	g.ctx = canceled
	if err := g.startupError(killed); !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "timed out") {
		t.Fatal(err)
	}
}

func TestInterruptedSBXCleanup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell fixture")
	}
	base := t.TempDir()
	t.Setenv("PATH", base+string(os.PathListSeparator)+os.Getenv("PATH"))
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
	check(t, os.WriteFile(filepath.Join(base, "sbx"), []byte(script), 0700))
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	g := guest{ctx: ctx, base: base, name: "bitcrew-1-sample", a: Agent{Provider: "claude", Timeout: 5}}
	_, err := g.sbx(nil)
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "SBX startup timed out") || strings.Contains(err.Error(), "signal: killed") {
		t.Fatal(err)
	}
	check(t, g.finish())
	name, e := os.ReadFile(filepath.Join(base, "removed"))
	check(t, e)
	if strings.TrimSpace(string(name)) != g.name {
		t.Fatalf("unexpected removal %s", name)
	}
	t.Setenv("MISSING", "other-sandbox")
	if err := g.finish(); err == nil || !strings.Contains(err.Error(), "cleanup failed") {
		t.Fatal("dropped unexpected cleanup failure", err)
	}
	t.Setenv("MISSING", "")
	g.ctx = context.Background()
	g.cleanup = nil
	g.later("sbx", "--no-input", "rm", "--force", g.name)
	if err := g.finish(); err == nil {
		t.Fatal("lost unexpected sandbox disappearance")
	}
}
