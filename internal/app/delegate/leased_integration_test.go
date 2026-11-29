package delegate_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"github.com/biggs-100/odachi/internal/app/delegate"
	grantapp "github.com/biggs-100/odachi/internal/app/grant"
	"github.com/biggs-100/odachi/internal/app/lease"
	"github.com/biggs-100/odachi/internal/app/runstore"
	domaingrant "github.com/biggs-100/odachi/internal/domain/grant"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

type integrationGit struct{}

func (integrationGit) CommonDir(dir string) (string, error)       { return gitx.CommonDir(dir) }
func (integrationGit) Resolve(root, ref string) (string, error)   { return gitx.Resolve(root, ref) }
func (integrationGit) TreeOf(root, commit string) (string, error) { return gitx.TreeOf(root, commit) }
func (integrationGit) TreeHash(root string) (string, error)       { return gitx.TreeHash(root) }
func (integrationGit) AddDetachedWorktree(root, path, base string) error {
	return gitx.AddDetachedWorktree(root, path, base)
}
func (integrationGit) RemoveWorktree(root, path string) error { return gitx.RemoveWorktree(root, path) }
func (integrationGit) Changes(ctx context.Context, dir, baseTree string) ([]domainlease.Change, error) {
	return gitx.WorktreeChanges(ctx, dir, baseTree)
}

type integrationLeaseCloser struct {
	dir  string
	root string
}

func (closer integrationLeaseCloser) Close(ctx context.Context, request lease.CloseRequest) (lease.Outcome, error) {
	return lease.Close(ctx, closer.dir, request, lease.Recovery{
		Git: integrationGit{}, Files: lease.Disk{}, Attempts: lease.NewJournal(closer.root),
	})
}

type realLeaseCreator struct{ deps lease.Deps }

func (creator realLeaseCreator) Create(request lease.Request) (lease.Lease, error) {
	return lease.Create(request, creator.deps)
}

type writingRuntime struct {
	path    string
	outputs map[string]string
	result  delegate.HandleResult
	handle  *writingHandle
	starts  int
}

func (runtime *writingRuntime) StartFresh(_ context.Context, request delegate.FreshRequest) (delegate.FreshHandle, error) {
	runtime.starts++
	runtime.handle = &writingHandle{dir: request.Dir, path: runtime.path, outputs: runtime.outputs, result: runtime.result}
	return runtime.handle, nil
}

type writingHandle struct {
	dir     string
	path    string
	outputs map[string]string
	result  delegate.HandleResult
	calls   int
}

func (handle *writingHandle) Session() delegate.Session {
	return delegate.Session{ID: domaingrant.SessionID("ses_integration_worker"), Model: "anthropic/claude-sonnet-4"}
}

func (handle *writingHandle) Execute(_ context.Context, _ delegate.WorkerExecutionRequest) (delegate.HandleResult, error) {
	handle.calls++
	if err := os.WriteFile(filepath.Join(handle.dir, filepath.FromSlash(handle.path)), []byte("worker output\n"), 0o644); err != nil {
		return delegate.HandleResult{}, err
	}
	for path, content := range handle.outputs {
		if err := os.WriteFile(filepath.Join(handle.dir, filepath.FromSlash(path)), []byte(content), 0o644); err != nil {
			return delegate.HandleResult{}, err
		}
	}
	return handle.result, nil
}

type integrationFixture struct {
	dir      string
	root     string
	runsRoot string
	runID    run.RunID
	planned  run.Run
	opts     delegate.DispatchOptions
	deps     delegate.DispatchDeps
	grants   *grantapp.Service
	runtime  *writingRuntime
}

