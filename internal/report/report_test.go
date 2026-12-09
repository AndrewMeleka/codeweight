package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/analyze"
	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/token"
)

func build(t *testing.T, project string) *Report {
	t.Helper()
	res, err := analyze.Run("../../testdata/"+project, analyze.Options{Counter: token.Estimate{}})
	if err != nil {
		t.Fatal(err)
	}
	return Build(res, "estimate", time.Unix(0, 0))
}

func TestBuild(t *testing.T) {
	r := build(t, "heavy")
	if r.Totals.Files == 0 || r.Totals.Tokens == 0 || len(r.Folders) == 0 || len(r.Extensions) == 0 {
		t.Fatalf("empty report %+v", r.Totals)
	}
	var tokens, files, lines int
	var size int64
	for _, e := range r.Extensions {
		tokens, files, lines, size = tokens+e.Tokens, files+e.Files, lines+e.Lines, size+e.Bytes
	}
	if tokens != r.Totals.Tokens || files != r.Totals.Files || lines != r.Totals.Lines || size != r.Totals.Bytes {
		t.Errorf("extension sums %d/%d/%d/%d != totals %+v", tokens, files, lines, size, r.Totals)
	}
	for i := 1; i < len(r.Files); i++ {
		if r.Files[i].Tokens > r.Files[i-1].Tokens {
			t.Fatal("files not sorted by tokens")
		}
	}
}

func TestIgnoredFilesNotCounted(t *testing.T) {
	r := build(t, "ignored")
	for _, f := range r.Files {
		if f.Path == "package-lock.json" || strings.HasSuffix(f.Path, ".min.js") || strings.HasPrefix(f.Path, "gen/") {
			t.Errorf("ignored file %s was counted", f.Path)
		}
	}
	if r.Totals.Files != 2 { // .claudeignore and main.go
		t.Errorf("files = %d", r.Totals.Files)
	}
}

func TestMarkdown(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteMarkdown(&buf, build(t, "heavy")); err != nil {
		t.Fatal(err)
	}
	md := buf.String()
	for _, want := range []string{"# codeweight report: heavy", "## By extension", "## By folder", "## Languages", "## Largest files", "| package-lock.json |"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q", want)
		}
	}
}

func TestHTMLSelfContained(t *testing.T) {
	r := build(t, "heavy")
	evil := `x</script><script>alert(1)</script>.go`
	r.Files = append(r.Files, model.File{Path: evil, Ext: ".go", Tokens: 1})
	var buf bytes.Buffer
	if err := WriteHTML(&buf, r); err != nil {
		t.Fatal(err)
	}
	h := buf.String()
	for _, bad := range []string{"src=", "href=", "fetch(", "<script>alert", "ZgotmplZ"} {
		if strings.Contains(h, bad) {
			t.Errorf("html contains %q", bad)
		}
	}
	for _, want := range []string{`<script type="application/json" id="data">`, "package-lock.json", "Token map", `id="metric"`, `class="lbar"`, "#00ADD8"} {
		if !strings.Contains(h, want) {
			t.Errorf("html lacks %q", want)
		}
	}
}

func TestFormatters(t *testing.T) {
	for in, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -1500: "-1,500"} {
		if got := Num(in); got != want {
			t.Errorf("Num(%d) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[int64]string{0: "0 B", 1023: "1023 B", 1536: "1.5 KB", 5 << 20: "5.0 MB"} {
		if got := Bytes(in); got != want {
			t.Errorf("Bytes(%d) = %q, want %q", in, got, want)
		}
	}
	if Pct(1, 4) != "25.0%" || Pct(1, 0) != "0.0%" {
		t.Error("Pct")
	}
}

func TestLanguages(t *testing.T) {
	r := build(t, "heavy")
	var tokens int
	byName := map[string]Language{}
	for _, l := range r.Languages {
		tokens += l.Tokens
		byName[l.Name] = l
	}
	if tokens != r.Totals.Tokens {
		t.Errorf("language tokens %d != total %d", tokens, r.Totals.Tokens)
	}
	if byName["Go"].Files != 3 || byName["Go"].Color != "#00ADD8" {
		t.Errorf("Go = %+v", byName["Go"])
	}
	if byName["Lockfile"].Files != 2 { // package-lock.json and yarn.lock
		t.Errorf("Lockfile = %+v", byName["Lockfile"])
	}
	many := make([]Language, 12)
	for i := range many {
		many[i] = Language{Name: string(rune('a' + i)), Tokens: 1, Pct: 1}
	}
	if b := barLanguages(many); len(b) != 9 || b[8].Name != "Other" || b[8].Tokens != 4 {
		t.Errorf("barLanguages = %+v", b)
	}
}
