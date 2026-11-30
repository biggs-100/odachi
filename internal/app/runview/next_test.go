package runview

import (
	"fmt"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/domain/run"
)

func TestNextPrefersStatusWhileAnAttemptIsUnresolved(t *testing.T) {
	id := fixtureRunID()

	pending := baseRun(t)
	pending.State = run.StatePlanned
	pending.Attempts = []run.Attempt{pendingAttempt(run.RoleExplorer, "ses_explorer")}

	view := Next(runstore.Journal{Run: pending})

	if view.Action != "status" {
		t.Fatalf("action: got %q, want status", view.Action)
	}
	if view.Command != "odachi run status --run "+id.String() {
		t.Fatalf("command: got %q", view.Command)
	}
	if view.Exit != 2 {
		t.Fatalf("exit: got %d, want 2", view.Exit)
	}
	if !strings.Contains(view.Description, "ambiguous") || !strings.Contains(view.Description, "inspected before settle") {
		t.Fatalf("description: got %q", view.Description)
	}
	if view.State != "planned" || view.ExpectedRevision != 1 {
		t.Fatalf("state/expected: got %q/%d", view.State, view.ExpectedRevision)
	}
}

func TestNextSendsAPendingDecisionInlinePlanToStatus(t *testing.T) {
	id := fixtureRunID()

	record := baseRun(t)
	record.State = run.StatePlanned
	record.Routing.Phase = run.PhaseClassify
	record.Routing.PendingDecision = true

	view := Next(runstore.Journal{Run: record})

	if view.Action != "status" {
		t.Fatalf("action: got %q, want status", view.Action)
	}
	if view.Command != "odachi run status --run "+id.String() {
		t.Fatalf("command: got %q", view.Command)
	}
	if view.Exit != 2 {
		t.Fatalf("exit: got %d, want 2", view.Exit)
	}
	if !strings.Contains(view.Description, "pending human decision") {
		t.Fatalf("description: got %q, want it to name the pending human decision", view.Description)
	}
}

func TestNextSendsAPendingDecisionWorkerPlanToStatus(t *testing.T) {
	id := fixtureRunID()

	record := baseRun(t)
	record.State = run.StatePlanned
	record.Routing = delegatedRouting(run.RoleWorker)
	record.Routing.Phase = run.PhaseClassify
	record.Routing.PendingDecision = true

	view := Next(runstore.Journal{Run: record})

	if view.Action != "status" {
		t.Fatalf("action: got %q, want status", view.Action)
	}
	if view.Command != "odachi run status --run "+id.String() {
		t.Fatalf("command: got %q", view.Command)
	}
	if view.Exit != 2 {
		t.Fatalf("exit: got %d, want 2", view.Exit)
	}
	if !strings.Contains(view.Description, "pending human decision") {
		t.Fatalf("description: got %q, want it to name the pending human decision", view.Description)
	}
}

func TestNextStillDispatchesReadOnlyRolesWhileADecisionIsPending(t *testing.T) {
	id := fixtureRunID()
	revision := run.Revision(7)
	command := fmt.Sprintf("odachi run dispatch --run %s --expected 7 --key dispatch-7", id.String())

	for _, role := range []run.Role{run.RoleExplorer, run.RoleReviewer, run.RoleVerifier} {
		t.Run(string(role), func(t *testing.T) {
			record := baseRun(t)
			record.Revision = revision
			record.State = run.StatePlanned
			record.Routing = delegatedRouting(role)
			record.Routing.Phase = run.PhaseClassify
			record.Routing.PendingDecision = true

			view := Next(runstore.Journal{Run: record})

			if view.Action != "dispatch" {
				t.Fatalf("action: got %q, want dispatch", view.Action)
			}
			if view.Command != command+" --role "+string(role) {
				t.Fatalf("command: got %q", view.Command)
			}
			if view.Exit != 0 {
				t.Fatalf("exit: got %d, want 0", view.Exit)
			}
			if view.Mission != string(role) {
				t.Fatalf("mission: got %q, want %q", view.Mission, role)
			}
		})
	}
}

