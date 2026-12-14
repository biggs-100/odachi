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
// still scanned, so the same word still raises the category.
func TestFloorReadsSecretsInALineAtTheThreshold(t *testing.T) {
	content := "token " + strings.Repeat("x", 500-len("token "))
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
