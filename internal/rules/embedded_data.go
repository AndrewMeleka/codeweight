package rules

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// EmbeddedData flags data embedded in source code: very long lines, base64
// blobs, inline SVG and large JSON/array literals.
type EmbeddedData struct{}

func (EmbeddedData) ID() string       { return "embedded-data" }
func (EmbeddedData) Category() string { return model.CatNoise }
func (r EmbeddedData) Check(p *model.Project) []model.Finding {
	return collect(p, r.ID())
}

// sourceExts are the files where embedded data is unexpected. Data files
// (.json, .csv, .svg, .md…) are data by nature and are not checked.
var sourceExts = map[string]bool{
	".go": true, ".js": true, ".jsx": true, ".ts": true, ".tsx": true, ".mjs": true, ".cjs": true,
	".py": true, ".rb": true, ".java": true, ".kt": true, ".swift": true, ".c": true, ".h": true,
	".cc": true, ".cpp": true, ".hpp": true, ".cs": true, ".php": true, ".rs": true, ".scala": true,
	".vue": true, ".svelte": true, ".html": true, ".css": true, ".scss": true, ".lua": true,
	".dart": true, ".ex": true, ".exs": true, ".sh": true,
}

var (
	base64Blob = regexp.MustCompile(`[A-Za-z0-9+/]{200,}={0,2}`)
	// A line that is only literal data: strings, numbers, brackets, commas, colons.
	literalLine = regexp.MustCompile(`^\s*(?:["'\-\d\[\]{}]|true|false|null)[^;=()]*[,:\[{]?\s*$`)
)

const (
	minBlobBytes    = 1000 // inline SVG / base64 smaller than this is fine
	minLiteralLines = 50   // consecutive literal-only lines that make a "big literal"
)

// base64Bytes returns the total length of base64-looking runs in line. A run
// must mix upper case, lower case and digits, so "xxxx…" or long identifiers
// do not count.
func base64Bytes(line []byte) int {
	n := 0
	for _, m := range base64Blob.FindAll(line, -1) {
		if bytes.ContainsAny(m, "0123456789") &&
			bytes.ContainsAny(m, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") &&
			bytes.ContainsAny(m, "abcdefghijklmnopqrstuvwxyz") {
			n += len(m)
		}
	}
	return n
}

type hit struct {
	kind  string
	line  int // first occurrence, 1-based
	bytes int
	count int
}

func (r EmbeddedData) CheckFile(f *model.File, content []byte, cfg model.Config) []model.Finding {
	if !sourceExts[path.Ext(f.Path)] || generatedReason(f.Name(), content) != "" {
		return nil // minified/generated files are reported by generated-or-minified
	}
	hits := map[string]*hit{}
	add := func(kind string, line, n int) {
		h := hits[kind]
		if h == nil {
			h = &hit{kind: kind, line: line}
			hits[kind] = h
		}
		h.bytes += n
		h.count++
	}

	var (
		inSVG, svgDynamic      bool
		svgStart, svgBytes     int
		litStart, litN, litLen int
	)
	flushLiteral := func() {
		if litN >= minLiteralLines {
			add("literal", litStart, litLen)
		}
		litN, litLen = 0, 0
	}
	for i, line := range bytes.Split(content, []byte{'\n'}) {
		ln := i + 1
		if n := base64Bytes(line); n >= minBlobBytes || (n > 0 && len(line) > cfg.LongLineChars) {
			add("base64", ln, n)
		} else if cfg.LongLineChars > 0 && len(line) > cfg.LongLineChars {
			add("long-line", ln, len(line))
		}

		lower := bytes.ToLower(line)
		if !inSVG && bytes.Contains(lower, []byte("<svg")) {
			inSVG, svgDynamic, svgStart, svgBytes = true, false, ln, 0
		}
		if inSVG {
			svgBytes += len(line) + 1
			// JSX/template expressions mean the SVG is UI code, not pasted data.
			svgDynamic = svgDynamic || bytes.ContainsAny(line, "{}")
			if bytes.Contains(lower, []byte("</svg>")) {
				inSVG = false
				if svgBytes >= minBlobBytes && !svgDynamic {
					add("svg", svgStart, svgBytes)
				}
			}
		}

		if len(bytes.TrimSpace(line)) > 0 && literalLine.Match(line) {
			if litN == 0 {
				litStart = ln
			}
			litN++
			litLen += len(line) + 1
		} else {
			flushLiteral()
		}
	}
	flushLiteral()

	var out []model.Finding
	for _, kind := range []string{"base64", "svg", "literal", "long-line"} {
		h := hits[kind]
		if h == nil {
			continue
		}
		tokens := (h.bytes + 3) / 4 // chars/4 estimate for the embedded part
		if tokens > f.Tokens {
			tokens = f.Tokens
		}
		sev := model.SevWarn
		if kind == "long-line" {
			sev = model.SevInfo
		}
		out = append(out, finding(r, f.Path, sev, describe(h, f.Path), fixFor(h.kind, f.Path), h.line, tokens))
	}
	return out
}

func describe(h *hit, file string) string {
	switch h.kind {
	case "base64":
		return fmt.Sprintf("%s embeds %d base64 blob(s) (%s) starting at line %d.", file, h.count, kb(h.bytes), h.line)
	case "svg":
		return fmt.Sprintf("%s contains %d inline SVG(s) (%s) starting at line %d.", file, h.count, kb(h.bytes), h.line)
	case "literal":
		return fmt.Sprintf("%s contains a large data literal (%s) starting at line %d.", file, kb(h.bytes), h.line)
	default:
		return fmt.Sprintf("%s has %d line(s) longer than the limit, first at line %d.", file, h.count, h.line)
	}
}

func fixFor(kind, file string) string {
	switch kind {
	case "base64":
		return "Move the encoded data to a separate asset file, load it at runtime, and add that file to .claudeignore."
	case "svg":
		return "Move the SVG markup into .svg files under an assets folder and import them; ignore that folder for AI tools."
	case "literal":
		return "Move the data into a .json/.csv file loaded at runtime, and add it to .claudeignore."
	default:
		return fmt.Sprintf("Break up or extract the long lines in %s (data belongs in separate files).", file)
	}
}

func kb(n int) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1024), ".0") + " KB"
}
