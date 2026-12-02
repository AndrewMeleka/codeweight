// Package model holds the core data types shared by the scanner, rules, cache and report.
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path"
	"sort"
)

// Severities, from least to most severe.
const (
	SevInfo  = "info"
	SevWarn  = "warn"
	SevError = "error"
)

// Categories a rule can belong to.
const (
	CatSize        = "size"
	CatNoise       = "noise"
	CatDuplication = "duplication"
	CatStructure   = "structure"
	CatConfig      = "config"
)

// Categories lists every category in display order.
var Categories = []string{CatSize, CatNoise, CatDuplication, CatStructure, CatConfig}

// SeverityRank orders severities; unknown severities rank 0.
func SeverityRank(s string) int {
	switch s {
	case SevInfo:
		return 1
	case SevWarn:
		return 2
	case SevError:
		return 3
	}
	return 0
}

// Finding is one problem detected by a rule.
type Finding struct {
	RuleID      string `json:"ruleId"`
	Category    string `json:"category"`
	File        string `json:"file,omitempty"`
	Message     string `json:"message"`
	Fix         string `json:"fix"`
	Severity    string `json:"severity"`
	Line        int    `json:"line,omitempty"`
	TokensSaved int    `json:"tokensSaved"`
}

// File is one scanned file. Path is relative to the project root, slash-separated.
type File struct {
	Path     string    `json:"path"`
	Ext      string    `json:"ext"`
	Size     int64     `json:"size"`
	ModTime  int64     `json:"mtime"` // unix nanoseconds
	SHA256   string    `json:"sha256,omitempty"`
	Tokens   int       `json:"tokens"`
	Lines    int       `json:"lines"`
	Binary   bool      `json:"binary,omitempty"`
	Findings []Finding `json:"findings,omitempty"` // per-file rule results
}

// Dir returns the slash-separated parent directory ("." for root files).
func (f *File) Dir() string { return path.Dir(f.Path) }

// Name returns the base file name.
func (f *File) Name() string { return path.Base(f.Path) }

// Config is the effective rule configuration. Its hash is part of the cache key.
type Config struct {
	LargeFileTokens   int      `json:"largeFileTokens"`
	BigFolderFiles    int      `json:"bigFolderFiles"`
	AgentConfigTokens int      `json:"agentConfigTokens"`
	LongLineChars     int      `json:"longLineChars"`
	DisabledRules     []string `json:"disabledRules,omitempty"`
}

// DefaultConfig returns the v0.1 defaults.
func DefaultConfig() Config {
	return Config{
		LargeFileTokens:   8000,
		BigFolderFiles:    100,
		AgentConfigTokens: 2000,
		LongLineChars:     500,
	}
}

// Enabled reports whether a rule is enabled.
func (c Config) Enabled(ruleID string) bool {
	for _, d := range c.DisabledRules {
		if d == ruleID {
			return false
		}
	}
	return true
}

// Hash returns a stable hash of the config (with extra salt, e.g. the rule list).
func (c Config) Hash(salt ...string) string {
	cp := c
	cp.DisabledRules = append([]string(nil), c.DisabledRules...)
	sort.Strings(cp.DisabledRules)
	b, _ := json.Marshal(struct {
		Config
		Salt []string `json:"salt"`
	}{cp, salt})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Project is everything known about a scanned project.
type Project struct {
	Root   string  // absolute path
	Name   string  // base name of Root
	Files  []*File // text files only, sorted by Path
	Config Config
	// AIIgnoreFiles lists AI ignore files found at the root (e.g. ".claudeignore").
	AIIgnoreFiles []string
	// AIIgnored reports whether a relative path is excluded by an AI ignore file.
	AIIgnored func(rel string, isDir bool) bool
	// Findings accumulates results; project rules may read earlier findings.
	Findings []Finding
}

// TotalTokens sums tokens over all files.
func (p *Project) TotalTokens() int {
	n := 0
	for _, f := range p.Files {
		n += f.Tokens
	}
	return n
}

// FileByPath returns the file with the given relative path, or nil.
func (p *Project) FileByPath(rel string) *File {
	i := sort.Search(len(p.Files), func(i int) bool { return p.Files[i].Path >= rel })
	if i < len(p.Files) && p.Files[i].Path == rel {
		return p.Files[i]
	}
	return nil
}
