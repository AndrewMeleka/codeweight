package report

import (
	"math"

	"github.com/AndrewMeleka/codeweight/internal/model"
)

// Scores holds the overall and per-category health scores (0–100).
type Scores struct {
	Overall    int            `json:"overall"`
	Categories map[string]int `json:"categories"`
}

// Score weights. See Score for the formula; keep README.md in sync.
var (
	severityWeight = map[string]float64{model.SevInfo: 0.25, model.SevWarn: 1, model.SevError: 2}
	severityFloor  = map[string]float64{model.SevInfo: 0.5, model.SevWarn: 1, model.SevError: 3}
	// categoryWeight is used for the overall score. Duplication has no rules
	// yet, so it has weight 0 until it does.
	categoryWeight = map[string]float64{
		model.CatSize: 0.30, model.CatNoise: 0.30, model.CatStructure: 0.15,
		model.CatConfig: 0.25, model.CatDuplication: 0,
	}
)

// maxFloorPerRule caps the fixed per-finding penalty a single rule can add, so
// hundreds of tiny findings cannot zero a score on their own.
const maxFloorPerRule = 15.0

// Score computes health scores.
//
// For every finding:
//
//	penalty = severityWeight × 100 × min(tokensSaved, total) / total  +  severityFloor
//
// where total is the project's total tokens. Floors are capped at 15 per rule.
// Each category starts at 100 and loses the sum of its findings' penalties
// (clamped to 0..100). The overall score is the weighted mean of the category
// scores: size 30%, noise 30%, config 25%, structure 15%, duplication 0%.
func Score(findings []model.Finding, totalTokens int) Scores {
	share := map[string]float64{}
	floors := map[string]float64{} // per rule
	floorCat := map[string]string{}
	for _, f := range findings {
		if totalTokens > 0 {
			saved := math.Min(float64(f.TokensSaved), float64(totalTokens))
			share[f.Category] += severityWeight[f.Severity] * 100 * saved / float64(totalTokens)
		}
		floors[f.RuleID] += severityFloor[f.Severity]
		floorCat[f.RuleID] = f.Category
	}
	for rule, v := range floors {
		share[floorCat[rule]] += math.Min(v, maxFloorPerRule)
	}

	s := Scores{Categories: map[string]int{}}
	var overall, wsum float64
	for _, c := range model.Categories {
		v := clamp(100 - share[c])
		s.Categories[c] = int(math.Round(v))
		overall += v * categoryWeight[c]
		wsum += categoryWeight[c]
	}
	s.Overall = int(math.Round(clamp(overall / wsum)))
	return s
}

func clamp(v float64) float64 { return math.Max(0, math.Min(100, v)) }
