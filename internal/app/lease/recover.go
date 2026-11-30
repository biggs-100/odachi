// Recovery of leases the clone can no longer trust: one settled record with its
// worktree, one settled record whose worktree vanished, and every entry a lease
// does not explain. It never guesses.
//
// The run journal is the only proof of death. A pending, missing, unknown or
// unreadable attempt preserves the lease, and age, an owner label or a timeout is
// never evidence. The order follows from what the two entries mean: the worktree
// is checked out work and the registry entry advertises it, the record is the
// claim that lets a later run finish, so a settled lease first publishes a strict
// .recovered tombstone, then removes the worktree and prunes its registry entry —
// even when the directory already vanished — before the record. The tombstone
// preserves cleanup authority across a crash, and a failure at either destructive
// step keeps the remaining claim visible and is reported.
package lease

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"github.com/biggs-100/odachi/internal/app/runstore"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// AttemptState is the authoritative evidence a cleanup needs: whether the
// attempt that holds a lease recorded a terminal outcome, and whether the
// journal recorded an abort for the exact lease binding cleanup inspected.
// Settled answers false for an attempt it cannot find; Aborted answers false for
// any binding the journal does not hold verbatim. Neither is proof on a guess,
// and an error is reserved for evidence that cannot be read.
type AttemptState interface {
	Settled(ctx context.Context, runID run.RunID, attemptID run.AttemptID) (bool, error)
	Aborted(ctx context.Context, proof AbortProof) (bool, error)
}

// AbortProof is the exact lease a cleanup asks the journal about. Every field is
// taken from the durable record, never from caller text: an abort that names
// another owner, base, surface set or creation instant is not cleanup authority.
type AbortProof struct {
	Run        run.RunID
	Attempt    run.AttemptID
	Lease      string
	Owner      string
	BaseCommit string
	BaseTree   string
	Surfaces   []string
	CreatedAt  string
}

// AbortProofOf derives the proof a durable record names. The lease identity is
// the domain's own derivation, so a proof cannot be spelled by hand.
func AbortProofOf(record domainlease.Record) AbortProof {
	return AbortProof{
		Run:        record.Run,
		Attempt:    record.Attempt,
		Lease:      record.ID.String(),
		Owner:      record.Owner,
		BaseCommit: record.BaseCommit,
		BaseTree:   record.BaseTree,
		Surfaces:   slices.Clone(record.Surfaces),
		CreatedAt:  record.CreatedAt,
	}
}

// Recovery is the three edges one recovery run crosses. Every one is required:
// a cleanup that cannot read the journal or remove the worktree must refuse to
// start rather than delete on a partial view.
type Recovery struct {
	Git      Git
	Files    Files
	Attempts AttemptState
}

// validate refuses an unwired service before any entry is inspected.
func (recovery Recovery) validate() error {
	switch {
	case recovery.Git == nil:
		return errors.New("lease: the git adapter is missing")
	case recovery.Files == nil:
		return errors.New("lease: the filesystem adapter is missing")
	case recovery.Attempts == nil:
		return errors.New("lease: the attempt evidence is missing")
	default:
		return nil
	}
}

// Outcome is what one store entry proved and what recovery did with it.
//
// Name is the entry a human recognizes: the record's file name when it exists,
// the worktree directory name otherwise, or the foreign name an anomaly carried.
// ID is zero for an entry no canonical identity names. WorktreeRemoved means no
// worktree remains at the lease path or in the git registry; RecordRemoved means
// the record file is gone.
type Outcome struct {
	Name            string
	ID              domainlease.ID
	Settlement      domainlease.Settlement
	Record          domainlease.Presence
	Worktree        domainlease.Presence
	Kind            domainlease.Kind
	WorktreeRemoved bool
	RecordRemoved   bool
	Detail          string
	Err             error
}

