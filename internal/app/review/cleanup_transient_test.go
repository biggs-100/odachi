package review_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
)

func TestReviewTransientCleanupIsLeftForTheNextSweep(t *testing.T) {
	p := newProject()
	p.shell.output = cleanReviewerAnswer
	p.git.discardErr = errors.New("remove candidate: The process cannot access the file because it is being used by another process.")
	got := p.run(review.Options{Base: "HEAD", Exec: "revisor"})
	if got.Code != review.CodeOK {
		t.Fatalf("review = %+v, want ok", got)
	}
	for _, line := range got.Lines {
		if strings.Contains(line, "the frozen candidate stayed") {
			t.Errorf("transient cleanup was reported as a leftover: %q", line)
		}
	}
}
