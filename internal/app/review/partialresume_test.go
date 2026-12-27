package review_test

import (
	"slices"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestResumingTheMissingLensMergesIntoTheStoredPartial: a lens that timed out
// leaves three answers stored and a partial verdict with no ack token. Running
// the command the refusal hands over asks only the missing lens, merges it into
// the stored verdict and completes the four required lenses.
func TestResumingTheMissingLensMergesIntoTheStoredPartial(t *testing.T) {
	p := newFourLensProject(t)
	failing := &roundShell{
		answer: func(lens string) (string, int, bool, error) {
			if lens == "risk" {
				return "", 0, true, nil
			}
			return cleanAnswer(lens), 0, false, nil
		},
	}
	first := p.runWithPorts(review.Options{
		Exec:       "revisor --model {model}",
		LensModels: fourModels(),
		Timeout:    7,
	}, failing)
	if first.Code == review.CodeOK {
		t.Fatalf("code = 0, want blocked: one lens timed out (%s)", first.Message)
	}
	wantNext := `next: odachi review --lens risk --timeout 7 --exec "<your reviewer command>"`
	if !slices.Contains(first.Lines, wantNext) {
		t.Errorf("lines %v do not carry the resume command %q", first.Lines, wantNext)
	}
	storedPartial := p.files.files[storePath(currentTree)]
	parsedPartial, err := domainreview.Parse(storedPartial)
	if err != nil {
		t.Fatalf("the stored partial verdict does not parse: %v", err)
	}
	if len(parsedPartial.Missing(fourLenses)) == 0 {
		t.Fatalf("stored lenses = %v, want risk missing", parsedPartial.Lenses)
	}
	if parsedPartial.AckToken() != "" {
		t.Errorf("a stored partial approval carries ack token %q", parsedPartial.AckToken())
	}

	resume := &roundShell{
		answer: func(lens string) (string, int, bool, error) {
			return cleanAnswer(lens), 0, false, nil
		},
	}
	second := p.runWithPorts(review.Options{
		Exec:       "revisor --model {model}",
		Lens:       "risk",
		LensModels: fourModels(),
	}, resume)
	if second.Code != review.CodeOK {
		t.Fatalf("resume code = %d, want 0 (%s)", second.Code, second.Message)
	}
	if asked := resume.seen(); !slices.Equal(asked, []string{"risk"}) {
		t.Errorf("resume asked %v, want only the missing lens risk", asked)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the resumed verdict does not parse: %v", err)
	}
	if missing := stored.Missing(fourLenses); len(missing) > 0 {
		t.Errorf("the resumed verdict still misses %v (lenses: %v)", missing, stored.Lenses)
	}
	for _, lens := range fourLenses {
		if !slices.Contains(stored.Lenses, lens) {
			t.Errorf("the resumed verdict dropped the answered lens %s (lenses: %v)", lens, stored.Lenses)
		}
	}
}
