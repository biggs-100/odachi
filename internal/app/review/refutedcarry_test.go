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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde"}]}`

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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"a.go:3 el turno se pierde"}]}`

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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"a.go:3 pierde el turno"}]}`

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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"./a.go","line":3,"severity":"CRITICAL","lens":"Reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde"}]}`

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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":1,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:1"],"why":"a.go:1 el turno se pierde"}]}`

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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":1,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:1"],"why":"a.go:1 el turno se pierde"}]}`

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

// humanDismissedProject is a predecessor whose row a person retired by
// sidecar, with no refutation and no surviving prompt — so no predecessor
// evidence diff resolves for it (0500 correction 3, verifier probe 1).
func humanDismissedProject(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	stored, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "primero",
		Lenses:   []string{"reliability"},
		Findings: []domainreview.Finding{{
			Path:     "a.go",
			Line:     3,
			Severity: domainreview.Warning,
			Causal:   true,
			Why:      "la propagación no tiene prueba",
			Lens:     "reliability",
			Blob:     gitBlob,
		}},
	}, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(stored)

	sidecar, err := domainreview.DismissedPath(otherTree)
	if err != nil {
		t.Fatalf("DismissedPath: %v", err)
	}
	p.files.files[storeFile(sidecar)] = domainreview.RenderDismissals(domainreview.Dismissals{
		Rows: []domainreview.Dismissal{{
			Fingerprint: domainreview.Fingerprint(stored.Findings[0]),
			Path:        "a.go",
			Line:        3,
			Reason:      "la prueba existe en feature_test.go, línea 139",
			By:          "humano",
		}},
	})
	return p
}

// TestAHumanDismissedRowLocatorParrotStaysDismissed: without predecessor
// evidence to compare against, a repeated path:line locator proves
// nothing new, so the re-raise stays dismissed (0500 correction 3).
func TestAHumanDismissedRowLocatorParrotStaysDismissed(t *testing.T) {
	p := humanDismissedProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"WARNING","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"a.go:3 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the human-dismissed row kept dismissed", parsed.Verdict, parsed.Findings)
	}
	if !strings.Contains(parsed.Findings[0].Reason, "feature_test.go") {
		t.Errorf("reason = %q, want the human's judgment kept", parsed.Findings[0].Reason)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestAHumanDismissedRowFragmentReraiseStands: with no predecessor
// evidence, a quoted fragment from the current diff is stronger than a
// repeated locator and does yield — the row stands open (0500 corr. 3).
func TestAHumanDismissedRowFragmentReraiseStands(t *testing.T) {
	p := humanDismissedProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"WARNING","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"la propagación sigue sin prueba: a.go \"+nuevo\""}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	var row *domainreview.Finding
	for i := range parsed.Findings {
		if parsed.Findings[i].Path == "a.go" {
			row = &parsed.Findings[i]
		}
	}
	if row == nil || domainreview.IsDismissed(*row) {
		t.Fatalf("findings = %+v, want the fragment-citing re-raise standing open", parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; strings.Contains(said, "kept dismissed") {
		t.Errorf("the answer counts a dismissal that did not happen:\n%s", said)
	}
}

// TestASeverityEscalatedParrotStaysDismissed: dismissal identity carries
// no severity (0500 correction 3, verifier probe 2). The same defect
// re-raised as a causal BLOCKER with a reworded claim and no citation is
// the dismissed row again — suppressed once, never duplicated beside its
// dismissed twin.
func TestASeverityEscalatedParrotStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"BLOCKER","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde"}]}`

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

