package review_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestAParrotQuotingRoleFlippedLinesStaysDismissed: the verifier harness
// probe (0500 correction 8) — predecessor a.go:2 refuted by two witnesses;
// the successor diff flips each quoted line's role (added↔context) and
// the parrot quotes both lines. Same content, no new evidence: dismissed.
func TestAParrotQuotingRoleFlippedLinesStaysDismissed(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	predecessorDiff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n+uno\n dos\n"
	findings := []domainreview.Finding{
		{Path: "a.go", Line: 2, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
	}
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Findings: findings,
	}, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(sealed)
	p.files.files[storeFile(domainreview.Dir+"/"+otherTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: otherTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: predecessorDiff}))
	for round, refuter := range []string{"uno", "dos"} {
		answer := domainreview.Refutation{
			Refuter:     refuter,
			Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:2 la transaccion guarda el turno"}},
		}
		sealedRefutation, err := domainreview.SealRefutation(answer, findings, domainreview.CitationEvidence{Tree: otherTree, Diff: predecessorDiff}, now)
		if err != nil {
			t.Fatalf("sealing witness %s: %v", refuter, err)
		}
		refRel, err := domainreview.RefutationPath(otherTree, round+1)
		if err != nil {
			t.Fatalf("the refutation path: %v", err)
		}
		p.files.files[storeFile(refRel)] = domainreview.RenderRefutation(sealedRefutation)
	}

	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,3 @@\n uno\n+dos\n+cuatro\n"
	answer := map[string]any{
		"inspection": map[string]any{"status": "completed", "paths": []string{"a.go"}},
		"findings": []map[string]any{{
			"path": "a.go", "line": 2, "severity": "CRITICAL", "lens": "reliability",
			"causal": true, "evidence": "cited", "proof": []string{"a.go:2"},
			"why": "el turno se pierde: a.go \" uno\n+dos\"",
		}},
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		t.Fatalf("encode the parrot answer: %v", err)
	}
	p.shell.output = string(encoded)

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the row dismissed: flipped roles are not new evidence", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}
