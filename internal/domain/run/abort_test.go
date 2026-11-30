package run_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// abortBindings is the exact lease one failed dispatch created, spelled once so
// every abort fixture names the same durable facts.
const (
	abortOwner     = "odachi/run-abort"
	abortCreatedAt = "2026-11-29T10:00:00Z"
	abortOccurred  = "2026-11-29T10:00:05Z"
	abortLease     = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

func testLeaseID(t *testing.T) run.LeaseID {
	t.Helper()
	id, err := run.ParseLeaseID(abortLease)
	if err != nil {
		t.Fatalf("lease identity %q is invalid: %v", abortLease, err)
	}
	return id
}

// testAbort is the abort a dispatch records when it fails before the attempt is
// appended. It is derived from the run and the key, never invented.
func testAbort(t *testing.T, r run.Run, key run.IdempotencyKey) run.Abort {
	t.Helper()
	attempt, err := run.AttemptIDFor(r.ID, key)
	if err != nil {
		t.Fatalf("AttemptIDFor() error = %v", err)
	}
	return run.Abort{
		Run:        r.ID,
		Key:        key,
		Attempt:    attempt,
		Stage:      run.AbortGrantIssue,
		Reason:     "the delegation grant could not be issued",
		Lease:      testLeaseID(t),
		Owner:      abortOwner,
		BaseCommit: r.Candidate.Base,
		BaseTree:   r.Candidate.Tree,
		Surfaces:   []string{"internal/domain/run/run.go"},
		CreatedAt:  abortCreatedAt,
		OccurredAt: abortOccurred,
	}
}

func abortCommand(t *testing.T, r run.Run, key string) run.Command {
	t.Helper()
	cmd := command(t, r, key, run.CommandAbort)
	abort := testAbort(t, r, cmd.Key)
	cmd.Abort = &abort
	return cmd
}

func plannedRun(t *testing.T) run.Run {
	t.Helper()
	authorized := newRun(t)
	planned, _ := applied(t, authorized, command(t, authorized, "plan-1", run.CommandPlan))
	return planned
}

// sameAbort compares two aborts field by field, including the surface order the
// lease publishes.
func sameAbort(left, right run.Abort) bool {
	return left.Run == right.Run &&
		left.Key == right.Key &&
		left.Attempt == right.Attempt &&
		left.Stage == right.Stage &&
		left.Reason == right.Reason &&
		left.Lease == right.Lease &&
		left.Owner == right.Owner &&
		left.BaseCommit == right.BaseCommit &&
		left.BaseTree == right.BaseTree &&
		slices.Equal(left.Surfaces, right.Surfaces) &&
		left.CreatedAt == right.CreatedAt &&
		left.OccurredAt == right.OccurredAt &&
		left.Grant == right.Grant &&
		left.Session == right.Session
}

func TestAttemptIdentityIsDerivedFromTheRunAndKey(t *testing.T) {
	t.Parallel()

	first := plannedRun(t)
	key := testKey(t, "dispatch-1")
	other := testKey(t, "dispatch-2")

	id, err := run.AttemptIDFor(first.ID, key)
	if err != nil {
		t.Fatalf("AttemptIDFor() error = %v", err)
	}
	again, err := run.AttemptIDFor(first.ID, key)
	if err != nil {
		t.Fatalf("AttemptIDFor() error = %v", err)
	}
	otherID, err := run.AttemptIDFor(first.ID, other)
	if err != nil {
		t.Fatalf("AttemptIDFor() error = %v", err)
	}
	if id != again {
		t.Fatal("the same run and key derived two attempt identities")
	}
	if id == otherID {
		t.Fatal("two keys derived the same attempt identity")
	}
	if err := id.Validate(); err != nil {
		t.Fatalf("derived identity is invalid: %v", err)
	}
	if parsed, err := run.ParseAttemptID(id.String()); err != nil || parsed != id {
		t.Fatalf("ParseAttemptID(%q) = %v, %v; want %v", id.String(), parsed, err, id)
	}
}

func TestAttemptIdentityRefusesAnAbsentRunOrKey(t *testing.T) {
	t.Parallel()

	if _, err := run.AttemptIDFor(run.RunID{}, testKey(t, "dispatch-1")); !errors.Is(err, run.ErrInvalidIdentity) {
		t.Fatalf("AttemptIDFor(zero run) error = %v, want ErrInvalidIdentity", err)
	}
	if _, err := run.AttemptIDFor(testRunID(t, 1), ""); !errors.Is(err, run.ErrInvalidIdempotencyKey) {
		t.Fatalf("AttemptIDFor(empty key) error = %v, want ErrInvalidIdempotencyKey", err)
	}
}

func TestAbortBlocksTheRunBeforeAnAttemptExists(t *testing.T) {
	t.Parallel()

	planned := plannedRun(t)
	cmd := abortCommand(t, planned, "dispatch-1")
	blocked, event := applied(t, planned, cmd)

	if blocked.State != run.StateBlocked {
		t.Fatalf("state = %s, want blocked", blocked.State)
	}
	if blocked.Abort == nil || !sameAbort(*blocked.Abort, *cmd.Abort) {
		t.Fatalf("abort = %+v, want the recorded payload", blocked.Abort)
	}
	if blocked.BlockReason != cmd.Abort.Reason {
		t.Fatalf("block reason = %q, want %q", blocked.BlockReason, cmd.Abort.Reason)
	}
	if len(blocked.Attempts) != 0 {
		t.Fatalf("an abort created %d attempts", len(blocked.Attempts))
	}
	if blocked.Candidate != planned.Candidate || blocked.CandidateOrigin != planned.CandidateOrigin || blocked.Corrections != planned.Corrections {
		t.Fatal("an abort moved the candidate or opened a correction")
	}
	if event.Kind != run.CommandAbort || event.State != run.StateBlocked || event.Abort == nil {
		t.Fatalf("event = %+v, want a blocked abort event", event)
	}
	if len(blocked.Keys) != len(planned.Keys)+1 {
		t.Fatalf("keys = %d, want %d", len(blocked.Keys), len(planned.Keys)+1)
	}
}

func TestAbortEventIsIndependentOfTheAttemptsTheRunHolds(t *testing.T) {
	t.Parallel()

	worked := workedRun(t)
	if len(worked.Attempts) == 0 {
		t.Fatal("fixture holds no attempt")
	}
	cmd := abortCommand(t, worked, "dispatch-late")
	if _, _, err := worked.Apply(cmd); !errors.Is(err, run.ErrIllegalTransition) {
		t.Fatalf("Apply(abort from %s) error = %v, want ErrIllegalTransition", worked.State, err)
	}
}

func TestAbortRefusesAPayloadThatNamesAnotherAttempt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		change func(*run.Abort)
	}{
		{name: "attempt", change: func(abort *run.Abort) { abort.Attempt = testAttemptID(t, 9) }},
		{name: "run", change: func(abort *run.Abort) { abort.Run = testRunID(t, 7) }},
		{name: "stage", change: func(abort *run.Abort) { abort.Stage = run.AbortStage("invented") }},
		{name: "reason", change: func(abort *run.Abort) { abort.Reason = " padded " }},
		{name: "lease", change: func(abort *run.Abort) { abort.Lease = run.LeaseID{} }},
		{name: "owner", change: func(abort *run.Abort) { abort.Owner = "" }},
		{name: "base commit", change: func(abort *run.Abort) { abort.BaseCommit = strings.Repeat("0", 39) }},
		{name: "base tree", change: func(abort *run.Abort) { abort.BaseTree = "z" + strings.Repeat("0", 39) }},
		{name: "surface", change: func(abort *run.Abort) { abort.Surfaces = []string{"../escape"} }},
		{name: "surfaces", change: func(abort *run.Abort) { abort.Surfaces = nil }},
		{name: "created at", change: func(abort *run.Abort) { abort.CreatedAt = "yesterday" }},
		{name: "occurred at", change: func(abort *run.Abort) { abort.OccurredAt = "2026-11-29 10:00:05" }},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			planned := plannedRun(t)
			cmd := abortCommand(t, planned, "dispatch-1")
			testCase.change(cmd.Abort)
			if _, _, err := planned.Apply(cmd); err == nil {
				t.Fatalf("Apply(abort with a changed %s) was accepted", testCase.name)
			}
		})
	}
}

func TestAbortNeverReopensATerminalRun(t *testing.T) {
	t.Parallel()

	planned := plannedRun(t)
	blocked, _ := applied(t, planned, abortCommand(t, planned, "dispatch-1"))
	next := command(t, blocked, "dispatch-2", run.CommandAbort)
	abort := testAbort(t, blocked, next.Key)
	next.Abort = &abort
	if _, _, err := blocked.Apply(next); !errors.Is(err, run.ErrTerminal) {
		t.Fatalf("Apply(abort on a blocked run) error = %v, want ErrTerminal", err)
	}
}

func TestAbortLeavesTheCandidateAndCorrectionsAsTheyWere(t *testing.T) {
	t.Parallel()

	planned := plannedRun(t)
	cmd := abortCommand(t, planned, "dispatch-1")
	blocked, _ := applied(t, planned, cmd)
	if blocked.Candidate != planned.Candidate {
		t.Fatalf("candidate moved from %v to %v", planned.Candidate, blocked.Candidate)
	}
	if !slices.Equal(blocked.Keys, append(slices.Clone(planned.Keys), cmd.Key)) {
		t.Fatalf("keys = %v, want the plan key and the abort key", blocked.Keys)
	}
}
