package review

import (
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// The halves of one verdict are merged lens by lens: each half's single model
// attribution has to survive into the per-lens map, or the identity gate is
// handed a verdict that names nobody and refuses the close.
func TestMergeVerdictsKeepsEachHalfsModelForItsLenses(t *testing.T) {
	existing := domain.Verdict{Model: "subq/subq-savant-1.4", Lenses: []string{domain.Risk}}
	incoming := domain.Verdict{Model: "subq/subq-savant-1.4", Lenses: []string{domain.Reliability}}

	merged := mergeVerdicts(existing, incoming)

	for _, lens := range []string{domain.Risk, domain.Reliability} {
		if got := merged.Models[lens]; got != "subq/subq-savant-1.4" {
			t.Errorf("Models[%s] = %q, want the half's model", lens, got)
		}
	}
}
