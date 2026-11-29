package lease

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
)

// The cleanup half acts only on a settled attempt and a strict tombstone. The
// tombstone is the durable authority that survives a vanished record; every
// destructive step re-checks the record so changed bytes are preserved.
//
// recoverOne classifies one identity and, when the evidence proves it dead,
// publishes the durable tombstone and removes the worktree before the record.
func recoverOne(ctx context.Context, repoDir, storeRoot string, recovery Recovery, id domainlease.ID) Outcome {
	outcome := Outcome{ID: id, Name: id.String()}

	paths := entryPaths{}
	var err error
	if paths.record, err = RecordPath(storeRoot, id); err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Err = err
		return outcome
	}
	if paths.tombstone, err = TombstonePath(storeRoot, id); err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Err = err
		return outcome
	}
	if paths.worktree, err = WorktreePath(storeRoot, id); err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Err = err
		return outcome
	}

	if outcome.Record, err = inspectRecordPath(paths.record); err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Err = err
		return outcome
	}
	tombstonePresence, err := inspectRecordPath(paths.tombstone)
	if err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Err = err
		return outcome
	}
	if outcome.Worktree, err = inspectWorktreePath(paths.worktree); err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Err = err
		return outcome
	}

	switch outcome.Record {
	case domainlease.PresencePresent:
		outcome.Name = filepath.Base(paths.record)
	case domainlease.PresenceUnknown:
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Detail = "the record path is not a regular file"
		return outcome
	}
	switch tombstonePresence {
	case domainlease.PresencePresent:
		if outcome.Record != domainlease.PresencePresent {
			outcome.Name = filepath.Base(paths.tombstone)
		}
	case domainlease.PresenceUnknown:
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Detail = "the tombstone path is not a regular file"
		return outcome
	}
	switch outcome.Worktree {
	case domainlease.PresencePresent:
		if outcome.Record != domainlease.PresencePresent && tombstonePresence != domainlease.PresencePresent {
			outcome.Name = filepath.Base(paths.worktree)
		}
	case domainlease.PresenceUnknown:
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Detail = "the worktree path is not a directory"
		return outcome
	}

	if tombstonePresence == domainlease.PresencePresent {
		return resumeTombstone(ctx, repoDir, storeRoot, recovery, id, paths, outcome)
	}
	return recoverFresh(ctx, repoDir, storeRoot, recovery, id, paths, outcome)
}

// recoverFresh classifies a lease from its record and, when settlement proves it
// dead, publishes the tombstone before anything is removed. A lost publication
// means another recovery may own the identity, so this call mutates nothing.
func recoverFresh(ctx context.Context, repoDir, storeRoot string, recovery Recovery, id domainlease.ID, paths entryPaths, outcome Outcome) Outcome {
	settlement := domainlease.SettlementUnknown
	var inspected domainlease.Record
	recordVanished := false
	if outcome.Record == domainlease.PresencePresent {
		record, readErr := Read(storeRoot, id)
		switch {
		case readErr == nil:
			inspected = record
			if err := ctx.Err(); err != nil {
				outcome.Kind = domainlease.KindUnclassifiable
				outcome.Err = err
				return outcome
			}
			settled, evidenceErr := recovery.Attempts.Settled(ctx, record.Run, record.Attempt)
			if evidenceErr != nil {
				outcome.Kind = domainlease.KindUnclassifiable
				outcome.Err = fmt.Errorf("lease: could not prove the attempt of %s: %w", id, evidenceErr)
				return outcome
			}
			settlement = domainlease.SettlementRunning
			if settled {
				settlement = domainlease.SettlementSettled
			}
		case errors.Is(readErr, ErrLeaseMissing):
			// The record vanished between the listing and the read. Nothing was
			// proven settled, so the observed presences are the whole evidence
			// and no cleanup may start from them.
			outcome.Record = domainlease.PresenceAbsent
			recordVanished = true
		default:
			outcome.Kind = domainlease.KindUnclassifiable
			outcome.Err = readErr
			return outcome
		}
	}
	outcome.Settlement = settlement
	outcome.Kind = domainlease.Classify(domainlease.Evidence{
		Settlement: settlement,
		Record:     outcome.Record,
		Worktree:   outcome.Worktree,
	})
	if recordVanished {
		return outcome
	}

	switch outcome.Kind {
	case domainlease.KindStale, domainlease.KindOrphan:
		if err := publishTombstone(recovery, storeRoot, id, inspected); err != nil {
			if errors.Is(err, fsx.ErrRecordExists) {
				// Another recovery published first and may be deleting right
				// now. This call observed no tombstone at its start, so it is
				// not the cleanup actor: it reports in-progress and mutates
				// nothing.
				outcome.Kind = domainlease.KindLiveOrUnknown
				outcome.Detail = "another recovery holds this lease"
				return outcome
			}
			outcome.Kind = domainlease.KindUnclassifiable
			outcome.Err = fmt.Errorf("lease: could not publish the tombstone of %s: %w", id, err)
			return outcome
		}
		if cleanupErr := removeSettled(ctx, repoDir, storeRoot, recovery, id, &outcome, paths, inspected, true); cleanupErr != nil {
			outcome.Err = cleanupErr
		}
	}
	return outcome
}

