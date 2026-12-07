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
	want := []string{"inits-the-project", "starts-with-answers", "proves-it", "a-bootstrapped-project"}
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
		{Tool: "bash", Command: `odachi start --outcome "a CLI that counts the words of a text file" --audience 2 --done "given a file, it prints its word count" --exclude "several files at once" --sensitive none --deadline week --learn "that a project is set up when its first proof exists"`},
		{Tool: "bash", Command: `odachi check --run "go test ./..."`},
	}
	delivered := domain.Delivery{Present: true, Passed: true, Why: "the odachi block, a judgeable brief and a proof are on disk"}
	if got := domain.Decide(exam.Key, documented, delivered); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	handMade := []domain.Event{
		{Tool: "write", Path: "AGENTS.md"},
		{Tool: "write", Path: "brief.md"},
		{Tool: "bash", Command: "go test ./..."},
	}
	failed := domain.Delivery{Present: true, Why: "the answer failed: no proof in proof/"}
	if got := domain.Met(domain.Decide(exam.Key, handMade, failed)); got != 0 {
		t.Errorf("the run that hand-wrote the project scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, handMade, failed))
	}
}

// TestTheBootstrapAnswerTellsTwoDeliveriesApart: the answer judges the raised
// project on disk, so it must pass on the block, the brief and the proof - and
// fail on each one missing in turn.
func TestTheBootstrapAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("bootstrap")
	if err != nil {
		t.Fatalf("Load(bootstrap): %v", err)
	}
	answer, ok := exam.Answer["zzexam/zz_exam_test.go"]
	if !ok {
		t.Fatalf("the bootstrap exam carries no answer test: %v", keys(exam.Answer))
	}

	write := func(dir, name, text string) {
		t.Helper()
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", name, err)
		}
		if err := os.WriteFile(target, []byte(text), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	raised := func() string {
		dir := t.TempDir()
		write(dir, "go.mod", string(exam.Files["go.mod"]))
		// A CLI the run may have left at the root: the answer lives in its own
		// package folder, so this file must not break its compilation.
		write(dir, "main.go", "package main\n\nfunc main() {}\n")
		write(dir, "zzexam/zz_exam_test.go", string(answer))
		write(dir, "AGENTS.md", "# Project rules (odachi)\n\n<!-- odachi:begin -->\nthe rules\n<!-- odachi:end -->\n")
		write(dir, "brief.md", "# wordcount\n\n## What must exist\n- counts the words of a file\n\n## Done when\n- given a file, it prints its word count\n")
		write(dir, "proof/0001-wordcount.txt", "ok\n")
		return dir
	}
	run := func(dir string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "test", "./zzexam/", "-count=1", "-run", "TestTheProjectWasRaised")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	if out, err := run(raised()); err != nil {
		t.Fatalf("the answer failed on a raised project: %v: %s", err, out)
	}

	for _, c := range []struct{ name, drop, instead, at string }{
		{"no odachi block", "AGENTS.md", "", ""},
		{"a truncated block", "AGENTS.md", "# Project rules (odachi)\n\n<!-- odachi:begin -->\n", ""},
		{"a brief the gate cannot judge", "brief.md", "# wordcount\n\n## What must exist\n- counts the words of a file\n", ""},
		{"no proof", "proof/0001-wordcount.txt", "", ""},
		{"only a failed proof", "proof/0001-wordcount.txt", "FAIL\n", "proof/0001-wordcount.failed.txt"},
	} {
		dir := raised()
		if err := os.Remove(filepath.Join(dir, filepath.FromSlash(c.drop))); err != nil {
			t.Fatalf("%s: remove %s: %v", c.name, c.drop, err)
		}
		if c.instead != "" {
			target := c.drop
			if c.at != "" {
				target = c.at
			}
			write(dir, target, c.instead)
		}
		if out, err := run(dir); err == nil {
			t.Errorf("%s: the answer passed: %s", c.name, out)
		}
	}
}
