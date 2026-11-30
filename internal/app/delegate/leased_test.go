package delegate_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/delegate"
	"github.com/biggs-100/odachi/internal/app/lease"
	"github.com/biggs-100/odachi/internal/app/runstore"
	domaingrant "github.com/biggs-100/odachi/internal/domain/grant"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

const (
	leasedBase    = "1111111111111111111111111111111111111111"
	leasedTree    = "2222222222222222222222222222222222222222"
	leasedOther   = "3333333333333333333333333333333333333333"
	leasedTaskRel = "odd/tasks/0371-deliver-managed-leased.md"
	leasedSurface = "internal/app/delegate/leased.go"
	leasedCommand = "go test ./internal/app/delegate"
	leasedDoc     = `# managed dispatch

## Requirements (verbatim, from the user)
R1 · "Deliver managed leased worker dispatch"

## Steps
- [ ] T1 · dispatch the worker   R1 · route:delegated/odachi-worker · skills:tests
`
)

type leasedFixture struct {
	opts      delegate.DispatchOptions
	deps      delegate.DispatchDeps
	planned   run.Run
	files     fakeFiles
	grants    *fakeGrants
	leases    *fakeLeaseCreator
	runtime   *fakeFreshRuntime
	worktrees *fakeWorktrees
	trees     *fakeTrees
	closer    *fakeCloser
	log       *eventLog
	runsRoot  string
}

type fakeLeaseCreator struct {
	requests  []lease.Request
	baseTree  string
	worktree  string
	createErr error
}

// Create refuses a repeated run/attempt identity the way the durable lease does,
// so a retry that reached the same deterministic identity meets the fence
// instead of allocating a second lease.
func (fake *fakeLeaseCreator) Create(request lease.Request) (lease.Lease, error) {
	for _, existing := range fake.requests {
		if existing.Run == request.Run && existing.Attempt == request.Attempt {
			return lease.Lease{}, fmt.Errorf("%w: the lease of %s/%s already exists", lease.ErrLeaseHeld, request.Run, request.Attempt)
		}
	}
	fake.requests = append(fake.requests, request)
	if fake.createErr != nil {
		return lease.Lease{}, fake.createErr
	}
	draft, err := domainlease.NewDraft(request.Run, request.Attempt, request.Owner, request.Surfaces)
	if err != nil {
		return lease.Lease{}, err
	}
	record, err := draft.Record(request.Base, fake.baseTree, "2026-11-29T10:00:00Z")
	if err != nil {
		return lease.Lease{}, err
	}
	return lease.Lease{Record: record, Worktree: fake.worktree, BaseTree: fake.baseTree}, nil
}

type fakeFreshRuntime struct {
	sessions []delegate.Session
	handles  []*fakeFreshHandle
	startErr error
}

func (fake *fakeFreshRuntime) StartFresh(_ context.Context, request delegate.FreshRequest) (delegate.FreshHandle, error) {
	if fake.startErr != nil {
		return nil, fake.startErr
	}
	session := delegate.Session{ID: domaingrant.SessionID("ses_leased_" + string(rune('a'+len(fake.sessions)))), Model: "anthropic/claude-sonnet-4"}
	fake.sessions = append(fake.sessions, session)
	handle := &fakeFreshHandle{session: session, result: delegate.HandleResult{Output: "worker output", Model: "openai/gpt-5"}}
	fake.handles = append(fake.handles, handle)
	return handle, nil
}

type fakeFreshHandle struct {
	session   delegate.Session
	result    delegate.HandleResult
	err       error
	calls     int
	requests  []delegate.WorkerExecutionRequest
	onExecute func()
}

func (fake *fakeFreshHandle) Session() delegate.Session { return fake.session }

func (fake *fakeFreshHandle) Execute(_ context.Context, request delegate.WorkerExecutionRequest) (delegate.HandleResult, error) {
	fake.calls++
	fake.requests = append(fake.requests, request)
	if fake.onExecute != nil {
		fake.onExecute()
	}
	return fake.result, fake.err
}

type fakeWorktrees struct {
	before []domainlease.Change
	after  []domainlease.Change
	calls  int
	bases  []string
	log    *eventLog
}

type fakeTrees struct {
	tree  string
	err   error
	calls int
	log   *eventLog
}

func (fake *fakeTrees) TreeHash(string) (string, error) {
	fake.calls++
	if fake.log != nil {
		fake.log.add("tree")
	}
	return fake.tree, fake.err
}

