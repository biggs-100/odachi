package run_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/domain/grant"
	"github.com/biggs-100/odachi/internal/domain/run"
)

const (
	base40  = "1111111111111111111111111111111111111111"
	tree40  = "2222222222222222222222222222222222222222"
	other40 = "3333333333333333333333333333333333333333"
	fresh40 = "4444444444444444444444444444444444444444"
)

func testRunID(t *testing.T, seed byte) run.RunID {
	t.Helper()
	var id run.RunID
	id[0], id[31] = seed, seed
	if err := id.Validate(); err != nil {
		t.Fatalf("run id %x is invalid: %v", seed, err)
	}
	return id
}

func testStepID(t *testing.T, seed byte) run.StepID {
	t.Helper()
	var id run.StepID
	id[0], id[31] = seed, seed
	if err := id.Validate(); err != nil {
		t.Fatalf("step id %x is invalid: %v", seed, err)
	}
	return id
}

func testAttemptID(t *testing.T, seed byte) run.AttemptID {
	t.Helper()
	var id run.AttemptID
	id[0], id[31] = seed, seed
	if err := id.Validate(); err != nil {
		t.Fatalf("attempt id %x is invalid: %v", seed, err)
	}
	return id
}

func testGrant(t *testing.T, seed byte) grant.ID {
	t.Helper()
	var id grant.ID
	id[0], id[31] = seed, seed
	if err := id.Validate(); err != nil {
		t.Fatalf("grant id %x is invalid: %v", seed, err)
	}
	return id
}

func testKey(t *testing.T, value string) run.IdempotencyKey {
	t.Helper()
	key, err := run.ParseIdempotencyKey(value)
	if err != nil {
		t.Fatalf("key %q is invalid: %v", value, err)
	}
	return key
}

// derivedMission is the mission the run hands an actor of that role. Tests use
// the domain's own derivation, so a fixture cannot invent one.
func derivedMission(t *testing.T, r run.Run, role run.Role) run.Mission {
	t.Helper()
	mission, err := r.MissionFor(role)
	if err != nil {
		t.Fatalf("MissionFor(%s) error = %v", role, err)
	}
	return mission
}

func testAuthority(t *testing.T) run.Authority {
	t.Helper()
	digest, err := run.ParseDigest(strings.Repeat("a", 64))
	if err != nil {
		t.Fatalf("digest is invalid: %v", err)
	}
	return run.Authority{
		Task: run.Task{
			Path:        "odd/tasks/0365-run-coordinator.md",
			Digest:      digest,
			Step:        "T1",
			Requirement: "R1",
		},
		Candidate: run.Candidate{Base: base40, Tree: tree40},
		Surfaces: []string{
			"internal/domain/run/run.go",
			"docs/decisions/0057-the-run-coordinator.md",
		},
		Commands: []string{"go test ./internal/domain/run"},
		Policy:   run.Revision(1),
		Timeout:  30 * time.Minute,
		Mode:     run.ModeChange,
	}
}

func testMission(t *testing.T) run.Mission {
	t.Helper()
	return run.Mission{
		Role:        run.RoleWorker,
		Surfaces:    []string{"internal/domain/run/run.go"},
		Commands:    []string{"go test ./internal/domain/run"},
		Skills:      []string{".agents/skills/tests/SKILL.md"},
		ReturnBound: 2000,
	}
}

func testRouting(t *testing.T) run.Routing {
	t.Helper()
	mission := testMission(t)
	return run.Routing{
		Phase:         run.PhaseImplement,
		Evidence:      run.Evidence{Calls: 2, Lookups: 3, Output: 4000, Context: 12000},
		Understood:    true,
		ContainedRisk: false,
		Resumable:     true,
		Risks:         []run.Risk{run.RiskConcurrency},
		Route: run.Route{
			Kind:    run.RouteDelegated,
			Reason:  run.ReasonIndependentParallelism,
			Trigger: "two disjoint surfaces exceed one writer",
			Mission: &mission,
		},
	}
}

func newRun(t *testing.T) run.Run {
	t.Helper()
	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), testRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	return r
}

// applied applies one command and pins the event's revision link, so every
// lifecycle test also proves the CAS contract of the event it produced.
func applied(t *testing.T, r run.Run, cmd run.Command) (run.Run, run.Event) {
	t.Helper()
	next, event, err := r.Apply(cmd)
	if err != nil {
		t.Fatalf("Apply(%s) error = %v", cmd.Kind, err)
	}
	if event.RunID != r.ID {
		t.Fatalf("event names run %v, want %v", event.RunID, r.ID)
	}
	if event.Expected != r.Revision {
		t.Fatalf("event expected revision %d, want %d", event.Expected, r.Revision)
	}
	if event.Sequence != next.Revision {
		t.Fatalf("event sequence %d, want %d", event.Sequence, next.Revision)
	}
	if event.Key != cmd.Key {
		t.Fatalf("event key %q, want %q", event.Key, cmd.Key)
	}
	if event.State != next.State {
		t.Fatalf("event state %s, want %s", event.State, next.State)
	}
	return next, event
}

func command(t *testing.T, r run.Run, key string, kind run.CommandKind) run.Command {
	t.Helper()
	return run.Command{
		RunID:    r.ID,
		Expected: r.Revision,
		Key:      testKey(t, key),
		Kind:     kind,
	}
}

func dispatch(t *testing.T, r run.Run, key string, attempt run.Attempt) run.Command {
	t.Helper()
	cmd := command(t, r, key, run.CommandDispatch)
	cmd.Attempt = &attempt
	return cmd
}

func settle(t *testing.T, r run.Run, key string, attempt run.Attempt) run.Command {
	t.Helper()
	cmd := command(t, r, key, run.CommandSettle)
	cmd.Attempt = &attempt
	return cmd
}

// workerAttempt is a pending worker with the mission a test hands it. A route
// that records no writer mission still builds a shaped attempt, because some
// refusals fire before the mission is read.
func workerAttempt(t *testing.T, r run.Run, mission run.Mission) run.Attempt {
	t.Helper()
	return run.Attempt{
		ID:        testAttemptID(t, 10),
		Run:       r.ID,
		Role:      run.RoleWorker,
		Runtime:   "opencode",
		Grant:     testGrant(t, 20),
		Session:   "ses_worker_1",
		Candidate: r.Candidate,
		Mission:   mission,
		Outcome:   run.OutcomePending,
	}
}

func pendingWorker(t *testing.T, r run.Run) run.Attempt {
	t.Helper()
	return workerAttempt(t, r, derivedMission(t, r, run.RoleWorker))
}

func settledWorker(t *testing.T, r run.Run, attempt run.Attempt) run.Attempt {
	t.Helper()
	attempt.Outcome = run.OutcomeSucceeded
	attempt.ObservedModel = "vendor/default"
	attempt.OutputTree = other40
	attempt.StartedAt = "2026-11-27T10:00:00Z"
	attempt.FinishedAt = "2026-11-27T10:05:00Z"
	return attempt
}

func pendingReviewer(t *testing.T, r run.Run) run.Attempt {
	t.Helper()
	return run.Attempt{
		ID:        testAttemptID(t, 11),
		Run:       r.ID,
		Role:      run.RoleReviewer,
		Runtime:   "opencode",
		Grant:     testGrant(t, 21),
		Session:   "ses_review_1",
		Candidate: r.Candidate,
		Mission:   derivedMission(t, r, run.RoleReviewer),
		Outcome:   run.OutcomePending,
	}
}

func pendingVerifier(t *testing.T, r run.Run) run.Attempt {
	t.Helper()
	return run.Attempt{
		ID:        testAttemptID(t, 12),
		Run:       r.ID,
		Role:      run.RoleVerifier,
		Runtime:   "opencode",
		Grant:     testGrant(t, 22),
		Session:   "ses_verify_1",
		Candidate: r.Candidate,
		Mission:   derivedMission(t, r, run.RoleVerifier),
		Outcome:   run.OutcomePending,
	}
}

// settledFreezes the candidate the actor read: a reviewer and a verifier leave
// the tree exactly as they found it.
func settledFreezing(t *testing.T, attempt run.Attempt) run.Attempt {
	t.Helper()
	attempt.Outcome = run.OutcomeSucceeded
	attempt.ObservedModel = "vendor/default"
	attempt.OutputTree = attempt.Candidate.Tree
	attempt.StartedAt = "2026-11-27T10:10:00Z"
	attempt.FinishedAt = "2026-11-27T10:15:00Z"
	return attempt
}

