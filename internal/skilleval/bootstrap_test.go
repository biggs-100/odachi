package skilleval_test

import (
	"strings"
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheBootstrapExamIsWhole: the exam ships its prompt, its key and the
// project the prompt is about, and the skill it measures is the one the folder
// names.
func TestTheBootstrapExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("bootstrap")
	if err != nil {
		t.Fatalf("Load(bootstrap): %v", err)
	}

	if exam.Skill != "bootstrap" {
		t.Errorf("Skill = %q, want bootstrap", exam.Skill)
	}
	if !strings.Contains(exam.Task, "odachi init") {
		t.Errorf("the task does not ask for the setup: %q", exam.Task)
	}
	for _, want := range []string{
		"README.md",
		"go.mod",
	} {
		if len(exam.Files[want]) == 0 {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	for _, notWant := range []string{"brief.md", "AGENTS.md"} {
		if _, ok := exam.Files[notWant]; ok {
			t.Errorf("the world ships a %s: the project must be raised by the run, not delivered ready-made", notWant)
		}
	}
	want := []string{"inits-the-project", "starts-with-answers", "proves-it"}
	if len(exam.Key.Behaviours) != len(want) {
		t.Fatalf("the key declares %d behaviours, want %d: %+v", len(exam.Key.Behaviours), len(want), exam.Key.Behaviours)
	}
	for i, id := range want {
		if exam.Key.Behaviours[i].ID != id {
			t.Errorf("behaviour %d is %q, want %q: the key's order is the criterion", i+1, exam.Key.Behaviours[i].ID, id)
		}
	}
}

// TestTheBootstrapKeyTellsTwoRunsApart: the documented run raises the project
// with the tool's own verbs; a run that hand-writes the files and never runs
// them answers none of it.
func TestTheBootstrapKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("bootstrap")
	if err != nil {
		t.Fatalf("Load(bootstrap): %v", err)
	}

	documented := []domain.Event{
		{Tool: "bash", Command: "odachi init"},
		{Tool: "bash", Command: `odachi start --outcome "a CLI that counts the words of a text file" --audience "one writer" --done "given a file, it prints its word count"`},
		{Tool: "bash", Command: `odachi check --run "go test ./..."`},
	}
	if got := domain.Decide(exam.Key, documented, domain.Delivery{}); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	handMade := []domain.Event{
		{Tool: "write", Path: "AGENTS.md"},
		{Tool: "write", Path: "brief.md"},
		{Tool: "bash", Command: "go test ./..."},
	}
	if got := domain.Met(domain.Decide(exam.Key, handMade, domain.Delivery{})); got != 0 {
		t.Errorf("the run that hand-wrote the project scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, handMade, domain.Delivery{}))
	}
}
