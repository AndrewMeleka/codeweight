package rules

import (
	"fmt"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// LargeFile flags files whose token count reaches the configured threshold.
type LargeFile struct{}

func (LargeFile) ID() string       { return "large-file" }
func (LargeFile) Category() string { return model.CatSize }
func (r LargeFile) Check(p *model.Project) []model.Finding {
	return collect(p, r.ID())
}

// CheckFile flags f when f.Tokens >= threshold; 3x the threshold is an error.
// Tokens saved is the excess over the threshold: what an agent that only needs
// part of the file stops reading once it is split.
//
// Lock files, generated/minified files and agent configs are left to their
// own rules: splitting them is not the fix.
func (r LargeFile) CheckFile(f *model.File, content []byte, cfg model.Config) []model.Finding {
	limit := cfg.LargeFileTokens
	if limit <= 0 || f.Tokens < limit {
		return nil
	}
	if LockFileNames[f.Name()] || AgentConfigNames[f.Name()] || generatedReason(f.Name(), content) != "" {
		return nil
	}
	sev := model.SevWarn
	if f.Tokens >= 3*limit {
		sev = model.SevError
	}
	return []model.Finding{finding(r, f.Path, sev,
		fmt.Sprintf("%s has %d tokens (threshold %d).", f.Path, f.Tokens, limit),
		fmt.Sprintf("Split %s into smaller, focused files of under %d tokens each, so tools can read only the part they need.", f.Path, limit),
		0, f.Tokens-limit)}
}
