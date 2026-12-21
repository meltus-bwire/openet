package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
)

type fakeSession struct {
	typed    atomic.Bool
	busy     atomic.Bool
	ended    chan struct{}
	finished chan struct{}
	closed   atomic.Bool
}

func (session *fakeSession) Typed() bool               { return session.typed.Load() }
func (session *fakeSession) Quiet(time.Duration) bool  { return !session.busy.Load() }
func (session *fakeSession) Ended() <-chan struct{}    { return session.ended }
func (session *fakeSession) Finished() <-chan struct{} { return session.finished }
func (session *fakeSession) Close()                    { session.closed.Store(true) }

type fakeHost struct {
	session *fakeSession
	key     string
	shell   Shell
}

func (host *fakeHost) Host(key, _ string, shell Shell) (Hosted, error) {
	host.key, host.shell = key, shell
	return host.session, nil
}

func interactiveFixture(test *testing.T) (*Runner, *fakeSession, agentapi.Agent, string) {
	test.Helper()
	session := &fakeSession{ended: make(chan struct{}), finished: make(chan struct{})}
	runner := &Runner{Sessions: &fakeHost{session: session}}
	agent := agentapi.Agent{ID: 7, Name: "Ivy", Project: "demo", Provider: "claude", Access: agentapi.AccessEdit, Interactive: true}
	return runner, session, agent, test.TempDir()
}

func signalTurn(test *testing.T, folder, message string) {
	test.Helper()
	if err := os.WriteFile(filepath.Join(folder, signalFile), []byte(`{"last_assistant_message":"`+message+`"}`), 0o600); err != nil {
		test.Fatal(err)
	}
}