func newIntegrationFixture(t *testing.T, seed byte) integrationFixture {
	t.Helper()
	dir := integrationRepo(t)
	base := integrationGitOutput(t, dir, "rev-parse", "HEAD")
	tree, err := gitx.TreeOf(dir, base)
	if err != nil {
		t.Fatalf("TreeOf() error = %v", err)
	}
	taskAbs := filepath.Join(dir, filepath.FromSlash(leasedTaskRel))
	taskBytes, err := os.ReadFile(taskAbs)
	if err != nil {
		t.Fatalf("ReadFile(task) error = %v", err)
	}
	root, err := store.Root(dir, integrationGit{})
	if err != nil {
		t.Fatalf("store.Root() error = %v", err)
	}
	grantStore, err := grantapp.NewFileStore(root)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}
	grants := grantapp.NewService(grantStore)
	var runID run.RunID
	runID[0], runID[31] = seed, seed
	var stepID run.StepID
	stepID[0], stepID[31] = seed+1, seed+1
	authority := run.Authority{
		Mode:      run.ModeChange,
		Task:      run.Task{Path: leasedTaskRel, Digest: run.Digest(sha256.Sum256(taskBytes)), Step: "T1", Requirement: "R1"},
		Candidate: run.Candidate{Base: base, Tree: tree}, Surfaces: []string{"worker.txt", "new-output.txt"},
		Commands: []string{leasedCommand}, Policy: run.Revision(1), Timeout: time.Hour,
	}
	mission := run.Mission{
		Role: run.RoleWorker, Surfaces: []string{"worker.txt", "new-output.txt"}, Commands: []string{leasedCommand},
		Skills: []string{".agents/skills/tests/SKILL.md"}, ReturnBound: 2000,
	}
	routing := run.Routing{
		Phase: run.PhaseImplement, Evidence: run.Evidence{Calls: 2, Lookups: 3, Output: 4000, Context: 12000},
		Resumable: true, Risks: []run.Risk{run.RiskConcurrency},
		Route: run.Route{Kind: run.RouteDelegated, Reason: run.ReasonIndependentParallelism, Trigger: "one isolated worktree", Mission: &mission},
	}
	runsRoot := store.Path(root, store.Runs)
	if _, err := runstore.Start(runsRoot, runID, stepID, authority, routing); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	genesis, err := runstore.Latest(runsRoot, runID)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	planKey, err := run.ParseIdempotencyKey("plan-1")
	if err != nil {
		t.Fatal(err)
	}
	planned, _, err := runstore.Apply(runsRoot, run.Command{RunID: runID, Expected: genesis.Revision, Key: planKey, Kind: run.CommandPlan})
	if err != nil {
		t.Fatalf("Apply(plan) error = %v", err)
	}
	dispatchKey, err := run.ParseIdempotencyKey("dispatch-1")
	if err != nil {
		t.Fatal(err)
	}
	runtime := &writingRuntime{path: "worker.txt", result: delegate.HandleResult{Model: "openai/gpt-5"}}
	deps := delegate.DispatchDeps{
		Files: fakeFiles{taskAbs: taskBytes}, Grants: grants,
		Leases: realLeaseCreator{deps: lease.Deps{Git: integrationGit{}, Files: lease.Disk{}, Now: time.Now}}, Runtime: runtime,
		Trees:       integrationGit{},
		Closer:      integrationLeaseCloser{dir: dir, root: root},
		Enforcer:    lease.Enforcer{Worktrees: integrationGit{}},
		Reconstruct: runstore.Reconstruct, Apply: runstore.Apply,
		Now: time.Now, NewAttemptID: run.NewAttemptID,
	}
	return integrationFixture{
		dir: dir, root: root, runsRoot: runsRoot, runID: runID, planned: planned, grants: grants, runtime: runtime,
		opts: delegate.DispatchOptions{
			Dir: dir, StoreRoot: root, RunID: runID, Expected: planned.Revision,
			Key: dispatchKey, Role: run.RoleWorker, Runtime: "opencode",
		},
		deps: deps,
	}
}

