package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Optional offline voice of the office. No tools or shell, one bounded
// inference process at a time. Nothing is loaded while the office is idle.
var localDialogue struct{ CLI, File, Label string }
var inference = make(chan struct{}, 1)

func configureDialogue(cli, file, label string) error {
	if file == "" && cli == "" {
		return nil
	}
	if cli == "" {
		var e error
		cli, e = exec.LookPath("llama-cli")
		if e != nil {
			return errors.New("install llama-cli or pass its absolute path using --llama-cli")
		}
	}
	if !filepath.IsAbs(cli) || !filepath.IsAbs(file) || !valid(label, 64) {
		return errors.New("use absolute paths for --llama-cli and --dialogue-model and a short model label")
	}
	for _, p := range []string{cli, file} {
		stat, e := os.Stat(p)
		if e != nil || !stat.Mode().IsRegular() {
			return fmt.Errorf("check dialogue model or executable %s", p)
		}
	}
	localDialogue.CLI = cli
	localDialogue.File = file
	localDialogue.Label = label
	return nil
}
func generateLine(ctx context.Context, prompt string) (string, error) {
	select {
	case inference <- struct{}{}:
		defer func() { <-inference }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	dir, err := os.MkdirTemp("", "bitcrew-line-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "prompt.txt")
	if e := os.WriteFile(file, []byte(prompt), 0600); e != nil {
		return "", e
	}
	c := exec.CommandContext(ctx, localDialogue.CLI, "-m", localDialogue.File, "--single-turn", "--conversation", "--simple-io", "--no-display-prompt", "--no-escape", "--no-warmup", "-t", "2", "-c", "2048", "-n", "96", "-f", file)
	c.Dir = dir
	// Do not pass developer credentials to a local speech model.
	for _, name := range []string{"PATH", "SystemRoot", "WINDIR", "TEMP", "TMP", "LD_LIBRARY_PATH", "DYLD_LIBRARY_PATH"} {
		if s, ok := os.LookupEnv(name); ok {
			c.Env = append(c.Env, name+"="+s)
		}
	}
	c.Env = append(c.Env, "HOME="+dir)
	out := &capped{max: 8192}
	c.Stdout = out
	c.WaitDelay = time.Second
	prepareProcess(c)
	if c.Run() != nil || out.cut {
		return "", errors.New("local model failed. Check llama-cli compatibility and the GGUF file")
	}
	answer := strings.TrimSpace(strings.Split(out.buf.String(), "[end of text]")[0])
	answer = strings.TrimSpace(strings.Trim(answer, "\""))
	if i := strings.IndexAny(answer, "\r\n"); i > 20 {
		answer = answer[:i]
	}
	return answer, nil
}
