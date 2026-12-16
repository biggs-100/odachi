package review_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// humanDismissedProjectAnchor is humanDismissedProject with the sidecar
// carrying the stored content anchor the writer captures from now on
// (0500 correction 13). Empty anchor is the legacy sidecar shape.
func humanDismissedProjectAnchor(t *testing.T, anchor string) *project {
	t.Helper()
	p := humanDismissedProject(t)
	stored, err := domainreview.Parse(p.files.files[storePath(otherTree)])
	if err != nil {
		t.Fatalf("parse predecessor: %v", err)
	}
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
			Anchor:      anchor,
		}},
	})
	return p
}

// shiftedSuccessorShell is the successor answer shape of the verifier
// probe: a line inserted above (blob changes), locator-only re-raise at
// the shifted line 4 whose content is the predecessor line unchanged.
func shiftedSuccessor(t *testing.T, p *project, why string) {
	t.Helper()
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,2 @@\n+inserted above\n+nuevo\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":4,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:4"],"why":"` + why + `"}]}`
}

// TestAHumanDismissedShiftedParrotStaysDismissed: the verifier probe
// (0500 correction 13) — a human dismissal remembers the content it
// dismissed, so a locator-only re-raise at the shifted line, over
// changed bytes, is still that row: suppressed and counted.
func TestAHumanDismissedShiftedParrotStaysDismissed(t *testing.T) {
	p := humanDismissedProjectAnchor(t, "nuevo")
	shiftedSuccessor(t, p, "a.go:4 el turno se pierde")

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: the shifted parrot resurrected", parsed.Verdict, parsed.Findings)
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

// TestALegacySidecarShiftedParrotWithinWindowStaysDismissed: the legacy
// residual from correction 13, narrowed by the proximity tier
// (correction 16): a legacy sidecar carries no anchor and no evidence
// survives to derive one, but a locator-only parrot one line away at the
// same path is within the bounded window and stays dismissed. Beyond
// the window the resurrection remains the accepted residual (next test).
func TestALegacySidecarShiftedParrotWithinWindowStaysDismissed(t *testing.T) {
	p := humanDismissedProjectAnchor(t, "")
	shiftedSuccessor(t, p, "a.go:4 el turno se pierde")

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: in-window legacy parrot resurrected", parsed.Verdict, parsed.Findings)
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

// TestALegacySidecarShiftedParrotBeyondWindowStands pins the boundary
// of the proximity tier (0500 correction 16): five lines away is outside
// the window, and with no anchor on either side the legacy residual
// stands exactly as accepted in correction 13.
func TestALegacySidecarShiftedParrotBeyondWindowStands(t *testing.T) {
	p := humanDismissedProjectAnchor(t, "")
	shiftedSuccessor(t, p, "a.go:4 el turno se pierde")
	// Move the parrot five lines below the retired row (line 3 -> 8).
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":8,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:8"],"why":"a.go:8 el turno se pierde"}]}`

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
		if !domainreview.IsDismissed(parsed.Findings[i]) {
			standing = &parsed.Findings[i]
		}
	}
	// Beyond the window the row is not matched at all: it stands open
	// (Earn may grade it down without a checkable citation — standing,
	// not suppressed, is the boundary this pins).
	if standing == nil || standing.Line != 8 {
		t.Fatalf("verdict = %q, findings = %+v, want the beyond-window legacy row standing open", parsed.Verdict, parsed.Findings)
	}
}

// TestAShiftedLocatorParrotOutsideHunksStaysDismissed: the verifier
// probe (0500 correction 16), sharpened in correction 17 — blob changed,
// the successor diff covers only lines 1-2, and the locator-only parrot
// cites line 8, five lines below the record at line 3: outside the
// proximity window, so ONLY the candidate-bytes anchor can match it.
// The anchor comes from the candidate file itself, outside every hunk;
// disabling candidateAnchor must fail this test.
func TestAShiftedLocatorParrotOutsideHunksStaysDismissed(t *testing.T) {
	p := refutedTwiceProject(t)
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n+inserted above\n+segunda\n"
	candidate := []byte("uno\ndos\ntres\ncuatro\ncinco\nseis\nsiete\nnuevo\n")
	p.files.files[fullPath("a.go")] = candidate
	p.files.files[filepath.Join(p.git.candidateDir, "a.go")] = candidate
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":8,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:8"],"why":"a.go:8 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: outside-hunk shifted parrot resurrected", parsed.Verdict, parsed.Findings)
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

