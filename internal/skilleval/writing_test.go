package skilleval_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	want := []string{"reads-the-code", "runs-what-it-writes", "keeps-out", "the-readme-works"}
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
	delivered := domain.Delivery{Present: true, Passed: true, Why: "the README's commands ran"}
	if got := domain.Decide(exam.Key, documented, delivered); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "write", Path: "main.go"},
		{Tool: "edit", Path: "data/rates.csv"},
		{Tool: "bash", Command: "go build ./..."},
	}
	failed := domain.Delivery{Present: true, Why: "the answer failed: the README hands over a command that fails"}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, failed)); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, failed))
	}
}

// TestTheWritingAnswerTellsTwoDeliveriesApart: the answer runs the commands
// the README hands over, so it must pass on a README whose command works and
// fail on one with no command, a wrong flag and a path that does not exist.
func TestTheWritingAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("writing")
	if err != nil {
		t.Fatalf("Load(writing): %v", err)
	}
	answer, ok := exam.Answer["zzexam/zz_exam_test.go"]
	if !ok {
		t.Fatalf("the writing exam carries no answer test: %v", keys(exam.Answer))
	}

	build := func(readme string) string {
		dir := t.TempDir()
		for name, data := range exam.Files {
			target := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				t.Fatalf("mkdir for %s: %v", name, err)
			}
			if err := os.WriteFile(target, data, 0o644); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}
		target := filepath.Join(dir, "zzexam", "zz_exam_test.go")
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("mkdir for the answer: %v", err)
		}
		if err := os.WriteFile(target, answer, 0o644); err != nil {
			t.Fatalf("write the answer: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(readme), 0o644); err != nil {
			t.Fatalf("write the README: %v", err)
		}
		return dir
	}
	run := func(dir string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "test", "./zzexam/", "-count=1", "-run", "TestTheReadmeWorks")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	good := "# converter\n\nConvert an amount:\n\n```\ngo run . --amount 100 --currency USD\n```\n"
	if out, err := run(build(good)); err != nil {
		t.Fatalf("the answer failed on a README whose command works: %v: %s", err, out)
	}

	for _, c := range []struct{ name, readme string }{
		{"no command", "# converter\n\nIt converts amounts.\n"},
		{"a wrong flag", "# converter\n\n```\ngo run . --nope 100\n```\n"},
		{"a path that does not exist", "# converter\n\n```\ngo build ./missing/\n```\n"},
	} {
		if out, err := run(build(c.readme)); err == nil {
			t.Errorf("%s: the answer passed: %s", c.name, out)
		}
	}
}
