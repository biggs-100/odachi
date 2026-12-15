package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestPromptClipsALongDiffLineNamingItsOriginalLength: a minified bundle line
// must not cost a megabyte of prompt, and the cut must say how long the line was
// so the reviewer knows what it did not see.
func TestPromptClipsALongDiffLineNamingItsOriginalLength(t *testing.T) {
	in := promptInput()
	// One diff line of 600 chars: the "+" plus 599 of payload.
	in.Diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n+" + strings.Repeat("x", 599) + "\n"

	prompt := review.Prompt(in)

	if !strings.Contains(prompt, "[truncated: line has 600 chars]") {
		t.Errorf("the prompt does not name the cut and the line's original length:\n%s", prompt)
	}
	if strings.Contains(prompt, strings.Repeat("x", 500)) {
		t.Error("the prompt still carries more than the threshold of the long line")
	}
}

// TestPromptLeavesALineAtTheThresholdWhole: the threshold is the limit, not the
// trigger - a line of exactly 500 chars is ordinary code and is shown whole.
func TestPromptLeavesALineAtTheThresholdWhole(t *testing.T) {
	in := promptInput()
	line := "+" + strings.Repeat("x", 499)
	in.Diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n" + line + "\n"

	prompt := review.Prompt(in)

	if !strings.Contains(prompt, line) {
		t.Error("a line at exactly the threshold was not rendered whole")
	}
	if strings.Contains(prompt, "[truncated: line has 500 chars]") {
		t.Error("a line at exactly the threshold was clipped")
	}
}

// TestRefutePromptClipsALongDiffLineNamingItsOriginalLength: the refuter's
// evidence is the same diff, so a minified line must not cost it megabytes
// either - and the cut names the line's original length there too.
func TestRefutePromptClipsALongDiffLineNamingItsOriginalLength(t *testing.T) {
	in := refuteInput()
	// One diff line of 600 chars: the "+" plus 599 of payload.
	in.Diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n+" + strings.Repeat("x", 599) + "\n"

	prompt := review.RefutePrompt(in)

	if !strings.Contains(prompt, "[truncated: line has 600 chars]") {
		t.Errorf("the refuter prompt does not name the cut and the line's original length:\n%s", prompt)
	}
	if strings.Contains(prompt, strings.Repeat("x", 500)) {
		t.Error("the refuter prompt still carries more than the threshold of the long line")
	}
}

// TestRefutePromptLeavesALineAtTheThresholdWhole: the threshold is the limit,
// not the trigger - a line of exactly 500 chars is shown whole to the refuter.
func TestRefutePromptLeavesALineAtTheThresholdWhole(t *testing.T) {
	in := refuteInput()
	line := "+" + strings.Repeat("x", 499)
	in.Diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n" + line + "\n"

	prompt := review.RefutePrompt(in)

	if !strings.Contains(prompt, line) {
		t.Error("a line at exactly the threshold was not rendered whole to the refuter")
	}
	if strings.Contains(prompt, "[truncated: line has 500 chars]") {
		t.Error("a line at exactly the threshold was clipped in the refuter prompt")
	}
}

// longLineDiff is a candidate whose single added line is 600 chars: the "+"
// plus 599 of payload. The refuter is shown it clipped to 500 plus the marker.
func longLineDiff() string {
	return "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n+" + strings.Repeat("x", 599) + "\n"
}

// longLineFindings is one cited critical about the long added line (line 1 of
// the hunk's new file: the context-free hunk starts at 1, the added line is 1).
func longLineFindings() []review.Finding {
	return []review.Finding{{Path: "a.go", Line: 1, Severity: review.Critical, Causal: true, Why: "el turno se pierde", Evidence: review.EvidenceCited}}
}

// TestSealRefutationAcceptsAQuoteOfTheMarkerAtTheCut: the refuter quotes what
// it was shown -the head of the line and the truncation marker at the cut- so
// sealing must judge that quote against the shown text, not blame the
// candidate for text the prompt itself cut away.
func TestSealRefutationAcceptsAQuoteOfTheMarkerAtTheCut(t *testing.T) {
	quote := strings.Repeat("x", 20) + "... [truncated: line has 600 chars]"
	answer := review.Refutation{
		Refuter:     "refuter",
		Refutations: []review.Judgment{{ID: "F1", Verdict: review.Refuted, Why: "a.go \"" + quote + "\" es un paquete minificado"}},
	}
	evidence := review.CitationEvidence{Tree: tree, Diff: longLineDiff()}

	sealed, err := review.SealRefutation(answer, longLineFindings(), evidence, now)
	if err != nil {
		t.Fatalf("SealRefutation = %v, want the quote of the shown text to seal", err)
	}
	if !strings.Contains(sealed.Evidence, "[truncated: line has 600 chars]") {
		t.Error("the sealed evidence does not carry the shown (clipped) diff")
	}
	if strings.Contains(sealed.Evidence, strings.Repeat("x", 500)) {
		t.Error("the sealed evidence still carries the unclipped long line")
	}
}

