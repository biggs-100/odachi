package delegate

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/biggs-100/odachi/internal/app/lease"
	"github.com/biggs-100/odachi/internal/app/runstore"
	domaingrant "github.com/biggs-100/odachi/internal/domain/grant"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
)

// The pre-append half of a managed dispatch. A failure before the attempt is
// journaled is not a message to a caller: it is a durable abort that names the
// exact lease the dispatch created, so replay, status and cleanup all read one
// record instead of guessing from an error.
//
// The ordering is the contract:
//
//  1. the abort is appended while the journal is still the Planned revision the
//     dispatch read;
//  2. the grant is failed best-effort, because a claimed grant must not survive;
//  3. only then is the exact lease closed, and only from the abort's own binding.
//
// If the append fails or its outcome is unknown, the lease is preserved: no
// cleanup runs on evidence the journal does not hold. A same-key retry derives
// the same attempt, reaches the same lease, and reconciles the journal instead
// of allocating anything new.

// abortReason bounds every recorded reason to the domain's one-line rule and
// keeps the caller's message out of the durable record. Truncation walks back to
// a rune boundary, because a reason split inside a multi-byte character would be
// refused by the domain and the abort would never be recorded.
func abortReason(stage run.AbortStage, cause error) string {
	reason := fmt.Sprintf("%s: %s", stage, oneLine(cause.Error()))
	return truncateReason(reason, 240)
}

func truncateReason(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return strings.TrimSpace(value[:cut])
}

// newAbort builds the abort one failed dispatch records from what it actually
// created: the durable lease record, the attempt identity its key derives and
// the authority the failure stopped at. Grant and session are optional because a
// failure can happen before either exists.
func newAbort(opts DispatchOptions, current run.Run, created lease.Lease, attempt run.AttemptID, stage run.AbortStage, cause error, grant domaingrant.ID, session domaingrant.SessionID, now time.Time) (run.Abort, error) {
	abort := run.Abort{
		Run:        current.ID,
		Key:        opts.Key,
		Attempt:    attempt,
		Stage:      stage,
		Reason:     abortReason(stage, cause),
		Lease:      run.LeaseID(created.Record.ID),
		Owner:      created.Record.Owner,
		BaseCommit: created.Record.BaseCommit,
		BaseTree:   created.Record.BaseTree,
		Surfaces:   slices.Clone(created.Record.Surfaces),
		CreatedAt:  created.Record.CreatedAt,
		OccurredAt: now.UTC().Format(time.RFC3339),
		Grant:      grant,
		Session:    session,
	}
	if err := abort.Validate(); err != nil {
		return run.Abort{}, err
	}
	return abort, nil
}

// abortBeforeAppend records one pre-append failure and, only when the abort is
// durable, revokes the grant and closes the exact lease.
func abortBeforeAppend(ctx context.Context, opts DispatchOptions, deps DispatchDeps, runsRoot string, current run.Run, created lease.Lease, attempt run.AttemptID, stage run.AbortStage, cause error, grant domaingrant.ID, session domaingrant.SessionID) DispatchResult {
	abort, err := newAbort(opts, current, created, attempt, stage, cause, grant, session, deps.Now())
	if err != nil {
		// An abort that cannot be built is not evidence either: preserve the
		// lease and report both refusals.
		if grant != (domaingrant.ID{}) {
			failGrant(ctx, deps.Grants, grant)
		}
		return DispatchResult{
			Code: CodeBlocked, Message: oneLine(errors.Join(cause, err).Error()),
			Run: current, Lease: created, Err: errors.Join(cause, err),
		}
	}

	blocked, event, applyErr := deps.Apply(runsRoot, run.Command{
		RunID: current.ID, Expected: current.Revision, Key: opts.Key,
		Kind: run.CommandAbort, Abort: &abort,
	})
	if applyErr != nil {
		return reconcileAbortFailure(ctx, opts, deps, runsRoot, current, created, grant, cause, applyErr)
	}

	if grant != (domaingrant.ID{}) {
		failGrant(ctx, deps.Grants, grant)
	}
	result := DispatchResult{
		Code: CodeBlocked, Message: "dispatch aborted before an attempt was recorded: " + oneLine(cause.Error()),
		Run: blocked, Event: event, Lease: created, Aborted: true, Abort: &abort, Err: cause,
	}
	cleanup, cleanupErr := closeDispatchLease(ctx, deps, abortCloseRequest(abort))
	result.Cleanup = cleanup
	if cleanupErr != nil {
		result.PartialSuccess = true
		result.Err = errors.Join(cause, cleanupErr)
		result.Message = "dispatch aborted and recorded, but lease cleanup is incomplete: " + oneLine(result.Err.Error())
	}
	return result
}

