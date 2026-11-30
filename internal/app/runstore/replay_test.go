package runstore

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/run"
)

// TestCommandFromRecoversThePayloadOfEachCommandKind pins the recovery rule T7
// needs: an attempt body for dispatch and settle, the resulting candidate for
// correct and finish-inline, the event routing for reclassify, the event reason
// for block, and nothing for the kinds the event alone fully names.
func TestCommandFromRecoversThePayloadOfEachCommandKind(t *testing.T) {
	genesis := genesisRun(t)
	pending := pendingWorker(t, genesis)
	settled := settledWorker(t, pending)
	corrected := run.Candidate{Base: baseHash, Tree: outputHash}

	cases := []struct {
		name  string
		event func() run.Event
		run   func() run.Run
		check func(*testing.T, run.Command)
	}{
		{
			name:  "plan carries no payload",
			event: func() run.Event { return eventOf(genesis, run.CommandPlan, "plan-1") },
			run:   func() run.Run { return genesis },
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				emptyPayload(t, cmd.Kind, cmd.Attempt, cmd.Candidate, cmd.Routing, cmd.Reason)
			},
		},
		{
			name: "dispatch carries the pending attempt body",
			event: func() run.Event {
				event := eventOf(genesis, run.CommandDispatch, "dispatch-1")
				event.Attempt = &pending.ID
				return event
			},
			run: func() run.Run {
				stored := genesis
				stored.Attempts = []run.Attempt{pending}
				return stored
			},
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				if cmd.Attempt == nil {
					t.Fatal("dispatch command carries no attempt")
				}
				sameAttempt(t, *cmd.Attempt, pending)
			},
		},
		{
			name: "settle carries the settled attempt body",
			event: func() run.Event {
				event := eventOf(genesis, run.CommandSettle, "settle-1")
				event.Attempt = &settled.ID
				return event
			},
			run: func() run.Run {
				stored := genesis
				stored.Attempts = []run.Attempt{settled}
				return stored
			},
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				if cmd.Attempt == nil {
					t.Fatal("settle command carries no attempt")
				}
				sameAttempt(t, *cmd.Attempt, settled)
			},
		},
		{
			name:  "correct carries the resulting candidate",
			event: func() run.Event { return eventOf(genesis, run.CommandCorrect, "correct-1") },
			run: func() run.Run {
				stored := genesis
				stored.Candidate = corrected
				return stored
			},
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				if cmd.Candidate == nil || *cmd.Candidate != corrected {
					t.Fatalf("correct command candidate = %v, want %v", cmd.Candidate, corrected)
				}
			},
		},
		{
			name:  "finish-inline carries the resulting candidate",
			event: func() run.Event { return eventOf(genesis, run.CommandFinishInline, "finish-1") },
			run: func() run.Run {
				stored := genesis
				stored.Candidate = corrected
				return stored
			},
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				if cmd.Candidate == nil || *cmd.Candidate != corrected {
					t.Fatalf("finish-inline command candidate = %v, want %v", cmd.Candidate, corrected)
				}
			},
		},
		{
			name: "reclassify carries the event routing",
			event: func() run.Event {
				routing := writerRouting(t)
				event := eventOf(genesis, run.CommandReclassify, "reclassify-1")
				event.Routing = &routing
				return event
			},
			run: func() run.Run { return genesis },
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				if cmd.Routing == nil || cmd.Routing.Route.Kind != run.RouteDelegated || cmd.Routing.Phase != run.PhaseImplement {
					t.Fatalf("reclassify command routing = %+v, want the recorded routing", cmd.Routing)
				}
			},
		},
		{
			name: "block carries the event reason",
			event: func() run.Event {
				event := eventOf(genesis, run.CommandBlock, "block-1")
				event.Reason = "a human must choose the next attempt"
				return event
			},
			run: func() run.Run { return genesis },
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				if cmd.Reason != "a human must choose the next attempt" {
					t.Fatalf("block command reason = %q, want the recorded reason", cmd.Reason)
				}
			},
		},
		{
			name:  "pass-verification carries no payload",
			event: func() run.Event { return eventOf(genesis, run.CommandPassVerification, "verify-1") },
			run:   func() run.Run { return genesis },
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				emptyPayload(t, cmd.Kind, cmd.Attempt, cmd.Candidate, cmd.Routing, cmd.Reason)
			},
		},
		{
			name:  "cancel carries no payload",
			event: func() run.Event { return eventOf(genesis, run.CommandCancel, "cancel-1") },
			run:   func() run.Run { return genesis },
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				emptyPayload(t, cmd.Kind, cmd.Attempt, cmd.Candidate, cmd.Routing, cmd.Reason)
			},
		},
		{
			name:  "invalidate carries no payload",
			event: func() run.Event { return eventOf(genesis, run.CommandInvalidate, "invalidate-1") },
			run:   func() run.Run { return genesis },
			check: func(t *testing.T, cmd run.Command) {
				t.Helper()
				emptyPayload(t, cmd.Kind, cmd.Attempt, cmd.Candidate, cmd.Routing, cmd.Reason)
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			event := testCase.event()
			cmd, err := commandFrom(event, testCase.run())
			if err != nil {
				t.Fatalf("commandFrom() error = %v", err)
			}
			if cmd.RunID != event.RunID || cmd.Expected != event.Expected || cmd.Key != event.Key || cmd.Kind != event.Kind {
				t.Fatalf("command = run %v expected %d key %q kind %s, want the event's own fields", cmd.RunID, cmd.Expected, cmd.Key, cmd.Kind)
			}
			testCase.check(t, cmd)
		})
	}
}

