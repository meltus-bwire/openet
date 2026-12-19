package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	extensionapi "github.com/meltus-bwire/openet/internal/extension/api"
	"github.com/meltus-bwire/openet/internal/runner/internal/infrastructure"
)

func (runner *Runner) extension(ctx context.Context, agent agentapi.Agent, dir, prompt string, write bool, log func(string)) (string, error) {
	ext := runner.Extensions[agent.Provider]
	mode := modeProvider
	if extensionapi.IDPattern.MatchString(agent.Sandbox.Mode) {
		ext = runner.Extensions[agent.Sandbox.Mode]
		mode = modeRuntime
	}
	if ext.Kind != mode {
		return "", fmt.Errorf("configure %s using --adapters before running this agent", mode)
	}
	data, _ := json.Marshal(map[string]any{keyProtocol: 1, keyKind: mode, keyProvider: agent.Provider, keyModel: agent.Model, keyEffort: agent.Effort, keyWrite: write, keyPrompt: prompt})
	log("Starting trusted " + mode + " adapter · " + ext.ID)
	if mode == modeProvider {
		return infrastructure.RunStream(ctx, ext.Executable, ext.Args, dir, string(data), log)
	}
	parent := ""
	if write {
		parent = filepath.Dir(dir)
	}
	base, err := os.MkdirTemp(parent, adapterFolderPattern)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(base)
	if err = infrastructure.Snapshot(ctx, dir, base); err != nil {
		return "", err
	}
	out, err := infrastructure.RunStream(ctx, ext.Executable, ext.Args, filepath.Join(base, folderSource), string(data), log)
	if err == nil && write {
		err = infrastructure.ImportSnapshot(ctx, dir, base)
	}
	return out, err
}

// RunAdapter runs a review, forge or deploy adapter with a one-line JSON request.
// @param ctx bounds the run
// @param ext the adapter
// @param dir the working directory
// @param request the JSON line
// @returns the adapter's result text, and an error when the adapter fails.
func RunAdapter(ctx context.Context, ext extensionapi.Extension, dir, request string) (string, error) {
	return infrastructure.RunStream(ctx, ext.Executable, ext.Args, dir, request, func(string) {})
}
