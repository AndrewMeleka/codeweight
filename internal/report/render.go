package report

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"strings"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// Formats supported by Write.
var Formats = []string{"json", "md", "html"}

// Write renders r in the given format.
func Write(w io.Writer, r *Report, format string) error {
	switch format {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	case "md", "markdown":
		return writeMarkdown(w, r)
	case "html":
		return htmlTmpl.Execute(w, r)
	}
	return fmt.Errorf("unknown format %q (want one of %s)", format, strings.Join(Formats, ", "))
}

// Num formats an integer with thousands separators.
func Num(n int) string {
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

func mdEscape(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

func writeMarkdown(w io.Writer, r *Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# codeweight report: %s\n\n", r.Project)
	fmt.Fprintf(&b, "**Health score: %d/100**, %s tokens in %s files (tokenizer %s). Potential saving: %s tokens.\n\n",
		r.Scores.Overall, Num(r.Totals.Tokens), Num(r.Totals.Files), r.Tokenizer, Num(r.Totals.TokensSaved))
	b.WriteString("| Category | Score |\n|---|---|\n")
	for _, c := range model.Categories {
		fmt.Fprintf(&b, "| %s | %d |\n", c, r.Scores.Categories[c])
	}
	b.WriteString("\n## Top fixes\n\n")
	if len(r.Findings) == 0 {
		b.WriteString("No findings. 🎉\n")
	} else {
		b.WriteString("| Severity | Rule | File | Tokens saved | Problem | Fix |\n|---|---|---|---:|---|---|\n")
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", f.Severity, f.RuleID, mdEscape(f.File),
				Num(f.TokensSaved), mdEscape(f.Message), mdEscape(f.Fix))
		}
	}
	b.WriteString("\n## Folders\n\n| Folder | Tokens | Files |\n|---|---:|---:|\n")
	for _, f := range r.Folders {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", mdEscape(f.Name), Num(f.Tokens), Num(f.Files))
	}
	b.WriteString("\n## Extensions\n\n| Extension | Tokens | Files |\n|---|---:|---:|\n")
	for _, f := range r.Extensions {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", mdEscape(f.Name), Num(f.Tokens), Num(f.Files))
	}
	b.WriteString("\n## Suggested .claudeignore\n\n```gitignore\n" + r.SuggestedIgnore + "```\n")
	_, err := io.WriteString(w, b.String())
	return err
}

var htmlTmpl = template.Must(template.New("report").Funcs(template.FuncMap{"num": Num, "cats": func() []string { return model.Categories }}).Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>codeweight: {{.Project}}</title>
<style>
:root{--bg:#f7f2ee;--fg:#0F3040;--muted:#464858;--accent:#A56F63;--soft:#D99B7F;--card:#fff;--line:#e5d9d1}
@media (prefers-color-scheme:dark){:root{--bg:#0b2230;--fg:#f1e6df;--muted:#b9b4c2;--accent:#D99B7F;--soft:#A56F63;--card:#0F3040;--line:#24485a}}
body{margin:0;font:14px/1.5 system-ui,sans-serif;background:var(--bg);color:var(--fg)}
main{max-width:1100px;margin:0 auto;padding:24px}
h1{margin:0 0 4px}h2{margin-top:32px;border-bottom:1px solid var(--line);padding-bottom:4px}
.muted{color:var(--muted)}.cards{display:flex;gap:12px;flex-wrap:wrap;margin-top:16px}
.card{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:12px 16px;min-width:110px}
.card b{display:block;font-size:24px;color:var(--accent)}
table{width:100%;border-collapse:collapse;background:var(--card)}th,td{padding:6px 8px;border-bottom:1px solid var(--line);text-align:left;vertical-align:top}
td.n{text-align:right;font-variant-numeric:tabular-nums}
.sev{font-weight:600;text-transform:uppercase;font-size:11px}.error{color:#c0392b}.warn{color:var(--accent)}.info{color:var(--muted)}
pre{background:var(--card);border:1px solid var(--line);padding:12px;border-radius:8px;overflow:auto}
</style></head><body><main>
<h1>{{.Project}}</h1>
<div class="muted">{{num .Totals.Tokens}} tokens · {{num .Totals.Files}} files · {{.Tokenizer}} · {{.GeneratedAt.Format "2006-01-02 15:04 UTC"}}</div>
<div class="cards"><div class="card">Health<b>{{.Scores.Overall}}</b></div>
{{range cats}}<div class="card">{{.}}<b>{{index $.Scores.Categories .}}</b></div>{{end}}
<div class="card">Saveable<b>{{num .Totals.TokensSaved}}</b></div></div>
<h2>Top fixes</h2>
{{if .Findings}}<table><tr><th>Severity</th><th>Rule</th><th>File</th><th>Tokens saved</th><th>Problem / fix</th></tr>
{{range .Findings}}<tr><td class="sev {{.Severity}}">{{.Severity}}</td><td>{{.RuleID}}</td><td>{{.File}}</td><td class="n">{{num .TokensSaved}}</td><td>{{.Message}}<br><span class="muted">{{.Fix}}</span></td></tr>
{{end}}</table>{{else}}<p>No findings.</p>{{end}}
<h2>Folders</h2><table><tr><th>Folder</th><th>Tokens</th><th>Files</th></tr>
{{range .Folders}}<tr><td>{{.Name}}</td><td class="n">{{num .Tokens}}</td><td class="n">{{num .Files}}</td></tr>{{end}}</table>
<h2>Extensions</h2><table><tr><th>Extension</th><th>Tokens</th><th>Files</th></tr>
{{range .Extensions}}<tr><td>{{.Name}}</td><td class="n">{{num .Tokens}}</td><td class="n">{{num .Files}}</td></tr>{{end}}</table>
<h2>Files</h2><table><tr><th>File</th><th>Tokens</th><th>Lines</th><th>Severity</th></tr>
{{range .Files}}<tr><td>{{.Path}}</td><td class="n">{{num .Tokens}}</td><td class="n">{{num .Lines}}</td><td class="sev {{.Severity}}">{{.Severity}}</td></tr>{{end}}</table>
<h2>Suggested .claudeignore</h2><pre>{{.SuggestedIgnore}}</pre>
</main></body></html>
`))
