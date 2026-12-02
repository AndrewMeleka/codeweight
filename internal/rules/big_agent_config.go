package rules

import (
	"fmt"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// BigAgentConfig flags AI agent instruction files over the token limit. These
// files are loaded into every session, so each extra token is paid repeatedly.
type BigAgentConfig struct{}

// AgentConfigNames are agent instruction files (matched by base name).
var AgentConfigNames = map[string]bool{
	"CLAUDE.md": true, "CLAUDE.local.md": true, "AGENTS.md": true, "GEMINI.md": true,
	".cursorrules": true, ".windsurfrules": true, "copilot-instructions.md": true,
}

func (BigAgentConfig) ID() string       { return "big-agent-config" }
func (BigAgentConfig) Category() string { return model.CatConfig }
func (r BigAgentConfig) Check(p *model.Project) []model.Finding {
	return collect(p, r.ID())
}

func (r BigAgentConfig) CheckFile(f *model.File, _ []byte, cfg model.Config) []model.Finding {
	limit := cfg.AgentConfigTokens
	if !AgentConfigNames[f.Name()] || limit <= 0 || f.Tokens <= limit {
		return nil
	}
	sev := model.SevWarn
	if f.Tokens > 2*limit {
		sev = model.SevError
	}
	return []model.Finding{finding(r, f.Path, sev,
		fmt.Sprintf("%s has %d tokens (limit %d) and is loaded into every AI session.", f.Path, f.Tokens, limit),
		fmt.Sprintf("Trim %s to the essential rules; move long reference material into separate docs the agent opens only when needed.", f.Path),
		0, f.Tokens-limit)}
}