// Recover classifies every lease entry of the clone at repoDir and removes only
// what authoritative settlement proves dead.
//
// The enumeration is deterministic and narrow: a record name is canonical only
// when it is a canonical identity plus the record suffix, and a worktree name
// only when it is a canonical identity. Everything else in the two directories is
// reported as unclassifiable and left untouched. Outcomes are sorted by identity
// and name, and every per-entry failure is joined into the returned error, so a
// partial cleanup is never reported as success.
func Recover(ctx context.Context, repoDir string, recovery Recovery) ([]Outcome, error) {
	if ctx == nil {
		return nil, errors.New("lease: the context is missing")
	}
	if err := recovery.validate(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(repoDir) == "" {
		return nil, errors.New("lease: the repository directory is missing")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	storeRoot, err := store.Root(repoDir, recovery.Git)
	if err != nil {
		return nil, fmt.Errorf("lease: could not locate the clone store: %w", err)
	}
	ids, anomalies, err := enumerate(storeRoot)
	if err != nil {
		return nil, err
	}

	outcomes := make([]Outcome, 0, len(ids)+len(anomalies))
	var failures []error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		outcome := recoverOne(ctx, repoDir, storeRoot, recovery, id)
		if outcome.Err != nil {
			failures = append(failures, outcome.Err)
		}
		outcomes = append(outcomes, outcome)
	}
	outcomes = append(outcomes, anomalies...)

	slices.SortFunc(outcomes, func(left, right Outcome) int {
		return cmp.Or(
			strings.Compare(left.ID.String(), right.ID.String()),
			strings.Compare(left.Name, right.Name),
		)
	})
	return outcomes, errors.Join(failures...)
}

// enumerate returns the canonical identities the two store entries hold and the
// entries no identity explains. A missing directory is an empty listing: a clone
// that never leased anything has nothing to recover.
func enumerate(storeRoot string) ([]domainlease.ID, []Outcome, error) {
	leaseEntries, err := listEntries(store.Path(storeRoot, store.Leases))
	if err != nil {
		return nil, nil, fmt.Errorf("lease: could not list the lease records: %w", err)
	}
	worktreeEntries, err := listEntries(store.Path(storeRoot, store.Worktrees))
	if err != nil {
		return nil, nil, fmt.Errorf("lease: could not list the lease worktrees: %w", err)
	}

	seen := make(map[domainlease.ID]struct{}, len(leaseEntries)+len(worktreeEntries))
	ids := make([]domainlease.ID, 0, len(leaseEntries)+len(worktreeEntries))
	var anomalies []Outcome

	for _, entry := range leaseEntries {
		name := entry.Name()
		// A lease directory holds one canonical name per identity: the record
		// and the tombstone a recovery publishes. Both name the same identity,
		// so either one is evidence a cleanup may be waiting to finish.
		spelled, canonical := strings.CutSuffix(name, nameSuffix)
		if !canonical {
			spelled, canonical = strings.CutSuffix(name, tombstoneSuffix)
		}
		id, parseErr := domainlease.ParseID(spelled)
		if !canonical || parseErr != nil {
			anomalies = append(anomalies, Outcome{
				Name:   name,
				Kind:   domainlease.KindUnclassifiable,
				Detail: "the name is not a canonical lease record or tombstone",
			})
			continue
		}
		if _, twice := seen[id]; !twice {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}

	for _, entry := range worktreeEntries {
		id, parseErr := domainlease.ParseID(entry.Name())
		if parseErr != nil {
			anomalies = append(anomalies, Outcome{
				Name:   entry.Name(),
				Kind:   domainlease.KindUnclassifiable,
				Detail: "the name is not a canonical lease identity",
			})
			continue
		}
		if _, twice := seen[id]; !twice {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return ids, anomalies, nil
}

// listEntries reads one store entry. An absent directory is no entries; any
// other failure is a refusal, because a listing that silently skipped an entry
// could report a finished cleanup over work it never saw.
func listEntries(path string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return entries, nil
}

// entryPaths are the three names one identity may hold in the store.
type entryPaths struct {
	record    string
	tombstone string
	worktree  string
}

// inspectRecordPath reports whether a regular record file is present, without
// following a link.
func inspectRecordPath(path string) (domainlease.Presence, error) {
	info, err := os.Lstat(path)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist):
		return domainlease.PresenceAbsent, nil
	default:
		return domainlease.PresenceUnknown, fmt.Errorf("lease: could not inspect %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return domainlease.PresenceUnknown, nil
	}
	return domainlease.PresencePresent, nil
}

// inspectWorktreePath reports whether a directory is present, without following
// a link.
func inspectWorktreePath(path string) (domainlease.Presence, error) {
	info, err := os.Lstat(path)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist):
		return domainlease.PresenceAbsent, nil
	default:
		return domainlease.PresenceUnknown, fmt.Errorf("lease: could not inspect %s: %w", path, err)
	}
	if !info.IsDir() {
		return domainlease.PresenceUnknown, nil
	}
	return domainlease.PresencePresent, nil
}

// Journal is the AttemptState backed by the clone's run store: the run journal is
// the only authority that can say an attempt ended.
type Journal struct {
	// RunsRoot is the clone's runs directory, store.Path(storeRoot, store.Runs).
	RunsRoot string
}

// NewJournal returns the journal of one clone store root.
func NewJournal(storeRoot string) Journal {
	return Journal{RunsRoot: store.Path(storeRoot, store.Runs)}
}

// Settled reports whether the attempt recorded a terminal outcome. A run or an
// attempt the journal does not hold answers false: absence is not proof of death,
// so the lease is preserved. A journal that cannot be read is an error, because a
// guess either deletes live work or leaves a corpse forever.
func (journal Journal) Settled(ctx context.Context, runID run.RunID, attemptID run.AttemptID) (bool, error) {
	if ctx == nil {
		return false, errors.New("lease: the context is missing")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if strings.TrimSpace(journal.RunsRoot) == "" {
		return false, errors.New("lease: the runs root is missing")
	}
	if err := runID.Validate(); err != nil {
		return false, fmt.Errorf("lease: the run identity is invalid: %w", err)
	}
	if err := attemptID.Validate(); err != nil {
		return false, fmt.Errorf("lease: the attempt identity is invalid: %w", err)
	}

	record, err := runstore.Latest(journal.RunsRoot, runID)
	if err != nil {
		if errors.Is(err, runstore.ErrSnapshotMissing) {
			// No run is not proof that its attempt died.
			return false, nil
		}
		return false, fmt.Errorf("lease: could not read the run journal of %s: %w", runID, err)
	}
	for _, attempt := range record.Attempts {
		if attempt.ID != attemptID {
			continue
		}
		return attempt.Outcome == run.OutcomeSucceeded || attempt.Outcome == run.OutcomeFailed, nil
	}
	// A run with no such attempt is not proof either.
	return false, nil
}

// Aborted reports whether the journal recorded an abort for the exact lease the
// proof names. The abort is the durable evidence a pre-append failure left
// behind, so it authorizes cleanup only when run, attempt, lease identity,
// owner, base, surfaces and creation instant all match. An absent run answers
// false: absence is never proof of death. A journal that cannot be read is an
// error, because deleting on an unreadable journal destroys live work.
func (journal Journal) Aborted(ctx context.Context, proof AbortProof) (bool, error) {
	if ctx == nil {
		return false, errors.New("lease: the context is missing")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if strings.TrimSpace(journal.RunsRoot) == "" {
		return false, errors.New("lease: the runs root is missing")
	}
	if err := proof.Run.Validate(); err != nil {
		return false, fmt.Errorf("lease: the proof names no run: %w", err)
	}
	if err := proof.Attempt.Validate(); err != nil {
		return false, fmt.Errorf("lease: the proof names no attempt: %w", err)
	}
	if _, err := domainlease.ParseID(proof.Lease); err != nil {
		return false, fmt.Errorf("lease: the proof names no lease: %w", err)
	}
	if proof.CreatedAt == "" {
		return false, errors.New("lease: the proof names no creation instant")
	}

	record, err := runstore.Reconstruct(journal.RunsRoot, proof.Run)
	if err != nil {
		if errors.Is(err, runstore.ErrSnapshotMissing) {
			return false, nil
		}
		return false, fmt.Errorf("lease: could not prove the run journal of %s: %w", proof.Run, err)
	}
	abort := record.Run.Abort
	if abort == nil {
		return false, nil
	}
	if abort.Run != proof.Run ||
		abort.Attempt != proof.Attempt ||
		abort.Lease.String() != proof.Lease ||
		abort.Owner != proof.Owner ||
		abort.BaseCommit != proof.BaseCommit ||
		abort.BaseTree != proof.BaseTree ||
		!slices.Equal(abort.Surfaces, proof.Surfaces) ||
		abort.CreatedAt != proof.CreatedAt {
		return false, nil
	}
	return true, nil
}

// sameRecord compares the meaning of two records, including the surface order a
// record publishes.
func sameRecord(left, right domainlease.Record) bool {
	return left.ID == right.ID &&
		left.Run == right.Run &&
		left.Attempt == right.Attempt &&
		left.Owner == right.Owner &&
		left.BaseCommit == right.BaseCommit &&
		left.BaseTree == right.BaseTree &&
		left.CreatedAt == right.CreatedAt &&
		slices.Equal(left.Surfaces, right.Surfaces)
}

// settlementOf proves one durable record dead. Only a terminal attempt outcome
// or an abort naming the exact same lease authorizes cleanup; anything else is a
// live or unknown lease that must be preserved, and an unreadable journal is an
// error instead of a guess.
func settlementOf(ctx context.Context, attempts AttemptState, record domainlease.Record) (domainlease.Settlement, error) {
	settled, err := attempts.Settled(ctx, record.Run, record.Attempt)
	if err != nil {
		return domainlease.SettlementUnknown, err
	}
	if settled {
		return domainlease.SettlementSettled, nil
	}
	aborted, err := attempts.Aborted(ctx, AbortProofOf(record))
	if err != nil {
		return domainlease.SettlementUnknown, err
	}
	if aborted {
		return domainlease.SettlementSettled, nil
	}
	return domainlease.SettlementRunning, nil
}

// worktreeAlreadyGone accepts the one git refusal that is safe to continue past:// the path is unregistered and nothing exists there. A registered worktree whose
// directory vanished is removed by git itself, which is how stale registry
// metadata is pruned; a path that is present but unregistered is never accepted,
// because a directory this adapter did not create is not a lease to delete.
func worktreeAlreadyGone(err error, path string) bool {
	if !errors.Is(err, gitx.ErrWorktreeMissing) {
		return false
	}
	_, statErr := os.Lstat(path)
	return errors.Is(statErr, fs.ErrNotExist)
}
