package rules

import (
	"fmt"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// MissingAIIgnore flags projects with noise (lock files, generated code, …)
// and no AI ignore file at all. It must run after the noise rules.
type MissingAIIgnore struct{}

func (MissingAIIgnore) ID() string       { return "missing-ai-ignore" }
func (MissingAIIgnore) Category() string { return model.CatConfig }

func (r MissingAIIgnore) Check(p *model.Project) []model.Finding {
	if len(p.AIIgnoreFiles) > 0 {
		return nil
	}
	perFile := map[string]int{} // max saving per file, so overlapping findings are not double counted
	for _, fd := range p.Findings {
		if fd.Category == model.CatNoise && fd.TokensSaved > perFile[fd.File] {
			perFile[fd.File] = fd.TokensSaved
		}
	}
	if len(perFile) == 0 {
		return nil
	}
	total := 0
	for _, n := range perFile {
		total += n
	}
	return []model.Finding{finding(r, "", model.SevWarn,
		fmt.Sprintf("No .claudeignore, .cursorignore or .aiignore, but %d noisy file(s) were found.", len(perFile)),
		"Run `codeweight ignore > .claudeignore` and review the result (copy it to .cursorignore / .aiignore for other tools).",
		0, total)}
}
