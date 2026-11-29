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
func (integrationGit) AddDetachedWorktree(root, path, base string) error {
	return gitx.AddDetachedWorktree(root, path, base)
}
func (integrationGit) RemoveWorktree(root, path string) error { return gitx.RemoveWorktree(root, path) }
func (integrationGit) Changes(ctx context.Context, dir, baseTree string) ([]domainlease.Change, error) {
	return gitx.WorktreeChanges(ctx, dir, baseTree)
}

type realLeaseCreator struct{ deps lease.Deps }

func (creator realLeaseCreator) Create(request lease.Request) (lease.Lease, error) {
	return lease.Create(request, creator.deps)
}

type writingRuntime struct {
	path   string
	result delegate.HandleResult
	handle *writingHandle
}

func (runtime *writingRuntime) StartFresh(_ context.Context, request delegate.FreshRequest) (delegate.FreshHandle, error) {
	runtime.handle = &writingHandle{dir: request.Dir, path: runtime.path, result: runtime.result}
	return runtime.handle, nil
}

type writingHandle struct {
	dir    string
	path   string
	result delegate.HandleResult
	calls  int
}

func (handle *writingHandle) Session() delegate.Session {
	return delegate.Session{ID: domaingrant.SessionID("ses_integration_worker"), Model: "anthropic/claude-sonnet-4"}
}

func (handle *writingHandle) Execute(_ context.Context, _ delegate.WorkerExecutionRequest) (delegate.HandleResult, error) {
	handle.calls++
	if err := os.WriteFile(filepath.Join(handle.dir, filepath.FromSlash(handle.path)), []byte("worker output\n"), 0o644); err != nil {
		return delegate.HandleResult{}, err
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
		Candidate: run.Candidate{Base: base, Tree: tree}, Surfaces: []string{"worker.txt"},
		Commands: []string{leasedCommand}, Policy: run.Revision(1), Timeout: time.Hour,
	}
	mission := run.Mission{
		Role: run.RoleWorker, Surfaces: []string{"worker.txt"}, Commands: []string{leasedCommand},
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

func TestLeasedDispatchUsesARealLeaseAndLeavesOutputCapturePending(t *testing.T) {
	fixture := newIntegrationFixture(t, 7)
	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if result.Code != delegate.CodeOK || result.Err != nil {
		t.Fatalf("Dispatch() = %+v", result)
	}
	t.Cleanup(func() {
		if err := gitx.RemoveWorktree(fixture.dir, result.Lease.Worktree); err != nil {
			t.Errorf("test worktree cleanup: %v", err)
		}
	})
	if result.Attempt.Outcome != run.OutcomePending || result.Attempt.OutputTree != "" {
		t.Fatalf("T1 captured or settled output: %+v", result.Attempt)
	}
	if fixture.runtime.handle == nil || fixture.runtime.handle.calls != 1 {
		t.Fatalf("worker handle = %+v, want one execution", fixture.runtime.handle)
	}
	output, err := os.ReadFile(filepath.Join(result.Lease.Worktree, "worker.txt"))
	if err != nil || string(output) != "worker output\n" {
		t.Fatalf("leased output = %q, %v", output, err)
	}
	mainOutput, err := os.ReadFile(filepath.Join(fixture.dir, "worker.txt"))
	if err != nil || string(mainOutput) != "base output\n" {
		t.Fatalf("main worktree changed: %q, %v", mainOutput, err)
	}
	record, err := lease.Read(fixture.root, result.Lease.Record.ID)
	if err != nil || record.ID != result.Lease.Record.ID {
		t.Fatalf("lease record = %+v, %v", record, err)
	}
	grant, err := fixture.grants.Load(t.Context(), result.Attempt.Grant)
	if err != nil || grant.State != domaingrant.StateBound {
		t.Fatalf("grant = %+v, %v; want bound", grant, err)
	}
}

func TestLeasedDispatchRealSurfaceViolationKeepsLeaseForRecovery(t *testing.T) {
	fixture := newIntegrationFixture(t, 9)
	fixture.runtime.path = "outside.txt"
	result := delegate.Dispatch(t.Context(), fixture.opts, fixture.deps)
	if !errors.Is(result.Err, lease.ErrSurfaceViolation) || result.Attempt.Outcome != run.OutcomeFailed {
		t.Fatalf("Dispatch() = %+v, want failed surface enforcement", result)
	}
	t.Cleanup(func() {
		if err := gitx.RemoveWorktree(fixture.dir, result.Lease.Worktree); err != nil {
			t.Errorf("test worktree cleanup: %v", err)
		}
	})
	record, err := lease.Read(fixture.root, result.Lease.Record.ID)
	if err != nil || record.ID != result.Lease.Record.ID {
		t.Fatalf("lease record = %+v, %v; want the unrecovered lease", record, err)
	}
	if _, err := os.Stat(filepath.Join(result.Lease.Worktree, "outside.txt")); err != nil {
		t.Fatalf("violating output was removed before recovery: %v", err)
	}
	grant, err := fixture.grants.Load(t.Context(), result.Attempt.Grant)
	if err != nil || grant.State != domaingrant.StateFailed {
		t.Fatalf("grant = %+v, %v; want failed", grant, err)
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
