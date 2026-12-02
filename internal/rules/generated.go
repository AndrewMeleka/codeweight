package rules

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// GeneratedOrMinified flags generated or minified files, which tools should not read.
type GeneratedOrMinified struct{}

func (GeneratedOrMinified) ID() string       { return "generated-or-minified" }
func (GeneratedOrMinified) Category() string { return model.CatNoise }
func (r GeneratedOrMinified) Check(p *model.Project) []model.Finding {
	return collect(p, r.ID())
}

// Markers must appear on a comment line so code that merely mentions them is not flagged.
var (
	codeGenerated = regexp.MustCompile(`(?m)^\s*(?://|#|/\*|\*|--|<!--|;)\s*Code generated\b.*DO NOT EDIT`)
	atGenerated   = regexp.MustCompile(`(?m)^\s*(?://|#|/\*|\*|--|<!--|;).*@generated\b`)
)

// generatedReason returns why a file looks generated/minified, or "".
func generatedReason(name string, content []byte) string {
	if strings.Contains(strings.ToLower(name), ".min.") {
		return "minified (\".min.\" in file name)"
	}
	head := content
	if len(head) > 4096 {
		head = head[:4096]
	}
	if codeGenerated.Match(head) {
		return "generated (\"Code generated ... DO NOT EDIT\" header)"
	}
	if atGenerated.Match(head) {
		return "generated (\"@generated\" marker)"
	}
	if isMinified(content) {
		return "minified (very long lines)"
	}
	return ""
}

// isMinified: at least 5 KB with an average line length over 300 chars.
func isMinified(content []byte) bool {
	if len(content) < 5000 {
		return false
	}
	lines := bytes.Count(content, []byte{'\n'}) + 1
	return len(content)/lines > 300
}

func (r GeneratedOrMinified) CheckFile(f *model.File, content []byte, _ model.Config) []model.Finding {
	reason := generatedReason(f.Name(), content)
	if reason == "" || f.Tokens == 0 {
		return nil
	}
	return []model.Finding{finding(r, f.Path, model.SevWarn,
		fmt.Sprintf("%s looks %s.", f.Path, reason),
		fmt.Sprintf("Add %q to .claudeignore (and .cursorignore / .aiignore) so AI tools skip it; edit its source instead.", IgnorePattern(f.Path)),
		0, f.Tokens)}
}

// IgnorePattern suggests an ignore-file pattern for a file: "*.min.js" style
// globs for minified files, the root-anchored path otherwise.
func IgnorePattern(rel string) string {
	base := rel[strings.LastIndex(rel, "/")+1:]
	if i := strings.Index(strings.ToLower(base), ".min."); i >= 0 {
		return "*" + base[i:]
	}
	return "/" + rel
}