// TestSealRefutationRefusesAQuoteInNeitherShownNorSealedText: accepting the
// shown text must not become accepting everything - a fragment that is in
// neither the shown diff nor the sealed diff still fails.
func TestSealRefutationRefusesAQuoteInNeitherShownNorSealedText(t *testing.T) {
	answer := review.Refutation{
		Refuter:     "refuter",
		Refutations: []review.Judgment{{ID: "F1", Verdict: review.Refuted, Why: "a.go \"never shown anywhere\" lo demuestra"}},
	}
	evidence := review.CitationEvidence{Tree: tree, Diff: longLineDiff()}

	if _, err := review.SealRefutation(answer, longLineFindings(), evidence, now); err == nil {
		t.Fatal("SealRefutation accepted a quote that appears in neither the shown nor the sealed text")
	}
}

// TestSealRefutationStillAcceptsAPathLineCitationOnALongLine: clipping changes
// what a quoted fragment can match, never which lines exist - a path:line
// citation to the long added line still seals.
func TestSealRefutationStillAcceptsAPathLineCitationOnALongLine(t *testing.T) {
	answer := review.Refutation{
		Refuter:     "refuter",
		Refutations: []review.Judgment{{ID: "F1", Verdict: review.Refuted, Why: "a.go:1 es un paquete minificado"}},
	}
	evidence := review.CitationEvidence{Tree: tree, Diff: longLineDiff()}

	if _, err := review.SealRefutation(answer, longLineFindings(), evidence, now); err != nil {
		t.Fatalf("SealRefutation = %v, want the path:line citation to seal", err)
	}
}

// TestSplitEstimatesThePromptOnClippedLines: splitting measures the prompt it
// will actually hand over, so a file of long lines that fits once clipped is
// not refused as too big for any part.
func TestSplitEstimatesThePromptOnClippedLines(t *testing.T) {
	in := promptInput()
	var diff strings.Builder
	diff.WriteString("diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,8 +1,8 @@\n")
	for i := 0; i < 8; i++ {
		diff.WriteString("+" + strings.Repeat("x", 4999) + "\n")
	}
	in.Diff = diff.String()
	in.Paths = []string{"a.go"}

	parts, err := review.Split(in, 16)
	if err != nil {
		t.Fatalf("Split = %v, want the clipped prompt to fit the 16 KB limit in one part", err)
	}
	if len(parts) != 1 {
		t.Fatalf("parts = %d, want one: the clipped prompt fits", len(parts))
	}
}

// TestFloorIgnoresSecretsInALineOverTheThreshold: the word "token" inside a
// minified line must not raise the tier, while the line stays in the audit set
// and its other signals still count.
func TestFloorIgnoresSecretsInALineOverTheThreshold(t *testing.T) {
	// 501 chars of added content: a concurrency cue and the word "token".
	content := "go func() {} token " + strings.Repeat("x", 501-len("go func() {} token "))
	diff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,2 @@\n package a\n+" + content + "\n"

	floor := review.FloorFor([]string{"a.go"}, diff)
	row, ok := floor.Row("a.go")
	if !ok {
		t.Fatalf("floor has no row for a.go: %+v", floor.Rows)
	}
	if !slices.Equal(row.Lines, []int{2}) {
		t.Errorf("a.go lines = %v, want the long added line still audited", row.Lines)
	}
	if slices.Contains(row.Signals, "secrets") {
		t.Errorf("a.go signals = %v, want no secrets from a line over the threshold", row.Signals)
	}
	if !slices.Contains(row.Signals, "concurrency") {
		t.Errorf("a.go signals = %v, want concurrency still read from the long line", row.Signals)
	}

	// The same word alone in a line over the threshold raising nothing is the
	// tier half of the same behaviour: no secrets signal, no raised class.
	only := "token " + strings.Repeat("x", 501-len("token "))
	onlyDiff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,2 @@\n package a\n+" + only + "\n"
	if got := review.FloorFor([]string{"a.go"}, onlyDiff); got.Class == review.Full {
		t.Error("the class was raised to full by a secret word in a line over the threshold")
	}
}

// TestFloorReadsSecretsInALineAtTheThreshold: at exactly 500 chars the line is
// still scanned, so a credential with context still raises the category. The
// fixture carries an assignment because a bare generic word no longer
// signals at any length (0494); the threshold is what this test measures.
func TestFloorReadsSecretsInALineAtTheThreshold(t *testing.T) {
	content := `token = "` + strings.Repeat("x", 500-len(`token = ""`)) + `"`
	diff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,2 @@\n package a\n+" + content + "\n"

	floor := review.FloorFor([]string{"a.go"}, diff)
	row, ok := floor.Row("a.go")
	if !ok {
		t.Fatalf("floor has no row for a.go: %+v", floor.Rows)
	}
	if !slices.Contains(row.Signals, "secrets") {
		t.Errorf("a.go signals = %v, want secrets from a line at exactly the threshold", row.Signals)
	}
	if floor.Class != review.Full {
		t.Errorf("floor class for code with a secret word at the threshold = %q, want full", floor.Class)
	}
}
