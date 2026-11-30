package runview

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/domain/grant"
	"github.com/biggs-100/odachi/internal/domain/run"
)

func TestStatusShowsRunIdentityAuthorizationAndCandidate(t *testing.T) {
	record := baseRun(t)
	view := Status(runstore.Journal{Run: record})

	if view.RunID != record.ID.String() {
		t.Fatalf("run id: got %q, want %q", view.RunID, record.ID.String())
	}
	if view.Step != record.Step.String() {
		t.Fatalf("step: got %q, want %q", view.Step, record.Step.String())
	}
	if view.State != "authorized" {
		t.Fatalf("state: got %q, want authorized", view.State)
	}
	if view.Revision != 1 || view.ExpectedRevision != 1 {
		t.Fatalf("revision: got %d/%d, want 1/1", view.Revision, view.ExpectedRevision)
	}
	if view.Authorization.Mode != "change" {
		t.Fatalf("mode: got %q, want change", view.Authorization.Mode)
	}
	if view.Authorization.Task.Path != "odd/tasks/0366-run-coordinator-runtime.md" {
		t.Fatalf("task path: got %q", view.Authorization.Task.Path)
	}
	if view.Authorization.Task.Digest != fixtureDigest().String() {
		t.Fatalf("task digest: got %q", view.Authorization.Task.Digest)
	}
	if view.Authorization.Task.Step != "T8" || view.Authorization.Task.Requirement != "R1" {
		t.Fatalf("task ids: got %q/%q", view.Authorization.Task.Step, view.Authorization.Task.Requirement)
	}
	if view.Authorization.Candidate.Base != baseHash || view.Authorization.Candidate.Tree != treeHash {
		t.Fatalf("authorized candidate: got %+v", view.Authorization.Candidate)
	}
	if got := strings.Join(view.Authorization.Surfaces, ","); got != "internal/app/runview/view.go,internal/app/runview/view_test.go" {
		t.Fatalf("surfaces: got %q", got)
	}
	if got := strings.Join(view.Authorization.Commands, ","); got != "go test ./internal/app/runview" {
		t.Fatalf("commands: got %q", got)
	}
	if view.Authorization.Policy != 3 {
		t.Fatalf("policy: got %d, want 3", view.Authorization.Policy)
	}
	if view.Authorization.TimeoutNS != int64(90*time.Minute) {
		t.Fatalf("timeout_ns: got %d, want %d", view.Authorization.TimeoutNS, int64(90*time.Minute))
	}
	if view.Candidate.Base != baseHash || view.Candidate.Tree != treeHash {
		t.Fatalf("candidate: got %+v", view.Candidate)
	}
	if view.CandidateOrigin != "authority" {
		t.Fatalf("candidate origin: got %q, want authority", view.CandidateOrigin)
	}
	if view.Routing.Route.Mission != nil || view.Routing.Route.Permissions != nil {
		t.Fatal("an inline route must not project a mission or permissions")
	}
}

func TestStatusShowsRoutingMissionAndDerivedPermissions(t *testing.T) {
	cases := []struct {
		name        string
		role        run.Role
		permissions PermissionsView
	}{
		{
			name: "worker may edit and run",
			role: run.RoleWorker,
			permissions: PermissionsView{
				MayEdit: true,
				MayRun:  true,
			},
		},
		{
			name: "explorer stays read-only",
			role: run.RoleExplorer,
			permissions: PermissionsView{
				ReadOnly: true,
				MayRun:   true,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			record := baseRun(t)
			record.State = run.StatePlanned
			record.Routing = delegatedRouting(tc.role)

			view := Status(runstore.Journal{Run: record})

			if view.Routing.Phase != "implement" {
				t.Fatalf("phase: got %q, want implement", view.Routing.Phase)
			}
			if view.Routing.Route.Kind != "delegated" {
				t.Fatalf("route kind: got %q", view.Routing.Route.Kind)
			}
			if view.Routing.Route.Reason != "context-backstop" {
				t.Fatalf("route reason: got %q", view.Routing.Route.Reason)
			}
			if view.Routing.Route.Trigger != "T8 exceeds the inline evidence budget" {
				t.Fatalf("route trigger: got %q", view.Routing.Route.Trigger)
			}
			if view.Routing.Evidence != (EvidenceView{Calls: 6, Lookups: 9, Output: 900, Context: 1400}) {
				t.Fatalf("evidence: got %+v", view.Routing.Evidence)
			}
			if view.Routing.Understood || !view.Routing.ContainedRisk || !view.Routing.Resumable {
				t.Fatalf("routing facts: got %+v", view.Routing)
			}
			if strings.Join(view.Routing.Risks, ",") != "contract,no-test" {
				t.Fatalf("risks: got %v", view.Routing.Risks)
			}
			if view.Routing.Route.Mission == nil {
				t.Fatal("a delegated route must project its mission")
			}
			if view.Routing.Route.Mission.Role != string(tc.role) {
				t.Fatalf("mission role: got %q, want %q", view.Routing.Route.Mission.Role, tc.role)
			}
			if strings.Join(view.Routing.Route.Mission.Surfaces, ",") != "internal/app/runview/view.go,internal/app/runview/view_test.go" {
				t.Fatalf("mission surfaces: got %v", view.Routing.Route.Mission.Surfaces)
			}
			if strings.Join(view.Routing.Route.Mission.Commands, ",") != "go test ./internal/app/runview" {
				t.Fatalf("mission commands: got %v", view.Routing.Route.Mission.Commands)
			}
			if strings.Join(view.Routing.Route.Mission.Skills, ",") != "C:/Users/USER/.agents/skills/tests/SKILL.md" {
				t.Fatalf("mission skills: got %v", view.Routing.Route.Mission.Skills)
			}
			if view.Routing.Route.Mission.ReturnBound != 2000 {
				t.Fatalf("return bound: got %d", view.Routing.Route.Mission.ReturnBound)
			}
			if view.Routing.Route.Permissions == nil {
				t.Fatal("a mission must project its derived permissions")
			}
			if *view.Routing.Route.Permissions != tc.permissions {
				t.Fatalf("permissions: got %+v, want %+v", *view.Routing.Route.Permissions, tc.permissions)
			}
		})
	}
}