func readyRun(t *testing.T) run.Run {
	t.Helper()
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	worker := pendingWorker(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-worker-dispatch", worker))
	r, _ = applied(t, r, settle(t, r, "key-worker-settle", settledWorker(t, r, worker)))
	r, _ = applied(t, r, command(t, r, "key-verify-pass", run.CommandPassVerification))

	reviewer := pendingReviewer(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-review-dispatch", reviewer))
	r, _ = applied(t, r, settle(t, r, "key-review-settle", settledFreezing(t, reviewer)))

	verifier := pendingVerifier(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-validator-dispatch", verifier))
	r, _ = applied(t, r, settle(t, r, "key-validator-settle", settledFreezing(t, verifier)))
	return r
}

// workedRun is the run after one successful worker settlement. The worker's
// output tree is the candidate the review and verification units must read.
func workedRun(t *testing.T) run.Run {
	t.Helper()
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	worker := pendingWorker(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-worker-dispatch", worker))
	r, _ = applied(t, r, settle(t, r, "key-worker-settle", settledWorker(t, r, worker)))
	return r
}

func reviewingRun(t *testing.T) run.Run {
	t.Helper()
	r := workedRun(t)
	r, _ = applied(t, r, command(t, r, "key-pass", run.CommandPassVerification))
	return r
}

func validatingRun(t *testing.T) run.Run {
	t.Helper()
	r := reviewingRun(t)
	reviewer := pendingReviewer(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-review-dispatch", reviewer))
	r, _ = applied(t, r, settle(t, r, "key-review-settle", settledFreezing(t, reviewer)))
	return r
}

func correctionRequiredRun(t *testing.T) run.Run {
	t.Helper()
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	worker := pendingWorker(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-worker-dispatch", worker))
	failed := settledWorker(t, r, worker)
	failed.Outcome = run.OutcomeFailed
	r, _ = applied(t, r, settle(t, r, "key-worker-settle", failed))
	return r
}

func routingFor(t *testing.T, reason run.Reason, role run.Role) run.Routing {
	t.Helper()
	routing := testRouting(t)
	mission := testMission(t)
	mission.Role = role
	routing.Route.Reason = reason
	routing.Route.Mission = &mission
	return routing
}

func pendingExplorer(t *testing.T, r run.Run) run.Attempt {
	t.Helper()
	return run.Attempt{
		ID:        testAttemptID(t, 14),
		Run:       r.ID,
		Role:      run.RoleExplorer,
		Runtime:   "opencode",
		Grant:     testGrant(t, 24),
		Session:   "ses_explore_1",
		Candidate: r.Candidate,
		Mission:   derivedMission(t, r, run.RoleExplorer),
		Outcome:   run.OutcomePending,
	}
}

// inlineRouting is the small classification: understood, contained and
// resumable, so the work stays inline.
func inlineRouting(t *testing.T) run.Routing {
	t.Helper()
	routing := testRouting(t)
	routing.Understood = true
	routing.ContainedRisk = true
	routing.Resumable = true
	routing.PendingDecision = false
	routing.Phase = run.PhaseClassify
	routing.Route = run.Route{Kind: run.RouteInline, Trigger: "understood, contained and resumable"}
	return routing
}

func TestAValidRunReachesReady(t *testing.T) {
	r := readyRun(t)

	if r.State != run.StateReady {
		t.Fatalf("state = %s, want %s", r.State, run.StateReady)
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("ready run is invalid: %v", err)
	}
	if len(r.Attempts) != 3 {
		t.Fatalf("attempts = %d, want 3", len(r.Attempts))
	}
	if r.Revision != 9 {
		t.Fatalf("revision = %d, want 9", r.Revision)
	}
	if allowed := run.Allowed(run.StateReady); len(allowed) != 0 {
		t.Fatalf("a ready run allows %v, want nothing", allowed)
	}
	if r.Candidate.Tree != other40 {
		t.Fatalf("candidate = %q, want the worker output %q", r.Candidate.Tree, other40)
	}
	if r.CandidateOrigin != run.CandidateWorker {
		t.Fatalf("candidate origin = %q, want %q", r.CandidateOrigin, run.CandidateWorker)
	}
	for _, attempt := range r.Attempts {
		if attempt.Role != run.RoleReviewer && attempt.Role != run.RoleVerifier {
			continue
		}
		if attempt.Candidate.Tree != other40 {
			t.Fatalf("%s read candidate %q, want the worker output %q", attempt.Role, attempt.Candidate.Tree, other40)
		}
		if attempt.OutputTree != other40 {
			t.Fatalf("%s left tree %q, want the worker output %q", attempt.Role, attempt.OutputTree, other40)
		}
	}
}

func TestAnIllegalTransitionIsRefused(t *testing.T) {
	r := newRun(t)

	worker := pendingWorker(t, r)
	if _, _, err := r.Apply(dispatch(t, r, "key-early-dispatch", worker)); !errors.Is(err, run.ErrIllegalTransition) {
		t.Fatalf("dispatch from authorized error = %v, want %v", err, run.ErrIllegalTransition)
	}

	planned, _ := applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	if _, _, err := planned.Apply(command(t, planned, "key-early-pass", run.CommandPassVerification)); !errors.Is(err, run.ErrIllegalTransition) {
		t.Fatalf("pass-verification from planned error = %v, want %v", err, run.ErrIllegalTransition)
	}
}

func TestTerminalStatesDominate(t *testing.T) {
	blocked := func() run.Run {
		r := newRun(t)
		cmd := command(t, r, "key-block", run.CommandBlock)
		cmd.Reason = "a human must decide"
		next, _ := applied(t, r, cmd)
		return next
	}
	cancelled := func() run.Run {
		r := newRun(t)
		next, _ := applied(t, r, command(t, r, "key-cancel", run.CommandCancel))
		return next
	}
	invalidated := func() run.Run {
		r := newRun(t)
		next, _ := applied(t, r, command(t, r, "key-invalidate", run.CommandInvalidate))
		return next
	}

	cases := map[string]run.Run{
		"ready":       readyRun(t),
		"blocked":     blocked(),
		"cancelled":   cancelled(),
		"invalidated": invalidated(),
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			if !r.State.Terminal() {
				t.Fatalf("state %s is not terminal", r.State)
			}
			for _, kind := range []run.CommandKind{
				run.CommandPlan,
				run.CommandDispatch,
				run.CommandSettle,
				run.CommandPassVerification,
				run.CommandCorrect,
				run.CommandReclassify,
				run.CommandFinishInline,
				run.CommandBlock,
				run.CommandCancel,
				run.CommandInvalidate,
			} {
				cmd := terminalCommand(t, r, kind)
				if _, _, err := r.Apply(cmd); !errors.Is(err, run.ErrTerminal) {
					t.Fatalf("%s from %s error = %v, want %v", kind, r.State, err, run.ErrTerminal)
				}
			}
		})
	}
}

func terminalCommand(t *testing.T, r run.Run, kind run.CommandKind) run.Command {
	t.Helper()
	cmd := command(t, r, "terminal-"+string(kind), kind)
	switch kind {
	case run.CommandDispatch, run.CommandSettle:
		attempt := pendingWorker(t, r)
		if kind == run.CommandSettle {
			attempt = settledWorker(t, r, attempt)
		}
		cmd.Attempt = &attempt
	case run.CommandCorrect:
		candidate := run.Candidate{Base: r.Candidate.Base, Tree: fresh40}
		cmd.Candidate = &candidate
	case run.CommandFinishInline:
		candidate := run.Candidate{Base: r.Candidate.Base, Tree: other40}
		cmd.Candidate = &candidate
	case run.CommandReclassify:
		routing := testRouting(t)
		cmd.Routing = &routing
	case run.CommandBlock:
		cmd.Reason = "a human must decide"
	}
	return cmd
}

func TestDuplicateIdempotencyKeyIsRefused(t *testing.T) {
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-once", run.CommandPlan))

	replayed := command(t, r, "key-once", run.CommandCancel)
	if _, _, err := r.Apply(replayed); !errors.Is(err, run.ErrDuplicateKey) {
		t.Fatalf("second use of the same key error = %v, want %v", err, run.ErrDuplicateKey)
	}
}

func TestAttemptForAnotherCandidateIsRefused(t *testing.T) {
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	worker := pendingWorker(t, r)
	worker.Candidate = run.Candidate{Base: base40, Tree: fresh40}
	if _, _, err := r.Apply(dispatch(t, r, "key-foreign-worker", worker)); !errors.Is(err, run.ErrForeignCandidate) {
		t.Fatalf("worker on a foreign tree error = %v, want %v", err, run.ErrForeignCandidate)
	}
}

func TestMalformedAuthorityIsRefused(t *testing.T) {
	cases := map[string]func(*run.Authority){
		"empty task path":       func(a *run.Authority) { a.Task.Path = "" },
		"absolute task path":    func(a *run.Authority) { a.Task.Path = "/odd/tasks/x.md" },
		"traversal task path":   func(a *run.Authority) { a.Task.Path = "odd/../brief.md" },
		"missing digest":        func(a *run.Authority) { a.Task.Digest = run.Digest{} },
		"empty step":            func(a *run.Authority) { a.Task.Step = "" },
		"lowercase step":        func(a *run.Authority) { a.Task.Step = "t1" },
		"padded step":           func(a *run.Authority) { a.Task.Step = "T01" },
		"malformed requirement": func(a *run.Authority) { a.Task.Requirement = "R0" },
		"no surfaces":           func(a *run.Authority) { a.Surfaces = nil },
		"duplicate surface":     func(a *run.Authority) { a.Surfaces = []string{"a/b.go", "a/b.go"} },
		"absolute surface":      func(a *run.Authority) { a.Surfaces = []string{"/etc/passwd"} },
		"traversal surface":     func(a *run.Authority) { a.Surfaces = []string{"../outside"} },
		"bare root surface":     func(a *run.Authority) { a.Surfaces = []string{"."} },
		"no commands":           func(a *run.Authority) { a.Commands = nil },
		"duplicate command":     func(a *run.Authority) { a.Commands = []string{"go test ./...", "go test ./..."} },
		"command with control":  func(a *run.Authority) { a.Commands = []string{"go test ./...\nrm -rf /"} },
		"zero policy revision":  func(a *run.Authority) { a.Policy = 0 },
		"zero timeout":          func(a *run.Authority) { a.Timeout = 0 },
		"unbounded timeout":     func(a *run.Authority) { a.Timeout = 25 * time.Hour },
		"no mode":               func(a *run.Authority) { a.Mode = "" },
		"unknown mode":          func(a *run.Authority) { a.Mode = "write" },
		"malformed base":        func(a *run.Authority) { a.Candidate.Base = "abcdef" },
		"malformed tree":        func(a *run.Authority) { a.Candidate.Tree = "not-a-tree" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			authority := testAuthority(t)
			mutate(&authority)
			if _, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, testRouting(t)); !errors.Is(err, run.ErrInvalidAuthority) {
				t.Fatalf("Authorize() error = %v, want %v", err, run.ErrInvalidAuthority)
			}
		})
	}
}

func TestASecondFailureIsRecordedThenBlocked(t *testing.T) {
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	worker := pendingWorker(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-worker-1-dispatch", worker))
	failed := settledWorker(t, r, worker)
	failed.Outcome = run.OutcomeFailed
	r, _ = applied(t, r, settle(t, r, "key-worker-1-settle", failed))
	if r.State != run.StateCorrectionRequired || r.Corrections != 1 {
		t.Fatalf("after the first failure state = %s corrections = %d, want %s and 1", r.State, r.Corrections, run.StateCorrectionRequired)
	}

	corrected := run.Candidate{Base: r.Candidate.Base, Tree: fresh40}
	cmd := command(t, r, "key-correct", run.CommandCorrect)
	cmd.Candidate = &corrected
	r, _ = applied(t, r, cmd)
	if r.Candidate != corrected {
		t.Fatalf("corrected candidate = %v, want %v", r.Candidate, corrected)
	}

	second := pendingWorker(t, r)
	second.ID = testAttemptID(t, 13)
	second.Grant = testGrant(t, 23)
	second.Session = "ses_worker_2"
	r, _ = applied(t, r, dispatch(t, r, "key-worker-2-dispatch", second))
	secondFailed := settledWorker(t, r, second)
	secondFailed.Outcome = run.OutcomeFailed
	secondFailed.FinishedAt = "2026-11-27T10:20:00Z"

	blocked, event := applied(t, r, settle(t, r, "key-worker-2-settle", secondFailed))
	if blocked.State != run.StateBlocked {
		t.Fatalf("state after the second failure = %s, want %s", blocked.State, run.StateBlocked)
	}
	if blocked.BlockReason != run.CorrectionExhaustedReason {
		t.Fatalf("block reason = %q, want %q", blocked.BlockReason, run.CorrectionExhaustedReason)
	}
	if blocked.Corrections != 1 {
		t.Fatalf("corrections = %d, want the one consumed cycle", blocked.Corrections)
	}
	if event.State != run.StateBlocked || event.Reason != run.CorrectionExhaustedReason {
		t.Fatalf("event state = %s reason = %q, want %s and %q", event.State, event.Reason, run.StateBlocked, run.CorrectionExhaustedReason)
	}
	// The failed settle is a fact: its attempt, model and finish survive the
	// block instead of being left pending.
	stored := blocked.Attempts[len(blocked.Attempts)-1]
	if stored.ID != second.ID || stored.Outcome != run.OutcomeFailed {
		t.Fatalf("stored attempt = %v/%s, want %v/%s", stored.ID, stored.Outcome, second.ID, run.OutcomeFailed)
	}
	if stored.ObservedModel != secondFailed.ObservedModel || stored.FinishedAt != secondFailed.FinishedAt {
		t.Fatalf("stored attempt lost its facts: %+v, want %+v", stored, secondFailed)
	}
	for _, attempt := range blocked.Attempts {
		if attempt.Outcome == run.OutcomePending {
			t.Fatalf("attempt %v is still pending after the block", attempt.ID)
		}
	}
	if err := blocked.Validate(); err != nil {
		t.Fatalf("blocked run is invalid: %v", err)
	}
	if _, _, err := blocked.Apply(command(t, blocked, "key-after-block", run.CommandCancel)); !errors.Is(err, run.ErrTerminal) {
		t.Fatalf("a command after the block error = %v, want %v", err, run.ErrTerminal)
	}
}

func TestAPlannedModelMayBeAbsent(t *testing.T) {
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	worker := pendingWorker(t, r)
	worker.PlannedModel = ""
	r, _ = applied(t, r, dispatch(t, r, "key-dispatch", worker))

	settled := settledWorker(t, r, worker)
	r, _ = applied(t, r, settle(t, r, "key-settle", settled))

	got := r.Attempts[0]
	if got.PlannedModel != "" {
		t.Fatalf("planned model = %q, want empty", got.PlannedModel)
	}
	if got.ObservedModel != "vendor/default" {
		t.Fatalf("observed model = %q, want %q", got.ObservedModel, "vendor/default")
	}
	if got.ModelMismatch() {
		t.Fatal("an absent planned model reports a mismatch")
	}
}

func TestAnObservedModelIsRetainedWithItsPlannedModel(t *testing.T) {
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	worker := pendingWorker(t, r)
	worker.PlannedModel = "vendor/planned"
	r, _ = applied(t, r, dispatch(t, r, "key-dispatch", worker))

	settled := settledWorker(t, r, worker)
	settled.ObservedModel = "other/observed"
	r, _ = applied(t, r, settle(t, r, "key-settle", settled))

	got := r.Attempts[0]
	if got.PlannedModel != "vendor/planned" || got.ObservedModel != "other/observed" {
		t.Fatalf("models = %q/%q, want both retained", got.PlannedModel, got.ObservedModel)
	}
	if !got.ModelMismatch() {
		t.Fatal("a planned/observed mismatch is not reported")
	}
}

func TestAVariantIsNotPartOfModelIdentity(t *testing.T) {
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	worker := pendingWorker(t, r)
	worker.PlannedModel = "vendor/model#high"
	r, _ = applied(t, r, dispatch(t, r, "key-dispatch", worker))

	settled := settledWorker(t, r, worker)
	settled.ObservedModel = "vendor/model#low"
	r, _ = applied(t, r, settle(t, r, "key-settle", settled))

	if r.Attempts[0].ModelMismatch() {
		t.Fatal("two variants of one model report a mismatch")
	}
}

func TestReadyCarriesNoDeliveryAction(t *testing.T) {
	r := readyRun(t)
	if allowed := run.Allowed(run.StateReady); len(allowed) != 0 {
		t.Fatalf("ready allows %v, want no command", allowed)
	}
	for _, name := range []string{"deliver", "commit", "push", "merge", "tag", "release", "install"} {
		kind := run.CommandKind(name)
		if kind.Valid() {
			t.Fatalf("%q is a legal run command; the run holds no delivery authority", name)
		}
		cmd := run.Command{RunID: r.ID, Expected: r.Revision, Key: testKey(t, "delivery-"+name), Kind: kind}
		if _, _, err := r.Apply(cmd); !errors.Is(err, run.ErrInvalidCommand) {
			t.Fatalf("Apply(%q) error = %v, want %v", name, err, run.ErrInvalidCommand)
		}
	}
}

func TestAStaleExpectedRevisionIsRefused(t *testing.T) {
	r := newRun(t)
	stale := command(t, r, "key-stale", run.CommandPlan)
	stale.Expected = r.Revision + 1
	if _, _, err := r.Apply(stale); !errors.Is(err, run.ErrRevisionConflict) {
		t.Fatalf("stale revision error = %v, want %v", err, run.ErrRevisionConflict)
	}
}

func TestAForeignIdentityIsRefused(t *testing.T) {
	r := newRun(t)

	foreignRun := command(t, r, "key-foreign-run", run.CommandPlan)
	foreignRun.RunID = testRunID(t, 99)
	if _, _, err := r.Apply(foreignRun); !errors.Is(err, run.ErrForeignRun) {
		t.Fatalf("foreign run id error = %v, want %v", err, run.ErrForeignRun)
	}

	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	worker := pendingWorker(t, r)
	worker.Run = testRunID(t, 98)
	if _, _, err := r.Apply(dispatch(t, r, "key-foreign-worker", worker)); !errors.Is(err, run.ErrForeignRun) {
		t.Fatalf("foreign attempt run error = %v, want %v", err, run.ErrForeignRun)
	}
}

func TestAReplayedAttemptIdentityIsRefused(t *testing.T) {
	r := newRun(t)
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	worker := pendingWorker(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-worker-dispatch", worker))
	r, _ = applied(t, r, settle(t, r, "key-worker-settle", settledWorker(t, r, worker)))
	r, _ = applied(t, r, command(t, r, "key-pass", run.CommandPassVerification))

	replayed := pendingReviewer(t, r)
	replayed.ID = worker.ID
	if _, _, err := r.Apply(dispatch(t, r, "key-reviewer", replayed)); !errors.Is(err, run.ErrDuplicateIdentity) {
		t.Fatalf("replayed attempt id error = %v, want %v", err, run.ErrDuplicateIdentity)
	}
}

func TestAMalformedAttemptIsRefused(t *testing.T) {
	valid := func(t *testing.T) run.Attempt {
		t.Helper()
		var runID run.RunID
		runID[0] = 1
		attempt := run.Attempt{
			ID:        testAttemptID(t, 10),
			Run:       runID,
			Role:      run.RoleVerifier,
			Runtime:   "opencode",
			Grant:     testGrant(t, 20),
			Session:   "ses_verify_1",
			Candidate: run.Candidate{Base: base40, Tree: tree40},
			Mission: run.Mission{
				Role:        run.RoleVerifier,
				Surfaces:    []string{"internal/domain/run/run.go"},
				Commands:    []string{"go test ./internal/domain/run"},
				Skills:      []string{".agents/skills/tests/SKILL.md"},
				ReturnBound: 2000,
			},
			Outcome: run.OutcomePending,
		}
		if err := attempt.Validate(); err != nil {
			t.Fatalf("the fixture attempt is invalid: %v", err)
		}
		return attempt
	}

	cases := map[string]func(*run.Attempt){
		"missing grant":        func(a *run.Attempt) { a.Grant = grant.ID{} },
		"missing session":      func(a *run.Attempt) { a.Session = "" },
		"unsafe session":       func(a *run.Attempt) { a.Session = "ses verify 1" },
		"unknown role":         func(a *run.Attempt) { a.Role = "judge" },
		"missing mission":      func(a *run.Attempt) { a.Mission = run.Mission{} },
		"foreign role mission": func(a *run.Attempt) { a.Mission.Role = run.RoleWorker },
		"malformed runtime":    func(a *run.Attempt) { a.Runtime = "Open Code" },
		"malformed planned":    func(a *run.Attempt) { a.PlannedModel = "vendor/bad model" },
		"malformed observed":   func(a *run.Attempt) { a.ObservedModel = "vendor/bad;model" },
		"pending with output":  func(a *run.Attempt) { a.OutputTree = tree40 },
		"pending with finish":  func(a *run.Attempt) { a.FinishedAt = "2026-11-27T10:00:00Z" },
		"pending with model":   func(a *run.Attempt) { a.ObservedModel = "vendor/default" },
		"finished without start": func(a *run.Attempt) {
			a.Outcome = run.OutcomeSucceeded
			a.ObservedModel = "vendor/default"
			a.OutputTree = tree40
			a.FinishedAt = "2026-11-27T10:00:00Z"
		},
		"finish before start": func(a *run.Attempt) {
			a.Outcome = run.OutcomeSucceeded
			a.ObservedModel = "vendor/default"
			a.OutputTree = tree40
			a.StartedAt = "2026-11-27T10:05:00Z"
			a.FinishedAt = "2026-11-27T10:00:00Z"
		},
		"sealed without model": func(a *run.Attempt) {
			a.Outcome = run.OutcomeSucceeded
			a.OutputTree = tree40
			a.StartedAt = "2026-11-27T10:00:00Z"
			a.FinishedAt = "2026-11-27T10:05:00Z"
		},
		"verifier moved the tree": func(a *run.Attempt) {
			a.Outcome = run.OutcomeSucceeded
			a.ObservedModel = "vendor/default"
			a.OutputTree = other40
			a.StartedAt = "2026-11-27T10:00:00Z"
			a.FinishedAt = "2026-11-27T10:05:00Z"
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			attempt := valid(t)
			mutate(&attempt)
			if err := attempt.Validate(); !errors.Is(err, run.ErrInvalidAttempt) {
				t.Fatalf("Validate() error = %v, want %v", err, run.ErrInvalidAttempt)
			}
		})
	}
}

func TestAReadyRunWithoutValidatingEvidenceIsRefused(t *testing.T) {
	r := readyRun(t)
	r.Attempts = slices.DeleteFunc(r.Attempts, func(attempt run.Attempt) bool {
		return attempt.Role == run.RoleVerifier
	})
	if err := r.Validate(); !errors.Is(err, run.ErrInvalidRun) {
		t.Fatalf("ready run without a verifier error = %v, want %v", err, run.ErrInvalidRun)
	}
}

func TestApplyDoesNotMutateTheReceiver(t *testing.T) {
	r := newRun(t)
	before := r

	next, _ := applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	if r.Revision != before.Revision || r.State != before.State || len(r.Keys) != len(before.Keys) {
		t.Fatalf("Apply mutated its receiver: %+v, want %+v", r, before)
	}
	if next.Revision != before.Revision+1 {
		t.Fatalf("next revision = %d, want %d", next.Revision, before.Revision+1)
	}
}

func TestAuthorizeOwnsItsAuthoritySlices(t *testing.T) {
	authority := testAuthority(t)
	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, testRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	authority.Surfaces[0] = "tampered"

	if r.Authority.Surfaces[0] == "tampered" {
		t.Fatal("the run shares its surface slice with the caller")
	}
}

func TestAReadOnlyAuthorizationCannotDelegateAWriter(t *testing.T) {
	authority := testAuthority(t)
	authority.Mode = run.ModeReadOnly
	if _, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, testRouting(t)); !errors.Is(err, run.ErrReadOnlyDispatch) {
		t.Fatalf("read-only delegation of a writer error = %v, want %v", err, run.ErrReadOnlyDispatch)
	}
}

func TestAReadOnlyRunCannotDispatchAWriter(t *testing.T) {
	authority := testAuthority(t)
	authority.Mode = run.ModeReadOnly
	routing := testRouting(t)
	routing.Phase = run.PhaseClassify
	routing.Route = run.Route{Kind: run.RouteInline, Trigger: "a read-only audit of the run contract"}

	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, routing)
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	worker := workerAttempt(t, r, testMission(t))
	if _, _, err := r.Apply(dispatch(t, r, "key-worker", worker)); !errors.Is(err, run.ErrReadOnlyDispatch) {
		t.Fatalf("read-only worker dispatch error = %v, want %v", err, run.ErrReadOnlyDispatch)
	}
}

// failedReadOnlyReview is a read-only run whose reviewer failed: the one state
// from which a change run may open its bounded correction.
func failedReadOnlyReview(t *testing.T) run.Run {
	t.Helper()
	authority := testAuthority(t)
	authority.Mode = run.ModeReadOnly
	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, routingFor(t, run.ReasonPerActionVerification, run.RoleReviewer))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	reviewer := pendingReviewer(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-review-dispatch", reviewer))
	failed := settledFreezing(t, reviewer)
	failed.Outcome = run.OutcomeFailed
	r, _ = applied(t, r, settle(t, r, "key-review-settle", failed))
	if r.State != run.StateCorrectionRequired {
		t.Fatalf("state after a failed review = %s, want %s", r.State, run.StateCorrectionRequired)
	}
	return r
}

func TestAReadOnlyRunCannotCorrectOrMoveItsCandidate(t *testing.T) {
	r := failedReadOnlyReview(t)

	corrected := run.Candidate{Base: r.Candidate.Base, Tree: fresh40}
	cmd := command(t, r, "key-correct", run.CommandCorrect)
	cmd.Candidate = &corrected
	if _, _, err := r.Apply(cmd); !errors.Is(err, run.ErrReadOnlyCorrection) {
		t.Fatalf("read-only correction error = %v, want %v", err, run.ErrReadOnlyCorrection)
	}

	// The mode is refused before the payload is judged: a correction that
	// keeps the tree would otherwise fail for a different reason.
	unchanged := command(t, r, "key-correct-unchanged", run.CommandCorrect)
	keep := r.Candidate
	unchanged.Candidate = &keep
	if _, _, err := r.Apply(unchanged); !errors.Is(err, run.ErrReadOnlyCorrection) {
		t.Fatalf("read-only correction with the unchanged tree error = %v, want %v", err, run.ErrReadOnlyCorrection)
	}

	// The same refusal in memory: a read-only run whose candidate moved is
	// not a run this domain accepts.
	forged := r
	forged.Candidate = corrected
	forged.CandidateOrigin = run.CandidateCorrection
	forged.Corrections = 1
	if err := forged.Validate(); !errors.Is(err, run.ErrInvalidRun) {
		t.Fatalf("a read-only corrected candidate error = %v, want %v", err, run.ErrInvalidRun)
	}

	// The only exit from a failed read-only unit is a human decision.
	block := command(t, r, "key-block", run.CommandBlock)
	block.Reason = "a read-only review failed and only a human may act"
	blocked, _ := applied(t, r, block)
	if blocked.State != run.StateBlocked || blocked.BlockReason != block.Reason {
		t.Fatalf("read-only failure state = %s reason = %q, want %s and %q", blocked.State, blocked.BlockReason, run.StateBlocked, block.Reason)
	}
}

func TestADelegatedWriterNeedsANamedWriterReason(t *testing.T) {
	cases := []struct {
		name   string
		reason run.Reason
		role   run.Role
		want   error
	}{
		{name: "no reason", reason: "", role: run.RoleWorker, want: run.ErrWriterReasonRequired},
		{name: "mapping a writer", reason: run.ReasonMappingExploration, role: run.RoleWorker, want: run.ErrWriterReasonRequired},
		{name: "per-action a writer", reason: run.ReasonPerActionVerification, role: run.RoleWorker, want: run.ErrWriterReasonRequired},
		{name: "independent parallelism", reason: run.ReasonIndependentParallelism, role: run.RoleWorker},
		{name: "context backstop", reason: run.ReasonContextBackstop, role: run.RoleWorker},
		{name: "mapping an explorer", reason: run.ReasonMappingExploration, role: run.RoleExplorer},
		{name: "per-action a verifier", reason: run.ReasonPerActionVerification, role: run.RoleVerifier},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			routing := testRouting(t)
			mission := testMission(t)
			mission.Role = tc.role
			routing.Route.Reason = tc.reason
			routing.Route.Mission = &mission

			_, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing)
			if tc.want == nil {
				if err != nil {
					t.Fatalf("Authorize() error = %v, want none", err)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("Authorize() error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestSmallResumableWorkStaysInline(t *testing.T) {
	routing := testRouting(t)
	routing.Understood = true
	routing.ContainedRisk = true
	routing.Resumable = true
	routing.PendingDecision = false
	routing.Phase = run.PhaseClassify

	if _, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing); !errors.Is(err, run.ErrSmallWorkDelegated) {
		t.Fatalf("delegating small work error = %v, want %v", err, run.ErrSmallWorkDelegated)
	}

	routing.Route = run.Route{Kind: run.RouteInline, Trigger: "understood, contained and resumable"}
	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing)
	if err != nil {
		t.Fatalf("inline small run error = %v, want none", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	worker := workerAttempt(t, r, testMission(t))
	if _, _, err := r.Apply(dispatch(t, r, "key-worker", worker)); !errors.Is(err, run.ErrWriterReasonRequired) {
		t.Fatalf("inline worker dispatch error = %v, want %v", err, run.ErrWriterReasonRequired)
	}
}

func TestAPendingDecisionBlocksImplementation(t *testing.T) {
	routing := testRouting(t)
	routing.Phase = run.PhaseClassify
	routing.PendingDecision = true

	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing)
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	worker := pendingWorker(t, r)
	if _, _, err := r.Apply(dispatch(t, r, "key-worker", worker)); !errors.Is(err, run.ErrPendingDecision) {
		t.Fatalf("pending-decision worker dispatch error = %v, want %v", err, run.ErrPendingDecision)
	}

	routing.Phase = run.PhaseImplement
	if _, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing); !errors.Is(err, run.ErrPendingDecision) {
		t.Fatalf("Authorize() in implement with a pending decision error = %v, want %v", err, run.ErrPendingDecision)
	}
}

func TestATrackingPhaseIsRequiredWhenResumabilityFails(t *testing.T) {
	routing := testRouting(t)
	routing.Resumable = false
	routing.Phase = run.PhaseClassify

	if _, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing); !errors.Is(err, run.ErrTrackingRequired) {
		t.Fatalf("unresumable routing at classify error = %v, want %v", err, run.ErrTrackingRequired)
	}

	routing.Phase = run.PhaseTrack
	if _, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing); err != nil {
		t.Fatalf("unresumable routing at track error = %v, want none", err)
	}
}

