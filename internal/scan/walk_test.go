package scan

import (
	"reflect"
	"strings"
	"testing"

	"github.com/AndrewMeleka/codeweight/internal/testutil"
)

func TestWalk(t *testing.T) {
	root := testutil.WriteTree(t, map[string]string{
		".gitignore":               "ignored/\n*.log\n",
		"main.go":                  "package main\n",
		"a.log":                    "x",
		"ignored/x.go":             "x",
		"sub/.gitignore":           "secret.txt\n",
		"sub/secret.txt":           "s",
		"sub/util.go":              "package sub\n",
		"other/secret.txt":         "not ignored here",
		"node_modules/pkg/i.js":    "x",
		"vendor/v.go":              "x",
		".codeweight/cache/f.json": "{}",
		".git/HEAD":                "ref",
		"big.txt":                  strings.Repeat("a", MaxFileSize+1),
	})
	entries, skipped, err := Walk(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Rel)
	}
	want := []string{".gitignore", "main.go", "other/secret.txt", "sub/.gitignore", "sub/util.go"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	if skipped.TooLarge != 1 || skipped.Ignored != 2 {
		t.Errorf("skipped = %+v", skipped)
	}
}

func TestHelpers(t *testing.T) {
	tests := []struct {
		name string
		got  any
		want any
	}{
		{"binary nul", IsBinary([]byte("ab\x00c")), true},
		{"binary text", IsBinary([]byte("hello")), false},
		{"lines empty", CountLines(nil), 0},
		{"lines trailing nl", CountLines([]byte("a\nb\n")), 2},
		{"lines no trailing nl", CountLines([]byte("a\nb")), 2},
		{"ext", Ext("a/B.GO"), ".go"},
		{"ext none", Ext("Makefile"), "Makefile"},
		{"ext dotfile", Ext(".gitignore"), ".gitignore"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestAIIgnore(t *testing.T) {
	root := testutil.WriteTree(t, map[string]string{".claudeignore": "*.lock\ngen/\n"})
	ms, found := LoadAIIgnore(root)
	if !reflect.DeepEqual(found, []string{".claudeignore"}) {
		t.Fatalf("found = %v", found)
	}
	if !ms.Match("yarn.lock", false) || !ms.Match("gen", true) || !ms.Match("gen/a.go", false) || ms.Match("a.go", false) {
		t.Error("unexpected match results")
	}
}

// Files and folders in an AI ignore file are pruned like .gitignore ones.
func TestWalkAIIgnore(t *testing.T) {
	root := testutil.WriteTree(t, map[string]string{
		".claudeignore": "*.lock\ngen/\n",
		"a.go":          "package a\n",
		"yarn.lock":     "x",
		"sub/b.lock":    "x",
		"gen/x.go":      "x",
		"gen/deep/y.go": "x",
	})
	ms, _ := LoadAIIgnore(root)
	entries, skipped, err := Walk(root, ms)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Rel)
	}
	if want := []string{".claudeignore", "a.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if skipped.Ignored != 2 { // the two lock files; gen/ is pruned without reading
		t.Errorf("skipped = %+v", skipped)
	}
}
