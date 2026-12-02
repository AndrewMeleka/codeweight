// Package rules contains every codeweight rule. Each rule lives in its own file.
//
// A rule is either a FileRule, which looks at one file's content and whose
// results are cached per file, or a project-wide rule, which only implements
// Rule and re-runs on every scan using the (possibly cached) per-file data.
package rules

import "github.com/AndrewMeleka/codeweight/internal/model"

// Rule is implemented by every rule.
type Rule interface {
	ID() string
	Category() string // size | noise | duplication | structure | config
	// Check returns the rule's findings for the whole project. For FileRules it
	// collects the per-file findings already stored on p.Files.
	Check(p *model.Project) []model.Finding
}

// FileRule is a rule that can be evaluated one file at a time.
type FileRule interface {
	Rule
	CheckFile(f *model.File, content []byte, cfg model.Config) []model.Finding
}

// All returns every rule in execution order. Project rules that read earlier
// findings (missing-ai-ignore) come last.
func All() []Rule {
	return []Rule{
		LargeFile{},
		GeneratedOrMinified{},
		EmbeddedData{},
		BigAgentConfig{},
		LockFile{},
		BigFolder{},
		MissingAIIgnore{},
	}
}

// IDs returns the IDs of the given rules (used in the cache config hash).
func IDs(rs []Rule) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.ID()
	}
	return out
}

// Enabled filters rules by config.
func Enabled(rs []Rule, cfg model.Config) []Rule {
	var out []Rule
	for _, r := range rs {
		if cfg.Enabled(r.ID()) {
			out = append(out, r)
		}
	}
	return out
}

// collect gathers stored per-file findings for one rule (FileRule.Check helper).
func collect(p *model.Project, id string) []model.Finding {
	var out []model.Finding
	for _, f := range p.Files {
		for _, fd := range f.Findings {
			if fd.RuleID == id {
				out = append(out, fd)
			}
		}
	}
	return out
}

func finding(r Rule, file, sev, msg, fix string, line, saved int) model.Finding {
	return model.Finding{
		RuleID: r.ID(), Category: r.Category(), File: file, Severity: sev,
		Message: msg, Fix: fix, Line: line, TokensSaved: saved,
	}
}
