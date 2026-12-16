package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestAAppendedGenericQuoteParrotStaysDismissed: the harness form of the
// round-20 probe — a human-dismissed row anchored on the generic word
// "return" must not be resurrected by appending a novel quote containing
// that word from an unrelated line. The tie check shares the matching
// predicate (floor + word boundaries), so the quote does not tie.
func TestAAppendedGenericQuoteParrotStaysDismissed(t *testing.T) {
	p := humanDismissedProjectAnchor(t, "return")
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,2 @@\n+nuevo\n+return err\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"a.go:3 pierde el turno y a.go \"+return err\" otro defecto"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: generic-anchor appended quote resurrected the row", parsed.Verdict, parsed.Findings)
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
