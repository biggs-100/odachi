package review_test

import (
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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":4,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:4"],"why":"` + why + `"}]}`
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

// TestALegacySidecarShiftedParrotStillResurrects pins the accepted
// residual (0500 correction 13): a legacy sidecar carries no anchor, no
// predecessor evidence survives to derive one, and the shifted line
// misses every tier — the row stands. Same-line legacy parrots are
// still suppressed by the path+line tier (round-3 tests).
func TestALegacySidecarShiftedParrotStillResurrects(t *testing.T) {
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
	var standing *domainreview.Finding
	for i := range parsed.Findings {
		if !domainreview.IsDismissed(parsed.Findings[i]) && parsed.Findings[i].Causal {
			standing = &parsed.Findings[i]
		}
	}
	if parsed.Verdict != domainreview.ChangesRequested || standing == nil || standing.Line != 4 {
		t.Fatalf("verdict = %q, findings = %+v, want the legacy residual: shifted row standing causal", parsed.Verdict, parsed.Findings)
	}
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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":2,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:2"],"why":"a.go:2 el turno se pierde"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(successorTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: the shifted parrot resurrect­ed after the prune", parsed.Verdict, parsed.Findings)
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
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":4,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:4"],"why":"el turno se pierde: a.go \"+fragmento fresco del diff\""}]}`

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
