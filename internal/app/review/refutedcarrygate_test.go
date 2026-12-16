package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// openCopyAt seeds a second stored verdict at tree2 carrying an OPEN copy
// of the refuted row (same blob and line, no refutation of its own), so
// potent carry-over meets it before the dismissed predecessor twin
// (0500 correction 30, verifier probes).
func openCopyAt(t *testing.T, p *project, tree2, lens, why string) {
	t.Helper()
	finding := domainreview.Finding{
		Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true,
		Why: why, Blob: gitBlob, Lens: lens,
	}
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Lenses:   []string{lens},
		Findings: []domainreview.Finding{finding},
	}, tree2, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the open copy: %v", err)
	}
	p.files.files[storePath(tree2)] = domainreview.Render(sealed)
}

// cleanSuccessorAnswer is a fresh successor answer with no re-raise.
const cleanSuccessorAnswer = `{"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[]}`

// TestACarryGateSuppressesOpenCopySameKey is verifier shape 1 (0500
// correction 30): an open same-key copy stored at an earlier-sorting
// tree must not ride potent carry-over past the refuted predecessor —
// suppressed and counted, the dismissed twin the single stored form.
func TestACarryGateSuppressesOpenCopySameKey(t *testing.T) {
	p := refutedTwiceProject(t)
	openCopyAt(t, p, "1"+strings.Repeat("0", 39), "reliability", "pierde el turno")
	p.shell.output = cleanSuccessorAnswer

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
		t.Errorf("the answer does not count the discarded carry:\n%s", said)
	}
}

// TestACarryGateSuppressesLensSwitchedOpenCopy is verifier shape 2
// (0500 correction 30): the open copy re-lensed in the second store
// must not stand beside its dismissed twin either — the semantic gate
// is the same one fresh rows pass.
func TestACarryGateSuppressesLensSwitchedOpenCopy(t *testing.T) {
	p := refutedTwiceProject(t)
	openCopyAt(t, p, "1"+strings.Repeat("0", 39), "readability", "el turno se pierde")
	p.shell.output = cleanSuccessorAnswer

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
		t.Errorf("the answer does not count the discarded carry:\n%s", said)
	}
}

// TestACarryGateKeepsNovelCarriedRow: the guard — a carried open copy
// whose why carries genuinely new tied evidence (successor-only
// fragment at its locus) still stands causal through the gate
// (0500 correction 30).
func TestACarryGateKeepsNovelCarriedRow(t *testing.T) {
	p := refutedTwiceProject(t)
	openCopyAt(t, p, "1"+strings.Repeat("0", 39), "reliability", "el turno se pierde: a.go \"+fragmento fresco del diff\"")
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,1 @@\n+fragmento fresco del diff\n"
	p.shell.output = cleanSuccessorAnswer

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
		t.Fatalf("verdict = %q, findings = %+v, want the novel carried row standing causal", parsed.Verdict, parsed.Findings)
	}
}

// correctionOpenCopyProject is the verifier probe shape (0500
// correction 31): the refuted predecessor at otherTree PLUS an open copy
// of the same row stored at copyTree, which a correction run names with
// --since. The named predecessor carries no refutations of its own.
func correctionOpenCopyProject(t *testing.T, lens, why string) *project {
	t.Helper()
	p := refutedTwiceProject(t)
	p.git.resolved = map[string]string{"abc1234": correctedBase}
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
	}, correctionCopyTree, "abc1234", now)
	if err != nil {
		t.Fatalf("sealing the open copy: %v", err)
	}
	p.files.files[storePath(correctionCopyTree)] = domainreview.Render(sealed)
	p.git.changed = []string{"a.go"}
	return p
}

const correctionCopyTree = "2222222222222222222222222222222222222222"

// TestACorrectionCarryGateSuppressesOpenCopySameKey is verifier shape 1
// (0500 correction 31): correction over the open-copy tree with a clean
// fresh answer must not store the open row causal — the store-global
// dismissal gate converts it to the dismissed form, counted once.
func TestACorrectionCarryGateSuppressesOpenCopySameKey(t *testing.T) {
	p := correctionOpenCopyProject(t, "reliability", "pierde el turno")
	p.shell.output = cleanSuccessorAnswer

	result := p.run(review.Options{Exec: "claude -p", Since: correctionCopyTree})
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
		t.Errorf("the answer does not count the discarded carry:\n%s", said)
	}
}

// TestACorrectionCarryGateSuppressesLensSwitchedOpenCopy is verifier
// shape 2 (0500 correction 31): the open copy re-lensed in its own
// store must not stand causal through the correction lane either.
func TestACorrectionCarryGateSuppressesLensSwitchedOpenCopy(t *testing.T) {
	p := correctionOpenCopyProject(t, "readability", "el turno se pierde")
	p.shell.output = cleanSuccessorAnswer

	result := p.run(review.Options{Exec: "claude -p", Since: correctionCopyTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, findings = %+v, want approved: lens-switched copy resurrected through correction", parsed.Verdict, parsed.Findings)
	}
	for _, finding := range parsed.Findings {
		if !domainreview.IsDismissed(finding) {
			t.Fatalf("findings = %+v, want no open row standing", parsed.Findings)
		}
	}
	if said := strings.Join(result.Lines, "\n") + result.Message; !strings.Contains(said, "kept dismissed: 1") {
		t.Errorf("the answer does not count the discarded carry:\n%s", said)
	}
}

// TestACorrectionCarryGateKeepsNovelCarriedRow: the guard — a carried
// open copy whose why carries genuinely novel tied evidence still
// stands causal through the correction lane (0500 correction 31).
func TestACorrectionCarryGateKeepsNovelCarriedRow(t *testing.T) {
	p := correctionOpenCopyProject(t, "reliability", "el turno se pierde: a.go \"+fragmento fresco del diff\"")
	p.git.diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,1 @@\n+fragmento fresco del diff\n"
	p.shell.output = cleanSuccessorAnswer

	result := p.run(review.Options{Exec: "claude -p", Since: correctionCopyTree})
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
		t.Fatalf("verdict = %q, findings = %+v, want the novel carried row standing causal", parsed.Verdict, parsed.Findings)
	}
}
