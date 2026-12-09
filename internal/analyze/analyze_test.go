package analyze

import (
	"testing"

	"github.com/AndrewMeleka/codeweight/internal/testutil"
	"github.com/AndrewMeleka/codeweight/internal/token"
)

func TestRun(t *testing.T) {
	root := testutil.WriteTree(t, map[string]string{
		"a.go":          "package a\n\nfunc A() {}\n",
		"sub/b.ts":      "export const b = 1",
		"bin.dat":       "\x00\x01\x02",
		".claudeignore": "ignored/\n",
		"ignored/c.go":  "package c\n",
	})
	res, err := Run(root, Options{Counter: token.Estimate{}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Stats.Files != 3 || res.Stats.Skipped.Binary != 1 {
		t.Fatalf("stats %+v", res.Stats)
	}
	byPath := map[string]int{}
	for i, f := range res.Project.Files {
		byPath[f.Path] = i
	}
	if _, ok := byPath["ignored/c.go"]; ok {
		t.Error("AI-ignored file was counted")
	}
	a := res.Project.Files[byPath["a.go"]]
	if a.Ext != ".go" || a.Lines != 3 || a.Size != 23 || a.Tokens != (token.Estimate{}).Count([]byte("package a\n\nfunc A() {}\n")) {
		t.Errorf("a.go = %+v", a)
	}
	if b := res.Project.Files[byPath["sub/b.ts"]]; b.Lines != 1 || b.Ext != ".ts" {
		t.Errorf("sub/b.ts = %+v", b)
	}
	if got := res.Project.IgnoreFiles; len(got) != 1 || got[0] != ".claudeignore" {
		t.Errorf("ignore files = %v", got)
	}
}
