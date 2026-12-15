package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestInheritedRefutationSurvivesAClippedStoredPrompt: a refutation sealed
// before the prompt clipped long lines quoted the tail of a 600-char line. The
// stored prompt now shows that line clipped, so reading the evidence from the
// prompt resurrects the already-refuted row; the sealed diff the refutation
// carries is the evidence that can still check its quote.
func TestInheritedRefutationSurvivesAClippedStoredPrompt(t *testing.T) {
	tail := strings.Repeat("y", 20)
	// The added line is 600 chars: "+" plus 579 of "x" plus the quoted tail.
	predecessorDiff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3 +3 @@\n-oldline\n+" + strings.Repeat("x", 579) + tail + "\n"

	p := newProject()
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-old\n+successor\n"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	findings := []domainreview.Finding{{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability", Evidence: domainreview.EvidenceCited}}
	verdict, err := domainreview.Seal(domainreview.Verdict{Reviewer: "claude", Findings: findings}, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seal predecessor: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(verdict)
	// The prompt the store kept: since 0493 its diff shows the long line clipped.
	p.files.files[storeFile(domainreview.Dir+"/"+otherTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: otherTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: predecessorDiff}))
	// The refutation as the pre-0493 seal stored it: its own evidence is the
	// raw diff, and its quote sits in the tail the prompt cut away.
	answer := domainreview.Refutation{
		Tree:        otherTree,
		Refuter:     "refuter",
		Evidence:    predecessorDiff,
		Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go \"" + tail + "\" cierra el turno"}},
	}
	refRel, _ := domainreview.RefutationPath(otherTree, 1)
	p.files.files[storeFile(refRel)] = domainreview.RenderRefutation(answer)
	p.shell.output = `{"findings":[],"passes":[{"path":"b.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["b.go"]}}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("parse successor: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v; want approved with the row dismissed: the sealed evidence checks the tail quote", parsed.Verdict, parsed.Findings)
	}
}