// TestCommandFromRefusesAMissingPayload: the payload is evidence, so a dispatch
// or settle without its attempt, a reclassify without routing, or a block
// without a reason is refused instead of replayed as zero values.
func TestCommandFromRefusesAMissingPayload(t *testing.T) {
	genesis := genesisRun(t)
	unknown := fixtureAttemptID(t, 99)

	cases := []struct {
		name  string
		event run.Event
	}{
		{
			name:  "dispatch without an attempt",
			event: eventOf(genesis, run.CommandDispatch, "dispatch-1"),
		},
		{
			name: "dispatch naming an attempt the snapshot does not hold",
			event: func() run.Event {
				event := eventOf(genesis, run.CommandDispatch, "dispatch-1")
				event.Attempt = &unknown
				return event
			}(),
		},
		{
			name:  "reclassify without routing",
			event: eventOf(genesis, run.CommandReclassify, "reclassify-1"),
		},
		{
			name:  "block without a reason",
			event: eventOf(genesis, run.CommandBlock, "block-1"),
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := commandFrom(testCase.event, genesis); err == nil {
				t.Fatal("commandFrom() error = nil, want a missing-payload refusal")
			}
		})
	}
}

// TestReconstructRefusesADomainUnreachableForgedTail: a pair whose snapshot
// hashes, whose link cross-checks and whose chain follows the previous hash can
// still name a state no command reaches from the revision before it. Latest
// proves one pair and accepts it; Reconstruct must replay the domain and refuse
// revision 4, because a plan cannot follow a running dispatch.
func TestReconstructRefusesADomainUnreachableForgedTail(t *testing.T) {
	root := t.TempDir()
	want := fullChain(t, root)
	forgeUnreachableTail(t, root, want.ID)

	// The forgery is internally consistent: the T6 checks alone cannot see it.
	if _, err := Latest(root, want.ID); err != nil {
		t.Fatalf("Latest() error = %v, want the forged pair to be structurally consistent", err)
	}

	_, err := Reconstruct(root, want.ID)
	if !errors.Is(err, ErrSnapshotCorrupt) {
		t.Fatalf("Reconstruct() error = %v, want corruption from a domain-unreachable tail", err)
	}
	if !errors.Is(err, run.ErrIllegalTransition) {
		t.Fatalf("Reconstruct() error = %v, want the illegal transition to stay reachable", err)
	}
	if refusal, _ := errors.AsType[*Refusal](err); refusal == nil || refusal.Revision != 4 {
		t.Fatalf("refusal = %+v, want revision 4", refusal)
	}
}

// TestReconstructReplaysABlockedChain: a chain that ends in a block carries its
// reason in the link and in the snapshot, and replay recovers the block command
// from exactly those bytes.
func TestReconstructReplaysABlockedChain(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	running, _, err := Apply(root, dispatchCommand(t, planned, "dispatch-1"))
	if err != nil {
		t.Fatalf("Apply(dispatch) error = %v", err)
	}
	blocked, _, err := Apply(root, blockCommand(t, running))
	if err != nil {
		t.Fatalf("Apply(block) error = %v", err)
	}

	journal, err := Reconstruct(root, blocked.ID)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	if journal.Run.State != run.StateBlocked || journal.Run.BlockReason != "a human must choose the next attempt" {
		t.Fatalf("journal = state %s reason %q, want the blocked tail", journal.Run.State, journal.Run.BlockReason)
	}
	sameRun(t, journal.Run, blocked)
}

// eventOf builds the event one revision would carry, without validating it:
// commandFrom reads the recorded fields, and Apply is what judges them.
func eventOf(previous run.Run, kind run.CommandKind, key string) run.Event {
	return run.Event{
		RunID:           previous.ID,
		Sequence:        previous.Revision + 1,
		Expected:        previous.Revision,
		Key:             run.IdempotencyKey(key),
		Kind:            kind,
		State:           run.StatePlanned,
		Candidate:       previous.Candidate,
		CandidateOrigin: previous.CandidateOrigin,
	}
}

// emptyPayload asserts a kind carries no payload beyond the event itself.
func emptyPayload(t *testing.T, kind run.CommandKind, attempt *run.Attempt, candidate *run.Candidate, routing *run.Routing, reason string) {
	t.Helper()
	if attempt != nil || candidate != nil || routing != nil || reason != "" {
		t.Fatalf("%s command carries a payload", kind)
	}
}

