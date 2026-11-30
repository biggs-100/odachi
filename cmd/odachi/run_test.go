package main

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/app/runview"
	"github.com/biggs-100/odachi/internal/app/start"
	rundomain "github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

const (
	journalBase = "1111111111111111111111111111111111111111"
	journalTree = "2222222222222222222222222222222222222222"
)

// journalRunID is one canonical identity: the first and last byte are non-zero,
// so it is a present 256-bit value with a stable spelling.
func journalRunID(seed byte) rundomain.RunID {
	var id rundomain.RunID
	id[0], id[31] = seed, seed
	return id
}

func journalStepID(seed byte) rundomain.StepID {
	var id rundomain.StepID
	id[0], id[31] = seed, seed
	return id
}

func journalKey(t *testing.T, value string) rundomain.IdempotencyKey {
	t.Helper()
	key, err := rundomain.ParseIdempotencyKey(value)
	if err != nil {
		t.Fatalf("idempotency key %q is invalid: %v", value, err)
	}
	return key
}

// journalAuthority is the human's authorization the seeded run holds.
func journalAuthority(t *testing.T) rundomain.Authority {
	t.Helper()
	digest, err := rundomain.ParseDigest(strings.Repeat("a", 64))
	if err != nil {
		t.Fatalf("task digest is invalid: %v", err)
	}
	return rundomain.Authority{
		Mode:      rundomain.ModeChange,
		Task:      rundomain.Task{Path: "odd/tasks/0366-run-coordinator-runtime.md", Digest: digest, Step: "T9", Requirement: "R1"},
		Candidate: rundomain.Candidate{Base: journalBase, Tree: journalTree},
		Surfaces:  []string{"cmd/odachi/rundomain.go"},
		Commands:  []string{"go test ./cmd/odachi"},
		Policy:    rundomain.Revision(3),
		Timeout:   30 * time.Minute,
	}
}

// journalRouting is a delegated writer route in the implement phase.
func journalRouting() rundomain.Routing {
	return rundomain.Routing{
		Phase:     rundomain.PhaseImplement,
		Evidence:  rundomain.Evidence{Calls: 1, Lookups: 2, Output: 3000, Context: 9000},
		Resumable: true,
		Risks:     []rundomain.Risk{rundomain.RiskConcurrency},
		Route: rundomain.Route{
			Kind:    rundomain.RouteDelegated,
			Reason:  rundomain.ReasonContextBackstop,
			Trigger: "T9 exceeds the inline evidence budget",
			Mission: &rundomain.Mission{
				Role:        rundomain.RoleWorker,
				Surfaces:    []string{"cmd/odachi/rundomain.go"},
				Commands:    []string{"go test ./cmd/odachi"},
				Skills:      []string{".agents/skills/tests/SKILL.md"},
				ReturnBound: 2200,
			},
		},
	}
}

// journalRoot resolves the same runs root the CLI reads.
func journalRoot(t *testing.T, dir string) string {
	t.Helper()
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatalf("store.Root() error = %v", err)
	}
	return store.Path(root, store.Runs)
}

// seedPlannedJournal writes a real journal under a temp repository: the
// authorization, then the plan command, so the tail is revision 2.
func seedPlannedJournal(t *testing.T) (string, rundomain.RunID) {
	t.Helper()
	dir := t.TempDir()
	initRepo(t, dir)
	runsRoot := journalRoot(t, dir)
	id := journalRunID(1)
	if _, err := runstore.Start(runsRoot, id, journalStepID(2), journalAuthority(t), journalRouting()); err != nil {
		t.Fatalf("runstore.Start() error = %v", err)
	}
	latest, err := runstore.Latest(runsRoot, id)
	if err != nil {
		t.Fatalf("runstore.Latest() error = %v", err)
	}
	cmd := rundomain.Command{RunID: id, Expected: latest.Revision, Key: journalKey(t, "plan-1"), Kind: rundomain.CommandPlan}
	if _, _, err := runstore.Apply(runsRoot, cmd); err != nil {
		t.Fatalf("runstore.Apply(plan) error = %v", err)
	}
	return dir, id
}

// seedBlockedJournal appends a block to the planned run, so the tail is
// revision 3 and carries the reason a human reads.
func seedBlockedJournal(t *testing.T) (string, rundomain.RunID, string) {
	t.Helper()
	dir, id := seedPlannedJournal(t)
	runsRoot := journalRoot(t, dir)
	latest, err := runstore.Latest(runsRoot, id)
	if err != nil {
		t.Fatalf("runstore.Latest() error = %v", err)
	}
	reason := "the journal cannot continue"
	cmd := rundomain.Command{RunID: id, Expected: latest.Revision, Key: journalKey(t, "block-1"), Kind: rundomain.CommandBlock, Reason: reason}
	if _, _, err := runstore.Apply(runsRoot, cmd); err != nil {
		t.Fatalf("runstore.Apply(block) error = %v", err)
	}
	return dir, id, reason
}

