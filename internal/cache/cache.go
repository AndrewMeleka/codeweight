// Package cache implements the on-disk .codeweight/ cache: per-file results,
// the last report and a short run history.
//
//	.codeweight/
//	  .gitignore          "*"
//	  meta.json           schema version, codeweight version, tokenizer, config hash
//	  cache/files.json    per-file results
//	  last-report.json    full report of the last run
//	  history/<ts>.json   one summary per run (newest 30 kept)
//	  lock                held while a run uses the cache
package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// Names of things inside the project.
const (
	DirName       = ".codeweight"
	SchemaVersion = 1
	HistoryKeep   = 30
)

// Options configures Open.
type Options struct {
	Fresh     bool   // delete cache/ before use (history is kept)
	Version   string // codeweight version
	Tokenizer string // tokenizer encoding
	// ConfigHash is the hash of the effective rule config (thresholds,
	// enabled rules, flags).
	ConfigHash string
	LockWait   time.Duration // how long to wait for another run; default 2s
	Warn       func(string)  // receives warnings; default: discard
	now        func() time.Time
}

// Meta is stored in meta.json. Any difference invalidates the per-file cache.
type Meta struct {
	Schema     int    `json:"schemaVersion"`
	Version    string `json:"codeweightVersion"`
	Tokenizer  string `json:"tokenizer"`
	ConfigHash string `json:"configHash"`
}

type filesDoc struct {
	Files map[string]model.File `json:"files"`
}

// Cache is an open .codeweight/ directory. It is safe for concurrent Get/Put.
type Cache struct {
	dir  string
	meta Meta
	old  map[string]model.File
	mu   sync.Mutex
	next map[string]model.File
	opts Options
	// Invalidated is set when an existing cache was discarded (and why).
	Invalidated string
}

// Dir returns the .codeweight directory for a project root.
func Dir(root string) string { return filepath.Join(root, DirName) }

// Clear removes the whole .codeweight/ folder of a project.
func Clear(root string) error { return os.RemoveAll(Dir(root)) }

// Open opens (creating if needed) the cache for root. It never fails hard:
// when the cache cannot be used (read-only folder, locked by another run) it
// reports the reason through opts.Warn and returns nil, meaning "run without
// cache". A corrupt or outdated cache is rebuilt.
func Open(root string, opts Options) *Cache {
	if opts.Warn == nil {
		opts.Warn = func(string) {}
	}
	if opts.LockWait == 0 {
		opts.LockWait = 2 * time.Second
	}
	if opts.now == nil {
		opts.now = time.Now
	}
	dir := Dir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		opts.Warn(fmt.Sprintf("notice: cannot create %s (%v); running without cache", dir, errText(err)))
		return nil
	}
	if err := ensureGitignore(dir); err != nil {
		opts.Warn(fmt.Sprintf("notice: %s is not writable (%v); running without cache", dir, errText(err)))
		return nil
	}
	if err := acquireLock(filepath.Join(dir, "lock"), opts.LockWait); err != nil {
		if errors.Is(err, errLocked) {
			opts.Warn("warning: another codeweight run is using the cache; running without cache")
		} else {
			opts.Warn(fmt.Sprintf("notice: cannot lock cache (%v); running without cache", errText(err)))
		}
		return nil
	}

	c := &Cache{
		dir:  dir,
		old:  map[string]model.File{},
		next: map[string]model.File{},
		opts: opts,
		meta: Meta{Schema: SchemaVersion, Version: opts.Version, Tokenizer: opts.Tokenizer, ConfigHash: opts.ConfigHash},
	}
	if opts.Fresh {
		_ = os.RemoveAll(filepath.Join(dir, "cache"))
		return c
	}
	if reason := c.checkMeta(); reason != "" {
		c.Invalidated = reason
		_ = os.RemoveAll(filepath.Join(dir, "cache"))
		return c
	}
	b, err := os.ReadFile(filepath.Join(dir, "cache", "files.json"))
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			opts.Warn(fmt.Sprintf("warning: cannot read cache (%v); rebuilding", errText(err)))
		}
		return c
	}
	var doc filesDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		opts.Warn("warning: cache/files.json is corrupt; rebuilding")
		return c
	}
	for k, v := range doc.Files {
		if v.Path == k { // ignore malformed entries
			c.old[k] = v
		}
	}
	return c
}

