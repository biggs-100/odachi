package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// emptyDismissedSuccessorAt seeds a stored verdict at tree2 carrying the
// same row already dismissed, its quoted why preserved, but with no
// prompt and no refutation of its own — so no predecessor evidence
// resolves for it (0500 correction 15, verifier probe).
func emptyDismissedSuccessorAt(t *testing.T, p *project, tree2, why string) {
	t.Helper()
	finding := domainreview.Finding{
		Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true,
		Why: why, Blob: gitBlob, Lens: "reliability",
		Status: domainreview.Dismissed, Reason: "a.go:3 la transaccion guarda el turno",
	}
	finding.Fingerprint = domainreview.Fingerprint(finding)
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.Approved,
		Findings: []domainreview.Finding{finding},
	}, tree2, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the empty-evidence successor: %v", err)
	}
	p.files.files[storePath(tree2)] = domainreview.Render(sealed)
}

// TestADismissedEvidenceSelectionIsOrderIndependent: when several
// dismissed records anchor-match a fresh row, the novelty decision must
// use the retained non-empty predecessor evidence for that identity,
// never the first processed record's empty evidence — in either store
// processing order (0500 correction 15, verifier probe on tree
// 61bb97fc's successor).
func TestADismissedEvidenceSelectionIsOrderIndependent(t *testing.T) {
	const why = "el turno se pierde: a.go \"+nuevo\""
	afterTree := "f" + strings.Repeat("0", 39)  // sorts after otherTree (9f2b…)
	beforeTree := "1" + strings.Repeat("0", 39) // sorts before otherTree

	run := func(t *testing.T, tree2 string) review.Result {
		t.Helper()
		p := refutedTwiceProjectWhy(t, why)
		emptyDismissedSuccessorAt(t, p, tree2, why)
		p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde: a.go \"+nuevo\""}]}`
		result := p.run(review.Options{Exec: "claude -p"})
		if result.Code != review.CodeOK {
			t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
		}
		parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
		if err != nil {
			t.Fatalf("the stored verdict does not parse: %v", err)
		}
		if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
			t.Fatalf("verdict = %q, findings = %+v, want approved with exactly the one dismissed row", parsed.Verdict, parsed.Findings)
		}
		if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
			t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
		}
		return result
	}

	t.Run("empty-evidence successor processed first", func(t *testing.T) { run(t, beforeTree) })
	t.Run("empty-evidence successor processed last", func(t *testing.T) { run(t, afterTree) })
}
