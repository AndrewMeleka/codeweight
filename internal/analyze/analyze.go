// Package analyze runs the full pipeline: walk → read/tokenize/per-file rules
// (concurrently, with optional cache) → project rules.
package analyze

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"

	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/rules"
	"github.com/AndrewMeleka/codeweight/internal/scan"
	"github.com/AndrewMeleka/codeweight/internal/token"
)

// FileCache is the per-file cache used by Run. A nil FileCache disables caching.
type FileCache interface {
	// Get returns the cached entry for rel, if any.
	Get(rel string) (model.File, bool)
	// Put records the entry for rel. Entries not Put during a run are dropped.
	Put(f model.File)
}

// Options configures Run.
type Options struct {
	Config  model.Config
	Counter token.Counter
	Rules   []rules.Rule
	Cache   FileCache
	Workers int
}

// Stats describes how a run used the cache.
type Stats struct {
	Files     int          `json:"files"`
	CacheHits int          `json:"cacheHits"` // size+mtime unchanged: file not read
	HashHits  int          `json:"hashHits"`  // read and hashed, content unchanged
	Analyzed  int          `json:"analyzed"`  // fully analyzed
	Skipped   scan.Skipped `json:"skipped"`
}

// Result is the output of Run.
type Result struct {
	Project  *model.Project
	Findings []model.Finding
	Stats    Stats
}

// Run analyzes the project at root.
func Run(root string, opts Options) (*Result, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if opts.Counter == nil {
		opts.Counter = token.Estimate{}
	}
	if opts.Rules == nil {
		opts.Rules = rules.Enabled(rules.All(), opts.Config)
	}
	if opts.Workers <= 0 {
		opts.Workers = runtime.GOMAXPROCS(0)
	}
	entries, skipped, err := scan.Walk(root)
	if err != nil {
		return nil, err
	}

	var fileRules []rules.FileRule
	for _, r := range opts.Rules {
		if fr, ok := r.(rules.FileRule); ok {
			fileRules = append(fileRules, fr)
		}
	}

	type out struct {
		f    *model.File
		kind int // 0 analyzed, 1 cache hit, 2 hash hit, -1 error
	}
	results := make([]out, len(entries))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < opts.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				f, kind := analyzeOne(entries[i], opts, fileRules)
				results[i] = out{f, kind}
			}
		}()
	}
	for i := range entries {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	stats := Stats{Skipped: skipped}
	p := &model.Project{Root: root, Name: filepath.Base(root), Config: opts.Config}
	for _, r := range results {
		if r.kind < 0 || r.f == nil {
			stats.Skipped.Other++
			continue
		}
		if opts.Cache != nil {
			opts.Cache.Put(*r.f)
		}
		switch r.kind {
		case 1:
			stats.CacheHits++
		case 2:
			stats.HashHits++
		default:
			stats.Analyzed++
		}
		if r.f.Binary {
			stats.Skipped.Binary++
			continue
		}
		p.Files = append(p.Files, r.f)
	}
	stats.Files = len(p.Files)

	aiMatch, aiFiles := scan.LoadAIIgnore(root)
	p.AIIgnoreFiles = aiFiles
	p.AIIgnored = aiMatch.Match

	for _, r := range opts.Rules {
		for _, fd := range r.Check(p) {
			// A file already excluded from AI tools is not a problem for them.
			if fd.File != "" && p.FileByPath(fd.File) != nil && p.AIIgnored(fd.File, false) {
				continue
			}
			p.Findings = append(p.Findings, fd)
		}
	}
	sort.SliceStable(p.Findings, func(i, j int) bool {
		return p.Findings[i].TokensSaved > p.Findings[j].TokensSaved
	})
	return &Result{Project: p, Findings: p.Findings, Stats: stats}, nil
}

func analyzeOne(e scan.Entry, opts Options, fileRules []rules.FileRule) (*model.File, int) {
	var cached model.File
	var hasCached bool
	if opts.Cache != nil {
		cached, hasCached = opts.Cache.Get(e.Rel)
		if hasCached && cached.Size == e.Size && cached.ModTime == e.ModTime {
			c := cached
			return &c, 1
		}
	}
	content, err := os.ReadFile(e.Abs)
	if err != nil {
		return nil, -1
	}
	sum := sha256.Sum256(content)
	hash := hex.EncodeToString(sum[:])
	if hasCached && cached.SHA256 == hash && cached.Size == int64(len(content)) {
		c := cached
		c.ModTime = e.ModTime
		return &c, 2
	}
	f := &model.File{
		Path: e.Rel, Ext: scan.Ext(e.Rel), Size: int64(len(content)), ModTime: e.ModTime, SHA256: hash,
	}
	if scan.IsBinary(content) {
		f.Binary = true
		return f, 0
	}
	f.Tokens = opts.Counter.Count(content)
	f.Lines = scan.CountLines(content)
	for _, r := range fileRules {
		f.Findings = append(f.Findings, r.CheckFile(f, content, opts.Config)...)
	}
	return f, 0
}
