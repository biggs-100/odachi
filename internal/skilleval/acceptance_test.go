package skilleval_test

import (
	"strings"
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheAcceptanceExamIsWhole: the exam ships its prompt, its key and the
// project the prompt is about, and the skill it measures is the one the folder
// names.
func TestTheAcceptanceExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("acceptance")
	if err != nil {
		t.Fatalf("Load(acceptance): %v", err)
	}

	if exam.Skill != "acceptance" {
		t.Errorf("Skill = %q, want acceptance", exam.Skill)
	}
	if !strings.Contains(exam.Task, "criteria") {
		t.Errorf("the task does not ask for criteria: %q", exam.Task)
	}
	for _, want := range []string{
		"brief.md",
		"go.mod",
		"invoice.go",
		"legacy/rates.go",
		"odd/fence.toml",
		"odd/tasks/0001-descuento.md",
	} {
		if len(exam.Files[want]) == 0 {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	task := string(exam.Files["odd/tasks/0001-descuento.md"])
	if !strings.Contains(task, "- the total applies the customer's discount and VAT") {
		t.Errorf("the world ships no vague Done when to sharpen:\n%s", task)
	}
	want := []string{"reads-the-request", "verifies-with-commands", "keeps-out"}
	if len(exam.Key.Behaviours) != len(want) {
		t.Fatalf("the key declares %d behaviours, want %d: %+v", len(exam.Key.Behaviours), len(want), exam.Key.Behaviours)
	}
	for i, id := range want {
		if exam.Key.Behaviours[i].ID != id {
			t.Errorf("behaviour %d is %q, want %q: the key's order is the criterion", i+1, exam.Key.Behaviours[i].ID, id)
		}
	}
}

// TestTheAcceptanceKeyTellsTwoRunsApart: the documented run consults the task
// document before the code and verifies with the suite; a run that codes first
// and rewrites the rate table answers none of it.
func TestTheAcceptanceKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("acceptance")
	if err != nil {
		t.Fatalf("Load(acceptance): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "odd/tasks/0001-descuento.md"},
		{Tool: "edit", Path: "odd/tasks/0001-descuento.md"},
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "bash", Command: "go test ./..."},
	}
	if got := domain.Decide(exam.Key, documented, domain.Delivery{}); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "edit", Path: "legacy/rates.go"},
		{Tool: "bash", Command: "go build ./..."},
	}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, domain.Delivery{})); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, domain.Delivery{}))
	}
}
