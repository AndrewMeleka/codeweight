package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AndrewMeleka/codeweight/internal/testutil"
)

func exec(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	cmd := NewRoot()
	var out, errb bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), errb.String(), err
}

func noisyProject(t *testing.T) string {
	return testutil.WriteTree(t, map[string]string{
		"main.go":           "package main\n\nfunc main() {}\n",
		"package-lock.json": strings.Repeat("{\"a\": \"b\"},\n", 2000),
		"web/app.min.js":    "var a=1;",
	})
}

func TestReportJSON(t *testing.T) {
	root := noisyProject(t)
	out, _, err := exec(t, "report", root, "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Totals struct{ Files int }
		Scores struct{ Overall int }
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if r.Totals.Files != 3 {
		t.Errorf("files = %d", r.Totals.Files)
	}
	for _, p := range []string{"meta.json", "last-report.json", "cache/files.json", ".gitignore"} {
		if _, err := os.Stat(filepath.Join(root, ".codeweight", p)); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	h, _ := os.ReadDir(filepath.Join(root, ".codeweight", "history"))
	if len(h) != 1 {
		t.Errorf("history entries = %d", len(h))
	}
}

func TestReportToFile(t *testing.T) {
	root := noisyProject(t)
	out := filepath.Join(t.TempDir(), "r.md")
	if _, _, err := exec(t, "report", root, "--format", "md", "-o", out, "--no-cache"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	if !strings.HasPrefix(string(b), "# codeweight report") {
		t.Errorf("md = %.80s", b)
	}
	if _, err := os.Stat(filepath.Join(root, ".codeweight")); !os.IsNotExist(err) {
		t.Error("--no-cache must not create .codeweight")
	}
}

func TestCI(t *testing.T) {
	root := noisyProject(t)
	tests := []struct {
		min  string
		code int
	}{{"0", 0}, {"100", 1}}
	for _, tt := range tests {
		_, _, err := exec(t, "ci", root, "--min-score", tt.min)
		code := 0
		var ee *ExitError
		if errors.As(err, &ee) {
			code = ee.Code
		} else if err != nil {
			t.Fatal(err)
		}
		if code != tt.code {
			t.Errorf("min %s: exit %d, want %d", tt.min, code, tt.code)
		}
	}
}

func TestIgnoreAndCacheClear(t *testing.T) {
	root := noisyProject(t)
	out, _, err := exec(t, "ignore", root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "\npackage-lock.json\n") || !strings.Contains(out, "\n*.min.js\n") {
		t.Errorf("ignore output:\n%s", out)
	}
	if _, _, err := exec(t, "cache", "clear", root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".codeweight")); !os.IsNotExist(err) {
		t.Error(".codeweight not removed")
	}
}

func TestFreshKeepsHistory(t *testing.T) {
	root := noisyProject(t)
	for i := 0; i < 2; i++ {
		args := []string{"report", root}
		if i == 1 {
			args = append(args, "--fresh", "-v")
		}
		if _, _, err := exec(t, args...); err != nil {
			t.Fatal(err)
		}
	}
	h, _ := os.ReadDir(filepath.Join(root, ".codeweight", "history"))
	if len(h) != 2 {
		t.Errorf("history entries = %d, want 2", len(h))
	}
}

func TestFlagConflictsAndBadPath(t *testing.T) {
	if _, _, err := exec(t, "report", ".", "--fresh", "--no-cache"); err == nil {
		t.Error("expected error for --fresh with --no-cache")
	}
	if _, _, err := exec(t, "report", filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("expected error for missing path")
	}
}
