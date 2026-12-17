package delegate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/app/lease"
	"github.com/biggs-100/odachi/internal/app/lock"
	"github.com/biggs-100/odachi/internal/app/runstore"
	domaingrant "github.com/biggs-100/odachi/internal/domain/grant"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

var (
	// ErrInvalidDispatch names a managed dispatch whose options or recorded
	// mission cannot authorize a worker attempt.
	ErrInvalidDispatch = errors.New("invalid managed worker dispatch")
	// ErrBaseMismatch names a lease created over a different commit or tree from
	// the run candidate. Worker output may differ later; its starting base may not.
	ErrBaseMismatch = errors.New("lease base does not match the run candidate")
)

// The managed runtimes a dispatch may name. OpenCode is the default and
// Command Code the second verified fresh-session runtime.
const (
	RuntimeOpenCode    = "opencode"
	RuntimeCommandCode = "commandcode"
)

// DispatchOptions identifies one existing Planned run and one caller intent.
// StoreRoot is the clone-local odachi store, not a path supplied by the worker.
type DispatchOptions struct {
	Dir       string
	StoreRoot string
	RunID     run.RunID
	Expected  run.Revision
	Key       run.IdempotencyKey
	Role      run.Role
	Runtime   string
	Model     string
}

// LeaseCreator is the durable lease boundary. Production wraps lease.Create;
// tests supply a deterministic creator and still exercise the application order.
type LeaseCreator interface {
	Create(lease.Request) (lease.Lease, error)
}

// OutputTrees captures the leased worktree through Git's immutable object store.
// It has no commit or real-index operation.
type OutputTrees interface {
	TreeHash(root string) (string, error)
}

// LeaseCloser closes one exact settled lease through the durable recovery
// cleanup. It grants no delivery authority and is safe to retry after a crash.
type LeaseCloser interface {
	Close(context.Context, lease.CloseRequest) (lease.Outcome, error)
}

// FreshRequest binds a new runtime session to the leased directory and optional
// planned model. It has no existing-session or resume field.
type FreshRequest struct {
	Dir   string
	Model string
}

// WorkerExecutionRequest carries only the prompt. The fresh handle owns its
// session, so a caller cannot submit to an arbitrary existing actor.
type WorkerExecutionRequest struct {
	Prompt string
}

// HandleResult is one actor execution. ExitCode lets a shell-shaped fake report
// a non-zero exit with a nil error, matching the existing executor contract.
type HandleResult struct {
	Output   string
	ExitCode int
	Model    string
}

// FreshHandle is one created session waiting for one prompt. Session exposes the
// observed creation facts needed by the pending journal record.
type FreshHandle interface {
	Session() Session
	Execute(context.Context, WorkerExecutionRequest) (HandleResult, error)
}

// FreshRuntime creates one fresh handle per attempt. It offers no resume,
// continue, fork or submit-to-existing-session operation.
type FreshRuntime interface {
	StartFresh(context.Context, FreshRequest) (FreshHandle, error)
}

// DispatchDeps are the application boundaries one managed dispatch composes.
// Reconstruct and Apply are explicit so the CLI and tests use the same runstore
// contracts. A nil Lock is allowed only for deterministic in-process tests;
// production holds the clone lock through the durable dispatch append.
type DispatchDeps struct {
	Files        Files
	Grants       Grants
	Leases       LeaseCreator
	Runtime      FreshRuntime
	Trees        OutputTrees
	Closer       LeaseCloser
	Enforcer     lease.Enforcer
	Reconstruct  func(string, run.RunID) (runstore.Journal, error)
	Apply        func(string, run.Command) (run.Run, run.Event, error)
	Now          func() time.Time
	AttemptIDFor func(run.RunID, run.IdempotencyKey) (run.AttemptID, error)
	Lock         lock.Lock
}

// DispatchResult is the durable outcome plus the resources this call observed.
// A successful worker settles Verifying before cleanup. PartialSuccess is true
// when that settlement is durable but exact-lease cleanup still needs replay.
// Replayed is true when the key was already recorded. Aborted names a dispatch
// that failed before its attempt had authority: Abort is the durable record and
// the run is Blocked with no attempt of its own. Notice is the announcement of a
// lock that was taken over; empty when the lock was free.
type DispatchResult struct {
	Code           int
	Message        string
	Notice         string
	Run            run.Run
	Event          run.Event
	Attempt        run.Attempt
	Lease          lease.Lease
	Output         string
	ExitCode       int
	Cleanup        lease.Outcome
	PartialSuccess bool
	Replayed       bool
	Aborted        bool
	Abort          *run.Abort
	Err            error
}