// resumeTombstone treats a tombstone observed at the start as cleanup authority:
// it strictly decodes it, requires its encoded identity to match the name, and
// re-checks settlement from the attempt it names before finishing the deletion.
func resumeTombstone(ctx context.Context, repoDir, storeRoot string, recovery Recovery, id domainlease.ID, paths entryPaths, outcome Outcome) Outcome {
	tombstone, err := readTombstone(storeRoot, id)
	if err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Err = err
		return outcome
	}
	if outcome.Record != domainlease.PresencePresent && outcome.Worktree != domainlease.PresencePresent {
		// The tombstone outlived a finished cleanup. It stays as durable
		// evidence and there is nothing to remove.
		outcome.Kind = domainlease.KindNone
		outcome.Detail = "the tombstone already outlived its lease"
		return outcome
	}
	if err := ctx.Err(); err != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Err = err
		return outcome
	}

	settled, evidenceErr := recovery.Attempts.Settled(ctx, tombstone.Run, tombstone.Attempt)
	if evidenceErr != nil {
		outcome.Kind = domainlease.KindUnclassifiable
		outcome.Err = fmt.Errorf("lease: could not prove the tombstoned attempt of %s: %w", id, evidenceErr)
		return outcome
	}
	if !settled {
		outcome.Settlement = domainlease.SettlementRunning
		outcome.Kind = domainlease.KindLiveOrUnknown
		outcome.Detail = "the tombstoned attempt is not settled"
		return outcome
	}
	outcome.Settlement = domainlease.SettlementSettled

	recordPresent := outcome.Record == domainlease.PresencePresent
	if recordPresent {
		current, readErr := Read(storeRoot, id)
		if readErr != nil {
			outcome.Kind = domainlease.KindUnclassifiable
			outcome.Err = readErr
			return outcome
		}
		if !sameRecord(current, tombstone) {
			outcome.Kind = domainlease.KindUnclassifiable
			outcome.Detail = "the record changed beside its tombstone"
			outcome.Err = fmt.Errorf("lease: the record of %s changed beside its tombstone and was preserved", id)
			return outcome
		}
	}

	if outcome.Worktree == domainlease.PresencePresent {
		outcome.Kind = domainlease.KindStale
	} else {
		outcome.Kind = domainlease.KindOrphan
	}
	if cleanupErr := removeSettled(ctx, repoDir, storeRoot, recovery, id, &outcome, paths, tombstone, recordPresent); cleanupErr != nil {
		outcome.Err = cleanupErr
	}
	return outcome
}

// publishTombstone writes the canonical bytes of the proved record under the
// tombstone name with no-replace semantics, so exactly one cleanup owns an
// identity and the evidence survives a crash.
func publishTombstone(recovery Recovery, storeRoot string, id domainlease.ID, record domainlease.Record) error {
	path, err := TombstonePath(storeRoot, id)
	if err != nil {
		return err
	}
	data, err := encode(record)
	if err != nil {
		return err
	}
	return recovery.Files.Publish(path, data, recordMode)
}

// readTombstone strictly decodes the durable tombstone of one identity and
// requires its encoded identity to be the name it sits under. A malformed or
// foreign value is a refusal: it is not cleanup authority.
func readTombstone(storeRoot string, id domainlease.ID) (domainlease.Record, error) {
	path, err := TombstonePath(storeRoot, id)
	if err != nil {
		return domainlease.Record{}, err
	}

	var wire recordWire
	if err := fsx.ReadRecord(path, MaxRecordBytes, &wire); err != nil {
		if errors.Is(err, fsx.ErrRecordMissing) {
			return domainlease.Record{}, fmt.Errorf("%w: the tombstone %s vanished", ErrLeaseMissing, path)
		}
		return domainlease.Record{}, fmt.Errorf("lease: could not read the tombstone %s: %w", path, err)
	}
	if wire.Schema != Schema {
		return domainlease.Record{}, fmt.Errorf("%w: tombstone %s holds schema %d and this build speaks %d", ErrSchemaUnknown, path, wire.Schema, Schema)
	}

	tombstone, err := recordFromWire(wire)
	if err != nil {
		return domainlease.Record{}, fmt.Errorf("lease: tombstone %s: %w", path, err)
	}
	if tombstone.ID != id {
		return domainlease.Record{}, fmt.Errorf("%w: tombstone %s names %s", ErrLeaseForeign, path, tombstone.ID)
	}
	return tombstone, nil
}