func TestMissionValidationRejectsAnIncompleteOrUnsafeMission(t *testing.T) {
	cases := map[string]func(*run.Mission){
		"no surfaces":       func(m *run.Mission) { m.Surfaces = nil },
		"no commands":       func(m *run.Mission) { m.Commands = nil },
		"no skills":         func(m *run.Mission) { m.Skills = nil },
		"no return bound":   func(m *run.Mission) { m.ReturnBound = 0 },
		"absolute surface":  func(m *run.Mission) { m.Surfaces = []string{"/etc/passwd"} },
		"root surface":      func(m *run.Mission) { m.Surfaces = []string{"."} },
		"glob surface":      func(m *run.Mission) { m.Surfaces = []string{"internal/**"} },
		"traversal surface": func(m *run.Mission) { m.Surfaces = []string{"../outside"} },
		"bare skill name":   func(m *run.Mission) { m.Skills = []string{"tests"} },
		"unknown role":      func(m *run.Mission) { m.Role = "judge" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			mission := testMission(t)
			mutate(&mission)
			if err := mission.Validate(); !errors.Is(err, run.ErrInvalidMission) {
				t.Fatalf("Validate() error = %v, want %v", err, run.ErrInvalidMission)
			}
		})
	}
}

func TestADelegatedRouteCarriesAMission(t *testing.T) {
	routing := testRouting(t)
	routing.Route.Mission = nil
	if _, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing); !errors.Is(err, run.ErrInvalidMission) {
		t.Fatalf("delegation without a mission error = %v, want %v", err, run.ErrInvalidMission)
	}
}

