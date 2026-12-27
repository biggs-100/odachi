package plan_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// unmarked is a project whose only step is done and carries no mark: the state
// 0163's T2 was left in when the worktree was dirty.
func unmarked(t *testing.T) *fakeFiles {
	t.Helper()
	doc := taskdoc.TaskDoc{
		Title:        "reserva-de-turno",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"Reservo un turno y aparece en la agenda (R1)"},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "horario libre u ocupado", Requirement: "R1", Done: true},
		},
		History: []string{`L1 · "reservar turnos"`},
	}
	return newFakeFiles(map[string]string{taskPath: doc.Render()})
}

// TestPlanRecordsAMarkAFinishedStepWasMissing: a record nobody can repair is a
// hole. The step stays done and gets the bytes it produced.
func TestPlanRecordsAMarkAFinishedStepWasMissing(t *testing.T) {
	files := unmarked(t)

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Commit: "cafe123"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, "cafe123") {
		t.Errorf("message %q does not name the mark it recorded", res.Message)
	}
	step := taskdoc.Parse(files.content(t)).Steps[0]
	if !step.Done {
		t.Error("Done = false, want true: repairing a mark does not reopen the step")
	}
	if step.Commit != "cafe123" {
		t.Errorf("Commit = %q, want cafe123", step.Commit)
	}
	if len(files.wrote) != 1 {
		t.Errorf("wrote %v, want one write", files.wrote)
	}
}

// TestPlanSaysHowToRecordAMarkItCouldNot: with no --commit the tool records
// nothing and names the flag, because silence is the dead end this feature
// closes.
func TestPlanSaysHowToRecordAMarkItCouldNot(t *testing.T) {
	files := unmarked(t)

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, "--commit") {
		t.Errorf("message %q does not name --commit", res.Message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a step with no mark and no commit wrote %v", files.wrote)
	}
}

// TestPlanUpdatesAMarkedStepsTreeAndKeepsHistory: a review fix or a rebase
// moves the bytes a closed step produced, and the recorded tree is repaired
// idempotently while the history keeps the old one. Repeating the same commit
// is the no-op that does not write.
func TestPlanUpdatesAMarkedStepsTreeAndKeepsHistory(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Commit: "other"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	for _, want := range []string{"T1", "4a1c9f", "other"} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("Message = %q, want %q named", res.Message, want)
		}
	}
	if len(files.wrote) != 1 || len(files.backups) != 1 {
		t.Errorf("wrote %v and backed up %v, want one write and one backup", files.wrote, files.backups)
	}
	doc := taskdoc.Parse(files.content(t))
	step := doc.Steps[0]
	if !step.Done || step.Commit != "other" {
		t.Errorf("step = %+v, want done with the new mark", step)
	}
	if len(doc.History) < 2 || !strings.Contains(doc.History[len(doc.History)-1], "T1 corrected from 4a1c9f to other") {
		t.Errorf("History = %v, want an old-to-new line", doc.History)
	}

	again := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Commit: "other"}, files)
	if again.Code != plan.CodeOK {
		t.Fatalf("repeat Code = %d, want %d (message: %s)", again.Code, plan.CodeOK, again.Message)
	}
	if !strings.Contains(again.Message, "was already done") {
		t.Errorf("repeat Message = %q, want it to say was already done", again.Message)
	}
	if len(files.wrote) != 1 || len(files.backups) != 1 {
		t.Errorf("repeating the same commit wrote %v and backed up %v, want no second write", files.wrote, files.backups)
	}
}
