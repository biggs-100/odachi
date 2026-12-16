package review_test

import (
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// noveltyDiffs are one-line hunks at new-file line 3 in each diff role:
// the same content added, or the same content as context.
const (
	noveltyAddedDiff   = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n+nuevo\n"
	noveltyContextDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,1 @@\n nuevo\n"
	noveltyFreshDiff   = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n+recien llegado\n"
)

// TestNovelCitationIsDiffRoleInsensitive: the same line content is not new
// evidence merely because its diff role flipped between the predecessor
// and the current candidate (0500 correction 6, verifier probe).
func TestNovelCitationIsDiffRoleInsensitive(t *testing.T) {
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Why: "a.go:3 el turno se pierde", Lens: "reliability"}
	input := func(diff string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      finding.Why,
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: diff},
		}
	}
	predecessor := func(diff string) review.CitationEvidence {
		return review.CitationEvidence{Tree: otherTreeFixture, Diff: diff}
	}

	cases := []struct {
		name        string
		current     string
		predecessor string
		wantNovel   bool
	}{
		{"added then context", noveltyContextDiff, noveltyAddedDiff, false},
		{"context then added", noveltyAddedDiff, noveltyContextDiff, false},
		{"added then added", noveltyAddedDiff, noveltyAddedDiff, false},
		{"successor-only content", noveltyFreshDiff, noveltyAddedDiff, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := review.NovelCitation(input(tc.current), predecessor(tc.predecessor)); got != tc.wantNovel {
				t.Errorf("NovelCitation = %v, want %v", got, tc.wantNovel)
			}
		})
	}
}

const (
	currentTreeFixture = "4a1c9f7d2e3b5a6c8d9e0f1a2b3c4d5e6f7a8b9c"
	otherTreeFixture   = "9f2b7c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b"
)
