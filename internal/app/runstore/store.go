package runstore

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	"github.com/biggs-100/odachi/internal/domain/run"
)

// The store adds the failures a durable journal can meet that the domain cannot
// name, because the domain owns no disk. Each one wraps the cause, so a caller
// keeps errors.Is against the domain sentinel and against fsx.
var (
	// ErrSnapshotMissing reports that the revision a caller named has no
	// snapshot. It is the absence of a run or of a revision, never corruption.
	ErrSnapshotMissing = errors.New("run snapshot is missing")
	// ErrSnapshotCorrupt reports a snapshot or link that exists but cannot be
	// trusted: truncated, oversized, malformed, hash-mismatched, or recording a
	// value the domain refuses.
	ErrSnapshotCorrupt = errors.New("run snapshot is corrupt")
	// ErrEventGap reports that a link the chain needs is missing: the
	// predecessor a revision must follow, so the revision cannot be proven to be
	// part of this log. A revision missing its own link is ErrPartialTail.
	ErrEventGap = errors.New("run event is missing")
	// ErrForeignEntry reports a record that names another run, so a copied or
	// swapped file is refused instead of read as this run's history.
	ErrForeignEntry = errors.New("run record belongs to another run")
	// ErrSchemaUnknown reports a record whose schema this package does not
	// speak. A newer writer must not be silently truncated into an older shape.
	ErrSchemaUnknown = errors.New("run record schema is unknown")
	// ErrPartialTail reports a journal whose last revision is incomplete: a
	// snapshot without its link, or a link without its snapshot. It is never
	// presented as a healthy revision.
	ErrPartialTail = errors.New("run journal ends in a partial revision")
)

// Start authorizes the genesis revision of one run under root. It publishes
// only revision 1, which has no key and no event, and it is idempotent: the
// identical authorization returns the stored run, and different bytes under the
// same run identity are refused as a foreign run.
//
// root is the caller-supplied runs root; the run directory is derived from the
// validated identity alone, never from text a caller supplies.
func Start(root string, id run.RunID, step run.StepID, authority run.Authority, routing run.Routing) (run.Run, error) {
	authorized, err := run.Authorize(id, step, authority, routing)
	if err != nil {
		return run.Run{}, err
	}
	data, err := encodeSnapshot(authorized)
	if err != nil {
		return run.Run{}, err
	}
	dir, err := runDir(root, id)
	if err != nil {
		return run.Run{}, err
	}

	stored, storedData, err := readSnapshot(dir, id, authorized.Revision)
	switch {
	case err == nil:
		return convergeGenesis(dir, id, stored, storedData, data)
	case errors.Is(err, ErrSnapshotMissing):
	default:
		return run.Run{}, err
	}

	if err := prepare(dir); err != nil {
		return run.Run{}, err
	}
	if err := requireNoEvent(dir, id, authorized.Revision); err != nil {
		return run.Run{}, err
	}
	path, err := snapshotPath(dir, authorized.Revision)
	if err != nil {
		return run.Run{}, err
	}
	if err := publish(path, data); err != nil {
		if !errors.Is(err, fsx.ErrRecordExists) {
			return run.Run{}, err
		}
		// A racing start published this identity first: converge on its bytes
		// or refuse it, but never replace what is already durable.
		stored, storedData, readErr := readSnapshot(dir, id, authorized.Revision)
		if readErr != nil {
			return run.Run{}, readErr
		}
		return convergeGenesis(dir, id, stored, storedData, data)
	}
	return authorized, nil
}

// convergeGenesis decides an existing revision 1 against the authorization this
// call meant to publish.
func convergeGenesis(dir string, id run.RunID, stored run.Run, storedData, data []byte) (run.Run, error) {
	if !bytes.Equal(storedData, data) {
		return run.Run{}, fmt.Errorf("%w: %v is already authorized with other bytes", run.ErrForeignRun, id)
	}
	if err := requireNoEvent(dir, id, stored.Revision); err != nil {
		return run.Run{}, err
	}
	return stored, nil
}

