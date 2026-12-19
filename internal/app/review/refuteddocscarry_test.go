package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// docsCarryOpenCopyProject is the verifier probe shape (0500
// correction 32): the row refuted at otherTree, plus an OPEN copy of it
// stored at correctedTree with no refutations of its own — the named
// predecessor a docs-only correction completes. The candidate delta is
// documents only, so no lens is paid and carrySince is the lane.
func docsCarryOpenCopyProject(t *testing.T, lens, why string) *project {
	t.Helper()
	p := refutedTwiceProject(t)
	p.host.model = "host/default"
	p.git.resolved = map[string]string{"abc1234": correctedBase}
	p.git.changed = []string{"docs/guia.md"}
	p.git.diff = "diff --git a/docs/guia.md b/docs/guia.md\n--- a/docs/guia.md\n+++ b/docs/guia.md\n@@ -1,1 +1,1 @@\n-viejo\n+nuevo\n"
	p.git.blobs["docs/guia.md"] = gitBlob
	finding := domainreview.Finding{
		Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true,
		Why: why, Blob: gitBlob, Lens: lens,
	}
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Lenses:   []string{lens},
		Draws:    map[string]int{lens: 1},
		Findings: []domainreview.Finding{finding},
	}, correctedTree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the open copy predecessor: %v", err)
	}
	p.files.files[storePath(correctedTree)] = domainreview.Render(sealed)
	p.shell.output = `{"findings":[],"passes":[{"path":"docs/guia.md","lens":"` + lens + `"}],"inspection":{"status":"completed","paths":["docs/guia.md"]}}`
	return p
}

// TestADocsOnlyCarryGateSuppressesOpenCopySameKey is the verifier probe
// verbatim (0500 correction 32): docs-only carry over the open-copy
// tree must store the row dismissed via the store-global gate — the
// named predecessor's own (absent) refutations are not the only
// judgments that count.
func TestADocsOnlyCarryGateSuppressesOpenCopySameKey(t *testing.T) {
	p := docsCarryOpenCopyProject(t, "reliability", "pierde el turno")

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Errorf("the active finding's lens should be rechecked once: %v", p.shell.commands)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Verdict != domainreview.Approved || len(stored.Findings) != 1 || !domainreview.IsDismissed(stored.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with exactly the one dismissed row", stored.Verdict, stored.Findings)
	}
	// 0502 correction: the predecessor asked for changes, so its file carried no
	// ack; the carry derives an approval, and an approval stored by this binary
	// is pending until its own token is acknowledged.
	if !stored.Pending() || stored.AckToken() == "" {
		t.Fatalf("the carried approval is not pending with a token: ack = %+v", stored.Ack)
	}
	command := "odachi review --ack " + stored.AckToken()
	if said := strings.Join(result.Lines, "\n"); !strings.Contains(said, command) {
		t.Errorf("the carry does not print %q:\n%s", command, said)
	}
	if !strings.Contains(stored.Findings[0].Reason, "transaccion") {
		t.Errorf("reason = %q, want the witnesses' evidence preserved", stored.Findings[0].Reason)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded carry:\n%s", said)
	}
}

// TestADocsOnlyCarryGateSuppressesLensSwitchedOpenCopy is the
// lens-switched variant through the docs-only lane (0500 correction 32).
func TestADocsOnlyCarryGateSuppressesLensSwitchedOpenCopy(t *testing.T) {
	p := docsCarryOpenCopyProject(t, "readability", "el turno se pierde")

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: lens-switched copy resurrected through docs-only carry", stored.Verdict, stored.Findings)
	}
	for _, finding := range stored.Findings {
		if !domainreview.IsDismissed(finding) {
			t.Fatalf("findings = %+v, want no open row standing", stored.Findings)
		}
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded carry:\n%s", said)
	}
}

// TestADocsOnlyCarryGateKeepsNovelCarriedRow: the guard — a carried
// open copy on the docs file whose why carries genuinely novel tied
// evidence (successor-only fragment at its locus) still stands causal
// through the docs-only lane (0500 correction 32).
func TestADocsOnlyCarryGateKeepsNovelCarriedRow(t *testing.T) {
	p := refutedTwiceProject(t)
	p.host.model = "host/default"
	p.git.resolved = map[string]string{"abc1234": correctedBase}
	p.git.changed = []string{"docs/guia.md"}
	p.git.diff = "diff --git a/docs/guia.md b/docs/guia.md\n--- a/docs/guia.md\n+++ b/docs/guia.md\n@@ -1,2 +1,2 @@\n contexto guia\n+fragmento fresco del diff\n"
	p.git.blobs["docs/guia.md"] = gitBlob
	finding := domainreview.Finding{
		Path: "docs/guia.md", Line: 2, Severity: domainreview.Critical, Causal: true,
		Why: "el turno se pierde: docs/guia.md \"+fragmento fresco del diff\"", Blob: gitBlob, Lens: "reliability",
	}
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Lenses:   []string{"reliability"},
		Draws:    map[string]int{"reliability": 1},
		Findings: []domainreview.Finding{finding},
	}, correctedTree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the open copy predecessor: %v", err)
	}
	p.files.files[storePath(correctedTree)] = domainreview.Render(sealed)
	p.shell.output = `{"findings":[],"passes":[{"path":"docs/guia.md","lens":"reliability"}],"inspection":{"status":"completed","paths":["docs/guia.md"]}}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	var standing *domainreview.Finding
	for i := range stored.Findings {
		if !domainreview.IsDismissed(stored.Findings[i]) && stored.Findings[i].Causal {
			standing = &stored.Findings[i]
		}
	}
	if stored.Verdict != domainreview.ChangesRequested || standing == nil || !strings.Contains(standing.Why, "fragmento fresco") {
		t.Fatalf("verdict = %q, findings = %+v, want the novel carried row standing causal", stored.Verdict, stored.Findings)
	}
}
