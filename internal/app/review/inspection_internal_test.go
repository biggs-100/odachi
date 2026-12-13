package review

import (
	"strings"
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// TestTheDeclarationIsJudgedAgainstTheCandidateNotThePart: a prompt too big is
// split, so one reviewer reads a part of the candidate while the verdict answers
// the whole tree. A path the part's diff does not carry but the candidate does is
// not an invention -and refusing it made --exec reject an answer --attach accepted
// for the same bytes-. What is an invention is a path outside the candidate.
func TestTheDeclarationIsJudgedAgainstTheCandidateNotThePart(t *testing.T) {
	t.Parallel()

	candidate := []string{"a.go", "b.go"}
	part := []string{"a.go"}

	// b.go belongs to another part: the reviewer read the frozen candidate, which
	// holds it, and the prompt's slice does not make it somebody else's file.
	read := domain.Verdict{Inspection: &domain.Inspection{
		Status: domain.InspectionCompleted,
		Paths:  []string{"a.go", "b.go"},
	}}
	if outcome, ok := inspectionRefusal(read, part, candidate); !ok {
		t.Errorf("a path the candidate changes was refused as foreign: %s", outcome.message)
	}

	// c.go is in no diff: the reviewer invented it.
	invented := domain.Verdict{Inspection: &domain.Inspection{
		Status: domain.InspectionCompleted,
		Paths:  []string{"a.go", "c.go"},
	}}
	outcome, ok := inspectionRefusal(invented, part, candidate)
	if ok {
		t.Fatal("a path the candidate does not change was accepted")
	}
	if outcome.kind != inspectionForeign {
		t.Errorf("kind = %v, want the foreign refusal's kind", outcome.kind)
	}
	if !strings.Contains(outcome.message, "c.go") {
		t.Errorf("the refusal does not name the invented path: %q", outcome.message)
	}
	if strings.Contains(outcome.core, "no verdict was written") {
		t.Errorf("core %q still carries the refusal tail a prompt must not echo", outcome.core)
	}

	// The part's own path left out is still a hole: coverage is the slice's.
	hole := domain.Verdict{Inspection: &domain.Inspection{
		Status: domain.InspectionCompleted,
		Paths:  []string{"b.go"},
	}}
	outcome, ok = inspectionRefusal(hole, part, candidate)
	if ok {
		t.Error("a changed path the part carries and the reviewer left out was accepted")
	}
	if outcome.kind != inspectionIncomplete {
		t.Errorf("kind = %v, want the incomplete refusal's kind", outcome.kind)
	}
	if !strings.Contains(outcome.message, "a.go") {
		t.Errorf("the refusal does not name the path left out: %q", outcome.message)
	}
}

// TestFinishFillStoreRecognizesItsRefusalWhenTheWordingMoves: a fill that
// lands over a still-faulty merged answer must name --fill next, never send
// the human back to the --attach loop the declaration lane exists to break.
// The recognition is the refusal's identity, not its sentence: a reworded
// refusal message must not silently drop the fill home.
func TestFinishFillStoreRecognizesItsRefusalWhenTheWordingMoves(t *testing.T) {
	t.Parallel()

	merged := domain.Verdict{Inspection: &domain.Inspection{
		Status: domain.InspectionCompleted,
		Paths:  []string{"a.go", "c.go"},
	}}
	changed := []string{"a.go"}
	// The kind is constructed directly, as refuseInspection stamps it: the
	// recognition under test is the identity on the result, while the
	// message prose is deliberately nothing inspectionRefusal has ever said.
	result := Result{
		Code:           CodeBlocked,
		Message:        "the list the reviewer signed names a path this candidate never touched",
		inspectionKind: inspectionForeign,
		Lines: []string{
			"the list the reviewer signed names a path this candidate never touched",
			"next: odachi review --attach .git/odachi/reviews/kept.json",
		},
	}

	got := (&runner{}).finishFillStore(result, merged, changed, false, false, nil)
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "next: odachi review --fill --exec") {
		t.Errorf("a reworded declaration refusal fell back to the attach loop:\n%s", lines)
	}
	if strings.Contains(lines, "next: odachi review --attach ") {
		t.Errorf("the attach next line survived a recognized declaration refusal:\n%s", lines)
	}

	// And the converse: without the stamped kind, even a refusal whose words
	// match today's prose is not the fill lane's to rewrite -the kind is the
	// recognition, and a result that never carried it keeps its own next.
	unmarked := Result{
		Code:    CodeBlocked,
		Message: "the declaration names 1 path(s) the candidate does not change: c.go; no verdict was written",
		Lines: []string{
			"next: odachi review --attach .git/odachi/reviews/kept.json",
		},
	}
	unmarkedGot := (&runner{}).finishFillStore(unmarked, merged, changed, false, false, nil)
	if strings.Contains(strings.Join(unmarkedGot.Lines, "\n"), "next: odachi review --fill --exec") {
		t.Errorf("an unmarked result was rewritten as a declaration refusal:\n%s", strings.Join(unmarkedGot.Lines, "\n"))
	}
}
