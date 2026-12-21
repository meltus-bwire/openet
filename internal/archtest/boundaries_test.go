package archtest

import (
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/meltus-bwire/openet"

var update = flag.Bool("update", false, "rewrite docs/domain-map.md")

var tiers = map[string]int{
	"agent":        1,
	"brand":        1,
	"dialogue":     1,
	"environment":  1,
	"extension":    1,
	"provider":     1,
	"speech":       1,
	"stack":        1,
	"forge":        2,
	"project":      2,
	"review":       2,
	"runner":       2,
	"conversation": 3,
	"handoff":      3,
	"planning":     3,
	"reviewflow":   3,
	"tasks":        3,
	"terminal":     3,
	"workspace":    3,
}

var tierNames = []string{"Kernel", "Foundation", "Core", "Workflows", "App"}

var kernel = map[string]bool{"shared": true}

var app = map[string]bool{"app": true, "testkit": true, "archtest": true}

var layers = map[string]bool{"domain": true, "service": true, "infrastructure": true, "interfaces": true}

type sourceFile struct {
	path    string
	owner   string
	test    bool
	imports []string
}

func repositoryRoot(test *testing.T) string {
	test.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		test.Fatal(err)
	}
	return root
}

func ownerOf(slashPath string) string {
	parts := strings.Split(slashPath, "/")
	if len(parts) >= 2 && parts[0] == "internal" {
		return parts[1]
	}
	if parts[0] == "cmd" {
		return "cmd"
	}
	return "root"
}

func loadSources(otherTest *testing.T) []sourceFile {
	otherTest.Helper()
	root := repositoryRoot(otherTest)
	var files []sourceFile
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name := entry.Name(); path != root && strings.HasPrefix(name, ".") || name == "dist" || name == "web" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		file := sourceFile{path: filepath.ToSlash(relative), test: strings.HasSuffix(path, "_test.go")}
		file.owner = ownerOf(file.path)
		for _, spec := range parsed.Imports {
			value, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			file.imports = append(file.imports, value)
		}
		files = append(files, file)
		return nil
	})
	if err != nil {
		otherTest.Fatal(err)
	}
	return files
}

func tierOf(owner string) (int, bool) {
	switch {
	case owner == "root" || kernel[owner]:
		return 0, true
	case owner == "cmd" || app[owner]:
		return 4, true
	}
	tier, ok := tiers[owner]
	return tier, ok
}

func internalImport(path string) (string, bool) {
	rest, ok := strings.CutPrefix(path, modulePath+"/")
	if !ok {
		return "", false
	}
	return rest, true
}

func TestEveryPackageHasATier(test *testing.T) {
	for _, file := range loadSources(test) {
		if _, ok := tierOf(file.owner); !ok {
			test.Errorf("module %q (%s) has no tier: add it to tiers, kernel or app", file.owner, file.path)
		}
	}
}

func TestModuleBoundaries(otherTest *testing.T) {
	for _, file := range loadSources(otherTest) {
		from, _ := tierOf(file.owner)
		for _, imported := range file.imports {
			rest, ok := internalImport(imported)
			if !ok {
				continue
			}
			target := ownerOf(rest)
			if target == file.owner {
				continue
			}
			to, known := tierOf(target)
			if !known {
				otherTest.Errorf("%s imports %s, which has no tier", file.path, imported)
				continue
			}
			if target == "testkit" {
				if !file.test {
					otherTest.Errorf("%s imports the test kit outside a test", file.path)
				}
				continue
			}
			if to > from {
				otherTest.Errorf("%s (tier %d) imports %s (tier %d): declare a port and wire it in internal/app", file.path, from, imported, to)
			}
			if _, isModule := tiers[target]; !isModule {
				continue
			}
			viaAPI := rest == "internal/"+target+"/api" || strings.HasPrefix(rest, "internal/"+target+"/api/")
			viaRoot := rest == "internal/"+target
			if viaRoot && from == 4 {
				continue
			}
			if !viaAPI {
				otherTest.Errorf("%s imports %s: other modules may import only %s/internal/%s/api", file.path, imported, modulePath, target)
			}
		}
	}
}

func moduleGraph(otherTest *testing.T) map[string][]string {
	otherTest.Helper()
	edges := map[string]map[string]bool{}
	for module := range tiers {
		edges[module] = map[string]bool{}
	}
	for _, file := range loadSources(otherTest) {
		if _, ok := tiers[file.owner]; !ok || file.test {
			continue
		}
		for _, imported := range file.imports {
			rest, ok := internalImport(imported)
			if !ok {
				continue
			}
			if target := ownerOf(rest); target != file.owner {
				if _, isModule := tiers[target]; isModule {
					edges[file.owner][target] = true
				}
			}
		}
	}
	graph := map[string][]string{}
	for module, targets := range edges {
		list := []string{}
		for target := range targets {
			list = append(list, target)
		}
		sort.Strings(list)
		graph[module] = list
	}
	return graph
}