// abortCommandFromEvent is the abort payload the event names, recovered from the
// revision it produced: the snapshot is the only durable copy of the body.
func abortCommandFromEvent(t *testing.T, event run.Event, stored run.Run) run.Command {
	t.Helper()
	if event.Abort == nil || stored.Abort == nil {
		t.Fatal("the abort event or snapshot carries no abort")
	}
	cmd, err := commandFrom(event, stored)
	if err != nil {
		t.Fatalf("commandFrom(abort) error = %v", err)
	}
	if cmd.Abort == nil || cmd.Abort.Attempt != stored.Abort.Attempt || cmd.Kind != run.CommandAbort {
		t.Fatalf("recovered command = %+v, want the stored abort", cmd)
	}
	return cmd
}

// sameAttempt compares the durable body of two attempts, including the mission
// slices a command must carry unchanged.
func sameAttempt(t *testing.T, got, want run.Attempt) {
	t.Helper()
	if got.ID != want.ID ||
		got.Role != want.Role ||
		got.Outcome != want.Outcome ||
		got.Runtime != want.Runtime ||
		got.PlannedModel != want.PlannedModel ||
		got.ObservedModel != want.ObservedModel ||
		got.Grant != want.Grant ||
		got.Session != want.Session ||
		got.Candidate != want.Candidate ||
		got.OutputTree != want.OutputTree ||
		got.StartedAt != want.StartedAt ||
		got.FinishedAt != want.FinishedAt ||
		!slices.Equal(got.Mission.Surfaces, want.Mission.Surfaces) ||
		!slices.Equal(got.Mission.Commands, want.Mission.Commands) ||
		!slices.Equal(got.Mission.Skills, want.Mission.Skills) ||
		got.Mission.ReturnBound != want.Mission.ReturnBound {
		t.Fatalf("attempt = %+v, want %+v", got, want)
	}
}

// forgeUnreachableTail rewrites revision 4 as a valid run value the previous
// revision cannot reach through the recorded kind: a plan event over a running
// dispatch. The snapshot is re-encoded, the link is re-hashed over the new
// bytes, and the previous hash is left untouched, so only domain replay can
// refuse it.
func forgeUnreachableTail(t *testing.T, root string, id run.RunID) {
	t.Helper()
	revision := run.Revision(4)
	dir := filepath.Join(root, id.String())

	stored, _, err := readSnapshot(dir, id, revision)
	if err != nil {
		t.Fatalf("readSnapshot(%d) error = %v", revision, err)
	}
	stored.State = run.StatePlanned
	snapshot, err := encodeSnapshot(stored)
	if err != nil {
		t.Fatalf("encodeSnapshot(forged) error = %v", err)
	}

	link := readLink(t, root, id, revision)
	link.Kind = string(run.CommandPlan)
	link.State = run.StatePlanned.String()
	link.Attempt = ""
	link.SnapshotHash = digest(snapshot)
	link.Hash = ""
	hash, err := linkDigest(link)
	if err != nil {
		t.Fatalf("linkDigest() error = %v", err)
	}
	link.Hash = hash
	linkData, err := marshalLink(link)
	if err != nil {
		t.Fatalf("marshalLink() error = %v", err)
	}

	snapshotFile, err := snapshotPath(dir, revision)
	if err != nil {
		t.Fatalf("snapshotPath() error = %v", err)
	}
	rewrite(t, snapshotFile, snapshot)
	eventFile, err := eventPath(dir, revision)
	if err != nil {
		t.Fatalf("eventPath() error = %v", err)
	}
	rewrite(t, eventFile, linkData)
}

// TestReplayAbortIsByteStableAndIdempotent: the abort is a domain transition the
// journal proves, and replaying its key writes nothing and returns the same
// bytes and the same evidence.
func TestReplayAbortIsByteStableAndIdempotent(t *testing.T) {
	root := t.TempDir()
	planned := plannedRun(t, root)
	cmd := abortCommandFor(t, planned, "abort-1")
	blocked, _, err := Apply(root, cmd)
	if err != nil {
		t.Fatalf("Apply(abort) error = %v", err)
	}
	before := snapshotBytes(t, root, planned.ID, blocked.Revision)

	replayed, event, err := Apply(root, cmd)
	if err != nil {
		t.Fatalf("Apply(abort replay) error = %v", err)
	}
	if replayed.Revision != blocked.Revision || replayed.State != run.StateBlocked || replayed.Abort == nil {
		t.Fatalf("replayed run = %+v, want the recorded abort", replayed)
	}
	if event.Kind != run.CommandAbort || event.Abort == nil || event.Abort.Attempt != blocked.Abort.Attempt {
		t.Fatalf("replayed event = %+v, want the recorded abort event", event)
	}
	after := snapshotBytes(t, root, planned.ID, blocked.Revision)
	if !slices.Equal(before, after) {
		t.Fatal("replaying the abort key rewrote the recorded snapshot")
	}

	journal, err := Reconstruct(root, planned.ID)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	if len(journal.Events) != 2 || journal.Events[1].Abort == nil {
		t.Fatalf("journal events = %+v, want the abort event", journal.Events)
	}
	recovered := abortCommandFromEvent(t, journal.Events[1], journal.Run)
	if recovered.Abort.Stage != run.AbortGrantIssue {
		t.Fatalf("recovered abort stage = %s", recovered.Abort.Stage)
	}
}
