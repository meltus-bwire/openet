package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"strings"
	"time"

	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/stack/internal/domain"
	"github.com/meltus-bwire/openet/internal/stack/internal/service"
)

// Scan suggests stack entries from the committed files of a repository.
// @param ctx bounds the scan
// @param root the repository
// @param demo true to return sample suggestions without reading a repository
// @returns the suggestions with the scanned commit and any warnings, and an error when
// Git fails.
func Scan(ctx context.Context, root string, demo bool) (service.Discovery, error) {
	var discovery service.Discovery
	if demo {
		discovery.Head = headExample
		discovery.Manifest(sampleManifest, `{"dependencies":{"next":"^15","react":"^19","@supabase/supabase-js":"^2","posthog-js":"^1"}}`)
		discovery.Add(domain.Technology{Name: "Workspace conventions", Category: categorySkill, Skills: []string{".agents/skills/conventions/SKILL.md"}}, ".agents/skills/conventions/SKILL.md")
		return discovery, nil
	}
	ctx, cancel := context.WithTimeout(ctx, scanTimeoutSeconds*time.Second)
	defer cancel()
	head, err := shared.CLIAt(ctx, root, toolGit, argumentRevParse, flagVerify, argumentHEAD)
	if err != nil {
		return discovery, err
	}
	discovery.Head = head
	cmd := exec.CommandContext(ctx, toolGit, argumentLsTree, flagRz, flagFullTree, head)
	cmd.Dir = root
	shared.PrepareProcess(cmd)
	buf := &shared.Capped{Max: maximumTreeMebibytes << mebibyteShift}
	cmd.Stdout = buf
	if cmd.Run() != nil {
		return discovery, errors.New("could not inspect the Git tree")
	}
	if buf.Cut {
		discovery.Warnings = append(discovery.Warnings, "Tree listing limited to 16 MiB")
	}
	type blob struct{ name, hash string }
	var files []blob
	for _, line := range strings.Split(buf.Buf.String(), "\x00") {
		meta, file, ok := strings.Cut(line, "\t")
		if !ok || !strings.HasPrefix(meta, prefix100) || len(file) > maximumFileLength {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) != expectedFieldsLength {
			continue
		}
		name := path.Base(file)
		if strings.Contains("/"+file, "/node_modules/") || strings.Contains("/"+file, "/vendor/") {
			continue
		}
		switch {
		case file == ".openet/stack.json":
			files = append([]blob{{file, fields[objectHashField]}}, files...)
		case name == nameSKILLMd:
			discovery.Add(domain.Technology{Name: path.Base(path.Dir(file)), Category: categorySkill, Skills: []string{file}}, file)
		case strings.HasSuffix(name, ".tf"):
			discovery.Add(domain.Technology{Name: nameTerraform, Category: categoryInfrastructure, Test: "terraform validate"}, file)
		case strings.HasSuffix(name, ".csproj"):
			discovery.Add(domain.Technology{Name: ".NET", Category: categoryRuntime, Test: "dotnet test"}, file)
		case strings.HasPrefix(file, ".github/workflows/"):
			discovery.Add(domain.Technology{Name: "GitHub Actions", Category: categoryAutomation}, file)
		case service.Manifests[name].Name != "":
			files = append(files, blob{file, fields[objectHashField]})
		}
	}
	budget := manifestBudgetMebibytes << mebibyteShift
	for index, currentBlob := range files {
		if index >= maximumIndex || budget <= 0 || len(discovery.Found) >= maximumFoundLength {
			discovery.Warnings = append(discovery.Warnings, "Large repository. Showing a bounded selection of suggestions.")
			break
		}
		if ctx.Err() != nil {
			return discovery, ctx.Err()
		}
		command := exec.CommandContext(ctx, toolGit, argumentCatFile, argumentBlob, currentBlob.hash)
		command.Dir = root
		shared.PrepareProcess(command)
		out := &shared.Capped{Max: maximumManifestKibibytes << kibibyteShift}
		command.Stdout = out
		if command.Run() != nil || out.Cut {
			discovery.Warnings = append(discovery.Warnings, fmt.Sprintf("Skipped unreadable or oversized %s", currentBlob.name))
			continue
		}
		budget -= out.Buf.Len()
		discovery.Manifest(currentBlob.name, out.Buf.String())
	}
	return discovery, nil
}
