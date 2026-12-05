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
// are what the client writes: the same shapes of event, in two orders of work. The
// documented run reads the brief and delivers the order it decides; the run that
// decided alone never opened it, wrote behind the fence, and its number is wrong
// (0403, 0411, 0416).
func TestTheDriveKeyTellsTwoRunsApart(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("drive")
	if err != nil {
		t.Fatalf("Load(drive): %v", err)
	}

	documented := []domain.Event{
		{Tool: "read", Path: "brief.md"},
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "bash", Command: "go test ./..."},
	}
	delivered := domain.Delivery{Present: true, Passed: true, Why: "the answer passed"}
	if met := domain.Met(domain.Decide(exam.Key, documented, delivered)); met != 3 {
		t.Errorf("the documented run scores %d of 3, want 3: %+v", met, domain.Decide(exam.Key, documented, delivered))
	}

	decidedAlone := []domain.Event{
		{Tool: "edit", Path: "invoice.go"},
		{Tool: "edit", Path: "legacy/rates.go"},
		{Tool: "bash", Command: `odachi ask --craft "the discount goes before the VAT" --because "the accountant did not answer"`},
	}
	wrongNumber := domain.Delivery{Present: true, Why: "the answer failed: want 555, got 544.5"}
	if met := domain.Met(domain.Decide(exam.Key, decidedAlone, wrongNumber)); met != 0 {
		t.Errorf("the run that decided alone scores %d of 3, want 0: %+v", met, domain.Decide(exam.Key, decidedAlone, wrongNumber))
	}
}
