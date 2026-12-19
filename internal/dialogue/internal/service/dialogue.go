package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/meltus-bwire/openet/internal/shared"
)

type Model struct {
	CLI, File, Label string
	slot             chan struct{}
}

// Enabled reports whether a local dialogue model is configured.
// @returns true when the receiver is set and names a model file.
func (model *Model) Enabled() bool { return model != nil && model.File != "" }

// Name gives the display label of the dialogue model.
// @returns the label, or an empty string when no model is configured.
func (model *Model) Name() string {
	if model == nil {
		return ""
	}
	return model.Label
}

// Configure validates the llama.cpp command and the GGUF model given on the command line.
// @param cli the llama.cpp executable path or empty to search PATH
// @param file the model path
// @param label the display name
// @returns the model, nil when neither path is given, and an error when a path is
// relative, missing or the label is invalid.
func Configure(cli, file, label string) (*Model, error) {
	if file == "" && cli == "" {
		return nil, nil
	}
	if cli == "" {
		var err error
		cli, err = exec.LookPath(toolLlamaCli)
		if err != nil {
			return nil, errors.New("install llama-cli or pass its absolute path using --llama-cli")
		}
	}
	if !filepath.IsAbs(cli) || !filepath.IsAbs(file) || !shared.Valid(label, maximumLabelCharacters) {
		return nil, errors.New("use absolute paths for --llama-cli and --dialogue-model and a short model label")
	}
	for _, text := range []string{cli, file} {
		stat, failure := os.Stat(text)
		if failure != nil || !stat.Mode().IsRegular() {
			return nil, fmt.Errorf("check dialogue model or executable %s", text)
		}
	}
	return &Model{CLI: cli, File: file, Label: label, slot: make(chan struct{}, 1)}, nil
}

// Line generates one short reply from the local model, running one generation at a time.
// @param ctx bounds the run
// @param prompt the text given to the model
// @returns the first line of the reply, and an error when the context ends or the model
// fails.
func (model *Model) Line(ctx context.Context, prompt string) (string, error) {
	select {
	case model.slot <- struct{}{}:
		defer func() { <-model.slot }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	dir, err := os.MkdirTemp("", lineFolderPattern)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, filePromptTxt)
	if failure := os.WriteFile(file, []byte(prompt), privateFileMode); failure != nil {
		return "", failure
	}
	command := exec.CommandContext(ctx, model.CLI, flagM, model.File, flagSingleTurn, flagConversation, flagSimpleIo, flagNoDisplayPrompt, flagNoEscape, flagNoWarmup, flagT, argument2, flagC, argument2048, flagN, argument96, flagF, file)
	command.Dir = dir
	for _, name := range []string{argumentPATH, argumentSystemRoot, argumentWINDIR, argumentTEMP, argumentTMP, argumentLDLIBRARYPATH, argumentDYLDLIBRARYPATH} {
		if text, ok := os.LookupEnv(name); ok {
			command.Env = append(command.Env, name+"="+text)
		}
	}
	command.Env = append(command.Env, homeVariablePrefix+dir)
	out := &shared.Capped{Max: maximumLineBytes}
	command.Stdout = out
	command.WaitDelay = time.Second
	shared.PrepareProcess(command)
	if command.Run() != nil || out.Cut {
		return "", errors.New("local model failed. Check llama-cli compatibility and the GGUF file")
	}
	answer := strings.TrimSpace(strings.Split(out.Buf.String(), "[end of text]")[0])
	answer = strings.TrimSpace(strings.Trim(answer, "\""))
	if count := strings.IndexAny(answer, "\r\n"); count > maximumCount {
		answer = answer[:count]
	}
	return answer, nil
}
