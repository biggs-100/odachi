package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// refutedDocsCarryProject is the docs-only carry shape (carry_test.go)
// with a predecessor whose CRITICAL row the named witnesses refuted:
// no lens is owed, so the run pays nothing and the verdict either
// carries the row dismissed (0500 correction 27) or resurrects it.
func refutedDocsCarryProject(t *testing.T, witnesses []string) *project {
	t.Helper()
	p := docsCarryProject(t)
	findings := []domainreview.Finding{
		{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
	}
	seedCarryPredecessor(t, p, domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Lenses:   []string{"reliability"},
		Draws:    map[string]int{"reliability": 1},
		Findings: findings,
	}, correctedBase)
	p.shell.output = `{"findings":[],"passes":[{"path":"docs/guia.md","lens":"reliability"}],"inspection":{"status":"completed","paths":["docs/guia.md"]}}`
	p.git.correctionPaths = map[string][]string{correctedBase: {"a.go", "docs/guia.md"}}
	p.files.files[storeFile(domainreview.Dir+"/"+correctedTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: correctedTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: diff}))
	for round, refuter := range witnesses {
		answer := domainreview.Refutation{
			Refuter:     refuter,
			Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:3 la transaccion guarda el turno"}},
		}
		sealedRefutation, err := domainreview.SealRefutation(answer, findings, domainreview.CitationEvidence{Tree: correctedTree, Diff: diff}, now)
		if err != nil {
			t.Fatalf("sealing witness %s: %v", refuter, err)
		}
		refRel, err := domainreview.RefutationPath(correctedTree, round+1)
		if err != nil {
			t.Fatalf("the refutation path: %v", err)
		}
		p.files.files[storeFile(refRel)] = domainreview.RenderRefutation(sealedRefutation)
	}
	return p
}

// TestADocsOnlyCarryDismissesRefutedRow: the docs-only carry applies the
// predecessor's sealed refutations before sealing, so a twice-refuted
// row travels dismissed with the witnesses' reason and the carried
// verdict approves (0500 correction 27).
func TestADocsOnlyCarryDismissesRefutedRow(t *testing.T) {
	p := refutedDocsCarryProject(t, []string{"uno", "dos"})

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Errorf("the active finding's lens should be rechecked once: %v", p.shell.commands)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Verdict != domainreview.Approved || len(stored.Findings) != 1 || !domainreview.IsDismissed(stored.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the refuted row carried dismissed", stored.Verdict, stored.Findings)
	}
	if !strings.Contains(stored.Findings[0].Reason, "transaccion") {
		t.Errorf("reason = %q, want the witnesses' evidence preserved", stored.Findings[0].Reason)
	}
}

// TestADocsOnlyCarryKeepsBelowQuorumRowOpen: one witness does not lift
// an argued row on the docs-only lane either — quorum semantics are
// unchanged, and the row still travels open (0500 correction 27, guard).
func TestADocsOnlyCarryKeepsBelowQuorumRowOpen(t *testing.T) {
	p := refutedDocsCarryProject(t, []string{"uno"})

	result := p.run(review.Options{Exec: "revisor --model {model}", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Verdict != domainreview.ChangesRequested || len(stored.Findings) != 1 || domainreview.IsDismissed(stored.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want changes requested with the below-quorum row still open", stored.Verdict, stored.Findings)
	}
}

// refutedSameTreeProject is a verdict this tree already holds whose
// CRITICAL row two sealed witnesses refuted, evidence sealed with them.
func refutedSameTreeProject(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	findings := []domainreview.Finding{
		{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
	}
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "revisor",
		Verdict:  domainreview.ChangesRequested,
		Lenses:   []string{"reliability"},
		Draws:    map[string]int{"reliability": 1},
		Findings: findings,
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the stored verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)
	p.files.files[storeFile(domainreview.Dir+"/"+currentTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: currentTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: diff}))
	for round, refuter := range []string{"uno", "dos"} {
		answer := domainreview.Refutation{
			Refuter:     refuter,
			Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:3 la transaccion guarda el turno"}},
		}
		sealedRefutation, err := domainreview.SealRefutation(answer, findings, domainreview.CitationEvidence{Tree: currentTree, Diff: diff}, now)
		if err != nil {
			t.Fatalf("sealing witness %s: %v", refuter, err)
		}
		refRel, err := domainreview.RefutationPath(currentTree, round+1)
		if err != nil {
			t.Fatalf("the refutation path: %v", err)
		}
		p.files.files[storeFile(refRel)] = domainreview.RenderRefutation(sealedRefutation)
	}
	return p
}

// TestATopUpParrotStaysDismissed: the same-tree top-up (0500 correction
// 27, verifier probe 2) — a second draw re-raises the refuted row
// re-lensed and reworded, without novel citation. Own-tree dismissals
// participate in inherit's suppression, and the merged verdict keeps
// the one dismissed row, counted once.
func TestATopUpParrotStaysDismissed(t *testing.T) {
	p := refutedSameTreeProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"readability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Runs: 2})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := filedVerdict(t, p)
	if stored.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: same-tree parrot resurrected beside its twin", stored.Verdict, stored.Findings)
	}
	open := 0
	for _, finding := range stored.Findings {
		if !domainreview.IsDismissed(finding) {
			open++
		}
	}
	if open != 0 {
		t.Fatalf("findings = %+v, want no open row standing after the top-up", stored.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestATopUpNovelFragmentStands: the guard — a top-up re-raise citing
// genuinely new successor-only content at the locus still stands
// (0500 correction 27).
func TestATopUpNovelFragmentStands(t *testing.T) {
	p := refutedSameTreeProject(t)
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,1 @@\n+fragmento fresco del diff\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde: a.go \"+fragmento fresco del diff\""}]}`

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
	if stored.Verdict != domainreview.ChangesRequested || standing == nil || !strings.Contains(standing.Why, "fragmento fresco") {
		t.Fatalf("verdict = %q, findings = %+v, want the novel top-up row standing causal", stored.Verdict, stored.Findings)
	}
}
