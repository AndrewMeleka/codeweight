package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/AndrewMeleka/codeweight/internal/analyze"
	"github.com/AndrewMeleka/codeweight/internal/model"
	"github.com/AndrewMeleka/codeweight/internal/token"
)

func TestScore(t *testing.T) {
	f := func(cat, sev, rule string, saved int) model.Finding {
		return model.Finding{Category: cat, Severity: sev, RuleID: rule, TokensSaved: saved}
	}
	tests := []struct {
		name      string
		findings  []model.Finding
		total     int
		overall   int
		catChecks map[string]int
	}{
		{"no findings", nil, 1000, 100, map[string]int{model.CatSize: 100}},
		{"empty project", nil, 0, 100, nil},
		// noise: 1*100*300/1000 + 1 = 31 → 69; overall = 100 - 0.30*31 = 90.7
		{"one warn", []model.Finding{f(model.CatNoise, model.SevWarn, "lock-file", 300)}, 1000, 91,
			map[string]int{model.CatNoise: 69}},
		// size: 2*100*1 + 3 → clamped 0; overall = 100 - 30 = 70
		{"saturated", []model.Finding{f(model.CatSize, model.SevError, "large-file", 5000)}, 1000, 70,
			map[string]int{model.CatSize: 0}},
		// 100 info findings with 0 saved: floor 0.5*100 = 50 capped at 15
		{"floor cap", repeat(f(model.CatStructure, model.SevInfo, "big-folder", 0), 100), 1000, 98,
			map[string]int{model.CatStructure: 85}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Score(tt.findings, tt.total)
			if s.Overall != tt.overall {
				t.Errorf("overall = %d, want %d", s.Overall, tt.overall)
			}
			for c, want := range tt.catChecks {
				if s.Categories[c] != want {
					t.Errorf("%s = %d, want %d", c, s.Categories[c], want)
				}
			}
			if len(s.Categories) != len(model.Categories) {
				t.Errorf("categories = %v", s.Categories)
			}
		})
	}
}

func repeat(f model.Finding, n int) []model.Finding {
	out := make([]model.Finding, n)
	for i := range out {
		out[i] = f
	}
	return out
}

func build(t *testing.T, project string) *Report {
	t.Helper()
	cfg := model.DefaultConfig()
	cfg.LargeFileTokens = 1000
	res, err := analyze.Run("../../testdata/"+project, analyze.Options{Config: cfg, Counter: token.Estimate{}})
	if err != nil {
		t.Fatal(err)
	}
	return Build(res, "estimate", time.Unix(0, 0))
}

func TestBuildAndFormats(t *testing.T) {
	r := build(t, "heavy")
	if r.Totals.Files == 0 || r.Totals.Tokens == 0 || len(r.Folders) == 0 || len(r.Extensions) == 0 {
		t.Fatalf("empty totals %+v", r.Totals)
	}
	if r.Totals.TokensSaved > r.Totals.Tokens {
		t.Errorf("saving %d exceeds total %d", r.Totals.TokensSaved, r.Totals.Tokens)
	}
	for _, format := range Formats {
		var buf bytes.Buffer
		if err := Write(&buf, r, format); err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		if !strings.Contains(buf.String(), "package-lock.json") {
			t.Errorf("%s output lacks findings", format)
		}
	}
	var buf bytes.Buffer
	_ = Write(&buf, r, "json")
	var back Report
	if err := json.Unmarshal(buf.Bytes(), &back); err != nil {
		t.Fatal(err)
	}
	if back.Scores.Overall != r.Scores.Overall {
		t.Error("json round trip changed score")
	}
	if err := Write(&buf, r, "xml"); err == nil {
		t.Error("expected error for unknown format")
	}
}

func TestSuggestIgnore(t *testing.T) {
	ig := build(t, "heavy").SuggestedIgnore
	for _, want := range []string{"\npackage-lock.json\n", "\nyarn.lock\n", "\n*.min.js\n", "\n/gen/api.pb.go\n", "\n# /src/data.ts\n"} {
		if !strings.Contains(ig, want) {
			t.Errorf("suggested ignore lacks %q:\n%s", want, ig)
		}
	}
	if clean := build(t, "clean").SuggestedIgnore; !strings.Contains(clean, "Nothing noisy") {
		t.Errorf("clean project ignore:\n%s", clean)
	}
}

func TestNum(t *testing.T) {
	for in, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -1500: "-1,500"} {
		if got := Num(in); got != want {
			t.Errorf("Num(%d) = %q, want %q", in, got, want)
		}
	}
}
