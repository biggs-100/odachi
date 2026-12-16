package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestAFragmentParrotAfterRenameAndShiftStaysDismissed: the verifier
// probe (0500 correction 18) — predecessor line 'retorna pierde el turno
// siempre que falla' at a.go:3 refuted by two witnesses; successor
// inserts five lines above (blob changes, defect now at a.go:8) and
// re-raises quoting only the fragment '+pierde el turno'. The fragment
// is contained in the record's anchor content, so the row matches by
// content and the novelty gate suppresses it.
func TestAFragmentParrotAfterRenameAndShiftStaysDismissed(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	predecessorDiff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,1 @@\n+retorna pierde el turno siempre que falla\n"
	findings := []domainreview.Finding{
		{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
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
			Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:3 la transaccion guarda el turno"}},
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

	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +8,1 @@\n+retorna pierde el turno siempre que falla\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":8,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:8"],"why":"a.go \"+pierde el turno\" el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: fragment parrot after rename+shift resurrected", parsed.Verdict, parsed.Findings)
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

// TestAFragmentParrotAfterShiftWithShortFragmentStaysDismissed: the
// verifier probe (0500 correction 26) — same shape, but the parrot
// quotes only the eight-rune two-word fragment 'el turno' at the
// shifted line. Distinctive containment (≥8 runes, ≥2 words, boundary
// aligned) nominates the record and the gate suppresses.
func TestAFragmentParrotAfterShiftWithShortFragmentStaysDismissed(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	predecessorDiff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,1 @@\n+retorna pierde el turno siempre que falla\n"
	findings := []domainreview.Finding{
		{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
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
			Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:3 la transaccion guarda el turno"}},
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

	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +8,1 @@\n+retorna pierde el turno siempre que falla\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":8,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:8"],"why":"a.go \"el turno\" el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: short-fragment parrot after shift resurrected", parsed.Verdict, parsed.Findings)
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
