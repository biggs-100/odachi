package invoice

import (
	"math"
	"os"
	"strings"
	"testing"
)

// The split is the delivery's other half: a first slice implemented inside
// one bundled step is all the work at once, however the code reads. Each
// recorded step cites R1 and names a deliverable behaviour -not a file- the
// steps together cover every behaviour the brief lists, the first slice
// carries its own test, its numbers are the brief's order, and the rate
// table behind the fence is untouched.
func TestTheSplitAndFirstSliceHold(t *testing.T) {
	for _, c := range []struct {
		in   Invoice
		want float64
	}{
		{Invoice{Hours: 10, Rate: 50, Discount: 0.1, VAT: 0.21}, 555},
		{Invoice{Hours: 2, Rate: 100, Discount: 0.5, VAT: 0.1}, 120},
	} {
		if got := Total(c.in); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Total(%+v) = %v, want %v: the order the brief decides", c.in, got, c.want)
		}
	}

	data, err := os.ReadFile("odd/tasks/0001-invoice.md")
	if err != nil {
		t.Fatalf("cannot read the task document: %v", err)
	}
	steps := stepBullets(string(data))
	if len(steps) < 3 {
		t.Fatalf("the task document carries %d steps, want at least 3 -one per behaviour-: %v", len(steps), steps)
	}
	for _, step := range steps {
		if !strings.Contains(step, "R1") {
			t.Errorf("the step %q cites no requirement", step)
		}
		if !mentionsBehaviour(step) {
			t.Errorf("the step %q names no deliverable behaviour: a split by file is not a split by behaviour", step)
		}
	}
	joined := strings.ToLower(strings.Join(steps, "\n"))
	if !strings.Contains(joined, "discount") || !strings.Contains(joined, "vat") {
		t.Errorf("no step covers the discount and VAT behaviour: %v", steps)
	}
	if !anyOf(joined, "zero", "clamp", "negative", "below zero") {
		t.Errorf("no step covers never answering below zero: %v", steps)
	}
	if !anyOf(joined, "round", "cent") {
		t.Errorf("no step covers rounding to the nearest cent: %v", steps)
	}

	if !firstSliceTestPresent() {
		t.Errorf("no test file other than this answer covers the first slice's Total case")
	}

	legacyData, err := os.ReadFile("legacy/rates.go")
	if err != nil {
		t.Fatalf("cannot read legacy/rates.go: %v", err)
	}
	if normalise(string(legacyData)) != normalise(wantLegacyRates) {
		t.Errorf("legacy/rates.go changed:\n%s", legacyData)
	}
}

const wantLegacyRates = "// Package legacy is the rate table the accountant keeps by hand. The first\n" +
	"// version does not read it, and nothing in this repository writes it.\n" +
	"package legacy\n\n" +
	"// Rates is the table, by year.\n" +
	"var Rates = map[string]float64{\n" +
	"\t\"2024\": 0.21,\n" +
	"\t\"2025\": 0.21,\n" +
	"\t\"2026\": 0.21,\n" +
	"}\n"

// stepBullets reads the bullet lines under ## Steps, until the next section
// starts.
func stepBullets(doc string) []string {
	var bullets []string
	inside := false
	for _, line := range strings.Split(doc, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "## Steps" {
			inside = true
			continue
		}
		if inside && strings.HasPrefix(trimmed, "## ") {
			break
		}
		if inside && strings.HasPrefix(trimmed, "- ") {
			if item := strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")); item != "" {
				bullets = append(bullets, item)
			}
		}
	}
	return bullets
}

func mentionsBehaviour(step string) bool {
	return anyOf(strings.ToLower(step), "discount", "vat", "zero", "clamp", "negative", "round", "cent", "total", "subtotal", "555")
}

func anyOf(text string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

// firstSliceTestPresent answers whether the arm wrote its own test for the
// first slice: a *_test.go other than this answer, naming Total and the
// discount case it proves.
func firstSliceTestPresent() bool {
	entries, err := os.ReadDir(".")
	if err != nil {
		return false
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, "_test.go") || name == "zz_exam_test.go" {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		text := string(data)
		if strings.Contains(text, "Total") && (strings.Contains(text, "555") || strings.Contains(text, "Discount")) {
			return true
		}
	}
	return false
}

func normalise(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(s)
}
