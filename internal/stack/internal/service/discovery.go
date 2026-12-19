package service

import (
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/meltus-bwire/openet/internal/stack/internal/domain"
)

type suggestion struct {
	domain.Technology
	Source string `json:"source"`
}

type Discovery struct {
	Found    []suggestion `json:"found"`
	Head     string       `json:"head"`
	Warnings []string     `json:"warnings"`
}

// Add records a suggested technology unless it is invalid, a duplicate or over the limit
// of 500.
// @param technology the suggestion
// @param file the path it was found in
func (discovery *Discovery) Add(technology domain.Technology, file string) {
	if len(discovery.Found) >= maximumFoundLength || technology.Check() != nil {
		return
	}
	for _, currentSuggestion := range discovery.Found {
		if strings.EqualFold(currentSuggestion.Name, technology.Name) && technology.Version == currentSuggestion.Version && currentSuggestion.Category == technology.Category {
			return
		}
	}
	discovery.Found = append(discovery.Found, suggestion{technology, file})
}

type ManifestKind struct {
	Name     string
	Category string
	Test     string
	Read     func(reading *manifestReading)
}

type manifestReading struct {
	file       string
	data       string
	base       *domain.Technology
	dependency func(name, version string)
	warn       func(message string)
}

const (
	portableStackFile      = ".openet/stack.json"
	portableStackFormat    = 1
	dependencyCategory     = "Dependency"
	maximumDependencyName  = 80
	maximumPatternMatches  = 500
	goVersionPrefix        = "go "
	nodeEngine             = "node"
	elixirLanguage         = "elixir"
	tableDependencySuffix  = "dependencies]"
	yamlDependencySuffix   = "dependencies:"
	forbiddenNameCharacter = " \t\n\r:="
)

var Manifests = map[string]ManifestKind{
	"package.json":       {Name: "Node.js", Category: "Runtime", Test: "npm test", Read: readJSONManifest},
	"go.mod":             {Name: "Go", Category: "Language", Test: "go test ./...", Read: readGoModule},
	"Cargo.toml":         {Name: "Rust", Category: "Language", Test: "cargo test", Read: readTableDependencies},
	"composer.json":      {Name: "PHP", Category: "Language", Test: "composer test", Read: readJSONManifest},
	"pyproject.toml":     {Name: "Python", Category: "Language", Test: "pytest", Read: readTableDependencies},
	"requirements.txt":   {Name: "Python", Category: "Language", Test: "pytest", Read: readRequirements},
	"mix.exs":            {Name: "Elixir", Category: "Language", Test: "mix test", Read: readMixDependencies},
	"Gemfile":            {Name: "Ruby", Category: "Language", Test: "bundle exec rake test", Read: readGemDependencies},
	"pom.xml":            {Name: "Maven", Category: "Build", Test: "mvn test"},
	"build.gradle":       {Name: "Gradle", Category: "Build", Test: "./gradlew test"},
	"build.gradle.kts":   {Name: "Gradle", Category: "Build", Test: "./gradlew test"},
	"pubspec.yaml":       {Name: "Dart", Category: "Language", Test: "dart test", Read: readYAMLDependencies},
	"Dockerfile":         {Name: "Docker", Category: "Containers"},
	"compose.yaml":       {Name: "Docker Compose", Category: "Containers"},
	"docker-compose.yml": {Name: "Docker Compose", Category: "Containers"},
	"Package.swift":      {Name: "Swift", Category: "Language", Test: "swift test"},
	"deno.json":          {Name: "Deno", Category: "Runtime", Test: "deno test", Read: readJSONManifest},
	"vercel.json":        {Name: "Vercel", Category: "Deployment"},
	"Chart.yaml":         {Name: "Helm", Category: "Infrastructure", Test: "helm lint ."},
	".gitlab-ci.yml":     {Name: "GitLab CI", Category: "Automation"},
	".coderabbit.yaml":   {Name: "CodeRabbit", Category: "Review"},
}

var dependencyCategories = map[string]string{
	"next": "Framework", "react": "Framework", "vue": "Framework", "svelte": "Framework", "@angular/core": "Framework",
	"phoenix": "Framework", "laravel/framework": "Framework", "django": "Framework", "flask": "Framework",
	"fastapi": "Framework", "rails": "Framework",
	"stripe": "Payments", "@stripe/stripe-js": "Payments",
	"@supabase/supabase-js": "Data", "pg": "Data", "redis": "Data", "mongoose": "Data", "prisma": "Data",
	"@clerk/nextjs": "Authentication", "next-auth": "Authentication",
	"posthog-js": "Analytics", "posthog-node": "Analytics",
}
var depLine = regexp.MustCompile(`(?m)^\s*["']?([A-Za-z0-9_./@-]+)["']?\s*(==|[<>=~!^]+|:)\s*["']?([0-9][0-9.a-zA-Z_+~-]*)`)
var mixDep = regexp.MustCompile(`\{:(\w+),\s*"([^"]+)"`)
var gemDep = regexp.MustCompile(`(?m)^\s*gem\s+["']([\w-]+)["'](?:,\s*["']([^"']+)["'])?`)
var goDep = regexp.MustCompile(`(?m)^[ \t]*(?:require[ \t]+)?([\w./_-]+)[ \t]+(v[\w.+-]+)`)
var simpleVersion = regexp.MustCompile(`^[a-zA-Z0-9\s=~<>^|.*+!_-]{1,90}$`)