// reconcileAbortFailure resolves an abort append that did not return a durable
// record. It never retries the append: the outcome is unknown, so only what the
// journal already holds can be acted on, and an absent key preserves the lease.
// The grant is revoked only after the journal shows this key holds nothing, so a
// dispatch another writer recorded keeps the authority it owns.
func reconcileAbortFailure(ctx context.Context, opts DispatchOptions, deps DispatchDeps, runsRoot string, current run.Run, created lease.Lease, grant domaingrant.ID, cause, applyErr error) DispatchResult {
	journal, err := deps.Reconstruct(runsRoot, opts.RunID)
	if err != nil {
		return preservedDispatch(ctx, deps, current, created, grant, errors.Join(cause, fmt.Errorf("the abort could not be recorded: %w", applyErr), err))
	}
	if index := slices.IndexFunc(journal.Events, func(event run.Event) bool { return event.Key == opts.Key }); index >= 0 {
		return replayRecorded(ctx, opts, deps, journal, journal.Events[index])
	}
	return preservedDispatch(ctx, deps, current, created, grant, errors.Join(cause, fmt.Errorf("the abort could not be recorded: %w", applyErr)))
}

// preservedDispatch is the fail-closed answer: the journal holds no evidence for
// this key, so the deterministic lease stays for recovery and nothing is closed.
func preservedDispatch(ctx context.Context, deps DispatchDeps, current run.Run, created lease.Lease, grant domaingrant.ID, cause error) DispatchResult {
	if grant != (domaingrant.ID{}) {
		failGrant(ctx, deps.Grants, grant)
	}
	return DispatchResult{
		Code: CodeBlocked, Message: "the dispatch failed and its abort could not be recorded, so the lease was preserved for recovery: " + oneLine(cause.Error()),
		Run: current, Lease: created, Err: cause,
	}
}

// reconcileDispatchAppend resolves the initial dispatch append. A recorded key is
// the answer; an intact Planned revision with no key permits one abort attempt;
// anything else preserves the lease and never rebases onto an unseen revision.
func reconcileDispatchAppend(ctx context.Context, opts DispatchOptions, deps DispatchDeps, runsRoot string, current run.Run, created lease.Lease, attempt run.AttemptID, cause error, grant domaingrant.ID, session domaingrant.SessionID) DispatchResult {
	journal, err := deps.Reconstruct(runsRoot, opts.RunID)
	if err != nil {
		return preservedDispatch(ctx, deps, current, created, grant, errors.Join(cause, err))
	}
	if index := slices.IndexFunc(journal.Events, func(event run.Event) bool { return event.Key == opts.Key }); index >= 0 {
		return replayRecorded(ctx, opts, deps, journal, journal.Events[index])
	}
	if journal.Run.Revision != current.Revision || journal.Run.State != run.StatePlanned {
		// The journal moved under this dispatch. Writing an abort here would
		// rebase over a revision this call never read, so the lease stays.
		return preservedDispatch(ctx, deps, current, created, grant, cause)
	}
	return abortBeforeAppend(ctx, opts, deps, runsRoot, current, created, attempt, run.AbortDispatchAppend, cause, grant, session)
}

