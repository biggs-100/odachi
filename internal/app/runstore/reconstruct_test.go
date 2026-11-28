package runstore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// TestReconstructReturnsTheTailAndEveryProvenEvent: the whole chain is proven
// before the tail is trusted, and the events come back in revision order.
func TestReconstructReturnsTheTailAndEveryProvenEvent(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)

	journal, err := Reconstruct(root, want.ID)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	if journal.Run.Revision != 4 || journal.Run.State != run.StateVerifying {
		t.Fatalf("journal run = revision %d state %s, want revision 4 verifying", journal.Run.Revision, journal.Run.State)
	}
	sameRun(t, journal.Run, want)

	if len(journal.Events) != 3 {
		t.Fatalf("events = %d, want the three links of revisions 2..4", len(journal.Events))
	}
	for i, event := range journal.Events {
		revision := run.Revision(i) + 2
		if event.Sequence != revision || event.Expected != revision-1 {
			t.Fatalf("event %d = sequence %d expected %d, want %d", i, event.Sequence, event.Expected, revision)
		}
	}
	wantKeys := []string{"plan-1", "dispatch-1", "settle-1"}
	for i, event := range journal.Events {
		if event.Key.String() != wantKeys[i] {
			t.Fatalf("event %d key = %q, want %q", i, event.Key, wantKeys[i])
		}
	}
}

// TestReconstructReturnsAGenesisWithNoEvent: a run that was only authorized
// has no link to prove, and its tail is still the genesis a reader asked for.
func TestReconstructReturnsAGenesisWithNoEvent(t *testing.T) {
	root := t.TempDir()
	genesis, err := Start(root, fixtureRunID(t, 1), fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t))
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	journal, err := Reconstruct(root, genesis.ID)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	sameRun(t, journal.Run, genesis)
	if len(journal.Events) != 0 {
		t.Fatalf("events = %d, want none before the plan", len(journal.Events))
	}
}

// TestReconstructReportsAMissingRun: an identity with no journal is an absence
// before it is a revision, so the refusal names revision 0.
func TestReconstructReportsAMissingRun(t *testing.T) {
	root := t.TempDir()
	id := fixtureRunID(t, 9)

	_, err := Reconstruct(root, id)
	if !errors.Is(err, ErrSnapshotMissing) {
		t.Fatalf("Reconstruct() error = %v, want a missing snapshot", err)
	}
	refusal, ok := errors.AsType[*Refusal](err)
	if !ok {
		t.Fatalf("Reconstruct() error = %T, want *Refusal", err)
	}
	if refusal.RunID != id || refusal.Revision != 0 {
		t.Fatalf("refusal = run %v revision %d, want run %v revision 0", refusal.RunID, refusal.Revision, id)
	}
	if refusal.Recovery != RecoveryCommand(id) {
		t.Fatalf("recovery = %q, want %q", refusal.Recovery, RecoveryCommand(id))
	}
}