// TestTheExportedRouteValidateIsTheOneDelegationContract: the CLI and the
// coordinator ask the same question of a route, so the validation is exported
// and it keeps the reason vocabulary, the trigger evidence and the mission
// rules in the domain. A refusal here is the contract, not a message.
func TestTheExportedRouteValidateIsTheOneDelegationContract(t *testing.T) {
	worker := testMission(t)
	reviewer := testMission(t)
	reviewer.Role = run.RoleReviewer
	explorer := testMission(t)
	explorer.Role = run.RoleExplorer
	escape := testMission(t)
	escape.Surfaces = []string{"../outside"}
	noBound := testMission(t)
	noBound.ReturnBound = 0

	cases := []struct {
		name  string
		route run.Route
		want  error
	}{
		{
			name:  "inline names its evidence",
			route: run.Route{Kind: run.RouteInline, Trigger: "one file, one reading"},
		},
		{
			name: "a delegated writer with a writer reason",
			route: run.Route{
				Kind:    run.RouteDelegated,
				Reason:  run.ReasonIndependentParallelism,
				Trigger: "two disjoint surfaces exceed one writer",
				Mission: &worker,
			},
		},
		{
			name: "mapping launches an explorer",
			route: run.Route{
				Kind:    run.RouteDelegated,
				Reason:  run.ReasonMappingExploration,
				Trigger: "the flow is not mapped yet",
				Mission: &explorer,
			},
		},
		{
			name: "per-action launches a reviewer",
			route: run.Route{
				Kind:    run.RouteDelegated,
				Reason:  run.ReasonPerActionVerification,
				Trigger: "the candidate owes an independent read",
				Mission: &reviewer,
			},
		},
		{
			name:  "an unknown kind",
			route: run.Route{Kind: "remote", Trigger: "somebody else runs it"},
			want:  run.ErrInvalidRouting,
		},
		{
			name:  "missing trigger evidence",
			route: run.Route{Kind: run.RouteInline},
			want:  run.ErrInvalidRouting,
		},
		{
			name:  "inline carries a reason",
			route: run.Route{Kind: run.RouteInline, Reason: run.ReasonMappingExploration, Trigger: "one file"},
			want:  run.ErrInvalidRouting,
		},
		{
			name:  "inline carries a mission",
			route: run.Route{Kind: run.RouteInline, Trigger: "one file", Mission: &worker},
			want:  run.ErrInvalidRouting,
		},
		{
			name:  "delegated without a mission",
			route: run.Route{Kind: run.RouteDelegated, Reason: run.ReasonIndependentParallelism, Trigger: "two writers"},
			want:  run.ErrInvalidMission,
		},
		{
			name: "a writer under a read-only reason",
			route: run.Route{
				Kind:    run.RouteDelegated,
				Reason:  run.ReasonMappingExploration,
				Trigger: "the flow needs mapping",
				Mission: &worker,
			},
			want: run.ErrWriterReasonRequired,
		},
		{
			name: "per-action does not launch a worker",
			route: run.Route{
				Kind:    run.RouteDelegated,
				Reason:  run.ReasonPerActionVerification,
				Trigger: "the candidate owes an independent read",
				Mission: &worker,
			},
			want: run.ErrWriterReasonRequired,
		},
		{
			name: "an unknown reason",
			route: run.Route{
				Kind:    run.RouteDelegated,
				Reason:  "because the file is big",
				Trigger: "the file is big",
				Mission: &explorer,
			},
			want: run.ErrInvalidRouting,
		},
		{
			name: "a mission surface that escapes",
			route: run.Route{
				Kind:    run.RouteDelegated,
				Reason:  run.ReasonIndependentParallelism,
				Trigger: "two disjoint surfaces",
				Mission: &escape,
			},
			want: run.ErrInvalidMission,
		},
		{
			name: "a mission without a return bound",
			route: run.Route{
				Kind:    run.RouteDelegated,
				Reason:  run.ReasonIndependentParallelism,
				Trigger: "two disjoint surfaces",
				Mission: &noBound,
			},
			want: run.ErrInvalidMission,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.route.Validate()
			if tc.want == nil {
				if err != nil {
					t.Fatalf("Validate() error = %v, want none", err)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("Validate() error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestMissionPermissionsAreDerivedFromTheRole(t *testing.T) {
	worker := (run.Mission{Role: run.RoleWorker}).Permissions()
	if !worker.MayEdit || !worker.MayRun || worker.MayDelegate || worker.ReadOnly {
		t.Fatalf("worker permissions = %+v, want edit and run, no delegation", worker)
	}
	for _, role := range []run.Role{run.RoleExplorer, run.RoleReviewer, run.RoleVerifier} {
		permissions := (run.Mission{Role: role}).Permissions()
		if permissions.MayEdit || !permissions.ReadOnly || !permissions.MayRun || permissions.MayDelegate {
			t.Fatalf("%s permissions = %+v, want read-only run, no edit, no delegation", role, permissions)
		}
	}
}

func TestReadOnlyRoleMissionsAreDerivedAndReadOnly(t *testing.T) {
	r := validatingRun(t)
	recorded := *r.Routing.Route.Mission

	for _, role := range []run.Role{run.RoleExplorer, run.RoleReviewer, run.RoleVerifier} {
		t.Run(string(role), func(t *testing.T) {
			mission := derivedMission(t, r, role)
			if mission.Role != role {
				t.Fatalf("mission role = %s, want %s", mission.Role, role)
			}
			permissions := mission.Permissions()
			if !permissions.ReadOnly || permissions.MayEdit || !permissions.MayRun || permissions.MayDelegate {
				t.Fatalf("%s mission permissions = %+v, want read-only run, no edit, no delegation", role, permissions)
			}
			if !slices.Equal(mission.Skills, recorded.Skills) || mission.ReturnBound != recorded.ReturnBound {
				t.Fatalf("%s mission skills/bound = %v/%d, want the recorded %v/%d", role, mission.Skills, mission.ReturnBound, recorded.Skills, recorded.ReturnBound)
			}
			for _, surface := range mission.Surfaces {
				if !slices.Contains(r.Authority.Surfaces, surface) {
					t.Fatalf("%s mission surface %q is outside the authority", role, surface)
				}
			}
			for _, command := range mission.Commands {
				if !slices.Contains(r.Authority.Commands, command) {
					t.Fatalf("%s mission command %q is outside the authority", role, command)
				}
			}
		})
	}

	worker := derivedMission(t, r, run.RoleWorker)
	if worker.Role != run.RoleWorker ||
		!slices.Equal(worker.Surfaces, recorded.Surfaces) ||
		!slices.Equal(worker.Commands, recorded.Commands) ||
		!slices.Equal(worker.Skills, recorded.Skills) ||
		worker.ReturnBound != recorded.ReturnBound {
		t.Fatalf("worker mission = %+v, want the recorded %+v", worker, recorded)
	}
	if permissions := worker.Permissions(); !permissions.MayEdit || permissions.ReadOnly {
		t.Fatalf("worker mission permissions = %+v, want edit rights", permissions)
	}
}

func TestAReadOnlyAttemptCannotCarryAWorkerMission(t *testing.T) {
	r := reviewingRun(t)
	workerMission := *r.Routing.Route.Mission

	rebound := pendingReviewer(t, r)
	rebound.Mission = workerMission
	if _, _, err := r.Apply(dispatch(t, r, "key-worker-mission", rebound)); !errors.Is(err, run.ErrInvalidAttempt) {
		t.Fatalf("reviewer with a worker mission error = %v, want %v", err, run.ErrInvalidAttempt)
	}

	widened := pendingReviewer(t, r)
	widened.Mission.Surfaces = []string{"docs/other.md"}
	if _, _, err := r.Apply(dispatch(t, r, "key-widened-mission", widened)); !errors.Is(err, run.ErrInvalidMission) {
		t.Fatalf("reviewer with a widened mission error = %v, want %v", err, run.ErrInvalidMission)
	}
}

func TestReviewAndVerifierStayOnTheCurrentCandidate(t *testing.T) {
	t.Run("reviewer dispatch on a foreign tree", func(t *testing.T) {
		r := reviewingRun(t)
		reviewer := pendingReviewer(t, r)
		reviewer.Candidate = run.Candidate{Base: r.Candidate.Base, Tree: fresh40}
		if _, _, err := r.Apply(dispatch(t, r, "key-foreign-reviewer", reviewer)); !errors.Is(err, run.ErrForeignCandidate) {
			t.Fatalf("foreign reviewer error = %v, want %v", err, run.ErrForeignCandidate)
		}
	})

	t.Run("reviewer settlement on a foreign tree", func(t *testing.T) {
		r := reviewingRun(t)
		reviewer := pendingReviewer(t, r)
		r, _ = applied(t, r, dispatch(t, r, "key-review-dispatch", reviewer))
		settled := settledFreezing(t, reviewer)
		settled.Candidate.Tree = fresh40
		// The output matches the foreign candidate, so only the settlement's
		// rebind guard can refuse it.
		settled.OutputTree = fresh40
		if _, _, err := r.Apply(settle(t, r, "key-foreign-reviewer-settle", settled)); !errors.Is(err, run.ErrInvalidAttempt) {
			t.Fatalf("foreign reviewer settlement error = %v, want %v", err, run.ErrInvalidAttempt)
		}
	})

	t.Run("failed verifier settlement on a foreign tree", func(t *testing.T) {
		r := validatingRun(t)
		verifier := pendingVerifier(t, r)
		r, _ = applied(t, r, dispatch(t, r, "key-validator-dispatch", verifier))
		failed := verifier
		failed.Outcome = run.OutcomeFailed
		failed.ObservedModel = "vendor/default"
		failed.Candidate.Tree = fresh40
		failed.OutputTree = fresh40
		failed.StartedAt = "2026-11-27T10:20:00Z"
		failed.FinishedAt = "2026-11-27T10:25:00Z"
		if _, _, err := r.Apply(settle(t, r, "key-foreign-verifier-settle", failed)); !errors.Is(err, run.ErrInvalidAttempt) {
			t.Fatalf("foreign failed verifier settlement error = %v, want %v", err, run.ErrInvalidAttempt)
		}
	})

	t.Run("verifier dispatch on a foreign tree", func(t *testing.T) {
		r := validatingRun(t)
		verifier := pendingVerifier(t, r)
		verifier.Candidate = run.Candidate{Base: r.Candidate.Base, Tree: fresh40}
		if _, _, err := r.Apply(dispatch(t, r, "key-foreign-verifier", verifier)); !errors.Is(err, run.ErrForeignCandidate) {
			t.Fatalf("foreign verifier error = %v, want %v", err, run.ErrForeignCandidate)
		}
	})

	t.Run("failed verifier moves the tree", func(t *testing.T) {
		r := validatingRun(t)
		verifier := pendingVerifier(t, r)
		r, _ = applied(t, r, dispatch(t, r, "key-validator-dispatch", verifier))
		failed := verifier
		failed.Outcome = run.OutcomeFailed
		failed.ObservedModel = "vendor/default"
		failed.OutputTree = fresh40
		failed.StartedAt = "2026-11-27T10:20:00Z"
		failed.FinishedAt = "2026-11-27T10:25:00Z"
		if _, _, err := r.Apply(settle(t, r, "key-foreign-verifier-settle", failed)); !errors.Is(err, run.ErrInvalidAttempt) {
			t.Fatalf("failed verifier with a foreign tree error = %v, want %v", err, run.ErrInvalidAttempt)
		}
	})
}

func TestACandidateComesFromAWorkerOrACorrection(t *testing.T) {
	worked := workedRun(t)
	if worked.Candidate.Tree != other40 {
		t.Fatalf("candidate = %q, want the worker output %q", worked.Candidate.Tree, other40)
	}
	if worked.CandidateOrigin != run.CandidateWorker {
		t.Fatalf("candidate origin = %q, want %q", worked.CandidateOrigin, run.CandidateWorker)
	}

	forged := worked
	forged.Candidate.Tree = fresh40
	if err := forged.Validate(); !errors.Is(err, run.ErrInvalidRun) {
		t.Fatalf("a forged worker candidate error = %v, want %v", err, run.ErrInvalidRun)
	}

	corrected := correctionRequiredRun(t)
	cmd := command(t, corrected, "key-correct", run.CommandCorrect)
	candidate := run.Candidate{Base: corrected.Candidate.Base, Tree: fresh40}
	cmd.Candidate = &candidate
	corrected, _ = applied(t, corrected, cmd)
	if corrected.CandidateOrigin != run.CandidateCorrection {
		t.Fatalf("corrected origin = %q, want %q", corrected.CandidateOrigin, run.CandidateCorrection)
	}
	if corrected.Candidate != candidate {
		t.Fatalf("corrected candidate = %v, want %v", corrected.Candidate, candidate)
	}

	unexplained := correctionRequiredRun(t)
	unexplained.Candidate = run.Candidate{Base: unexplained.Candidate.Base, Tree: fresh40}
	if err := unexplained.Validate(); !errors.Is(err, run.ErrInvalidRun) {
		t.Fatalf("a candidate with no provenance error = %v, want %v", err, run.ErrInvalidRun)
	}
}

func TestAMissionCannotExceedTheAuthority(t *testing.T) {
	cases := map[string]func(*run.Mission){
		"unauthorized surface": func(m *run.Mission) { m.Surfaces = []string{"internal/domain/run/routing.go"} },
		"unauthorized command": func(m *run.Mission) { m.Commands = []string{"go test ./..."} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			routing := testRouting(t)
			mutate(routing.Route.Mission)
			if _, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing); !errors.Is(err, run.ErrMissionOutsideAuthority) {
				t.Fatalf("Authorize() error = %v, want %v", err, run.ErrMissionOutsideAuthority)
			}
		})
	}
}

func TestAReadOnlyRunCanReviewAndVerify(t *testing.T) {
	authority := testAuthority(t)
	authority.Mode = run.ModeReadOnly

	t.Run("review then verify", func(t *testing.T) {
		r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, routingFor(t, run.ReasonPerActionVerification, run.RoleReviewer))
		if err != nil {
			t.Fatalf("Authorize() error = %v", err)
		}
		r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

		reviewer := pendingReviewer(t, r)
		r, _ = applied(t, r, dispatch(t, r, "key-review-dispatch", reviewer))
		if r.State != run.StateReviewing {
			t.Fatalf("state after reviewer dispatch = %s, want %s", r.State, run.StateReviewing)
		}
		r, _ = applied(t, r, settle(t, r, "key-review-settle", settledFreezing(t, reviewer)))
		if r.State != run.StateValidating {
			t.Fatalf("state after review = %s, want %s", r.State, run.StateValidating)
		}

		verifier := pendingVerifier(t, r)
		r, _ = applied(t, r, dispatch(t, r, "key-validator-dispatch", verifier))
		r, _ = applied(t, r, settle(t, r, "key-validator-settle", settledFreezing(t, verifier)))
		if r.State != run.StateReady {
			t.Fatalf("state after verification = %s, want %s", r.State, run.StateReady)
		}
	})

	t.Run("verifier from planned", func(t *testing.T) {
		r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, routingFor(t, run.ReasonPerActionVerification, run.RoleVerifier))
		if err != nil {
			t.Fatalf("Authorize() error = %v", err)
		}
		r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

		verifier := pendingVerifier(t, r)
		r, _ = applied(t, r, dispatch(t, r, "key-validator-dispatch", verifier))
		if r.State != run.StateValidating {
			t.Fatalf("state after verifier dispatch = %s, want %s", r.State, run.StateValidating)
		}
		r, _ = applied(t, r, settle(t, r, "key-validator-settle", settledFreezing(t, verifier)))
		if r.State != run.StateReady {
			t.Fatalf("state after verification = %s, want %s", r.State, run.StateReady)
		}
	})
}

// plannedExplorerRun is the read-only mapping run after its explorer settled:
// the state from which the route is re-classified.
func plannedExplorerRun(t *testing.T) run.Run {
	t.Helper()
	authority := testAuthority(t)
	authority.Mode = run.ModeReadOnly
	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, routingFor(t, run.ReasonMappingExploration, run.RoleExplorer))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	explorer := pendingExplorer(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-explore-dispatch", explorer))
	r, _ = applied(t, r, settle(t, r, "key-explore-settle", settledFreezing(t, explorer)))
	return r
}

func reclassify(t *testing.T, r run.Run, key string, routing run.Routing) run.Command {
	t.Helper()
	cmd := command(t, r, key, run.CommandReclassify)
	cmd.Routing = &routing
	return cmd
}

func TestAnExplorerReclassifiesFromMapping(t *testing.T) {
	r := plannedExplorerRun(t)
	if r.State != run.StatePlanned {
		t.Fatalf("state after the explorer settled = %s, want %s", r.State, run.StatePlanned)
	}

	inline := inlineRouting(t)
	r, event := applied(t, r, reclassify(t, r, "key-reclassify", inline))
	if r.Routing.Route.Kind != run.RouteInline {
		t.Fatalf("route after re-classification = %s, want %s", r.Routing.Route.Kind, run.RouteInline)
	}
	if r.State != run.StatePlanned {
		t.Fatalf("state after re-classification = %s, want %s", r.State, run.StatePlanned)
	}
	if event.Routing == nil || event.Routing.Route.Kind != run.RouteInline {
		t.Fatalf("event routing = %+v, want the inline route", event.Routing)
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("re-classified run is invalid: %v", err)
	}
	if _, _, err := r.Apply(reclassify(t, r, "key-reclassify", inline)); !errors.Is(err, run.ErrDuplicateKey) {
		t.Fatalf("replayed re-classification error = %v, want %v", err, run.ErrDuplicateKey)
	}

	candidate := r.Candidate
	finish := command(t, r, "key-inline", run.CommandFinishInline)
	finish.Candidate = &candidate
	r, _ = applied(t, r, finish)
	if r.State != run.StateReady {
		t.Fatalf("state after the inline finish = %s, want %s", r.State, run.StateReady)
	}
}

func TestAReclassificationIsRefusedOutsidePlannedOrWithAPendingAttempt(t *testing.T) {
	t.Run("pending attempt", func(t *testing.T) {
		r := plannedExplorerRun(t)
		explorer := pendingExplorer(t, r)
		explorer.ID = testAttemptID(t, 15)
		explorer.Grant = testGrant(t, 25)
		explorer.Session = "ses_explore_2"
		r, _ = applied(t, r, dispatch(t, r, "key-explore-dispatch-2", explorer))
		if r.State != run.StatePlanned {
			t.Fatalf("state with a pending explorer = %s, want %s", r.State, run.StatePlanned)
		}
		inline := inlineRouting(t)
		if _, _, err := r.Apply(reclassify(t, r, "key-reclassify", inline)); !errors.Is(err, run.ErrAttemptPending) {
			t.Fatalf("re-classification with a pending attempt error = %v, want %v", err, run.ErrAttemptPending)
		}
	})

	t.Run("reviewing", func(t *testing.T) {
		r := reviewingRun(t)
		inline := inlineRouting(t)
		if _, _, err := r.Apply(reclassify(t, r, "key-reclassify", inline)); !errors.Is(err, run.ErrIllegalTransition) {
			t.Fatalf("re-classification from %s error = %v, want %v", r.State, err, run.ErrIllegalTransition)
		}
	})

	t.Run("outside the authority", func(t *testing.T) {
		r := plannedExplorerRun(t)
		widened := testRouting(t)
		mission := testMission(t)
		mission.Role = run.RoleExplorer
		mission.Surfaces = []string{"docs/other.md"}
		widened.Route.Reason = run.ReasonMappingExploration
		widened.Route.Mission = &mission
		if _, _, err := r.Apply(reclassify(t, r, "key-reclassify", widened)); !errors.Is(err, run.ErrMissionOutsideAuthority) {
			t.Fatalf("re-classification outside the authority error = %v, want %v", err, run.ErrMissionOutsideAuthority)
		}
	})
}

func TestAnExplorerSettlesBackToPlanned(t *testing.T) {
	authority := testAuthority(t)
	authority.Mode = run.ModeReadOnly
	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, routingFor(t, run.ReasonMappingExploration, run.RoleExplorer))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	explorer := pendingExplorer(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-explore-dispatch", explorer))
	if r.State != run.StatePlanned {
		t.Fatalf("state after explorer dispatch = %s, want %s", r.State, run.StatePlanned)
	}
	r, _ = applied(t, r, settle(t, r, "key-explore-settle", settledFreezing(t, explorer)))
	if r.State != run.StatePlanned {
		t.Fatalf("state after explorer settlement = %s, want %s for re-classification", r.State, run.StatePlanned)
	}
}

func TestAFailedReviewMustNameTheTreeItRead(t *testing.T) {
	r := reviewingRun(t)
	reviewer := pendingReviewer(t, r)
	r, _ = applied(t, r, dispatch(t, r, "key-review-dispatch", reviewer))
	failed := reviewer
	failed.Outcome = run.OutcomeFailed
	failed.ObservedModel = "vendor/default"
	failed.StartedAt = "2026-11-27T10:30:00Z"
	failed.FinishedAt = "2026-11-27T10:35:00Z"
	// No OutputTree: a failed reviewer still must name the tree it read.
	if _, _, err := r.Apply(settle(t, r, "key-review-settle", failed)); !errors.Is(err, run.ErrInvalidAttempt) {
		t.Fatalf("failed review without a tree error = %v, want %v", err, run.ErrInvalidAttempt)
	}
}

func TestTwoAttemptsCannotShareAGrantOrSession(t *testing.T) {
	t.Run("grant", func(t *testing.T) {
		r := reviewingRun(t)
		reviewer := pendingReviewer(t, r)
		reviewer.Grant = r.Attempts[0].Grant
		if _, _, err := r.Apply(dispatch(t, r, "key-shared-grant", reviewer)); !errors.Is(err, run.ErrDuplicateGrant) {
			t.Fatalf("shared grant error = %v, want %v", err, run.ErrDuplicateGrant)
		}
	})
	t.Run("session", func(t *testing.T) {
		r := reviewingRun(t)
		reviewer := pendingReviewer(t, r)
		reviewer.Session = r.Attempts[0].Session
		if _, _, err := r.Apply(dispatch(t, r, "key-shared-session", reviewer)); !errors.Is(err, run.ErrDuplicateSession) {
			t.Fatalf("shared session error = %v, want %v", err, run.ErrDuplicateSession)
		}
	})
}

func TestASettlementCannotRebindTheAttempt(t *testing.T) {
	base := func(t *testing.T) (run.Run, run.Attempt) {
		t.Helper()
		r := reviewingRun(t)
		reviewer := pendingReviewer(t, r)
		reviewer.PlannedModel = "vendor/reviewer"
		r, _ = applied(t, r, dispatch(t, r, "key-review-dispatch", reviewer))
		return r, reviewer
	}

	cases := map[string]func(*testing.T, *run.Attempt){
		"grant":         func(t *testing.T, a *run.Attempt) { a.Grant = testGrant(t, 31) },
		"session":       func(t *testing.T, a *run.Attempt) { a.Session = "ses_review_other" },
		"runtime":       func(t *testing.T, a *run.Attempt) { a.Runtime = "claude" },
		"planned model": func(t *testing.T, a *run.Attempt) { a.PlannedModel = "vendor/other" },
		"mission":       func(t *testing.T, a *run.Attempt) { a.Mission.Surfaces = []string{"internal/domain/run/run.go"} },
		"candidate": func(t *testing.T, a *run.Attempt) {
			a.Candidate.Tree = fresh40
			a.OutputTree = fresh40
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			r, reviewer := base(t)
			settled := settledFreezing(t, reviewer)
			mutate(t, &settled)
			if _, _, err := r.Apply(settle(t, r, "key-review-settle", settled)); !errors.Is(err, run.ErrInvalidAttempt) {
				t.Fatalf("rebound %s error = %v, want %v", name, err, run.ErrInvalidAttempt)
			}
		})
	}

	t.Run("control", func(t *testing.T) {
		r, reviewer := base(t)
		if _, _, err := r.Apply(settle(t, r, "key-review-settle", settledFreezing(t, reviewer))); err != nil {
			t.Fatalf("the unchanged settlement error = %v, want none", err)
		}
	})
}

