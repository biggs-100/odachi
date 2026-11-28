package runstore

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// TestApplyWritesTheSnapshotBeforeTheLink: the pair names its revision, the
// link hashes the exact snapshot bytes and the genesis snapshot it follows.
func TestApplyWritesTheSnapshotBeforeTheLink(t *testing.T) {
	root := t.TempDir()
	plannedRun(t, root)

	id := fixtureRunID(t, 1)
	if got := records(t, recordDir(t, root, id, snapshotDir)); !slices.Equal(got, []string{"00000001.json", "00000002.json"}) {
		t.Fatalf("snapshots = %v", got)
	}
	if got := records(t, recordDir(t, root, id, eventDir)); !slices.Equal(got, []string{"00000002.json"}) {
		t.Fatalf("events = %v", got)
	}
	link := readLink(t, root, id, 2)
	if link.Schema != Schema || link.Sequence != 2 || link.Expected != 1 {
		t.Fatalf("link = %+v, want schema 1 sequence 2 expected 1", link)
	}
	if link.Key != "plan-1" || link.Kind != string(run.CommandPlan) || link.State != run.StatePlanned.String() {
		t.Fatalf("link = %+v, want the plan command and planned state", link)
	}
	if want := digest(snapshotBytes(t, root, id, 2)); link.SnapshotHash != want {
		t.Fatalf("snapshot_hash = %q, want %q", link.SnapshotHash, want)
	}
	if want := digest(snapshotBytes(t, root, id, 1)); link.PreviousHash != want {
		t.Fatalf("previous_hash = %q, want the genesis snapshot hash %q", link.PreviousHash, want)
	}
	if hash, err := linkDigest(link); err != nil || link.Hash != hash {
		t.Fatalf("link hash = %q (err %v), want %q", link.Hash, err, hash)
	}
}

// TestApplyReplayedKeyReturnsTheRecordedPair: a second dispatch with one key
// returns the first attempt and appends nothing.
func TestApplyReplayedKeyReturnsTheRecordedPair(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	cmd := dispatchCommand(t, planned, "dispatch-1")

	first, firstEvent, err := Apply(root, cmd)
	if err != nil {
		t.Fatalf("first Apply() error = %v", err)
	}
	before := records(t, recordDir(t, root, planned.ID, eventDir))

	second, secondEvent, err := Apply(root, cmd)
	if err != nil {
		t.Fatalf("second Apply() error = %v", err)
	}
	sameRun(t, second, first)
	if !reflect.DeepEqual(secondEvent, firstEvent) {
		t.Fatalf("replay event = %+v, want %+v", secondEvent, firstEvent)
	}
	if after := records(t, recordDir(t, root, planned.ID, eventDir)); !slices.Equal(after, before) {
		t.Fatalf("events after replay = %v, want %v", after, before)
	}
	if len(second.Attempts) != 1 {
		t.Fatalf("attempts = %d, want the one recorded dispatch", len(second.Attempts))
	}
}

// TestApplyRefusesAStaleRevision: a second command from an old revision is a
// revision conflict, not a second branch of the log.
func TestApplyRefusesAStaleRevision(t *testing.T) {
	root := t.TempDir()
	plannedRun(t, root)
	_, _, err := Apply(root, commandFor(t, genesisRun(t), "plan-2", run.CommandPlan))
	if !errors.Is(err, run.ErrRevisionConflict) {
		t.Fatalf("Apply(stale plan) error = %v, want a revision conflict", err)
	}
}

// TestApplyRefusesACommandAfterATerminalRevision: terminal dominance survives
// the store; nothing reopens a blocked run.
func TestApplyRefusesACommandAfterATerminalRevision(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	block := blockCommand(t, planned)
	blocked, _, err := Apply(root, block)
	if err != nil {
		t.Fatalf("Apply(block) error = %v", err)
	}
	if blocked.State != run.StateBlocked || blocked.BlockReason != block.Reason {
		t.Fatalf("blocked run = %s %q", blocked.State, blocked.BlockReason)
	}
	if _, _, err := Apply(root, commandFor(t, blocked, "cancel-1", run.CommandCancel)); !errors.Is(err, run.ErrTerminal) {
		t.Fatalf("Apply(cancel) error = %v, want a terminal refusal", err)
	}
	latest, err := Latest(root, planned.ID)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	if latest.Revision != blocked.Revision {
		t.Fatalf("Latest() = revision %d, want %d", latest.Revision, blocked.Revision)
	}
}

// TestApplyCompletesALinkLeftByACrashedWriter: a snapshot published before its
// link is completed by the retry, and the retry appends no second snapshot.
func TestApplyCompletesALinkLeftByACrashedWriter(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	cmd := blockCommand(t, planned)
	next := snapshotOnly(t, root, planned, cmd)
	if got := records(t, recordDir(t, root, planned.ID, eventDir)); len(got) != 1 {
		t.Fatalf("events before retry = %v, want only the plan link", got)
	}

	completed, event, err := Apply(root, cmd)
	if err != nil {
		t.Fatalf("Apply() after a lost link error = %v", err)
	}
	if completed.Revision != next.Revision || event.Sequence != next.Revision {
		t.Fatalf("Apply() = revision %d event %d, want %d", completed.Revision, event.Sequence, next.Revision)
	}
	if got := records(t, recordDir(t, root, planned.ID, eventDir)); !slices.Equal(got, []string{"00000002.json", "00000003.json"}) {
		t.Fatalf("events after retry = %v", got)
	}
}
