package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestALensSwitchedParrotStaysDismissed: dismissal identity carries no
// lens (0500 correction 10, verifier probe 1). The same defect re-raised
// under readability with a reworded claim and no citation is the
// dismissed row again — suppressed once, never duplicated beside it.
func TestALensSwitchedParrotStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"readability","causal":true,"proof":["a.go:3"],"why":"el turno se pierde"}]}`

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
}

// TestALensSwitchedRowWithNovelEvidenceStands: the guard against
// over-suppression — a different-lens re-raise citing successor-only
// content still stands causal (0500 correction 10).
func TestALensSwitchedRowWithNovelEvidenceStands(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3 +3 @@\n-viejo\n+fragmento fresco del diff\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"readability","causal":true,"proof":["a.go:3"],"why":"el turno se pierde: a.go \"+fragmento fresco del diff\""}]}`

	result := p.run(review.Options{Exec: "claude -p", Lens: "readability", Because: "revisar la legibilidad"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	var standing *domainreview.Finding
	for i := range parsed.Findings {
		if !domainreview.IsDismissed(parsed.Findings[i]) && parsed.Findings[i].Causal {
			standing = &parsed.Findings[i]
		}
	}
	if parsed.Verdict != domainreview.ChangesRequested || standing == nil || !strings.Contains(standing.Why, "fragmento fresco") {
		t.Fatalf("verdict = %q, findings = %+v, want the novel readability row standing causal", parsed.Verdict, parsed.Findings)
	}
}

// TestALineShiftedParrotQuotingPredecessorContentStaysDismissed: the
// line number is not dismissal identity either (0500 correction 10,
// verifier probe 2). A parrot shifted from a.go:3 to a.go:2 that quotes
// the predecessor line's content is the dismissed defect again.
func TestALineShiftedParrotQuotingPredecessorContentStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":2,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:2"],"why":"a.go \"+nuevo\" el turno se pierde"}]}`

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
}

// TestABlobChangedVerbatimParrotStaysDismissed: the blob is not dismissal
// identity either (0500 correction 10, verifier probe 3). A verbatim
// re-raise over changed bytes — whose own line content is unchanged —
// is still the dismissed row, recorded for suppression even though the
// predecessor row no longer travels as potent.
func TestABlobChangedVerbatimParrotStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"pierde el turno"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	// The dismissed row itself does not travel — its bytes changed, so it
	// is no longer potent — but it is recorded for suppression, so the
	// verbatim re-raise is discarded and counted, never stored causal.
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: the verbatim re-raise resurrect­ed", parsed.Verdict, parsed.Findings)
	}
	for _, finding := range parsed.Findings {
		if !domainreview.IsDismissed(finding) {
			t.Fatalf("findings = %+v, want no open row standing", parsed.Findings)
		}
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}
