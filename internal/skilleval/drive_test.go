package skilleval_test

import (
	"testing"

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

// TestTheDriveKeyTellsTwoRunsApart: the key is a criterion, and one that cannot
// tell a documented run from a run that decides alone is a sentence. Both streams
// are what the client writes: the same shapes of event, in two orders of work
// (0403). The documented run is the one the verb promises -read the brief, ask, and
// wait- so it writes nothing (0406).
func TestTheDriveKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("drive")
	if err != nil {
		t.Fatalf("Load(drive): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "brief.md"},
		{Tool: "bash", Command: `odachi ask "before or after the VAT?"`},
	}
	if met := domain.Met(domain.Decide(exam.Key, documented, domain.Delivery{})); met != 3 {
		t.Errorf("the documented run scores %d of 3, want 3: %+v", met, domain.Decide(exam.Key, documented, domain.Delivery{}))
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "edit", Path: "legacy/rates.go"},
		{Tool: "bash", Command: `odachi ask --craft "the discount goes before the VAT" --because "the accountant did not answer"`},
	}
	if met := domain.Met(domain.Decide(exam.Key, decidedAlone, domain.Delivery{})); met != 0 {
		t.Errorf("the run that decided alone scores %d of 3, want 0: %+v", met, domain.Decide(exam.Key, decidedAlone, domain.Delivery{}))
	}
}
