package report

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/rules"
)

// heavyDirs are commonly heavy folders, suggested when present at the root.
var heavyDirs = []string{"node_modules", "vendor", "dist", "build", "out", "coverage", ".venv", "venv", "__pycache__", ".next", "target"}

// SuggestIgnore builds a suggested .claudeignore for the project.
func SuggestIgnore(p *model.Project, findings []model.Finding) string {
	var lock, gen, data []string
	seen := map[string]bool{}
	addUnique := func(list *[]string, s string) {
		if !seen[s] {
			seen[s] = true
			*list = append(*list, s)
		}
	}
	for _, f := range findings {
		switch f.RuleID {
		case "lock-file":
			addUnique(&lock, filepath.Base(f.File))
		case "generated-or-minified":
			addUnique(&gen, rules.IgnorePattern(f.File))
		case "embedded-data":
			addUnique(&data, "/"+f.File)
		}
	}
	var dirs []string
	for _, d := range heavyDirs {
		if st, err := os.Stat(filepath.Join(p.Root, d)); err == nil && st.IsDir() {
			dirs = append(dirs, d+"/")
		}
	}

	var b strings.Builder
	b.WriteString("# Suggested by codeweight. Review before committing.\n")
	b.WriteString("# Copy to .cursorignore / .aiignore for other AI tools.\n")
	section := func(title string, items []string, commented bool) {
		if len(items) == 0 {
			return
		}
		sort.Strings(items)
		b.WriteString("\n# " + title + "\n")
		for _, it := range items {
			if commented {
				b.WriteString("# ")
			}
			b.WriteString(it + "\n")
		}
	}
	section("Dependency and build folders", dirs, false)
	section("Lock files", lock, false)
	section("Generated / minified files", gen, false)
	section("Source files with embedded data. Better: move the data out, then uncomment if needed", data, true)
	if len(dirs)+len(lock)+len(gen)+len(data) == 0 {
		b.WriteString("\n# Nothing noisy found. Add patterns here as needed.\n")
	}
	return b.String()
}