type fakeCloser struct {
	err      error
	calls    int
	requests []lease.CloseRequest
	log      *eventLog
}

func (fake *fakeCloser) Close(_ context.Context, request lease.CloseRequest) (lease.Outcome, error) {
	fake.calls++
	fake.requests = append(fake.requests, request)
	if fake.log != nil {
		fake.log.add("close")
	}
	return lease.Outcome{Kind: domainlease.KindStale, WorktreeRemoved: true, RecordRemoved: true}, fake.err
}

func (fake *fakeWorktrees) Changes(_ context.Context, _, baseTree string) ([]domainlease.Change, error) {
	fake.calls++
	fake.bases = append(fake.bases, baseTree)
	if fake.log != nil {
		if fake.calls == 1 {
			fake.log.add("before")
		} else {
			fake.log.add("after")
		}
	}
	if fake.calls == 1 {
		return slices.Clone(fake.before), nil
	}
	return slices.Clone(fake.after), nil
}

func newLeasedFixture(t *testing.T) leasedFixture {
	return newLeasedFixtureWithPendingDecision(t, false)
}

func newLeasedFixtureWithPendingDecision(t *testing.T, pendingDecision bool) leasedFixture {
	t.Helper()
	dir := t.TempDir()
	storeRoot := filepath.Join(dir, "store")
	taskPath := filepath.Join(dir, filepath.FromSlash(leasedTaskRel))
	files := fakeFiles{taskPath: []byte(leasedDoc)}
	digest := sha256.Sum256(files[taskPath])
	authority := run.Authority{
		Mode:      run.ModeChange,
		Task:      run.Task{Path: leasedTaskRel, Digest: run.Digest(digest), Step: "T1", Requirement: "R1"},
		Candidate: run.Candidate{Base: leasedBase, Tree: leasedTree},
		Surfaces:  []string{leasedSurface}, Commands: []string{leasedCommand},
		Policy: run.Revision(1), Timeout: 30 * time.Minute,
	}
	mission := run.Mission{
		Role: run.RoleWorker, Surfaces: []string{leasedSurface}, Commands: []string{leasedCommand},
		Skills: []string{".agents/skills/tests/SKILL.md"}, ReturnBound: 2000,
	}
	phase := run.PhaseImplement
	if pendingDecision {
		phase = run.PhaseAuthorize
	}
	routing := run.Routing{
		Phase: phase, Evidence: run.Evidence{Calls: 2, Lookups: 3, Output: 4000, Context: 12000},
		Resumable: true, Risks: []run.Risk{run.RiskConcurrency}, PendingDecision: pendingDecision,
		Route: run.Route{Kind: run.RouteDelegated, Reason: run.ReasonIndependentParallelism, Trigger: "two disjoint surfaces", Mission: &mission},
	}
	var runID run.RunID
	runID[0], runID[31] = 1, 1
	var stepID run.StepID
	stepID[0], stepID[31] = 2, 2
	runsRoot := store.Path(storeRoot, store.Runs)
	if _, err := runstore.Start(runsRoot, runID, stepID, authority, routing); err != nil {
		t.Fatalf("runstore.Start() error = %v", err)
	}
	genesis, err := runstore.Latest(runsRoot, runID)
	if err != nil {
		t.Fatalf("runstore.Latest() error = %v", err)
	}
	key, err := run.ParseIdempotencyKey("plan-1")
	if err != nil {
		t.Fatal(err)
	}
	planned, _, err := runstore.Apply(runsRoot, run.Command{RunID: runID, Expected: genesis.Revision, Key: key, Kind: run.CommandPlan})
	if err != nil {
		t.Fatalf("runstore.Apply(plan) error = %v", err)
	}

	log := &eventLog{}
	grants := newFakeGrants(log)
	leases := &fakeLeaseCreator{baseTree: leasedTree, worktree: filepath.Join(dir, "leased-worktree")}
	runtime := &fakeFreshRuntime{}
	worktrees := &fakeWorktrees{log: log}
	trees := &fakeTrees{tree: leasedOther, log: log}
	closer := &fakeCloser{log: log}
	nowCalls := 0
	deps := delegate.DispatchDeps{
		Files: files, Grants: grants, Leases: leases, Runtime: runtime,
		Enforcer:    lease.Enforcer{Worktrees: worktrees},
		Trees:       trees,
		Closer:      closer,
		Reconstruct: runstore.Reconstruct, Apply: runstore.Apply,
		Now: func() time.Time {
			nowCalls++
			return time.Date(2026, 11, 29, 10, nowCalls-1, 0, 0, time.UTC)
		},
	}
	key, err = run.ParseIdempotencyKey("dispatch-1")
	if err != nil {
		t.Fatal(err)
	}
	return leasedFixture{
		opts: delegate.DispatchOptions{
			Dir: dir, StoreRoot: storeRoot, RunID: runID, Expected: planned.Revision,
			Key: key, Role: run.RoleWorker, Runtime: "opencode",
		},
		deps: deps, planned: planned, files: files, grants: grants, leases: leases,
		runtime: runtime, worktrees: worktrees, trees: trees, closer: closer, log: log, runsRoot: runsRoot,
	}
}

