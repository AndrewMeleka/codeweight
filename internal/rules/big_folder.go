package rules

import (
	"fmt"
	"sort"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// BigFolder flags directories with too many direct files.
type BigFolder struct{}

func (BigFolder) ID() string       { return "big-folder" }
func (BigFolder) Category() string { return model.CatStructure }

// Check counts direct files per directory. Tokens saved estimates the cost of
// listing the directory (path length / 4 per entry), which is what a tool pays
// every time it explores the folder.
func (r BigFolder) Check(p *model.Project) []model.Finding {
	limit := p.Config.BigFolderFiles
	if limit <= 0 {
		return nil
	}
	count := map[string]int{}
	listing := map[string]int{}
	for _, f := range p.Files {
		count[f.Dir()]++
		listing[f.Dir()] += (len(f.Path) + 4) / 4
	}
	dirs := make([]string, 0, len(count))
	for d, n := range count {
		if n > limit {
			dirs = append(dirs, d)
		}
	}
	sort.Strings(dirs)
	out := make([]model.Finding, 0, len(dirs))
	for _, d := range dirs {
		sev := model.SevWarn
		if count[d] > 5*limit {
			sev = model.SevError
		}
		out = append(out, finding(r, d, sev,
			fmt.Sprintf("Folder %s has %d files directly inside it (limit %d).", d, count[d], limit),
			fmt.Sprintf("Group the files in %s into subfolders by feature or type so tools can explore a smaller part.", d),
			0, listing[d]))
	}
	return out
}