// TestReconstructRefusesASnapshotGap: a revision the chain needs but the
// directory does not hold is a gap, refused before any body is trusted.
func TestReconstructRefusesASnapshotGap(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	path, err := snapshotPath(filepath.Join(root, want.ID.String()), 3)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	removeRecord(t, path)

	_, err = Reconstruct(root, want.ID)
	if !errors.Is(err, ErrEventGap) {
		t.Fatalf("Reconstruct() error = %v, want a journal gap", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 3 {
		t.Fatalf("refusal = %+v, want revision 3", refusal)
	}
}

// TestReconstructRefusesAnEventGap: a missing link between two proven
// revisions is a gap, never a shorter history.
func TestReconstructRefusesAnEventGap(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	path, err := eventPath(filepath.Join(root, want.ID.String()), 3)
	if err != nil {
		t.Fatalf("eventPath() error = %v", err)
	}
	removeRecord(t, path)

	if _, err := Reconstruct(root, want.ID); !errors.Is(err, ErrEventGap) {
		t.Fatalf("Reconstruct() error = %v, want a journal gap", err)
	}
}

// TestReconstructRefusesALinkBeyondTheLastSnapshot: a link with no snapshot is
// the partial tail read forwards, and the run is never presented at it.
func TestReconstructRefusesALinkBeyondTheLastSnapshot(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	path, err := snapshotPath(filepath.Join(root, want.ID.String()), 4)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	removeRecord(t, path)

	_, err = Reconstruct(root, want.ID)
	if !errors.Is(err, ErrPartialTail) {
		t.Fatalf("Reconstruct() error = %v, want a partial tail", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 4 {
		t.Fatalf("refusal = %+v, want revision 4", refusal)
	}
}

// TestReconstructRefusesAMissingOwnLinkAtTheHead: a tail snapshot without its
// link is a partial revision, never a healthy one.
func TestReconstructRefusesAMissingOwnLinkAtTheHead(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	path, err := eventPath(filepath.Join(root, want.ID.String()), 4)
	if err != nil {
		t.Fatalf("eventPath() error = %v", err)
	}
	removeRecord(t, path)

	_, err = Reconstruct(root, want.ID)
	if !errors.Is(err, ErrPartialTail) {
		t.Fatalf("Reconstruct() error = %v, want a partial tail", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 4 {
		t.Fatalf("refusal = %+v, want revision 4", refusal)
	}
}

// TestReconstructRefusesAForeignSnapshot: a record that names another run is
// refused instead of being adopted by this identity.
func TestReconstructRefusesAForeignSnapshot(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)

	foreignRoot := t.TempDir()
	foreign, err := Start(foreignRoot, fixtureRunID(t, 7), fixtureStepID(t, 8), fixtureAuthority(t), writerRouting(t))
	if err != nil {
		t.Fatalf("foreign Start() error = %v", err)
	}
	path, err := snapshotPath(filepath.Join(root, want.ID.String()), 2)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	rewrite(t, path, snapshotBytes(t, foreignRoot, foreign.ID, 1))

	_, err = Reconstruct(root, want.ID)
	if !errors.Is(err, ErrForeignEntry) {
		t.Fatalf("Reconstruct() error = %v, want a foreign entry", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 2 {
		t.Fatalf("refusal = %+v, want revision 2", refusal)
	}
}

// TestReconstructRefusesAnUnknownSchema: a newer encoding is refused, never
// decoded into this one, and the refusal names the revision that carried it.
func TestReconstructRefusesAnUnknownSchema(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	path, err := snapshotPath(filepath.Join(root, want.ID.String()), 3)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	data := strings.Replace(string(snapshotBytes(t, root, want.ID, 3)), `"schema":1`, `"schema":2`, 1)
	rewrite(t, path, []byte(data))

	_, err = Reconstruct(root, want.ID)
	if !errors.Is(err, ErrSchemaUnknown) {
		t.Fatalf("Reconstruct() error = %v, want an unknown schema", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 3 {
		t.Fatalf("refusal = %+v, want revision 3", refusal)
	}
}

// TestReconstructRefusesANonCanonicalName: a file the layout does not name is
// refused before any revision body is read, so the refusal is journal-level.
func TestReconstructRefusesANonCanonicalName(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	rewrite(t, filepath.Join(recordDir(t, root, want.ID, snapshotDir), "notes.json"), []byte(`{}`))

	_, err := Reconstruct(root, want.ID)
	if !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Reconstruct() error = %v, want a name refusal", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 0 {
		t.Fatalf("refusal = %+v, want revision 0", refusal)
	}
}

// TestReconstructRefusesAGenesisCarryingALink: revision 1 is the
// authorization, so any link there is corruption even when the chain reads.
func TestReconstructRefusesAGenesisCarryingALink(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	path, err := eventPath(filepath.Join(root, want.ID.String()), 1)
	if err != nil {
		t.Fatalf("eventPath() error = %v", err)
	}
	rewrite(t, path, []byte(`{}`))

	_, err = Reconstruct(root, want.ID)
	if !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Reconstruct() error = %v, want corruption at the genesis", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 1 {
		t.Fatalf("refusal = %+v, want revision 1", refusal)
	}
}

// TestReconstructRefusesATamperedSnapshotHash: a link that recomputes its own
// hash around a snapshot hash the published bytes do not produce still fails.
func TestReconstructRefusesATamperedSnapshotHash(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	forgeLink(t, root, want.ID, 3, func(link *linkWire) {
		link.SnapshotHash = strings.Repeat("e", 64)
	})

	_, err := Reconstruct(root, want.ID)
	if !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Reconstruct() error = %v, want corruption from a forged snapshot hash", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 3 {
		t.Fatalf("refusal = %+v, want revision 3", refusal)
	}
}

// TestReconstructRefusesAForgedPreviousHash: the chain carries the previous
// link forward, so a link that recomputes its hash around another predecessor
// cannot open a fork.
func TestReconstructRefusesAForgedPreviousHash(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	forgeLink(t, root, want.ID, 2, func(link *linkWire) {
		link.PreviousHash = strings.Repeat("d", 64)
	})

	_, err := Reconstruct(root, want.ID)
	if !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Reconstruct() error = %v, want corruption from a forked previous hash", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 2 {
		t.Fatalf("refusal = %+v, want revision 2", refusal)
	}
}

// TestRefusalNamesTheRunRevisionCauseAndOneWayOut: the sentence a human reads
// is one line with the run, the failing revision, the cause and exactly one
// command, and the cause stays reachable through errors.Is.
func TestRefusalNamesTheRunRevisionCauseAndOneWayOut(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	forgeLink(t, root, want.ID, 3, func(link *linkWire) {
		link.SnapshotHash = strings.Repeat("e", 64)
	})

	_, err := Reconstruct(root, want.ID)
	if !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Reconstruct() error = %v, want the sentinel to survive", err)
	}
	message := err.Error()
	for _, want := range []string{want.ID.String(), "revision 3", ErrSnapshotCorrupt.Error(), RecoveryCommand(want.ID)} {
		if !strings.Contains(message, want) {
			t.Fatalf("refusal = %q, want it to name %q", message, want)
		}
	}
	if strings.Contains(message, "\n") {
		t.Fatalf("refusal = %q, want one line", message)
	}
	if count := strings.Count(message, "odachi run recover --run"); count != 1 {
		t.Fatalf("refusal = %q, want exactly one recovery command, found %d", message, count)
	}
}

// TestRecoveryCommandIsTheExactVerb: the one command a refusal names is stable
// because a human copies it, not reads it.
func TestRecoveryCommandIsTheExactVerb(t *testing.T) {
	id := fixtureRunID(t, 5)
	if got, want := RecoveryCommand(id), "odachi run recover --run "+id.String(); got != want {
		t.Fatalf("RecoveryCommand() = %q, want %q", got, want)
	}
}

// forgeLink rewrites one link, recomputes its own hash and publishes the exact
// bytes, so a refusal can only come from the chain check and never from a
// stale hash.
func forgeLink(t *testing.T, root string, id run.RunID, revision run.Revision, edit func(*linkWire)) {
	t.Helper()
	link := readLink(t, root, id, revision)
	edit(&link)
	hash, err := linkDigest(link)
	if err != nil {
		t.Fatalf("linkDigest() error = %v", err)
	}
	link.Hash = hash
	data, err := marshalLink(link)
	if err != nil {
		t.Fatalf("marshalLink() error = %v", err)
	}
	path, err := eventPath(filepath.Join(root, id.String()), revision)
	if err != nil {
		t.Fatalf("eventPath() error = %v", err)
	}
	rewrite(t, path, data)
}

// removeRecord deletes one published record, which is the hole a partial
// journal leaves when a writer is killed between its two links.
func removeRecord(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove(%s) error = %v", path, err)
	}
}
