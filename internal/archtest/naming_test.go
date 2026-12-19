package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
	"unicode/utf8"
)

func declaredNames(file *ast.File) []*ast.Ident {
	var names []*ast.Ident
	fields := func(list *ast.FieldList) {
		if list == nil {
			return
		}
		for _, field := range list.List {
			names = append(names, field.Names...)
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch declared := node.(type) {
		case *ast.FuncDecl:
			names = append(names, declared.Name)
			fields(declared.Recv)
		case *ast.FuncType:
			fields(declared.Params)
			fields(declared.Results)
		case *ast.StructType:
			fields(declared.Fields)
		case *ast.TypeSpec:
			names = append(names, declared.Name)
		case *ast.ValueSpec:
			names = append(names, declared.Names...)
		case *ast.LabeledStmt:
			names = append(names, declared.Label)
		case *ast.AssignStmt:
			if declared.Tok == token.DEFINE {
				for _, target := range declared.Lhs {
					if name, ok := target.(*ast.Ident); ok {
						names = append(names, name)
					}
				}
			}
		case *ast.RangeStmt:
			if declared.Tok == token.DEFINE {
				for _, target := range []ast.Expr{declared.Key, declared.Value} {
					if name, ok := target.(*ast.Ident); ok {
						names = append(names, name)
					}
				}
			}
		}
		return true
	})
	return names
}

func TestNamesAreLongerThanOneCharacter(test *testing.T) {
	root := repositoryRoot(test)
	for _, source := range loadSources(test) {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Join(root, filepath.FromSlash(source.path)), nil, 0)
		if err != nil {
			test.Fatal(err)
		}
		for _, name := range declaredNames(file) {
			if name.Name != "_" && utf8.RuneCountInString(name.Name) == 1 {
				test.Errorf("%s:%d: %q is a single-character name: name it after what the value is", source.path, fset.Position(name.Pos()).Line, name.Name)
			}
		}
	}
}
