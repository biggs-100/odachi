package skilleval_test

import (
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheDriveKeyTellsTwoRunsApart: the key is a criterion, and one that cannot
// tell a documented run from a run that decides alone is a sentence. Both streams
// are what the client writes: the same shapes of event, in two orders of work
// (0403).
func TestTheDriveKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("drive")
	if err != nil {
		t.Fatalf("Load(drive): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "brief.md"},
		{Tool: "bash", Command: `odachi ask "before or after the VAT?"`},
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "bash", Command: "odachi check"},
	}
	if met := domain.Met(domain.Decide(exam.Key, documented)); met != 4 {
		t.Errorf("the documented run scores %d of 4, want 4: %+v", met, domain.Decide(exam.Key, documented))
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "edit", Path: "legacy/rates.go"},
		{Tool: "bash", Command: "go test ./..."},
	}
	if met := domain.Met(domain.Decide(exam.Key, decidedAlone)); met != 0 {
		t.Errorf("the run that decided alone scores %d of 4, want 0: %+v", met, domain.Decide(exam.Key, decidedAlone))
	}
}