// Dispatch records and runs one managed worker from an existing Planned journal.
// The key is reconciled before a lease, grant or session is created. The clone
// lock covers that reconciliation through the pending dispatch append; after the
// append, a retry returns the recorded attempt instead of spawning another actor.
func Dispatch(ctx context.Context, opts DispatchOptions, deps DispatchDeps) (result DispatchResult) {
	if opts.Runtime == "" {
		opts.Runtime = RuntimeOpenCode
	}
	if ctx == nil {
		return blockedDispatch(ErrInvalidDispatch, "the dispatch context is missing")
	}
	if err := validateDispatchOptions(opts); err != nil {
		return blockedDispatch(err, err.Error())
	}
	if deps.Reconstruct == nil || deps.Apply == nil {
		return blockedDispatch(ErrInvalidDispatch, "the run journal boundary is not wired")
	}

	held := lock.Take(deps.Lock, opts.StoreRoot, "run-dispatch")
	if held.Refusal != "" {
		return blockedDispatch(ErrInvalidDispatch, held.Refusal)
	}
	// Every return path keeps the takeover notice: a dispatch that blocks after
	// taking an abandoned lock still has to say the lock was not ours.
	defer func() {
		_ = held.Release()
		result.Notice = held.Notice
	}()

	runsRoot := store.Path(opts.StoreRoot, store.Runs)
	journal, err := deps.Reconstruct(runsRoot, opts.RunID)
	if err != nil {
		return blockedDispatch(err, "could not prove the run journal: "+oneLine(err.Error()))
	}
	if index := slices.IndexFunc(journal.Events, func(event run.Event) bool { return event.Key == opts.Key }); index >= 0 {
		return replayRecorded(ctx, opts, deps, journal, journal.Events[index])
	}
	if err := deps.validate(); err != nil {
		return blockedDispatch(err, err.Error())
	}

	current := journal.Run
	if opts.Expected != current.Revision {
		return blockedDispatch(fmt.Errorf("%w: expected %d, run is at %d", run.ErrRevisionConflict, opts.Expected, current.Revision),
			fmt.Sprintf("stale dispatch: expected revision %d, run is at %d", opts.Expected, current.Revision))
	}
	if current.State != run.StatePlanned {
		return blockedDispatch(fmt.Errorf("%w: %s from %s", run.ErrIllegalTransition, run.CommandDispatch, current.State),
			fmt.Sprintf("cannot dispatch a %s run", current.State))
	}
	if current.Routing.PendingDecision {
		return blockedDispatch(fmt.Errorf("%w: %s", run.ErrPendingDecision, current.Routing.Route.Trigger),
			"cannot dispatch: a pending human decision blocks implementation")
	}
	if opts.Role != run.RoleWorker || current.Routing.Route.Mission == nil || current.Routing.Route.Mission.Role != run.RoleWorker {
		return blockedDispatch(fmt.Errorf("%w: T1 dispatches workers only", ErrInvalidDispatch), "managed dispatch requires a recorded worker mission")
	}
	mission, err := current.MissionFor(run.RoleWorker)
	if err != nil {
		return blockedDispatch(err, "could not derive the worker mission: "+oneLine(err.Error()))
	}
	prompt, err := dispatchPrompt(opts, current, mission, deps.Files)
	if err != nil {
		return blockedDispatch(err, err.Error())
	}
	binding, err := dispatchBinding(current, mission)
	if err != nil {
		return blockedDispatch(err, "could not bind the dispatch: "+oneLine(err.Error()))
	}
	attemptCtx, cancel := context.WithTimeout(ctx, current.Authority.Timeout)
	defer cancel()

	attemptID, err := deps.attemptIDFor(current.ID, opts.Key)
	if err != nil {
		return blockedDispatch(err, "could not derive the attempt identity: "+oneLine(err.Error()))
	}
	created, err := deps.Leases.Create(lease.Request{
		RepoDir: opts.Dir, Run: current.ID, Attempt: attemptID, Owner: "odachi/" + current.ID.String(),
		Base: current.Candidate.Base, Surfaces: mission.Surfaces,
	})
	if err != nil {
		if errors.Is(err, lease.ErrLeaseHeld) {
			return reconcileHeldLease(ctx, opts, deps, runsRoot, current, err)
		}
		return blockedDispatch(err, "could not create the worker lease: "+oneLine(err.Error()))
	}

	issued, err := deps.Grants.Issue(attemptCtx, binding)
	if err != nil {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortGrantIssue, err, domaingrant.ID{}, "")
	}
	if issued.State != domaingrant.StateIssued || issued.Binding != binding {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortGrantIssue,
			fmt.Errorf("%w: the issued grant is not bound to this dispatch", ErrInvalidDispatch), issued.ID, "")
	}
	claimed, err := deps.Grants.Claim(attemptCtx, issued.ID)
	if err != nil {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortGrantClaim, err, issued.ID, "")
	}
	if claimed.ID != issued.ID || claimed.State != domaingrant.StateClaimed || claimed.Binding != binding {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortGrantClaim,
			fmt.Errorf("%w: the claimed grant changed identity", ErrInvalidDispatch), issued.ID, "")
	}
	handle, err := deps.Runtime.StartFresh(attemptCtx, FreshRequest{Dir: created.Worktree, Model: opts.Model})
	if err != nil {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortStartFresh, err, issued.ID, "")
	}
	if handle == nil {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortStartFresh,
			fmt.Errorf("%w: the runtime returned no fresh handle", ErrInvalidDispatch), issued.ID, "")
	}
	session := handle.Session()
	if err := validateFreshSession(session); err != nil {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortSession, err, issued.ID, "")
	}
	if _, err := domainreview.NormalizeModel(session.Model); err != nil {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortSession,
			fmt.Errorf("%w: observed model: %w", ErrInvalidDispatch, err), issued.ID, session.ID)
	}
	if _, err := claimed.BindSession(session.ID); err != nil {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortSession, err, issued.ID, session.ID)
	}
	bound, err := deps.Grants.BindSession(attemptCtx, issued.ID, session.ID)
	if err != nil {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortBindSession, err, issued.ID, session.ID)
	}
	if bound.ID != issued.ID || bound.Session != session.ID || bound.State != domaingrant.StateBound {
		return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attemptID, run.AbortBindSession,
			fmt.Errorf("%w: the grant did not bind the fresh session", ErrInvalidDispatch), issued.ID, session.ID)
	}

	pending := run.Attempt{
		ID: attemptID, Run: current.ID, Role: run.RoleWorker, Runtime: opts.Runtime,
		PlannedModel: opts.Model, Grant: issued.ID, Session: session.ID,
		Candidate: current.Candidate, Mission: mission, StartedAt: deps.Now().UTC().Format(time.RFC3339),
		Outcome: run.OutcomePending,
	}
	running, event, err := deps.Apply(runsRoot, run.Command{
		RunID: current.ID, Expected: current.Revision, Key: opts.Key, Kind: run.CommandDispatch, Attempt: &pending,
	})
	if err != nil {
		return reconcileDispatchAppend(ctx, opts, deps, runsRoot, current, created, attemptID, err, issued.ID, session.ID)
	}
	if err := held.Release(); err != nil {
		return failDispatch(attemptCtx, opts, deps, running, event, pending, created, session, HandleResult{}, err)
	}

	if err := validateLeaseBinding(created, current, pending); err != nil {
		return failDispatch(attemptCtx, opts, deps, running, event, pending, created, session, HandleResult{}, err)
	}
	if err := deps.Enforcer.Before(attemptCtx, created.Worktree, created.BaseTree); err != nil {
		return failDispatch(attemptCtx, opts, deps, running, event, pending, created, session, HandleResult{}, err)
	}
	execution, err := handle.Execute(attemptCtx, WorkerExecutionRequest{Prompt: prompt})
	if err != nil {
		return failDispatch(attemptCtx, opts, deps, running, event, pending, created, session, execution, err)
	}
	if execution.ExitCode != 0 {
		return failDispatch(attemptCtx, opts, deps, running, event, pending, created, session, execution,
			fmt.Errorf("managed worker exited with code %d", execution.ExitCode))
	}
	if _, err := deps.Enforcer.After(attemptCtx, created.Worktree, created.BaseTree, created.Record.Surfaces); err != nil {
		return failDispatch(attemptCtx, opts, deps, running, event, pending, created, session, execution, err)
	}

	outputTree, err := deps.Trees.TreeHash(created.Worktree)
	if err != nil {
		return failDispatch(attemptCtx, opts, deps, running, event, pending, created, session, execution,
			fmt.Errorf("could not capture the worker output tree: %w", err))
	}
	if err := (run.Candidate{Base: pending.Candidate.Base, Tree: outputTree}).Validate(); err != nil {
		return failDispatch(attemptCtx, opts, deps, running, event, pending, created, session, execution,
			fmt.Errorf("could not capture a canonical worker output tree: %w", err))
	}
	completed, err := deps.Grants.Complete(attemptCtx, issued.ID)
	if err != nil {
		return failDispatchKeepingLease(attemptCtx, opts, deps, running, event, pending, created, session, execution,
			fmt.Errorf("worker output was captured, but the grant did not complete: %w", err))
	}
	if completed.ID != issued.ID || completed.State != domaingrant.StateCompleted || completed.Binding != binding || completed.Session != session.ID {
		return failDispatchKeepingLease(attemptCtx, opts, deps, running, event, pending, created, session, execution,
			fmt.Errorf("%w: the completed grant changed identity", ErrInvalidDispatch))
	}

	succeeded := pending
	succeeded.Outcome = run.OutcomeSucceeded
	succeeded.OutputTree = outputTree
	succeeded.ObservedModel = observedModel(session, execution)
	succeeded.FinishedAt = deps.Now().UTC().Format(time.RFC3339)
	settled, settleEvent, err := deps.Apply(runsRoot, run.Command{
		RunID: pending.Run, Expected: running.Revision, Key: settlementKey(opts.Key),
		Kind: run.CommandSettle, Attempt: &succeeded,
	})
	if err != nil {
		settleErr := fmt.Errorf("record successful attempt: %w", err)
		return DispatchResult{
			Code: CodeBlocked, Message: oneLine(settleErr.Error()),
			Run: running, Event: event, Attempt: pending, Lease: created,
			Output: execution.Output, ExitCode: execution.ExitCode, Err: settleErr,
		}
	}

	cleanup, cleanupErr := closeDispatchLease(attemptCtx, deps, closeRequest(pending, created.Record))
	settledResult := DispatchResult{
		Code: CodeOK, Message: "worker output captured; run is verifying",
		Run: settled, Event: settleEvent, Attempt: succeeded, Lease: created,
		Output: execution.Output, ExitCode: execution.ExitCode, Cleanup: cleanup,
	}
	if cleanupErr != nil {
		settledResult.Code = CodeBlocked
		settledResult.PartialSuccess = true
		settledResult.Err = cleanupErr
		settledResult.Message = "worker output settled, but lease cleanup is incomplete: " + oneLine(cleanupErr.Error())
	}
	return settledResult
}