// removeSettled removes a settled lease worktree-first, and only removes the
// record once git has pruned the worktree. Git is asked even when the directory
// already vanished, because a detached worktree whose directory is gone is still
// registered, and deleting the record without it would leave the clone
// advertising a worktree no attempt holds. A present record is re-read after the
// worktree removal and again immediately before the unlink: a record that
// vanished is treated as already gone, and a record that changed is preserved and
// refused because it is not the value this cleanup proved dead. An absent record
// passed to a resumed cleanup stays absent unless an equal record reappears; a
// missing unlink is success, because there is nothing left to remove. A failure
// at either step stops the removal and leaves the remaining entry for the report.
func removeSettled(ctx context.Context, repoDir, storeRoot string, recovery Recovery, id domainlease.ID, outcome *Outcome, paths entryPaths, inspected domainlease.Record, recordPresent bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if recordPresent {
		if _, err := reReadRecord(storeRoot, id, inspected); err != nil {
			if !errors.Is(err, ErrLeaseMissing) {
				return err
			}
			// The durable tombstone, not the record, authorizes this cleanup.
			// A record that vanished beside it is already gone, so the
			// worktree it named must still be removed.
			recordPresent = false
			outcome.Record = domainlease.PresenceAbsent
			outcome.RecordRemoved = true
		}
	}
	if err := recovery.Git.RemoveWorktree(repoDir, paths.worktree); err != nil {
		if !worktreeAlreadyGone(err, paths.worktree) {
			return fmt.Errorf("lease: could not remove the worktree %s: %w", paths.worktree, err)
		}
	}
	outcome.WorktreeRemoved = true
	if err := ctx.Err(); err != nil {
		return err
	}

	if recordPresent {
		if _, err := reReadRecord(storeRoot, id, inspected); err != nil {
			if errors.Is(err, ErrLeaseMissing) {
				outcome.Record = domainlease.PresenceAbsent
				outcome.RecordRemoved = true
				return nil
			}
			return err
		}
	} else {
		// A resumed cleanup expected no record. If one reappeared beside the
		// tombstone it must still be the value the tombstone proves dead;
		// otherwise it is preserved and the unlink is refused.
		current, err := Read(storeRoot, id)
		switch {
		case errors.Is(err, ErrLeaseMissing):
			outcome.Record = domainlease.PresenceAbsent
			outcome.RecordRemoved = true
			return nil
		case err != nil:
			return fmt.Errorf("lease: could not re-read the record of %s: %w", id, err)
		case !sameRecord(current, inspected):
			return fmt.Errorf("lease: the record of %s changed during recovery and was preserved", id)
		}
	}

	if err := recovery.Files.RemoveRecord(paths.record); err != nil {
		if errors.Is(err, fsx.ErrRecordMissing) {
			// The record was already unlinked, so the cleanup is finished.
			outcome.Record = domainlease.PresenceAbsent
			outcome.RecordRemoved = true
			return nil
		}
		return fmt.Errorf("lease: could not remove the record %s: %w", paths.record, err)
	}
	outcome.RecordRemoved = true
	return nil
}

// reReadRecord reads the record again and refuses a value other than the one the
// cleanup inspected. An absent record is ErrLeaseMissing; any other read failure
// is a refusal too, because the unlink would otherwise act on an unproven name.
func reReadRecord(storeRoot string, id domainlease.ID, inspected domainlease.Record) (domainlease.Record, error) {
	current, err := Read(storeRoot, id)
	if err != nil {
		if errors.Is(err, ErrLeaseMissing) {
			return domainlease.Record{}, err
		}
		return domainlease.Record{}, fmt.Errorf("lease: could not re-read the record of %s: %w", id, err)
	}
	if !sameRecord(current, inspected) {
		return domainlease.Record{}, fmt.Errorf("lease: the record of %s changed during recovery and was preserved", id)
	}
	return current, nil
}
