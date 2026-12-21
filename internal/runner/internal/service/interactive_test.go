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
	ended    chan struct{}
	finished chan struct{}
	closed   atomic.Bool
}

func (session *fakeSession) Typed() bool               { return session.typed.Load() }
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