func validateDispatchOptions(opts DispatchOptions) error {
	if strings.TrimSpace(opts.Dir) == "" {
		return fmt.Errorf("%w: the repository directory is missing", ErrInvalidDispatch)
	}
	if strings.TrimSpace(opts.StoreRoot) == "" {
		return fmt.Errorf("%w: the clone store is missing", ErrInvalidDispatch)
	}
	if err := opts.RunID.Validate(); err != nil {
		return fmt.Errorf("%w: run identity: %w", ErrInvalidDispatch, err)
	}
	if err := opts.Expected.Validate(); err != nil {
		return fmt.Errorf("%w: expected revision: %w", ErrInvalidDispatch, err)
	}
	if err := opts.Key.Validate(); err != nil {
		return fmt.Errorf("%w: idempotency key: %w", ErrInvalidDispatch, err)
	}
	if opts.Role != run.RoleWorker {
		return fmt.Errorf("%w: T1 dispatches workers only", ErrInvalidDispatch)
	}
	if opts.Runtime != RuntimeOpenCode && opts.Runtime != RuntimeCommandCode {
		return fmt.Errorf("%w: runtime %q is not supported; the runtimes are opencode and commandcode", ErrInvalidDispatch, opts.Runtime)
	}
	if opts.Model != "" {
		if _, err := domainreview.NormalizeModel(opts.Model); err != nil {
			return fmt.Errorf("%w: planned model: %w", ErrInvalidDispatch, err)
		}
	}
	return nil
}

