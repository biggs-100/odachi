package runview

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/domain/run"
)

func TestEventsProjectEveryRevisionAfterGenesisInOrder(t *testing.T) {
	attemptID := fixtureAttemptID(40)
	eventRouting := delegatedRouting(run.RoleWorker)
	journal := runstore.Journal{
		Events: []run.Event{
			{
				RunID:           fixtureRunID(),
				Sequence:        2,
				Expected:        1,
				Key:             "plan-1",
				Kind:            run.CommandPlan,
				State:           run.StatePlanned,
				Candidate:       run.Candidate{Base: baseHash, Tree: treeHash},
				CandidateOrigin: run.CandidateAuthority,
			},
			{
				RunID:           fixtureRunID(),
				Sequence:        3,
				Expected:        2,
				Key:             "reclassify-2",
				Kind:            run.CommandReclassify,
				State:           run.StatePlanned,
				Candidate:       run.Candidate{Base: baseHash, Tree: treeHash},
				CandidateOrigin: run.CandidateAuthority,
				Routing:         &eventRouting,
			},
			{
				RunID:           fixtureRunID(),
				Sequence:        4,
				Expected:        3,
				Key:             "dispatch-3",
				Kind:            run.CommandDispatch,
				State:           run.StateRunning,
				Candidate:       run.Candidate{Base: baseHash, Tree: treeHash},
				CandidateOrigin: run.CandidateAuthority,
				Attempt:         &attemptID,
			},
			{
				RunID:           fixtureRunID(),
				Sequence:        5,
				Expected:        4,
				Key:             "block-4",
				Kind:            run.CommandBlock,
				State:           run.StateBlocked,
				Candidate:       run.Candidate{Base: baseHash, Tree: treeHash},
				CandidateOrigin: run.CandidateAuthority,
				Reason:          run.CorrectionExhaustedReason,
			},
		},
	}

	view := Events(journal)

	if view.Count != 4 || len(view.Events) != 4 {
		t.Fatalf("count: got %d/%d, want 4", view.Count, len(view.Events))
	}
	wantSequences := []uint64{2, 3, 4, 5}
	wantExpected := []uint64{1, 2, 3, 4}
	wantKind := []string{"plan", "reclassify", "dispatch", "block"}
	for i, event := range view.Events {
		if event.Sequence != wantSequences[i] || event.Expected != wantExpected[i] {
			t.Fatalf("event %d revisions: got %d/%d", i, event.Sequence, event.Expected)
		}
		if event.Kind != wantKind[i] {
			t.Fatalf("event %d kind: got %q, want %q", i, event.Kind, wantKind[i])
		}
		if event.Candidate.Base != baseHash || event.Candidate.Tree != treeHash {
			t.Fatalf("event %d candidate: got %+v", i, event.Candidate)
		}
		if event.CandidateOrigin != "authority" {
			t.Fatalf("event %d origin: got %q", i, event.CandidateOrigin)
		}
	}
	if view.Events[0].Attempt != "" || view.Events[0].Reason != "" || view.Events[0].Routing != nil {
		t.Fatalf("plan event carries optional facts: got %+v", view.Events[0])
	}
	if view.Events[1].Routing == nil || view.Events[1].Routing.Route.Kind != "delegated" {
		t.Fatalf("reclassify event routing: got %+v", view.Events[1].Routing)
	}
	if view.Events[2].Attempt != attemptID.String() {
		t.Fatalf("dispatch event attempt: got %q", view.Events[2].Attempt)
	}
	if view.Events[3].Reason != run.CorrectionExhaustedReason {
		t.Fatalf("block event reason: got %q", view.Events[3].Reason)
	}

	empty := Events(runstore.Journal{})
	if empty.Count != 0 || len(empty.Events) != 0 {
		t.Fatalf("genesis-only journal: got %+v", empty)
	}
	if empty.Events == nil {
		t.Fatal("an empty event list must marshal as [] rather than null")
	}
}

