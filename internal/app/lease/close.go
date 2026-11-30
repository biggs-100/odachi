package lease

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// ErrLeaseChanged reports that the durable record no longer matches the exact
// lease the caller proved settled. Cleanup preserves it instead of deleting
// bytes that changed after dispatch.
var ErrLeaseChanged = errors.New("lease record changed")

// CloseRequest names one run/attempt lease and the binding dispatch recorded.
// Record is optional: the initial dispatch supplies its exact creation record,
// while replay supplies the attempt binding and lets the durable record or
// tombstone provide the lease base and fields the run journal does not store,
// such as CreatedAt. A journal-only BaseTree is the attempt candidate tree, not
// the lease base tree.
type CloseRequest struct {
	Run        run.RunID
	Attempt    run.AttemptID
	Owner      string
	BaseCommit string
	BaseTree   string
	Surfaces   []string
	Record     domainlease.Record
}

// Close cleans up only the exact settled lease named by request. It reuses the
// recovery package's strict tombstone and worktree-first cleanup, but unlike
// Recover it never enumerates or mutates another lease identity.
//
// Settlement is proved before a fresh tombstone is published. A tombstone is
// durable cleanup authority across a crash, and every record is compared with
// the request before publication and again by removeSettled before unlinking.
// A foreign or changed record is preserved and reported.
func Close(ctx context.Context, repoDir string, request CloseRequest, recovery Recovery) (outcome Outcome, err error) {
	defer func() {
		if err != nil {
			outcome.Err = err
		}
	}()
	if ctx == nil {
		return Outcome{}, errors.New("lease: the context is missing")
	}
	if err := recovery.validate(); err != nil {
		return Outcome{}, err
	}
	if strings.TrimSpace(repoDir) == "" {
		return Outcome{}, errors.New("lease: the repository directory is missing")
	}
	id, err := request.validate()
	if err != nil {
		return Outcome{}, err
	}
	outcome = Outcome{ID: id, Name: id.String()}

	storeRoot, err := store.Root(repoDir, recovery.Git)
	if err != nil {
		return outcome, fmt.Errorf("lease: could not locate the clone store: %w", err)
	}
	paths := entryPaths{}
	if paths.record, err = RecordPath(storeRoot, id); err != nil {
		return outcome, err
	}
	if paths.tombstone, err = TombstonePath(storeRoot, id); err != nil {
		return outcome, err
	}
	if paths.worktree, err = WorktreePath(storeRoot, id); err != nil {
		return outcome, err
	}
	if outcome.Record, err = inspectRecordPath(paths.record); err != nil {
		return outcome, err
	}
	tombstonePresence, err := inspectRecordPath(paths.tombstone)
	if err != nil {
		return outcome, err
	}
	if outcome.Worktree, err = inspectWorktreePath(paths.worktree); err != nil {
		return outcome, err
	}
	if outcome.Record == domainlease.PresenceUnknown || tombstonePresence == domainlease.PresenceUnknown || outcome.Worktree == domainlease.PresenceUnknown {
		outcome.Kind = domainlease.KindUnclassifiable
		return outcome, errors.New("lease: a record, tombstone or worktree path is not the expected entry type")
	}

	var expected domainlease.Record
	if outcome.Record == domainlease.PresencePresent {
		expected, err = Read(storeRoot, id)
		if err != nil {
			return outcome, err
		}
		if err := request.matches(expected, id); err != nil {
			outcome.Kind = domainlease.KindUnclassifiable
			return outcome, err
		}
		outcome.Name = filepath.Base(paths.record)
	}
	if tombstonePresence == domainlease.PresencePresent {
		tombstone, readErr := readTombstone(storeRoot, id)
		if readErr != nil {
			outcome.Kind = domainlease.KindUnclassifiable
			return outcome, readErr
		}
		if err := request.matches(tombstone, id); err != nil {
			outcome.Kind = domainlease.KindUnclassifiable
			return outcome, err
		}
		if outcome.Record == domainlease.PresencePresent {
			if !sameRecord(expected, tombstone) {
				outcome.Kind = domainlease.KindUnclassifiable
				return outcome, fmt.Errorf("%w: the record of %s changed beside its tombstone and was preserved", ErrLeaseChanged, id)
			}
		} else {
			expected = tombstone
			outcome.Name = filepath.Base(paths.tombstone)
		}
	}
	if outcome.Record == domainlease.PresenceAbsent && tombstonePresence == domainlease.PresenceAbsent {
		outcome.Kind = domainlease.KindUnclassifiable
		return outcome, fmt.Errorf("%w: %s has neither a record nor a tombstone", ErrLeaseMissing, id)
	}
	if outcome.Record == domainlease.PresenceAbsent && outcome.Worktree == domainlease.PresenceAbsent {
		outcome.Kind = domainlease.KindNone
		outcome.Settlement = domainlease.SettlementSettled
		outcome.WorktreeRemoved = true
		outcome.RecordRemoved = true
		outcome.Detail = "the tombstone already outlived its lease"
		return outcome, nil
	}
	if err := ctx.Err(); err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		return outcome, err
	}

	settled, err := settlementOf(ctx, recovery.Attempts, expected)
	if err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		return outcome, fmt.Errorf("lease: could not prove the attempt of %s: %w", id, err)
	}
	outcome.Settlement = domainlease.SettlementRunning
	if settled != domainlease.SettlementSettled {
		outcome.Kind = domainlease.KindLiveOrUnknown
		outcome.Detail = "the attempt is not settled"
		return outcome, nil
	}
	outcome.Settlement = domainlease.SettlementSettled
	if err := ctx.Err(); err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		return outcome, err
	}

	if tombstonePresence == domainlease.PresenceAbsent {
		if err := publishTombstone(recovery, storeRoot, id, expected); err != nil {
			if errors.Is(err, fsx.ErrRecordExists) {
				outcome.Kind = domainlease.KindLiveOrUnknown
				outcome.Detail = "another cleanup holds this lease"
				return outcome, nil
			}
			outcome.Kind = domainlease.KindUnclassifiable
			return outcome, fmt.Errorf("lease: could not publish the tombstone of %s: %w", id, err)
		}
	}
	outcome.Kind = domainlease.KindStale
	if outcome.Worktree == domainlease.PresenceAbsent {
		outcome.Kind = domainlease.KindOrphan
	}
	recordPresent := outcome.Record == domainlease.PresencePresent
	if err := removeSettled(ctx, repoDir, storeRoot, recovery, id, &outcome, paths, expected, recordPresent); err != nil {
		outcome.Err = err
		return outcome, err
	}
	return outcome, nil
}