func leftovers(test *testing.T, folder string) []string {
	test.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		test.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestInteractiveRunFinishesAloneWhenNobodyTypes(test *testing.T) {
	runner, session, agent, folder := interactiveFixture(test)
	launch := interactiveLaunch(agent, false)
	go func() {
		time.Sleep(200 * time.Millisecond)
		signalTurn(test, folder, "all done")
	}()
	answer, err := runner.attend(context.Background(), agent, "agent", launch.Arguments, folder, folder, "the task", launch.Files, func(string) {})
	if err != nil || answer != "all done" {
		test.Fatalf("got %q %v", answer, err)
	}
	if !session.closed.Load() {
		test.Fatal("the session should be closed when the run ends")
	}
	if names := leftovers(test, folder); len(names) != 0 {
		test.Fatalf("run files left in the workspace: %v", names)
	}
	host := runner.Sessions.(*fakeHost)
	if host.key != "demo:7:live" || !strings.Contains(strings.Join(host.shell.Arguments, " "), settingsFile) {
		test.Fatalf("unexpected session %q %v", host.key, host.shell.Arguments)
	}
}

func TestInteractiveRunWaitsForFinishOnceTheUserTypes(test *testing.T) {
	runner, session, agent, folder := interactiveFixture(test)
	session.typed.Store(true)
	signalled := make(chan struct{})
	go func() {
		time.Sleep(200 * time.Millisecond)
		signalTurn(test, folder, "first answer")
		time.Sleep(1500 * time.Millisecond)
		close(signalled)
		close(session.finished)
	}()
	answer, err := runner.attend(context.Background(), agent, "agent", nil, folder, folder, "the task", nil, func(string) {})
	select {
	case <-signalled:
	default:
		test.Fatal("the run ended before the user finished it")
	}
	if err != nil || answer != "first answer" {
		test.Fatalf("got %q %v", answer, err)
	}
}

func TestInteractiveRunFailsWhenTheSessionEndsWithoutAnAnswer(test *testing.T) {
	runner, session, agent, folder := interactiveFixture(test)
	close(session.ended)
	if _, err := runner.attend(context.Background(), agent, "agent", nil, folder, folder, "the task", nil, func(string) {}); err == nil {
		test.Fatal("a session that ends before any turn should fail the run")
	}
	if _, err := runner.attend(context.Background(), agent, "agent.cmd", nil, folder, folder, "the task", nil, func(string) {}); err == nil || !strings.Contains(err.Error(), "native executable") {
		test.Fatalf("a shim should be refused, got %v", err)
	}
}

func TestOnlyEditTaskRunsOfInteractiveAgentsAreAttended(test *testing.T) {
	runner, _, agent, _ := interactiveFixture(test)
	if !runner.attended(agent, true) || runner.attended(agent, false) {
		test.Fatal("only write runs should be interactive")
	}
	agent.Conversation = true
	if runner.attended(agent, true) {
		test.Fatal("conversations stay headless")
	}
	agent.Conversation, agent.Provider = false, "codex"
	if runner.attended(agent, true) {
		test.Fatal("a provider without an interactive definition stays headless")
	}
	agent.Provider = "claude"
	if (&Runner{}).attended(agent, true) {
		test.Fatal("without a session host runs stay headless")
	}
}

func TestInteractiveRunKeepsGoingWhenTheAgentContinuesAfterAStop(test *testing.T) {
	runner, session, agent, folder := interactiveFixture(test)
	session.busy.Store(true)
	type outcome struct {
		answer string
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		answer, err := runner.attend(context.Background(), agent, "agent", nil, folder, folder, "the task", nil, func(string) {})
		done <- outcome{answer, err}
	}()
	time.Sleep(200 * time.Millisecond)
	signalTurn(test, folder, "stop that another hook rejected")
	select {
	case early := <-done:
		test.Fatalf("the run ended while the agent was still working: %+v", early)
	case <-time.After(1500 * time.Millisecond):
	}
	signalTurn(test, folder, "final answer")
	time.Sleep(700 * time.Millisecond)
	session.busy.Store(false)
	select {
	case final := <-done:
		if final.err != nil || final.answer != "final answer" {
			test.Fatalf("got %+v", final)
		}
	case <-time.After(5 * time.Second):
		test.Fatal("the run did not end after the agent went quiet")
	}
}

func TestInteractiveRunRefusesNamesAlreadyInTheTaskFolder(test *testing.T) {
	for _, name := range []string{taskFile, settingsFile, signalFile} {
		runner, _, agent, folder := interactiveFixture(test)
		launch := interactiveLaunch(agent, false)
		path := filepath.Join(folder, name)
		if err := os.WriteFile(path, []byte("mine"), 0o600); err != nil {
			test.Fatal(err)
		}
		_, err := runner.attend(context.Background(), agent, "agent", launch.Arguments, folder, folder, "the task", launch.Files, func(string) {})
		if err == nil || !strings.Contains(err.Error(), name) {
			test.Fatalf("%s: an existing file should stop the run, got %v", name, err)
		}
		if kept, _ := os.ReadFile(path); string(kept) != "mine" {
			test.Fatalf("%s: the existing file was changed to %q", name, kept)
		}
		if names := leftovers(test, folder); len(names) != 1 || names[0] != name {
			test.Fatalf("%s: only the existing file should remain, found %v", name, names)
		}
		if runner.Sessions.(*fakeHost).key != "" {
			test.Fatalf("%s: the agent was started despite the collision", name)
		}
	}
}

func TestInteractiveRunNeverWritesThroughALink(test *testing.T) {
	runner, _, agent, folder := interactiveFixture(test)
	target := filepath.Join(test.TempDir(), "outside.txt")
	if err := os.WriteFile(target, []byte("outside"), 0o600); err != nil {
		test.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(folder, taskFile)); err != nil {
		test.Skip("this machine cannot create symbolic links: " + err.Error())
	}
	if _, err := runner.attend(context.Background(), agent, "agent", nil, folder, folder, "the task", nil, func(string) {}); err == nil {
		test.Fatal("a link in place of the task file should stop the run")
	}
	if kept, _ := os.ReadFile(target); string(kept) != "outside" {
		test.Fatalf("the link target was written: %q", kept)
	}
}

func TestSignalIsReadOnlyFromARegularFile(test *testing.T) {
	_, _, agent, folder := interactiveFixture(test)
	target := filepath.Join(test.TempDir(), "elsewhere.json")
	if err := os.WriteFile(target, []byte(`{"last_assistant_message":"from outside"}`), 0o600); err != nil {
		test.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(folder, signalFile)); err != nil {
		test.Skip("this machine cannot create symbolic links: " + err.Error())
	}
	if message, complete := readSignal(agent, folder); complete {
		test.Fatalf("a linked signal was accepted: %q", message)
	}
}
