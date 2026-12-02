package analyze

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/cache"
	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/testutil"
	"github.com/AndrewMeleka/codeweight/internal/token"
)

func runCached(t *testing.T, root string) *Result {
	t.Helper()
	c := cache.Open(root, cache.Options{Version: "t", Tokenizer: "est", ConfigHash: "x"})
	if c == nil {
		t.Fatal("no cache")
	}
	defer c.Close()
	res, err := Run(root, Options{Config: model.DefaultConfig(), Counter: token.Estimate{}, Cache: c})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Save(nil); err != nil {
		t.Fatal(err)
	}
	return res
}

func TestCachePaths(t *testing.T) {
	root := testutil.WriteTree(t, map[string]string{
		"a.go":    "package a\n",
		"b.go":    "package b\n",
		"c.go":    "package c\n",
		"bin.dat": "\x00\x01\x02",
	})
	r1 := runCached(t, root)
	if r1.Stats.Analyzed != 4 || r1.Stats.Files != 3 || r1.Stats.Skipped.Binary != 1 {
		t.Fatalf("first run stats %+v", r1.Stats)
	}

	r2 := runCached(t, root)
	if r2.Stats.CacheHits != 4 || r2.Stats.Analyzed != 0 || r2.Stats.Skipped.Binary != 1 {
		t.Fatalf("second run stats %+v", r2.Stats)
	}

	later := time.Now().Add(time.Hour)
	_ = os.Chtimes(filepath.Join(root, "a.go"), later, later) // touched, same content
	_ = os.WriteFile(filepath.Join(root, "b.go"), []byte("package bb\n// changed\n"), 0o644)
	_ = os.Remove(filepath.Join(root, "c.go"))
	r3 := runCached(t, root)
	if r3.Stats.HashHits != 1 || r3.Stats.Analyzed != 1 || r3.Stats.CacheHits != 1 || r3.Stats.Files != 2 {
		t.Fatalf("third run stats %+v", r3.Stats)
	}
	if f := r3.Project.FileByPath("b.go"); f == nil || f.Lines != 2 {
		t.Fatalf("b.go not re-analyzed: %+v", f)
	}

	// mtime update from the hash hit was persisted; deleted file dropped.
	r4 := runCached(t, root)
	if r4.Stats.CacheHits != 3 || r4.Stats.Analyzed != 0 {
		t.Fatalf("fourth run stats %+v", r4.Stats)
	}
}

func TestNoCacheMatchesCache(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "heavy")
	tmp := t.TempDir()
	// Copy so the cache directory is not created inside testdata.
	copyDir(t, root, tmp)
	cfg := model.DefaultConfig()
	plain, err := Run(tmp, Options{Config: cfg, Counter: token.Estimate{}})
	if err != nil {
		t.Fatal(err)
	}
	runCached(t, tmp)
	cached := runCached(t, tmp)
	if cached.Stats.Analyzed != 0 {
		t.Fatalf("expected full cache reuse, got %+v", cached.Stats)
	}
	if len(plain.Findings) != len(cached.Findings) {
		t.Fatalf("findings differ: %d vs %d", len(plain.Findings), len(cached.Findings))
	}
	for i := range plain.Findings {
		if plain.Findings[i] != cached.Findings[i] {
			t.Errorf("finding %d differs:\n%+v\n%+v", i, plain.Findings[i], cached.Findings[i])
		}
	}
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}
