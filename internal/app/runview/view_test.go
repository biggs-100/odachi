package runview

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/domain/grant"
	"github.com/biggs-100/odachi/internal/domain/run"
)

const (
	baseHash = "1111111111111111111111111111111111111111"
	treeHash = "2222222222222222222222222222222222222222"
)

func fixtureRunID() run.RunID {
	var id run.RunID
	for i := range id {
		id[i] = byte(i + 1)
	}
	return id
}

func fixtureStepID() run.StepID {
	var id run.StepID
	for i := range id {
		id[i] = byte(i + 11)
	}
	return id
}

func fixtureDigest() run.Digest {
	var digest run.Digest
	for i := range digest {
		digest[i] = byte(i + 21)
	}
	return digest
}

func fixtureGrant(seed byte) grant.ID {
	var id grant.ID
	for i := range id {
		id[i] = seed + byte(i)
	}
	return id
}

func fixtureAttemptID(seed byte) run.AttemptID {
	var id run.AttemptID
	for i := range id {
		id[i] = seed + byte(i)
	}
	return id
}

func fixtureMission(role run.Role) run.Mission {
	return run.Mission{
		Role:        role,
		Surfaces:    []string{"internal/app/runview/view.go", "internal/app/runview/view_test.go"},
		Commands:    []string{"go test ./internal/app/runview"},
		Skills:      []string{"C:/Users/USER/.agents/skills/tests/SKILL.md"},
		ReturnBound: 2000,
	}
}

func inlineRouting() run.Routing {
	return run.Routing{
		Phase:         run.PhaseImplement,
		Evidence:      run.Evidence{Calls: 3, Lookups: 5, Output: 180, Context: 240},
		Understood:    true,
		ContainedRisk: true,
		Resumable:     true,
		Risks:         []run.Risk{run.RiskContract},
		Route: run.Route{
			Kind:    run.RouteInline,
			Trigger: "two exact files fit the inline evidence budget",
		},
	}
}

func delegatedRouting(role run.Role) run.Routing {
	mission := fixtureMission(role)
	return run.Routing{
		Phase:         run.PhaseImplement,
		Evidence:      run.Evidence{Calls: 6, Lookups: 9, Output: 900, Context: 1400},
		Understood:    false,
		ContainedRisk: true,
		Resumable:     true,
		Risks:         []run.Risk{run.RiskContract, run.RiskNoTest},
		Route: run.Route{
			Kind:    run.RouteDelegated,
			Reason:  run.ReasonContextBackstop,
			Trigger: "T8 exceeds the inline evidence budget",
			Mission: &mission,
		},
	}
}

func authority() run.Authority {
	return run.Authority{
		Mode: run.ModeChange,
		Task: run.Task{
			Path:        "odd/tasks/0366-run-coordinator-runtime.md",
			Digest:      fixtureDigest(),
			Step:        "T8",
			Requirement: "R1",
		},
		Candidate: run.Candidate{Base: baseHash, Tree: treeHash},
		Surfaces:  []string{"internal/app/runview/view.go", "internal/app/runview/view_test.go"},
		Commands:  []string{"go test ./internal/app/runview"},
		Policy:    3,
		Timeout:   90 * time.Minute,
	}
}

func baseRun(t *testing.T) run.Run {
	t.Helper()
	record, err := run.Authorize(fixtureRunID(), fixtureStepID(), authority(), inlineRouting())
	if err != nil {
		t.Fatalf("authorize fixture: %v", err)
	}
	return record
}

func pendingAttempt(role run.Role, session grant.SessionID) run.Attempt {
	return run.Attempt{
		ID:        fixtureAttemptID(40),
		Run:       fixtureRunID(),
		Role:      role,
		Runtime:   "opencode",
		Grant:     fixtureGrant(70),
		Session:   session,
		Candidate: run.Candidate{Base: baseHash, Tree: treeHash},
		Mission:   fixtureMission(role),
		StartedAt: "2026-11-28T10:00:00Z",
		Outcome:   run.OutcomePending,
	}
}

func TestProjectionsMarshalIdenticallyAcrossCalls(t *testing.T) {
	record := baseRun(t)
	record.State = run.StatePlanned
	record.Routing = delegatedRouting(run.RoleWorker)
	record.Attempts = []run.Attempt{settledAttempt()}
	journal := runstore.Journal{Run: record, Events: []run.Event{{
		RunID:           record.ID,
		Sequence:        2,
		Expected:        1,
		Key:             "plan-1",
		Kind:            run.CommandPlan,
		State:           run.StatePlanned,
		Candidate:       run.Candidate{Base: baseHash, Tree: treeHash},
		CandidateOrigin: run.CandidateAuthority,
	}}}

	first, err := json.Marshal(Status(journal))
	if err != nil {
		t.Fatalf("marshal status: %v", err)
	}
	second, err := json.Marshal(Status(journal))
	if err != nil {
		t.Fatalf("marshal status again: %v", err)
	}
	if string(first) != string(second) {
		t.Fatalf("status JSON differs across calls:\n%s\n%s", first, second)
	}
	if !strings.Contains(string(first), `"run_id"`) || !strings.Contains(string(first), `"expected_revision"`) {
		t.Fatalf("status JSON is not snake_case: %s", first)
	}
	if strings.Contains(string(first), `"RunID"`) {
		t.Fatalf("status JSON leaks a Go field name: %s", first)
	}

	nextFirst, err := json.Marshal(Next(journal))
	if err != nil {
		t.Fatalf("marshal next: %v", err)
	}
	nextSecond, err := json.Marshal(Next(journal))
	if err != nil {
		t.Fatalf("marshal next again: %v", err)
	}
	if string(nextFirst) != string(nextSecond) {
		t.Fatalf("next JSON differs across calls: %s vs %s", nextFirst, nextSecond)
	}

	eventsFirst, err := json.Marshal(Events(journal))
	if err != nil {
		t.Fatalf("marshal events: %v", err)
	}
	eventsSecond, err := json.Marshal(Events(journal))
	if err != nil {
		t.Fatalf("marshal events again: %v", err)
	}
	if string(eventsFirst) != string(eventsSecond) {
		t.Fatalf("events JSON differs across calls: %s vs %s", eventsFirst, eventsSecond)
	}
}

func settledAttempt() run.Attempt {
	return run.Attempt{
		ID:            fixtureAttemptID(90),
		Run:           fixtureRunID(),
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
}