func (request CloseRequest) validate() (domainlease.ID, error) {
	if err := request.Run.Validate(); err != nil {
		return domainlease.ID{}, fmt.Errorf("lease: %w", err)
	}
	if err := request.Attempt.Validate(); err != nil {
		return domainlease.ID{}, fmt.Errorf("lease: %w", err)
	}
	id, err := domainlease.NewID(request.Run, request.Attempt)
	if err != nil {
		return domainlease.ID{}, err
	}
	if err := (run.Candidate{Base: request.BaseCommit, Tree: request.BaseTree}).Validate(); err != nil {
		return domainlease.ID{}, fmt.Errorf("lease: close binding: %w", err)
	}
	if _, err := domainlease.NewPolicy(request.Surfaces); err != nil {
		return domainlease.ID{}, fmt.Errorf("lease: close surfaces: %w", err)
	}
	if request.Record.ID != (domainlease.ID{}) {
		if err := request.Record.Validate(); err != nil {
			return domainlease.ID{}, fmt.Errorf("lease: exact close record: %w", err)
		}
		if err := request.matches(request.Record, id); err != nil {
			return domainlease.ID{}, err
		}
	}
	return id, nil
}

func (request CloseRequest) matches(record domainlease.Record, id domainlease.ID) error {
	if record.ID != id || record.Run != request.Run || record.Attempt != request.Attempt {
		return fmt.Errorf("%w: %s does not name run %s attempt %s", ErrLeaseForeign, id, request.Run, request.Attempt)
	}
	// The journal-only BaseTree identifies the attempt candidate. The durable
	// record or tombstone owns the lease base; an exact creation record is still
	// compared in full below.
	if record.BaseCommit != request.BaseCommit || !slices.Equal(record.Surfaces, request.Surfaces) ||
		(request.Owner != "" && record.Owner != request.Owner) {
		return fmt.Errorf("%w: %s no longer matches the dispatch binding", ErrLeaseChanged, id)
	}
	if request.Record.ID != (domainlease.ID{}) && !sameRecord(record, request.Record) {
		return fmt.Errorf("%w: %s no longer matches its creation record", ErrLeaseChanged, id)
	}
	return nil
}