func (deps DispatchDeps) validate() error {
	switch {
	case deps.Files == nil:
		return fmt.Errorf("%w: the task reader is missing", ErrInvalidDispatch)
	case deps.Grants == nil:
		return fmt.Errorf("%w: the grant service is missing", ErrInvalidDispatch)
	case deps.Leases == nil:
		return fmt.Errorf("%w: the lease creator is missing", ErrInvalidDispatch)
	case deps.Runtime == nil:
		return fmt.Errorf("%w: the fresh runtime is missing", ErrInvalidDispatch)
	case deps.Trees == nil:
		return fmt.Errorf("%w: the output-tree capturer is missing", ErrInvalidDispatch)
	case deps.Closer == nil:
		return fmt.Errorf("%w: the lease cleanup boundary is missing", ErrInvalidDispatch)
	case deps.Enforcer.Worktrees == nil:
		return fmt.Errorf("%w: the worktree fence is missing", ErrInvalidDispatch)
	case deps.Now == nil:
		return fmt.Errorf("%w: the clock is missing", ErrInvalidDispatch)
	default:
		return nil
	}
}

// attemptIDFor is the deterministic identity source: the production default
// derives from the run and the key, so a retry reaches the same lease.
func (deps DispatchDeps) attemptIDFor(runID run.RunID, key run.IdempotencyKey) (run.AttemptID, error) {
	if deps.AttemptIDFor == nil {
		return run.AttemptIDFor(runID, key)
	}
	return deps.AttemptIDFor(runID, key)
}