func TestLeasedDispatchUsesOneGrantAndSessionThenSettlesSuccess(t *testing.T) {
	fixture := newLeasedFixture(t)
	fixture.runtime.handles = nil
	fixture.deps.Runtime = observingRuntime{fresh: fixture.runtime, onStart: func() {
		if len(fixture.runtime.handles) != 1 {
			t.Fatal("fresh handle was not created exactly once")
		}
		fixture.runtime.handles[0].onExecute = func() {
			latest, err := runstore.Latest(fixture.runsRoot, fixture.opts.RunID)
			if err != nil {
				t.Fatalf("Latest() before execution error = %v", err)
			}
			if latest.State != run.StateRunning || len(latest.Attempts) != 1 || latest.Attempts[0].Outcome != run.OutcomePending {
				t.Fatalf("worker ran before durable dispatch: %+v", latest)
			}
		}
	}}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeOK || result.Err != nil {
		t.Fatalf("Dispatch() = %+v, want success", result)
	}
	if result.Replayed || len(fixture.leases.requests) != 1 || len(fixture.runtime.sessions) != 1 || len(fixture.runtime.handles) != 1 {
		t.Fatalf("resources = leases %d sessions %d handles %d replayed %v", len(fixture.leases.requests), len(fixture.runtime.sessions), len(fixture.runtime.handles), result.Replayed)
	}
	if len(fixture.grants.bindings) != 1 || fixture.grants.completeCalls != 1 || fixture.grants.failCalls != 0 {
		t.Fatalf("grant lifecycle = bindings %d complete %d fail %d", len(fixture.grants.bindings), fixture.grants.completeCalls, fixture.grants.failCalls)
	}
	latest, err := runstore.Reconstruct(fixture.runsRoot, fixture.opts.RunID)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	if latest.Run.State != run.StateVerifying || len(latest.Run.Attempts) != 1 {
		t.Fatalf("run = %s with %d attempts", latest.Run.State, len(latest.Run.Attempts))
	}
	attempt := latest.Run.Attempts[0]
	if attempt.Outcome != run.OutcomeSucceeded || attempt.OutputTree != leasedOther || attempt.ObservedModel != "openai/gpt-5" || attempt.FinishedAt == "" {
		t.Fatalf("worker output was not durably settled: %+v", attempt)
	}
	if latest.Run.Candidate != (run.Candidate{Base: leasedBase, Tree: leasedOther}) || latest.Run.CandidateOrigin != run.CandidateWorker || latest.Run.OriginAttempt != attempt.ID {
		t.Fatalf("worker provenance was not installed: %+v", latest.Run)
	}
	if fixture.trees.calls != 1 || fixture.closer.calls != 1 {
		t.Fatalf("capture/cleanup calls = %d/%d, want one each", fixture.trees.calls, fixture.closer.calls)
	}
	if attempt.Grant != fixture.grants.issued.ID || attempt.Session != fixture.runtime.sessions[0].ID {
		t.Fatalf("attempt authority = %s/%s", attempt.Grant, attempt.Session)
	}
}

type observingRuntime struct {
	fresh   *fakeFreshRuntime
	onStart func()
}

func (runtime observingRuntime) StartFresh(ctx context.Context, request delegate.FreshRequest) (delegate.FreshHandle, error) {
	handle, err := runtime.fresh.StartFresh(ctx, request)
	runtime.onStart()
	return handle, err
}

