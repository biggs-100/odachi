package review_test

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestAAppendedQuoteParrotStaysDismissed: probe B in quote form (0500
// correction 19) — the parrot repeats the row's own locator and appends
// a novel quoted fragment from an unrelated new line. The appended quote
// must not yield: the row stays dismissed and counted.
func TestAAppendedQuoteParrotStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,2 @@\n+nuevo\n+linea nueva\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"a.go:3 pierde el turno y a.go \"+linea nueva\" otro defecto"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved || len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("verdict = %q, findings = %+v, want approved with the row dismissed: an appended quote is not this row's evidence", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestAMultiLineQuoteWithNewLastLineStands: harness guard for the
// per-line clip fix (0500 corrections 22-23) — a two-line quote whose
// joined fragment passes 499 runes (a 599-rune first line carried whole
// plus a successor-only second line) stands causal over a refuted
// predecessor: per-line presence must not let the unchanged head absorb
// the new line.
func TestAMultiLineQuoteWithNewLastLineStands(t *testing.T) {
	p := refutedLongLineProject(t)
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,2 @@\n " + strings.Repeat("x", 599) + "\n+linea nueva del sucesor\n"
	answer := map[string]any{
		"inspection": map[string]any{"status": "completed", "paths": []string{"a.go"}},
		"findings": []map[string]any{{
			"path": "a.go", "line": 1, "severity": "CRITICAL", "lens": "reliability",
			"causal": true, "evidence": "cited", "proof": []string{"a.go:1"},
			"why": "a.go \"" + strings.Repeat("x", 599) + "\n+linea nueva del sucesor\" el turno se pierde",
		}},
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		t.Fatalf("encode the successor answer: %v", err)
	}
	p.shell.output = string(encoded)

	result := p.run(review.Options{Exec: "claude -p"})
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
	if parsed.Verdict != domainreview.ChangesRequested || standing == nil || !strings.Contains(standing.Why, "linea nueva del sucesor") {
		t.Fatalf("verdict = %q, findings = %+v, want the multi-line novel row standing causal", parsed.Verdict, parsed.Findings)
	}
}

// TestAMultiLineQuoteWithClippedFirstLineStaysDismissed: the verifier
// harness probe (0500 correction 23) — an unchanged two-line quote whose
// first line runs 600 runes: predecessor evidence holds it only clipped,
// so per-line presence must recognize the clipped first line and the
// whole second line; the row stays dismissed and counted.
func TestAMultiLineQuoteWithClippedFirstLineStaysDismissed(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	payload := strings.Repeat("x", 599)
	predecessorDiff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -0,0 +1,2 @@\n+" + payload + "\n+dos\n"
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
	p.files.files[storeFile(domainreview.Dir+"/"+otherTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: otherTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: predecessorDiff}))
	for round, refuter := range []string{"uno", "dos"} {
		answer := domainreview.Refutation{
			Refuter:     refuter,
			Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:1 la transaccion guarda el turno"}},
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

	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n " + payload + "\n+dos\n"
	answer := map[string]any{
		"inspection": map[string]any{"status": "completed", "paths": []string{"a.go"}},
		"findings": []map[string]any{{
			"path": "a.go", "line": 1, "severity": "CRITICAL", "lens": "reliability",
			"causal": true, "evidence": "cited", "proof": []string{"a.go:1"},
			"why": "a.go \"" + payload + "\n+dos\" el turno se pierde",
		}},
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		t.Fatalf("encode the successor answer: %v", err)
	}
	p.shell.output = string(encoded)

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: unchanged multi-line quote with clipped first line resurrected", parsed.Verdict, parsed.Findings)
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

// TestATrailingSpaceParrotStaysDismissed: the verifier probe (0500
// correction 24) — successor line gains one trailing space (blob
// changes), locator-only parrot at the same line. Anchors already match
// trimmed; novelty must compare trimmed too, so the row stays dismissed.
func TestATrailingSpaceParrotStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n+nuevo \n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"a.go:3 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: trailing-space parrot resurrected", parsed.Verdict, parsed.Findings)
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

// TestAQuotingTheStoredAnchorAfterPruneStaysDismissed: the verifier
// probe (0500 correction 28) — human-retired under the default pruned
// lifecycle, the sidecar stores the anchor; a successor that inserts a
// line above and quotes that very anchor content must not resurrect.
func TestAQuotingTheStoredAnchorAfterPruneStaysDismissed(t *testing.T) {
	p := prunedLifecycleProject(t)
	if result := p.run(review.Options{Dismiss: "a.go:1", Because: "la prueba existe en feature_test.go, línea 139", By: "humano"}); result.Code != review.CodeOK {
		t.Fatalf("retire: code = %d (%s)", result.Code, result.Message)
	}

	const successorTree = "2222222222222222222222222222222222222222"
	p.git.tree = successorTree
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,2 @@\n+inserted above\n+nuevo\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":2,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:2"],"why":"a.go \"+nuevo\" el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(successorTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: quoting the stored anchor resurrected the row", parsed.Verdict, parsed.Findings)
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

// TestAQuotingTheFullLongLineAfterPruneStaysDismissed: the harness form
// of the clipped-anchor probe (0500 correction 29) — through the real
// pruned lifecycle the retire writer stores the anchor clipped to the
// shown prefix; a successor quoting the full long line bare must still
// read that anchor as shown and stay dismissed.
func TestAQuotingTheFullLongLineAfterPruneStaysDismissed(t *testing.T) {
	payload := strings.Repeat("x", 599)
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("a.go")] = []byte(payload + "\nsegunda linea\n")
	p.git.diff = longLineDiff(payload)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":1,"severity":"WARNING","lens":"reliability","causal":true,"proof":["a.go:1"],"why":"la propagación no tiene prueba"}]}`
	if result := p.run(review.Options{Exec: "claude -p"}); result.Code != review.CodeOK {
		t.Fatalf("seeding verdict: code = %d (%s)", result.Code, result.Message)
	}
	if prompts := storePrompts(p); len(prompts) != 0 {
		t.Fatalf("the fixture kept a prompt keep_prompts=0 disposes of: %v", prompts)
	}
	if result := p.run(review.Options{Dismiss: "a.go:1", Because: "la prueba existe en feature_test.go, línea 139", By: "humano"}); result.Code != review.CodeOK {
		t.Fatalf("retire: code = %d (%s)", result.Code, result.Message)
	}
	sidecar, err := domainreview.ParseDismissals(p.files.files[storeFile(mustDismissedPath(t, currentTree))])
	if err != nil {
		t.Fatalf("parse the written sidecar: %v", err)
	}
	if len(sidecar.Rows) != 1 || sidecar.Rows[0].Anchor != strings.Repeat("x", 499) {
		t.Fatalf("rows = %+v, want the anchor stored clipped to the shown prefix", sidecar.Rows)
	}

	const successorTree = "2222222222222222222222222222222222222222"
	p.git.tree = successorTree
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.diff = longLineDiff(payload)
	why := "a.go \"" + payload + "\" el turno se pierde"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":1,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:1"],"why":` + strconv.Quote(why) + `}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(successorTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	// The dismissed row itself does not travel — its blob changed, so it
	// is no longer potent — but it is recorded for suppression, so the
	// full-quote parrot is discarded and counted, never stored causal.
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: full long-line quote resurrected", parsed.Verdict, parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
	}
}

