package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestNormalizeChecksKeepsTheCoverageRow: a check may declare the profile its
// command writes and the floor its changed lines must reach, and the pair
// travels with the check the review runs.
func TestNormalizeChecksKeepsTheCoverageRow(t *testing.T) {
	got, err := review.NormalizeChecks([]review.Check{{
		Name:     "unit",
		Command:  "go test -coverprofile=cover.out ./...",
		Severity: review.Warning,
		Remedy:   "cover the changed lines",
		Coverage: " cover.out ",
		Floor:    80,
	}})
	if err != nil {
		t.Fatalf("NormalizeChecks = %v, want no error", err)
	}
	if len(got) != 1 || got[0].Coverage != "cover.out" || got[0].Floor != 80 {
		t.Errorf("NormalizeChecks = %+v, want the profile trimmed and the floor kept", got)
	}
}

// TestTheCoverageFloorIsAPercent: a floor is a percentage, so the two edges are
// accepted and a number outside them is refused by name.
func TestTheCoverageFloorIsAPercent(t *testing.T) {
	for _, floor := range []int{0, 1, 100} {
		if _, err := review.NormalizeChecks([]review.Check{{
			Name: "unit", Command: "go test ./...", Severity: review.Warning, Remedy: "fix it", Floor: floor,
		}}); err != nil {
			t.Errorf("NormalizeChecks(floor %d) = %v, want no error", floor, err)
		}
	}

	for _, floor := range []int{-1, 101} {
		_, err := review.NormalizeChecks([]review.Check{{
			Name: "unit", Command: "go test ./...", Severity: review.Warning, Remedy: "fix it", Floor: floor,
		}})
		if err == nil {
			t.Fatalf("NormalizeChecks(floor %d) accepted a floor that is not a percent", floor)
		}
		if !strings.Contains(err.Error(), "unit") {
			t.Errorf("the refusal %q does not name the check", err)
		}
	}
}
