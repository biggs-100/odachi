package runstore

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// Journal is one run and the events that were proven to produce it. Revision 1
// is the authorization and has no event, so Events holds revisions 2..tail in
// order; replaying them is a later concern, this type only carries evidence.
type Journal struct {
	Run    run.Run
	Events []run.Event
}

// Refusal is the typed answer of a journal this package will not present: it
// names the run, the first revision that failed (0 for the journal itself), the
// cause that stays reachable through errors.Is, and the one command a human can
// run. It is a diagnosis, never a repair.
type Refusal struct {
	RunID    run.RunID
	Revision run.Revision
	Cause    error
	Recovery string
}

// Error is the one line a human reads: the run, the failing revision, the cause
// and exactly one recovery command.
func (r *Refusal) Error() string {
	return fmt.Sprintf("odachi run %v: revision %d: %s; recover with %s", r.RunID, r.Revision, oneLineCause(r.Cause), r.Recovery)
}

// Unwrap keeps the cause reachable, so a caller matches the domain or storage
// sentinel that refused instead of matching text.
func (r *Refusal) Unwrap() error { return r.Cause }

// RecoveryCommand is the single verb a refusal names for one run. It is stable
// because a human copies it.
func RecoveryCommand(id run.RunID) string {
	return "odachi run recover --run " + id.String()
}

// Reconstruct proves the whole journal of one run and returns its tail with
// every event, or a *Refusal naming the first revision that could not be
// proven. It trusts no body before the layout proves the chain is complete:
// snapshots must be exactly 1..head and links exactly 2..head, and each link
// must hash its snapshot, explain it and follow the previous link's hash.
//
// Each revision is then replayed: the command is recovered from the proven event
// and the snapshot it produced, applied to the reconstructed run, and the
// resulting run and link must encode to the stored bytes. Replay proves the
// history is reachable by the domain's rules; it does not authenticate the
// grant, session or runtime facts those events carry, which managed evidence
// verifies later.
//
// It never repairs: a snapshot without its link, a link without its snapshot or
// a chain that fails its hashes is refused, and no reader is shown a revision
// the journal cannot prove.
func Reconstruct(root string, id run.RunID) (Journal, error) {
	dir, err := runDir(root, id)
	if err != nil {
		return Journal{}, refuse(id, 0, err)
	}

	snapshots, err := listRevisions(filepath.Join(dir, snapshotDir))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Journal{}, refuse(id, 0, fmt.Errorf("%w: %s", ErrSnapshotMissing, filepath.Join(dir, snapshotDir)))
	case err != nil:
		return Journal{}, refuse(id, 0, err)
	}
	if len(snapshots) == 0 {
		return Journal{}, refuse(id, 0, fmt.Errorf("%w: %s holds no record", ErrSnapshotMissing, filepath.Join(dir, snapshotDir)))
	}
	// The layout is the first proof: a missing revision between 1 and the tail
	// is a gap the chain cannot bridge, whatever the surviving bodies say.
	head := snapshots[len(snapshots)-1]
	for i, revision := range snapshots {
		if want := run.Revision(i) + 1; revision != want {
			return Journal{}, refuse(id, want, fmt.Errorf("%w: revision %d has no snapshot", ErrEventGap, want))
		}
	}

	links, err := listRevisions(filepath.Join(dir, eventDir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Journal{}, refuse(id, 0, err)
	}
	present := make(map[run.Revision]bool, len(links))
	for _, revision := range links {
		if revision > head {
			return Journal{}, refuse(id, revision, fmt.Errorf("%w: event %d has no snapshot", ErrPartialTail, revision))
		}
		present[revision] = true
	}
	for revision := run.Revision(2); revision <= head; revision++ {
		if present[revision] {
			continue
		}
		if revision == head {
			return Journal{}, refuse(id, head, fmt.Errorf("%w: revision %d has no link", ErrPartialTail, head))
		}
		return Journal{}, refuse(id, revision, fmt.Errorf("%w: revision %d has no link", ErrEventGap, revision))
	}

	// Revision 1 is the authorization: it has no link, and its exact published
	// bytes are what revision 2 must follow.
	genesisRun, genesis, err := readSnapshot(dir, id, 1)
	if err != nil {
		return Journal{}, refuse(id, 1, err)
	}
	if err := requireNoEvent(dir, id, 1); err != nil {
		return Journal{}, refuse(id, 1, err)
	}

	previous := digest(genesis)
	reconstructed := genesisRun
	journal := Journal{Run: reconstructed, Events: make([]run.Event, 0, len(snapshots)-1)}
	for revision := run.Revision(2); revision <= head; revision++ {
		stored, data, err := readSnapshot(dir, id, revision)
		if err != nil {
			return Journal{}, refuse(id, revision, err)
		}
		link, event, err := readEvent(dir, id, revision)
		if err != nil {
			return Journal{}, refuse(id, revision, err)
		}
		if hash := digest(data); link.SnapshotHash != hash {
			return Journal{}, refuse(id, revision, fmt.Errorf("%w: event %d hashes snapshot %q, the record hashes %q", ErrSnapshotCorrupt, revision, link.SnapshotHash, hash))
		}
		if err := crossCheck(stored, link, event); err != nil {
			return Journal{}, refuse(id, revision, err)
		}
		if link.PreviousHash != previous {
			return Journal{}, refuse(id, revision, fmt.Errorf("%w: event %d follows %q, the chain follows %q", ErrSnapshotCorrupt, revision, link.PreviousHash, previous))
		}
		replayed, err := replayRevision(reconstructed, event, stored, data, link, previous)
		if err != nil {
			return Journal{}, refuse(id, revision, fmt.Errorf("%w: revision %d is not a domain transition: %w", ErrSnapshotCorrupt, revision, err))
		}
		previous = link.Hash
		reconstructed = replayed
		journal.Run = replayed
		journal.Events = append(journal.Events, event)
	}
	return journal, nil
}

// refuse wraps one journal failure with the run, the first failing revision and
// the one command that names a way out.
func refuse(id run.RunID, revision run.Revision, cause error) error {
	return &Refusal{RunID: id, Revision: revision, Cause: cause, Recovery: RecoveryCommand(id)}
}

// oneLineCause keeps the refusal on one line even when a wrapped diagnostic
// carries a line break, so the sentence stays greppable and copyable.
func oneLineCause(cause error) string {
	return strings.ReplaceAll(strings.ReplaceAll(cause.Error(), "\r\n", " "), "\n", " ")
}