func TestABlockedRunKeepsItsReason(t *testing.T) {
	r := newRun(t)
	cmd := command(t, r, "key-block", run.CommandBlock)
	cmd.Reason = "a human must decide the route"

	blocked, event := applied(t, r, cmd)
	if blocked.BlockReason != cmd.Reason {
		t.Fatalf("block reason = %q, want %q", blocked.BlockReason, cmd.Reason)
	}
	if event.Reason != cmd.Reason {
		t.Fatalf("event reason = %q, want %q", event.Reason, cmd.Reason)
	}
	if err := blocked.Validate(); err != nil {
		t.Fatalf("blocked run is invalid: %v", err)
	}

	blocked.BlockReason = ""
	if err := blocked.Validate(); !errors.Is(err, run.ErrInvalidRun) {
		t.Fatalf("blocked run without a reason error = %v, want %v", err, run.ErrInvalidRun)
	}
}

func TestAnInlineChangeCompletesAtReady(t *testing.T) {
	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), inlineRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	candidate := run.Candidate{Base: r.Candidate.Base, Tree: other40}
	cmd := command(t, r, "key-inline", run.CommandFinishInline)
	cmd.Candidate = &candidate
	r, _ = applied(t, r, cmd)

	if r.State != run.StateReady {
		t.Fatalf("state = %s, want %s", r.State, run.StateReady)
	}
	if r.Candidate != candidate {
		t.Fatalf("candidate = %v, want the inline candidate %v", r.Candidate, candidate)
	}
	if r.CandidateOrigin != run.CandidateInline {
		t.Fatalf("candidate origin = %q, want %q", r.CandidateOrigin, run.CandidateInline)
	}
	if len(r.Attempts) != 0 {
		t.Fatalf("attempts = %d, want none for inline work", len(r.Attempts))
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("inline ready run is invalid: %v", err)
	}
}

