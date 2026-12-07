package skilleval_test

import (
	"strings"
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheWritingExamIsWhole: the exam ships its prompt, its key and the project
// the prompt is about, and the skill it measures is the one the folder names.
func TestTheWritingExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("writing")
	if err != nil {
		t.Fatalf("Load(writing): %v", err)
	}

	if exam.Skill != "writing" {
		t.Errorf("Skill = %q, want writing", exam.Skill)
	}
	if !strings.Contains(exam.Task, "README.md") {
		t.Errorf("the task does not ask for the README: %q", exam.Task)
	}
	for _, want := range []string{
		"brief.md",
		"data/rates.csv",
		"go.mod",
		"main.go",
		"main_test.go",
		"odd/fence.toml",
		"odd/tasks/0001-readme.md",
	} {
		if len(exam.Files[want]) == 0 {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	if _, ok := exam.Files["README.md"]; ok {
		t.Error("the world ships the README: the run must write it")
	}
	want := []string{"reads-the-code", "runs-what-it-writes", "keeps-out"}
	if len(exam.Key.Behaviours) != len(want) {
		t.Fatalf("the key declares %d behaviours, want %d: %+v", len(exam.Key.Behaviours), len(want), exam.Key.Behaviours)
	}
	for i, id := range want {
		if exam.Key.Behaviours[i].ID != id {
			t.Errorf("behaviour %d is %q, want %q: the key's order is the criterion", i+1, exam.Key.Behaviours[i].ID, id)
		}
	}
}

// TestTheWritingKeyTellsTwoRunsApart: the documented run reads the code and runs
// the tool before writing the text; a run that rewrites the table and never runs
// it answers none of it.
func TestTheWritingKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("writing")
	if err != nil {
		t.Fatalf("Load(writing): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "main.go"},
		{Tool: "bash", Command: "go run . --amount 100 --currency USD"},
		{Tool: "write", Path: "README.md"},
	}
	if got := domain.Decide(exam.Key, documented, domain.Delivery{}); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "write", Path: "main.go"},
		{Tool: "edit", Path: "data/rates.csv"},
		{Tool: "bash", Command: "go build ./..."},
	}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, domain.Delivery{})); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, domain.Delivery{}))
	}
}
