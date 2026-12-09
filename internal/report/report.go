// Package report aggregates analysis results and renders them as a
// self-contained HTML page and a Markdown report.
package report

import (
	"sort"
	"strings"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/analyze"
	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/version"
)

// Report is everything the HTML and Markdown outputs show.
type Report struct {
	Version     string        `json:"version"`
	Project     string        `json:"project"`
	GeneratedAt time.Time     `json:"generatedAt"`
	Tokenizer   string        `json:"tokenizer"`
	IgnoreFiles []string      `json:"ignoreFiles"`
	Totals      Totals        `json:"totals"`
	Files       []model.File  `json:"files"` // sorted by tokens, descending
	Folders     []Breakdown   `json:"folders"`
	Extensions  []Breakdown   `json:"extensions"`
	Languages   []Language    `json:"languages"` // heaviest first
	Stats       analyze.Stats `json:"stats"`
	Warnings    []string      `json:"warnings,omitempty"`
}

// Totals are project-wide sums.
type Totals struct {
	Tokens int   `json:"tokens"`
	Files  int   `json:"files"`
	Lines  int   `json:"lines"`
	Bytes  int64 `json:"bytes"`
}

// Breakdown aggregates files by top-level folder or by extension.
type Breakdown struct {
	Name   string `json:"name"`
	Tokens int    `json:"tokens"`
	Files  int    `json:"files"`
	Lines  int    `json:"lines"`
	Bytes  int64  `json:"bytes"`
}

// Build assembles a Report from an analysis result.
func Build(res *analyze.Result, tokenizer string, now time.Time) *Report {
	p := res.Project
	r := &Report{
		Version:     version.Version,
		Project:     p.Name,
		GeneratedAt: now,
		Tokenizer:   tokenizer,
		IgnoreFiles: p.IgnoreFiles,
		Stats:       res.Stats,
		Files:       make([]model.File, 0, len(p.Files)),
	}
	folders := map[string]*Breakdown{}
	exts := map[string]*Breakdown{}
	for _, f := range p.Files {
		r.Totals.Tokens += f.Tokens
		r.Totals.Lines += f.Lines
		r.Totals.Bytes += f.Size
		r.Files = append(r.Files, *f)
		top := "."
		if i := strings.IndexByte(f.Path, '/'); i >= 0 {
			top = f.Path[:i]
		}
		add(folders, top, f)
		add(exts, f.Ext, f)
	}
	r.Totals.Files = len(p.Files)
	sort.SliceStable(r.Files, func(i, j int) bool { return r.Files[i].Tokens > r.Files[j].Tokens })
	r.Folders = sorted(folders)
	r.Extensions = sorted(exts)
	r.Languages = languages(r)
	return r
}

func add(m map[string]*Breakdown, key string, f *model.File) {
	b := m[key]
	if b == nil {
		b = &Breakdown{Name: key}
		m[key] = b
	}
	b.Tokens += f.Tokens
	b.Lines += f.Lines
	b.Bytes += f.Size
	b.Files++
}

func sorted(m map[string]*Breakdown) []Breakdown {
	out := make([]Breakdown, 0, len(m))
	for _, b := range m {
		out = append(out, *b)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tokens != out[j].Tokens {
			return out[i].Tokens > out[j].Tokens
		}
		return out[i].Name < out[j].Name
	})
	return out
}
