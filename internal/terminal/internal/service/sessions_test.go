package service

import (
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	runnerapi "github.com/meltus-bwire/openet/internal/runner/api"
)

func awaitOutput(test *testing.T, session *Session, wanted string) {
	test.Helper()
	deadline := time.After(time.Minute)
	var seen strings.Builder
	offset := int64(-1)
	for {
		data, next, ended, more := session.Read(offset)
		offset = next
		seen.Write(data)
		if strings.Contains(seen.String(), wanted) {
			return
		}
		if ended {
			test.Fatalf("shell ended before printing %q: %q", wanted, seen.String())
		}
		select {
		case <-more:
		case <-deadline:
			test.Fatalf("no %q in shell output: %q", wanted, seen.String())
		}
	}
}

func TestSessionRunsCommandsAndReleasesItsShell(test *testing.T) {
	var released atomic.Int32
	shell := runnerapi.HostShell(test.TempDir())
	shell.Release = func() { released.Add(1) }
	registry := NewRegistry()
	defer registry.Shutdown()
	request := Request{Key: "host", Title: "Terminal", Shell: shell}
	session, err := registry.Open(request, 80, 24, false)
	if err != nil {
		test.Fatal(err)
	}
	line := "echo marker-$((40+2))\n"
	if runtime.GOOS == "windows" {
		line = "echo marker-$(40+2)\r"
	}
	if err = session.Write([]byte(line)); err != nil {
		test.Fatal(err)
	}
	awaitOutput(test, session, "marker-42")
	if err = session.Resize(1, 100000); err != nil {
		test.Fatalf("resize outside the supported range should be clamped, got %v", err)
	}
	again, err := registry.Open(request, 80, 24, false)
	if err != nil || again != session {
		test.Fatalf("reopening should return the running shell, got %v %v", again, err)
	}
	replaced, err := registry.Open(request, 80, 24, true)
	if err != nil || replaced == session {
		test.Fatalf("a fresh open should start a new shell, got %v %v", replaced, err)
	}
	if released.Load() != 1 {
		test.Fatalf("replacing a shell should release it once, got %d", released.Load())
	}
	if registry.Find(session.ID) != nil {
		test.Fatal("the replaced shell should be forgotten")
	}
	if !registry.End(replaced.ID) || registry.End(replaced.ID) {
		test.Fatal("ending a shell should succeed once")
	}
	if released.Load() != 2 {
		test.Fatalf("ending a shell should release it, got %d", released.Load())
	}
}

func TestSharedSandboxIsReleasedOnlyWhenTheAgentIsIdle(test *testing.T) {
	for _, idle := range []bool{true, false} {
		var released atomic.Int32
		shell := runnerapi.HostShell(test.TempDir())
		shell.SharedWithRuns = true
		shell.Release = func() { released.Add(1) }
		registry := NewRegistry()
		session, err := registry.Open(Request{Key: "agent", Shell: shell, Idle: func() bool { return idle }}, 80, 24, false)
		if err != nil {
			test.Fatal(err)
		}
		registry.End(session.ID)
		if got := released.Load() == 1; got != idle {
			test.Fatalf("idle %v: released %v", idle, got)
		}
	}
}
