package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AndrewMeleka/codeweight/internal/testutil"
)

func run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	cmd := NewRoot()
	var out, errb bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), errb.String(), err
}

func project(t *testing.T) string {
	return testutil.WriteTree(t, map[string]string{
		"main.go":           "package main\n\nfunc main() {}\n",
		"package-lock.json": strings.Repeat("{\"a\": \"b\"},\n", 200),
		".claudeignore":     "package-lock.json\n",
	})
}

func historyDirs(t *testing.T, root string) int {
	t.Helper()
	ents, _ := os.ReadDir(filepath.Join(root, ".codeweight", "history"))
	return len(ents)
}

func TestBuild(t *testing.T) {
	root := project(t)
	for _, args := range [][]string{{root}, {"build", root}} {
		out, _, err := run(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "in 2 files") { // package-lock.json is AI-ignored
			t.Errorf("summary:\n%s", out)
		}
	}
	for _, p := range []string{"index.html", "report.md"} {
		if _, err := os.Stat(filepath.Join(root, ".codeweight", p)); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	md, _ := os.ReadFile(filepath.Join(root, ".codeweight", "report.md"))
	if strings.Contains(string(md), "package-lock.json") {
		t.Error("ignored file in report.md")
	}
	if n := historyDirs(t, root); n != 2 {
		t.Errorf("history folders = %d, want 2", n)
	}
}

func TestNoHistory(t *testing.T) {
	root := project(t)
	if _, _, err := run(t, root, "--no-history"); err != nil {
		t.Fatal(err)
	}
	if n := historyDirs(t, root); n != 0 {
		t.Errorf("history folders = %d, want 0", n)
	}
}

func TestServeOpensFile(t *testing.T) {
	root := project(t)
	var opened string
	openBrowser = func(u string) error { opened = u; return nil }
	t.Cleanup(func() { openBrowser = OpenBrowser })
	if _, _, err := run(t, "serve", root); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(opened, "file://") || !strings.HasSuffix(opened, "/.codeweight/index.html") {
		t.Errorf("opened %q", opened)
	}
}

func TestBadPath(t *testing.T) {
	if _, _, err := run(t, filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("expected error for missing path")
	}
}