func TestStatusShowsAttemptsAndThePendingAttemptID(t *testing.T) {
	record := baseRun(t)
	settled := run.Attempt{
		ID:            fixtureAttemptID(90),
		Run:           record.ID,
		Role:          run.RoleWorker,
		Runtime:       "opencode",
		PlannedModel:  "anthropic/claude-sonnet-4",
		ObservedModel: "openai/gpt-5",
		Grant:         fixtureGrant(70),
		Session:       grant.SessionID("ses_settled"),
		Candidate:     run.Candidate{Base: baseHash, Tree: treeHash},
		Mission:       fixtureMission(run.RoleWorker),
		OutputTree:    treeHash,
		StartedAt:     "2026-11-28T10:00:00Z",
		FinishedAt:    "2026-11-28T10:10:00Z",
		Outcome:       run.OutcomeSucceeded,
	}
	matched := settled
	matched.ID = fixtureAttemptID(110)
	matched.PlannedModel = "openai/gpt-5"
	matched.ObservedModel = "openai/gpt-5"
	pending := pendingAttempt(run.RoleReviewer, "ses_pending")
	record.Attempts = []run.Attempt{settled, matched, pending}

	view := Status(runstore.Journal{Run: record})

	if len(view.Attempts) != 3 {
		t.Fatalf("attempts: got %d, want 3", len(view.Attempts))
	}
	first := view.Attempts[0]
	if first.ID != settled.ID.String() || first.Role != "worker" || first.Outcome != "succeeded" {
		t.Fatalf("first attempt identity: got %+v", first)
	}
	if first.Runtime != "opencode" || first.Grant != settled.Grant.String() || first.Session != "ses_settled" {
		t.Fatalf("first attempt bindings: got %+v", first)
	}
	if first.PlannedModel != "anthropic/claude-sonnet-4" || first.ObservedModel != "openai/gpt-5" {
		t.Fatalf("first attempt models: got %+v", first)
	}
	if !first.ModelMismatch {
		t.Fatal("different planned and observed models must report a mismatch")
	}
	if view.Attempts[1].ModelMismatch {
		t.Fatal("equal planned and observed models must not report a mismatch")
	}
	if first.StartedAt != "2026-11-28T10:00:00Z" || first.FinishedAt != "2026-11-28T10:10:00Z" || first.OutputTree != treeHash {
		t.Fatalf("first attempt facts: got %+v", first)
	}
	if view.PendingAttempt != pending.ID.String() {
		t.Fatalf("pending attempt: got %q, want %q", view.PendingAttempt, pending.ID.String())
	}

	record.Attempts = []run.Attempt{settled}
	view = Status(runstore.Journal{Run: record})
	if view.PendingAttempt != "" {
		t.Fatalf("no pending attempt must project an empty id, got %q", view.PendingAttempt)
	}
}

// TestStatusShowsABlockedAbortWithZeroAttempts: the durable abort is the reason
// and the payload, and no attempt is invented for a dispatch that never had
// authority.
func TestStatusShowsABlockedAbortWithZeroAttempts(t *testing.T) {
	journal := abortedJournal(t)
	view := Status(journal)

	if view.State != run.StateBlocked.String() {
		t.Fatalf("state = %s, want blocked", view.State)
	}
	if len(view.Attempts) != 0 || view.PendingAttempt != "" {
		t.Fatalf("attempts = %+v pending %q, want none", view.Attempts, view.PendingAttempt)
	}
	if view.BlockReason != journal.Run.Abort.Reason {
		t.Fatalf("block reason = %q, want the abort reason", view.BlockReason)
	}
	if view.Abort == nil || view.Abort.Stage != string(run.AbortGrantIssue) || view.Abort.Attempt != journal.Run.Abort.Attempt.String() {
		t.Fatalf("abort = %+v, want the durable payload", view.Abort)
	}
	if view.Abort.Lease != journal.Run.Abort.Lease.String() || !slices.Equal(view.Abort.Surfaces, journal.Run.Abort.Surfaces) {
		t.Fatalf("abort = %+v, want the exact lease binding", view.Abort)
	}
}
