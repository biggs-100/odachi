package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestAGeneratedParrotStaysDismissed: the verifier app probe (0500
// correction 9) — a CRITICAL on dist/bundle.js:1 refuted by two sealed
// witnesses quoting the generated summary marker; the successor parrot
// repeats only the locator. The predecessor evidence is the shown
// summary, which names the cited path: the row stays dismissed.
func TestAGeneratedParrotStaysDismissed(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"dist/bundle.js": gitBlob}
	rawDiff := "diff --git a/dist/bundle.js b/dist/bundle.js\n--- a/dist/bundle.js\n+++ b/dist/bundle.js\n@@ -0,0 +1 @@\n+" + strings.Repeat("x", 600) + "\n"
	findings := []domainreview.Finding{
		{Path: "dist/bundle.js", Line: 1, Severity: domainreview.Critical, Causal: true, Why: "el bundle rompe el turno", Blob: gitBlob, Lens: "reliability"},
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
	p.files.files[storeFile(domainreview.Dir+"/"+otherTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: otherTree, Base: "HEAD", Paths: []string{"dist/bundle.js"}, Diff: rawDiff}))

	for round, refuter := range []string{"uno", "dos"} {
		answer := domainreview.Refutation{
			Refuter:     refuter,
			Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "dist/bundle.js \"generated file omitted: dist/bundle.js\" es un bundle, no codigo del candidato"}},
		}
		sealedRefutation, err := domainreview.SealRefutation(answer, findings, domainreview.CitationEvidence{Tree: otherTree, Diff: rawDiff}, now)
		if err != nil {
			t.Fatalf("sealing witness %s: %v", refuter, err)
		}
		refRel, err := domainreview.RefutationPath(otherTree, round+1)
		if err != nil {
			t.Fatalf("the refutation path: %v", err)
		}
		p.files.files[storeFile(refRel)] = domainreview.RenderRefutation(sealedRefutation)
	}

	p.git.changed = []string{"dist/bundle.js"}
	p.git.diff = rawDiff
	p.shell.output = `{"inspection":{"status":"completed","paths":["dist/bundle.js"]},"findings":[{"path":"dist/bundle.js","line":1,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["dist/bundle.js:1"],"why":"dist/bundle.js:1 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the generated row dismissed", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}
