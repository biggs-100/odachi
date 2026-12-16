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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"readability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde"}]}`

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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"readability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"el turno se pierde: a.go \"+fragmento fresco del diff\""}]}`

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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":2,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:2"],"why":"a.go \"+nuevo\" el turno se pierde"}]}`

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

// TestARenamedParrotQuotingPredecessorContentStaysDismissed: the
// verifier rename probe (0500 correction 11) — the successor renames
// a.go to b.go (same blob, same line) and re-raises quoting the
// predecessor line's content. Content identity crosses the rename: the
// row stays dismissed and counted, never duplicated beside its twin.
func TestARenamedParrotQuotingPredecessorContentStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.blobs["b.go"] = gitBlob
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -3,1 +3,2 @@\n+nuevo\n+cuatro\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"passes":[{"path":"b.go","lens":"reliability"}],"findings":[{"path":"b.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["b.go:3"],"why":"b.go \"+nuevo\" el turno se pierde"}]}`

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

// TestARenamedLocatorOnlyParrotStaysDismissed: blob equality is the
// same-file signal under a rename (0500 correction 11) — a locator-only
// re-raise at the same line with the record's blob matches even though
// neither path nor anchor text was quoted.
func TestARenamedLocatorOnlyParrotStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.blobs["b.go"] = gitBlob
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -3,1 +3,2 @@\n+nuevo\n+cuatro\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"passes":[{"path":"b.go","lens":"reliability"}],"findings":[{"path":"b.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["b.go:3"],"why":"b.go:3 el turno se pierde"}]}`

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

// TestARenamedRowWithNovelFragmentStands: the guard — a renamed row
// quoting successor-only content stands causal, at whatever path it
// arrives (0500 correction 11).
func TestARenamedRowWithNovelFragmentStands(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.blobs["b.go"] = gitBlob
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -3,1 +3,1 @@\n+fragmento fresco del diff\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"findings":[{"path":"b.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["b.go:3"],"why":"el turno se pierde: b.go \"+fragmento fresco del diff\""}]}`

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
	if parsed.Verdict != domainreview.ChangesRequested || standing == nil || !strings.Contains(standing.Why, "fragmento fresco") {
		t.Fatalf("verdict = %q, findings = %+v, want the novel renamed row standing causal", parsed.Verdict, parsed.Findings)
	}
}

// TestADistinctFileQuotingThePredecessorFragmentStaysDismissed: the
// round-11 distinct-file guard, updated to the round-12 semantics —
// anchor equality is exact content identity wherever it arrives, so a
// different file (different blob) quoting the record's own fragment is
// matched and then suppressed by the novelty gate: that content is
// predecessor evidence, not new. Genuinely new content still stands
// (TestARenamedRowWithNovelFragmentStands).
func TestADistinctFileQuotingThePredecessorFragmentStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.blobs["b.go"] = "72bc31a97d84a1b2c3d4e5f60718293a4b5c6d7e"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -3,1 +3,1 @@\n+nuevo\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"passes":[{"path":"b.go","lens":"reliability"}],"findings":[{"path":"b.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["b.go:3"],"why":"b.go \"+nuevo\" el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: the exact-anchor fragment is predecessor evidence, not new", parsed.Verdict, parsed.Findings)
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

// TestARenamedAndShiftedParrotStaysDismissed: the verifier probe
// (0500 correction 12) — successor renames a.go to b.go, inserts a line
// above the cited content (blob changes), and re-raises locator-only at
// b.go:4 whose line content is the predecessor line unchanged. Content
// anchor equality crosses path, blob and line alike: suppressed.
func TestARenamedAndShiftedParrotStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.blobs["b.go"] = "72bc31a97d84a1b2c3d4e5f60718293a4b5c6d7e"
	p.git.changed = []string{"b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -2,1 +3,2 @@\n+inserted above\n+nuevo\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"passes":[{"path":"b.go","lens":"reliability"}],"findings":[{"path":"b.go","line":4,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["b.go:4"],"why":"b.go:4 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: rename+shift locator parrot resurrected", parsed.Verdict, parsed.Findings)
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

// TestACorrectionRenamedAndShiftedParrotStaysDismissed: the same probe
// through the correction lane (--since), whose carriedRows dismissal
// application must not resurrect the row either (0500 correction 12).
func TestACorrectionRenamedAndShiftedParrotStaysDismissed(t *testing.T) {
	p := refutedCorrectionProject(t, []string{"uno", "dos"})
	p.git.blobs["b.go"] = "72bc31a97d84a1b2c3d4e5f60718293a4b5c6d7e"
	p.git.changed = []string{"b.go"}
	p.git.correctionPaths = map[string][]string{otherTree: {"b.go"}}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -2,1 +3,2 @@\n+inserted above\n+nuevo\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"passes":[{"path":"b.go","lens":"reliability"}],"findings":[{"path":"b.go","line":4,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["b.go:4"],"why":"b.go:4 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p", Since: otherTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: correction-lane rename+shift resurrected", parsed.Verdict, parsed.Findings)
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

// TestABlobChangedVerbatimParrotStaysDismissed: the blob is not dismissal
// identity either (0500 correction 10, verifier probe 3). A verbatim
// re-raise over changed bytes — whose own line content is unchanged —
// is still the dismissed row, recorded for suppression even though the
// predecessor row no longer travels as potent.
func TestABlobChangedVerbatimParrotStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"pierde el turno"}]}`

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
		t.Fatalf("verdict = %q, findings = %+v, want approved: the verbatim re-raise resurrected", parsed.Verdict, parsed.Findings)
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
