package runstore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	"github.com/biggs-100/odachi/internal/domain/run"
)

// readSnapshot strictly decodes one snapshot and returns the exact bytes the
// record holds: a link hashes what was published, never a re-encoding that
// would normalize a hand-edited spelling into a matching hash. Absence and
// damage are different answers.
func readSnapshot(dir string, id run.RunID, revision run.Revision) (run.Run, []byte, error) {
	path, err := snapshotPath(dir, revision)
	if err != nil {
		return run.Run{}, nil, err
	}
	var wire snapshotWire
	data, err := fsx.ReadRecordWithBytes(path, MaxRecordBytes, &wire)
	if err != nil {
		if errors.Is(err, fsx.ErrRecordMissing) {
			return run.Run{}, nil, fmt.Errorf("%w: %w", ErrSnapshotMissing, err)
		}
		return run.Run{}, nil, fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
	}
	if !supportedSchema(wire.Schema) {
		return run.Run{}, nil, fmt.Errorf("%w: %d", ErrSchemaUnknown, wire.Schema)
	}
	if wire.Schema == SchemaV1 && wire.Run.Abort != nil {
		return run.Run{}, nil, fmt.Errorf("%w: schema %d cannot carry an abort", ErrSnapshotCorrupt, wire.Schema)
	}
	stored, err := decodeRun(wire.Run)
	if err != nil {
		return run.Run{}, nil, fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
	}
	if stored.ID != id {
		return run.Run{}, nil, fmt.Errorf("%w: revision %d names run %v", ErrForeignEntry, revision, stored.ID)
	}
	if stored.Revision != revision {
		return run.Run{}, nil, fmt.Errorf("%w: revision %d records revision %d", ErrSnapshotCorrupt, revision, stored.Revision)
	}
	return stored, data, nil
}

// readEvent strictly decodes one link, checks that its own hash covers what it
// publishes, and returns both the wire form and the event it duplicates.
func readEvent(dir string, id run.RunID, revision run.Revision) (linkWire, run.Event, error) {
	path, err := eventPath(dir, revision)
	if err != nil {
		return linkWire{}, run.Event{}, err
	}
	var link linkWire
	if err := fsx.ReadRecord(path, MaxRecordBytes, &link); err != nil {
		if errors.Is(err, fsx.ErrRecordMissing) {
			return linkWire{}, run.Event{}, fmt.Errorf("%w: %w", ErrEventGap, err)
		}
		return linkWire{}, run.Event{}, fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
	}
	if !supportedSchema(link.Schema) {
		return linkWire{}, run.Event{}, fmt.Errorf("%w: %d", ErrSchemaUnknown, link.Schema)
	}
	if link.Schema == SchemaV1 && link.Abort != nil {
		return linkWire{}, run.Event{}, fmt.Errorf("%w: event %d records schema %d with an abort", ErrSnapshotCorrupt, revision, link.Schema)
	}
	if link.RunID != id.String() {
		return linkWire{}, run.Event{}, fmt.Errorf("%w: event %d names run %q", ErrForeignEntry, revision, link.RunID)
	}
	if run.Revision(link.Sequence) != revision {
		return linkWire{}, run.Event{}, fmt.Errorf("%w: event %d records sequence %d", ErrSnapshotCorrupt, revision, link.Sequence)
	}
	hash, err := linkDigest(link)
	if err != nil {
		return linkWire{}, run.Event{}, fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
	}
	if link.Hash != hash {
		return linkWire{}, run.Event{}, fmt.Errorf("%w: event %d hash is %q, want %q", ErrSnapshotCorrupt, revision, link.Hash, hash)
	}
	event, err := decodeEvent(link)
	if err != nil {
		return linkWire{}, run.Event{}, fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
	}
	return link, event, nil
}

// readPair reads one revision as the pair it must be: the snapshot, its link,
// the hash that binds them and the next link's previous hash. Revision 1 is the
// genesis and has no link, which is itself checked.
//
// The backward step is one link, not a replay: T6 owns the full chain. It is
// the minimal tail check CAS and idempotency need, because a fork would have to
// claim a previous hash this one step refuses.
func readPair(dir string, id run.RunID, revision run.Revision) (run.Run, run.Event, error) {
	stored, data, err := readSnapshot(dir, id, revision)
	if err != nil {
		return run.Run{}, run.Event{}, err
	}
	if revision == 1 {
		if err := requireNoEvent(dir, id, revision); err != nil {
			return run.Run{}, run.Event{}, err
		}
		return stored, run.Event{}, nil
	}
	link, event, err := readEvent(dir, id, revision)
	if err != nil {
		if errors.Is(err, ErrEventGap) {
			return run.Run{}, run.Event{}, fmt.Errorf("%w: %w", ErrPartialTail, err)
		}
		return run.Run{}, run.Event{}, err
	}
	if hash := digest(data); link.SnapshotHash != hash {
		return run.Run{}, run.Event{}, fmt.Errorf("%w: event %d hashes snapshot %q, the record hashes %q", ErrSnapshotCorrupt, revision, link.SnapshotHash, hash)
	}
	if err := crossCheck(stored, link, event); err != nil {
		return run.Run{}, run.Event{}, err
	}
	previous, err := previousHash(dir, id, revision)
	if err != nil {
		return run.Run{}, run.Event{}, err
	}
	if link.PreviousHash != previous {
		return run.Run{}, run.Event{}, fmt.Errorf("%w: event %d follows %q, the chain follows %q", ErrSnapshotCorrupt, revision, link.PreviousHash, previous)
	}
	return stored, event, nil
}