func TestFailureMapsRefusalsToStableTokensAndExits(t *testing.T) {
	id := fixtureRunID()
	recovery := runstore.RecoveryCommand(id)

	cases := []struct {
		name     string
		err      error
		revision uint64
		cause    string
		exit     int
	}{
		{
			name: "missing run exits 1 without a revision",
			err: &runstore.Refusal{
				RunID:    id,
				Cause:    fmt.Errorf("%w: no snapshot directory", runstore.ErrSnapshotMissing),
				Recovery: recovery,
			},
			cause: "snapshot_missing",
			exit:  1,
		},
		{
			name: "corrupt snapshot at a proven revision",
			err: &runstore.Refusal{
				RunID:    id,
				Revision: 3,
				Cause:    fmt.Errorf("%w: hash mismatch", runstore.ErrSnapshotCorrupt),
				Recovery: recovery,
			},
			revision: 3,
			cause:    "snapshot_corrupt",
			exit:     2,
		},
		{
			name: "missing event link",
			err: &runstore.Refusal{
				RunID:    id,
				Revision: 4,
				Cause:    fmt.Errorf("%w: revision 4 has no link", runstore.ErrEventGap),
				Recovery: recovery,
			},
			revision: 4,
			cause:    "event_gap",
			exit:     2,
		},
		{
			name: "partial tail",
			// readPair wraps a missing tail link with both sentinels, so this
			// case pins Failure's precedence: partial_tail must win over
			// event_gap when the refusal carries the real store shape.
			err: &runstore.Refusal{
				RunID:    id,
				Revision: 5,
				Cause:    fmt.Errorf("%w: %w: revision 5 has no link", runstore.ErrPartialTail, runstore.ErrEventGap),
				Recovery: recovery,
			},
			revision: 5,
			cause:    "partial_tail",
			exit:     2,
		},
		{
			name: "foreign entry",
			err: &runstore.Refusal{
				RunID:    id,
				Revision: 2,
				Cause:    fmt.Errorf("%w: names another run", runstore.ErrForeignEntry),
				Recovery: recovery,
			},
			revision: 2,
			cause:    "foreign_entry",
			exit:     2,
		},
		{
			name: "unknown schema",
			err: &runstore.Refusal{
				RunID:    id,
				Revision: 2,
				Cause:    fmt.Errorf("%w: 9", runstore.ErrSchemaUnknown),
				Recovery: recovery,
			},
			revision: 2,
			cause:    "schema_unknown",
			exit:     2,
		},
		{
			name:  "unknown error stays a refusal",
			err:   errors.New("the disk vanished"),
			cause: "unknown",
			exit:  2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := Failure(id, tc.err)

			if view.RunID != id.String() {
				t.Fatalf("run id: got %q, want %q", view.RunID, id.String())
			}
			if view.Cause != tc.cause {
				t.Fatalf("cause: got %q, want %q", view.Cause, tc.cause)
			}
			if view.Exit != tc.exit {
				t.Fatalf("exit: got %d, want %d", view.Exit, tc.exit)
			}
			if view.Revision != tc.revision {
				t.Fatalf("revision: got %d, want %d", view.Revision, tc.revision)
			}
			if view.Recovery != recovery {
				t.Fatalf("recovery: got %q, want %q", view.Recovery, recovery)
			}
			if view.Detail == "" {
				t.Fatal("detail must preserve the error text")
			}

			data, err := json.Marshal(view)
			if err != nil {
				t.Fatalf("marshal failure view: %v", err)
			}
			if tc.revision == 0 && strings.Contains(string(data), `"revision"`) {
				t.Fatalf("journal-level refusal shows an unproven revision: %s", data)
			}
			if tc.revision != 0 && !strings.Contains(string(data), `"revision":`) {
				t.Fatalf("proven revision is missing: %s", data)
			}
		})
	}
}

// TestEventsExposeTheAbortPayload: the event log carries the abort exactly as
// the journal recorded it, without a fabricated attempt id.
func TestEventsExposeTheAbortPayload(t *testing.T) {
	journal := abortedJournal(t)
	view := Events(journal)

	if view.Count != 2 {
		t.Fatalf("count = %d, want two events", view.Count)
	}
	last := view.Events[1]
	if last.Kind != string(run.CommandAbort) || last.Abort == nil {
		t.Fatalf("last event = %+v, want the abort", last)
	}
	if last.Attempt != "" {
		t.Fatalf("abort event names an attempt %q", last.Attempt)
	}
	if last.Abort.Attempt != journal.Run.Abort.Attempt.String() || last.Abort.Stage != string(run.AbortGrantIssue) {
		t.Fatalf("event abort = %+v, want the recorded abort", last.Abort)
	}
	if last.Reason != journal.Run.Abort.Reason {
		t.Fatalf("event reason = %q, want the abort reason", last.Reason)
	}
}
