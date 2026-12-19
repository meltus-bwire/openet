package infrastructure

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

	"github.com/meltus-bwire/openet/internal/shared"
)

type stream struct {
	mu             sync.Mutex
	buf            []byte
	answer, reason string
	log            func(string)
}

func (stream *stream) Write(data []byte) (int, error) {
	stream.mu.Lock()
	defer stream.mu.Unlock()
	count := len(data)
	for len(data) > 0 {
		line, rest, end := bytes.Cut(data, []byte{'\n'})
		if len(stream.buf) < 1<<mebibyteShift {
			stream.buf = append(stream.buf, line...)
		}
		if end {
			stream.consume()
			stream.buf = stream.buf[:0]
		}
		data = rest
	}
	return count, nil
}
func (stream *stream) consume() {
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
	if len(stream.buf) == 0 {
		return
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal(stream.buf, &raw) != nil {
		stream.log(shared.Limit(string(stream.buf), maximumBufBytes))
		return
	}
	if otherRaw := raw[keyMessage]; len(otherRaw) > 0 && otherRaw[0] == '{' {
		var entry struct{ Content []struct{ Name, Text string } }
		if json.Unmarshal(otherRaw, &entry) == nil {
			for _, otherEntry := range entry.Content {
				if otherEntry.Name != "" {
					stream.log(otherEntry.Name)
				} else if otherEntry.Text != "" {
					stream.log(shared.Limit(otherEntry.Text, maximumTextBytes))
				}
			}
		}
		return
	}
	if json.Unmarshal(stream.buf, &event) != nil {
		return
	}
	switch event.Type {
	case typeError, typeTurnFailed:
		stream.reason = event.Message
		if stream.reason == "" {
			stream.reason = string(event.Error)
		}
	case typeResult:
		if event.IsError {
			stream.reason = event.Result
		} else {
			stream.answer = event.Result
		}
	case typeItemStarted:
		if event.Item.Command != "" {
			stream.log("$ " + shared.Limit(event.Item.Command, maximumCommandBytes))
		}
	case typeItemCompleted:
		switch event.Item.Type {
		case typeAgentMessage:
			stream.answer = event.Item.Text
		case typeCommandExecution:
			if event.Item.Output != "" {
				stream.log(shared.Limit(event.Item.Output, maximumOutputBytes))
			}
		case typeFileChange:
			for _, nextEntry := range event.Item.Changes {
				stream.log("Edited " + nextEntry.Path)
			}
		}
	}
}

// RunStream runs a provider or adapter command, feeds it the prompt on standard input and
// decodes its event stream.
// @param ctx bounds the run
// @param path the executable to run
// @param argv its arguments
// @param dir its working directory
// @param prompt the input
// @param log receives progress lines
// @returns the final answer limited to 24000 bytes, and an error when the run is
// cancelled, fails or ends without an answer.
func RunStream(ctx context.Context, path string, argv []string, dir, prompt string, log func(string)) (string, error) {
	cmd := exec.CommandContext(ctx, path, argv...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(prompt + "\n")
	sink := &stream{log: log}
	cmd.Stdout = sink
	cmd.Stderr = sink
	cmd.WaitDelay = waitDelaySeconds * time.Second
	if failure := shared.PrepareProvider(cmd); failure != nil {
		return "", failure
	}
	err := cmd.Run()
	sink.consume()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil || sink.answer == "" {
		if sink.reason != "" {
			return "", errors.New(shared.Limit(sink.reason, maximumReasonBytes))
		}
		if err != nil {
			return "", fmt.Errorf("%s failed (%w). Check sign-in and logs", filepath.Base(path), err)
		}
		return "", errors.New("no final answer received. Check the provider version and sign-in")
	}
	return shared.Limit(sink.answer, maximumAnswerBytes), nil
}
