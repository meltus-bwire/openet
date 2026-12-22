package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestCommentsAreFunctionDocstrings(test *testing.T) {
	root := repositoryRoot(test)
	for _, source := range loadSources(test) {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Join(root, filepath.FromSlash(source.path)), nil, parser.ParseComments)
		if err != nil {
			test.Fatal(err)
		}
		allowed := map[*ast.CommentGroup]bool{}
		for _, decl := range file.Decls {
			function, ok := decl.(*ast.FuncDecl)
			if !ok || function.Doc == nil {
				continue
			}
			allowed[function.Doc] = true
			text := function.Doc.Text()
			line := fset.Position(function.Pos()).Line
			for _, problem := range missingTags(function, text) {
				test.Errorf("%s:%d: docstring of %s %s", source.path, line, function.Name.Name, problem)
			}
			for _, advice := range forbiddenAdvice {
				if strings.Contains(text, advice) {
					test.Errorf("%s:%d: docstring of %s gives advice (%q): state only what it does, its input and what it returns", source.path, line, function.Name.Name, advice)
				}
			}
		}
		for _, group := range file.Comments {
			if allowed[group] {
				continue
			}
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "//go:") {
					continue
				}
				test.Errorf("%s:%d: only functions carry docstrings: remove this comment and express the intent in names", source.path, fset.Position(comment.Pos()).Line)
			}
		}
	}
}

func missingTags(function *ast.FuncDecl, text string) []string {
	var problems []string
	var tagged []string
	returned := false
	for _, line := range strings.Split(text, "\n") {
		if rest, ok := strings.CutPrefix(line, "@param "); ok {
			name, _, _ := strings.Cut(rest, " ")
			if strings.HasSuffix(name, ",") {
				problems = append(problems, "groups parameters on one @param line: give "+strings.TrimSuffix(name, ",")+" its own line")
			}
			tagged = append(tagged, name)
		}
		if strings.HasPrefix(line, "@returns ") {
			returned = true
		}
	}
	for _, field := range function.Type.Params.List {
		for _, name := range field.Names {
			if name.Name != "_" && !slices.Contains(tagged, name.Name) {
				problems = append(problems, "has no @param line for "+name.Name)
			}
		}
	}
	if function.Type.Results != nil && !returned {
		problems = append(problems, "has no @returns line")
	}
	if function.Type.Results == nil && returned {
		problems = append(problems, "has an @returns line but returns nothing")
	}
	return problems
}

var forbiddenAdvice = []string{"Call it", "Use it", "Pass a", "Pass the", "Remember to", "Make sure", "Be sure"}

var commentedFunction = regexp.MustCompile(`^\s*(export\s+)?(async\s+)?(function|class)\b|^\s*(const|let|var)\s+\w+\s*=\s*(async\s*)?(\(|function\b|\w+\s*=>)|^\s*(static\s+|async\s+)?\w+\s*\([^)]*\)\s*\{`)

func strayComments(path string, lines []string) []int {
	var found []int
	hashStyle := func() {
		for index, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") && !(index == 0 && strings.HasPrefix(trimmed, "#!")) {
				found = append(found, index+1)
			}
		}
	}
	switch extension := filepath.Ext(path); {
	case extension == ".js" || extension == ".cjs":
		for index := 0; index < len(lines); index++ {
			trimmed := strings.TrimSpace(lines[index])
			if strings.HasPrefix(trimmed, "//") {
				found = append(found, index+1)
				continue
			}
			if !strings.HasPrefix(trimmed, "/*") {
				continue
			}
			start := index
			for index < len(lines) && !strings.Contains(lines[index], "*/") {
				index++
			}
			next := index + 1
			for next < len(lines) && strings.TrimSpace(lines[next]) == "" {
				next++
			}
			if !strings.HasPrefix(trimmed, "/**") || next >= len(lines) || !commentedFunction.MatchString(lines[next]) {
				found = append(found, start+1)
			}
		}
	case extension == ".css":
		for index, line := range lines {
			if strings.Contains(line, "/*") {
				found = append(found, index+1)
			}
		}
	case extension == ".html":
		for index, line := range lines {
			if strings.Contains(line, "<!--") {
				found = append(found, index+1)
			}
		}
	case extension == ".py":
		hashStyle()
		for index, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, `"""`) || strings.HasPrefix(trimmed, `'''`) {
				found = append(found, index+1)
			}
			break
		}
	case extension == ".sh" || extension == ".yml" || extension == ".yaml" || strings.Contains(path, ".githooks/") || filepath.Base(path) == "Dockerfile" || filepath.Base(path) == "CODEOWNERS":
		hashStyle()
	}
	return found
}

func TestOtherFilesCarryNoStrayComments(test *testing.T) {
	root := repositoryRoot(test)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if name == ".git" || name == ".workspace" || name == "dist" || name == "node_modules" || name == "thirdparty" {
				return filepath.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if strings.HasSuffix(name, ".go") || strings.HasSuffix(name, ".md") || strings.HasSuffix(name, ".txt") || strings.HasSuffix(name, ".golden") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, line := range strayComments(relative, strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")) {
			test.Errorf("%s:%d: comment is not a docstring on a function or class: remove it", relative, line)
		}
		return nil
	})
	if err != nil {
		test.Fatal(err)
	}
}