// reconcileHeldLease answers the no-replace fence of the deterministic lease. A
// recorded key replays what the journal holds; an absent key preserves the held
// lease for a human instead of creating a second one.
func reconcileHeldLease(ctx context.Context, opts DispatchOptions, deps DispatchDeps, runsRoot string, current run.Run, held error) DispatchResult {
	journal, err := deps.Reconstruct(runsRoot, opts.RunID)
	if err != nil {
		return blockedDispatch(errors.Join(held, err), "the deterministic lease is held and the journal cannot be read: "+oneLine(err.Error()))
	}
	if index := slices.IndexFunc(journal.Events, func(event run.Event) bool { return event.Key == opts.Key }); index >= 0 {
		return replayRecorded(ctx, opts, deps, journal, journal.Events[index])
	}
	return DispatchResult{
		Code:    CodeBlocked,
		Message: "a lease for this key already exists without a durable record; it was preserved for recovery and nothing was cleaned up",
		Run:     journal.Run, Err: held,
	}
}

// replayRecorded returns what one recorded key already means. A recorded abort
// retries only the cleanup; a recorded dispatch stays pending; any other command
// under this key is a refusal rather than a second dispatch.
func replayRecorded(ctx context.Context, opts DispatchOptions, deps DispatchDeps, journal runstore.Journal, event run.Event) DispatchResult {
	switch event.Kind {
	case run.CommandAbort:
		return replayAbort(ctx, deps, journal, event)
	case run.CommandDispatch:
		return replayDispatch(ctx, opts, deps, journal, event)
	default:
		return blockedDispatch(
			fmt.Errorf("%w: the key already recorded %s", ErrInvalidDispatch, event.Kind),
			fmt.Sprintf("the key already recorded a %s command; nothing was dispatched", event.Kind),
		)
	}
}

// replayAbort returns the durable abort and retries only an incomplete cleanup.
// It spends no lease, grant, session or prompt: everything it needs is in the
// journal.
func replayAbort(ctx context.Context, deps DispatchDeps, journal runstore.Journal, event run.Event) DispatchResult {
	if event.Abort == nil || journal.Run.Abort == nil {
		return blockedDispatch(fmt.Errorf("%w: the recorded abort is missing", ErrInvalidDispatch), "the recorded abort is missing")
	}
	abort := *event.Abort
	result := DispatchResult{
		Code: CodeBlocked, Message: "dispatch key already recorded an abort: " + abort.Reason,
		Run: journal.Run, Event: event, Aborted: true, Abort: &abort, Replayed: true,
	}
	cleanup, cleanupErr := closeDispatchLease(ctx, deps, abortCloseRequest(abort))
	result.Cleanup = cleanup
	if cleanupErr != nil {
		result.PartialSuccess = true
		result.Err = cleanupErr
		result.Message = "the abort is durable, but lease cleanup is incomplete: " + oneLine(cleanupErr.Error())
	}
	return result
}

// abortCloseRequest is the exact lease close the abort proves: identity, owner,
// base, surfaces and creation instant all come from the durable abort, never from
// the caller.
func abortCloseRequest(abort run.Abort) lease.CloseRequest {
	return lease.CloseRequest{
		Run: abort.Run, Attempt: abort.Attempt, Owner: abort.Owner,
		BaseCommit: abort.BaseCommit, BaseTree: abort.BaseTree,
		Surfaces: slices.Clone(abort.Surfaces),
		Record: domainlease.Record{
			ID:         domainlease.ID(abort.Lease),
			Run:        abort.Run,
			Attempt:    abort.Attempt,
			Owner:      abort.Owner,
			BaseCommit: abort.BaseCommit,
			BaseTree:   abort.BaseTree,
			Surfaces:   slices.Clone(abort.Surfaces),
			CreatedAt:  abort.CreatedAt,
		},
	}
}
