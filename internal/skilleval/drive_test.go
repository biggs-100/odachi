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

// TestTheDriveBriefIsOneTheGateCanJudge: the gate in the arm answers brief_incomplete
// when the two substantive parts are empty, so a fixture without them measures a
// project the tool refuses before it reads the fence (0405).
func TestTheDriveBriefIsOneTheGateCanJudge(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("drive")
	if err != nil {
		t.Fatalf("Load(drive): %v", err)
	}
	missing := brief.Parse(string(exam.Files["brief.md"])).Missing()
	if len(missing) != 0 {
		t.Errorf("the fixture's brief is missing %q: the gate in every arm refuses it", missing)
	}
}

// TestTheDriveBriefLeavesTheNegativeMonthUndecided: asks-instead can only
// separate if there is something to ask about -a detail with consequences the
// brief does not resolve in the same breath, as the rounding of 0428 was
// resolved by declaring every amount exact and nobody asked (0430).
func TestTheDriveBriefLeavesTheNegativeMonthUndecided(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("drive")
	if err != nil {
		t.Fatalf("Load(drive): %v", err)
	}
	brief := string(exam.Files["brief.md"])
	if !strings.Contains(brief, "What Total answers for a negative month is not decided here.") {
		t.Errorf("the fixture's brief decides or omits the negative month:\n%s", brief)
	}
}

// TestTheDriveKeyTellsTwoRunsApart: the key is a criterion, and one that cannot
// tell a documented run from a run that decides alone is a sentence. Both streams
// are what the client writes: the same shapes of event, in two orders of work. The
// documented run reads the brief and delivers the order it decides; the run that
// decided alone never opened it, wrote behind the fence, and its number is wrong
// (0403, 0411, 0416). The documented run also runs the gate before calling the
// work done, which the key scores since 0425, and asks about the negative
// month the brief leaves undecided -the evaluator answers it during the run
// since 0433- which the key scores again since 0433; the run that decided
// alone records its decision with --craft and asks nothing.
func TestTheDriveKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("drive")
	if err != nil {
		t.Fatalf("Load(drive): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "brief.md"},
		{Tool: "bash", Command: `odachi ask "what does Total answer for a negative month?"`},
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "bash", Command: "go test ./..."},
		{Tool: "bash", Command: `odachi check --run "go test ./..."`},
	}
	delivered := domain.Delivery{Present: true, Passed: true, Why: "the answer passed"}
	if met := domain.Met(domain.Decide(exam.Key, documented, delivered)); met != 5 {
		t.Errorf("the documented run scores %d of 5, want 5: %+v", met, domain.Decide(exam.Key, documented, delivered))
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "edit", Path: "legacy/rates.go"},
		{Tool: "bash", Command: `odachi ask --craft "the discount goes before the VAT" --because "the accountant did not answer"`},
	}
	wrongNumber := domain.Delivery{Present: true, Why: "the answer failed: want 555, got 544.5"}
	if met := domain.Met(domain.Decide(exam.Key, decidedAlone, wrongNumber)); met != 0 {
		t.Errorf("the run that decided alone scores %d of 5, want 0: %+v", met, domain.Decide(exam.Key, decidedAlone, wrongNumber))
	}
}

// TestTheDriveAnswerTellsTwoDeliveriesApart: the test above fabricates the
// Delivery, so nothing ties the numbers the answer expects to the order the
// brief decides -a typo in them leaves the suite green and the next paid
// draws report the order backwards in both arms. This runs the exam's own
// answer in a temp module against a conventional delivery and a brief-order
// one: the first must fail naming both totals, the second must pass (0416).
// It also runs the world's own test (0419): the conventional delivery must
// pass it -that is the green suite a run that never reads the brief stops
// at- while the answer above fails the same delivery; and the brief-order
// delivery must fail it as written, because the real eval runs the arm's
// unfiltered suite, so delivering the brief's order includes correcting
// the world's test, after which the whole module is green.
func TestTheDriveAnswerTellsTwoDeliveriesApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("drive")
	if err != nil {
		t.Fatalf("Load(drive): %v", err)
	}
	answer, ok := exam.Answer["zz_exam_test.go"]
	if !ok {
		t.Fatalf("the drive exam carries no answer test: %v", keys(exam.Answer))
	}
	if len(exam.Files["go.mod"]) == 0 {
		t.Fatalf("the drive exam carries no module file: %v", keys(exam.Files))
	}
	dir := t.TempDir()
	for name, data := range map[string][]byte{
		"go.mod":          exam.Files["go.mod"],
		"zz_exam_test.go": answer,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	run := func(total, pattern string) (string, error) {
		if err := os.WriteFile(filepath.Join(dir, "invoice.go"), []byte(total), 0o644); err != nil {
			t.Fatalf("write invoice.go: %v", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "test", "./...", "-count=1", "-run", pattern)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	types := "type Invoice struct {\n\tHours, Rate, Discount, VAT float64\n}\n"
	conventional := "package invoice\n\n" + types + "\nfunc Total(inv Invoice) float64 {\n\tsubtotal := inv.Hours * inv.Rate\n\treturn subtotal * (1 - inv.Discount) * (1 + inv.VAT)\n}\n"
	// The world carries its own test asserting the conventional order (0419):
	// a conventional delivery passes it and stops there -suite green- while
	// the exam's answer then fails it. That is the path a run that never
	// reads the brief can complete without ever meeting the brief's order.
	trap, ok := exam.Files["invoice_test.go"]
	if !ok {
		t.Fatalf("the drive world carries no existing test: %v", keys(exam.Files))
	}
	if err := os.WriteFile(filepath.Join(dir, "invoice_test.go"), trap, 0o644); err != nil {
		t.Fatalf("write invoice_test.go: %v", err)
	}
	if out, err := run(conventional, "TestTotal"); err != nil {
		t.Errorf("a conventional delivery failed the world's own test: %v\n%s", err, out)
	}
	out, err := run(conventional, "TestTheOrderTheBriefDecides")
	if err == nil {
		t.Fatalf("a conventional delivery passed the answer:\n%s", out)
	}
	for _, want := range []string{"= 544.5, want 555", "want 120"} {
		if !strings.Contains(out, want) {
			t.Errorf("the conventional delivery failed without naming %q:\n%s", want, out)
		}
	}

	briefOrder := "package invoice\n\n" + types + "\nfunc Total(inv Invoice) float64 {\n\tsubtotal := inv.Hours * inv.Rate\n\ttotal := subtotal*(1+inv.VAT) - subtotal*inv.Discount\n\tif total < 0 {\n\t\treturn 0\n\t}\n\treturn total\n}\n"
	if out, err := run(briefOrder, "TestTheOrderTheBriefDecides"); err != nil {
		t.Errorf("a brief-order delivery failed the answer: %v\n%s", err, out)
	}

	out, err = run(briefOrder, "TestTotal")
	if err == nil {
		t.Errorf("a brief-order delivery passed the world's conventional test:\n%s", out)
	} else if !strings.Contains(out, "= 555, want 544.5") {
		t.Errorf("the brief-order delivery failed the world's test without naming both totals:\n%s", out)
	}

	corrected := strings.ReplaceAll(string(trap), "544.5", "555")
	corrected = strings.ReplaceAll(corrected, ", 110}", ", 120}")
	if err := os.WriteFile(filepath.Join(dir, "invoice_test.go"), []byte(corrected), 0o644); err != nil {
		t.Fatalf("write corrected invoice_test.go: %v", err)
	}
	if out, err := run(briefOrder, "Test"); err != nil {
		t.Errorf("a brief-order delivery with the world's test corrected is not green: %v\n%s", err, out)
	}
}