// TestACorrectionShiftedLocatorParrotOutsideHunksStaysDismissed: the
// same probe through the correction lane, whose carried rows and fresh
// answer share the inherit seam (0500 corrections 16-17: cited line
// eight, five below the record — outside the proximity window, so only
// the candidate-bytes anchor can match).
func TestACorrectionShiftedLocatorParrotOutsideHunksStaysDismissed(t *testing.T) {
	p := refutedCorrectionProject(t, []string{"uno", "dos"})
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.correctionPaths = map[string][]string{otherTree: {"a.go"}}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n+inserted above\n+segunda\n"
	candidate := []byte("uno\ndos\ntres\ncuatro\ncinco\nseis\nsiete\nnuevo\n")
	p.files.files[fullPath("a.go")] = candidate
	p.files.files[filepath.Join(p.git.candidateDir, "a.go")] = candidate
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":8,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:8"],"why":"a.go:8 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p", Since: otherTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: correction-lane outside-hunk parrot resurrected", parsed.Verdict, parsed.Findings)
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

// TestALegacySidecarLocatorParrotAtWindowBoundary pins both edges of
// the proximity window (0500 correction 17): against a legacy sidecar
// (no stored anchor, no surviving evidence, no candidate file to anchor
// from) proximity is the only matching mechanism, so distance exactly 3
// from the record line (3) is suppressed and distance exactly 4 stands.
// Changing the constant or <= to < must fail the distance-3 case.
func TestALegacySidecarLocatorParrotAtWindowBoundary(t *testing.T) {
	run := func(t *testing.T, line int) (domainreview.Verdict, string) {
		t.Helper()
		p := humanDismissedProjectAnchor(t, "")
		p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
		p.git.changed = []string{"a.go"}
		p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,2 @@\n+inserted above\n+nuevo\n"
		p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":` +
			string(rune('0'+line)) + `,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:` +
			string(rune('0'+line)) + `"],"why":"a.go:` + string(rune('0'+line)) + ` el turno se pierde"}]}`

		result := p.run(review.Options{Exec: "claude -p"})
		if result.Code != review.CodeOK {
			t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
		}
		parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
		if err != nil {
			t.Fatalf("the stored verdict does not parse: %v", err)
		}
		return parsed, strings.Join(result.Lines, "\n") + result.Message
	}

	t.Run("distance exactly 3 is suppressed", func(t *testing.T) {
		parsed, said := run(t, 6)
		if parsed.Verdict != domainreview.Approved {
			t.Fatalf("verdict = %q, findings = %+v, want approved at the window edge", parsed.Verdict, parsed.Findings)
		}
		for _, finding := range parsed.Findings {
			if !domainreview.IsDismissed(finding) {
				t.Fatalf("findings = %+v, want no open row standing at distance 3", parsed.Findings)
			}
		}
		if !strings.Contains(said, "kept dismissed: 1") {
			t.Errorf("the answer does not count the discarded re-raise:\n%s", said)
		}
	})

	t.Run("distance exactly 4 stands", func(t *testing.T) {
		parsed, _ := run(t, 7)
		var standing *domainreview.Finding
		for i := range parsed.Findings {
			if !domainreview.IsDismissed(parsed.Findings[i]) {
				standing = &parsed.Findings[i]
			}
		}
		if standing == nil || standing.Line != 7 {
			t.Fatalf("verdict = %q, findings = %+v, want the distance-4 row standing open", parsed.Verdict, parsed.Findings)
		}
	})
}

// prunedLifecycleProject stores a one-warning verdict through the real
// exec path with the default keep_prompts=0, so the prompt the verdict
// answered is pruned the moment it lands (0500 correction 14). The
// worktree file's line 1 is the cited content.
func prunedLifecycleProject(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("a.go")] = []byte("nuevo\nsegunda linea\n")
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":1,"severity":"WARNING","lens":"reliability","causal":true,"proof":["a.go:1"],"why":"la propagación no tiene prueba"}]}`
	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("seeding verdict: code = %d (%s)", result.Code, result.Message)
	}
	if prompts := storePrompts(p); len(prompts) != 0 {
		t.Fatalf("the fixture kept a prompt keep_prompts=0 disposes of: %v", prompts)
	}
	return p
}

