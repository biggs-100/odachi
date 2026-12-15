package taskdoc_test

import (
	"reflect"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// TestReopenSpecUnchecksOnlyTheStepsThatCiteIt: a change to S2 reopens the
// done steps that cite S2 and drops their marks; steps citing other specs
// and steps citing none keep their done state and their trees.
func TestReopenSpecUnchecksOnlyTheStepsThatCiteIt(t *testing.T) {
	doc := canonical(t,
		taskdoc.Step{ID: "T1", Text: "uno", Specs: []string{"S1"}, Done: true, Commit: "tree:aaa"},
		taskdoc.Step{ID: "T2", Text: "dos", Specs: []string{"S2", "S3"}, Done: true, Commit: "tree:bbb"},
		taskdoc.Step{ID: "T3", Text: "tres", Done: true, Commit: "tree:ccc"},
		taskdoc.Step{ID: "T4", Text: "cuatro", Specs: []string{"S2"}},
	)

	grown, reopened := doc.ReopenSpec("s2")

	if want := []string{"T2"}; !reflect.DeepEqual(reopened, want) {
		t.Fatalf("reopened = %v, want %v", reopened, want)
	}
	if grown.Steps[1].Done || grown.Steps[1].Commit != "" {
		t.Errorf("T2 = %+v, want it open and with no mark", grown.Steps[1])
	}
	if !grown.Steps[0].Done || grown.Steps[0].Commit != "tree:aaa" {
		t.Errorf("T1 = %+v, want it untouched: it cites S1", grown.Steps[0])
	}
	if !grown.Steps[2].Done || grown.Steps[2].Commit != "tree:ccc" {
		t.Errorf("T3 = %+v, want it untouched: it cites no spec", grown.Steps[2])
	}
	if round := taskdoc.Parse(grown.Render()); !reflect.DeepEqual(round, grown) {
		t.Errorf("round-trip changed the document:\n got %+v\nwant %+v", round, grown)
	}
}

// TestAChangeLineCanNameASpec: the history line ask writes for a spec
// change parses back as a change event naming the spec.
func TestAChangeLineCanNameASpec(t *testing.T) {
	doc := taskdoc.Parse("# demo\n\n## History\nL2 · CAMBIO S2 · \"el turno dura 45 minutos\"\n")

	events := doc.Events()
	if len(events) != 1 || events[0].Kind != taskdoc.KindChange || events[0].ID != "S2" {
		t.Fatalf("events = %+v, want one change naming S2", events)
	}
	if events[0].Text != "el turno dura 45 minutos" {
		t.Errorf("change text = %q, want the words as given", events[0].Text)
	}
}
