package rules

import (
	"fmt"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// LockFile flags dependency lock files that AI tools are not told to ignore.
type LockFile struct{}

// LockFileNames are dependency lock files (matched by base name).
var LockFileNames = map[string]bool{
	"package-lock.json": true, "npm-shrinkwrap.json": true, "yarn.lock": true,
	"pnpm-lock.yaml": true, "bun.lock": true, "go.sum": true, "go.work.sum": true,
	"poetry.lock": true, "Pipfile.lock": true, "uv.lock": true, "pdm.lock": true,
	"Cargo.lock": true, "Gemfile.lock": true, "composer.lock": true, "mix.lock": true,
	"pubspec.lock": true, "Podfile.lock": true, "packages.lock.json": true,
	"flake.lock": true, "gradle.lockfile": true, "Package.resolved": true,
}

func (LockFile) ID() string       { return "lock-file" }
func (LockFile) Category() string { return model.CatNoise }

func (r LockFile) Check(p *model.Project) []model.Finding {
	var out []model.Finding
	for _, f := range p.Files {
		if !LockFileNames[f.Name()] || f.Tokens == 0 {
			continue
		}
		if p.AIIgnored != nil && p.AIIgnored(f.Path, false) {
			continue
		}
		out = append(out, finding(r, f.Path, model.SevWarn,
			fmt.Sprintf("Lock file %s (%d tokens) is not excluded from AI tools.", f.Path, f.Tokens),
			fmt.Sprintf("Add %q to .claudeignore (and .cursorignore / .aiignore).", f.Name()),
			0, f.Tokens))
	}
	return out
}