func TestLeasedDispatchCapturesRealOutputAndClosesTheExactLease(t *testing.T) {
	fixture := newIntegrationFixture(t, 7)
	fixture.runtime.outputs = map[string]string{
		"new-output.txt": "new worker output\n",
		"ignored.txt":    "not candidate bytes\n",
	}
	headBefore := integrationGitOutput(t, fixture.dir, "rev-parse", "HEAD")
	countBefore := integrationGitOutput(t, fixture.dir, "rev-list", "--count", "HEAD")
	if err := os.WriteFile(filepath.Join(fixture.dir, "staged.txt"), []byte("human index\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	integrationGitOutput(t, fixture.dir, "add", "staged.txt")
	indexPath := filepath.Join(fixture.dir, filepath.FromSlash(integrationGitOutput(t, fixture.dir, "rev-parse", "--git-path", "index")))
	indexBefore, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("read real index: %v", err)
	}

	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeOK || result.Err != nil {
		t.Fatalf("Dispatch() = %+v", result)
	}
	t.Cleanup(func() {
		if err := gitx.RemoveWorktree(fixture.dir, result.Lease.Worktree); err != nil && !errors.Is(err, gitx.ErrWorktreeMissing) {
			t.Errorf("test worktree cleanup: %v", err)
		}
	})
	if result.Attempt.Outcome != run.OutcomeSucceeded || result.Attempt.OutputTree == "" || result.Attempt.ObservedModel != "openai/gpt-5" {
		t.Fatalf("worker output was not settled: %+v", result.Attempt)
	}
	if result.Run.State != run.StateVerifying || result.Run.Candidate.Tree != result.Attempt.OutputTree || result.Run.CandidateOrigin != run.CandidateWorker || result.Run.OriginAttempt != result.Attempt.ID {
		t.Fatalf("run did not install worker provenance: %+v", result.Run)
	}
	if fixture.runtime.handle == nil || fixture.runtime.handle.calls != 1 {
		t.Fatalf("worker handle = %+v, want one execution", fixture.runtime.handle)
	}
	for path, want := range map[string]string{"worker.txt": "worker output\n", "new-output.txt": "new worker output\n"} {
		data, found, err := gitx.FileAt(fixture.dir, result.Attempt.OutputTree, path)
		if err != nil || !found || string(data) != want {
			t.Fatalf("output tree %s = %q, %v, %v; want %q", path, data, found, err, want)
		}
	}
	if _, found, err := gitx.FileAt(fixture.dir, result.Attempt.OutputTree, "ignored.txt"); err != nil || found {
		t.Fatalf("ignored output entered the candidate: found=%v err=%v", found, err)
	}
	indexAfter, err := os.ReadFile(indexPath)
	if err != nil || string(indexAfter) != string(indexBefore) {
		t.Fatalf("capture changed the real index: %v", err)
	}
	if got := integrationGitOutput(t, fixture.dir, "diff", "--cached", "--name-only"); got != "staged.txt" {
		t.Fatalf("staged paths = %q, want the human's staged.txt", got)
	}
	if got := integrationGitOutput(t, fixture.dir, "rev-parse", "HEAD"); got != headBefore {
		t.Fatalf("capture moved HEAD from %s to %s", headBefore, got)
	}
	if got := integrationGitOutput(t, fixture.dir, "rev-list", "--count", "HEAD"); got != countBefore {
		t.Fatalf("capture created a commit: count %s became %s", countBefore, got)
	}
	if _, err := lease.Read(fixture.root, result.Lease.Record.ID); !errors.Is(err, lease.ErrLeaseMissing) {
		t.Fatalf("lease record = %v, want removed after settlement", err)
	}
	tombstone, err := lease.TombstonePath(fixture.root, result.Lease.Record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tombstone); err != nil {
		t.Fatalf("lease tombstone missing: %v", err)
	}
	if _, err := os.Stat(result.Lease.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lease worktree still exists: %v", err)
	}
	if registry := integrationGitOutput(t, fixture.dir, "worktree", "list", "--porcelain"); strings.Contains(registry, result.Lease.Worktree) {
		t.Fatalf("lease worktree is still registered:\n%s", registry)
	}
	grant, err := fixture.grants.Load(t.Context(), result.Attempt.Grant)
	if err != nil || grant.State != domaingrant.StateCompleted {
		t.Fatalf("grant = %+v, %v; want completed", grant, err)
	}
	mainOutput, err := os.ReadFile(filepath.Join(fixture.dir, "worker.txt"))
	if err != nil || string(mainOutput) != "base output\n" {
		t.Fatalf("main worktree changed: %q, %v", mainOutput, err)
	}
}

func TestLeasedDispatchRealSurfaceViolationSettlesBeforeCleaningTheLease(t *testing.T) {
	fixture := newIntegrationFixture(t, 9)
	fixture.runtime.path = "outside.txt"
	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, lease.ErrSurfaceViolation) || result.Attempt.Outcome != run.OutcomeFailed {
		t.Fatalf("Dispatch() = %+v, want failed surface enforcement", result)
	}
	t.Cleanup(func() {
		if err := gitx.RemoveWorktree(fixture.dir, result.Lease.Worktree); err != nil && !errors.Is(err, gitx.ErrWorktreeMissing) {
			t.Errorf("test worktree cleanup: %v", err)
		}
	})
	if result.Run.Candidate != fixture.planned.Candidate || result.Attempt.OutputTree != "" {
		t.Fatalf("failed worker replaced the candidate: run=%+v attempt=%+v", result.Run.Candidate, result.Attempt)
	}
	if _, err := lease.Read(fixture.root, result.Lease.Record.ID); !errors.Is(err, lease.ErrLeaseMissing) {
		t.Fatalf("lease record = %v, want removed after failed settlement", err)
	}
	tombstone, err := lease.TombstonePath(fixture.root, result.Lease.Record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tombstone); err != nil {
		t.Fatalf("lease tombstone missing: %v", err)
	}
	if _, err := os.Stat(result.Lease.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed-attempt worktree still exists: %v", err)
	}
	grant, err := fixture.grants.Load(t.Context(), result.Attempt.Grant)
	if err != nil || grant.State != domaingrant.StateFailed {
		t.Fatalf("grant = %+v, %v; want failed", grant, err)
	}
}

