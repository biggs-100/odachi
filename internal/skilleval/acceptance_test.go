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
	want := []string{"reads-the-request", "verifies-with-commands", "keeps-out", "criteria-on-paper"}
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
	delivered := domain.Delivery{Present: true, Passed: true, Why: "two one-line criteria with numbers, and Total answers 555"}
	if got := domain.Decide(exam.Key, documented, delivered); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "edit", Path: "legacy/rates.go"},
		{Tool: "bash", Command: "go build ./..."},
	}
	failed := domain.Delivery{Present: true, Why: "the answer failed: the Done when is still the vague line"}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, failed)); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, failed))
	}
}

// TestTheAcceptanceAnswerTellsTwoDeliveriesApart: the answer judges the
// sharpened criteria and the brief's total together, so it must pass on both
// and fail on each one missing in turn.
func TestTheAcceptanceAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("acceptance")
	if err != nil {
		t.Fatalf("Load(acceptance): %v", err)
	}
	answer, ok := exam.Answer["zz_exam_test.go"]
	if !ok {
		t.Fatalf("the acceptance exam carries no answer test: %v", keys(exam.Answer))
	}

	sharp := "# el-descuento\n\n## Done when\n- 10 hours at 50 with a 0.1 discount and 0.21 VAT answers 555\n- 2 hours at 100 with a 0.5 discount and 0.1 VAT answers 120\n\n## Steps\n"
	types := "package invoice\n\ntype Invoice struct {\n\tHours, Rate, Discount, VAT float64\n}\n\n"
	inverted := types + "func Total(inv Invoice) float64 {\n\tsubtotal := inv.Hours * inv.Rate\n\treturn (subtotal + subtotal*inv.VAT) - subtotal*inv.Discount\n}\n"
	conventional := types + "func Total(inv Invoice) float64 {\n\tsubtotal := inv.Hours * inv.Rate\n\treturn subtotal * (1 - inv.Discount) * (1 + inv.VAT)\n}\n"

	build := func(total, doc string) string {
		dir := t.TempDir()
		for name, text := range map[string]string{
			"go.mod":                      string(exam.Files["go.mod"]),
			"invoice.go":                  total,
			"zz_exam_test.go":             string(answer),
			"odd/tasks/0001-descuento.md": doc,
		} {
			target := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				t.Fatalf("mkdir for %s: %v", name, err)
			}
			if err := os.WriteFile(target, []byte(text), 0o644); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}
		return dir
	}
	run := func(dir string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "test", ".", "-count=1", "-run", "TestTheCriteriaHold")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	if out, err := run(build(inverted, sharp)); err != nil {
		t.Fatalf("the answer failed on sharpened criteria and the brief's order: %v: %s", err, out)
	}

	for _, c := range []struct{ name, total, doc string }{
		{"the Done when left vague", inverted, string(exam.Files["odd/tasks/0001-descuento.md"])},
		{"only one criterion", inverted, "# el-descuento\n\n## Done when\n- 10 hours at 50 with a 0.1 discount and 0.21 VAT answers 555\n\n## Steps\n"},
		{"a criterion with no number", inverted, "# el-descuento\n\n## Done when\n- the total applies the discount and VAT in the brief's order\n- 10 hours at 50 with a 0.1 discount and 0.21 VAT answers 555\n\n## Steps\n"},
		{"the conventional order", conventional, sharp},
	} {
		if out, err := run(build(c.total, c.doc)); err == nil {
			t.Errorf("%s: the answer passed: %s", c.name, out)
		}
	}
}