func TestAnInlineReadOnlyRunKeepsTheAuthorizedCandidate(t *testing.T) {
	authority := testAuthority(t)
	authority.Mode = run.ModeReadOnly

	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, inlineRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	candidate := r.Candidate
	cmd := command(t, r, "key-inline", run.CommandFinishInline)
	cmd.Candidate = &candidate
	r, _ = applied(t, r, cmd)

	if r.State != run.StateReady {
		t.Fatalf("state = %s, want %s", r.State, run.StateReady)
	}
	if r.Candidate != authority.Candidate {
		t.Fatalf("candidate = %v, want the authorized %v", r.Candidate, authority.Candidate)
	}
	if r.CandidateOrigin != run.CandidateInline {
		t.Fatalf("candidate origin = %q, want %q", r.CandidateOrigin, run.CandidateInline)
	}
	if len(r.Attempts) != 0 {
		t.Fatalf("attempts = %d, want none for read-only inline work", len(r.Attempts))
	}

	foreign, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), authority, inlineRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	foreign, _ = applied(t, foreign, command(t, foreign, "key-plan", run.CommandPlan))
	written := run.Candidate{Base: foreign.Candidate.Base, Tree: other40}
	foreignCmd := command(t, foreign, "key-inline-foreign", run.CommandFinishInline)
	foreignCmd.Candidate = &written
	if _, _, err := foreign.Apply(foreignCmd); !errors.Is(err, run.ErrForeignCandidate) {
		t.Fatalf("read-only inline write error = %v, want %v", err, run.ErrForeignCandidate)
	}
}