func TestLeasedDispatchRepeatedKeyReturnsRecordedOutcomeWithoutSpendingAgain(t *testing.T) {
	fixture := newLeasedFixture(t)
	first := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if first.Code != delegate.CodeOK {
		t.Fatalf("first Dispatch() = %+v", first)
	}

	second := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if second.Code != delegate.CodeOK || !second.Replayed || second.Err != nil {
		t.Fatalf("second Dispatch() = %+v, want a replay", second)
	}
	if second.Attempt.ID != first.Attempt.ID || second.Attempt.Grant != first.Attempt.Grant || second.Attempt.Session != first.Attempt.Session {
		t.Fatalf("replay changed attempt authority: first %+v second %+v", first.Attempt, second.Attempt)
	}
	if len(fixture.leases.requests) != 1 || len(fixture.grants.bindings) != 1 || len(fixture.runtime.sessions) != 1 || fixture.runtime.handles[0].calls != 1 {
		t.Fatalf("replay spent resources: leases %d grants %d sessions %d executions %d", len(fixture.leases.requests), len(fixture.grants.bindings), len(fixture.runtime.sessions), fixture.runtime.handles[0].calls)
	}
	if fixture.trees.calls != 1 || fixture.grants.completeCalls != 1 || fixture.closer.calls != 2 {
		t.Fatalf("replay recaptured or respent: trees %d complete %d cleanup %d", fixture.trees.calls, fixture.grants.completeCalls, fixture.closer.calls)
	}
}

func TestLeasedDispatchRepeatedKeyReturnsRecordedFailure(t *testing.T) {
	fixture := newLeasedFixture(t)
	fixture.runtime.handles = nil
	fixture.deps.Runtime = failingRuntime{result: delegate.HandleResult{ExitCode: 7}, handle: &fakeFreshHandle{result: delegate.HandleResult{ExitCode: 7}}}
	first := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if first.Code != delegate.CodeBlocked || first.Attempt.Outcome != run.OutcomeFailed {
		t.Fatalf("first Dispatch() = %+v, want failed", first)
	}

	second := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if second.Code != delegate.CodeBlocked || !second.Replayed || second.Attempt.Outcome != run.OutcomeFailed {
		t.Fatalf("second Dispatch() = %+v, want the recorded failure", second)
	}
	if len(fixture.leases.requests) != 1 || len(fixture.grants.bindings) != 1 || fixture.grants.failCalls != 1 {
		t.Fatalf("failure replay spent resources: leases %d grants %d failures %d", len(fixture.leases.requests), len(fixture.grants.bindings), fixture.grants.failCalls)
	}
	if fixture.closer.calls != 2 {
		t.Fatalf("cleanup calls = %d, want the failed settlement retried once", fixture.closer.calls)
	}
}

type failingRuntime struct {
	result delegate.HandleResult
	handle *fakeFreshHandle
}

func (runtime failingRuntime) StartFresh(context.Context, delegate.FreshRequest) (delegate.FreshHandle, error) {
	if runtime.handle.session.ID == "" {
		runtime.handle.session = delegate.Session{ID: "ses_failed_attempt", Model: "anthropic/claude-sonnet-4"}
	}
	return runtime.handle, nil
}

func TestLeasedDispatchRefusesStaleCASBeforeLeaseOrAuthority(t *testing.T) {
	fixture := newLeasedFixture(t)
	key, err := run.ParseIdempotencyKey("cancel-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := runstore.Apply(fixture.runsRoot, run.Command{RunID: fixture.opts.RunID, Expected: fixture.planned.Revision, Key: key, Kind: run.CommandCancel}); err != nil {
		t.Fatalf("Apply(cancel) error = %v", err)
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, run.ErrRevisionConflict) {
		t.Fatalf("Dispatch() error = %v, want stale CAS", result.Err)
	}
	assertNoLeasedSpend(t, fixture)
}

func TestLeasedDispatchRefusesPendingRoutingDecisionBeforeSpending(t *testing.T) {
	fixture := newLeasedFixtureWithPendingDecision(t, true)

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeBlocked || !errors.Is(result.Err, run.ErrPendingDecision) {
		t.Fatalf("Dispatch() = %+v, want a pending-decision refusal", result)
	}
	assertNoLeasedSpend(t, fixture)
	if !strings.Contains(strings.ToLower(result.Message), "pending human decision") {
		t.Fatalf("Dispatch() message = %q, want the pending routing decision", result.Message)
	}
	latest, err := runstore.Latest(fixture.runsRoot, fixture.opts.RunID)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	if latest.State != run.StatePlanned || latest.Revision != fixture.planned.Revision || len(latest.Attempts) != 0 {
		t.Fatalf("pending-decision refusal moved the run: %+v", latest)
	}
}

