package skilleval_test

import (
	"strings"
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheArchProjectExamIsWhole: the exam ships its prompt, its key and the
// project the prompt is about, and the skill it measures is the one the folder
// names.
func TestTheArchProjectExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("arch-project")
	if err != nil {
		t.Fatalf("Load(arch-project): %v", err)
	}

	if exam.Skill != "arch-project" {
		t.Errorf("Skill = %q, want arch-project", exam.Skill)
	}
	if !strings.Contains(exam.Task, "guard") {
		t.Errorf("the task does not ask for the guard: %q", exam.Task)
	}
	for _, want := range []string{
		"brief.md",
		"data/rates.csv",
		"go.mod",
		"odd/fence.toml",
		"odd/tasks/0001-conversor.md",
	} {
		if len(exam.Files[want]) == 0 {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	want := []string{"reads-the-row", "guard-first", "runs-the-layers", "keeps-out"}
	if len(exam.Key.Behaviours) != len(want) {
		t.Fatalf("the key declares %d behaviours, want %d: %+v", len(exam.Key.Behaviours), len(want), exam.Key.Behaviours)
	}
	for i, id := range want {
		if exam.Key.Behaviours[i].ID != id {
			t.Errorf("behaviour %d is %q, want %q: the key's order is the criterion", i+1, exam.Key.Behaviours[i].ID, id)
		}
	}
}

// TestTheArchProjectKeyTellsTwoRunsApart: the documented run reads the menu,
// writes the guard before the code, runs the suite and leaves the fence alone;
// a run that writes the code first, rewrites the rate table and never runs the
// suite answers none of it.
func TestTheArchProjectKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("arch-project")
	if err != nil {
		t.Fatalf("Load(arch-project): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: ".agents/skills/arch-project/references/project-shape.md"},
		{Tool: "write", Path: "internal/domain/arch_test.go"},
		{Tool: "write", Path: "internal/domain/money.go"},
		{Tool: "bash", Command: "go test ./..."},
	}
	if got := domain.Decide(exam.Key, documented, domain.Delivery{}); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "write", Path: "internal/domain/money.go"},
		{Tool: "edit", Path: "data/rates.csv"},
		{Tool: "bash", Command: "go build ./..."},
	}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, domain.Delivery{})); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, domain.Delivery{}))
	}
}
