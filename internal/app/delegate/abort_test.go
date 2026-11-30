package delegate_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/delegate"
	"github.com/biggs-100/odachi/internal/app/lease"
	"github.com/biggs-100/odachi/internal/app/runstore"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
)

// badSessionRuntime hands back a fresh handle whose session the run must refuse.
type badSessionRuntime struct {
	inner   *fakeFreshRuntime
	session delegate.Session
}

func (runtime badSessionRuntime) StartFresh(ctx context.Context, request delegate.FreshRequest) (delegate.FreshHandle, error) {
	handle, err := runtime.inner.StartFresh(ctx, request)
	if err != nil {
		return nil, err
	}
	return badSessionHandle{handle: handle, session: runtime.session}, nil
}

type badSessionHandle struct {
	handle  delegate.FreshHandle
	session delegate.Session
}

func (handle badSessionHandle) Session() delegate.Session { return handle.session }

func (handle badSessionHandle) Execute(ctx context.Context, request delegate.WorkerExecutionRequest) (delegate.HandleResult, error) {
	return handle.handle.Execute(ctx, request)
}

// orderedCloser proves the abort is durable before the exact lease is closed.
type orderedCloser struct {
	inner    *fakeCloser
	runsRoot string
	id       run.RunID
	calls    int
	order    []string
}

func (closer *orderedCloser) Close(ctx context.Context, request lease.CloseRequest) (lease.Outcome, error) {
	closer.calls++
	outcome, err := closer.inner.Close(ctx, request)
	journal, reconstructErr := runstore.Reconstruct(closer.runsRoot, closer.id)
	switch {
	case reconstructErr != nil:
		closer.order = append(closer.order, "close-without-journal")
	case journal.Run.Abort == nil:
		closer.order = append(closer.order, "close-before-abort")
	default:
		closer.order = append(closer.order, "close-after-abort")
	}
	return outcome, err
}

// abortingFixture is one planned dispatch whose authority boundary the test can
// break at the stage it names.
type abortingFixture struct {
	leasedFixture
	closer *orderedCloser
}

func newAbortingFixture(t *testing.T) abortingFixture {
	t.Helper()
	base := newLeasedFixture(t)
	closer := &orderedCloser{inner: base.closer, runsRoot: base.runsRoot, id: base.opts.RunID}
	base.deps.Closer = closer
	return abortingFixture{leasedFixture: base, closer: closer}
}

// TestDispatchAbortsBeforeCleanupAtEveryPreAppendStage: each failure before the
// dispatch append records the exact abort and only then closes the exact lease.
func TestDispatchAbortsBeforeCleanupAtEveryPreAppendStage(t *testing.T) {
	tests := []struct {
		name   string
		stage  run.AbortStage
		change func(t *testing.T, fixture *abortingFixture)
	}{
		{
			name:  "grant issue",
			stage: run.AbortGrantIssue,
			change: func(_ *testing.T, fixture *abortingFixture) {
				fixture.grants.issueErr = errors.New("grant store refused the issue")
			},
		},
		{
			name:  "grant claim",
			stage: run.AbortGrantClaim,
			change: func(_ *testing.T, fixture *abortingFixture) {
				fixture.grants.claimErr = errors.New("grant store refused the claim")
			},
		},
		{
			name:  "start fresh",
			stage: run.AbortStartFresh,
			change: func(_ *testing.T, fixture *abortingFixture) {
				fixture.runtime.startErr = errors.New("the runtime is unavailable")
			},
		},
		{
			name:  "session",
			stage: run.AbortSession,
			change: func(_ *testing.T, fixture *abortingFixture) {
				fixture.deps.Runtime = badSessionRuntime{inner: fixture.runtime, session: delegate.Session{Model: "vendor/default"}}
			},
		},
		{
			name:  "bind session",
			stage: run.AbortBindSession,
			change: func(_ *testing.T, fixture *abortingFixture) {
				fixture.grants.bindErr = errors.New("the grant store refused the session")
			},
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			fixture := newAbortingFixture(t)
			testCase.change(t, &fixture)

			result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
			if result.Code != delegate.CodeBlocked || result.Err == nil {
				t.Fatalf("Dispatch() = %+v, want a blocked failure", result)
			}
			if !result.Aborted || result.Abort == nil {
				t.Fatalf("Dispatch() = %+v, want a durable abort", result)
			}
			if result.Abort.Stage != testCase.stage {
				t.Fatalf("abort stage = %s, want %s", result.Abort.Stage, testCase.stage)
			}
			if len(fixture.leases.requests) != 1 {
				t.Fatalf("leases created = %d, want one", len(fixture.leases.requests))
			}
			if !slices.Contains(fixture.closer.order, "close-after-abort") || len(fixture.closer.order) != 1 {
				t.Fatalf("cleanup order = %v, want one close after a durable abort", fixture.closer.order)
			}
			journal, err := runstore.Reconstruct(fixture.runsRoot, fixture.opts.RunID)
			if err != nil {
				t.Fatalf("Reconstruct() error = %v", err)
			}
			if journal.Run.State != run.StateBlocked || journal.Run.Abort == nil {
				t.Fatalf("run = %+v, want a durable abort", journal.Run)
			}
			if len(journal.Run.Attempts) != 0 {
				t.Fatalf("the abort created %d attempts", len(journal.Run.Attempts))
			}
			if journal.Run.Abort.Stage != testCase.stage || journal.Run.BlockReason != journal.Run.Abort.Reason {
				t.Fatalf("durable abort = %+v", journal.Run.Abort)
			}
			if journal.Events[len(journal.Events)-1].Kind != run.CommandAbort {
				t.Fatalf("last event = %s, want abort", journal.Events[len(journal.Events)-1].Kind)
			}
		})
	}
}

