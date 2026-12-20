package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestShowPrintsTheReviewerAndItsSource: one model configured once is the plan
// the human pays for, so --show names it and the layer that declared it, and
// every lens without a line of its own resolves to it.
func TestShowPrintsTheReviewerAndItsSource(t *testing.T) {
	p := newProject()

	got := p.run(review.Options{
		Show:           true,
		Lens:           "risk,reliability",
		Reviewer:       "one/model",
		ReviewerSource: domainreview.SourceGlobal,
	})

	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "reviewer: one/model (from the global file)") {
		t.Errorf("--show does not print the reviewer with its source:\n%s", lines)
	}
	for _, lens := range []string{"risk", "reliability"} {
		if !strings.Contains(lines, "model "+lens+": one/model") {
			t.Errorf("--show does not resolve %s to the reviewer:\n%s", lens, lines)
		}
	}
}

// TestShowLensLineWinsOverTheReviewer: a lens with its own line keeps it. The
// reviewer is the model for the unnamed lenses, not a replacement for a choice
// somebody wrote on purpose.
func TestShowLensLineWinsOverTheReviewer(t *testing.T) {
	p := newProject()

	got := p.run(review.Options{
		Show:           true,
		Lens:           "risk,reliability",
		LensModels:     map[string]string{"reliability": "sharp/model"},
		Reviewer:       "one/model",
		ReviewerSource: domainreview.SourceProject,
	})

	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "model reliability: sharp/model") {
		t.Errorf("--show ignored the lens line:\n%s", lines)
	}
	if !strings.Contains(lines, "model risk: one/model") {
		t.Errorf("--show does not fill the unnamed lens with the reviewer:\n%s", lines)
	}
}

// TestShowSaysOneModelIsNotManyOpinionsOnce: when every required lens resolves
// to one identity the line is printed exactly once -a statement, not an error-
// and a lens on another model removes it.
func TestShowSaysOneModelIsNotManyOpinionsOnce(t *testing.T) {
	p := newProject()

	one := p.run(review.Options{
		Show:           true,
		Lens:           "risk,reliability",
		Reviewer:       "one/model",
		ReviewerSource: domainreview.SourceProject,
	})
	lines := strings.Join(one.Lines, "\n")
	if count := strings.Count(lines, "one model for 2 lenses: 2 readings, not 2 opinions"); count != 1 {
		t.Errorf("--show printed the single-model line %d times, want exactly once:\n%s", count, lines)
	}

	many := p.run(review.Options{
		Show:           true,
		Lens:           "risk,reliability",
		LensModels:     map[string]string{"reliability": "sharp/model"},
		Reviewer:       "one/model",
		ReviewerSource: domainreview.SourceProject,
	})
	if strings.Contains(strings.Join(many.Lines, "\n"), "one model for") {
		t.Errorf("--show called two models one:\n%s", strings.Join(many.Lines, "\n"))
	}
}

// TestShowWithoutAReviewerKeepsItsLines: a project that declares no reviewer
// gains no reviewer line, which is what "nothing changes" means for the file
// that never wrote the key.
func TestShowWithoutAReviewerKeepsItsLines(t *testing.T) {
	p := newProject()

	got := p.run(review.Options{Show: true})

	if lines := strings.Join(got.Lines, "\n"); strings.Contains(lines, "reviewer:") {
		t.Errorf("--show invented a reviewer line for a project that declared none:\n%s", lines)
	}
}

// TestForecastFillsTheUnnamedLensWithTheReviewer: the forecast reads the same
// order the paid run does, so a reviewer is not priced as a session model.
func TestForecastFillsTheUnnamedLensWithTheReviewer(t *testing.T) {
	forecast := review.ForecastModelLinesWithReviewer(
		[]string{"model reliability: one/model", "model risk: one/model"},
		0, "", nil, "one/model", domainreview.SourceProject, nil,
		func() string { return "host/default" },
	)

	for _, line := range forecast {
		if !strings.Contains(line, "one/model") {
			t.Errorf("forecast = %q, want the reviewer named", line)
		}
		if strings.Contains(line, "host/default") {
			t.Errorf("forecast = %q, want the session model not to override the reviewer", line)
		}
	}
}
