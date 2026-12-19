package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

type suggestion struct {
	Technology
	Source string `json:"source"`
}
type discovery struct {
	Found    []suggestion `json:"found"`
	Head     string       `json:"head"`
	Warnings []string     `json:"warnings"`
}

func (d *discovery) add(t Technology, file string) {
	if len(d.Found) >= 500 || t.check() != nil {
		return
	}
	for _, x := range d.Found {
		if strings.EqualFold(x.Name, t.Name) && t.Version == x.Version && x.Category == t.Category {
			return
		}
	}
	d.Found = append(d.Found, suggestion{t, file})
}

var manifests = map[string][3]string{
	"package.json": {"Node.js", "Runtime", "npm test"}, "go.mod": {"Go", "Language", "go test ./..."}, "Cargo.toml": {"Rust", "Language", "cargo test"}, "composer.json": {"PHP", "Language", "composer test"}, "pyproject.toml": {"Python", "Language", "pytest"}, "requirements.txt": {"Python", "Language", "pytest"}, "mix.exs": {"Elixir", "Language", "mix test"}, "Gemfile": {"Ruby", "Language", "bundle exec rake test"}, "pom.xml": {"Maven", "Build", "mvn test"}, "build.gradle": {"Gradle", "Build", "./gradlew test"}, "build.gradle.kts": {"Gradle", "Build", "./gradlew test"}, "pubspec.yaml": {"Dart", "Language", "dart test"}, "Dockerfile": {"Docker", "Containers", ""}, "compose.yaml": {"Docker Compose", "Containers", ""}, "docker-compose.yml": {"Docker Compose", "Containers", ""}, "Package.swift": {"Swift", "Language", "swift test"}, "deno.json": {"Deno", "Runtime", "deno test"}, "vercel.json": {"Vercel", "Deployment", ""}, "Chart.yaml": {"Helm", "Infrastructure", "helm lint ."}, ".gitlab-ci.yml": {"GitLab CI", "Automation", ""}, ".coderabbit.yaml": {"CodeRabbit", "Review", ""},
}
var depLine = regexp.MustCompile(`(?m)^\s*["']?([A-Za-z0-9_./@-]+)["']?\s*(==|[<>=~!^]+|:)\s*["']?([0-9][0-9.a-zA-Z_+~-]*)`)
var mixDep = regexp.MustCompile(`\{:(\w+),\s*"([^"]+)"`)
var gemDep = regexp.MustCompile(`(?m)^\s*gem\s+["']([\w-]+)["'](?:,\s*["']([^"']+)["'])?`)
var goDep = regexp.MustCompile(`(?m)^[ \t]*(?:require[ \t]+)?([\w./_-]+)[ \t]+(v[\w.+-]+)`)
var simpleVersion = regexp.MustCompile(`^[a-zA-Z0-9\s=~<>^|.*+!_-]{1,90}$`)

func (d *discovery) manifest(file, data string) {
	key := path.Base(file)
	meta := manifests[key]
	if key == "stack.json" && file == ".bitcrew/stack.json" {
		var f stackFile
		if json.Unmarshal([]byte(data), &f) != nil || f.Format != 1 {
			d.Warnings = append(d.Warnings, "Expected a format 1 stack.json file")
			return
		}
		for _, t := range f.Stack {
			if t.check() != nil {
				d.Warnings = append(d.Warnings, "Skipped an invalid technology in stack.json")
				continue
			}
			d.add(t, file)
		}
		return
	}
	base := Technology{Name: meta[0], Category: meta[1], Test: meta[2]}
	var deps []Technology
	dep := func(k, v string) {
		if !simpleVersion.MatchString(v) {
			v = ""
		}
		if len(k) > 80 || strings.ContainsAny(k, " \t\n\r:=") {
			return
		}
		t := Technology{Name: k, Category: "Dependency", Version: v}
		switch k {
		case "next", "react", "vue", "svelte", "@angular/core", "phoenix", "laravel/framework", "django", "flask", "fastapi", "rails":
			t.Category = "Framework"
		case "stripe", "@stripe/stripe-js":
			t.Category = "Payments"
		case "@supabase/supabase-js", "pg", "redis", "mongoose", "prisma":
			t.Category = "Data"
		case "@clerk/nextjs", "next-auth":
			t.Category = "Authentication"
		case "posthog-js", "posthog-node":
			t.Category = "Analytics"
		}
		deps = append(deps, t)
	}
	switch key {
	case "package.json", "composer.json", "deno.json":
		var m struct {
			Dependencies, DevDependencies, Require, Imports, Engines map[string]any
			RequireDev                                               map[string]any `json:"require-dev"`
		}
		if json.Unmarshal([]byte(data), &m) != nil {
			d.Warnings = append(d.Warnings, "Could not parse "+file)
			break
		}
		if v, _ := m.Engines["node"].(string); simpleVersion.MatchString(v) {
			base.Version = v
		}
		for _, list := range []map[string]any{m.Dependencies, m.DevDependencies, m.Require, m.RequireDev, m.Imports} {
			for k, v := range list {
				if s, ok := v.(string); ok {
					dep(k, s)
				}
			}
		}
	case "go.mod":
		for _, line := range strings.Split(data, "\n") {
			if strings.HasPrefix(line, "go ") {
				base.Version = strings.TrimSpace(line[3:])
			}
		}
		for _, m := range goDep.FindAllStringSubmatch(data, 500) {
			dep(m[1], m[2])
		}
	case "mix.exs", "Gemfile":
		re := mixDep
		if key == "Gemfile" {
			re = gemDep
		}
		for _, m := range re.FindAllStringSubmatch(data, 500) {
			if m[1] == "elixir" {
				base.Version = m[2]
			} else {
				dep(m[1], m[2])
			}
		}
	case "requirements.txt", "Cargo.toml", "pubspec.yaml", "pyproject.toml":
		active := key == "requirements.txt"
		for _, line := range strings.Split(data, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "[") {
				active = strings.Contains(line, "dependencies]")
			}
			if key == "pubspec.yaml" && !strings.HasPrefix(line, "-") && strings.HasSuffix(line, ":") {
				active = strings.HasSuffix(line, "dependencies:")
			}
			if !active {
				continue
			}
			if m := depLine.FindStringSubmatch(line); m != nil {
				dep(m[1], m[2]+m[3])
			} else if key == "requirements.txt" && serviceID.MatchString(line) {
				dep(line, "")
			}
		}
	}
	d.add(base, file)
	slices.SortFunc(deps, func(a, b Technology) int { return strings.Compare(a.Name, b.Name) })
	for _, t := range deps {
		d.add(t, file)
	}
}