// TestAGenericAnchorSubstringDoesNotMatch: the containment floor
// (0500 correction 19) — a record anchor of one generic word ("return")
// must not nominate every successor line containing it. A genuinely new
// locator-only CRITICAL on another file whose line merely contains the
// anchor stands, unmatched.
func TestAGenericAnchorSubstringDoesNotMatch(t *testing.T) {
	p := humanDismissedProjectAnchor(t, "return")
	p.git.blobs["b.go"] = "72bc31a97d84a1b2c3d4e5f60718293a4b5c6d7e"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -3,1 +3,1 @@\n+return err\n"
	p.files.files[fullPath("b.go")] = []byte("uno\ndos\nreturn err\n")
	p.files.files[filepath.Join(p.git.candidateDir, "b.go")] = []byte("uno\ndos\nreturn err\n")
	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"passes":[{"path":"b.go","lens":"reliability"}],"findings":[{"path":"b.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["b.go:3"],"why":"b.go:3 el manejo pierde el turno"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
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
	if parsed.Verdict != domainreview.ChangesRequested || standing == nil || standing.Path != "b.go" {
		t.Fatalf("verdict = %q, findings = %+v, want the new b.go row standing causal: a generic anchor must not nominate it", parsed.Verdict, parsed.Findings)
	}
}

// TestAJustAtFloorAnchorContainmentStillMatches: the boundary of the
// containment floor (0500 correction 19) — a twelve-rune word-aligned
// anchor contained in the successor line still counts as the same
// defect, matched and suppressed on empty predecessor evidence.
func TestAJustAtFloorAnchorContainmentStillMatches(t *testing.T) {
	p := humanDismissedProjectAnchor(t, "return error")
	p.git.blobs["b.go"] = "72bc31a97d84a1b2c3d4e5f60718293a4b5c6d7e"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -3,1 +3,1 @@\n+return error: handle it\n"
	p.files.files[fullPath("b.go")] = []byte("uno\ndos\nreturn error: handle it\n")
	p.files.files[filepath.Join(p.git.candidateDir, "b.go")] = []byte("uno\ndos\nreturn error: handle it\n")
	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"passes":[{"path":"b.go","lens":"reliability"}],"findings":[{"path":"b.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["b.go:3"],"why":"b.go:3 el manejo pierde el turno"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: a floor-length word-aligned containment must still match", parsed.Verdict, parsed.Findings)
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

// TestABareQuoteLongLineParrotStaysDismissed: the verifier app probe
// (0500 correction 21) — over the long-line refuted predecessor, the
// successor re-raises quoting the unchanged 599-rune line BARE (no diff
// prefix). Against the clipped shown predecessor evidence that quote
// must read present, exactly as the locator spelling does.
func TestABareQuoteLongLineParrotStaysDismissed(t *testing.T) {
	p := refutedLongLineProject(t)
	p.git.changed = []string{"a.go"}
	p.git.diff = longLineDiff(strings.Repeat("x", 599))
	why := "a.go \"" + strings.Repeat("x", 599) + "\" el turno se pierde"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":1,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:1"],"why":` + strconv.Quote(why) + `}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: bare-quote long-line parrot resurrected", parsed.Verdict, parsed.Findings)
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