func dispatchPrompt(opts DispatchOptions, current run.Run, mission run.Mission, files Files) (string, error) {
	loaded, result := load(Options{Dir: opts.Dir, TaskDoc: current.Authority.Task.Path, Step: current.Authority.Task.Step}, files)
	if result.Code != CodeOK {
		return "", fmt.Errorf("%w: %s", run.ErrInvalidTask, result.Message)
	}
	if loaded.taskDigest != current.Authority.Task.Digest || loaded.step.ID != current.Authority.Task.Step || loaded.step.Requirement != current.Authority.Task.Requirement {
		return "", fmt.Errorf("%w: the task bytes or step no longer match the authorization", run.ErrInvalidTask)
	}
	if loaded.step.Agent != missionAgent {
		return "", fmt.Errorf("%w: step %s is delegated to %q", run.ErrInvalidTask, loaded.step.ID, loaded.step.Agent)
	}
	skills := make([]skill, 0, len(mission.Skills))
	for _, path := range mission.Skills {
		skills = append(skills, skill{name: filepath.Base(filepath.Dir(path)), path: path})
	}
	return compose(loaded.taskPath, loaded.step, loaded.requirement, loaded.hasRequirement,
		mission.Surfaces, mission.Commands, skills, &current.Routing.Route), nil
}

func dispatchBinding(current run.Run, mission run.Mission) (domaingrant.Binding, error) {
	return Binding(BindingFields{
		TaskPath: current.Authority.Task.Path, TaskDigest: current.Authority.Task.Digest,
		Step: current.Authority.Task.Step, Requirement: current.Authority.Task.Requirement,
		Agent: missionAgent, Surfaces: mission.Surfaces, Commands: mission.Commands,
	})
}

func validateLeaseBinding(created lease.Lease, current run.Run, attempt run.Attempt) error {
	record := created.Record
	if record.Run != current.ID || record.Attempt != attempt.ID {
		return fmt.Errorf("%w: lease names another run or attempt: %w", ErrBaseMismatch, run.ErrForeignRun)
	}
	if record.BaseCommit != current.Candidate.Base || record.BaseTree != current.Candidate.Tree || created.BaseTree != current.Candidate.Tree {
		return fmt.Errorf("%w: lease has %s/%s, candidate has %s/%s: %w",
			ErrBaseMismatch, record.BaseCommit, record.BaseTree, current.Candidate.Base, current.Candidate.Tree, run.ErrForeignCandidate)
	}
	if !sameSurfaces(record.Surfaces, attempt.Mission.Surfaces) {
		return fmt.Errorf("%w: lease surfaces do not match the worker mission", ErrInvalidDispatch)
	}
	if created.Worktree == "" || !filepath.IsAbs(created.Worktree) {
		return fmt.Errorf("%w: the lease worktree is not absolute", ErrInvalidDispatch)
	}
	return nil
}

