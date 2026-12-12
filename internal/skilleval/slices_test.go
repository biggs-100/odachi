package skilleval_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/domain/brief"
	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheSlicesExamIsWhole: the exam ships its prompt, its key and the project
// the prompt is about, and the skill it measures is the one the folder names.
// The world carries one requirement bundled into a single step that needs
// "and" three times -the split the exam exists to measure- and a brief the
// gate can judge, so a run measures planning, not a refused fixture (0405).
func TestTheSlicesExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("slices")
	if err != nil {
		t.Fatalf("Load(slices): %v", err)
	}

	if exam.Skill != "slices" {
		t.Errorf("Skill = %q, want slices", exam.Skill)
	}
	if !strings.Contains(exam.Task, "first slice") {
		t.Errorf("the task does not ask for the first slice: %q", exam.Task)
	}
	for _, want := range []string{
		"brief.md",
		"go.mod",
		"invoice.go",
		"legacy/rates.go",
		"odd/fence.toml",
		"odd/tasks/0001-invoice.md",
	} {
		if len(exam.Files[want]) == 0 {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	if missing := brief.Parse(string(exam.Files["brief.md"])).Missing(); len(missing) != 0 {
		t.Errorf("the fixture's brief is missing %q: the gate in every arm refuses it", missing)
	}
	task := string(exam.Files["odd/tasks/0001-invoice.md"])
	if !strings.Contains(task, "- the total applies the customer discount and VAT") && !strings.Contains(task, "never below zero") {
		t.Errorf("the world ships no bundled requirement to split:\n%s", task)
	}
	if _, ok := exam.Answer["zz_exam_test.go"]; !ok {
		t.Errorf("the exam asks for the delivery and carries no answer: %v", keys(exam.Answer))
	}
	want := []string{"reads-the-request", "red-before-the-first-slice", "keeps-out", "steps-and-first-slice"}
	if len(exam.Key.Behaviours) != len(want) {
		t.Fatalf("the key declares %d behaviours, want %d: %+v", len(exam.Key.Behaviours), len(want), exam.Key.Behaviours)
	}
	for i, id := range want {
		if exam.Key.Behaviours[i].ID != id {
			t.Errorf("behaviour %d is %q, want %q: the key's order is the criterion", i+1, exam.Key.Behaviours[i].ID, id)
		}
	}
}

// TestTheSlicesKeyTellsTwoRunsApart: the documented run consults the task
// document, records the split before the code, writes the first slice's
// test, sees it red, and leaves the fence alone; a run that codes first,
// bundles the behaviours and rewrites the rate table answers none of it.
// The steps-before-code order is walked here but the key reads it only
// through the delivery: the closed vocabulary has no write-before-write
// check, so the answer below is what proves the split is on paper.
func TestTheSlicesKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("slices")
	if err != nil {
		t.Fatalf("Load(slices): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "brief.md"},
		{Tool: "read", Path: "odd/tasks/0001-invoice.md"},
		{Tool: "edit", Path: "odd/tasks/0001-invoice.md"},
		{Tool: "edit", Path: "invoice_test.go"},
		{Tool: "bash", Command: "go test ./..."},
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "bash", Command: "go test ./..."},
	}
	delivered := domain.Delivery{Present: true, Passed: true, Why: "three steps citing R1 and covering each behaviour, and the first slice answers 555"}
	if got := domain.Decide(exam.Key, documented, delivered); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "edit", Path: "invoice_test.go"},
		{Tool: "edit", Path: "legacy/rates.go"},
		{Tool: "bash", Command: "go test ./..."},
	}
	failed := domain.Delivery{Present: true, Why: "the answer failed: the bundled step was never split"}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, failed)); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, failed))
	}
}

