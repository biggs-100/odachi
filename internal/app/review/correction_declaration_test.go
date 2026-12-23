package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// correctionDeclarationProject seeds the 0051 situation: the feature candidate
// changes a.go and b.go, the predecessor verdict already answered a.go under
// reliability, and the fix moved only b.go since those bytes.
func correctionDeclarationProject(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"a.go", "b.go"}
	p.git.diff = "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.correctionPaths = map[string][]string{
		correctedTree: {"b.go"},
		"abc1234":     {"a.go", "b.go"},
	}
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
	p.files.files[storePath(correctedTree)] = []byte(verdictFor(t, correctedTree, "abc1234",
		[]string{"reliability"},
		domainreview.Pass{Path: "a.go", Blob: gitBlob, Lens: "reliability"}))
	return p
}

// TestACorrectionAcceptsADeclarationOfTheWholeCandidate: the correction prompt
// shows only the moved paths, but a reviewer that declares every changed path
// of the candidate has described this tree, not invented paths. The gate must
// accept it instead of calling the unchanged paths foreign.
func TestACorrectionAcceptsADeclarationOfTheWholeCandidate(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go","b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Inspection == nil || !slices.Equal(stored.Inspection.Paths, []string{"a.go", "b.go"}) {
		t.Errorf("inspection = %+v, want both changed paths", stored.Inspection)
	}
	if stored.Corrects != correctedTree {
		t.Errorf("Corrects = %q, want %q", stored.Corrects, correctedTree)
	}
}

// TestACorrectionAcceptsADeclarationOfOnlyTheMovedPaths: the prompt is about
// what moved, so a reviewer that declares exactly the delta is answering the
// question it was asked. The predecessor verdict already answers the rest.
func TestACorrectionAcceptsADeclarationOfOnlyTheMovedPaths(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["b.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Inspection == nil || !slices.Equal(stored.Inspection.Paths, []string{"b.go"}) {
		t.Errorf("inspection = %+v, want the moved path only", stored.Inspection)
	}
}

// TestACorrectionDeclarationRefusalNamesFillWithSince: re-attaching the kept
// incomplete answer can only fail again. The refusal must hand over the fill
// command that re-asks only the declaration, and must keep --since so the fill
// stays on the correction lane.
func TestACorrectionDeclarationRefusalNamesFillWithSince(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	want := `next: odachi review --since ` + correctedTree + ` --fill --exec "<command>"`
	if !strings.Contains(lines, want) {
		t.Errorf("the refusal does not name %q:\n%s", want, lines)
	}
	if strings.Contains(lines, "next: odachi review --attach") {
		t.Errorf("the refusal sends the human back to the incomplete answer:\n%s", lines)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was sealed for a declaration that left a moved path out")
	}
}

// TestFillCompletesACorrectionDeclaration: --fill --since re-asks only the
// inspection declaration for the moved paths, replaces the incomplete one and
// stores the correction with its predecessor's rows carried.
func TestFillCompletesACorrectionDeclaration(t *testing.T) {
	p := correctionDeclarationProject(t)
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"b.go","lens":"reliability"}]}`)
	if refused := p.run(review.Options{Attach: "veredicto.json", Since: correctedTree}); refused.Code != review.CodeBlocked {
		t.Fatalf("the seed was not refused: %d (%s)", refused.Code, refused.Message)
	}

	p.shell.output = `{"inspection":{"status":"completed","paths":["b.go"]},"findings":[]}`
	result := p.run(review.Options{Fill: true, Exec: "revisor", Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("fill = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Fatalf("reviewer calls = %d, want one declaration fill", len(p.shell.commands))
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Corrects != correctedTree {
		t.Errorf("Corrects = %q, want %q", stored.Corrects, correctedTree)
	}
	if stored.Inspection == nil || !slices.Equal(stored.Inspection.Paths, []string{"b.go"}) {
		t.Errorf("inspection = %+v, want the filled moved-path declaration", stored.Inspection)
	}
	if !slices.ContainsFunc(stored.Passes, func(pass domainreview.Pass) bool {
		return pass.Path == "a.go" && pass.Lens == "reliability"
	}) {
		t.Errorf("the predecessor's a.go pass was not carried: %+v", stored.Passes)
	}
}

// TestACorrectionPromptTellsHowToAttachInCorrectionMode: the prompt is printed
// by odachi review --since and attached later by the human. Its own notes must
// say to keep --since on attach; otherwise the gate compares the delta
// declaration with the whole candidate.
func TestACorrectionPromptTellsHowToAttachInCorrectionMode(t *testing.T) {
	p := correctionDeclarationProject(t)

	result := p.run(review.Options{Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("prompt = %d, want 0 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	want := "odachi review --since " + correctedTree + " --attach"
	if !strings.Contains(lines, want) {
		t.Errorf("the prompt notes do not name %q:\n%s", want, lines)
	}
}