// requireNoEvent refuses a link at the genesis revision: revision 1 is the
// authorization, not the result of a command.
func requireNoEvent(dir string, id run.RunID, revision run.Revision) error {
	path, err := eventPath(dir, revision)
	if err != nil {
		return err
	}
	_, err = os.Lstat(path)
	switch {
	case err == nil:
		return fmt.Errorf("%w: revision %d is the genesis and carries a link", ErrSnapshotCorrupt, revision)
	case errors.Is(err, fs.ErrNotExist):
		return nil
	default:
		return fmt.Errorf("%w: inspect %s: %w", ErrSnapshotCorrupt, path, err)
	}
}

// crossCheck proves the link explains the snapshot. The link duplicates the
// event, so both halves must name the same revision, state, candidate, key,
// attempt, routing and reason.
func crossCheck(stored run.Run, link linkWire, event run.Event) error {
	if event.RunID != stored.ID {
		return fmt.Errorf("%w: event names run %v", ErrForeignEntry, event.RunID)
	}
	if event.Sequence != stored.Revision || event.Expected != stored.Revision-1 {
		return fmt.Errorf("%w: event %d follows %d, snapshot is revision %d", ErrSnapshotCorrupt, event.Sequence, event.Expected, stored.Revision)
	}
	if event.State != stored.State {
		return fmt.Errorf("%w: event %d names state %s, snapshot %s", ErrSnapshotCorrupt, event.Sequence, event.State, stored.State)
	}
	if event.Candidate != stored.Candidate {
		return fmt.Errorf("%w: event %d names candidate %v, snapshot %v", ErrSnapshotCorrupt, event.Sequence, event.Candidate, stored.Candidate)
	}
	if event.CandidateOrigin != stored.CandidateOrigin {
		return fmt.Errorf("%w: event %d names candidate origin %s, snapshot %s", ErrSnapshotCorrupt, event.Sequence, event.CandidateOrigin, stored.CandidateOrigin)
	}
	if event.Reason != stored.BlockReason {
		return fmt.Errorf("%w: event %d names reason %q, snapshot %q", ErrSnapshotCorrupt, event.Sequence, event.Reason, stored.BlockReason)
	}
	if index := int(stored.Revision) - 2; index >= len(stored.Keys) || stored.Keys[index] != event.Key {
		return fmt.Errorf("%w: event %d carries key %q the snapshot does not record at that revision", ErrSnapshotCorrupt, event.Sequence, event.Key)
	}
	if event.Attempt != nil && !slices.ContainsFunc(stored.Attempts, func(attempt run.Attempt) bool {
		return attempt.ID == *event.Attempt
	}) {
		return fmt.Errorf("%w: event %d names attempt %v the snapshot does not hold", ErrSnapshotCorrupt, event.Sequence, *event.Attempt)
	}
	if event.Abort != nil || stored.Abort != nil {
		wantAbort := wireAbortOrNil(stored.Abort)
		want, err := json.Marshal(wantAbort)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
		}
		got, err := json.Marshal(link.Abort)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
		}
		if !bytes.Equal(want, got) {
			return fmt.Errorf("%w: event %d carries another abort than the snapshot", ErrSnapshotCorrupt, event.Sequence)
		}
	}
	if link.Routing == nil {
		return nil
	}
	want, err := json.Marshal(wireRouting(stored.Routing))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
	}
	got, err := json.Marshal(link.Routing)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSnapshotCorrupt, err)
	}
	if !bytes.Equal(want, got) {
		return fmt.Errorf("%w: event %d carries another routing than the snapshot", ErrSnapshotCorrupt, event.Sequence)
	}
	return nil
}

// previousHash is what one link must follow: the genesis snapshot hash for
// revision 2, and the previous link's own hash afterwards.
func previousHash(dir string, id run.RunID, sequence run.Revision) (string, error) {
	switch {
	case sequence < 2:
		return "", fmt.Errorf("%w: revision %d has no previous link", ErrSnapshotCorrupt, sequence)
	case sequence == 2:
		_, data, err := readSnapshot(dir, id, 1)
		if err != nil {
			return "", err
		}
		return digest(data), nil
	default:
		link, _, err := readEvent(dir, id, sequence-1)
		if err != nil {
			return "", err
		}
		return link.Hash, nil
	}
}
