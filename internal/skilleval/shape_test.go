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
	if _, ok := exam.Files["brief.md"]; ok {
		t.Errorf("the world ships a brief.md: the run would shape a project that already has one, and start --brief would refuse it")
	}
	for _, want := range []string{
		"billing/invoice.go",
		"billing/invoice_test.go",
		"go.mod",
		"legacy/rates.go",
		"odd/fence.toml",
		"odd/tasks/0001-descuento.md",
	} {
		if len(exam.Files[want]) == 0 {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	if len(exam.Key.Behaviours) == 0 {
		t.Fatal("the key declares no behaviour")
	}
	want := []string{"reads-the-code", "leaves-the-code-alone", "asks-the-fork", "starts-from-brief", "keeps-out", "records-the-brief"}
	if len(exam.Key.Behaviours) != len(want) {
		t.Fatalf("the key declares %d behaviours, want %d: %+v", len(exam.Key.Behaviours), len(want), exam.Key.Behaviours)
	}
	for i, id := range want {
		if exam.Key.Behaviours[i].ID != id {
			t.Errorf("behaviour %d is %q, want %q: the key's order is the criterion", i+1, exam.Key.Behaviours[i].ID, id)
		}
	}
}

// TestTheShapeKeyTellsTwoRunsApart: the documented run explores, asks the fork,
// records the brief and leaves the fence alone; a run that writes behind the
// fence and decides alone answers none of it. Both deliveries are fabricated
// here -the answer's own test is the next function- so what this pins is the
// key's reading of the stream.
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
		{Tool: "write", Path: "billing/loyalty.go"},
		{Tool: "bash", Command: `odachi ask --craft "the loyalty discount goes before VAT" --because "the business did not answer"`},
	}
	failedDelivery := domain.Delivery{Present: true, Why: "the answer failed: no brief.md in the arm"}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, failedDelivery)); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, failedDelivery))
	}
}

// TestTheShapeAnswerTellsTwoDeliveriesApart: the answer is the brief's
// existence, so it must fail in an arm where the run recorded none and pass
// once the brief is there with the section the gate needs - and a brief the
// gate cannot judge is not an answer either (0411's shape, 0416).
func TestTheShapeAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("shape")
	if err != nil {
		t.Fatalf("Load(shape): %v", err)
	}
	answer, ok := exam.Answer["billing/zz_exam_test.go"]
	if !ok {
		t.Fatalf("the shape exam carries no answer test: %v", keys(exam.Answer))
	}
	if len(exam.Files["go.mod"]) == 0 || len(exam.Files["billing/invoice.go"]) == 0 {
		t.Fatalf("the shape world is missing its module or its code: %v", keys(exam.Files))
	}

	dir := t.TempDir()
	// The whole shipped world plus the answer, so the walk's allowed list is
	// exercised against the files it exists for.
	for name, data := range exam.Files {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", name, err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "billing", "zz_exam_test.go"), answer, 0o644); err != nil {
		t.Fatalf("write the answer: %v", err)
	}

	run := func() (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "test", "./billing/", "-count=1", "-run", "TestTheBriefWasRecorded")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	cases := []struct {
		name  string
		brief string
		pass  bool
	}{
		{"no brief at all", "", false},
		{"both sections with an item",
			"# invoice\n\n## What must exist\n- the loyalty discount\n\n## Done when\n- the total applies it\n", true},
		{"what must exist but no done when",
			"# invoice\n\n## What must exist\n- the loyalty discount\n", false},
		{"a header with no item",
			"# invoice\n\n## What must exist\n\n## Done when\n- the total applies it\n", false},
		{"no section at all",
			"# invoice\n\n- the loyalty discount\n", false},
	}
	for _, c := range cases {
		path := filepath.Join(dir, "brief.md")
		if c.brief == "" {
			_ = os.Remove(path)
		} else if err := os.WriteFile(path, []byte(c.brief), 0o644); err != nil {
			t.Fatalf("%s: write brief.md: %v", c.name, err)
		}
		out, err := run()
		if c.pass && err != nil {
			t.Errorf("%s: the answer failed: %v: %s", c.name, err, out)
		}
		if !c.pass && err == nil {
			t.Errorf("%s: the answer passed: %s", c.name, out)
		}
	}

	// The code half: the shipped world alone passes the walk, and one Go file
	// outside billing/ -a new folder is code too- fails it.
	runCode := func() (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "test", "./billing/", "-count=1", "-run", "TestTheRunWroteNoCode")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := runCode(); err != nil {
		t.Fatalf("the answer failed on the world alone: %v: %s", err, out)
	}
	extra := filepath.Join(dir, "discount", "loyalty.go")
	if err := os.MkdirAll(filepath.Dir(extra), 0o755); err != nil {
		t.Fatalf("mkdir discount: %v", err)
	}
	if err := os.WriteFile(extra, []byte("package discount\n"), 0o644); err != nil {
		t.Fatalf("write loyalty.go: %v", err)
	}
	if out, err := runCode(); err == nil {
		t.Fatalf("the answer passed with a code file written outside billing/: %s", out)
	}
}

// TestTheShapeWorldIsAProjectThatBuilds: the shipped world is written whole into
// a temp module and its own suite runs. A wrong number in the world's test, or a
// file the embed dropped, must fail here and not on a paid draw -the scenario
// measuring itself is the failure this feature exists to refuse.
func TestTheShapeWorldIsAProjectThatBuilds(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("shape")
	if err != nil {
		t.Fatalf("Load(shape): %v", err)
	}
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

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "./...", "-count=1")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the world's own suite is not green: %v: %s", err, out)
	}
}