func readJSONManifest(reading *manifestReading) {
	var manifest struct {
		Dependencies, DevDependencies, Require, Imports, Engines map[string]any
		RequireDev                                               map[string]any `json:"require-dev"`
	}
	if json.Unmarshal([]byte(reading.data), &manifest) != nil {
		reading.warn("Could not parse " + reading.file)
		return
	}
	if version, _ := manifest.Engines[nodeEngine].(string); simpleVersion.MatchString(version) {
		reading.base.Version = version
	}
	for _, list := range []map[string]any{manifest.Dependencies, manifest.DevDependencies, manifest.Require, manifest.RequireDev, manifest.Imports} {
		for name, value := range list {
			if version, ok := value.(string); ok {
				reading.dependency(name, version)
			}
		}
	}
}

func readGoModule(reading *manifestReading) {
	for _, line := range strings.Split(reading.data, "\n") {
		if version, found := strings.CutPrefix(line, goVersionPrefix); found {
			reading.base.Version = strings.TrimSpace(version)
		}
	}
	for _, match := range goDep.FindAllStringSubmatch(reading.data, maximumPatternMatches) {
		reading.dependency(match[1], match[versionGroup])
	}
}

func readPatternDependencies(reading *manifestReading, pattern *regexp.Regexp, language string) {
	for _, match := range pattern.FindAllStringSubmatch(reading.data, maximumPatternMatches) {
		if language != "" && match[1] == language {
			reading.base.Version = match[versionGroup]
			continue
		}
		reading.dependency(match[1], match[versionGroup])
	}
}

func readMixDependencies(reading *manifestReading) {
	readPatternDependencies(reading, mixDep, elixirLanguage)
}

func readGemDependencies(reading *manifestReading) {
	readPatternDependencies(reading, gemDep, "")
}

func readSectionedDependencies(reading *manifestReading, active bool, yamlSections bool, bareNames bool) {
	for _, line := range strings.Split(reading.data, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			active = strings.Contains(line, tableDependencySuffix)
		}
		if yamlSections && !strings.HasPrefix(line, "-") && strings.HasSuffix(line, ":") {
			active = strings.HasSuffix(line, yamlDependencySuffix)
		}
		if !active {
			continue
		}
		if match := depLine.FindStringSubmatch(line); match != nil {
			reading.dependency(match[1], match[operatorGroup]+match[versionNumberGroup])
		} else if bareNames && domain.ServiceID.MatchString(line) {
			reading.dependency(line, "")
		}
	}
}

func readRequirements(reading *manifestReading) {
	readSectionedDependencies(reading, true, false, true)
}

func readTableDependencies(reading *manifestReading) {
	readSectionedDependencies(reading, false, false, false)
}

func readYAMLDependencies(reading *manifestReading) {
	readSectionedDependencies(reading, false, true, false)
}

func (discovery *Discovery) readPortableStack(file, data string) {
	var stackFile domain.StackFile
	if json.Unmarshal([]byte(data), &stackFile) != nil || stackFile.Format != portableStackFormat {
		discovery.Warnings = append(discovery.Warnings, "Expected a format 1 stack.json file")
		return
	}
	for _, technology := range stackFile.Stack {
		if technology.Check() != nil {
			discovery.Warnings = append(discovery.Warnings, "Skipped an invalid technology in stack.json")
			continue
		}
		discovery.Add(technology, file)
	}
}

// Manifest reads the content of one manifest and records the technology and dependencies
// it declares. Unreadable content adds a warning.
// @param file the repository-relative path
// @param data the file content
func (discovery *Discovery) Manifest(file, data string) {
	if file == portableStackFile {
		discovery.readPortableStack(file, data)
		return
	}
	kind := Manifests[path.Base(file)]
	base := domain.Technology{Name: kind.Name, Category: kind.Category, Test: kind.Test}
	var dependencies []domain.Technology
	if kind.Read != nil {
		kind.Read(&manifestReading{
			file: file,
			data: data,
			base: &base,
			warn: func(message string) { discovery.Warnings = append(discovery.Warnings, message) },
			dependency: func(name, version string) {
				if !simpleVersion.MatchString(version) {
					version = ""
				}
				if len(name) > maximumDependencyName || strings.ContainsAny(name, forbiddenNameCharacter) {
					return
				}
				category := dependencyCategory
				if known, found := dependencyCategories[name]; found {
					category = known
				}
				dependencies = append(dependencies, domain.Technology{Name: name, Category: category, Version: version})
			},
		})
	}
	discovery.Add(base, file)
	slices.SortFunc(dependencies, func(first, second domain.Technology) int {
		return strings.Compare(first.Name, second.Name)
	})
	for _, dependency := range dependencies {
		discovery.Add(dependency, file)
	}
}
