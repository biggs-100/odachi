package runstore

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// TestLatestRefusesAPartialTail: a snapshot without its link is never healthy
// and is never extended: a command over that revision is refused until a retry
// completes the pair.
func TestLatestRefusesAPartialTail(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	cmd := blockCommand(t, planned)
	next := snapshotOnly(t, root, planned, cmd)

	if _, err := Latest(root, planned.ID); !errors.Is(err, ErrPartialTail) {
		t.Fatalf("Latest() error = %v, want a partial tail", err)
	}
	if _, _, err := Apply(root, commandFor(t, next, "cancel-1", run.CommandCancel)); !errors.Is(err, ErrPartialTail) {
		t.Fatalf("Apply() error = %v, want a partial tail", err)
	}
}

// TestLatestRefusesACorruptSnapshot: a truncated record is corruption, never a
// smaller revision.
func TestLatestRefusesACorruptSnapshot(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	path, err := snapshotPath(filepath.Join(root, planned.ID.String()), 2)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	data := snapshotBytes(t, root, planned.ID, 2)
	rewrite(t, path, data[:len(data)/2])

	if _, err := Latest(root, planned.ID); !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Latest() error = %v, want corruption", err)
	}
}

// TestLatestRefusesAReformattedSnapshot: snapshot_hash binds the exact bytes
// that were published, so valid JSON that differs only in whitespace is
// corrupt, not the same snapshot under another spelling.
func TestLatestRefusesAReformattedSnapshot(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	path, err := snapshotPath(filepath.Join(root, planned.ID.String()), 2)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	rewrite(t, path, reformatted(t, snapshotBytes(t, root, planned.ID, 2)))

	if _, err := Latest(root, planned.ID); !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Latest() error = %v, want corruption from bytes the link does not hash", err)
	}
}

// TestLatestRefusesAForeignSnapshot: a record that names another run is
// refused instead of being adopted by this identity.
func TestLatestRefusesAForeignSnapshot(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)

	foreignRoot := t.TempDir()
	foreign, err := Start(foreignRoot, fixtureRunID(t, 7), fixtureStepID(t, 8), fixtureAuthority(t), writerRouting(t))
	if err != nil {
		t.Fatalf("foreign Start() error = %v", err)
	}
	foreignData, err := encodeSnapshot(foreign)
	if err != nil {
		t.Fatalf("encodeSnapshot() error = %v", err)
	}
	path, err := snapshotPath(filepath.Join(root, planned.ID.String()), 1)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	rewrite(t, path, foreignData)

	if _, err := Latest(root, planned.ID); !errors.Is(err, ErrForeignEntry) {
		t.Fatalf("Latest() error = %v, want a foreign entry", err)
	}
}

// TestLatestRefusesANonRevisionName: a file the layout does not name is a
// refusal, not an entry Latest can skip.
func TestLatestRefusesANonRevisionName(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	rewrite(t, filepath.Join(recordDir(t, root, planned.ID, snapshotDir), "notes.json"), []byte(`{}`))

	if _, err := Latest(root, planned.ID); !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Latest() error = %v, want a name refusal", err)
	}
}

// TestLatestRefusesAnUnknownSchema: a newer encoding is refused, never decoded
// into this one.
func TestLatestRefusesAnUnknownSchema(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	path, err := snapshotPath(filepath.Join(root, planned.ID.String()), 1)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	data := strings.Replace(string(snapshotBytes(t, root, planned.ID, 1)), `"schema":2`, `"schema":3`, 1)
	rewrite(t, path, []byte(data))

	if _, err := Latest(root, planned.ID); !errors.Is(err, ErrSchemaUnknown) {
		t.Fatalf("Latest() error = %v, want an unknown schema", err)
	}
}

