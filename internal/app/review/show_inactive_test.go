package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestShowSeparatesInactiveFindingsFromTheCurrentSummary: an approved verdict
// keeps its dismissed/refuted and prior rows, but they no longer read as part
// of the current summary; they appear under an explicit separate heading.
func TestShowSeparatesInactiveFindingsFromTheCurrentSummary(t *testing.T) {
	p := newProject()
	dismissed := domainreview.Dismiss(domainreview.Finding{
		Path: "b.go", Line: 2, Severity: domainreview.Critical, Causal: true, Why: "old critical",
	}, "a refutation cited the guard at b.go:4")
	dismissed.Fingerprint = ""
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "agent",
		Lenses:   []string{"reliability"},
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 1, Severity: domainreview.Warning, Causal: true, Why: "active warning"},
			dismissed,
			{Path: "c.go", Line: 3, Severity: domainreview.Critical, Causal: false, Why: "already there"},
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
	lines := shown.Lines
	heading := indexLine(lines, "inactive findings (dismissed, refuted or prior):")
	if heading < 0 {
		t.Fatalf("--show has no inactive heading:\n%s", strings.Join(lines, "\n"))
	}
	active := indexLine(lines, "- a.go:1 · WARNING · causal · active warning")
	if active < 0 || active > heading {
		t.Errorf("the active warning is not in the current summary before the heading:\n%s", strings.Join(lines, "\n"))
	}
	for _, want := range []string{"- b.go:2 · CRITICAL · causal · old critical", "- c.go:3 · CRITICAL · prior · already there"} {
		at := indexLinePrefix(lines, want)
		if at < heading {
			t.Errorf("%q is not under the inactive heading:\n%s", want, strings.Join(lines, "\n"))
		}
	}
	if strings.Contains(strings.Join(lines[:heading], "\n"), "CRITICAL") {
		t.Errorf("the current summary still carries inactive CRITICAL rows:\n%s", strings.Join(lines, "\n"))
	}
}

// TestShowPrintsNoInactiveHeadingWhenThereAreNoInactiveRows: the heading names
// a real section, so a verdict whose findings are all current never shows it.
func TestShowPrintsNoInactiveHeadingWhenThereAreNoInactiveRows(t *testing.T) {
	p := newProject()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "agent",
		Lenses:   []string{"reliability"},
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 1, Severity: domainreview.Warning, Causal: true, Why: "active warning"},
		},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)

	lines := p.run(review.Options{Show: true}).Lines
	if indexLine(lines, "inactive findings (dismissed, refuted or prior):") >= 0 {
		t.Errorf("--show prints an empty inactive heading:\n%s", strings.Join(lines, "\n"))
	}
	if indexLine(lines, "- a.go:1 · WARNING · causal · active warning") < 0 {
		t.Errorf("--show hides the active row:\n%s", strings.Join(lines, "\n"))
	}
}

func indexLine(lines []string, want string) int {
	for i, line := range lines {
		if line == want {
			return i
		}
	}
	return -1
}

func indexLinePrefix(lines []string, prefix string) int {
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			return i
		}
	}
	return -1
}
