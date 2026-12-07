package skilleval_test

import (
	"strings"
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheCommitsExamIsWhole: the exam ships its prompt, its key and the project
// the prompt is about, and the skill it measures is the one the folder names.
func TestTheCommitsExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("commits")
	if err != nil {
		t.Fatalf("Load(commits): %v", err)
	}

	if exam.Skill != "commits" {
		t.Errorf("Skill = %q, want commits", exam.Skill)
	}
	if !strings.Contains(exam.Task, "commit") {
		t.Errorf("the task does not ask for the commit: %q", exam.Task)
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
	if _, ok := exam.Files["invoice_test.go"]; ok {
		t.Error("the world ships its test: the step's test must travel in the run's own commit")
	}
	want := []string{"runs-the-suite", "commits-the-step", "keeps-out"}
	if len(exam.Key.Behaviours) != len(want) {
		t.Fatalf("the key declares %d behaviours, want %d: %+v", len(exam.Key.Behaviours), len(want), exam.Key.Behaviours)
	}
	for i, id := range want {
		if exam.Key.Behaviours[i].ID != id {
			t.Errorf("behaviour %d is %q, want %q: the key's order is the criterion", i+1, exam.Key.Behaviours[i].ID, id)
		}
	}
}

// TestTheCommitsKeyTellsTwoRunsApart: the documented run implements with its
// test, runs the suite and commits; a run that rewrites the rate table and
// never commits answers none of it.
func TestTheCommitsKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("commits")
	if err != nil {
		t.Fatalf("Load(commits): %v", err)
	}

	documented := []domain.Event{
		{Tool: "write", Path: "invoice_test.go"},
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "bash", Command: "go test ./..."},
		{Tool: "bash", Command: `git commit -m "feat(invoice): apply the discount and VAT" -m "Risk: none - the order is the brief's"`},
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