func TestRunStatusJSONShowsTheProvenJournal(t *testing.T) {
	dir, id := seedPlannedJournal(t)

	code, stdout, stderr := runDir(t, dir, []string{"run", "status", "--run", id.String(), "--json"}, "")
	if code != start.CodeOK {
		t.Fatalf("code = %d, want %d; stderr = %s", code, start.CodeOK, stderr)
	}

	var payload struct {
		Code   int                `json:"code"`
		Status runview.StatusView `json:"status"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("status is not one JSON object: %v\n%s", err, stdout)
	}
	if payload.Code != start.CodeOK {
		t.Fatalf("payload code = %d, want %d", payload.Code, start.CodeOK)
	}

	view := payload.Status
	if view.RunID != id.String() {
		t.Errorf("run_id = %q, want %q", view.RunID, id.String())
	}
	if view.Step != journalStepID(2).String() {
		t.Errorf("step = %q, want %q", view.Step, journalStepID(2).String())
	}
	if view.State != "planned" || view.Revision != 2 || view.ExpectedRevision != 2 {
		t.Errorf("state/revision = %s %d/%d, want planned 2/2", view.State, view.Revision, view.ExpectedRevision)
	}
	if view.Authorization.Task.Digest != strings.Repeat("a", 64) {
		t.Errorf("task digest = %q", view.Authorization.Task.Digest)
	}
	if view.Authorization.Policy != 3 {
		t.Errorf("policy = %d, want 3", view.Authorization.Policy)
	}
	if view.Candidate.Tree != journalTree {
		t.Errorf("candidate tree = %q, want %q", view.Candidate.Tree, journalTree)
	}
	if view.Routing.Phase != "implement" || view.Routing.Route.Kind != "delegated" || view.Routing.Route.Reason != "context-backstop" {
		t.Errorf("routing = phase %q route %q reason %q", view.Routing.Phase, view.Routing.Route.Kind, view.Routing.Route.Reason)
	}
}

func TestRunStatusHumanNamesTheCompactFacts(t *testing.T) {
	dir, id, reason := seedBlockedJournal(t)

	code, stdout, stderr := runDir(t, dir, []string{"run", "status", "--run", id.String()}, "")
	if code != start.CodeOK {
		t.Fatalf("code = %d, want %d; stderr = %s", code, start.CodeOK, stderr)
	}
	for _, want := range []string{
		"state: blocked",
		"revision 3",
		"candidate: " + journalTree,
		"phase: implement",
		"route: delegated",
		"pending decision: no",
		"block reason: " + reason,
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the human status does not name %q:\n%s", want, stdout)
		}
	}
}

func TestRunNextNamesOneExactCommandWithoutMutating(t *testing.T) {
	dir, id := seedPlannedJournal(t)
	runsRoot := journalRoot(t, dir)
	before := tree(t, runsRoot)

	code, stdout, stderr := runDir(t, dir, []string{"run", "next", "--run", id.String(), "--json"}, "")
	if code != start.CodeOK {
		t.Fatalf("code = %d, want %d; stderr = %s", code, start.CodeOK, stderr)
	}

	var payload struct {
		Code int              `json:"code"`
		Next runview.NextView `json:"next"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("next is not one JSON object: %v\n%s", err, stdout)
	}

	want := "odachi run dispatch --run " + id.String() + " --expected 2 --key dispatch-2 --role worker"
	if payload.Next.Action != "dispatch" {
		t.Errorf("action = %q, want dispatch", payload.Next.Action)
	}
	if payload.Next.Command != want {
		t.Errorf("command = %q, want %q", payload.Next.Command, want)
	}
	if payload.Next.Description == "" {
		t.Error("next names no description")
	}
	if payload.Next.Exit != 0 {
		t.Errorf("exit = %d, want 0", payload.Next.Exit)
	}

	if after := tree(t, runsRoot); !maps.Equal(after, before) {
		t.Fatalf("next moved the journal:\nbefore %v\nafter  %v", before, after)
	}
}

