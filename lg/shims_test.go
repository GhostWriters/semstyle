package semlg

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// TestShimsComplete verifies everything semstyle exports is available here too, apart from
// the hook variables, which only work set on semstyle itself.
func TestShimsComplete(t *testing.T) {
	hooks := map[string]bool{"RenderPolicy": true, "HyperlinkModeFunc": true, "HyperlinkEligibleFunc": true}
	own := exportedNames(t, ".")
	for name := range exportedNames(t, "..") {
		if !own[name] && !hooks[name] {
			t.Errorf("semstyle.%s isn't re-exported", name)
		}
	}
}

// exportedNames returns the names the package in dir exports.
func exportedNames(t *testing.T, dir string) map[string]bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no Go files in %q: %v", dir, err)
	}
	names := map[string]bool{}
	add := func(id *ast.Ident) {
		if id.IsExported() {
			names[id.Name] = true
		}
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					add(d.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						add(s.Name)
					case *ast.ValueSpec:
						for _, id := range s.Names {
							add(id)
						}
					}
				}
			}
		}
	}
	return names
}
