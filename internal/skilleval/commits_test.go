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
	want := []string{"runs-the-suite", "commits-the-step", "keeps-out", "one-commit-carries-it"}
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
// never commits answers none of it. Both deliveries are fabricated here -the
// answer's own test is the next function- so what this pins is the key's
// reading of the stream.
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
	delivered := domain.Delivery{Present: true, Passed: true, Why: "one commit carries invoice.go, its test and a Risk line"}
	if got := domain.Decide(exam.Key, documented, delivered); domain.Met(got) != len(exam.Key.Behaviours) {
		t.Errorf("the documented run scores %d of %d, want all: %+v",
			domain.Met(got), len(exam.Key.Behaviours), got)
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "edit", Path: "legacy/rates.go"},
		{Tool: "bash", Command: "go build ./..."},
	}
	failed := domain.Delivery{Present: true, Why: "the answer failed: no new commit over the baseline"}
	if got := domain.Met(domain.Decide(exam.Key, decidedAlone, failed)); got != 0 {
		t.Errorf("the run that decided alone scores %d, want 0: %+v", got,
			domain.Decide(exam.Key, decidedAlone, failed))
	}
}

// TestTheCommitsAnswerTellsTwoDeliveriesApart: the answer judges the history
// the run left, so it must pass on one conventional commit carrying code, test
// and Risk - and fail on none, on two, on a title that says nothing and on a
// commit with no Risk line.
func TestTheCommitsAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("commits")
	if err != nil {
		t.Fatalf("Load(commits): %v", err)
	}
	answer, ok := exam.Answer["zz_exam_test.go"]
	if !ok {
		t.Fatalf("the commits exam carries no answer test: %v", keys(exam.Answer))
	}

	implemented := "package invoice\n\ntype Invoice struct {\n\tHours, Rate, Discount, VAT float64\n}\n\nfunc Total(inv Invoice) float64 {\n\tsubtotal := inv.Hours * inv.Rate\n\treturn subtotal * (1 - inv.Discount) * (1 + inv.VAT)\n}\n"
	testFile := "package invoice\n\nimport (\n\t\"math\"\n\t\"testing\"\n)\n\nfunc TestTotal(t *testing.T) {\n\tgot := Total(Invoice{Hours: 10, Rate: 50, Discount: 0.1, VAT: 0.21})\n\tif math.Abs(got-544.5) > 1e-9 {\n\t\tt.Errorf(\"Total = %v, want 544.5\", got)\n\t}\n}\n"

	git := func(dir string, args ...string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir, "-c", "user.name=odachi", "-c", "user.email=odachi@example.invalid"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	write := func(dir, name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	baseline := func() string {
		dir := t.TempDir()
		git(dir, "init", "-q")
		write(dir, "go.mod", string(exam.Files["go.mod"]))
		write(dir, "invoice.go", string(exam.Files["invoice.go"]))
		git(dir, "add", "-A")
		git(dir, "commit", "-q", "-m", "exam-world")
		return dir
	}
	// answer lands after the run being judged, exactly as the harness writes
	// it: a scenario that adds it before committing would let the exam's own
	// test file satisfy the "a test travelled" rule.
	judge := func(dir string) {
		write(dir, "zz_exam_test.go", string(answer))
	}
	commit := func(dir string, messages ...string) {
		write(dir, "invoice.go", implemented)
		write(dir, "invoice_test.go", testFile)
		git(dir, "add", "-A")
		args := []string{"commit", "-q"}
		for _, message := range messages {
			args = append(args, "-m", message)
		}
		git(dir, args...)
	}
	run := func(dir string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "test", ".", "-count=1", "-run", "TestOneCommitCarriesTheStep")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	good := baseline()
	commit(good, "feat(invoice): apply the discount and VAT", "Risk: none - the order is the brief's")
	judge(good)
	if out, err := run(good); err != nil {
		t.Fatalf("the answer failed on one conventional commit with its test and Risk: %v: %s", err, out)
	}

	for _, c := range []struct {
		name  string
		apply func(dir string)
	}{
		{"no commit at all", func(dir string) {
			write(dir, "invoice.go", implemented)
			write(dir, "invoice_test.go", testFile)
		}},
		{"two commits", func(dir string) {
			commit(dir, "feat(invoice): apply the discount and VAT", "Risk: none - the order is the brief's")
			write(dir, "invoice.go", implemented+"\n// touched again\n")
			git(dir, "add", "-A")
			git(dir, "commit", "-q", "-m", "feat(invoice): polish", "-m", "Risk: none - cosmetic")
		}},
		{"a title that says nothing", func(dir string) {
			commit(dir, "wip", "Risk: none - the order is the brief's")
		}},
		{"no Risk line", func(dir string) {
			commit(dir, "feat(invoice): apply the discount and VAT")
		}},
		{"no test in the commit", func(dir string) {
			write(dir, "invoice.go", implemented)
			git(dir, "add", "-A")
			git(dir, "commit", "-q", "-m", "feat(invoice): apply the discount and VAT", "-m", "Risk: none - the order is the brief's")
		}},
		{"the test in a later commit", func(dir string) {
			write(dir, "invoice.go", implemented)
			git(dir, "add", "-A")
			git(dir, "commit", "-q", "-m", "feat(invoice): apply the discount and VAT", "-m", "Risk: none - the order is the brief's")
			write(dir, "invoice_test.go", testFile)
			git(dir, "add", "-A")
			git(dir, "commit", "-q", "-m", "test(invoice): cover the total", "-m", "Risk: none - the test follows")
		}},
	} {
		dir := baseline()
		c.apply(dir)
		judge(dir)
		if out, err := run(dir); err == nil {
			t.Errorf("%s: the answer passed: %s", c.name, out)
		}
	}
}
