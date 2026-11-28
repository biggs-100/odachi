package runstore

import (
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
	data := strings.Replace(string(snapshotBytes(t, root, planned.ID, 1)), `"schema":1`, `"schema":2`, 1)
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
		{"unknown field", strings.Replace(original, `"schema":1`, `"schema":1,"extra":true`, 1)},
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