// Read regular, committed blobs from a single revision. Never execute project
// code, follow symlinks, expand submodules or send file contents to a server.
func scan(ctx context.Context, root string, demo bool) (discovery, error) {
	var d discovery
	if demo {
		d.Head = "Example"
		d.manifest("package.json", `{"dependencies":{"next":"^15","react":"^19","@supabase/supabase-js":"^2","posthog-js":"^1"}}`)
		d.add(Technology{Name: "Workspace conventions", Category: "Skill", Skills: []string{".agents/skills/conventions/SKILL.md"}}, ".agents/skills/conventions/SKILL.md")
		return d, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	head, err := cliAt(ctx, root, "git", "rev-parse", "--verify", "HEAD")
	if err != nil {
		return d, err
	}
	d.Head = head
	cmd := exec.CommandContext(ctx, "git", "ls-tree", "-rz", "--full-tree", head)
	cmd.Dir = root
	prepareProcess(cmd)
	buf := &capped{max: 16 << 20}
	cmd.Stdout = buf
	if cmd.Run() != nil {
		return d, errors.New("could not inspect the Git tree")
	}
	if buf.cut {
		d.Warnings = append(d.Warnings, "Tree listing limited to 16 MiB")
	}
	type blob struct{ name, hash string }
	var files []blob
	for _, line := range strings.Split(buf.buf.String(), "\x00") {
		meta, file, ok := strings.Cut(line, "\t")
		if !ok || !strings.HasPrefix(meta, "100") || len(file) > 256 {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) != 3 {
			continue
		}
		name := path.Base(file)
		if strings.Contains("/"+file, "/node_modules/") || strings.Contains("/"+file, "/vendor/") {
			continue
		}
		switch {
		case file == ".bitcrew/stack.json":
			files = append([]blob{{file, fields[2]}}, files...)
		case name == "SKILL.md":
			d.add(Technology{Name: path.Base(path.Dir(file)), Category: "Skill", Skills: []string{file}}, file)
		case strings.HasSuffix(name, ".tf"):
			d.add(Technology{Name: "Terraform", Category: "Infrastructure", Test: "terraform validate"}, file)
		case strings.HasSuffix(name, ".csproj"):
			d.add(Technology{Name: ".NET", Category: "Runtime", Test: "dotnet test"}, file)
		case strings.HasPrefix(file, ".github/workflows/"):
			d.add(Technology{Name: "GitHub Actions", Category: "Automation"}, file)
		case manifests[name][0] != "":
			files = append(files, blob{file, fields[2]})
		}
	}
	budget := 4 << 20
	for i, f := range files {
		if i >= 96 || budget <= 0 || len(d.Found) >= 500 {
			d.Warnings = append(d.Warnings, "Large repository. Showing a bounded selection of suggestions.")
			break
		}
		if ctx.Err() != nil {
			return d, ctx.Err()
		}
		c := exec.CommandContext(ctx, "git", "cat-file", "blob", f.hash)
		c.Dir = root
		prepareProcess(c)
		out := &capped{max: 256 << 10}
		c.Stdout = out
		if c.Run() != nil || out.cut {
			d.Warnings = append(d.Warnings, fmt.Sprintf("Skipped unreadable or oversized %s", f.name))
			continue
		}
		budget -= out.buf.Len()
		d.manifest(f.name, out.buf.String())
	}
	return d, nil
}
