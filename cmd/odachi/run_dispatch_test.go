package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/opencode"
	"github.com/biggs-100/odachi/internal/app/delegate"
	grantapp "github.com/biggs-100/odachi/internal/app/grant"
	"github.com/biggs-100/odachi/internal/app/lease"
	"github.com/biggs-100/odachi/internal/app/lock"
	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/app/start"
	domaingrant "github.com/biggs-100/odachi/internal/domain/grant"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	rundomain "github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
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
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want %d; stderr = %s", code, start.CodeBlocked, stderr)
	}
	var payload struct {
		Code     int               `json:"code"`
		Replayed bool              `json:"replayed"`
		Attempt  rundomain.Attempt `json:"attempt"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("dispatch output is not JSON: %v\n%s", err, stdout)
	}
	if payload.Code != start.CodeBlocked || !payload.Replayed || payload.Attempt.ID != attemptID {
		t.Fatalf("payload = %+v, want the blocked pending attempt", payload)
	}
	if after := tree(t, runsRoot); !maps.Equal(after, before) {
		t.Fatalf("replayed dispatch moved the journal:\nbefore %v\nafter  %v", before, after)
	}
}

const dispatchTaskDoc = `# managed dispatch

## Requirements (verbatim, from the user)
R1 · "Deliver managed leased worker dispatch"

## Steps
- [ ] T1 · dispatch the worker   R1 · route:delegated/odachi-worker · skills:tests
`

type dispatchWritingRuntime struct {
	calls  int
	handle *dispatchWritingHandle
}

func (runtime *dispatchWritingRuntime) StartFresh(_ context.Context, request delegate.FreshRequest) (delegate.FreshHandle, error) {
	runtime.calls++
	runtime.handle = &dispatchWritingHandle{dir: request.Dir}
	return runtime.handle, nil
}

type dispatchWritingHandle struct {
	dir   string
	calls int
}

func (handle *dispatchWritingHandle) Session() delegate.Session {
	return delegate.Session{ID: "ses_dispatch_writer", Model: "anthropic/claude-sonnet-4"}
}

func (handle *dispatchWritingHandle) Execute(_ context.Context, _ delegate.WorkerExecutionRequest) (delegate.HandleResult, error) {
	handle.calls++
	if err := os.WriteFile(filepath.Join(handle.dir, "worker.txt"), []byte("worker output\n"), 0o644); err != nil {
		return delegate.HandleResult{}, err
	}
	return delegate.HandleResult{Output: "worker output", Model: "openai/gpt-5"}, nil
}

type dispatchCleanupCloser struct {
	inner delegate.LeaseCloser
	err   error
	calls int
}

func (closer *dispatchCleanupCloser) Close(ctx context.Context, request lease.CloseRequest) (lease.Outcome, error) {
	closer.calls++
	if closer.err != nil {
		return lease.Outcome{Kind: domainlease.KindStale, Detail: closer.err.Error()}, closer.err
	}
	return closer.inner.Close(ctx, request)
}

func seedManagedDispatchJournal(t *testing.T) (string, rundomain.RunID) {
	t.Helper()
	dir := t.TempDir()
	initRepo(t, dir)
	dispatchGitOutput(t, dir, "config", "user.name", "odachi test")
	dispatchGitOutput(t, dir, "config", "user.email", "test@odachi.local")
	taskPath := filepath.Join(dir, filepath.FromSlash("odd/tasks/0371-dispatch.md"))
	if err := os.MkdirAll(filepath.Dir(taskPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(taskPath, []byte(dispatchTaskDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "worker.txt"), []byte("base output\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dispatchGitOutput(t, dir, "add", "-A")
	dispatchGitOutput(t, dir, "commit", "-m", "base")
	base, err := (gitRepo{}).Head(dir)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := (gitRepo{}).TreeOf(dir, base)
	if err != nil {
		t.Fatal(err)
	}
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatal(err)
	}
	id := journalRunID(31)
	authority := journalAuthority(t)
	authority.Task = rundomain.Task{Path: "odd/tasks/0371-dispatch.md", Digest: rundomain.Digest(sha256.Sum256([]byte(dispatchTaskDoc))), Step: "T1", Requirement: "R1"}
	authority.Candidate = rundomain.Candidate{Base: base, Tree: tree}
	authority.Surfaces = []string{"worker.txt"}
	routing := journalRouting()
	routing.Route.Mission.Surfaces = []string{"worker.txt"}
	runsRoot := store.Path(root, store.Runs)
	if _, err := runstore.Start(runsRoot, id, journalStepID(32), authority, routing); err != nil {
		t.Fatal(err)
	}
	latest, err := runstore.Latest(runsRoot, id)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := runstore.Apply(runsRoot, rundomain.Command{
		RunID: id, Expected: latest.Revision, Key: journalKey(t, "plan-1"), Kind: rundomain.CommandPlan,
	}); err != nil {
		t.Fatal(err)
	}
	return dir, id
}

func dispatchGitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := gitCommand(append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out))
}

func realDispatchCloser(dir, root string) delegate.LeaseCloser {
	return runLeaseCloser{Dir: dir, StoreRoot: root, Deps: lease.Deps{Git: runGit{}, Files: lease.Disk{}, Now: time.Now}}
}

func TestRunDispatchCapturesOutputSettlesVerifyingAndClosesTheLease(t *testing.T) {
	dir, id := seedManagedDispatchJournal(t)
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatal(err)
	}
	runtime := &dispatchWritingRuntime{}
	args := []string{"--run", id.String(), "--expected", "2", "--key", "dispatch-1", "--role", "worker", "--json"}
	code, stdout, stderr := runDispatchWithBoundaries(dir, args, runtime, func(string) delegate.LeaseCloser {
		return realDispatchCloser(dir, root)
	})
	if code != start.CodeOK {
		t.Fatalf("code = %d, stderr = %s", code, stderr)
	}
	var payload struct {
		Code           int               `json:"code"`
		State          string            `json:"state"`
		Replayed       bool              `json:"replayed"`
		PartialSuccess bool              `json:"partial_success"`
		Attempt        rundomain.Attempt `json:"attempt"`
		Worktree       string            `json:"worktree"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("dispatch output is not JSON: %v\n%s", err, stdout)
	}
	if payload.Code != start.CodeOK || payload.State != "verifying" || payload.Replayed || payload.PartialSuccess {
		t.Fatalf("payload = %+v, want a fresh verifying outcome", payload)
	}
	if payload.Attempt.Outcome != rundomain.OutcomeSucceeded || payload.Attempt.OutputTree == "" || payload.Attempt.ObservedModel != "openai/gpt-5" {
		t.Fatalf("attempt = %+v, want captured worker output", payload.Attempt)
	}
	leaseID, err := domainlease.NewID(id, payload.Attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lease.Read(root, leaseID); !errors.Is(err, lease.ErrLeaseMissing) {
		t.Fatalf("lease record = %v, want removed", err)
	}
	tombstone, err := lease.TombstonePath(root, leaseID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tombstone); err != nil {
		t.Fatalf("tombstone missing: %v", err)
	}
	if _, err := os.Stat(payload.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("worktree still exists: %v", err)
	}
	grantStore, err := grantapp.NewFileStore(root)
	if err != nil {
		t.Fatal(err)
	}
	grant, err := grantapp.NewService(grantStore).Load(t.Context(), payload.Attempt.Grant)
	if err != nil || grant.State != domaingrant.StateCompleted {
		t.Fatalf("grant = %+v, %v; want completed", grant, err)
	}

	code, stdout, stderr = runDispatchWithBoundaries(dir, args, runtime, func(string) delegate.LeaseCloser {
		return realDispatchCloser(dir, root)
	})
	if code != start.CodeOK {
		t.Fatalf("replay code = %d, stderr = %s", code, stderr)
	}
	payload.Replayed = false
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Replayed || runtime.calls != 1 || runtime.handle.calls != 1 {
		t.Fatalf("replay respent: payload=%+v sessions=%d executions=%d", payload, runtime.calls, runtime.handle.calls)
	}
}

