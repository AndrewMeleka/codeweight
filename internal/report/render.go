package report

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"strings"
)

// MarkdownTopFiles is how many of the largest files report.md lists.
const MarkdownTopFiles = 25

// Num formats an integer with thousands separators.
func Num[T ~int | ~int64](n T) string {
	s := fmt.Sprint(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// Bytes formats a byte count as B, KB, MB or GB (base 1024).
func Bytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	v, i := float64(n)/unit, 0
	for v >= unit && i < 2 {
		v /= unit
		i++
	}
	return fmt.Sprintf("%.1f %s", v, []string{"KB", "MB", "GB"}[i])
}

// Pct formats part/total as a percentage with one decimal.
func Pct(part, total int) string {
	if total <= 0 {
		return "0.0%"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(part)/float64(total))
}

func mdEscape(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

// WriteMarkdown renders r as report.md.
func WriteMarkdown(w io.Writer, r *Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# codeweight report: %s\n\n", r.Project)
	fmt.Fprintf(&b, "Generated %s by codeweight %s (tokenizer %s).\n\n",
		r.GeneratedAt.Format("2006-01-02 15:04:05 MST"), r.Version, r.Tokenizer)
	fmt.Fprintf(&b, "**%s tokens** in %s files, %s lines, %s.\n",
		Num(r.Totals.Tokens), Num(r.Totals.Files), Num(r.Totals.Lines), Bytes(r.Totals.Bytes))
	if len(r.IgnoreFiles) > 0 {
		fmt.Fprintf(&b, "\nExcluded by %s and .gitignore.\n", strings.Join(r.IgnoreFiles, ", "))
	}
	breakdown := func(title, col string, rows []Breakdown) {
		fmt.Fprintf(&b, "\n## %s\n\n| %s | Tokens | %% | Files | Lines | Size |\n|---|---:|---:|---:|---:|---:|\n", title, col)
		for _, x := range rows {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", mdEscape(x.Name), Num(x.Tokens),
				Pct(x.Tokens, r.Totals.Tokens), Num(x.Files), Num(x.Lines), Bytes(x.Bytes))
		}
	}
	if len(r.Languages) > 0 {
		b.WriteString("\n## Languages\n\n| Language | Tokens | % | Files | Lines | Size |\n|---|---:|---:|---:|---:|---:|\n")
		for _, l := range barLanguages(r.Languages) {
			fmt.Fprintf(&b, "| %s | %s | %.1f%% | %s | %s | %s |\n", mdEscape(l.Name), Num(l.Tokens), l.Pct,
				Num(l.Files), Num(l.Lines), Bytes(l.Bytes))
		}
	}
	breakdown("By extension", "Extension", r.Extensions)
	breakdown("By folder", "Folder", r.Folders)

	n := min(len(r.Files), MarkdownTopFiles)
	fmt.Fprintf(&b, "\n## Largest files (top %d of %s)\n\n| File | Ext | Tokens | %% | Lines | Size |\n|---|---|---:|---:|---:|---:|\n",
		n, Num(len(r.Files)))
	for _, f := range r.Files[:n] {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", mdEscape(f.Path), mdEscape(f.Ext), Num(f.Tokens),
			Pct(f.Tokens, r.Totals.Tokens), Num(f.Lines), Bytes(f.Size))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

//go:embed report.html
var htmlSource string

var htmlTmpl = template.Must(template.New("report").Funcs(template.FuncMap{
	"num":     Num[int],
	"bytes":   Bytes,
	"pct":     Pct,
	"langbar": barLanguages,
}).Parse(htmlSource))

// pageData is what report.html is executed with.
type pageData struct {
	*Report
	// Data is embedded as JSON for the map and the files table: files as
	// [path, ext, tokens, lines, size, language index] rows to keep the page small.
	Data pageJSON
}

type pageJSON struct {
	Project string `json:"project"`
	// Langs are [name, colour] pairs; a file row's last value indexes them.
	Langs [][2]string `json:"langs"`
	Files [][]any     `json:"files"`
}

// WriteHTML renders r as a single self-contained HTML page: CSS, script and
// data are inlined and nothing is fetched, so it works opened from disk.
func WriteHTML(w io.Writer, r *Report) error {
	d := pageData{Report: r, Data: pageJSON{Project: r.Project, Files: make([][]any, len(r.Files))}}
	idx := map[string]int{}
	for i, f := range r.Files {
		l := languageOf(f.Path, f.Ext)
		j, ok := idx[l.name]
		if !ok {
			j = len(d.Data.Langs)
			idx[l.name] = j
			d.Data.Langs = append(d.Data.Langs, [2]string{l.name, l.color})
		}
		d.Data.Files[i] = []any{f.Path, f.Ext, f.Tokens, f.Lines, f.Size, j}
	}
	return htmlTmpl.Execute(w, d)
}
