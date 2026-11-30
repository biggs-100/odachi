package runstore

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// TestStartPublishesOnlyTheAuthorizedGenesis: revision 1 is the authorized
// snapshot, it carries no key and no event, and no staging name survives.
func TestStartPublishesOnlyTheAuthorizedGenesis(t *testing.T) {
	root := t.TempDir()
	id := fixtureRunID(t, 1)
	stored, err := Start(root, id, fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t))
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if stored.Revision != 1 || stored.State != run.StateAuthorized {
		t.Fatalf("Start() = revision %d state %s, want revision 1 authorized", stored.Revision, stored.State)
	}
	if got := records(t, recordDir(t, root, id, snapshotDir)); !slices.Equal(got, []string{"00000001.json"}) {
		t.Fatalf("snapshots = %v, want the genesis only", got)
	}
	if got := records(t, recordDir(t, root, id, eventDir)); len(got) != 0 {
		t.Fatalf("events = %v, want none", got)
	}
	latest, err := Latest(root, id)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	sameRun(t, latest, stored)
}

// TestStartIsIdempotentForTheSameAuthorization: a retried start returns the
// stored run and writes nothing new.
func TestStartIsIdempotentForTheSameAuthorization(t *testing.T) {
	root := t.TempDir()
	id := fixtureRunID(t, 1)
	first, err := Start(root, id, fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t))
	if err != nil {
		t.Fatalf("first Start() error = %v", err)
	}
	second, err := Start(root, id, fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t))
	if err != nil {
		t.Fatalf("second Start() error = %v", err)
	}
	sameRun(t, second, first)
	if got := records(t, recordDir(t, root, id, snapshotDir)); len(got) != 1 {
		t.Fatalf("snapshots = %v, want exactly one", got)
	}
}

// TestStartRefusesADifferentAuthorizationUnderTheSameIdentity: one run id is
// one authorization; different bytes are a foreign run, never an update.
func TestStartRefusesADifferentAuthorizationUnderTheSameIdentity(t *testing.T) {
	root := t.TempDir()
	id := fixtureRunID(t, 1)
	if _, err := Start(root, id, fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t)); err != nil {
		t.Fatalf("first Start() error = %v", err)
	}
	other := fixtureAuthority(t)
	other.Policy = run.Revision(4)
	if _, err := Start(root, id, fixtureStepID(t, 2), other, writerRouting(t)); !errors.Is(err, run.ErrForeignRun) {
		t.Fatalf("second Start() error = %v, want a foreign-run refusal", err)
	}
}

// TestStartRefusesAGenesisRewrittenWithOtherBytes: the idempotent retry
// compares the exact published bytes, so a genesis whose valid JSON was
// reformatted is a foreign run, never normalized back into the caller's value.
func TestStartRefusesAGenesisRewrittenWithOtherBytes(t *testing.T) {
	root := t.TempDir()
	id := fixtureRunID(t, 1)
	if _, err := Start(root, id, fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t)); err != nil {
		t.Fatalf("first Start() error = %v", err)
	}
	path, err := snapshotPath(filepath.Join(root, id.String()), 1)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	rewrite(t, path, reformatted(t, snapshotBytes(t, root, id, 1)))

	if _, err := Start(root, id, fixtureStepID(t, 2), fixtureAuthority(t), writerRouting(t)); !errors.Is(err, run.ErrForeignRun) {
		t.Fatalf("second Start() error = %v, want a foreign-run refusal for rewritten genesis bytes", err)
	}
}
