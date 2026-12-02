package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/analyze"
	"github.com/AndrewMeleka/codeweight/internal/cache"
	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/report"
	"github.com/AndrewMeleka/codeweight/internal/rules"
	"github.com/AndrewMeleka/codeweight/internal/token"
	"github.com/AndrewMeleka/codeweight/internal/version"
)

// scanFlags are shared by every command that scans.
type scanFlags struct {
	threshold int
	fresh     bool
	noCache   bool
	verbose   bool
}

// HistoryEntry is the summary written to .codeweight/history per run.
type HistoryEntry struct {
	Timestamp   time.Time      `json:"timestamp"`
	Version     string         `json:"version"`
	TotalTokens int            `json:"totalTokens"`
	Files       int            `json:"files"`
	Overall     int            `json:"overall"`
	Categories  map[string]int `json:"categories"`
	Findings    map[string]int `json:"findingsByRule"`
}

// scan runs the whole pipeline on path and returns the report. Warnings go to stderr.
func scan(path string, f scanFlags, writeHistory bool, stderr io.Writer) (*report.Report, error) {
	root, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", path)
	}
	var warnings []string
	warn := func(s string) {
		warnings = append(warnings, s)
		fmt.Fprintln(stderr, "codeweight:", s)
	}

	cfg := model.DefaultConfig()
	if f.threshold > 0 {
		cfg.LargeFileTokens = f.threshold
	}
	ruleset := rules.Enabled(rules.All(), cfg)

	counter, terr := token.Default()
	if terr != nil {
		warn(fmt.Sprintf("warning: tokenizer unavailable (%v); using chars/4 estimate", terr))
	}

	var c *cache.Cache
	if !f.noCache {
		c = cache.Open(root, cache.Options{
			Fresh:      f.fresh,
			Version:    version.CacheKey(),
			Tokenizer:  counter.Name(),
			ConfigHash: cfg.Hash(rules.IDs(ruleset)...),
			Warn:       warn,
		})
		defer c.Close()
		if c != nil && c.Invalidated != "" && f.verbose {
			fmt.Fprintf(stderr, "codeweight: cache rebuilt (%s)\n", c.Invalidated)
		}
	}

	opts := analyze.Options{Config: cfg, Counter: counter, Rules: ruleset}
	if c != nil {
		opts.Cache = c
	}
	start := time.Now()
	res, err := analyze.Run(root, opts)
	if err != nil {
		return nil, err
	}
	r := report.Build(res, counter.Name(), time.Now())
	r.Warnings = warnings
	if f.verbose {
		s := res.Stats
		fmt.Fprintf(stderr, "codeweight: %d files in %s (cache: %d unchanged, %d same hash, %d analyzed; skipped: %d ignored, %d binary, %d too large)\n",
			s.Files, time.Since(start).Round(time.Millisecond), s.CacheHits, s.HashHits, s.Analyzed,
			s.Skipped.Ignored, s.Skipped.Binary, s.Skipped.TooLarge)
	}

	if c != nil {
		if err := c.Save(r); err != nil {
			fmt.Fprintf(stderr, "codeweight: warning: could not write cache (%v)\n", err)
		} else if writeHistory {
			h := HistoryEntry{
				Timestamp: r.GeneratedAt, Version: r.Version, TotalTokens: r.Totals.Tokens,
				Files: r.Totals.Files, Overall: r.Scores.Overall, Categories: r.Scores.Categories,
				Findings: r.FindingCounts(),
			}
			if err := c.AddHistory(h); err != nil {
				fmt.Fprintf(stderr, "codeweight: warning: could not write history (%v)\n", err)
			}
		}
	}
	return r, nil
}

func pathArg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return "."
}