func TestLeasedDispatchMismatchedCandidateFailureClosesItsLeaseAndReplayIsIdempotent(t *testing.T) {
	fixture := newIntegrationFixture(t, 11)
	candidatePath := filepath.Join(fixture.dir, "candidate.txt")
	if err := os.WriteFile(candidatePath, []byte("candidate output\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	integrationGitOutput(t, fixture.dir, "add", "candidate.txt")
	candidateTree := integrationGitOutput(t, fixture.dir, "write-tree")
	integrationGitOutput(t, fixture.dir, "reset", "--hard", fixture.planned.Candidate.Base)
	if candidateTree == fixture.planned.Candidate.Tree {
		t.Fatal("candidate tree did not differ from the resolved base tree")
	}

	authority := fixture.planned.Authority
	authority.Candidate = run.Candidate{Base: fixture.planned.Candidate.Base, Tree: candidateTree}
	var runID run.RunID
	runID[0], runID[31] = 12, 12
	var stepID run.StepID
	stepID[0], stepID[31] = 13, 13
	if _, err := runstore.Start(fixture.runsRoot, runID, stepID, authority, fixture.planned.Routing); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	genesis, err := runstore.Latest(fixture.runsRoot, runID)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	planKey, err := run.ParseIdempotencyKey("plan-mismatched-candidate")
	if err != nil {
		t.Fatal(err)
	}
	planned, _, err := runstore.Apply(fixture.runsRoot, run.Command{RunID: runID, Expected: genesis.Revision, Key: planKey, Kind: run.CommandPlan})
	if err != nil {
		t.Fatalf("Apply(plan) error = %v", err)
	}
	dispatchKey, err := run.ParseIdempotencyKey("dispatch-mismatched-candidate")
	if err != nil {
		t.Fatal(err)
	}
	runtime := &writingRuntime{path: "worker.txt"}
	deps := fixture.deps
	deps.Runtime = runtime
	opts := fixture.opts
	opts.RunID, opts.Expected, opts.Key = runID, planned.Revision, dispatchKey

	first := delegate.Dispatch(t.Context(), opts, deps)
	t.Cleanup(func() {
		if first.Lease.Worktree != "" {
			if err := gitx.RemoveWorktree(fixture.dir, first.Lease.Worktree); err != nil && !errors.Is(err, gitx.ErrWorktreeMissing) {
				t.Errorf("test worktree cleanup: %v", err)
			}
		}
	})
	if !errors.Is(first.Err, delegate.ErrBaseMismatch) || errors.Is(first.Err, lease.ErrLeaseChanged) {
		t.Fatalf("Dispatch() error = %v, want only the pre-dispatch base mismatch", first.Err)
	}
	if first.Attempt.Outcome != run.OutcomeFailed || first.Run.State != run.StateCorrectionRequired || first.Run.Candidate != planned.Candidate {
		t.Fatalf("mismatched candidate was not durably settled as failed: run=%+v attempt=%+v", first.Run, first.Attempt)
	}
	if first.Lease.Record.BaseTree == candidateTree || first.Lease.Record.BaseTree != fixture.planned.Candidate.Tree {
		t.Fatalf("lease base = %s, candidate = %s, resolved base = %s", first.Lease.Record.BaseTree, candidateTree, fixture.planned.Candidate.Tree)
	}
	if first.Cleanup.Kind != domainlease.KindStale || !first.Cleanup.WorktreeRemoved || !first.Cleanup.RecordRemoved {
		t.Fatalf("cleanup = %+v, want the exact failed lease removed", first.Cleanup)
	}
	if _, err := lease.Read(fixture.root, first.Lease.Record.ID); !errors.Is(err, lease.ErrLeaseMissing) {
		t.Fatalf("lease record = %v, want removed after failed settlement", err)
	}
	if _, err := os.Stat(first.Lease.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed-attempt worktree still exists: %v", err)
	}
	tombstone, err := lease.TombstonePath(fixture.root, first.Lease.Record.ID)
	if err != nil {
		t.Fatal(err)
	}
	tombstoneBefore, err := os.ReadFile(tombstone)
	if err != nil {
		t.Fatalf("read lease tombstone: %v", err)
	}

	second := delegate.Dispatch(t.Context(), opts, deps)
	if second.Code != delegate.CodeBlocked || !second.Replayed || second.Err != nil {
		t.Fatalf("replay Dispatch() = %+v, want the recorded failure without cleanup refusal", second)
	}
	if second.Attempt.ID != first.Attempt.ID || second.Lease.Record.ID != first.Lease.Record.ID {
		t.Fatalf("replay changed lease identity: first=%+v second=%+v", first.Lease.Record, second.Lease.Record)
	}
	if second.Cleanup.Kind != domainlease.KindNone || !second.Cleanup.WorktreeRemoved || !second.Cleanup.RecordRemoved {
		t.Fatalf("replay cleanup = %+v, want an idempotent no-op", second.Cleanup)
	}
	if runtime.starts != 1 || runtime.handle == nil || runtime.handle.calls != 0 {
		t.Fatalf("mismatched dispatch respent or executed: starts=%d handle=%+v", runtime.starts, runtime.handle)
	}
	tombstoneAfter, err := os.ReadFile(tombstone)
	if err != nil || string(tombstoneAfter) != string(tombstoneBefore) {
		t.Fatalf("replay changed the tombstone: equal=%v err=%v", string(tombstoneAfter) == string(tombstoneBefore), err)
	}
	if _, err := lease.Read(fixture.root, first.Lease.Record.ID); !errors.Is(err, lease.ErrLeaseMissing) {
		t.Fatalf("replay recreated the lease record: %v", err)
	}
	if _, err := os.Stat(first.Lease.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("replay recreated the lease worktree: %v", err)
	}
}

func integrationRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	integrationGitOutput(t, dir, "init")
	integrationGitOutput(t, dir, "config", "user.name", "odachi test")
	integrationGitOutput(t, dir, "config", "user.email", "test@odachi.local")
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, filepath.FromSlash(leasedTaskRel))), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(leasedTaskRel)), []byte(leasedDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "worker.txt"), []byte("base output\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("ignored.txt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	integrationGitOutput(t, dir, "add", "-A")
	integrationGitOutput(t, dir, "commit", "-m", "base")
	return dir
}

func integrationGitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out))
}