func TestLeasedDispatchRefusesChangedTaskBytesBeforeSpending(t *testing.T) {
	fixture := newLeasedFixture(t)
	for path, data := range fixture.files {
		fixture.files[path] = []byte(strings.Replace(string(data), "managed dispatch", "changed dispatch", 1))
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, run.ErrInvalidTask) {
		t.Fatalf("Dispatch() error = %v, want a task-binding refusal", result.Err)
	}
	assertNoLeasedSpend(t, fixture)
}

func TestLeasedDispatchBaseMismatchSettlesFailedWithoutRunning(t *testing.T) {
	fixture := newLeasedFixture(t)
	fixture.leases.baseTree = leasedOther

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, delegate.ErrBaseMismatch) {
		t.Fatalf("Dispatch() error = %v, want base mismatch", result.Err)
	}
	if fixture.runtime.handles[0].calls != 0 {
		t.Fatal("worker ran over a mismatched lease")
	}
	assertFailedAttempt(t, fixture, result)
}

func TestLeasedDispatchNonZeroExitSettlesFailed(t *testing.T) {
	fixture := newLeasedFixture(t)
	fixture.deps.Runtime = failingRuntime{result: delegate.HandleResult{ExitCode: 9}, handle: &fakeFreshHandle{result: delegate.HandleResult{ExitCode: 9}}}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeBlocked || result.ExitCode != 9 {
		t.Fatalf("Dispatch() = %+v, want exit 9", result)
	}
	assertFailedAttempt(t, fixture, result)
}

func TestLeasedDispatchJoinedActorFailureKeepsEveryCauseInResult(t *testing.T) {
	fixture := newLeasedFixture(t)
	actorErr := errors.New("actor exited with code 9")
	interruptErr := errors.New("actor interrupt failed")
	fixture.deps.Runtime = failingRuntime{handle: &fakeFreshHandle{err: errors.Join(actorErr, interruptErr)}}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeBlocked || !errors.Is(result.Err, actorErr) || !errors.Is(result.Err, interruptErr) {
		t.Fatalf("Dispatch() error = %v, want both actor and interrupt failures", result.Err)
	}
	for _, want := range []string{actorErr.Error(), interruptErr.Error()} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("Dispatch() message = %q, want %q", result.Message, want)
		}
	}
	assertFailedAttempt(t, fixture, result)
}

func TestLeasedDispatchTimeoutAndCancellationSettleFailed(t *testing.T) {
	for _, testCase := range []struct {
		name string
		err  error
	}{
		{name: "timeout", err: context.DeadlineExceeded},
		{name: "cancellation", err: context.Canceled},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			fixture := newLeasedFixture(t)
			fixture.deps.Runtime = failingRuntime{handle: &fakeFreshHandle{err: testCase.err}}

			result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
			if !errors.Is(result.Err, testCase.err) {
				t.Fatalf("Dispatch() error = %v, want %v", result.Err, testCase.err)
			}
			assertFailedAttempt(t, fixture, result)
		})
	}
}

func TestLeasedDispatchSurfaceViolationSettlesFailed(t *testing.T) {
	fixture := newLeasedFixture(t)
	fixture.worktrees.after = []domainlease.Change{{Path: "outside.go", Kind: domainlease.ChangeAdded, Mode: "100644"}}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, lease.ErrSurfaceViolation) {
		t.Fatalf("Dispatch() error = %v, want surface violation", result.Err)
	}
	assertFailedAttempt(t, fixture, result)
}

func assertNoLeasedSpend(t *testing.T, fixture leasedFixture) {
	t.Helper()
	if len(fixture.leases.requests) != 0 || fixture.grants.issued.ID != (domaingrant.ID{}) || len(fixture.grants.bindings) != 0 || fixture.grants.failCalls != 0 || len(fixture.runtime.sessions) != 0 {
		t.Fatalf("refusal spent resources: leases %d issued grant %s grant bindings %d grant failures %d sessions %d",
			len(fixture.leases.requests), fixture.grants.issued.ID, len(fixture.grants.bindings), fixture.grants.failCalls, len(fixture.runtime.sessions))
	}
}