// dismissedSuccessorAt seeds a second stored verdict at tree2 carrying
// the same row already dismissed — with no prompt and no refutation of
// its own, so no predecessor evidence resolves for it (0500 corr. 4).
func dismissedSuccessorAt(t *testing.T, p *project, tree2 string) {
	t.Helper()
	finding := domainreview.Finding{
		Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true,
		Why: "pierde el turno", Blob: gitBlob, Lens: "reliability",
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

// TestDismissedEvidenceRetentionIsOrderIndependent: potent rows are
// processed in sorted store order, and an empty-evidence dismissed
// successor must never erase the real predecessor evidence for the same
// dismissal identity — in either processing order a parrot quoting the
// predecessor hunk stays dismissed, while a genuinely new fragment
// still stands (0500 correction 4, verifier probe on tree 04d02322).
func TestDismissedEvidenceRetentionIsOrderIndependent(t *testing.T) {
	afterTree := "f" + strings.Repeat("0", 39)  // sorts after otherTree (9f2b…)
	beforeTree := "1" + strings.Repeat("0", 39) // sorts before otherTree

	parrot := func(t *testing.T, tree2 string) (review.Result, []byte) {
		t.Helper()
		p := refutedTwiceProject(t)
		dismissedSuccessorAt(t, p, tree2)
		p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde: a.go \"+nuevo\""}]}`
		result := p.run(review.Options{Exec: "claude -p"})
		if result.Code != review.CodeOK {
			t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
		}
		return result, p.files.files[storePath(currentTree)]
	}

	for _, tc := range []struct {
		name  string
		tree2 string
	}{
		{"empty-evidence successor processed last", afterTree},
		{"empty-evidence successor processed first", beforeTree},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, storedBytes := parrot(t, tc.tree2)

			parsed, err := domainreview.Parse(storedBytes)
			if err != nil {
				t.Fatalf("the stored verdict does not parse: %v", err)
			}
			if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
				t.Fatalf("verdict = %q, findings = %+v, want approved with the one dismissed row regardless of processing order", parsed.Verdict, parsed.Findings)
			}
			if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
				t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
			}
		})
	}

	t.Run("genuinely new fragment still stands with the empty successor last", func(t *testing.T) {
		p := refutedTwiceProject(t)
		dismissedSuccessorAt(t, p, afterTree)
		p.git.changed = []string{"a.go"}
		p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3 +3 @@\n-viejo\n+fragmento fresco del diff\n"
		p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde: a.go \"+fragmento fresco del diff\""}]}`

		result := p.run(review.Options{Exec: "claude -p"})
		if result.Code != review.CodeOK {
			t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
		}
		parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
		if err != nil {
			t.Fatalf("the stored verdict does not parse: %v", err)
		}
		if parsed.Verdict != domainreview.ChangesRequested || len(parsed.Findings) != 1 || domainreview.IsDismissed(parsed.Findings[0]) || !parsed.Findings[0].Causal {
			t.Fatalf("verdict = %q, findings = %+v, want the genuinely new fragment standing causal", parsed.Verdict, parsed.Findings)
		}
		if said := strings.Join(result.Lines, "\n") + result.Message; strings.Contains(said, "kept dismissed") {
			t.Errorf("the answer counts a dismissal that did not happen:\n%s", said)
		}
	})
}

// refutedCorrectionProject is the correction-lane shape of the verifier
// probe (0500 correction 5): a predecessor at otherTree whose argued
// CRITICAL row the named witnesses refuted, sealed over the short base
// the correction lane resolves, with the successor candidate ready to
// correct it.
func refutedCorrectionProject(t *testing.T, witnesses []string) *project {
	t.Helper()
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.git.resolved = map[string]string{"abc1234": correctedBase}
	findings := []domainreview.Finding{
		{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
	}
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Findings: findings,
	}, otherTree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(sealed)
	p.files.files[storeFile(domainreview.Dir+"/"+otherTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: otherTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: diff}))

	for round, refuter := range witnesses {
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

// TestACorrectionCarriesARefutedRowDismissed: the verifier probe — a
// correction over a predecessor whose row two witnesses refuted, with a
// clean fresh answer, must not store the row open causal. The carried
// row travels dismissed with the witnesses' reason, and nothing was
// discarded from the fresh answer, so no kept-dismissed count is claimed
// (0500 correction 5).
func TestACorrectionCarriesARefutedRowDismissed(t *testing.T) {
	p := refutedCorrectionProject(t, []string{"uno", "dos"})
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p", Since: otherTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the refuted row carried dismissed", parsed.Verdict, parsed.Findings)
	}
	if !strings.Contains(parsed.Findings[0].Reason, "transaccion") {
		t.Errorf("reason = %q, want the witnesses' evidence", parsed.Findings[0].Reason)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; strings.Contains(said, "kept dismissed") {
		t.Errorf("the answer counts a discarded re-raise that never happened:\n%s", said)
	}
}

