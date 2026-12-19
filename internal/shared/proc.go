package shared

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

type Capped struct {
	Buf bytes.Buffer
	Max int
	Cut bool
}

// Write stores data until the limit is reached and records whether anything was dropped.
// @param data the next chunk of output
// @returns the full length of data and a nil error.
func (capped *Capped) Write(data []byte) (int, error) {
	count := len(data)
	if count > capped.Max-capped.Buf.Len() {
		data = data[:capped.Max-capped.Buf.Len()]
		capped.Cut = true
	}
	capped.Buf.Write(data)
	return count, nil
}

// Git runs a git command in a repository with a 90 second limit.
// @param root the repository
// @param args the git arguments
// @returns the trimmed output, limited to 100000 bytes, and an error carrying git's
// message when the command fails.
func Git(root string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeoutSeconds*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, toolGit, append([]string{flagC, root}, args...)...)
	PrepareProcess(cmd)
	cmd.WaitDelay = gitWaitDelaySeconds * time.Second
	out, stderr := &Capped{Max: maximumGitOutputBytes}, &Capped{Max: maximumGitErrorBytes}
	cmd.Stdout = out
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		if stderr.Buf.Len() > 0 {
			return "", errors.New(strings.TrimSpace(stderr.Buf.String()))
		}
		return "", err
	}
	text := strings.TrimSpace(out.Buf.String())
	if out.Cut {
		text += "\n… inspect the branch for the full diff."
	}
	return text, nil
}

// CLIAt runs a command in a directory with interactive prompts disabled.
// @param ctx bounds the run
// @param dir the working directory
// @param name the executable to run
// @param argv its arguments
// @returns the trimmed output, and an error when the command fails or prints more than 4
// MiB.
func CLIAt(ctx context.Context, dir, name string, argv ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, argv...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), argumentGHPROMPTDISABLED1, argumentGITTERMINALPROMPT0)
	PrepareProcess(cmd)
	cmd.WaitDelay = commandWaitDelaySeconds * time.Second
	capped, otherCapped := &Capped{Max: maximumCommandOutputMebibytes << mebibyteShift}, &Capped{Max: maximumCommandErrorBytes}
	cmd.Stdout = capped
	cmd.Stderr = otherCapped
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s: %w %s", name, err, otherCapped.Buf.String())
	}
	if capped.Cut {
		return "", errors.New("GitHub response too large")
	}
	return strings.TrimSpace(capped.Buf.String()), nil
}

// Installed reports whether an executable can be found on PATH.
// @param name the executable name
// @returns true when it is found.
func Installed(name string) bool { _, err := exec.LookPath(name); return err == nil }

// Delay waits for a duration or until the context ends.
// @param ctx can end the wait early
// @param duration how long to wait
// @returns nil after the full wait, or the context's error.
func Delay(ctx context.Context, duration time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(duration):
		return nil
	}
}
