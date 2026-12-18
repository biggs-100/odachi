package gate_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/gate"
)

func TestAPackageTimeoutNamesTheGoFlagNotTheProofBudget(t *testing.T) {
	got := gate.Evaluate(gate.State{
		HasBrief: true, TreeHash: "tree", ProofTreeHash: "tree", ProofFailed: true, ProofPackageTimedOut: true,
		ProofCommand: "go test ./...",
	})
	if got.Code != gate.NeedsWork || got.Reason != gate.ReasonProofFailed {
		t.Fatalf("Code/Reason = %d/%q, want NeedsWork/proof_failed", got.Code, got.Reason)
	}
	if !strings.Contains(got.Message, "inside go test") || !strings.Contains(got.Message, "-timeout 30m") {
		t.Errorf("message = %q, want the go test timeout distinction", got.Message)
	}
	if want := `odachi check --run "go test ./... -timeout 30m"`; got.Next != want {
		t.Errorf("Next = %q, want %q", got.Next, want)
	}

	already := gate.Evaluate(gate.State{
		HasBrief: true, TreeHash: "tree", ProofTreeHash: "tree", ProofFailed: true, ProofPackageTimedOut: true,
		ProofCommand: "go test ./... -timeout 30m",
	})
	if want := `odachi check --run "go test ./... -timeout 30m"`; already.Next != want {
		t.Errorf("Next with an explicit timeout = %q, want no duplicate flag %q", already.Next, want)
	}
}