// TestACorrectionStandsAgainWithNovelEvidence: the same correction lane
// must not silently drop a fresh re-raise that carries genuinely new
// cited evidence — the fresh row stands causal with its own words
// (0500 correction 5, guard).
func TestACorrectionStandsAgainWithNovelEvidence(t *testing.T) {
	p := refutedCorrectionProject(t, []string{"uno", "dos"})
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3 +3 @@\n-viejo\n+fragmento fresco del diff\n"
	p.git.correctionPaths = map[string][]string{otherTree: {"a.go"}}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3 +3 @@\n-viejo\n+fragmento fresco del diff\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde: a.go \"+fragmento fresco del diff\""}]}`

	result := p.run(review.Options{Exec: "claude -p", Since: otherTree, Lens: "reliability"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.ChangesRequested || len(parsed.Findings) != 1 {
		t.Fatalf("verdict = %q, findings = %+v, want changes requested with the one fresh row", parsed.Verdict, parsed.Findings)
	}
	row := parsed.Findings[0]
	if domainreview.IsDismissed(row) || !row.Causal || !strings.Contains(row.Why, "fragmento fresco") {
		t.Fatalf("row = %+v, want the fresh causal row with its own words standing", row)
	}
}

// TestACorrectionCarriesOpenARowRefutedBelowQuorum: one witness does not
// lift an argued row — quorum semantics are unchanged on the correction
// lane, and the row still travels open (0500 correction 5, guard).
func TestACorrectionCarriesOpenARowRefutedBelowQuorum(t *testing.T) {
	p := refutedCorrectionProject(t, []string{"uno"})
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p", Since: otherTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.ChangesRequested || len(parsed.Findings) != 1 || domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want changes requested with the row still open below quorum", parsed.Verdict, parsed.Findings)
	}
}

// TestAParrotOverARoleFlippedLineStaysDismissed: the verifier probe
// (0500 correction 6) — the successor diff carries a.go line 3 as context
// where the predecessor hunk added it, plus a new line 4. The parrot
// cites only the repeated locator; the content is unchanged evidence in
// another diff role, so the row stays dismissed and counted.
func TestAParrotOverARoleFlippedLineStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,3 +1,4 @@\n uno\n dos\n nuevo\n+cuatro\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"a.go:3 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the row dismissed: a role flip is not new evidence", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestACorrectionCarriesAHumanDismissedRowDismissed: the correction lane
// applies the predecessor's human retirement too — a clean fresh answer
// completes the predecessor with the row dismissed and the human's reason
// preserved in the stored record (0500 correction 7, pinning the
// carriedRows Retires application the successor-lane tests never reach).
func TestACorrectionCarriesAHumanDismissedRowDismissed(t *testing.T) {
	p := humanDismissedProject(t)
	p.host.model = "host/default"
	// Reseal the predecessor over the short base the correction lane
	// resolves, as correction fixtures do.
	stored := p.files.files[storePath(otherTree)]
	parsedVerdict, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("parse predecessor: %v", err)
	}
	parsedVerdict.Base = "abc1234"
	p.git.resolved = map[string]string{"abc1234": correctedBase}
	resealed, err := domainreview.Seal(parsedVerdict, otherTree, "abc1234", now)
	if err != nil {
		t.Fatalf("resealing the predecessor: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(resealed)
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p", Since: otherTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the human-dismissed row carried dismissed", parsed.Verdict, parsed.Findings)
	}
	if !strings.Contains(parsed.Findings[0].Reason, "feature_test.go") {
		t.Errorf("reason = %q, want the human's judgment preserved", parsed.Findings[0].Reason)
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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde: a.go \"+fragmento fresco del diff\""}]}`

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