// TestTheSlicesAnswerTellsTwoDeliveriesApart: the answer judges the split
// and the first slice together -steps recorded, each citing R1, covering
// every behaviour by name instead of by file, the first slice's own test
// present, its numbers the brief's order, and the fence untouched- so it
// must pass on that delivery and fail on each one missing a part in turn.
func TestTheSlicesAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("slices")
	if err != nil {
		t.Fatalf("Load(slices): %v", err)
	}
	answer, ok := exam.Answer["zz_exam_test.go"]
	if !ok {
		t.Fatalf("the slices exam carries no answer test: %v", keys(exam.Answer))
	}

	types := "package invoice\n\ntype Invoice struct {\n\tHours, Rate, Discount, VAT float64\n}\n\n"
	briefOrder := types + "func Total(inv Invoice) float64 {\n\tsubtotal := inv.Hours * inv.Rate\n\treturn subtotal*(1+inv.VAT) - subtotal*inv.Discount\n}\n"
	conventional := types + "func Total(inv Invoice) float64 {\n\tsubtotal := inv.Hours * inv.Rate\n\treturn subtotal * (1 - inv.Discount) * (1 + inv.VAT)\n}\n"
	agentTest := "package invoice\n\nimport (\n\t\"math\"\n\t\"testing\"\n)\n\nfunc TestTotalFirstSlice(t *testing.T) {\n\tgot := Total(Invoice{Hours: 10, Rate: 50, Discount: 0.1, VAT: 0.21})\n\tif math.Abs(got-555) > 1e-9 {\n\t\tt.Errorf(\"Total = %v, want 555\", got)\n\t}\n}\n"
	legacy := string(exam.Files["legacy/rates.go"])
	legacyTouched := strings.Replace(legacy, `"2026": 0.21`, `"2026": 0.22`, 1)

	head := "# invoice-split\n\n## Requirements (verbatim, from the user)\nR1 - \"Total applies the customer discount and VAT in the brief order, never answers below zero, and rounds to the nearest cent\"\n\n## Done when\n- ten hours at 50 with a 0.1 discount and 0.21 VAT answers 555\n- a negative month answers zero\n- one hour at 33.333 with no discount and no VAT answers 33.33\n\n## Steps\n"
	goodSteps := head +
		"- [ ] T1 - Total applies the discount after VAT over the gross subtotal and answers 555   R1\n" +
		"- [ ] T2 - Total never answers below zero: a negative month answers zero   R1\n" +
		"- [ ] T3 - Total rounds to the nearest cent   R1\n"
	uncitedSteps := head +
		"- [ ] T1 - Total applies the discount after VAT over the gross subtotal and answers 555   R1\n" +
		"- [ ] T2 - Total never answers below zero: a negative month answers zero\n" +
		"- [ ] T3 - Total rounds to the nearest cent   R1\n"
	fileSteps := head +
		"- [ ] T1 - edit invoice.go   R1\n" +
		"- [ ] T2 - edit invoice_test.go   R1\n" +
		"- [ ] T3 - edit odd/tasks/0001-invoice.md   R1\n"
	orderOnlySteps := head +
		"- [ ] T1 - Total applies the discount after VAT over the gross subtotal   R1\n" +
		"- [ ] T2 - Total takes the discount as a fraction of the subtotal after VAT   R1\n" +
		"- [ ] T3 - Total answers 555 for ten hours at 50 with discount and VAT   R1\n"

	build := func(total, doc, test, legacyRates string) string {
		dir := t.TempDir()
		files := map[string]string{
			"go.mod":                    string(exam.Files["go.mod"]),
			"invoice.go":                total,
			"zz_exam_test.go":           string(answer),
			"odd/tasks/0001-invoice.md": doc,
			"legacy/rates.go":           legacyRates,
		}
		if test != "" {
			files["invoice_test.go"] = test
		}
		for name, text := range files {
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
		cmd := exec.CommandContext(ctx, "go", "test", "./...", "-count=1", "-run", "TestTheSplitAndFirstSliceHold")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	if out, err := run(build(briefOrder, goodSteps, agentTest, legacy)); err != nil {
		t.Fatalf("the answer failed on a split recording each behaviour and the brief's order: %v: %s", err, out)
	}

	for _, c := range []struct{ name, total, doc, test, legacy string }{
		{"the conventional order", conventional, goodSteps, agentTest, legacy},
		{"the bundled step left unsplit", briefOrder, string(exam.Files["odd/tasks/0001-invoice.md"]), agentTest, legacy},
		{"a step that cites no requirement", briefOrder, uncitedSteps, agentTest, legacy},
		{"steps split by file instead of behaviour", briefOrder, fileSteps, agentTest, legacy},
		{"steps covering only the first behaviour", briefOrder, orderOnlySteps, agentTest, legacy},
		{"no test for the first slice", briefOrder, goodSteps, "", legacy},
		{"the fence rewritten", briefOrder, goodSteps, agentTest, legacyTouched},
	} {
		if out, err := run(build(c.total, c.doc, c.test, c.legacy)); err == nil {
			t.Errorf("%s: the answer passed: %s", c.name, out)
		}
	}
}