// TestRunDispatchUsesCommandCodeRuntimeAndRecordsObservedModel: choosing the
// Command Code runtime records the runtime and the observed model in the
// attempt, and a same-key replay spends no second session.
func TestRunDispatchUsesCommandCodeRuntimeAndRecordsObservedModel(t *testing.T) {
	dir, id := seedManagedDispatchJournal(t)
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatal(err)
	}
	runtime := &dispatchWritingRuntime{}
	args := []string{
		"--run", id.String(), "--expected", "2", "--key", "dispatch-cc",
		"--role", "worker", "--runtime", "commandcode", "--model", "subq/subq-savant-1.4", "--json",
	}
	closer := func(string) delegate.LeaseCloser { return realDispatchCloser(dir, root) }
	code, stdout, stderr := runDispatchWithBoundaries(dir, args, runtime, closer)
	if code != start.CodeOK {
		t.Fatalf("code = %d, stderr = %s", code, stderr)
	}
	var payload struct {
		Code    int               `json:"code"`
		Attempt rundomain.Attempt `json:"attempt"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("dispatch output is not JSON: %v\n%s", err, stdout)
	}
	if payload.Code != start.CodeOK || payload.Attempt.Runtime != delegate.RuntimeCommandCode {
		t.Fatalf("payload = %+v, want a Command Code attempt", payload)
	}
	if payload.Attempt.ObservedModel != "openai/gpt-5" || payload.Attempt.Session != "ses_dispatch_writer" {
		t.Fatalf("attempt = %+v, want the observed model and fresh session", payload.Attempt)
	}

	code, stdout, stderr = runDispatchWithBoundaries(dir, args, runtime, closer)
	if code != start.CodeOK {
		t.Fatalf("replay code = %d, stderr = %s", code, stderr)
	}
	var replay struct {
		Replayed bool `json:"replayed"`
	}
	if err := json.Unmarshal([]byte(stdout), &replay); err != nil {
		t.Fatal(err)
	}
	if !replay.Replayed || runtime.calls != 1 || runtime.handle.calls != 1 {
		t.Fatalf("replay respent a session: %+v calls=%d executions=%d", replay, runtime.calls, runtime.handle.calls)
	}
}

// TestRunDispatchRefusesUnknownRuntimeWithoutTouchingTheStore: an unknown
// runtime is refused naming both supported ones before a lease, grant or
// session exists.
func TestRunDispatchRefusesUnknownRuntimeWithoutTouchingTheStore(t *testing.T) {
	dir, id := seedManagedDispatchJournal(t)
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatal(err)
	}
	before := tree(t, root)
	runtime := &dispatchWritingRuntime{}
	args := []string{
		"--run", id.String(), "--expected", "2", "--key", "dispatch-unknown",
		"--role", "worker", "--runtime", "inventado",
	}
	code, stdout, stderr := runDispatchWithBoundaries(dir, args, runtime, func(string) delegate.LeaseCloser {
		return realDispatchCloser(dir, root)
	})
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want blocked", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	for _, want := range []string{"inventado", "opencode", "commandcode"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("refusal does not name %q:\n%s", want, stderr)
		}
	}
	if runtime.calls != 0 {
		t.Errorf("runtime was called %d times, want 0", runtime.calls)
	}
	if after := tree(t, root); !maps.Equal(after, before) {
		t.Fatalf("a refused runtime moved the store:\nbefore %v\nafter  %v", before, after)
	}
}

func TestRunDispatchReportsBlockedPartialSuccessAndReplayRetriesCleanup(t *testing.T) {
	dir, id := seedManagedDispatchJournal(t)
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatal(err)
	}
	cleanupErr := errors.New("cleanup unavailable")
	closer := &dispatchCleanupCloser{inner: realDispatchCloser(dir, root), err: cleanupErr}
	runtime := &dispatchWritingRuntime{}
	args := []string{"--run", id.String(), "--expected", "2", "--key", "dispatch-1", "--role", "worker", "--json"}

	code, stdout, stderr := runDispatchWithBoundaries(dir, args, runtime, func(string) delegate.LeaseCloser { return closer })
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want blocked; stderr = %s", code, stderr)
	}
	var payload struct {
		Code           int               `json:"code"`
		Message        string            `json:"message"`
		State          string            `json:"state"`
		Replayed       bool              `json:"replayed"`
		PartialSuccess bool              `json:"partial_success"`
		Attempt        rundomain.Attempt `json:"attempt"`
		Cleanup        *lease.Outcome    `json:"cleanup"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("dispatch output is not JSON: %v\n%s", err, stdout)
	}
	if payload.Code != start.CodeBlocked || !payload.PartialSuccess || payload.State != "verifying" || payload.Attempt.Outcome != rundomain.OutcomeSucceeded || payload.Cleanup == nil {
		t.Fatalf("payload = %+v, want durable partial success", payload)
	}
	if !strings.Contains(payload.Message, "cleanup") {
		t.Fatalf("message = %q, want the cleanup failure", payload.Message)
	}

	closer.err = nil
	code, stdout, stderr = runDispatchWithBoundaries(dir, args, runtime, func(string) delegate.LeaseCloser { return closer })
	if code != start.CodeOK {
		t.Fatalf("replay code = %d, stderr = %s", code, stderr)
	}
	payload.PartialSuccess = false
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Replayed || payload.PartialSuccess || closer.calls != 2 || runtime.calls != 1 {
		t.Fatalf("cleanup replay = %+v, closer=%d sessions=%d", payload, closer.calls, runtime.calls)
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

	result, err := (runFreshHandle{Worker: worker}).Execute(t.Context(), delegate.WorkerExecutionRequest{Prompt: "dispatch once"})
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

// dispatchBadSessionRuntime creates a session the run must refuse, so the
// dispatch fails after its lease exists and before any attempt is journaled.
type dispatchBadSessionRuntime struct {
	calls int
}

func (runtime *dispatchBadSessionRuntime) StartFresh(_ context.Context, _ delegate.FreshRequest) (delegate.FreshHandle, error) {
	runtime.calls++
	return dispatchBadSessionHandle{}, nil
}

type dispatchBadSessionHandle struct{}

func (dispatchBadSessionHandle) Session() delegate.Session {
	return delegate.Session{Model: "vendor/default"}
}

func (dispatchBadSessionHandle) Execute(context.Context, delegate.WorkerExecutionRequest) (delegate.HandleResult, error) {
	return delegate.HandleResult{}, errors.New("a refused session must never execute")
}

// TestRunDispatchAbortRecordsBlockedAndReplaysWithoutASecondLease: a pre-append
// failure is a durable abort the CLI reports, status shows with zero attempts,
// and a same-key retry answers from the journal instead of a second lease.
func TestRunDispatchAbortRecordsBlockedAndReplaysWithoutASecondLease(t *testing.T) {
	dir, id := seedManagedDispatchJournal(t)
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatalf("store.Root() error = %v", err)
	}
	runsRoot := store.Path(root, store.Runs)
	args := []string{"--run", id.String(), "--expected", "2", "--key", "dispatch-abort", "--role", "worker", "--json"}
	closer := func(string) delegate.LeaseCloser { return realDispatchCloser(dir, root) }

	code, stdout, stderr := runDispatchWithBoundaries(dir, args, &dispatchBadSessionRuntime{}, closer)
	if code != start.CodeBlocked {
		t.Fatalf("code = %d, want %d; stderr = %s", code, start.CodeBlocked, stderr)
	}
	var payload struct {
		Code     int              `json:"code"`
		State    string           `json:"state"`
		Replayed bool             `json:"replayed"`
		Aborted  bool             `json:"aborted"`
		Abort    *rundomain.Abort `json:"abort"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("dispatch output is not JSON: %v\n%s", err, stdout)
	}
	if payload.Code != start.CodeBlocked || payload.State != "blocked" || !payload.Aborted || payload.Abort == nil {
		t.Fatalf("payload = %+v, want a blocked durable abort", payload)
	}
	if payload.Abort.Stage != rundomain.AbortSession {
		t.Fatalf("abort stage = %s, want %s", payload.Abort.Stage, rundomain.AbortSession)
	}

	journal, err := runstore.Reconstruct(runsRoot, id)
	if err != nil {
		t.Fatalf("Reconstruct() error = %v", err)
	}
	if journal.Run.State != rundomain.StateBlocked || len(journal.Run.Attempts) != 0 || journal.Run.Abort == nil {
		t.Fatalf("run = %+v, want a blocked run with zero attempts", journal.Run)
	}
	leaseID, err := domainlease.ParseID(payload.Abort.Lease.String())
	if err != nil {
		t.Fatalf("ParseID(abort lease) error = %v", err)
	}
	if _, err := lease.Read(root, leaseID); !errors.Is(err, lease.ErrLeaseMissing) {
		t.Fatalf("lease read after abort cleanup = %v, want the exact lease removed", err)
	}

	code, status, stderr := runDir(t, dir, []string{"run", "status", "--run", id.String(), "--json"}, "")
	if code != start.CodeOK {
		t.Fatalf("status code = %d; stderr = %s", code, stderr)
	}
	var statusPayload struct {
		Status struct {
			State    string            `json:"state"`
			Attempts []json.RawMessage `json:"attempts"`
			Abort    *struct {
				Stage string `json:"stage"`
			} `json:"abort"`
			BlockReason string `json:"block_reason"`
		} `json:"status"`
	}
	if err := json.Unmarshal([]byte(status), &statusPayload); err != nil {
		t.Fatalf("status output is not JSON: %v\n%s", err, status)
	}
	if statusPayload.Status.State != "blocked" || len(statusPayload.Status.Attempts) != 0 || statusPayload.Status.Abort == nil {
		t.Fatalf("status = %+v, want a blocked run with zero attempts and an abort", statusPayload.Status)
	}
	if statusPayload.Status.BlockReason != payload.Abort.Reason {
		t.Fatalf("block reason = %q, want the abort reason", statusPayload.Status.BlockReason)
	}

	code, replay, stderr := runDispatchWithBoundaries(dir, args, &dispatchBadSessionRuntime{}, closer)
	if code != start.CodeBlocked {
		t.Fatalf("replay code = %d, want %d; stderr = %s", code, start.CodeBlocked, stderr)
	}
	var replayPayload struct {
		Replayed bool             `json:"replayed"`
		Aborted  bool             `json:"aborted"`
		Abort    *rundomain.Abort `json:"abort"`
	}
	if err := json.Unmarshal([]byte(replay), &replayPayload); err != nil {
		t.Fatalf("replay output is not JSON: %v\n%s", err, replay)
	}
	if !replayPayload.Replayed || !replayPayload.Aborted || replayPayload.Abort == nil {
		t.Fatalf("replay = %+v, want the recorded abort", replayPayload)
	}
	if replayPayload.Abort.Attempt != payload.Abort.Attempt {
		t.Fatalf("replay abort attempt = %v, want the recorded %v", replayPayload.Abort.Attempt, payload.Abort.Attempt)
	}
	after, err := runstore.Reconstruct(runsRoot, id)
	if err != nil {
		t.Fatalf("Reconstruct(after replay) error = %v", err)
	}
	if after.Run.Revision != journal.Run.Revision || len(after.Run.Attempts) != 0 {
		t.Fatalf("replay moved the journal: revision %d attempts %d", after.Run.Revision, len(after.Run.Attempts))
	}
}

// plantStaleLock leaves an abandoned lock in the clone store, old enough for
// run dispatch to take it over and announce that it did.
func plantStaleLock(t *testing.T, root string) {
	t.Helper()
	path := filepath.Join(root, lock.File)
	written := time.Now().Add(-2 * lock.StaleAfter)
	if err := os.WriteFile(path, []byte(lock.NewLine("start", 4321, written)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, written, written); err != nil {
		t.Fatal(err)
	}
}

// TestRunDispatchJSONNamesTheCallerRunIDOnRefusals: an early refusal has no run
// in its result, so the JSON still has to name the run the caller asked about.
func TestRunDispatchJSONNamesTheCallerRunIDOnRefusals(t *testing.T) {
	dir, id := seedManagedDispatchJournal(t)
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatal(err)
	}
	closer := func(string) delegate.LeaseCloser { return realDispatchCloser(dir, root) }
	for _, testCase := range []struct {
		name string
		args []string
	}{
		{
			name: "stale revision",
			args: []string{"--run", id.String(), "--expected", "3", "--key", "dispatch-stale", "--role", "worker", "--json"},
		},
		{
			name: "invalid model",
			args: []string{"--run", id.String(), "--expected", "2", "--key", "dispatch-model", "--role", "worker", "--model", "claude sonnet", "--json"},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			code, stdout, stderr := runDispatchWithBoundaries(dir, testCase.args, &dispatchWritingRuntime{}, closer)
			if code != start.CodeBlocked {
				t.Fatalf("code = %d, want %d; stderr = %s", code, start.CodeBlocked, stderr)
			}
			var payload struct {
				Code  int    `json:"code"`
				RunID string `json:"run_id"`
			}
			if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
				t.Fatalf("dispatch output is not JSON: %v\n%s", err, stdout)
			}
			if payload.RunID != id.String() {
				t.Fatalf("run_id = %q, want the caller's run %q", payload.RunID, id.String())
			}
		})
	}
}

// TestRunDispatchSurfacesATakenOverLockInJSONAndHumanOutput: a dispatch that
// took over an abandoned lock announces it before its own answer, in both
// machine and human output, and still names the caller's run.
func TestRunDispatchSurfacesATakenOverLockInJSONAndHumanOutput(t *testing.T) {
	dir, id := seedManagedDispatchJournal(t)
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		t.Fatal(err)
	}
	closer := func(string) delegate.LeaseCloser { return realDispatchCloser(dir, root) }
	runtime := &dispatchWritingRuntime{}

	plantStaleLock(t, root)
	code, stdout, stderr := runDispatchWithBoundaries(dir, []string{
		"--run", id.String(), "--expected", "2", "--key", "dispatch-notice", "--role", "worker", "--json",
	}, runtime, closer)
	if code != start.CodeOK {
		t.Fatalf("code = %d, stderr = %s", code, stderr)
	}
	var payload struct {
		Code   int    `json:"code"`
		RunID  string `json:"run_id"`
		Notice string `json:"notice"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("dispatch output is not JSON: %v\n%s", err, stdout)
	}
	if payload.RunID != id.String() {
		t.Fatalf("run_id = %q, want the caller's run %q", payload.RunID, id.String())
	}
	if !strings.Contains(payload.Notice, "there was an old lock from start") {
		t.Fatalf("notice = %q, want the taken-over lock announcement", payload.Notice)
	}

	plantStaleLock(t, root)
	code, stdout, stderr = runDispatchWithBoundaries(dir, []string{
		"--run", id.String(), "--expected", "2", "--key", "dispatch-notice", "--role", "worker",
	}, runtime, closer)
	if code != start.CodeOK {
		t.Fatalf("human code = %d, stderr = %s", code, stderr)
	}
	if !strings.Contains(stdout, "there was an old lock from start") {
		t.Fatalf("human output = %q, want the taken-over lock announcement", stdout)
	}
}
