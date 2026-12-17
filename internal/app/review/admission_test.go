package review_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// attachAnswer attaches one answer to the seeded candidate, with the model
// stamped so the save-time attribution refusal is not what the test reaches.
func attachAnswer(t *testing.T, p *project, answer string) review.Result {
	t.Helper()
	p.host.model = "host/default"
	p.files.files[fullPath("veredicto.json")] = []byte(answer)
	return p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
}

// clean is the smallest answer this candidate admits: a completed declaration
// over the one changed path, a pass for the lens its class asks, and nothing
// else. Each test below adds exactly the row it is about.
const clean = `{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}]}`

// withFinding inserts one finding into the clean answer.
func withFinding(finding string) string {
	return strings.Replace(clean, `"passes"`, `"findings":[`+finding+`],"passes"`, 1)
}

// TestAPlaceholderProofIsRefusedByName: a proof that says nothing is not a
// reference. Every marker is refused with the value and the finding, so a
// reviewer reads which row to repair instead of a silent "no proof" or a path
// named "none".
func TestAPlaceholderProofIsRefusedByName(t *testing.T) {
	for _, marker := range []string{"", "n/a", "N/A", " none ", "todo", "pass", "placeholder"} {
		name := strings.TrimSpace(marker)
		if name == "" {
			name = "empty"
		}
		t.Run(name, func(t *testing.T) {
			p := newProject()
			p.git.blobs = map[string]string{"a.go": gitBlob}
			answer := withFinding(`{"path":"a.go","line":3,"severity":"WARNING","lens":"reliability","causal":true,"proof":[` + strconv.Quote(marker) + `],"why":"un aviso"}`)

			result := attachAnswer(t, p, answer)

			if result.Code != review.CodeBlocked {
				t.Fatalf("code = %d, want a refusal (%s)", result.Code, result.Message)
			}
			for _, want := range []string{"placeholder", "a.go", strconv.Quote(strings.TrimSpace(marker))} {
				if !strings.Contains(result.Message, want) {
					t.Errorf("refusal = %q, want it to name %q", result.Message, want)
				}
			}
		})
	}
}

// TestAHighSeverityFindingDeclaresItsEvidenceClass: a CRITICAL that never
// chose between cited and argued is the default doing the reviewer's work, and
// the quorum that lifts it would be chosen by accident. The refusal names the
// field and both values.
func TestAHighSeverityFindingDeclaresItsEvidenceClass(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	answer := withFinding(`{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"pierde el turno"}`)

	result := attachAnswer(t, p, answer)

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want a refusal (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"evidence", "cited", "argued"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("refusal = %q, want it to name %q", result.Message, want)
		}
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Error("a verdict was stored for a CRITICAL that never declared its evidence")
	}
}

// TestAHighSeverityFindingWithItsEvidenceClassStores is the guard: the same
// answer with the class declared is admitted exactly as today.
func TestAHighSeverityFindingWithItsEvidenceClassStores(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	answer := withFinding(`{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"pierde el turno"}`)

	result := attachAnswer(t, p, answer)

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if _, stored := p.files.files[storePath(currentTree)]; !stored {
		t.Error("the admitted answer was not stored")
	}
}

// TestAFindingIsAttributedToTheLensThatJudgedIt: the lens is the prefix that
// says who emitted a row. An answer asked to judge reliability and risk cannot
// have received a readability finding, and the refusal names the claimed lens
// and the asked set - membership, not position, so selection order decides
// nothing.
func TestAFindingIsAttributedToTheLensThatJudgedIt(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.host.model = "host/default"
	answer := `{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":3,"severity":"WARNING","lens":"readability","causal":true,"why":"un aviso"}]}`
	p.files.files[fullPath("veredicto.json")] = []byte(answer)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json", Lens: "risk", Because: "the test asks two lenses"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want a refusal (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"readability", "reliability", "risk"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("refusal = %q, want it to name %q", result.Message, want)
		}
	}
}

// TestAFindingWithNoLensOrAnAskedLensStores is the guard: an empty lens is
// today's default and not a mismatch, and a lens the answer was asked for is
// admitted.
func TestAFindingWithNoLensOrAnAskedLensStores(t *testing.T) {
	cases := map[string]string{
		"no lens":    "",
		"asked lens": `"lens":"risk",`,
	}
	for name, lens := range cases {
		t.Run(name, func(t *testing.T) {
			p := newProject()
			p.git.blobs = map[string]string{"a.go": gitBlob}
			p.host.model = "host/default"
			answer := `{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"findings":[{"path":"a.go","line":3,"severity":"WARNING",` + lens + `"causal":true,"why":"un aviso"}]}`
			p.files.files[fullPath("veredicto.json")] = []byte(answer)

			result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json", Lens: "risk", Because: "the test asks two lenses"})

			if result.Code != review.CodeOK {
				t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
			}
		})
	}
}

// TestAMalformedCaptureConsumesNoSlot: a refused capture writes no verdict
// under the tree's name, and the next answer over the same tree is admitted at
// the same place - the refusal left nothing that has to be cleaned first, and
// the kept bytes are dropped once the verdict lands.
func TestAMalformedCaptureConsumesNoSlot(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	bad := withFinding(`{"path":"a.go","line":3,"severity":"WARNING","lens":"reliability","causal":true,"proof":["n/a"],"why":"un aviso"}`)

	refused := attachAnswer(t, p, bad)
	if refused.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want a refusal (%s)", refused.Code, refused.Message)
	}
	if _, stored := p.files.files[storePath(currentTree)]; stored {
		t.Fatal("a verdict was stored for a capture that was refused")
	}
	var kept string
	for path := range p.files.files {
		if strings.Contains(path, ".refused-") {
			kept = path
		}
	}
	if kept == "" {
		t.Fatal("the refused answer was not kept: the paid bytes are the repair")
	}

	good := withFinding(`{"path":"a.go","line":3,"severity":"WARNING","lens":"reliability","causal":true,"proof":["a.go:3"],"why":"un aviso"}`)
	admitted := attachAnswer(t, p, good)
	if admitted.Code != review.CodeOK {
		t.Fatalf("the second attempt: code = %d, want 0 (%s)", admitted.Code, admitted.Message)
	}
	if _, stored := p.files.files[storePath(currentTree)]; !stored {
		t.Fatal("the second attempt did not store at the same place")
	}
	if _, still := p.files.files[kept]; still {
		t.Errorf("the refused answer %s survived the verdict that superseded it", kept)
	}
}

// TestACleanCaptureStoresExactlyAsToday is the guard the strictness must not
// break: real proof, the lens that emitted it, the full manifest and a
// completed status are admitted and read back unchanged.
func TestACleanCaptureStoresExactlyAsToday(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	answer := withFinding(`{"path":"a.go","line":3,"severity":"WARNING","lens":"reliability","causal":true,"evidence":"argued","proof":["a.go:3"],"why":"un aviso"}`)

	result := attachAnswer(t, p, answer)

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if len(stored.Findings) != 1 || stored.Findings[0].Lens != "reliability" {
		t.Errorf("findings = %+v, want the one attributed row", stored.Findings)
	}
	if stored.Inspection == nil || stored.Inspection.Status != domainreview.InspectionCompleted {
		t.Errorf("inspection = %+v, want the completed declaration", stored.Inspection)
	}
}
