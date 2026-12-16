package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// refutedTwiceProject is the 0495 incident shape (0500): a predecessor
// verdict whose argued CRITICAL row two different witnesses refuted with
// citations against the predecessor diff. The bytes of a.go never change.
func refutedTwiceProject(t *testing.T) *project {
	t.Helper()
	return refutedTwiceProjectWhy(t, "pierde el turno")
}

func refutedTwiceProjectWhy(t *testing.T, why string) *project {
	t.Helper()
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	findings := []domainreview.Finding{
		{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: why, Blob: gitBlob, Lens: "reliability"},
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
	p.files.files[storeFile(domainreview.Dir+"/"+otherTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: otherTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: diff}))

	for round, refuter := range []string{"uno", "dos"} {
		answer := domainreview.Refutation{
			Refuter:     refuter,
			Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:3 la transaccion guarda el turno"}},
		}
		sealedRefutation, err := domainreview.SealRefutation(answer, findings, domainreview.CitationEvidence{Tree: otherTree, Diff: diff}, now)
		if err != nil {
			t.Fatalf("sealing witness %s: %v", refuter, err)
		}
		refRel, err := domainreview.RefutationPath(otherTree, round+1)
		if err != nil {
			t.Fatalf("the refutation path: %v", err)
		}
		p.files.files[storeFile(refRel)] = domainreview.RenderRefutation(sealedRefutation)
	}
	return p
}

