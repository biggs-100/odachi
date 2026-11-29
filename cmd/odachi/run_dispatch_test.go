package main

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/opencode"
	"github.com/biggs-100/odachi/internal/app/delegate"
	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/app/start"
	domaingrant "github.com/biggs-100/odachi/internal/domain/grant"
	rundomain "github.com/biggs-100/odachi/internal/domain/run"
)

func TestRunDispatchReplaysWithoutCreatingAnotherAttempt(t *testing.T) {
	dir, id := seedPlannedJournal(t)
	runsRoot := journalRoot(t, dir)
	planned, err := runstore.Latest(runsRoot, id)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	mission, err := planned.MissionFor(rundomain.RoleWorker)
	if err != nil {
		t.Fatalf("MissionFor() error = %v", err)
	}
	var attemptID rundomain.AttemptID
	attemptID[0], attemptID[31] = 10, 10
	var grantID domaingrant.ID
	grantID[0], grantID[31] = 20, 20
	attempt := rundomain.Attempt{
		ID: attemptID, Run: id, Role: rundomain.RoleWorker, Runtime: "opencode",
		Grant: grantID, Session: domaingrant.SessionID("ses_recorded_1"), Candidate: planned.Candidate,
		Mission: mission, StartedAt: "2026-11-29T10:00:00Z", Outcome: rundomain.OutcomePending,
	}
	key := journalKey(t, "dispatch-2")
	if _, _, err := runstore.Apply(runsRoot, rundomain.Command{
		RunID: id, Expected: planned.Revision, Key: key, Kind: rundomain.CommandDispatch, Attempt: &attempt,
	}); err != nil {
		t.Fatalf("Apply(dispatch) error = %v", err)
	}
	before := tree(t, runsRoot)

	code, stdout, stderr := runDir(t, dir, []string{
		"run", "dispatch", "--run", id.String(), "--expected", "2", "--key", "dispatch-2", "--role", "worker", "--json",
	}, "")
	if code != start.CodeOK {
		t.Fatalf("code = %d, want 0; stderr = %s", code, stderr)
	}
	var payload struct {
		Code     int               `json:"code"`
		Replayed bool              `json:"replayed"`
		Attempt  rundomain.Attempt `json:"attempt"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("dispatch output is not JSON: %v\n%s", err, stdout)
	}
	if payload.Code != start.CodeOK || !payload.Replayed || payload.Attempt.ID != attemptID {
		t.Fatalf("payload = %+v, want the recorded attempt", payload)
	}
	if after := tree(t, runsRoot); !maps.Equal(after, before) {
		t.Fatalf("replayed dispatch moved the journal:\nbefore %v\nafter  %v", before, after)
	}
}

type dispatchFailureRunner struct {
	calls        int
	interruptErr error
}

func (runner *dispatchFailureRunner) Run(context.Context, opencode.Request) ([]byte, error) {
	runner.calls++
	switch runner.calls {
	case 1:
		return []byte(`{"data":{"id":"ses_dispatch_failure","model":{"providerID":"anthropic","id":"claude-sonnet-4"}}}`), nil
	case 2:
		return nil, &opencode.ExitError{Code: 9, Stderr: "actor failed"}
	case 3:
		return nil, runner.interruptErr
	default:
		return nil, errors.New("unexpected runtime request")
	}
}

func TestRunFreshHandlePreservesJoinedExitAndInterruptErrors(t *testing.T) {
	interruptErr := errors.New("actor interrupt failed")
	runner := &dispatchFailureRunner{interruptErr: interruptErr}
	worker, err := opencode.New(runner).StartFresh(t.Context(), opencode.WorkerRequest{Dir: t.TempDir()})
	if err != nil {
		t.Fatalf("StartFresh() error = %v", err)
	}

	result, err := (runFreshHandle{worker: worker}).Execute(t.Context(), delegate.WorkerExecutionRequest{Prompt: "dispatch once"})
	if result.ExitCode != 9 {
		t.Fatalf("Execute() exit = %d, want 9", result.ExitCode)
	}
	if !errors.Is(err, opencode.ErrExit) || !errors.Is(err, interruptErr) {
		t.Fatalf("Execute() error = %v, want both exit and interrupt failures", err)
	}
	if _, ok := errors.AsType[*opencode.ExitError](err); !ok {
		t.Fatalf("Execute() error = %v, want the typed exit failure", err)
	}
	if runner.calls != 3 {
		t.Fatalf("runtime calls = %d, want session creation, prompt and interrupt", runner.calls)
	}
}

func TestRunDispatchNamesItsRequiredFlags(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)

	code, stdout, stderr := runDir(t, dir, []string{"run", "dispatch", "--run", journalRunID(1).String()}, "")
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want %d", code, start.CodeBlocked)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want nothing", stdout)
	}
	for _, want := range []string{"--expected", "--key", "--role", "usage: odachi run dispatch"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("refusal does not name %q:\n%s", want, stderr)
		}
	}
}
