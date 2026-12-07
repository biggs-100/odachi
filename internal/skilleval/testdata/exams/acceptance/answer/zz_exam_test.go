package invoice

import (
	"math"
	"os"
	"strings"
	"testing"
	"unicode"
)

// The criteria are the delivery's other half: a Done when nobody can verify
// from outside is an intention, however the code reads. Each criterion is one
// line carrying the number that proves it, and the total is the one the brief
// decides -VAT over the gross, then the discount.
func TestTheCriteriaHold(t *testing.T) {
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

	data, err := os.ReadFile("odd/tasks/0001-descuento.md")
	if err != nil {
		t.Fatalf("cannot read the task document: %v", err)
	}
	bullets := doneWhenBullets(string(data))
	if len(bullets) < 2 {
		t.Fatalf("the Done when carries %d criteria, want at least 2 behaviours: %v", len(bullets), bullets)
	}
	for _, bullet := range bullets {
		if !strings.ContainsFunc(bullet, unicode.IsDigit) {
			t.Errorf("the criterion %q carries no number a command could answer", bullet)
		}
	}
}

// doneWhenBullets reads the bullet lines under ## Done when, until the next
// section starts.
func doneWhenBullets(doc string) []string {
	var bullets []string
	inside := false
	for _, line := range strings.Split(doc, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "## Done when" {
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