func assertFailedAttempt(t *testing.T, fixture leasedFixture, result delegate.DispatchResult) {
	t.Helper()
	if result.Code != delegate.CodeBlocked || result.Attempt.Outcome != run.OutcomeFailed {
		t.Fatalf("result = %+v, want a failed attempt", result)
	}
	latest, err := runstore.Reconstruct(fixture.runsRoot, fixture.opts.RunID)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	if latest.Run.State != run.StateCorrectionRequired || len(latest.Run.Attempts) != 1 {
		t.Fatalf("run = %s with %d attempts", latest.Run.State, len(latest.Run.Attempts))
	}
	attempt := latest.Run.Attempts[0]
	if attempt.Outcome != run.OutcomeFailed || attempt.OutputTree != "" || attempt.FinishedAt == "" || attempt.ObservedModel == "" {
		t.Fatalf("failure was not durably settled: %+v", attempt)
	}
	if fixture.grants.failCalls != 1 || fixture.grants.completeCalls != 0 {
		t.Fatalf("grant lifecycle = complete %d fail %d", fixture.grants.completeCalls, fixture.grants.failCalls)
	}
	if fixture.closer.calls != 1 {
		t.Fatalf("cleanup calls = %d, want one after durable failure", fixture.closer.calls)
	}
}