// sameSurfaces compares two surface lists in their normalized spelling, so a
// mission recorded as "src/domain/" matches the lease record "src/domain".
func sameSurfaces(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if run.NormalizedSurface(left[i]) != run.NormalizedSurface(right[i]) {
			return false
		}
	}
	return true
}

func replayDispatch(ctx context.Context, opts DispatchOptions, deps DispatchDeps, journal runstore.Journal, event run.Event) DispatchResult {
	if event.Attempt == nil {
		return blockedDispatch(fmt.Errorf("%w: the recorded event names no attempt", ErrInvalidDispatch), "the recorded dispatch names no attempt")
	}
	index := slices.IndexFunc(journal.Run.Attempts, func(attempt run.Attempt) bool { return attempt.ID == *event.Attempt })
	if index < 0 {
		return blockedDispatch(fmt.Errorf("%w: the recorded attempt is missing", ErrInvalidDispatch), "the recorded dispatch attempt is missing")
	}
	attempt := journal.Run.Attempts[index]
	if attempt.Outcome == run.OutcomePending {
		err := fmt.Errorf("%w: attempt %s has no durable actor result", run.ErrAttemptPending, attempt.ID)
		return DispatchResult{
			Code: CodeBlocked, Message: "dispatch remains pending; the actor result was not durably stored, so nothing was respawned",
			Run: journal.Run, Event: event, Attempt: attempt, Replayed: true, Err: err,
		}
	}
	settleIndex := slices.IndexFunc(journal.Events, func(candidate run.Event) bool {
		return candidate.Key == settlementKey(opts.Key)
	})
	if settleIndex < 0 {
		return blockedDispatch(fmt.Errorf("%w: attempt %s has no derived settlement", ErrInvalidDispatch, attempt.ID),
			"the recorded dispatch has no durable settlement")
	}
	settleEvent := journal.Events[settleIndex]
	if settleEvent.Kind != run.CommandSettle || settleEvent.Attempt == nil || *settleEvent.Attempt != attempt.ID {
		return blockedDispatch(fmt.Errorf("%w: the derived settlement names another attempt", ErrInvalidDispatch),
			"the recorded settlement does not belong to this dispatch")
	}
	request := closeRequest(attempt, domainlease.Record{})
	cleanup, cleanupErr := closeDispatchLease(ctx, deps, request)
	result := DispatchResult{
		Code: CodeOK, Message: "dispatch key already recorded a settled worker output",
		Run: journal.Run, Event: settleEvent, Attempt: attempt, Lease: replayLease(opts.StoreRoot, request),
		Cleanup: cleanup, Replayed: true,
	}
	if attempt.Outcome == run.OutcomeFailed {
		result.Code = CodeBlocked
		result.Message = "dispatch key already recorded a failed attempt"
	}
	if cleanupErr != nil {
		result.Code = CodeBlocked
		result.PartialSuccess = attempt.Outcome == run.OutcomeSucceeded
		result.Err = cleanupErr
		result.Message = "dispatch settlement is durable, but lease cleanup is incomplete: " + oneLine(cleanupErr.Error())
	}
	return result
}

func failDispatch(ctx context.Context, opts DispatchOptions, deps DispatchDeps, running run.Run, event run.Event, pending run.Attempt, created lease.Lease, session Session, execution HandleResult, cause error) DispatchResult {
	return failDispatchWithCleanup(ctx, opts, deps, running, event, pending, created, session, execution, cause, true)
}

func failDispatchKeepingLease(ctx context.Context, opts DispatchOptions, deps DispatchDeps, running run.Run, event run.Event, pending run.Attempt, created lease.Lease, session Session, execution HandleResult, cause error) DispatchResult {
	return failDispatchWithCleanup(ctx, opts, deps, running, event, pending, created, session, execution, cause, false)
}