// TestARefutedRowDoesNotResurrectWithoutFreshEvidence: the successor
// reviewer parrots the refuted defect — same path, line, lens and
// severity, copied proof, reworded claim, no fragment quoted from the
// current diff — and the stored verdict keeps it dismissed, counted in
// the kept-dismissed line (0500).
func TestARefutedRowDoesNotResurrectWithoutFreshEvidence(t *testing.T) {
	p := refutedTwiceProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: a refuted row resurrected without fresh evidence", parsed.Verdict, parsed.Findings)
	}
	if len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("findings = %+v, want the one row carried dismissed", parsed.Findings)
	}
	if !strings.Contains(parsed.Findings[0].Reason, "transaccion") {
		t.Errorf("reason = %q, want the witnesses' evidence kept", parsed.Findings[0].Reason)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestAParrotRepeatingThePredecessorLocatorStaysDismissed: presence in
// the cumulative diff is not novelty (0500 correction). The successor
// parrot rewords the claim but repeats the predecessor's own a.go:3
// locator, whose line still stands in the cumulative diff unchanged —
// that citation was already available to the witnesses, so the row stays
// dismissed and counted.
func TestAParrotRepeatingThePredecessorLocatorStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"a.go:3 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the row dismissed: a repeated locator is not new evidence", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestAParrotQuotingThePredecessorHunkStaysDismissed: a fragment quoted
// verbatim from the predecessor hunk is still inside the cumulative diff,
// so it validates against the current evidence without being new; the row
// stays dismissed (0500 correction).
func TestAParrotQuotingThePredecessorHunkStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"el turno se pierde: a.go \"+nuevo\""}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the row dismissed: a predecessor fragment is not new evidence", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestAVerbatimReraiseWithALocatorToAnUnchangedLineStaysDismissed: the
// reviewer's exact case — the fresh row is fingerprint-identical to the
// predecessor's (same claim, locator included) and its locator names a
// line whose content never changed. Identical is not new, so the row
// stays dismissed (0500 correction).
func TestAVerbatimReraiseWithALocatorToAnUnchangedLineStaysDismissed(t *testing.T) {
	p := refutedTwiceProjectWhy(t, "a.go:3 pierde el turno")
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"a.go:3 pierde el turno"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the row dismissed: a verbatim locator is not new evidence", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestARewordedParrotWithVariantLensAndPathStaysDismissed: identity is
// canonical, not spelling (0500 correction 2). The successor parrot names
// the same bytes with a capitalized lens and a ./ path spelling and a
// reworded claim; the suppressed-by-key match must still fire, and the
// dismissed predecessor row must not also be appended beside it.
func TestARewordedParrotWithVariantLensAndPathStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	// The real git port hashes the same file under any spelling; the fake
	// answers per exact path, so both spellings receipt the same blob.
	p.git.blobs["./a.go"] = gitBlob
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"./a.go","line":3,"severity":"CRITICAL","lens":"Reliability","causal":true,"proof":["a.go:3"],"why":"el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: a spelling-variant parrot resurrected", parsed.Verdict, parsed.Findings)
	}
	if len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("findings = %+v, want exactly the one dismissed row, not the defect twice", parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// longLineDiff is one added line of n payload runes behind the diff
// prefix: over the 500-rune shown limit whenever n is 599 (0500 corr. 2).
func longLineDiff(payload string) string {
	return "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -0,0 +1 @@\n+" + payload + "\n"
}

// refutedLongLineProject is the long-line shape of 0493 as a predecessor:
// the sealed refutations carry the shown (clipped) form of the diff, the
// form stored since 0493, while the successor candidate diff is raw.
func refutedLongLineProject(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	raw := longLineDiff(strings.Repeat("x", 599))
	findings := []domainreview.Finding{
		{Path: "a.go", Line: 1, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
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
	p.files.files[storeFile(domainreview.Dir+"/"+otherTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: otherTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: raw}))

	for round, refuter := range []string{"uno", "dos"} {
		answer := domainreview.Refutation{
			Refuter:     refuter,
			Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:1 la transaccion guarda el turno"}},
		}
		sealedRefutation, err := domainreview.SealRefutation(answer, findings, domainreview.CitationEvidence{Tree: otherTree, Diff: raw}, now)
		if err != nil {
			t.Fatalf("sealing witness %s: %v", refuter, err)
		}
		refRel, err := domainreview.RefutationPath(otherTree, round+1)
		if err != nil {
			t.Fatalf("the refutation path: %v", err)
		}
		p.files.files[storeFile(refRel)] = domainreview.RenderRefutation(sealedRefutation)
	}
	return p
}

// TestAParrotCitingAnUnchangedLongLineStaysDismissed: the cited line is
// over the shown limit, so the predecessor evidence holds only its
// clipped form. Novelty must compare era-tolerantly — raw or clipped —
// or an unchanged long line reads as new evidence and the parrot stands
// (0500 correction 2).
func TestAParrotCitingAnUnchangedLongLineStaysDismissed(t *testing.T) {
	p := refutedLongLineProject(t)
	p.git.changed = []string{"a.go"}
	p.git.diff = longLineDiff(strings.Repeat("x", 599))
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":1,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:1"],"why":"a.go:1 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the row dismissed: an unchanged long line is not new evidence", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestAParrotCitingANewLongLineStands: the successor diff carries a
// different long line at the same place, so the cited content is absent
// from the predecessor evidence in raw and clipped form alike — the row
// stands causal (0500 correction 2, guard).
func TestAParrotCitingANewLongLineStands(t *testing.T) {
	p := refutedLongLineProject(t)
	p.git.changed = []string{"a.go"}
	p.git.diff = longLineDiff(strings.Repeat("y", 599))
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":1,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:1"],"why":"a.go:1 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.ChangesRequested || len(parsed.Findings) != 1 || domainreview.IsDismissed(parsed.Findings[0]) || !parsed.Findings[0].Causal {
		t.Fatalf("verdict = %q, findings = %+v, want the new long line standing causal", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; strings.Contains(said, "kept dismissed") {
		t.Errorf("the answer counts a dismissal that did not happen:\n%s", said)
	}
}

// TestARefutedRowStandsAgainWithFreshEvidenceFromTheCurrentDiff: the same
// parrot, but its claim now quotes a fragment that stands in the current
// candidate diff — new evidence for the same row — so the finding stands
// causal instead of being discarded by fingerprint (0500).
func TestARefutedRowStandsAgainWithFreshEvidenceFromTheCurrentDiff(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3 +3 @@\n-viejo\n+fragmento fresco del diff\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"el turno se pierde: a.go \"+fragmento fresco del diff\""}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.ChangesRequested {
		t.Fatalf("verdict = %q, findings = %+v, want changes requested: fresh cited evidence re-raises the row", parsed.Verdict, parsed.Findings)
	}
	if len(parsed.Findings) != 1 || domainreview.IsDismissed(parsed.Findings[0]) || !parsed.Findings[0].Causal {
		t.Fatalf("findings = %+v, want the one causal row standing", parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; strings.Contains(said, "kept dismissed") {
		t.Errorf("the answer counts a dismissal that did not happen:\n%s", said)
	}
}
