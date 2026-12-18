package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestInterfaceTranslationKeysExist(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			fn, ok := call.Fun.(*ast.Ident)
			if !ok || (fn.Name != "tr" && !(name == "layout.go" && fn.Name == "t")) {
				return true
			}
			literal, ok := call.Args[0].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			key, err := strconv.Unquote(literal.Value)
			if err != nil || words[key][0] == "" || words[key][1] == "" {
				t.Errorf("%s: missing translation for %q", fset.Position(literal.Pos()), key)
			}
			return true
		})
	}
	// These keys are selected dynamically by the interface.
	for _, key := range []string{"intro1", "intro2", "intro3", "introSub1", "introSub2", "introSub3", "dark-lime", "dark-ocean", "dark-violet", "dark-amber", "en", "ru", "like", "open-app", "shuffle"} {
		if words[key][0] == "" || words[key][1] == "" {
			t.Errorf("missing dynamic translation for %q", key)
		}
	}
}

func TestRussianInterfaceTranslationsContainCyrillic(t *testing.T) {
	for key, pair := range words {
		if key == "en" {
			continue // Language names remain recognizable when choosing a locale.
		}
		if !strings.ContainsFunc(pair[1], func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) {
			t.Errorf("Russian translation %q has no Cyrillic text: %q", key, pair[1])
		}
	}
}