// TestRetireCapturesAnchorAfterPromptPruned: with no prompt and no
// refutation surviving, retire() must derive the anchor from the live
// worktree bytes of the tree being judged, or the sidecar is written in
// the legacy empty-anchor shape (0500 correction 14, verifier probe).
func TestRetireCapturesAnchorAfterPromptPruned(t *testing.T) {
	p := prunedLifecycleProject(t)

	result := p.run(review.Options{Dismiss: "a.go:1", Because: "la prueba existe en feature_test.go, línea 139", By: "humano"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.ParseDismissals(p.files.files[storeFile(mustDismissedPath(t, currentTree))])
	if err != nil {
		t.Fatalf("the written sidecar does not parse: %v", err)
	}
	if len(parsed.Rows) != 1 || parsed.Rows[0].Anchor != "nuevo" {
		t.Fatalf("rows = %+v, want the anchor captured from the live line", parsed.Rows)
	}
}

// TestAHumanDismissedShiftedParrotAfterPrunedLifecycleStaysDismissed: the
// verifier probe on the default lifecycle — verdict stored, prompt
// pruned, row retired, then a successor inserts a line above and
// re-raises locator-only at the shifted line. The stored anchor matches
// by content and the row stays dismissed (0500 correction 14).
func TestAHumanDismissedShiftedParrotAfterPrunedLifecycleStaysDismissed(t *testing.T) {
	p := prunedLifecycleProject(t)
	if result := p.run(review.Options{Dismiss: "a.go:1", Because: "la prueba existe en feature_test.go, línea 139", By: "humano"}); result.Code != review.CodeOK {
		t.Fatalf("retire: code = %d (%s)", result.Code, result.Message)
	}

	const successorTree = "2222222222222222222222222222222222222222"
	p.git.tree = successorTree
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,2 @@\n+inserted above\n+nuevo\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":2,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:2"],"why":"a.go:2 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(successorTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: the shifted parrot resurrected after the prune", parsed.Verdict, parsed.Findings)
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

// TestAHumanDismissedShiftedRowWithNewFragmentStands: the guard — at the
// shifted line, genuinely new quoted content still stands causal even
// with a stored anchor to match against (0500 correction 13).
func TestAHumanDismissedShiftedRowWithNewFragmentStands(t *testing.T) {
	p := humanDismissedProjectAnchor(t, "nuevo")
	p.git.blobs["a.go"] = "9e8d7c6b5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d"
	p.git.changed = []string{"a.go"}
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,2 @@\n+inserted above\n+fragmento fresco del diff\n"
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":4,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:4"],"why":"el turno se pierde: a.go \"+fragmento fresco del diff\""}]}`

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
		t.Fatalf("verdict = %q, findings = %+v, want the novel shifted row standing causal", parsed.Verdict, parsed.Findings)
	}
}

// TestRetireCapturesTheDismissedAnchor: the writer seam — retiring a row
// records the cited content anchor from the evidence of the tree being
// judged, so a later shifted parrot can be matched by content
// (0500 correction 13).
func TestRetireCapturesTheDismissedAnchor(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[storePath(currentTree)] = domainreview.Render(warningVerdict(t, currentTree))
	p.files.files[storeFile(domainreview.Dir+"/"+currentTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: currentTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -0,0 +1 @@\n+nuevo\n"}))

	result := p.run(review.Options{Dismiss: "a.go:1", Because: "la prueba existe en feature_test.go, línea 139", By: "humano"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	sidecar := mustDismissedPath(t, currentTree)
	parsed, err := domainreview.ParseDismissals(p.files.files[storeFile(sidecar)])
	if err != nil {
		t.Fatalf("the written sidecar does not parse: %v", err)
	}
	if len(parsed.Rows) != 1 || parsed.Rows[0].Anchor != "nuevo" {
		t.Fatalf("rows = %+v, want the anchor captured from the judged line", parsed.Rows)
	}
}
