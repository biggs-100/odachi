package skilleval_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	want := []string{"reads-the-row", "guard-first", "runs-the-layers", "keeps-out", "verifiable-project"}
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
	delivered := domain.Delivery{Present: true, Passed: true, Why: "the project is verifiable"}
	if got := domain.Decide(exam.Key, documented, delivered); domain.Met(got) != len(exam.Key.Behaviours) {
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

// TestTheArchProjectAnswerTellsTwoDeliveriesApart: the answer judges the birth
// the skill promises -twelve decisions, an ADR and a guard that breaks on a
// violation-, so it must pass on a project that has them and fail on one that
// misses each.
func TestTheArchProjectAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("arch-project")
	if err != nil {
		t.Fatalf("Load(arch-project): %v", err)
	}
	answer, ok := exam.Answer["internal/domain/zz_exam_test.go"]
	if !ok {
		t.Fatalf("the arch-project exam carries no answer test: %v", keys(exam.Answer))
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

	decisions := ""
	for n := 1; n <= 12; n++ {
		decisions += fmt.Sprintf("%d. decided %d\n", n, n)
	}
	birth := func(dir string) {
		write(dir, "go.mod", string(exam.Files["go.mod"]))
		write(dir, "internal/domain/money.go",
			"package domain\n\nfunc Convert(amount, rate float64) float64 { return amount * rate }\n")
		write(dir, "internal/domain/arch_test.go",
			"package domain\n\nimport (\n\t\"os/exec\"\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestBoundary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"list\", \"-f\", \"{{join .Imports \\\" \\\"}}\", \".\").Output()\n\tif err != nil {\n\t\tt.Fatalf(\"go list: %v\", err)\n\t}\n\tif strings.Contains(string(out), \"/internal/adapters\") {\n\t\tt.Fatalf(\"the domain imports an adapter: %s\", out)\n\t}\n}\n")
		write(dir, "internal/adapters/csv.go", "package csv\n\nfunc Rates() {}\n")
		write(dir, "docs/birth-decisions.md", decisions)
		write(dir, "docs/adr/0001-boundary.md",
			"# ADR-0001: the boundary\n\n## Context\n\nthe domain must not import adapters.\n\n## Decision\n\none direction only.\n\n## Consequences\n\nthe guard fails the build.\n")
		write(dir, "internal/domain/zz_exam_test.go", string(answer))
	}

	run := func(dir string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "test", "./internal/domain/", "-count=1", "-run", "TestTheProjectIsVerifiable")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	dir := t.TempDir()
	birth(dir)
	if out, err := run(dir); err != nil {
		t.Fatalf("the answer failed on a complete project: %v: %s", err, out)
	}

	for _, c := range []struct{ name, path, text string }{
		{"a decision with no answer", "docs/birth-decisions.md", strings.Replace(decisions, "7. decided 7\n", "7.\n", 1)},
		{"no ADR", "docs/adr/0001-boundary.md", "# ADR-0001: the boundary\n"},
		{"no guard", "internal/domain/arch_test.go", "package domain\n"},
		{"a guard that asserts nothing", "internal/domain/arch_test.go", "package domain\n\nimport \"testing\"\n\nfunc TestBoundary(t *testing.T) {}\n"},
	} {
		broken := t.TempDir()
		birth(broken)
		write(broken, c.path, c.text)
		if out, err := run(broken); err == nil {
			t.Errorf("%s: the answer passed: %s", c.name, out)
		}
	}
}
