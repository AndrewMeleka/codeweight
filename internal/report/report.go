// Package report aggregates analysis results into the JSON report model,
// computes health scores and renders the report in several formats.
package report

import (
	"sort"
	"strings"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/analyze"
	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/version"
)

// SchemaVersion is the version of the JSON report format.
const SchemaVersion = 1

// Report is the full JSON model served at /api/report and written by
// `codeweight report --format json`.
type Report struct {
	SchemaVersion   int             `json:"schemaVersion"`
	Version         string          `json:"version"`
	Project         string          `json:"project"`
	Root            string          `json:"root"`
	GeneratedAt     time.Time       `json:"generatedAt"`
	Tokenizer       string          `json:"tokenizer"`
	Config          model.Config    `json:"config"`
	Totals          Totals          `json:"totals"`
	Scores          Scores          `json:"scores"`
	Findings        []model.Finding `json:"findings"`
	Files           []FileSummary   `json:"files"`
	Folders         []Breakdown     `json:"folders"`
	Extensions      []Breakdown     `json:"extensions"`
	AIIgnoreFiles   []string        `json:"aiIgnoreFiles"`
	SuggestedIgnore string          `json:"suggestedIgnore"`
	Stats           analyze.Stats   `json:"stats"`
	Warnings        []string        `json:"warnings,omitempty"`
}

// Totals are project-wide sums.
type Totals struct {
	Tokens int `json:"tokens"`
	Files  int `json:"files"`
	Lines  int `json:"lines"`
	Bytes  int `json:"bytes"`
	// TokensSaved is the potential saving: the largest saving per file, summed.
	// Project-level findings (no file) are excluded because they summarise
	// file findings (e.g. missing-ai-ignore), except folder findings.
	TokensSaved int `json:"tokensSaved"`
}

// FileSummary is one row of the file table.
type FileSummary struct {
	Path      string `json:"path"`
	Ext       string `json:"ext"`
	Tokens    int    `json:"tokens"`
	Lines     int    `json:"lines"`
	Size      int64  `json:"size"`
	Severity  string `json:"severity,omitempty"` // worst finding severity
	Findings  int    `json:"findings"`
	AIIgnored bool   `json:"aiIgnored,omitempty"`
}

// Breakdown aggregates tokens by folder or extension.
type Breakdown struct {
	Name   string `json:"name"`
	Tokens int    `json:"tokens"`
	Files  int    `json:"files"`
	Lines  int    `json:"lines"`
}

// Build assembles a Report from an analysis result.
func Build(res *analyze.Result, tokenizer string, now time.Time) *Report {
	p := res.Project
	r := &Report{
		SchemaVersion: SchemaVersion,
		Version:       version.Version,
		Project:       p.Name,
		Root:          p.Root,
		GeneratedAt:   now.UTC(),
		Tokenizer:     tokenizer,
		Config:        p.Config,
		Findings:      res.Findings,
		AIIgnoreFiles: p.AIIgnoreFiles,
		Stats:         res.Stats,
	}
	if r.Findings == nil {
		r.Findings = []model.Finding{}
	}
	if r.AIIgnoreFiles == nil {
		r.AIIgnoreFiles = []string{}
	}

	worst := map[string]string{}
	count := map[string]int{}
	savedPerFile := map[string]int{}
	for _, f := range r.Findings {
		if model.SeverityRank(f.Severity) > model.SeverityRank(worst[f.File]) {
			worst[f.File] = f.Severity
		}
		count[f.File]++
		if f.File != "" && f.TokensSaved > savedPerFile[f.File] {
			savedPerFile[f.File] = f.TokensSaved
		}
	}
	for _, n := range savedPerFile {
		r.Totals.TokensSaved += n
	}

	folders := map[string]*Breakdown{}
	exts := map[string]*Breakdown{}
	r.Files = make([]FileSummary, 0, len(p.Files))
	for _, f := range p.Files {
		r.Totals.Tokens += f.Tokens
		r.Totals.Lines += f.Lines
		r.Totals.Bytes += int(f.Size)
		r.Files = append(r.Files, FileSummary{
			Path: f.Path, Ext: f.Ext, Tokens: f.Tokens, Lines: f.Lines, Size: f.Size,
			Severity: worst[f.Path], Findings: count[f.Path],
			AIIgnored: p.AIIgnored != nil && p.AIIgnored(f.Path, false),
		})
		top := "."
		if i := strings.IndexByte(f.Path, '/'); i >= 0 {
			top = f.Path[:i]
		}
		add(folders, top, f)
		add(exts, f.Ext, f)
	}
	r.Totals.Files = len(p.Files)
	r.Folders = sorted(folders)
	r.Extensions = sorted(exts)
	r.Scores = Score(r.Findings, r.Totals.Tokens)
	r.SuggestedIgnore = SuggestIgnore(p, r.Findings)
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

// FindingCounts returns the number of findings per rule.
func (r *Report) FindingCounts() map[string]int {
	out := map[string]int{}
	for _, f := range r.Findings {
		out[f.RuleID]++
	}
	return out
}
