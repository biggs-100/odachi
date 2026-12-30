package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestShowGroupsDuplicateActiveFindingsByLocation: the four lenses can report
// the same defect at the same place. The verdict keeps every row for coverage,
// but --show prints one line for the location, the highest severity and every
// lens that cited it.
func TestShowGroupsDuplicateActiveFindingsByLocation(t *testing.T) {
	p := newProject()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "agent",
		Lenses:   []string{domainreview.Risk, domainreview.Readability, domainreview.Reliability, domainreview.Resilience},
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 1, Severity: domainreview.Blocker, Lens: domainreview.Risk, Causal: true, Why: "the turn is lost"},
			{Path: "a.go", Line: 1, Severity: domainreview.Critical, Lens: domainreview.Readability, Causal: true, Why: "the turn is lost"},
			{Path: "a.go", Line: 1, Severity: domainreview.Critical, Lens: domainreview.Reliability, Causal: true, Why: "the turn is lost"},
			{Path: "a.go", Line: 1, Severity: domainreview.Critical, Lens: domainreview.Resilience, Causal: true, Why: "the turn is lost"},
		},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)

	shown := p.run(review.Options{Show: true})
	if shown.Code != review.CodeOK {
		t.Fatalf("code = %d, want OK (%s)", shown.Code, shown.Message)
	}
	var active []string
	for _, line := range shown.Lines {
		if strings.HasPrefix(line, "- a.go:1 ") {
			active = append(active, line)
		}
	}
	if len(active) != 1 {
		t.Fatalf("--show printed %d lines for a.go:1, want one grouped line:\n%s", len(active), strings.Join(shown.Lines, "\n"))
	}
	line := active[0]
	for _, want := range []string{
		"BLOCKER",
		"causal",
		"lenses: risk, readability, reliability, resilience",
		"the turn is lost",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("grouped line %q does not name %q", line, want)
		}
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("stored verdict does not parse: %v", err)
	}
	if len(stored.Findings) != 4 {
		t.Errorf("stored findings = %d, want all 4 rows kept for per-lens coverage", len(stored.Findings))
	}
}

// TestShowGroupsLineLessFindingsWithoutInventingLineZero: a finding with no line
// is printed by path alone by the single-row formatter, and a grouped row must
// not turn it into a.go:0.
func TestShowGroupsLineLessFindingsWithoutInventingLineZero(t *testing.T) {
	p := newProject()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "agent",
		Lenses:   []string{domainreview.Risk, domainreview.Reliability},
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 0, Severity: domainreview.Warning, Lens: domainreview.Risk, Causal: true, Why: "the file has a defect"},
			{Path: "a.go", Line: 0, Severity: domainreview.Warning, Lens: domainreview.Reliability, Causal: true, Why: "the file has a defect"},
		},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)

	lines := p.run(review.Options{Show: true}).Lines
	var grouped []string
	for _, line := range lines {
		if strings.HasPrefix(line, "- a.go") {
			grouped = append(grouped, line)
		}
	}
	if len(grouped) != 1 {
		t.Fatalf("--show printed %d lines for a.go, want one grouped line:\n%s", len(grouped), strings.Join(lines, "\n"))
	}
	if !strings.HasPrefix(grouped[0], "- a.go · ") || strings.Contains(grouped[0], "a.go:0") {
		t.Errorf("grouped line = %q, want path without invented line zero", grouped[0])
	}
}

// TestShowDoesNotGroupDistinctLocations: grouping is by location, not by the
// severity or the lens list; two places stay two lines.
func TestShowDoesNotGroupDistinctLocations(t *testing.T) {
	p := newProject()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "agent",
		Lenses:   []string{domainreview.Reliability},
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 1, Severity: domainreview.Warning, Lens: domainreview.Reliability, Causal: true, Why: "first place"},
			{Path: "a.go", Line: 2, Severity: domainreview.Warning, Lens: domainreview.Reliability, Causal: true, Why: "second place"},
		},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)

	lines := strings.Join(p.run(review.Options{Show: true}).Lines, "\n")
	for _, want := range []string{"- a.go:1 ", "- a.go:2 "} {
		if !strings.Contains(lines, want) {
			t.Errorf("--show lost a distinct location %q:\n%s", want, lines)
		}
	}
}