func TestNextNamesOneExactActionPerState(t *testing.T) {
	id := fixtureRunID()
	revision := run.Revision(7)
	mutating := func(verb string) string {
		return fmt.Sprintf("odachi run %s --run %s --expected 7 --key %s-7", verb, id.String(), verb)
	}

	cases := []struct {
		name        string
		prepare     func(*run.Run)
		wantAction  string
		wantCommand string
		wantExit    int
		wantMission string
		wantDesc    string
	}{
		{
			name:        "authorized records the plan",
			prepare:     func(*run.Run) {},
			wantAction:  "plan",
			wantCommand: mutating("plan"),
			wantDesc:    "record the plan before dispatching",
		},
		{
			name:        "planned inline finishes inline",
			prepare:     func(r *run.Run) { r.State = run.StatePlanned },
			wantAction:  "finish-inline",
			wantCommand: mutating("finish-inline"),
			wantDesc:    "finish the inline work",
		},
		{
			name: "planned delegated dispatches the mission role",
			prepare: func(r *run.Run) {
				r.State = run.StatePlanned
				r.Routing = delegatedRouting(run.RoleWorker)
			},
			wantAction:  "dispatch",
			wantCommand: mutating("dispatch") + " --role worker",
			wantMission: "worker",
			wantDesc:    "dispatch the delegated worker",
		},
		{
			name: "running without a pending attempt still inspects",
			prepare: func(r *run.Run) {
				r.State = run.StateRunning
			},
			wantAction:  "status",
			wantCommand: "odachi run status --run " + id.String(),
			wantExit:    2,
			wantDesc:    "an attempt is pending or the run is running; the outcome is ambiguous and must be inspected before settle",
		},
		{
			name: "verifying passes local verification",
			prepare: func(r *run.Run) {
				r.State = run.StateVerifying
			},
			wantAction:  "pass-verification",
			wantCommand: mutating("pass-verification"),
			wantDesc:    "local verification passes to review",
		},
		{
			name: "reviewing with a pending reviewer inspects",
			prepare: func(r *run.Run) {
				r.State = run.StateReviewing
				r.Attempts = []run.Attempt{pendingAttempt(run.RoleReviewer, "ses_reviewer")}
			},
			wantAction:  "status",
			wantCommand: "odachi run status --run " + id.String(),
			wantExit:    2,
			wantDesc:    "an attempt is pending or the run is running; the outcome is ambiguous and must be inspected before settle",
		},
		{
			name: "reviewing without a pending attempt dispatches the reviewer",
			prepare: func(r *run.Run) {
				r.State = run.StateReviewing
			},
			wantAction:  "dispatch",
			wantCommand: mutating("dispatch") + " --role reviewer",
			wantMission: "reviewer",
			wantDesc:    "dispatch the reviewer",
		},
		{
			name: "correction required opens the one correction",
			prepare: func(r *run.Run) {
				r.State = run.StateCorrectionRequired
				r.Corrections = 1
			},
			wantAction:  "correct",
			wantCommand: mutating("correct"),
			wantDesc:    "one bounded correction creates a new candidate",
		},
		{
			name: "validating with a pending verifier inspects",
			prepare: func(r *run.Run) {
				r.State = run.StateValidating
				r.Attempts = []run.Attempt{pendingAttempt(run.RoleVerifier, "ses_verifier")}
			},
			wantAction:  "status",
			wantCommand: "odachi run status --run " + id.String(),
			wantExit:    2,
			wantDesc:    "an attempt is pending or the run is running; the outcome is ambiguous and must be inspected before settle",
		},
		{
			name: "validating without a pending attempt dispatches the verifier",
			prepare: func(r *run.Run) {
				r.State = run.StateValidating
			},
			wantAction:  "dispatch",
			wantCommand: mutating("dispatch") + " --role verifier",
			wantMission: "verifier",
			wantDesc:    "dispatch the verifier",
		},
		{
			name: "ready hands over to the existing gates",
			prepare: func(r *run.Run) {
				r.State = run.StateReady
				r.CandidateOrigin = run.CandidateInline
				r.Candidate = r.Authority.Candidate
			},
			wantAction:  "none",
			wantCommand: "odachi check",
			wantDesc:    "the run is ready for the existing odachi gates",
		},
		{
			name: "blocked names recovery",
			prepare: func(r *run.Run) {
				r.State = run.StateBlocked
				r.BlockReason = run.CorrectionExhaustedReason
			},
			wantAction:  "recover",
			wantCommand: "odachi run recover --run " + id.String(),
			wantExit:    2,
			wantDesc:    "the run is blocked; recover it before any other command",
		},
		{
			name: "cancelled is terminal",
			prepare: func(r *run.Run) {
				r.State = run.StateCancelled
			},
			wantAction: "none",
			wantDesc:   "the run is terminal; no command follows",
		},
		{
			name: "invalidated is terminal",
			prepare: func(r *run.Run) {
				r.State = run.StateInvalidated
			},
			wantAction: "none",
			wantDesc:   "the run is terminal; no command follows",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			record := baseRun(t)
			record.Revision = revision
			tc.prepare(&record)

			view := Next(runstore.Journal{Run: record})

			if view.Action != tc.wantAction {
				t.Fatalf("action: got %q, want %q", view.Action, tc.wantAction)
			}
			if view.Command != tc.wantCommand {
				t.Fatalf("command: got %q, want %q", view.Command, tc.wantCommand)
			}
			if view.Exit != tc.wantExit {
				t.Fatalf("exit: got %d, want %d", view.Exit, tc.wantExit)
			}
			if view.State != record.State.String() {
				t.Fatalf("state: got %q, want %q", view.State, record.State.String())
			}
			if view.ExpectedRevision != uint64(revision) {
				t.Fatalf("expected revision: got %d, want %d", view.ExpectedRevision, revision)
			}
			if view.Mission != tc.wantMission {
				t.Fatalf("mission: got %q, want %q", view.Mission, tc.wantMission)
			}
			if view.Description != tc.wantDesc {
				t.Fatalf("description: got %q, want %q", view.Description, tc.wantDesc)
			}
		})
	}
}

// TestNextSendsABlockedAbortToRecovery: a recorded abort never suggests a
// dispatch; the one next action is recovery.
func TestNextSendsABlockedAbortToRecovery(t *testing.T) {
	journal := abortedJournal(t)
	view := Next(journal)

	if view.Action != "recover" || view.Exit != ExitBlocked {
		t.Fatalf("next = %+v, want blocked recovery", view)
	}
	if !strings.Contains(view.Command, "recover") {
		t.Fatalf("command = %q, want the recovery verb", view.Command)
	}
	if strings.Contains(view.Command, "dispatch") {
		t.Fatalf("command = %q suggests a dispatch", view.Command)
	}
	if !strings.Contains(view.Description, "abort") {
		t.Fatalf("description = %q, want the recorded abort named", view.Description)
	}
}
