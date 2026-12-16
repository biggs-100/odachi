package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// topUpOpenCopyProject is the verifier probe shape (0500 correction 33):
// the row refuted by two sealed witnesses under otherTree, and the SAME
// row already STORED open causal at currentTree (same findingKey unless
// the variant re-lenses it). A top-up run then answers one more draw.
func topUpOpenCopyProject(t *testing.T, lens, why string) *project {
	t.Helper()
	p := refutedTwiceProject(t)
	p.host.model = "host/default"
	finding := domainreview.Finding{
		Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true,
		Why: why, Blob: gitBlob, Lens: lens,
	}
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "revisor",
		Verdict:  domainreview.ChangesRequested,
		Lenses:   []string{lens},
		Draws:    map[string]int{lens: 1},
		Findings: []domainreview.Finding{finding},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the stored open copy: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)
	return p
}

// TestATopUpRegatesStoredOpenCopy is the verifier probe verbatim (0500
// correction 33): the pre-existing open row in the stored verdict matches
// the other tree's refuted record and carries no novel citation, so the
// merge must store it dismissed, exactly once, with the kept-dismissed
// count still one - inherit counted the fresh parrot, not the merge.
func TestATopUpRegatesStoredOpenCopy(t *testing.T) {
	p := topUpOpenCopyProject(t, "reliability", "pierde el turno")
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Runs: 2})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := filedVerdict(t, p)
	if stored.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: the stored open copy resurrected", stored.Verdict, stored.Findings)
	}
	if len(stored.Findings) != 1 || !domainreview.IsDismissed(stored.Findings[0]) {
		t.Fatalf("findings = %+v, want exactly the one dismissed row", stored.Findings)
	}
	if !strings.Contains(stored.Findings[0].Reason, "transaccion") {
		t.Errorf("reason = %q, want the witnesses' evidence", stored.Findings[0].Reason)
	}
	said := strings.Join(result.Lines, "\n") + result.Message
	if !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded rows:\n%s", said)
	}
	if strings.Contains(said, "kept dismissed: 2") {
		t.Errorf("the merge counted its conversion a second time:\n%s", said)
	}
}

// TestATopUpKeepsStoredRowWithNovelEvidence: the guard — the stored row's
// why cites a fragment only this candidate carries, so it is genuinely
// novel tied evidence and stays open through the merge (0500 corr. 33).
func TestATopUpKeepsStoredRowWithNovelEvidence(t *testing.T) {
	p := topUpOpenCopyProject(t, "reliability", `el turno se pierde: a.go "+fragmento fresco del diff"`)
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,1 @@\n+fragmento fresco del diff\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Runs: 2})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := filedVerdict(t, p)
	var standing *domainreview.Finding
	for i := range stored.Findings {
		if !domainreview.IsDismissed(stored.Findings[i]) && stored.Findings[i].Causal {
			standing = &stored.Findings[i]
		}
	}
	if standing == nil || !strings.Contains(standing.Why, "fragmento fresco") {
		t.Fatalf("findings = %+v, want the stored row with novel evidence standing open", stored.Findings)
	}
}

// TestATopUpRegatesLensSwitchedStoredCopy: the lens-switched variant of
// the same probe family (0500 correction 33) — the stored copy re-lensed
// is still matched by content and carries no novel citation, so no open
// row survives the merge.
func TestATopUpRegatesLensSwitchedStoredCopy(t *testing.T) {
	p := topUpOpenCopyProject(t, "readability", "el turno se pierde")
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Runs: 2})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := filedVerdict(t, p)
	for _, finding := range stored.Findings {
		if !domainreview.IsDismissed(finding) {
			t.Fatalf("findings = %+v, want no open row standing after the top-up merge", stored.Findings)
		}
	}
}
