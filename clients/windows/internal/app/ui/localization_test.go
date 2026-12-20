package ui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/nanodevmc/caolis/windows/internal/app/localize"
)

func TestInterfaceTranslationKeysExist(t *testing.T) {
	translations := localize.Entries()
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			isTranslation := false
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				pkg, ok := fn.X.(*ast.Ident)
				isTranslation = ok && pkg.Name == "localize" && fn.Sel.Name == "Translate"
			case *ast.Ident:
				isTranslation = name == "layout.go" && fn.Name == "t"
			}
			if !isTranslation {
				return true
			}
			literal, ok := call.Args[0].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			key, err := strconv.Unquote(literal.Value)
			if err != nil || translations[key][0] == "" || translations[key][1] == "" {
				t.Errorf("%s: missing translation for %q", fset.Position(literal.Pos()), key)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// These keys are selected dynamically by the interface.
	for _, key := range []string{"intro1", "intro2", "intro3", "introSub1", "introSub2", "introSub3", "dark-lime", "dark-ocean", "dark-violet", "dark-amber", "en", "ru", "like", "open-app", "shuffle"} {
		if translations[key][0] == "" || translations[key][1] == "" {
			t.Errorf("missing dynamic translation for %q", key)
		}
	}
}
