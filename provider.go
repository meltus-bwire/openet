package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Bounded output keeps verbose agents and large diffs from growing supervisor memory.
type capped struct {
	buf bytes.Buffer
	max int
	cut bool
}

func (b *capped) Write(data []byte) (int, error) {
	n := len(data)
	if n > b.max-b.buf.Len() {
		data = data[:b.max-b.buf.Len()]
		b.cut = true
	}
	b.buf.Write(data)
	return n, nil
}
func git(root string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	prepareProcess(cmd)
	cmd.WaitDelay = 3 * time.Second
	out, stderr := &capped{max: 100000}, &capped{max: 4096}
	cmd.Stdout = out
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		if stderr.buf.Len() > 0 {
			return "", errors.New(strings.TrimSpace(stderr.buf.String()))
		}
		return "", err
	}
	s := strings.TrimSpace(out.buf.String())
	if out.cut {
		s += "\n… inspect the branch for the full diff."
	}
	return s, nil
}
func args(a Agent, write bool) []string {
	var argv []string
	if a.Provider == "codex" {
		access := "read-only"
		if write {
			access = "workspace-write"
		}
		argv = []string{"exec", "--json", "--ephemeral", "--sandbox", access}
		if a.Effort != "" {
			argv = append(argv, "-c", "model_reasoning_effort="+a.Effort)
		}
	} else {
		argv = []string{"-p", "--output-format", "stream-json", "--verbose"}
		switch {
		case a.conversation:
			argv = append(argv, "--tools", "")
		case !write || a.Access != "edit":
			argv = append(argv, "--tools", "Read,Glob,Grep")
		case a.claudeSBXEdit() && a.Sandbox.ClaudePermissions == "full":
			// sbx exec runs the CLI directly, without sbx run's default flags.
			argv = append(argv, "--dangerously-skip-permissions")
		default:
			argv = append(argv, "--permission-mode", "acceptEdits")
		}
		if a.Effort != "" {
			argv = append(argv, "--effort", a.Effort)
		}
	}
	if a.Model != "" {
		argv = append(argv, "--model", a.Model)
	}
	if a.Provider == "codex" {
		argv = append(argv, "-")
	}
	return argv
}

type stream struct {
	mu             sync.Mutex
	buf            []byte
	answer, reason string
	log            func(string)
}

// os/exec drains both output streams through a single writer. Don't keep oversized lines.
func (s *stream) Write(data []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(data)
	for len(data) > 0 {
		line, rest, end := bytes.Cut(data, []byte{'\n'})
		if len(s.buf) < 1<<20 {
			s.buf = append(s.buf, line...)
		}
		if end {
			s.consume()
			s.buf = s.buf[:0]
		}
		data = rest
	}
	return n, nil
}
func (s *stream) consume() {
	var event struct {
		Type, Result, Message string
		Error                 json.RawMessage
		IsError               bool `json:"is_error"`
		Item                  struct {
			Type, Text, Command string
			Output              string `json:"aggregated_output"`
			Changes             []struct{ Path string }
		}
	}
	if len(s.buf) == 0 {
		return
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal(s.buf, &raw) != nil {
		s.log(limit(string(s.buf), 1600))
		return
	}
	if m := raw["message"]; len(m) > 0 && m[0] == '{' {
		var v struct{ Content []struct{ Name, Text string } }
		if json.Unmarshal(m, &v) == nil {
			for _, e := range v.Content {
				if e.Name != "" {
					s.log(e.Name)
				} else if e.Text != "" {
					s.log(limit(e.Text, 2000))
				}
			}
		}
		return
	}
	if json.Unmarshal(s.buf, &event) != nil {
		return
	}
	switch event.Type {
	case "error", "turn.failed":
		s.reason = event.Message
		if s.reason == "" {
			s.reason = string(event.Error)
		}
	case "result":
		if event.IsError {
			s.reason = event.Result
		} else {
			s.answer = event.Result
		}
	case "item.started":
		if event.Item.Command != "" {
			s.log("$ " + limit(event.Item.Command, 1400))
		}
	case "item.completed":
		switch event.Item.Type {
		case "agent_message":
			s.answer = event.Item.Text
		case "command_execution":
			if event.Item.Output != "" {
				s.log(limit(event.Item.Output, 1800))
			}
		case "file_change":
			for _, f := range event.Item.Changes {
				s.log("Edited " + f.Path)
			}
		}
	}
}
func provider(ctx context.Context, a Agent, dir, prompt string, write bool, log func(string)) (string, error) {
	if err := a.prepare(); err != nil {
		return "", err
	}
	if write && a.Access != "edit" {
		return "", errors.New("cannot run an edit task with a read-only agent")
	}
	if extensionID.MatchString(a.Provider) || extensionID.MatchString(a.Sandbox.Mode) {
		return extensionProvider(ctx, a, dir, prompt, write, log)
	}
	if a.Sandbox.isolated() {
		return sandboxProvider(ctx, a, dir, prompt, write, log)
	}
	path, err := exec.LookPath(a.Provider)
	if err != nil {
		return "", fmt.Errorf("install %s and sign in, or change the provider", a.Provider)
	}
	log("Starting " + a.Provider + " · " + a.Role)
	return runStream(ctx, path, args(a, write), dir, prompt, log)
}
func runStream(ctx context.Context, path string, argv []string, dir, prompt string, log func(string)) (string, error) {
	cmd := exec.CommandContext(ctx, path, argv...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(prompt + "\n")
	sink := &stream{log: log}
	cmd.Stdout = sink
	cmd.Stderr = sink
	cmd.WaitDelay = 3 * time.Second
	if e := prepareProvider(cmd); e != nil {
		return "", e
	}
	err := cmd.Run()
	sink.consume()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil || sink.answer == "" {
		if sink.reason != "" {
			return "", errors.New(limit(sink.reason, 1000))
		}
		if err != nil {
			return "", fmt.Errorf("%s failed (%w). Check sign-in and logs", filepath.Base(path), err)
		}
		return "", errors.New("no final answer received. Check the provider version and sign-in")
	}
	return limit(sink.answer, 24000), nil
}