func TestModuleGraphHasNoCycles(test *testing.T) {
	graph := moduleGraph(test)
	state := map[string]int{}
	var visit func(module string, trail []string)
	visit = func(module string, trail []string) {
		switch state[module] {
		case 1:
			test.Errorf("modules import each other in a cycle: %s", strings.Join(append(trail, module), " -> "))
			return
		case 2:
			return
		}
		state[module] = 1
		for _, next := range graph[module] {
			visit(next, append(trail, module))
		}
		state[module] = 2
	}
	for module := range graph {
		visit(module, nil)
	}
}

func TestModulesKeepPrivateLayersInternal(test *testing.T) {
	root := repositoryRoot(test)
	for module := range tiers {
		base := filepath.Join(root, "internal", module)
		entries, err := os.ReadDir(base)
		if err != nil {
			test.Fatalf("module %q is in tiers but has no directory: %v", module, err)
		}
		hasAPI := false
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			switch entry.Name() {
			case "api":
				hasAPI = true
			case "internal":
			default:
				test.Errorf("private layer %s/%s must live under internal/%s/internal", module, entry.Name(), module)
			}
		}
		if !hasAPI {
			test.Errorf("module %q has no api package", module)
		}
		private, err := os.ReadDir(filepath.Join(base, "internal"))
		if err != nil {
			test.Errorf("module %q has no private internal directory", module)
			continue
		}
		for _, entry := range private {
			if !entry.IsDir() || !layers[entry.Name()] {
				test.Errorf("internal/%s/internal/%s is not one of domain, service, infrastructure, interfaces", module, entry.Name())
			}
		}
	}
}

func TestEveryModuleDirectoryIsRegistered(test *testing.T) {
	entries, err := os.ReadDir(filepath.Join(repositoryRoot(test), "internal"))
	if err != nil {
		test.Fatal(err)
	}
	for _, entry := range entries {
		if _, ok := tierOf(entry.Name()); entry.IsDir() && !ok {
			test.Errorf("internal/%s has no tier: add it to tiers, kernel or app", entry.Name())
		}
	}
}

func TestHandlersCallServices(otherTest *testing.T) {
	for _, file := range loadSources(otherTest) {
		if !strings.Contains(file.path, "/interfaces/") || file.test {
			continue
		}
		for _, imported := range file.imports {
			if imported == "os/exec" || strings.HasSuffix(imported, "/internal/infrastructure") {
				otherTest.Errorf("%s imports %s: handlers call their module's service", file.path, imported)
			}
		}
	}
}

func domainMap(test *testing.T) string {
	test.Helper()
	graph := moduleGraph(test)
	var builder strings.Builder
	builder.WriteString("# Domain map\n\nGenerated by `go test ./internal/archtest -update`. Do not edit by hand.\n\n")
	builder.WriteString("| Tier | Module | Imports |\n|---|---|---|\n")
	builder.WriteString("| 4 · App | `internal/app`, `cmd/*`, `internal/testkit`, `internal/archtest` | every module root and `api` |\n")
	for tier := 3; tier >= 1; tier-- {
		var modules []string
		for module, value := range tiers {
			if value == tier {
				modules = append(modules, module)
			}
		}
		sort.Strings(modules)
		for _, module := range modules {
			imports := "none"
			if len(graph[module]) > 0 {
				imports = "`" + strings.Join(graph[module], "`, `") + "`"
			}
			fmt.Fprintf(&builder, "| %d · %s | `%s` | %s |\n", tier, tierNames[tier], module, imports)
		}
	}
	builder.WriteString("| 0 · Kernel | `internal/shared`, embedded assets in the root package | no module |\n")
	return builder.String()
}

func TestDomainMapIsCurrent(test *testing.T) {
	path := filepath.Join(repositoryRoot(test), "docs", "domain-map.md")
	want := domainMap(test)
	if *update {
		if err := os.WriteFile(path, []byte(want), 0644); err != nil {
			test.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil || strings.ReplaceAll(string(got), "\r\n", "\n") != want {
		test.Fatal("docs/domain-map.md is stale: run go test ./internal/archtest -update and commit the result")
	}
}