// checkMeta returns why the existing cache cannot be reused, or "" if it can.
// A missing meta.json on a brand-new cache is not worth a warning.
func (c *Cache) checkMeta() string {
	b, err := os.ReadFile(filepath.Join(c.dir, "meta.json"))
	if errors.Is(err, fs.ErrNotExist) {
		if _, serr := os.Stat(filepath.Join(c.dir, "cache")); serr == nil {
			return "meta.json missing"
		}
		return "" // brand-new cache: nothing to invalidate
	}
	var m Meta
	if err != nil || json.Unmarshal(b, &m) != nil {
		c.opts.Warn("warning: .codeweight/meta.json is corrupt; rebuilding cache")
		return "corrupt meta.json"
	}
	switch {
	case m.Schema != c.meta.Schema:
		return "cache schema changed"
	case m.Version != c.meta.Version:
		return "codeweight version changed"
	case m.Tokenizer != c.meta.Tokenizer:
		return "tokenizer changed"
	case m.ConfigHash != c.meta.ConfigHash:
		return "rule configuration changed"
	}
	return ""
}

// Get returns the cached entry for a relative path.
func (c *Cache) Get(rel string) (model.File, bool) {
	f, ok := c.old[rel]
	return f, ok
}

// Put records the entry to keep. Entries not Put are dropped on Save.
func (c *Cache) Put(f model.File) {
	c.mu.Lock()
	c.next[f.Path] = f
	c.mu.Unlock()
}

// Len returns the number of entries loaded from disk.
func (c *Cache) Len() int { return len(c.old) }

// Save writes meta.json, cache/files.json and last-report.json atomically.
func (c *Cache) Save(lastReport any) error {
	c.mu.Lock()
	doc := filesDoc{Files: c.next}
	err := writeJSONAtomic(filepath.Join(c.dir, "cache", "files.json"), doc, false)
	c.mu.Unlock()
	if err != nil {
		return err
	}
	if err := writeJSONAtomic(filepath.Join(c.dir, "meta.json"), c.meta, true); err != nil {
		return err
	}
	if lastReport != nil {
		return writeJSONAtomic(filepath.Join(c.dir, "last-report.json"), lastReport, false)
	}
	return nil
}

// AddHistory writes history/<timestamp>.json and keeps the newest HistoryKeep.
func (c *Cache) AddHistory(summary any) error {
	hdir := filepath.Join(c.dir, "history")
	// RFC 3339 in UTC with ':' replaced so the name is valid on Windows;
	// fixed width so names sort chronologically.
	name := strings.ReplaceAll(c.opts.now().UTC().Format("2006-01-02T15:04:05.000000000Z07:00"), ":", "-") + ".json"
	if err := writeJSONAtomic(filepath.Join(hdir, name), summary, true); err != nil {
		return err
	}
	return pruneHistory(hdir, HistoryKeep)
}

func pruneHistory(dir string, keep int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > keep {
		if err := os.Remove(filepath.Join(dir, names[0])); err != nil {
			return err
		}
		names = names[1:]
	}
	return nil
}

// History reads all history summaries, oldest first, into raw JSON.
func History(root string) ([]json.RawMessage, error) {
	dir := filepath.Join(Dir(root), "history")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []json.RawMessage
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil || !json.Valid(b) {
			continue // skip corrupt entries
		}
		out = append(out, json.RawMessage(b))
	}
	return out, nil
}

// Close releases the lock. Safe to call on a nil Cache.
func (c *Cache) Close() error {
	if c == nil {
		return nil
	}
	return os.Remove(filepath.Join(c.dir, "lock"))
}

func ensureGitignore(dir string) error {
	p := filepath.Join(dir, ".gitignore")
	if b, err := os.ReadFile(p); err == nil && strings.TrimSpace(string(b)) == "*" {
		return nil
	}
	return writeFileAtomic(p, []byte("*\n"))
}

func errText(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	return err.Error()
}
