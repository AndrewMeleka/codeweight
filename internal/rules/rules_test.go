package rules_test

import (
	"path/filepath"
	"sort"
	"testing"

	"github.com/AndrewMeleka/codeweight/internal/analyze"
	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/rules"
	"github.com/AndrewMeleka/codeweight/internal/token"
)

// testConfig uses small thresholds so testdata projects stay small.
func testConfig() model.Config {
	cfg := model.DefaultConfig()
	cfg.LargeFileTokens = 1000
	cfg.BigFolderFiles = 5
	return cfg
}

func run(t *testing.T, project string, cfg model.Config) []model.Finding {
	t.Helper()
	c, err := token.Default()
	if err != nil {
		t.Fatal(err)
	}
	res, err := analyze.Run(filepath.Join("..", "..", "testdata", project), analyze.Options{Config: cfg, Counter: c})
	if err != nil {
		t.Fatal(err)
	}
	return res.Findings
}

type key struct{ rule, file, sev string }

func keys(fs []model.Finding, rule string) []key {
	var out []key
	for _, f := range fs {
		if f.RuleID == rule {
			out = append(out, key{f.RuleID, f.File, f.Severity})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].file != out[j].file {
			return out[i].file < out[j].file
		}
		return out[i].sev < out[j].sev
	})
	return out
}

func TestRules(t *testing.T) {
	tests := []struct {
		rule    string
		project string
		want    []key
	}{
		{"large-file", "heavy", []key{
			{"large-file", "src/big.go", "error"},
			{"large-file", "src/data.ts", "error"},
		}},
		{"large-file", "clean", nil},
		{"lock-file", "heavy", []key{
			{"lock-file", "package-lock.json", "warn"},
			{"lock-file", "yarn.lock", "warn"},
		}},
		{"lock-file", "ignored", nil},
		{"generated-or-minified", "heavy", []key{
			{"generated-or-minified", "assets/app.min.js", "warn"},
			{"generated-or-minified", "gen/api.pb.go", "warn"},
			{"generated-or-minified", "gen/schema.ts", "warn"},
		}},
		{"generated-or-minified", "ignored", nil},
		{"generated-or-minified", "clean", nil},
		{"embedded-data", "heavy", []key{
			{"embedded-data", "src/data.ts", "info"},
			{"embedded-data", "src/data.ts", "warn"},
			{"embedded-data", "src/data.ts", "warn"},
			{"embedded-data", "src/data.ts", "warn"},
		}},
		{"embedded-data", "clean", nil},
		{"big-folder", "heavy", []key{{"big-folder", "many", "warn"}}},
		{"big-folder", "clean", nil},
		{"missing-ai-ignore", "heavy", []key{{"missing-ai-ignore", "", "warn"}}},
		{"missing-ai-ignore", "ignored", nil},
		{"missing-ai-ignore", "clean", nil},
		{"big-agent-config", "heavy", []key{{"big-agent-config", "CLAUDE.md", "warn"}}},
		{"big-agent-config", "clean", nil},
	}
	cache := map[string][]model.Finding{}
	for _, tt := range tests {
		t.Run(tt.rule+"/"+tt.project, func(t *testing.T) {
			fs, ok := cache[tt.project]
			if !ok {
				fs = run(t, tt.project, testConfig())
				cache[tt.project] = fs
			}
			got := keys(fs, tt.rule)
			if len(got) != len(tt.want) {
				t.Fatalf("got %v\nwant %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("finding %d: got %v want %v", i, got[i], tt.want[i])
				}
			}
			for _, f := range fs {
				if f.RuleID == tt.rule && (f.Message == "" || f.Fix == "" || f.TokensSaved <= 0 || f.Category == "") {
					t.Errorf("incomplete finding: %+v", f)
				}
			}
		})
	}
}

func TestDisabledRule(t *testing.T) {
	cfg := testConfig()
	cfg.DisabledRules = []string{"lock-file"}
	if got := keys(run(t, "heavy", cfg), "lock-file"); len(got) != 0 {
		t.Fatalf("disabled rule produced %v", got)
	}
}

func TestThresholds(t *testing.T) {
	cfg := testConfig()
	cfg.LargeFileTokens = 0 // disabled
	cfg.BigFolderFiles = 100
	fs := run(t, "heavy", cfg)
	if n := len(keys(fs, "large-file")) + len(keys(fs, "big-folder")); n != 0 {
		t.Fatalf("expected no size/folder findings, got %d", n)
	}
}

func TestIgnorePattern(t *testing.T) {
	tests := map[string]string{
		"a/b/app.min.js":  "*.min.js",
		"x.MIN.css":       "*.MIN.css",
		"gen/api.pb.go":   "/gen/api.pb.go",
		"package-lock.js": "/package-lock.js",
	}
	for in, want := range tests {
		if got := rules.IgnorePattern(in); got != want {
			t.Errorf("IgnorePattern(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRuleMetadata(t *testing.T) {
	seen := map[string]bool{}
	valid := map[string]bool{}
	for _, c := range model.Categories {
		valid[c] = true
	}
	for _, r := range rules.All() {
		if seen[r.ID()] {
			t.Errorf("duplicate rule id %s", r.ID())
		}
		seen[r.ID()] = true
		if !valid[r.Category()] {
			t.Errorf("%s: bad category %q", r.ID(), r.Category())
		}
	}
	if len(seen) != 7 {
		t.Errorf("expected 7 rules, got %d", len(seen))
	}
}