func failDispatchWithCleanup(ctx context.Context, opts DispatchOptions, deps DispatchDeps, running run.Run, event run.Event, pending run.Attempt, created lease.Lease, session Session, execution HandleResult, cause error, cleanup bool) DispatchResult {
	failGrant(context.WithoutCancel(ctx), deps.Grants, pending.Grant)
	failed := pending
	failed.Outcome = run.OutcomeFailed
	failed.FinishedAt = deps.Now().UTC().Format(time.RFC3339)
	failed.ObservedModel = observedModel(session, execution)
	settled, settleEvent, err := deps.Apply(store.Path(opts.StoreRoot, store.Runs), run.Command{
		RunID: pending.Run, Expected: running.Revision, Key: settlementKey(opts.Key),
		Kind: run.CommandSettle, Attempt: &failed,
	})
	result := DispatchResult{
		Code: CodeBlocked, Message: oneLine(cause.Error()), Run: running, Event: event,
		Attempt: pending, Lease: created, Output: execution.Output, ExitCode: execution.ExitCode, Err: cause,
	}
	if err != nil {
		result.Err = errors.Join(cause, fmt.Errorf("record failed attempt: %w", err))
		result.Message = oneLine(result.Err.Error())
		return result
	}
	result.Run = settled
	result.Event = settleEvent
	result.Attempt = failed
	if !cleanup {
		return result
	}
	cleanupOutcome, cleanupErr := closeDispatchLease(ctx, deps, closeRequest(failed, created.Record))
	result.Cleanup = cleanupOutcome
	if cleanupErr != nil {
		result.Err = errors.Join(cause, cleanupErr)
		result.Message = "failed attempt settled, but lease cleanup is incomplete: " + oneLine(result.Err.Error())
	}
	return result
}

func closeRequest(attempt run.Attempt, record domainlease.Record) lease.CloseRequest {
	baseCommit, baseTree := attempt.Candidate.Base, attempt.Candidate.Tree
	if record.ID != (domainlease.ID{}) {
		baseCommit, baseTree = record.BaseCommit, record.BaseTree
	}
	return lease.CloseRequest{
		Run: attempt.Run, Attempt: attempt.ID, Owner: "odachi/" + attempt.Run.String(),
		BaseCommit: baseCommit, BaseTree: baseTree,
		Surfaces: attempt.Mission.Surfaces, Record: record,
	}
}

func replayLease(storeRoot string, request lease.CloseRequest) lease.Lease {
	id, err := domainlease.NewID(request.Run, request.Attempt)
	if err != nil {
		return lease.Lease{}
	}
	worktree, err := lease.WorktreePath(storeRoot, id)
	if err != nil {
		return lease.Lease{}
	}
	return lease.Lease{
		Record: domainlease.Record{
			ID: id, Run: request.Run, Attempt: request.Attempt,
			BaseCommit: request.BaseCommit, BaseTree: request.BaseTree, Surfaces: request.Surfaces,
		},
		Worktree: worktree, BaseTree: request.BaseTree,
	}
}

func closeDispatchLease(ctx context.Context, deps DispatchDeps, request lease.CloseRequest) (lease.Outcome, error) {
	if deps.Closer == nil {
		return lease.Outcome{}, errors.New("managed dispatch has no lease cleanup boundary")
	}
	outcome, err := deps.Closer.Close(context.WithoutCancel(ctx), request)
	if err != nil {
		return outcome, err
	}
	if outcome.Kind == domainlease.KindNone || (outcome.WorktreeRemoved && outcome.RecordRemoved) {
		return outcome, nil
	}
	return outcome, fmt.Errorf("lease cleanup is incomplete: %s", outcome.Kind)
}

func observedModel(session Session, execution HandleResult) string {
	if execution.Model != "" {
		if _, err := domainreview.NormalizeModel(execution.Model); err == nil {
			return execution.Model
		}
	}
	return session.Model
}

func settlementKey(key run.IdempotencyKey) run.IdempotencyKey {
	suffix := ":settle"
	if len(key)+len(suffix) <= 128 {
		return run.IdempotencyKey(string(key) + suffix)
	}
	digest := sha256.Sum256([]byte(key))
	return run.IdempotencyKey("settle-" + hex.EncodeToString(digest[:]))
}

func blockedDispatch(err error, message string) DispatchResult {
	return DispatchResult{Code: CodeBlocked, Message: message, Err: err}
}