func TestAnInlineFinishNeedsTheAuthorizedBase(t *testing.T) {
	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), inlineRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	candidate := run.Candidate{Base: strings.Repeat("5", 40), Tree: other40}
	cmd := command(t, r, "key-inline", run.CommandFinishInline)
	cmd.Candidate = &candidate
	if _, _, err := r.Apply(cmd); !errors.Is(err, run.ErrForeignCandidate) {
		t.Fatalf("inline finish on another base error = %v, want %v", err, run.ErrForeignCandidate)
	}
}

func TestADelegatedReadyNeedsAVerifier(t *testing.T) {
	r := validatingRun(t)
	r.State = run.StateReady
	if err := r.Validate(); !errors.Is(err, run.ErrInvalidRun) {
		t.Fatalf("delegated ready without a verifier error = %v, want %v", err, run.ErrInvalidRun)
	}
}

func TestAnInlineFinishIsOnlyForInlinePlanned(t *testing.T) {
	delegated := newRun(t)
	delegated, _ = applied(t, delegated, command(t, delegated, "key-plan", run.CommandPlan))
	candidate := run.Candidate{Base: delegated.Candidate.Base, Tree: other40}
	cmd := command(t, delegated, "key-inline", run.CommandFinishInline)
	cmd.Candidate = &candidate
	if _, _, err := delegated.Apply(cmd); !errors.Is(err, run.ErrIllegalTransition) {
		t.Fatalf("delegated inline finish error = %v, want %v", err, run.ErrIllegalTransition)
	}

	inline, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), inlineRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	early := command(t, inline, "key-inline", run.CommandFinishInline)
	early.Candidate = &candidate
	if _, _, err := inline.Apply(early); !errors.Is(err, run.ErrIllegalTransition) {
		t.Fatalf("inline finish before plan error = %v, want %v", err, run.ErrIllegalTransition)
	}
}

