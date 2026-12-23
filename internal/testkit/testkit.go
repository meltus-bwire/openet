package testkit

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/meltus-bwire/openet/internal/shared"
)

// RecordPrompts makes the fake provider write the last prompt it receives to a file.
// @param test the running test
// @returns the path of the file that will hold the prompt.
func RecordPrompts(test *testing.T) string {
	test.Helper()
	record := filepath.Join(test.TempDir(), promptRecordName)
	test.Setenv(variablePromptRecord, record)
	return record
}

// FakeProvider acts as a Codex or Claude CLI and exits when OPENET_TEST_CLI is set to 1.
// It returns immediately when the variable is not set.
func FakeProvider() {
	if os.Getenv(variableOPENETTESTCLI) != enabledSetting {
		return
	}
	prompt, _ := io.ReadAll(os.Stdin)
	line := string(prompt)
	if record := os.Getenv(variablePromptRecord); record != "" {
		_ = os.WriteFile(record, prompt, privateFileMode)
	}
	argv := strings.Join(os.Args[1:], " ")
	codex := strings.Contains(filepath.Base(os.Args[0]), codexName)
	read := strings.Contains(argv, readOnlyAccess) || strings.Contains(argv, "Read,Glob,Grep")
	emit := func(obj any) { _ = json.NewEncoder(os.Stdout).Encode(obj) }
	reply := "Changes tested"
	if strings.Contains(line, "Read-only chat") {
		if !read {
			os.Exit(exitWriteAttemptInChat)
		}
		reply = `{"reply":"Plan ready","tasks":[{"agent":2,"title":"Implement"},{"agent":3,"title":"Review"}]}`
		if strings.Contains(line, specMarker) {
			reply = `{"reply":"Plan ready","tasks":[{"agent":2,"title":"Implement"},{"agent":3,"title":"Review"}],"spec":{"title":"Notes: a first version!","body":"## Goal\nKeep notes."}}`
		}
	} else if strings.Contains(line, briefsMarker) {
		if !read {
			os.Exit(exitWriteAttemptInChat)
		}
		reply = briefsFor(line)
	} else {
		if _, failure := os.Stat(".git"); failure != nil {
			os.Exit(exitNotAWorktree)
		}
		fmt.Println("Fixture started")
		if strings.Contains(line, slowTaskMarker) {
			time.Sleep(fakeProviderWaitSeconds * time.Second)
		}
		if strings.Contains(line, failTaskMarker) {
			os.Exit(exitRequestedFailure)
		}
		if !read {
			if err := os.WriteFile(notesFile, prompt, privateFileMode); err != nil {
				os.Exit(exitWriteFailed)
			}
			time.Sleep(fakeProviderWaitMilliseconds * time.Millisecond)
			emit(map[string]any{keyType: eventItemCompleted, keyItem: map[string]any{keyType: itemFileChange, keyChanges: []any{map[string]string{keyPath: notesFile}}}})
		} else {
			reply = "Read-only findings"
		}
	}
	if codex {
		emit(map[string]any{keyType: eventItemCompleted, keyItem: map[string]string{keyType: itemAgentMessage, keyText: reply}})
	} else {
		emit(map[string]any{keyType: eventResult, keyResult: reply})
	}
	os.Exit(0)

}

func briefsFor(prompt string) string {
	briefs := map[string]string{}
	for _, line := range strings.Split(prompt, "\n") {
		var projects map[string]json.RawMessage
		if text, found := strings.CutPrefix(line, projectsPrefix); found && json.Unmarshal([]byte(text), &projects) == nil {
			for id := range projects {
				briefs[id] = "Ship the notes feature in " + id
			}
		}
	}
	data, _ := json.Marshal(map[string]any{keyBriefs: briefs})
	return string(data)
}

// Check fails the test when an error is present.
// @param test the running test
// @param err the error to check
func Check(test *testing.T, err error) {
	test.Helper()
	if err != nil {
		test.Fatal(err)
	}
}

// Repo creates a temporary directory that holds a Git repository with one commit.
// @param test the running test
// @returns the temporary directory and the repository path inside it.
func Repo(test *testing.T) (string, string) {
	test.Helper()
	text := test.TempDir()
	repo := filepath.Join(text, "source project")
	Check(test, os.Mkdir(repo, privateDirectoryMode))
	_, err := shared.Git(repo, argumentInit, flagB, argumentMain)
	Check(test, err)
	_, err = shared.Git(repo, flagC, argumentUserNameTest, flagC, argumentUserEmailTestExampleCom, flagC, argumentCommitGpgsignFalse, argumentCommit, flagAllowEmpty, flagM, argumentInitial)
	Check(test, err)
	return text, repo
}

// InstallProviders copies the test executable as codex and claude into a directory and
// puts it first on PATH for the test.
// @param test the running test
// @param dir the directory to install into
func InstallProviders(test *testing.T, dir string) {
	test.Helper()
	self, err := os.Executable()
	Check(test, err)
	data, err := os.ReadFile(self)
	Check(test, err)
	for _, text := range []string{toolCodex, toolClaude} {
		if runtime.GOOS == goosWindows {
			text += ".exe"
		}
		Check(test, os.WriteFile(filepath.Join(dir, text), data, privateExecutableMode))
	}
	test.Setenv(variablePATH, dir+string(os.PathListSeparator)+os.Getenv(variablePATH))
	test.Setenv(variableOPENETTESTCLI, variable1)
}
