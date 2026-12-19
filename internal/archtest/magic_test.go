package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

var identifierLike = regexp.MustCompile(`^-{0,2}[A-Za-z0-9_][A-Za-z0-9_./:@+=#*-]*$`)

var plainNumbers = map[string]bool{"0": true, "1": true}

type magicValue struct {
	line int
	text string
}

func namedDeclarations(file *ast.File) map[ast.Node]bool {
	named := map[ast.Node]bool{}
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if ok && (general.Tok == token.CONST || general.Tok == token.VAR || general.Tok == token.IMPORT) {
			named[general] = true
		}
	}
	return named
}

func magicValues(fset *token.FileSet, file *ast.File) []magicValue {
	named := namedDeclarations(file)
	var found []magicValue
	var visit func(node ast.Node) bool
	visit = func(node ast.Node) bool {
		if node == nil || named[node] {
			return false
		}
		switch value := node.(type) {
		case *ast.Field:
			if value.Type != nil {
				ast.Inspect(value.Type, visit)
			}
			return false
		case *ast.BasicLit:
			line := fset.Position(value.Pos()).Line
			switch value.Kind {
			case token.INT, token.FLOAT:
				if !plainNumbers[value.Value] {
					found = append(found, magicValue{line, value.Value})
				}
			case token.STRING:
				text, err := strconv.Unquote(value.Value)
				if err == nil && identifierLike.MatchString(text) {
					found = append(found, magicValue{line, value.Value})
				}
			}
		}
		return true
	}
	ast.Inspect(file, visit)
	return found
}

func TestNoMagicValues(test *testing.T) {
	root := repositoryRoot(test)
	for _, source := range loadSources(test) {
		if source.test {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Join(root, filepath.FromSlash(source.path)), nil, 0)
		if err != nil {
			test.Fatal(err)
		}
		for _, value := range magicValues(fset, file) {
			test.Errorf("%s:%d: magic value %s: declare it as a named constant", source.path, value.line, value.text)
		}
	}
}