// Apply appends one command to the journal under root. It reads the expected
// revision, resolves an existing idempotency key before applying, and returns
// the recorded pair with zero writes on replay. New work delegates to
// Run.Apply and publishes the next snapshot before its link, using the
// revision-named no-replace snapshot as the compare-and-swap cell.
func Apply(root string, cmd run.Command) (run.Run, run.Event, error) {
	if err := cmd.Validate(); err != nil {
		return run.Run{}, run.Event{}, err
	}
	dir, err := runDir(root, cmd.RunID)
	if err != nil {
		return run.Run{}, run.Event{}, err
	}

	current, _, err := readPair(dir, cmd.RunID, cmd.Expected)
	if err != nil {
		return run.Run{}, run.Event{}, err
	}

	if index := slices.Index(current.Keys, cmd.Key); index >= 0 {
		// The key is the caller's identity for one command: the recorded pair
		// is the answer, and this call writes nothing.
		recorded, event, err := readPair(dir, cmd.RunID, run.Revision(index)+2)
		if err != nil {
			return run.Run{}, run.Event{}, err
		}
		return recorded, event, nil
	}

	next, event, err := current.Apply(cmd)
	if err != nil {
		return run.Run{}, run.Event{}, err
	}
	snapshotData, err := encodeSnapshot(next)
	if err != nil {
		return run.Run{}, run.Event{}, err
	}
	previous, err := previousHash(dir, cmd.RunID, event.Sequence)
	if err != nil {
		return run.Run{}, run.Event{}, err
	}
	linkData, err := encodeLink(event, digest(snapshotData), previous)
	if err != nil {
		return run.Run{}, run.Event{}, err
	}

	if err := prepare(dir); err != nil {
		return run.Run{}, run.Event{}, err
	}
	if err := publishSnapshot(dir, cmd.RunID, next, snapshotData); err != nil {
		return run.Run{}, run.Event{}, err
	}
	if err := publishLink(dir, cmd.RunID, event.Sequence, linkData); err != nil {
		return run.Run{}, run.Event{}, err
	}
	return readPair(dir, cmd.RunID, next.Revision)
}

// Latest returns the greatest healthy revision of one run. A snapshot without
// its matching event at the tail is ErrPartialTail, never a healthy revision.
// It proves one pair and its neighbour; Reconstruct proves the whole chain and
// is the read a caller needs before trusting a run after a restart. Reading
// never creates or moves anything.
func Latest(root string, id run.RunID) (run.Run, error) {
	dir, err := runDir(root, id)
	if err != nil {
		return run.Run{}, err
	}
	snapshots := filepath.Join(dir, snapshotDir)
	revisions, err := listRevisions(snapshots)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return run.Run{}, fmt.Errorf("%w: %s", ErrSnapshotMissing, snapshots)
		}
		return run.Run{}, err
	}
	if len(revisions) == 0 {
		return run.Run{}, fmt.Errorf("%w: %s holds no record", ErrSnapshotMissing, snapshots)
	}
	tail := revisions[len(revisions)-1]
	latest, _, err := readPair(dir, id, tail)
	if err != nil {
		return run.Run{}, err
	}

	// A link beyond the last snapshot is the same partial tail read backwards.
	// This package never publishes one, so it is refused, never skipped.
	events, err := listRevisions(filepath.Join(dir, eventDir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return run.Run{}, err
	}
	if len(events) > 0 && events[len(events)-1] > tail {
		return run.Run{}, fmt.Errorf("%w: event %d has no snapshot", ErrPartialTail, events[len(events)-1])
	}
	return latest, nil
}

// runDir derives the run directory from a validated identity. The canonical
// identity alphabet is separator-free base64url, so the joined name cannot
// climb out of root and no caller text selects a path.
func runDir(root string, id run.RunID) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", errors.New("runstore: the runs root is empty")
	}
	if err := id.Validate(); err != nil {
		return "", err
	}
	return filepath.Join(root, id.String()), nil
}

// prepare creates the two record directories under the run, durably.
func prepare(dir string) error {
	for _, name := range [...]string{snapshotDir, eventDir} {
		path := filepath.Join(dir, name)
		if err := fsx.EnsureDir(path, dirMode); err != nil {
			return fmt.Errorf("runstore: prepare %s: %w", path, err)
		}
	}
	return nil
}

// publish writes one record with a no-replace link: a reader sees no name or
// the complete, already synced bytes, and an existing name is never replaced.
func publish(path string, data []byte) error {
	if err := fsx.PublishRecord(path, data, recordMode); err != nil {
		return fmt.Errorf("runstore: publish %s: %w", path, err)
	}
	return nil
}