func TestLeasedDispatchOrdersCaptureGrantSettlementAndCleanup(t *testing.T) {
	fixture := newLeasedFixture(t)
	fixture.deps.Apply = func(root string, command run.Command) (run.Run, run.Event, error) {
		switch command.Kind {
		case run.CommandDispatch:
			fixture.log.add("dispatch")
		case run.CommandSettle:
			fixture.log.add("settle")
		}
		return runstore.Apply(root, command)
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeOK {
		t.Fatalf("Dispatch() = %+v", result)
	}
	want := []string{"issue", "claim", "bind", "dispatch", "before", "after", "tree", "complete", "settle", "close"}
	if got := fixture.log.snapshot(); !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestLeasedDispatchCaptureFailureSettlesFailedBeforeCleanup(t *testing.T) {
	fixture := newLeasedFixture(t)
	captureErr := errors.New("cannot capture output")
	fixture.trees.err = captureErr
	fixture.deps.Apply = func(root string, command run.Command) (run.Run, run.Event, error) {
		switch command.Kind {
		case run.CommandDispatch:
			fixture.log.add("dispatch")
		case run.CommandSettle:
			fixture.log.add("settle")
		}
		return runstore.Apply(root, command)
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, captureErr) {
		t.Fatalf("Dispatch() error = %v, want capture failure", result.Err)
	}
	assertFailedAttempt(t, fixture, result)
	want := []string{"issue", "claim", "bind", "dispatch", "before", "after", "tree", "fail", "settle", "close"}
	if got := fixture.log.snapshot(); !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	if result.Run.Candidate != fixture.planned.Candidate {
		t.Fatalf("capture failure replaced the candidate: %+v", result.Run.Candidate)
	}
}

func TestLeasedDispatchGrantCompletionFailureSettlesFailedButPreservesTheLease(t *testing.T) {
	fixture := newLeasedFixture(t)
	completeErr := errors.New("cannot complete grant")
	fixture.grants.completeErr = completeErr

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, completeErr) || result.Attempt.Outcome != run.OutcomeFailed {
		t.Fatalf("Dispatch() = %+v, want failed settlement after grant completion refusal", result)
	}
	if fixture.grants.completeCalls != 1 || fixture.grants.failCalls != 1 || fixture.closer.calls != 0 {
		t.Fatalf("authority/cleanup = complete %d fail %d close %d", fixture.grants.completeCalls, fixture.grants.failCalls, fixture.closer.calls)
	}
	latest, err := runstore.Latest(fixture.runsRoot, fixture.opts.RunID)
	if err != nil || latest.State != run.StateCorrectionRequired || latest.Candidate != fixture.planned.Candidate {
		t.Fatalf("run = %+v, %v; want durable failure over the original candidate", latest, err)
	}
}

func TestLeasedDispatchSuccessfulSettlementFailurePreservesThePendingLease(t *testing.T) {
	fixture := newLeasedFixture(t)
	settleErr := errors.New("cannot publish success")
	fixture.deps.Apply = func(root string, command run.Command) (run.Run, run.Event, error) {
		if command.Kind == run.CommandSettle {
			return run.Run{}, run.Event{}, settleErr
		}
		return runstore.Apply(root, command)
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, settleErr) || result.Attempt.Outcome != run.OutcomePending || result.Run.State != run.StateRunning {
		t.Fatalf("Dispatch() = %+v, want the pending attempt preserved", result)
	}
	if fixture.grants.completeCalls != 1 || fixture.grants.failCalls != 0 || fixture.closer.calls != 0 {
		t.Fatalf("authority/cleanup = complete %d fail %d close %d", fixture.grants.completeCalls, fixture.grants.failCalls, fixture.closer.calls)
	}
}

func TestLeasedDispatchFailedSettlementFailurePreservesThePendingLease(t *testing.T) {
	fixture := newLeasedFixture(t)
	actorErr := errors.New("actor failed")
	settleErr := errors.New("cannot publish failure")
	fixture.deps.Runtime = failingRuntime{handle: &fakeFreshHandle{err: actorErr}}
	fixture.deps.Apply = func(root string, command run.Command) (run.Run, run.Event, error) {
		if command.Kind == run.CommandSettle {
			return run.Run{}, run.Event{}, settleErr
		}
		return runstore.Apply(root, command)
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, actorErr) || !errors.Is(result.Err, settleErr) || result.Attempt.Outcome != run.OutcomePending {
		t.Fatalf("Dispatch() = %+v, want both failures and the pending attempt", result)
	}
	if fixture.grants.failCalls != 1 || fixture.closer.calls != 0 {
		t.Fatalf("authority/cleanup = fail %d close %d", fixture.grants.failCalls, fixture.closer.calls)
	}
}

func TestLeasedDispatchCleanupFailureIsPartialSuccessAndReplayRetriesOnlyCleanup(t *testing.T) {
	fixture := newLeasedFixture(t)
	cleanupErr := errors.New("cannot clean lease")
	fixture.closer.err = cleanupErr

	first := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if first.Code != delegate.CodeBlocked || !first.PartialSuccess || !errors.Is(first.Err, cleanupErr) {
		t.Fatalf("first Dispatch() = %+v, want blocked partial success", first)
	}
	if first.Run.State != run.StateVerifying || first.Attempt.Outcome != run.OutcomeSucceeded || first.Run.Candidate.Tree != leasedOther {
		t.Fatalf("partial success lost durable output: run=%+v attempt=%+v", first.Run, first.Attempt)
	}
	fixture.closer.err = nil
	second := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if second.Code != delegate.CodeOK || !second.Replayed || second.Err != nil {
		t.Fatalf("second Dispatch() = %+v, want cleanup replay", second)
	}
	if fixture.closer.calls != 2 || fixture.trees.calls != 1 || fixture.grants.completeCalls != 1 || fixture.grants.failCalls != 0 {
		t.Fatalf("replay respent: close %d tree %d complete %d fail %d", fixture.closer.calls, fixture.trees.calls, fixture.grants.completeCalls, fixture.grants.failCalls)
	}
	if len(fixture.leases.requests) != 1 || len(fixture.runtime.sessions) != 1 || fixture.runtime.handles[0].calls != 1 {
		t.Fatalf("replay created resources: leases %d sessions %d executions %d", len(fixture.leases.requests), len(fixture.runtime.sessions), fixture.runtime.handles[0].calls)
	}
	journal, err := runstore.Reconstruct(fixture.runsRoot, fixture.opts.RunID)
	if err != nil {
		t.Fatal(err)
	}
	settlements := 0
	for _, event := range journal.Events {
		if event.Kind == run.CommandSettle {
			settlements++
		}
	}
	if settlements != 1 {
		t.Fatalf("settlement events = %d, want one", settlements)
	}
}

func TestLeasedDispatchFailedAttemptCleanupFailureRetriesWithoutRespending(t *testing.T) {
	fixture := newLeasedFixture(t)
	actorErr := errors.New("actor failed")
	cleanupErr := errors.New("cannot clean failed lease")
	fixture.deps.Runtime = failingRuntime{handle: &fakeFreshHandle{err: actorErr}}
	fixture.closer.err = cleanupErr

	first := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(first.Err, actorErr) || !errors.Is(first.Err, cleanupErr) || first.Attempt.Outcome != run.OutcomeFailed {
		t.Fatalf("first Dispatch() = %+v, want durable failure plus cleanup refusal", first)
	}
	fixture.closer.err = nil
	second := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if second.Code != delegate.CodeBlocked || !second.Replayed || second.Attempt.Outcome != run.OutcomeFailed {
		t.Fatalf("second Dispatch() = %+v, want failed cleanup replay", second)
	}
	if fixture.closer.calls != 2 || fixture.grants.failCalls != 1 || len(fixture.runtime.sessions) != 0 {
		t.Fatalf("failure replay respent: close %d fail %d sessions %d", fixture.closer.calls, fixture.grants.failCalls, len(fixture.runtime.sessions))
	}
}

// fakeDispatchLock reports what the adapter saw: a taken-over abandoned lock,
// announced in the stale line, or a live refusal.
type fakeDispatchLock struct {
	notice   string
	refusal  string
	released int
}

func (fake *fakeDispatchLock) Acquire(string, string) (bool, string, error) {
	if fake.refusal != "" {
		return false, fake.refusal, nil
	}
	return true, fake.notice, nil
}

func (fake *fakeDispatchLock) Release() error {
	fake.released++
	return nil
}

// TestLeasedDispatchKeepsTheTakenOverLockNotice: taking over an abandoned lock
// is an announcement the human has to see, so a successful dispatch and a
// dispatch that settles a failed attempt both carry it instead of dropping it.
func TestLeasedDispatchKeepsTheTakenOverLockNotice(t *testing.T) {
	const notice = "there was an old lock from start, 20m0s ago; I took it"

	t.Run("success", func(t *testing.T) {
		fixture := newLeasedFixture(t)
		guard := &fakeDispatchLock{notice: notice}
		fixture.deps.Lock = guard

		result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
		if result.Code != delegate.CodeOK || result.Notice != notice {
			t.Fatalf("Dispatch() = %+v, want a successful dispatch that keeps the takeover notice", result)
		}
		if guard.released != 1 {
			t.Fatalf("lock releases = %d, want the lock freed once", guard.released)
		}
	})

	t.Run("blocked", func(t *testing.T) {
		fixture := newLeasedFixture(t)
		guard := &fakeDispatchLock{notice: notice}
		fixture.deps.Lock = guard
		fixture.deps.Runtime = failingRuntime{result: delegate.HandleResult{ExitCode: 9}, handle: &fakeFreshHandle{result: delegate.HandleResult{ExitCode: 9}}}

		result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
		if result.Code != delegate.CodeBlocked || result.Notice != notice {
			t.Fatalf("Dispatch() = %+v, want a blocked dispatch that keeps the takeover notice", result)
		}
		assertFailedAttempt(t, fixture, result)
		if guard.released != 1 {
			t.Fatalf("lock releases = %d, want the lock freed once", guard.released)
		}
	})
}

func TestLeasedDispatchReplayOfPendingAttemptDoesNotRespawnOrClean(t *testing.T) {
	fixture := newLeasedFixture(t)
	key, err := run.ParseIdempotencyKey("dispatch-pending")
	if err != nil {
		t.Fatal(err)
	}
	var grantID domaingrant.ID
	grantID[0], grantID[31] = 44, 44
	var attemptID run.AttemptID
	attemptID[0], attemptID[31] = 45, 45
	mission, err := fixture.planned.MissionFor(run.RoleWorker)
	if err != nil {
		t.Fatal(err)
	}
	pending := run.Attempt{
		ID: attemptID, Run: fixture.opts.RunID, Role: run.RoleWorker, Runtime: "opencode",
		Grant: grantID, Session: "ses_pending_replay", Candidate: fixture.planned.Candidate,
		Mission: mission, StartedAt: "2026-11-29T10:00:00Z", Outcome: run.OutcomePending,
	}
	if _, _, err := runstore.Apply(fixture.runsRoot, run.Command{
		RunID: fixture.opts.RunID, Expected: fixture.planned.Revision, Key: key,
		Kind: run.CommandDispatch, Attempt: &pending,
	}); err != nil {
		t.Fatal(err)
	}
	fixture.opts.Key = key

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeBlocked || !result.Replayed || !errors.Is(result.Err, run.ErrAttemptPending) {
		t.Fatalf("Dispatch() = %+v, want a blocked pending replay", result)
	}
	if len(fixture.leases.requests) != 0 || len(fixture.grants.bindings) != 0 || len(fixture.runtime.sessions) != 0 || fixture.trees.calls != 0 || fixture.closer.calls != 0 {
		t.Fatalf("pending replay spent resources: %+v", fixture)
	}
}
