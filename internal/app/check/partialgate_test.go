package check_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// partialFeatureGate is an open feature whose worktree tree moves only the
// document while the feature's own diff from its recorded base carries auth
// code: the candidate against HEAD asks for no lens, the feature's diff asks
// for all four.
func partialFeatureGate(t *testing.T, verdict string) (*fakeFiles, *fakeGit) {
	t.Helper()
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, false))
	files.files[reviewPath(currentTree)] = []byte(verdict)
	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"odd/tasks/0007-turnos.md"},
		blobs:   map[string]string{"auth/login.go": checkBlob},
		candidateByBase: map[string]fakeCandidate{
			base: {
				paths: []string{"auth/login.go"},
				diff:  "diff --git a/auth/login.go b/auth/login.go\n--- a/auth/login.go\n+++ b/auth/login.go\n@@ -1 +1 @@\n-old\n+new\n",
			},
		},
	}
	return files, git
}

// TestRequireReviewRefusesAStoredPartialVerdictOnADocsOnlyTree: the stored
// verdict for this tree covers three of the four lenses the feature's diff
// asks for. The candidate against HEAD only changes a document, so the gate
// used to return ready without reading the stored verdict; with
// --require-review it must refuse naming the missing lens and the command
// that completes it.
func TestRequireReviewRefusesAStoredPartialVerdictOnADocsOnlyTree(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	partial, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Risk, domainreview.Readability, domainreview.Resilience},
	}, currentTree, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	files, git := partialFeatureGate(t, string(domainreview.Render(partial)))

	got := run(t, files, git, check.Options{RequireReview: true})

	if got.Code != 2 || got.Reason != check.ReasonReviewLensMissing {
		t.Fatalf("partial verdict via --require-review = %d/%q, want the missing-lens reason (%s)", got.Code, got.Reason, got.Message)
	}
	lines := strings.Join(append([]string{got.Message, got.Next}, got.Lines...), "\n")
	for _, want := range []string{"reliability", "odachi review --lens reliability"} {
		if !strings.Contains(lines, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, lines)
		}
	}
}

// TestRequireReviewPassesAFullStoredVerdictOnADocsOnlyTree: the same tree with
// all four lenses answered and covered passes --require-review.
func TestRequireReviewPassesAFullStoredVerdictOnADocsOnlyTree(t *testing.T) {
	const base = "8ee3e55f31ee50a088bb1f8aa8bca4afdbc40319"
	lenses := []string{domainreview.Risk, domainreview.Readability, domainreview.Reliability, domainreview.Resilience}
	passes := make([]domainreview.Pass, 0, len(lenses))
	for _, lens := range lenses {
		passes = append(passes, domainreview.Pass{Path: "auth/login.go", Blob: checkBlob, Lens: lens})
	}
	full, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   lenses,
		Passes:   passes,
	}, currentTree, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	files, git := partialFeatureGate(t, string(domainreview.Render(full)))

	got := run(t, files, git, check.Options{RequireReview: true})

	if got.Code != 0 {
		t.Fatalf("full verdict via --require-review = %d/%q, want ready (%s)", got.Code, got.Reason, got.Message)
	}
}