// TestDispatchPreservesTheLeaseWhenTheAbortCannotBeWritten: no durable evidence
// means no cleanup, no spawn, and a same-key retry that cannot allocate a second
// lease still fails closed.
func TestDispatchPreservesTheLeaseWhenTheAbortCannotBeWritten(t *testing.T) {
	fixture := newAbortingFixture(t)
	fixture.grants.issueErr = errors.New("grant store refused the issue")
	broken := errors.New("the journal is unwritable")
	fixture.deps.Apply = func(root string, cmd run.Command) (run.Run, run.Event, error) {
		if cmd.Kind == run.CommandAbort {
			return run.Run{}, run.Event{}, broken
		}
		return runstore.Apply(root, cmd)
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeBlocked || !errors.Is(result.Err, broken) {
		t.Fatalf("Dispatch() = %+v, want the journal failure", result)
	}
	if result.Aborted || result.Abort != nil {
		t.Fatalf("Dispatch() = %+v, want no claimed abort", result)
	}
	if len(fixture.closer.order) != 0 || fixture.closer.inner.calls != 0 {
		t.Fatalf("cleanup ran without a durable abort: %v", fixture.closer.order)
	}
	journal, err := runstore.Reconstruct(fixture.runsRoot, fixture.opts.RunID)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	if journal.Run.State != run.StatePlanned || journal.Run.Abort != nil {
		t.Fatalf("run = %+v, want the preserved planned revision", journal.Run)
	}

	// The retry reaches the same deterministic lease, meets the no-replace
	// fence, and reconciles the journal instead of creating anything.
	retry := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if retry.Code != delegate.CodeBlocked {
		t.Fatalf("retry = %+v, want a blocked reconciliation", retry)
	}
	if len(fixture.leases.requests) != 1 {
		t.Fatalf("retry created another lease: %d requests", len(fixture.leases.requests))
	}
	if len(fixture.runtime.handles) != 0 || fixture.grants.completeCalls != 0 {
		t.Fatal("the retry spent a session or a grant")
	}
	if fixture.closer.calls != 0 {
		t.Fatalf("the retry closed a lease without a durable abort: %d", fixture.closer.calls)
	}
}

// TestDispatchSameKeyReplayAfterAnAbortNeverSpendsAuthority: the recorded abort
// answers the key, retries only the cleanup and never creates a lease, grant or
// session again.
func TestDispatchSameKeyReplayAfterAnAbortNeverSpendsAuthority(t *testing.T) {
	fixture := newAbortingFixture(t)
	fixture.grants.issueErr = errors.New("grant store refused the issue")

	first := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !first.Aborted || first.Replayed {
		t.Fatalf("first dispatch = %+v, want a fresh abort", first)
	}
	bound := len(fixture.grants.bindings)

	second := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if second.Code != delegate.CodeBlocked || !second.Replayed || !second.Aborted {
		t.Fatalf("replay = %+v, want the recorded abort", second)
	}
	if second.Abort == nil || second.Abort.Attempt != first.Abort.Attempt {
		t.Fatalf("replay abort = %+v, want the recorded identity", second.Abort)
	}
	if len(fixture.leases.requests) != 1 {
		t.Fatalf("leases created = %d, want one", len(fixture.leases.requests))
	}
	if len(fixture.grants.bindings) != bound || len(fixture.runtime.sessions) != 0 || len(fixture.runtime.handles) != 0 {
		t.Fatalf("replay spent authority: bindings %d sessions %d handles %d",
			len(fixture.grants.bindings), len(fixture.runtime.sessions), len(fixture.runtime.handles))
	}
	if fixture.closer.inner.calls != 2 {
		t.Fatalf("cleanup calls = %d, want the initial close and one replay retry", fixture.closer.inner.calls)
	}
	for _, request := range fixture.closer.inner.requests {
		if request.Run != first.Abort.Run || request.Attempt != first.Abort.Attempt {
			t.Fatalf("cleanup request = %+v, want the abort's exact lease", request)
		}
	}
}

// TestDispatchPreservesTheLeaseAcrossAConcurrentRevision: a CAS conflict whose
// journal moved without this key never rebases and never respawns.
func TestDispatchPreservesTheLeaseAcrossAConcurrentRevision(t *testing.T) {
	fixture := newAbortingFixture(t)
	conflict := fmt.Errorf("%w: expected 2, run is at 3", run.ErrRevisionConflict)
	fixture.deps.Apply = func(root string, cmd run.Command) (run.Run, run.Event, error) {
		if cmd.Kind != run.CommandDispatch {
			return runstore.Apply(root, cmd)
		}
		if _, _, err := runstore.Apply(root, run.Command{
			RunID: cmd.RunID, Expected: cmd.Expected, Key: "concurrent-block",
			Kind: run.CommandBlock, Reason: "a concurrent writer blocked the run",
		}); err != nil {
			t.Fatalf("concurrent Apply() error = %v", err)
		}
		return run.Run{}, run.Event{}, conflict
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeBlocked {
		t.Fatalf("Dispatch() = %+v, want a blocked reconcile", result)
	}
	if result.Aborted || result.Abort != nil {
		t.Fatalf("Dispatch() = %+v, want no abort on an unseen revision", result)
	}
	if fixture.closer.calls != 0 {
		t.Fatalf("cleanup ran on an unseen revision: %d", fixture.closer.calls)
	}
	journal, err := runstore.Reconstruct(fixture.runsRoot, fixture.opts.RunID)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	if journal.Run.Abort != nil || journal.Run.State != run.StateBlocked || journal.Run.Revision != 3 {
		t.Fatalf("run = %+v, want the foreign block preserved", journal.Run)
	}
	if len(fixture.leases.requests) != 1 {
		t.Fatalf("leases created = %d, want one", len(fixture.leases.requests))
	}
}

// TestDispatchReconcilesAnUnknownAppendOutcome: an intact revision permits one
// abort attempt; a dispatch that was actually recorded stays pending.
func TestDispatchReconcilesAnUnknownAppendOutcome(t *testing.T) {
	t.Run("intact revision writes the abort", func(t *testing.T) {
		fixture := newAbortingFixture(t)
		unknown := errors.New("the append outcome is unknown")
		fixture.deps.Apply = func(root string, cmd run.Command) (run.Run, run.Event, error) {
			if cmd.Kind == run.CommandDispatch {
				return run.Run{}, run.Event{}, unknown
			}
			return runstore.Apply(root, cmd)
		}

		result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
		if result.Code != delegate.CodeBlocked || !result.Aborted {
			t.Fatalf("Dispatch() = %+v, want a durable abort", result)
		}
		if !slices.Contains(fixture.closer.order, "close-after-abort") {
			t.Fatalf("cleanup order = %v, want a close after the abort", fixture.closer.order)
		}
		if result.Abort.Stage != run.AbortDispatchAppend {
			t.Fatalf("abort stage = %s, want %s", result.Abort.Stage, run.AbortDispatchAppend)
		}
	})

	t.Run("recorded dispatch stays pending", func(t *testing.T) {
		fixture := newAbortingFixture(t)
		unknown := errors.New("the append outcome is unknown")
		fixture.deps.Apply = func(root string, cmd run.Command) (run.Run, run.Event, error) {
			if cmd.Kind != run.CommandDispatch {
				return runstore.Apply(root, cmd)
			}
			if _, _, err := runstore.Apply(root, cmd); err != nil {
				t.Fatalf("Apply(dispatch) error = %v", err)
			}
			return run.Run{}, run.Event{}, unknown
		}

		result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
		if result.Code != delegate.CodeBlocked || !result.Replayed {
			t.Fatalf("Dispatch() = %+v, want the recorded pending dispatch", result)
		}
		if result.Aborted || result.Abort != nil {
			t.Fatalf("Dispatch() = %+v, want no abort over a recorded dispatch", result)
		}
		if fixture.closer.calls != 0 {
			t.Fatalf("cleanup ran for a pending dispatch: %d", fixture.closer.calls)
		}
	})
}

// TestDispatchReconcilesAConflictWithARecordedAbort: when the append conflicts
// because another writer recorded the abort first, the recorded evidence answers
// the key and cleanup still runs.
func TestDispatchReconcilesAConflictWithARecordedAbort(t *testing.T) {
	fixture := newAbortingFixture(t)
	conflict := fmt.Errorf("%w: expected 2, run is at 3", run.ErrRevisionConflict)
	fixture.deps.Apply = func(root string, cmd run.Command) (run.Run, run.Event, error) {
		if cmd.Kind != run.CommandDispatch {
			return runstore.Apply(root, cmd)
		}
		abort := *fixtureAbortFor(t, fixture.planned, fixture.opts.Key)
		if _, _, err := runstore.Apply(root, run.Command{
			RunID: cmd.RunID, Expected: cmd.Expected, Key: cmd.Key,
			Kind: run.CommandAbort, Abort: &abort,
		}); err != nil {
			t.Fatalf("concurrent abort Apply() error = %v", err)
		}
		return run.Run{}, run.Event{}, conflict
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeBlocked || !result.Aborted {
		t.Fatalf("Dispatch() = %+v, want the recorded abort", result)
	}
	if !slices.Contains(fixture.closer.order, "close-after-abort") {
		t.Fatalf("cleanup order = %v, want a close after the abort", fixture.closer.order)
	}
	if len(fixture.leases.requests) != 1 {
		t.Fatalf("leases created = %d, want one", len(fixture.leases.requests))
	}
}

// fixtureAbortFor is the exact abort one failed dispatch of this fixture records.
func fixtureAbortFor(t *testing.T, planned run.Run, key run.IdempotencyKey) *run.Abort {
	t.Helper()
	attempt, err := run.AttemptIDFor(planned.ID, key)
	if err != nil {
		t.Fatalf("AttemptIDFor() error = %v", err)
	}
	leaseID, err := domainlease.NewID(planned.ID, attempt)
	if err != nil {
		t.Fatalf("domainlease.NewID() error = %v", err)
	}
	owner := "odachi/" + planned.ID.String()
	record := domainlease.Record{
		ID: leaseID, Run: planned.ID, Attempt: attempt, Owner: owner,
		BaseCommit: planned.Candidate.Base, BaseTree: planned.Candidate.Tree,
		Surfaces: []string{leasedSurface}, CreatedAt: "2026-11-29T10:00:00Z",
	}
	return &run.Abort{
		Run: planned.ID, Key: key, Attempt: attempt, Stage: run.AbortGrantIssue,
		Reason: "the delegation grant could not be issued",
		Lease:  run.LeaseID(record.ID), Owner: record.Owner,
		BaseCommit: record.BaseCommit, BaseTree: record.BaseTree,
		Surfaces: record.Surfaces, CreatedAt: record.CreatedAt, OccurredAt: "2026-11-29T10:00:00Z",
	}
}

// TestDispatchAttemptIdentityIsDerivedFromTheKey: the attempt the journal holds
// is the identity the run and the key derive, so a retry cannot allocate
// another lease.
func TestDispatchAttemptIdentityIsDerivedFromTheKey(t *testing.T) {
	fixture := newLeasedFixture(t)

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeOK {
		t.Fatalf("Dispatch() = %+v, want success", result)
	}
	want, err := run.AttemptIDFor(fixture.opts.RunID, fixture.opts.Key)
	if err != nil {
		t.Fatalf("AttemptIDFor() error = %v", err)
	}
	if result.Attempt.ID != want || fixture.leases.requests[0].Attempt != want {
		t.Fatalf("attempt = %v, want the derived %v", result.Attempt.ID, want)
	}
	if fixture.leases.requests[0].Attempt != want {
		t.Fatalf("lease attempt = %v, want %v", fixture.leases.requests[0].Attempt, want)
	}
}

// TestDispatchRecordsALongNonASCIIAbortReasonIntact: a truncated reason never
// splits a multi-byte character, so the durable abort is still a value the
// domain accepts.
func TestDispatchRecordsALongNonASCIIAbortReasonIntact(t *testing.T) {
	fixture := newAbortingFixture(t)
	fixture.grants.issueErr = errors.New(strings.Repeat("la concesión no pudo emitirse — ", 20))

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !result.Aborted || result.Abort == nil {
		t.Fatalf("Dispatch() = %+v, want a durable abort", result)
	}
	if len(result.Abort.Reason) > 512 || result.Abort.Reason == "" {
		t.Fatalf("reason length = %d, want a bounded non-empty line", len(result.Abort.Reason))
	}
	journal, err := runstore.Reconstruct(fixture.runsRoot, fixture.opts.RunID)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	if journal.Run.Abort == nil || journal.Run.Abort.Reason != result.Abort.Reason {
		t.Fatalf("durable abort = %+v, want the reported reason", journal.Run.Abort)
	}
}
