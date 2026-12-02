package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

func opts(warn *[]string) Options {
	return Options{
		Version: "v1", Tokenizer: "o200k_base", ConfigHash: "h1", LockWait: 50 * time.Millisecond,
		Warn: func(s string) { *warn = append(*warn, s) },
	}
}

func saveOne(t *testing.T, root string, o Options) {
	t.Helper()
	c := Open(root, o)
	if c == nil {
		t.Fatal("Open returned nil")
	}
	c.Put(model.File{Path: "a.go", Size: 3, Tokens: 7})
	if err := c.Save(map[string]int{"x": 1}); err != nil {
		t.Fatal(err)
	}
	c.Close()
}

func TestRoundTripAndLayout(t *testing.T) {
	root := t.TempDir()
	var warn []string
	saveOne(t, root, opts(&warn))
	for _, p := range []string{".gitignore", "meta.json", "cache/files.json", "last-report.json"} {
		if _, err := os.Stat(filepath.Join(root, DirName, p)); err != nil {
			t.Errorf("missing %s: %v", p, err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(root, DirName, ".gitignore")); strings.TrimSpace(string(b)) != "*" {
		t.Errorf(".gitignore = %q", b)
	}
	if _, err := os.Stat(filepath.Join(root, DirName, "lock")); !os.IsNotExist(err) {
		t.Error("lock not released")
	}
	c := Open(root, opts(&warn))
	defer c.Close()
	if f, ok := c.Get("a.go"); !ok || f.Tokens != 7 {
		t.Fatalf("Get = %+v %v", f, ok)
	}
	if len(warn) != 0 {
		t.Errorf("unexpected warnings %v", warn)
	}
}

func TestDropsEntriesNotPut(t *testing.T) {
	root := t.TempDir()
	var warn []string
	saveOne(t, root, opts(&warn))
	c := Open(root, opts(&warn))
	c.Put(model.File{Path: "b.go"})
	_ = c.Save(nil)
	c.Close()
	c = Open(root, opts(&warn))
	defer c.Close()
	if _, ok := c.Get("a.go"); ok {
		t.Error("a.go should have been dropped")
	}
	if _, ok := c.Get("b.go"); !ok {
		t.Error("b.go missing")
	}
}

func TestInvalidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(o *Options, root string)
		reason string
	}{
		{"version", func(o *Options, _ string) { o.Version = "v2" }, "codeweight version changed"},
		{"tokenizer", func(o *Options, _ string) { o.Tokenizer = "cl100k" }, "tokenizer changed"},
		{"config", func(o *Options, _ string) { o.ConfigHash = "h2" }, "rule configuration changed"},
		{"fresh", func(o *Options, _ string) { o.Fresh = true }, ""},
		{"corrupt meta", func(_ *Options, root string) {
			_ = os.WriteFile(filepath.Join(root, DirName, "meta.json"), []byte("{nope"), 0o644)
		}, "corrupt meta.json"},
		{"missing meta", func(_ *Options, root string) {
			_ = os.Remove(filepath.Join(root, DirName, "meta.json"))
		}, "meta.json missing"},
		{"schema", func(_ *Options, root string) {
			b, _ := json.Marshal(Meta{Schema: 99, Version: "v1", Tokenizer: "o200k_base", ConfigHash: "h1"})
			_ = os.WriteFile(filepath.Join(root, DirName, "meta.json"), b, 0o644)
		}, "cache schema changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			var warn []string
			saveOne(t, root, opts(&warn))
			_ = os.WriteFile(filepath.Join(root, DirName, "history-marker"), nil, 0o644)
			o := opts(&warn)
			tt.mutate(&o, root)
			c := Open(root, o)
			defer c.Close()
			if c == nil {
				t.Fatal("nil cache")
			}
			if _, ok := c.Get("a.go"); ok {
				t.Error("stale entry reused")
			}
			if c.Invalidated != tt.reason {
				t.Errorf("Invalidated = %q, want %q", c.Invalidated, tt.reason)
			}
			if _, err := os.Stat(filepath.Join(root, DirName, "history-marker")); err != nil {
				t.Error("files outside cache/ must be kept")
			}
		})
	}
}

func TestCorruptFilesJSON(t *testing.T) {
	root := t.TempDir()
	var warn []string
	saveOne(t, root, opts(&warn))
	_ = os.WriteFile(filepath.Join(root, DirName, "cache", "files.json"), []byte("garbage"), 0o644)
	c := Open(root, opts(&warn))
	defer c.Close()
	if c == nil || c.Len() != 0 {
		t.Fatal("expected empty, usable cache")
	}
	if len(warn) != 1 {
		t.Errorf("warnings = %v", warn)
	}
}

func TestLockContention(t *testing.T) {
	root := t.TempDir()
	var warn []string
	first := Open(root, opts(&warn))
	if first == nil {
		t.Fatal("first open failed")
	}
	defer first.Close()
	if second := Open(root, opts(&warn)); second != nil {
		t.Fatal("second open should fall back to no cache")
	}
	if len(warn) != 1 || !strings.Contains(warn[0], "another codeweight run") {
		t.Errorf("warnings = %v", warn)
	}
}

func TestStaleLock(t *testing.T) {
	root := t.TempDir()
	lock := filepath.Join(root, DirName, "lock")
	_ = os.MkdirAll(filepath.Dir(lock), 0o755)
	_ = os.WriteFile(lock, []byte("1"), 0o644)
	old := time.Now().Add(-time.Hour)
	_ = os.Chtimes(lock, old, old)
	var warn []string
	c := Open(root, opts(&warn))
	if c == nil {
		t.Fatalf("stale lock not taken over: %v", warn)
	}
	c.Close()
}

func TestReadOnly(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("permissions not enforced")
	}
	root := t.TempDir()
	if err := os.Chmod(root, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(root, 0o755)
	var warn []string
	if c := Open(root, opts(&warn)); c != nil {
		t.Fatal("expected nil cache for read-only folder")
	}
	if len(warn) != 1 || !strings.HasPrefix(warn[0], "notice:") {
		t.Errorf("warnings = %v", warn)
	}
}

func TestHistoryPrune(t *testing.T) {
	root := t.TempDir()
	var warn []string
	o := opts(&warn)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	i := 0
	o.now = func() time.Time { i++; return base.Add(time.Duration(i) * time.Minute) }
	c := Open(root, o)
	defer c.Close()
	for n := 0; n < HistoryKeep+5; n++ {
		if err := c.AddHistory(map[string]int{"n": n}); err != nil {
			t.Fatal(err)
		}
	}
	h, err := History(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != HistoryKeep {
		t.Fatalf("history len = %d", len(h))
	}
	if string(h[0]) != "{\n  \"n\": 5\n}\n" {
		t.Errorf("oldest kept = %s", h[0])
	}
	entries, _ := os.ReadDir(filepath.Join(root, DirName, "history"))
	if strings.Contains(entries[0].Name(), ":") {
		t.Errorf("history name contains ':' %s", entries[0].Name())
	}
}

func TestClear(t *testing.T) {
	root := t.TempDir()
	var warn []string
	saveOne(t, root, opts(&warn))
	if err := Clear(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(Dir(root)); !os.IsNotExist(err) {
		t.Error(".codeweight still exists")
	}
}