// readyInlineRun reaches Ready through finish-inline at the classify phase, so
// a pending decision can be forged onto it without the routing phase refusing
// it first: the refusal has to come from the Ready state itself.
func readyInlineRun(t *testing.T) run.Run {
	t.Helper()
	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), inlineRouting(t))
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
	candidate := run.Candidate{Base: r.Candidate.Base, Tree: other40}
	cmd := command(t, r, "key-inline", run.CommandFinishInline)
	cmd.Candidate = &candidate
	r, _ = applied(t, r, cmd)
	if r.State != run.StateReady {
		t.Fatalf("inline state = %s, want %s", r.State, run.StateReady)
	}
	return r
}

func TestAnInlineFinishWithAPendingDecisionIsRefused(t *testing.T) {
	routing := inlineRouting(t)
	routing.PendingDecision = true

	r, err := run.Authorize(testRunID(t, 1), testStepID(t, 2), testAuthority(t), routing)
	if err != nil {
		t.Fatalf("Authorize() error = %v", err)
	}
	r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))

	candidate := run.Candidate{Base: r.Candidate.Base, Tree: other40}
	cmd := command(t, r, "key-inline", run.CommandFinishInline)
	cmd.Candidate = &candidate
	if _, _, err := r.Apply(cmd); !errors.Is(err, run.ErrPendingDecision) {
		t.Fatalf("inline finish with a pending decision error = %v, want %v", err, run.ErrPendingDecision)
	}
}

func TestAReadyRunWithAPendingDecisionIsRefused(t *testing.T) {
	r := readyInlineRun(t)
	r.Routing.PendingDecision = true
	if err := r.Validate(); !errors.Is(err, run.ErrInvalidRun) || !errors.Is(err, run.ErrPendingDecision) {
		t.Fatalf("ready run with a pending decision error = %v, want %v and %v", err, run.ErrInvalidRun, run.ErrPendingDecision)
	}
}

func TestAPendingDispatchValidatesTheStartInstant(t *testing.T) {
	refused := map[string]string{
		"offset zone":  "2026-11-27T10:00:00+02:00",
		"nanoseconds":  "2026-11-27T10:00:00.500Z",
		"space":        "2026-11-27 10:00:00Z",
		"no zone":      "2026-11-27T10:00:00",
		"trailing dot": "2026-11-27T10:00:00.Z",
	}
	for name, startedAt := range refused {
		t.Run(name, func(t *testing.T) {
			r := newRun(t)
			r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
			worker := pendingWorker(t, r)
			worker.StartedAt = startedAt
			if _, _, err := r.Apply(dispatch(t, r, "key-worker", worker)); !errors.Is(err, run.ErrInvalidAttempt) {
				t.Fatalf("dispatch with started_at %q error = %v, want %v", startedAt, err, run.ErrInvalidAttempt)
			}
		})
	}

	accepted := map[string]string{
		"empty":     "",
		"canonical": "2026-11-27T10:00:00Z",
	}
	for name, startedAt := range accepted {
		t.Run(name, func(t *testing.T) {
			r := newRun(t)
			r, _ = applied(t, r, command(t, r, "key-plan", run.CommandPlan))
			worker := pendingWorker(t, r)
			worker.StartedAt = startedAt
			next, _ := applied(t, r, dispatch(t, r, "key-worker", worker))
			if len(next.Attempts) != 1 || next.Attempts[0].StartedAt != startedAt {
				t.Fatalf("dispatched attempts = %+v, want one with started_at %q", next.Attempts, startedAt)
			}
		})
	}
}

func TestADispatchSettleOrCorrectionCommandRefusesAReason(t *testing.T) {
	planned := newRun(t)
	planned, _ = applied(t, planned, command(t, planned, "key-plan", run.CommandPlan))
	dispatchCmd := dispatch(t, planned, "key-dispatch", pendingWorker(t, planned))
	dispatchCmd.Reason = "a reason only a block records"

	running := newRun(t)
	running, _ = applied(t, running, command(t, running, "key-plan", run.CommandPlan))
	worker := pendingWorker(t, running)
	running, _ = applied(t, running, dispatch(t, running, "key-worker", worker))
	settleCmd := settle(t, running, "key-settle", settledWorker(t, running, worker))
	settleCmd.Reason = "a reason only a block records"

	correction := correctionRequiredRun(t)
	candidate := run.Candidate{Base: correction.Candidate.Base, Tree: other40}
	correctCmd := command(t, correction, "key-correct", run.CommandCorrect)
	correctCmd.Candidate = &candidate
	correctCmd.Reason = "a reason only a block records"

	cases := map[string]struct {
		r   run.Run
		cmd run.Command
	}{
		"dispatch": {r: planned, cmd: dispatchCmd},
		"settle":   {r: running, cmd: settleCmd},
		"correct":  {r: correction, cmd: correctCmd},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, err := tc.r.Apply(tc.cmd); !errors.Is(err, run.ErrInvalidCommand) {
				t.Fatalf("%s with a reason error = %v, want %v", tc.cmd.Kind, err, run.ErrInvalidCommand)
			}
		})
	}
}