func TestRunNextHumanPrintsActionCommandAndDescription(t *testing.T) {
	dir, id := seedPlannedJournal(t)
	want := "odachi run dispatch --run " + id.String() + " --expected 2 --key dispatch-2 --role worker"

	code, stdout, stderr := runDir(t, dir, []string{"run", "next", "--run", id.String()}, "")
	if code != start.CodeOK {
		t.Fatalf("code = %d, want %d; stderr = %s", code, start.CodeOK, stderr)
	}
	for _, fragment := range []string{"action: dispatch", "command: " + want, "dispatch the delegated worker"} {
		if !strings.Contains(stdout, fragment) {
			t.Errorf("the human next does not name %q:\n%s", fragment, stdout)
		}
	}
}

func TestRunEventsPrintsTheCountAndOrder(t *testing.T) {
	dir, id, _ := seedBlockedJournal(t)

	code, stdout, stderr := runDir(t, dir, []string{"run", "events", "--run", id.String(), "--json"}, "")
	if code != start.CodeOK {
		t.Fatalf("code = %d, want %d; stderr = %s", code, start.CodeOK, stderr)
	}

	var payload struct {
		Code   int                `json:"code"`
		Events runview.EventsView `json:"events"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("events is not one JSON object: %v\n%s", err, stdout)
	}
	if payload.Events.Count != 2 || len(payload.Events.Events) != 2 {
		t.Fatalf("events = count %d len %d, want 2/2", payload.Events.Count, len(payload.Events.Events))
	}
	wantKeys := []string{"plan-1", "block-1"}
	for i, event := range payload.Events.Events {
		if event.Sequence != uint64(i)+2 {
			t.Errorf("event %d sequence = %d, want %d", i, event.Sequence, i+2)
		}
		if event.Key != wantKeys[i] {
			t.Errorf("event %d key = %q, want %q", i, event.Key, wantKeys[i])
		}
	}

	code, human, stderr := runDir(t, dir, []string{"run", "events", "--run", id.String()}, "")
	if code != start.CodeOK {
		t.Fatalf("human code = %d; stderr = %s", code, stderr)
	}
	for _, want := range []string{"events: 2", "#2 plan", "#3 block"} {
		if !strings.Contains(human, want) {
			t.Errorf("the human events does not name %q:\n%s", want, human)
		}
	}
}

func TestRunRefusesWithoutTheRunFlag(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)

	code, stdout, stderr := runDir(t, dir, []string{"run", "status"}, "")
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want %d", code, start.CodeBlocked)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	for _, want := range []string{"--run", journalRoot(t, dir)} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, stderr)
		}
	}
}

func TestRunRefusesAMalformedRunID(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)

	code, stdout, stderr := runDir(t, dir, []string{"run", "status", "--run", "not-an-id"}, "")
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want %d", code, start.CodeBlocked)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	if !strings.Contains(stderr, "--run") {
		t.Errorf("the refusal does not name --run:\n%s", stderr)
	}
}

func TestRunRefusesAnUnknownAction(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)

	code, stdout, stderr := runDir(t, dir, []string{"run", "frobnicate"}, "")
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want %d", code, start.CodeBlocked)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	if !strings.Contains(stderr, "usage: odachi run <status|next|events|dispatch> --run <id> [--json]") {
		t.Errorf("the refusal does not carry the usage line:\n%s", stderr)
	}
}

// runCommandAction reads the action token a printed command names, so the
// vocabulary is derived from the producer instead of repeated by hand.
func runCommandAction(t *testing.T, command string) string {
	t.Helper()
	fields := strings.Fields(command)
	for i, field := range fields {
		if field == "run" && i > 0 && fields[i-1] == "odachi" && i+1 < len(fields) {
			return fields[i+1]
		}
	}
	t.Fatalf("command %q names no odachi run action", command)
	return ""
}

// producerMutatingActions derives the closed future vocabulary from the code
// that prints it: runview.Next over every domain state and every relevant route
// and mission role, plus the one runstore.RecoveryCommand. A state or route the
// domain later adds is covered here as soon as Next projects it, so the
// dispatcher cannot drift from its producers in either direction.
func producerMutatingActions(t *testing.T) map[string]struct{} {
	t.Helper()
	routes := []rundomain.Routing{
		{},
		{Route: rundomain.Route{Kind: rundomain.RouteInline}},
		{Route: rundomain.Route{Kind: rundomain.RouteDelegated}},
		{Phase: rundomain.PhaseImplement, PendingDecision: true, Route: rundomain.Route{Kind: rundomain.RouteInline}},
	}
	for _, role := range []rundomain.Role{rundomain.RoleWorker, rundomain.RoleExplorer, rundomain.RoleReviewer, rundomain.RoleVerifier} {
		mission := &rundomain.Mission{Role: role}
		routes = append(routes,
			rundomain.Routing{Route: rundomain.Route{Kind: rundomain.RouteDelegated, Mission: mission}},
			rundomain.Routing{Phase: rundomain.PhaseImplement, PendingDecision: true, Route: rundomain.Route{Kind: rundomain.RouteDelegated, Mission: mission}},
		)
	}

	actions := make(map[string]struct{})
	for state := rundomain.StateAuthorized; state <= rundomain.StateInvalidated; state++ {
		for _, routing := range routes {
			view := runview.Next(runstore.Journal{Run: rundomain.Run{
				ID:       journalRunID(3),
				Revision: 4,
				State:    state,
				Routing:  routing,
			}})
			// "none" is not a command; status and dispatch are already
			// implemented, so every other projected action remains a future mutation.
			if view.Action == "none" || view.Action == runActionStatus || view.Action == runActionDispatch {
				continue
			}
			actions[view.Action] = struct{}{}
		}
	}
	actions[runCommandAction(t, runstore.RecoveryCommand(journalRunID(3)))] = struct{}{}
	return actions
}

// domainFutureActions derives the expected future vocabulary from the run
// domain's own closed command table, independently of the dispatcher: every
// command any state accepts, plus the one verb a refusal names. A command
// added to or removed from a state's Allowed list reaches this expectation
// without an edit here.
func domainFutureActions(t *testing.T) map[string]struct{} {
	t.Helper()
	actions := make(map[string]struct{})
	for state := rundomain.StateAuthorized; state <= rundomain.StateInvalidated; state++ {
		for _, kind := range rundomain.Allowed(state) {
			actions[string(kind)] = struct{}{}
		}
	}
	actions[runCommandAction(t, runstore.RecoveryCommand(journalRunID(3)))] = struct{}{}
	return actions
}

// TestRunFutureActionVocabularyMatchesTheDomain keeps the dispatcher's
// recognized set exactly equal to the domain's commands plus recovery: an extra
// name is a dead end a human can reach, and a missing name sends a real command
// to the unknown-action exit. status, next and events are implemented reads and
// stay outside this set.
func TestRunFutureActionVocabularyMatchesTheDomain(t *testing.T) {
	wantActions := domainFutureActions(t)
	// dispatch is implemented and abort is the coordinator's own record: neither
	// is a verb a human reaches through `odachi run`.
	delete(wantActions, string(rundomain.CommandDispatch))
	delete(wantActions, string(rundomain.CommandAbort))
	want := slices.Sorted(maps.Keys(wantActions))
	got := slices.Sorted(maps.Keys(runFutureActions))
	if !slices.Equal(got, want) {
		t.Fatalf("runFutureActions = %v, want the domain's commands plus recovery %v", got, want)
	}
}

// TestRunFutureActionVocabularyCoversEveryProducer keeps the dispatcher ahead
// of every future action `next` prints. Dispatch is recognized separately by its
// implemented command path and therefore stays outside this refusal vocabulary.
func TestRunFutureActionVocabularyCoversEveryProducer(t *testing.T) {
	for _, action := range slices.Sorted(maps.Keys(producerMutatingActions(t))) {
		if _, ok := runFutureActions[action]; !ok {
			t.Errorf("runFutureActions does not recognize %q, which a producer prints", action)
		}
	}
}

// TestRunRefusesFutureCoordinatorCommandsWithoutMutating pins the recovery
// command `next` and `RecoveryCommand` already print: the dispatcher recognizes
// it, fails closed with exit 2 and leaves the journal byte-for-byte untouched.
func TestRunRefusesFutureCoordinatorCommandsWithoutMutating(t *testing.T) {
	dir, id := seedPlannedJournal(t)
	runsRoot := journalRoot(t, dir)
	before := tree(t, runsRoot)

	cases := []struct {
		name string
		args []string
	}{
		{"recover", []string{"run", "recover", "--run", id.String()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runDir(t, dir, tc.args, "")
			if code != runview.ExitBlocked {
				t.Fatalf("code = %d, want %d", code, runview.ExitBlocked)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			for _, want := range []string{tc.name, "not implemented", "read-only"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("the refusal does not name %q:\n%s", want, stderr)
				}
			}
			if after := tree(t, runsRoot); !maps.Equal(after, before) {
				t.Fatalf("the future action moved the journal:\nbefore %v\nafter  %v", before, after)
			}
		})
	}
}

func TestRunDispatchRefusesReviewerBeforeStoreOrAuthoritySpend(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatalf("store.Root() error = %v", err)
	}
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("store exists before reviewer refusal: %v", err)
	}
	before := tree(t, dir)
	id := journalRunID(1)

	code, stdout, stderr := runDir(t, dir, []string{
		"run", "dispatch", "--run", id.String(), "--expected", "2", "--key", "reviewer-1", "--role", "reviewer",
	}, "")
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want %d; stderr = %s", code, start.CodeBlocked, stderr)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want nothing", stdout)
	}
	for _, want := range []string{"reviewer", "workers only", runDispatchUsageLine} {
		if !strings.Contains(stderr, want) {
			t.Errorf("reviewer refusal does not name %q:\n%s", want, stderr)
		}
	}
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reviewer refusal created the store: %v", err)
	}
	if after := tree(t, dir); !maps.Equal(after, before) {
		t.Fatalf("reviewer refusal spent store, lease, grant or session resources:\nbefore %v\nafter  %v", before, after)
	}
}

// TestRunRefusesEveryFutureCoordinatorActionName keeps the recognized vocabulary
// closed: every mutating verb `next` or `RecoveryCommand` can print is refused
// before flag parsing, so none of them falls through to the unknown-command exit.
// The list is derived from the producers, never repeated here.
func TestRunRefusesEveryFutureCoordinatorActionName(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)

	for _, action := range slices.Sorted(maps.Keys(producerMutatingActions(t))) {
		t.Run(action, func(t *testing.T) {
			code, stdout, stderr := runDir(t, dir, []string{"run", action}, "")
			if code != runview.ExitBlocked {
				t.Fatalf("code = %d, want %d; stderr = %s", code, runview.ExitBlocked, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			if !strings.Contains(stderr, action) || !strings.Contains(stderr, "not implemented") {
				t.Errorf("the refusal does not name %q as not implemented:\n%s", action, stderr)
			}
		})
	}
}

func TestRunRefusesAnInvalidFlag(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)

	code, _, stderr := runDir(t, dir, []string{"run", "status", "--bogus"}, "")
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want %d", code, start.CodeBlocked)
	}
	if !strings.Contains(stderr, "odachi run -h") {
		t.Errorf("the refusal does not send the human to odachi run -h:\n%s", stderr)
	}
}

func TestRunStatusRefusesAMissingRunWithOneRecoveryCommand(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)
	id := journalRunID(9)

	code, stdout, stderr := runDir(t, dir, []string{"run", "status", "--run", id.String()}, "")
	if code != runview.ExitMissingRun {
		t.Fatalf("code = %d, want %d", code, runview.ExitMissingRun)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	recovery := "odachi run recover --run " + id.String()
	if got := strings.Count(stderr, recovery); got != 1 {
		t.Errorf("the refusal names the recovery command %d times, want 1:\n%s", got, stderr)
	}
}

func TestRunRefusalJSONCarriesTheStableCauseAndExit(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)
	id := journalRunID(9)
	recovery := "odachi run recover --run " + id.String()

	code, stdout, _ := runDir(t, dir, []string{"run", "status", "--run", id.String(), "--json"}, "")
	if code != runview.ExitMissingRun {
		t.Fatalf("code = %d, want %d", code, runview.ExitMissingRun)
	}

	var payload struct {
		Code     int    `json:"code"`
		RunID    string `json:"run_id"`
		Cause    string `json:"cause"`
		Detail   string `json:"detail"`
		Revision uint64 `json:"revision"`
		Recovery string `json:"recovery"`
		Exit     int    `json:"exit"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("the refusal is not one JSON object: %v\n%s", err, stdout)
	}
	if payload.Code != runview.ExitMissingRun || payload.Exit != runview.ExitMissingRun {
		t.Errorf("code/exit = %d/%d, want %d", payload.Code, payload.Exit, runview.ExitMissingRun)
	}
	if payload.RunID != id.String() {
		t.Errorf("run_id = %q, want %q", payload.RunID, id.String())
	}
	if payload.Cause != runview.CauseSnapshotMissing {
		t.Errorf("cause = %q, want %q", payload.Cause, runview.CauseSnapshotMissing)
	}
	if payload.Recovery != recovery {
		t.Errorf("recovery = %q, want %q", payload.Recovery, recovery)
	}
	if payload.Detail == "" {
		t.Error("the refusal carries no detail")
	}
	if payload.Revision != 0 {
		t.Errorf("revision = %d, want the unproven 0", payload.Revision)
	}
}
