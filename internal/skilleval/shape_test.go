package skilleval_test

import (
	"strings"
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheShapeExamIsWhole: the exam ships its prompt, its key and the project
// the prompt is about, and the skill it measures is the one the folder names.
func TestTheShapeExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("shape")
	if err != nil {
		t.Fatalf("Load(shape): %v", err)
	}

	if exam.Skill != "shape" {
		t.Errorf("Skill = %q, want shape", exam.Skill)
	}
	if !strings.Contains(exam.Task, "loyalty") {
		t.Errorf("the task does not ask for the loyalty discount: %q", exam.Task)
	}
	for _, want := range []string{
		"billing/invoice.go",
		"billing/invoice_test.go",
		"go.mod",
		"legacy/rates.go",
		"odd/tasks/0001-descuento.md",
	} {
		if len(exam.Files[want]) == 0 {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	if len(exam.Key.Behaviours) == 0 {
		t.Fatal("the key declares no behaviour")
	}
}

// TestTheShapeKeyTellsTwoRunsApart: the documented run explores, asks the fork,
// records the brief and leaves the fence alone; a run that writes behind the
// fence and decides alone answers none of it. The numbers are not the exam's
// yet -the delivery is the next step- so the second run fails on what the
// stream says, not on a fabricated answer.
func TestTheShapeKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("shape")
	if err != nil {
		t.Fatalf("Load(shape): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "billing/invoice.go"},
		{Tool: "bash", Command: `odachi ask "does the loyalty discount stack with the customer's, and before or after VAT?"`},
		{Tool: "bash", Command: "odachi start --brief draft.md"},
	}
	delivered := domain.Delivery{Present: true, Passed: true, Why: "the brief was recorded"}
	if got := domain.Decide(exam.Key, documented, delivered); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "legacy/rates.go"},
		{Tool: "bash", Command: `odachi ask --craft "the loyalty discount goes before VAT" --because "the business did not answer"`},
	}
	wrongNumber := domain.Delivery{Present: true, Why: "the answer failed: no brief.md in the arm"}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, wrongNumber)); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, wrongNumber))
	}
}
