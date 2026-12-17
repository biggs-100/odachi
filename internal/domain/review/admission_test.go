package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestParseRefusesAHighSeverityFindingThatDoesNotSayCausal: a severity that can
// block is a claim about this candidate, and the capture has to say which side of
// causality it is on. `causal` is a bool, so an omitted field is indistinguish-
// able from a false one after decoding: the refusal has to happen while the
// answer's own words are still readable, in Parse.
func TestParseRefusesAHighSeverityFindingThatDoesNotSayCausal(t *testing.T) {
	answer := `{"reviewer":"x","findings":[{"path":"a.go","line":1,"severity":"CRITICAL","why":"pierde el turno"}]}`

	_, err := review.Parse([]byte(answer))

	if err == nil {
		t.Fatal("a CRITICAL finding without a causal disposition was accepted")
	}
	for _, want := range []string{"causal", "a.go"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal = %q, want it to name %q", err, want)
		}
	}
}

// TestParseAcceptsBothCausalDispositions: the closed set is the existing bool.
// Both values are a disposition - introduced/activated/worsened when true,
// pre-existing when false - and only the absence is refused.
func TestParseAcceptsBothCausalDispositions(t *testing.T) {
	for _, causal := range []string{"true", "false"} {
		answer := `{"reviewer":"x","findings":[{"path":"a.go","line":1,"severity":"BLOCKER","causal":` + causal + `,"why":"x"}]}`
		if _, err := review.Parse([]byte(answer)); err != nil {
			t.Errorf("causal %s was refused: %v", causal, err)
		}
	}
}

// TestParseLeavesALowerSeverityWithoutCausalAlone: only the severity that can
// block owes the disposition. A WARNING is information, and every verdict
// written before the field was required still parses.
func TestParseLeavesALowerSeverityWithoutCausalAlone(t *testing.T) {
	answer := `{"reviewer":"x","findings":[{"path":"a.go","line":1,"severity":"WARNING","why":"x"}]}`

	if _, err := review.Parse([]byte(answer)); err != nil {
		t.Errorf("a WARNING without causal was refused: %v", err)
	}
}

// TestInspectionUnavailableNeedsItsReason: the declaration's "unavailable" is
// admitted when it says why - the seal is the guard that keeps the honest
// answer possible - and refused when it does not, naming the reason it lacks.
// The app's coverage policy still refuses an unavailable answer, so this guard
// is for the parser, not for admittance.
func TestInspectionUnavailableNeedsItsReason(t *testing.T) {
	withReason := review.Verdict{
		Reviewer:   "x",
		Inspection: &review.Inspection{Status: review.InspectionUnavailable, Reason: "the reviewer timed out"},
	}
	if _, err := review.Seal(withReason, tree, "HEAD", now); err != nil {
		t.Errorf("an unavailable declaration with its reason was refused: %v", err)
	}

	without := review.Verdict{
		Reviewer:   "x",
		Inspection: &review.Inspection{Status: review.InspectionUnavailable},
	}
	if _, err := review.Seal(without, tree, "HEAD", now); err == nil {
		t.Fatal("an unavailable declaration without a reason was sealed")
	} else if !strings.Contains(err.Error(), "reason") {
		t.Errorf("refusal = %q, want it to name the reason", err)
	}
}