// TestLatestRefusesAHostileDocument names the four documents a strict read must
// never accept: an unknown field, a trailing value, a null document and an
// invalid domain value.
func TestLatestRefusesAHostileDocument(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	path, err := snapshotPath(filepath.Join(root, planned.ID.String()), 1)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	original := string(snapshotBytes(t, root, planned.ID, 1))

	cases := []struct {
		name string
		data string
	}{
		{"unknown field", strings.Replace(original, `"schema":2`, `"schema":2,"extra":true`, 1)},
		{"trailing value", original + `{}`},
		{"null document", `null`},
		{"invalid state", strings.Replace(original, `"state":"authorized"`, `"state":"paused"`, 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rewrite(t, path, []byte(tc.data))
			if _, err := Latest(root, planned.ID); !errors.Is(err, ErrSnapshotCorrupt) {
				t.Fatalf("Latest() error = %v, want corruption", err)
			}
		})
	}
}

// TestLatestReportsAMissingRun: an identity with no journal is an absence.
func TestLatestReportsAMissingRun(t *testing.T) {
	root := t.TempDir()
	if _, err := Latest(root, fixtureRunID(t, 9)); !errors.Is(err, ErrSnapshotMissing) {
		t.Fatalf("Latest() error = %v, want a missing snapshot", err)
	}
}

// TestLatestReturnsTheGreatestHealthyRevision: the tail is the last complete
// pair, with the routing, attempts and block reason the chain recorded.
func TestLatestReturnsTheGreatestHealthyRevision(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	got, err := Latest(root, want.ID)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	if got.Revision != 4 || got.State != run.StateVerifying {
		t.Fatalf("Latest() = revision %d state %s, want revision 4 verifying", got.Revision, got.State)
	}
	sameRun(t, got, want)
}

// TestLatestIgnoresAWriterStagingFile: a publisher killed between staging and
// linking leaves fsx's own ".<revision>.json.stage-*" file behind. It is a
// leftover, not a record, and Latest must still read the healthy tail.
func TestLatestIgnoresAWriterStagingFile(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	stage := filepath.Join(recordDir(t, root, want.ID, snapshotDir), ".00000005.json.stage-123456789")
	rewrite(t, stage, []byte("bytes the publisher never linked"))

	got, err := Latest(root, want.ID)
	if err != nil {
		t.Fatalf("Latest() error = %v, want the staged leftover ignored", err)
	}
	if got.Revision != want.Revision {
		t.Fatalf("Latest() = revision %d, want %d", got.Revision, want.Revision)
	}
}

// TestLatestRefusesAForeignNameBesideARevision: the staging exception is exact,
// so another dotfile, a staging name that carries no valid revision and a
// directory with the staging shape all stay corruption.
func TestLatestRefusesAForeignNameBesideARevision(t *testing.T) {
	cases := []struct {
		name string
		dir  bool
	}{
		{name: ".notes.json"},
		{name: ".00000000.json.stage-123456789"},
		{name: ".00000002.json.stage-123456789", dir: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			planned := plannedRun(t, root)
			path := filepath.Join(recordDir(t, root, planned.ID, snapshotDir), tc.name)
			if tc.dir {
				if err := os.Mkdir(path, 0o700); err != nil {
					t.Fatalf("Mkdir(%s) error = %v", path, err)
				}
			} else {
				rewrite(t, path, []byte(`{}`))
			}

			if _, err := Latest(root, planned.ID); !errors.Is(err, ErrSnapshotCorrupt) {
				t.Fatalf("Latest() error = %v, want corruption from %q", err, tc.name)
			}
		})
	}
}

// TestLatestRefusesALinkWithoutAMatchingHash: a link hashes every field it
// publishes, so an edited reason that keeps the old hash is corruption even
// though the document still decodes.
func TestLatestRefusesALinkWithoutAMatchingHash(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	link := readLink(t, root, planned.ID, 2)
	link.Reason = "another reason"
	data, err := marshalLink(link)
	if err != nil {
		t.Fatalf("marshalLink() error = %v", err)
	}
	path, err := eventPath(filepath.Join(root, planned.ID.String()), 2)
	if err != nil {
		t.Fatalf("eventPath() error = %v", err)
	}
	rewrite(t, path, data)

	if _, err := Latest(root, planned.ID); !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Latest() error = %v, want corruption from a link the hash no longer covers", err)
	}
}

