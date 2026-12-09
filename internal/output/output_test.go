package output

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/report"
)

func rep(t time.Time) *report.Report {
	return &report.Report{Project: "p", GeneratedAt: t}
}

func TestWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), DirName)
	// Leftovers from versions with a file cache.
	for _, p := range []string{"cache/files.json", "meta.json", "last-report.json", "history/2026-01-01T00-00-00Z.json"} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		_ = os.WriteFile(filepath.Join(dir, p), []byte("{}"), 0o644)
	}
	now := time.Date(2026, 12, 9, 15, 4, 5, 0, time.Local)
	res, err := Write(dir, rep(now), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{res.HTML, res.Markdown, filepath.Join(res.History, HTMLName), filepath.Join(res.History, MDName), filepath.Join(dir, ".gitignore")} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	if filepath.Base(res.History) != "2026-12-09_15-04-05" {
		t.Errorf("history dir %s", res.History)
	}
	for _, p := range []string{"cache", "meta.json", "last-report.json", "history/2026-01-01T00-00-00Z.json"} {
		if _, err := os.Stat(filepath.Join(dir, p)); !os.IsNotExist(err) {
			t.Errorf("legacy %s not removed", p)
		}
	}

	// Same second again: a suffixed folder, not an overwrite.
	res2, err := Write(dir, rep(now), false)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(res2.History) != "2026-12-09_15-04-05-2" {
		t.Errorf("collision dir %s", res2.History)
	}

	res3, err := Write(dir, rep(now), true)
	if err != nil || res3.History != "" {
		t.Fatalf("noHistory: %v %q", err, res3.History)
	}
	if ents, _ := os.ReadDir(filepath.Join(dir, HistoryDir)); len(ents) != 2 {
		t.Errorf("history folders = %d, want 2", len(ents))
	}
}

func TestPrune(t *testing.T) {
	dir := filepath.Join(t.TempDir(), DirName)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)
	for i := 0; i < HistoryKeep+5; i++ {
		if _, err := Write(dir, rep(start.Add(time.Duration(i)*time.Hour)), false); err != nil {
			t.Fatal(err)
		}
	}
	ents, _ := os.ReadDir(filepath.Join(dir, HistoryDir))
	if len(ents) != HistoryKeep {
		t.Fatalf("history folders = %d, want %d", len(ents), HistoryKeep)
	}
	if ents[0].Name() != start.Add(5*time.Hour).Format(TimeFormat) {
		t.Errorf("oldest kept = %s", ents[0].Name())
	}
}
