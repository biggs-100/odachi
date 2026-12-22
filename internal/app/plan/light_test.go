package plan_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// lightSeed is a one-line feature: one quoted requirement and the step that
// carries the same words.
func lightSeed(t *testing.T) *fakeFiles {
	t.Helper()
	doc := taskdoc.TaskDoc{
		Title:        "saludo",
		Light:        true,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "el saludo dice la versión"}},
	}
	grown, err := doc.AddStep("el saludo dice la versión", "R1")
	if err != nil {
		t.Fatalf("build the light document: %v", err)
	}
	return newFakeFiles(map[string]string{taskPath: grown.Render()})
}

// TestPlanRefusesASecondStepOnALightFeature: the lane is one line. A second step
// is the signal that the change does not fit it, and the way out is a brief, not
// a document that grows while the line still says it is light.
func TestPlanRefusesASecondStepOnALightFeature(t *testing.T) {
	files := lightSeed(t)
	before := files.content(t)

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "otro paso"}, files))

	for _, want := range []string{"light", "start"} {
		if !strings.Contains(message, want) {
			t.Errorf("message %q does not name %s", message, want)
		}
	}
	if after := files.content(t); after != before {
		t.Errorf("a refused step changed the document:\n%s", after)
	}
}

// TestPlanReRecordsALightFeaturesStep: after a review finding the fix has no
// second step to live in, so the one step is re-recorded with the corrected
// tree, and the history keeps the tree it had.
func TestPlanReRecordsALightFeaturesStep(t *testing.T) {
	files := lightSeed(t)
	if first := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Commit: "cafe123"}, files); first.Code != plan.CodeOK {
		t.Fatalf("the first close: %s", first.Message)
	}

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Commit: "beef456"}, files)
	if res.Code != plan.CodeOK {
		t.Fatalf("the correction = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	doc := taskdoc.Parse(files.content(t))
	if len(doc.Steps) != 1 {
		t.Fatalf("steps = %d, want the lane's one step", len(doc.Steps))
	}
	if doc.Steps[0].Commit != "beef456" {
		t.Errorf("T1 carries %q, want the corrected tree", doc.Steps[0].Commit)
	}
	if len(doc.History) == 0 || !strings.Contains(doc.History[len(doc.History)-1], "cafe123") {
		t.Errorf("history = %v, want a line naming the tree it had", doc.History)
	}
}

// TestPlanStillClosesALightFeature: the refusal is about opening a second step.
// Closing the only one is how the lane ships.
func TestPlanStillClosesALightFeature(t *testing.T) {
	files := lightSeed(t)

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Commit: "cafe123"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	step := taskdoc.Parse(files.content(t)).Steps[0]
	if !step.Done || step.Commit != "cafe123" {
		t.Errorf("T1 = %+v, want it closed with its mark", step)
	}
}