// TestLatestRefusesALinkThatForksTheChain: a link that recomputes its own hash
// around a forged previous hash still fails, because the chain compares the
// previous hash with what revision 1 actually hashed.
func TestLatestRefusesALinkThatForksTheChain(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	link := readLink(t, root, planned.ID, 2)
	forged := strings.Repeat("d", 64)
	if forged == link.PreviousHash {
		t.Fatal("the forge equals the chain's previous hash")
	}
	link.PreviousHash = forged
	hash, err := linkDigest(link)
	if err != nil {
		t.Fatalf("linkDigest() error = %v", err)
	}
	link.Hash = hash
	data, err := marshalLink(link)
	if err != nil {
		t.Fatalf("marshalLink() error = %v", err)
	}
	path, err := eventPath(filepath.Join(root, planned.ID.String()), 2)
	if err != nil {
		t.Fatalf("eventPath() error = %v", err)
	}
	rewrite(t, path, data)

	// The link passes its own hash check, so the refusal can only come from the
	// chain check and not from a stale hash.
	if _, _, err := readEvent(filepath.Join(root, planned.ID.String()), planned.ID, 2); err != nil {
		t.Fatalf("readEvent() error = %v after recomputing the hash, want the link accepted", err)
	}
	if _, err := Latest(root, planned.ID); !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Latest() error = %v, want corruption from a forked previous hash", err)
	}
}

// TestLatestRefusesNegativeCorrections: the domain counts correction cycles, so
// a genesis naming a negative count is a run the domain could never produce.
func TestLatestRefusesNegativeCorrections(t *testing.T) {
	root := t.TempDir()
	started, err := Start(root, fixtureRunID(t, 1), fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t))
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	path, err := snapshotPath(filepath.Join(root, started.ID.String()), 1)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	original := string(snapshotBytes(t, root, started.ID, 1))
	forged := strings.Replace(original, `"corrections":0`, `"corrections":-1`, 1)
	if forged == original {
		t.Fatal("the genesis snapshot does not carry a zero corrections field")
	}
	rewrite(t, path, []byte(forged))

	if _, err := Latest(root, started.ID); !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Latest() error = %v, want corruption from negative corrections", err)
	}
}

// TestReconstructReadsASchemaOneJournal: the previous encoding stays readable
// without migrating or rewriting its bytes. The pair is published exactly as a
// schema-1 writer would have written it.
func TestReconstructReadsASchemaOneJournal(t *testing.T) {
	root := t.TempDir()
	genesis := genesisRun(t)
	next, event, err := genesis.Apply(commandFor(t, genesis, "plan-1", run.CommandPlan))
	if err != nil {
		t.Fatalf("Apply(plan) error = %v", err)
	}
	writePairAt(t, root, SchemaV1, genesis, next, event)

	journal, err := Reconstruct(root, genesis.ID)
	if err != nil {
		t.Fatalf("Reconstruct(schema 1) error = %v", err)
	}
	if journal.Run.Revision != 2 || journal.Run.State != run.StatePlanned || len(journal.Events) != 1 {
		t.Fatalf("reconstructed run = %+v, want the planned revision", journal.Run)
	}
}

// TestReconstructReadsASchemaTwoAbortJournal: the new encoding is proven end to
// end, including the abort payload the link and snapshot share.
func TestReconstructReadsASchemaTwoAbortJournal(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	aborted, event, err := Apply(root, abortCommandFor(t, planned, "abort-1"))
	if err != nil {
		t.Fatalf("Apply(abort) error = %v", err)
	}

	journal, err := Reconstruct(root, planned.ID)
	if err != nil {
		t.Fatalf("Reconstruct(schema 2) error = %v", err)
	}
	if journal.Run.State != run.StateBlocked || journal.Run.Abort == nil || journal.Run.Abort.Stage != run.AbortGrantIssue {
		t.Fatalf("reconstructed run = %+v, want the durable abort", journal.Run)
	}
	if len(journal.Run.Attempts) != 0 {
		t.Fatalf("the abort journal holds %d attempts", len(journal.Run.Attempts))
	}
	if len(journal.Events) != 2 || journal.Events[1].Kind != run.CommandAbort || journal.Events[1].Abort == nil {
		t.Fatalf("events = %+v, want the abort event", journal.Events)
	}
	if journal.Run.Revision != aborted.Revision || journal.Events[1].Sequence != event.Sequence {
		t.Fatal("the reconstructed abort is not the record that was published")
	}
}

// TestSchemaOneRecordCarryingAnAbortIsRefused: the old encoding cannot express
// an abort, so a schema-1 document that carries one is corrupt instead of being
// read as a compatible record.
func TestSchemaOneRecordCarryingAnAbortIsRefused(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	dir, err := runDir(root, planned.ID)
	if err != nil {
		t.Fatalf("runDir() error = %v", err)
	}
	aborted, _, err := planned.Apply(abortCommandFor(t, planned, "abort-1"))
	if err != nil {
		t.Fatalf("Apply(abort) error = %v", err)
	}
	forged, err := json.Marshal(snapshotWire{Schema: SchemaV1, Run: wireRun(aborted)})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	path, err := snapshotPath(dir, aborted.Revision)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	rewrite(t, path, forged)

	if _, _, err := readSnapshot(dir, planned.ID, aborted.Revision); !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("readSnapshot() error = %v, want a schema-1 abort refusal", err)
	}
}

// writePairAt publishes one revision as a writer of the given schema would
// have: the snapshot first, then the link that hashes it.
func writePairAt(t *testing.T, root string, schema int, previous, next run.Run, event run.Event) {
	t.Helper()
	dir, err := runDir(root, previous.ID)
	if err != nil {
		t.Fatalf("runDir() error = %v", err)
	}
	previousData, err := encodeSnapshotAt(schema, previous)
	if err != nil {
		t.Fatalf("encodeSnapshotAt(previous) error = %v", err)
	}
	path, err := snapshotPath(dir, previous.Revision)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, previousData, 0o600); err != nil {
		t.Fatal(err)
	}
	nextData, err := encodeSnapshotAt(schema, next)
	if err != nil {
		t.Fatalf("encodeSnapshotAt(next) error = %v", err)
	}
	nextPath, err := snapshotPath(dir, next.Revision)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	if err := os.WriteFile(nextPath, nextData, 0o600); err != nil {
		t.Fatal(err)
	}
	linkData, err := encodeLinkAt(schema, event, digest(nextData), digest(previousData))
	if err != nil {
		t.Fatalf("encodeLinkAt() error = %v", err)
	}
	linkPath, err := eventPath(dir, event.Sequence)
	if err != nil {
		t.Fatalf("eventPath() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(linkPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(linkPath, linkData, 0o600); err != nil {
		t.Fatal(err)
	}
}

// abortCommandFor is one pre-append abort over the planned revision.
func abortCommandFor(t *testing.T, r run.Run, key string) run.Command {
	t.Helper()
	cmd := commandFor(t, r, key, run.CommandAbort)
	abort := fixtureAbort(t, r, cmd.Key)
	cmd.Abort = &abort
	return cmd
}

// fixtureAbort is the exact abort one failed dispatch records: the deterministic
// attempt identity, the lease the dispatch created and the stage it stopped at.
func fixtureAbort(t *testing.T, r run.Run, key run.IdempotencyKey) run.Abort {
	t.Helper()
	attempt, err := run.AttemptIDFor(r.ID, key)
	if err != nil {
		t.Fatalf("AttemptIDFor() error = %v", err)
	}
	lease, err := run.ParseLeaseID(abortLeaseHash)
	if err != nil {
		t.Fatalf("ParseLeaseID() error = %v", err)
	}
	return run.Abort{
		Run: r.ID, Key: key, Attempt: attempt, Stage: run.AbortGrantIssue,
		Reason: "the delegation grant could not be issued",
		Lease:  lease, Owner: "odachi/run",
		BaseCommit: r.Candidate.Base, BaseTree: r.Candidate.Tree,
		Surfaces:   []string{surface},
		CreatedAt:  "2026-11-29T10:00:00Z",
		OccurredAt: "2026-11-29T10:00:05Z",
	}
}

const abortLeaseHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
