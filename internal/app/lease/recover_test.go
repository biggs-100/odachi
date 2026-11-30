package lease_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	"github.com/biggs-100/odachi/internal/adapters/gitx"
	applease "github.com/biggs-100/odachi/internal/app/lease"
	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/domain/grant"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// fixedAttempts answers settlement from a pinned value, so a test chooses the
// only authoritative fact a recovery run reads.
type fixedAttempts struct {
	settled bool
	aborted bool
	proof   applease.AbortProof
	err     error
	calls   []string
}

func (attempts *fixedAttempts) Settled(_ context.Context, runID run.RunID, attemptID run.AttemptID) (bool, error) {
	attempts.calls = append(attempts.calls, runID.String()+"/"+attemptID.String())
	return attempts.settled, attempts.err
}

// Aborted answers from the pinned flag, and only for the proof the test named:
// a different binding is never cleanup authority.
func (attempts *fixedAttempts) Aborted(_ context.Context, proof applease.AbortProof) (bool, error) {
	if !attempts.aborted || attempts.err != nil {
		return false, attempts.err
	}
	return sameAbortProof(proof, attempts.proof), nil
}

// sameAbortProof compares the whole binding, including the surface order.
func sameAbortProof(left, right applease.AbortProof) bool {
	return left.Run == right.Run &&
		left.Attempt == right.Attempt &&
		left.Lease == right.Lease &&
		left.Owner == right.Owner &&
		left.BaseCommit == right.BaseCommit &&
		left.BaseTree == right.BaseTree &&
		slices.Equal(left.Surfaces, right.Surfaces) &&
		left.CreatedAt == right.CreatedAt
}

// spyGit records every worktree removal a recovery run asks for, and can fail it.
type spyGit struct {
	realGit
	removeErr error
	removals  []string
}

func (spy *spyGit) RemoveWorktree(root, path string) error {
	spy.removals = append(spy.removals, path)
	if spy.removeErr != nil {
		return spy.removeErr
	}
	return gitx.RemoveWorktree(root, path)
}

// orderedFiles proves the cleanup order: the record is only removed once the
// worktree is gone. It can also fail the record removal.
type orderedFiles struct {
	applease.Disk
	worktree     string
	removeErr    error
	removals     []string
	worktreeGone bool
}

func (files *orderedFiles) RemoveRecord(path string) error {
	files.removals = append(files.removals, path)
	_, err := os.Lstat(files.worktree)
	files.worktreeGone = errors.Is(err, fs.ErrNotExist)
	if files.removeErr != nil {
		return files.removeErr
	}
	return files.Disk.RemoveRecord(path)
}

// leaseOf creates one real lease in repo and returns it.
func leaseOf(t *testing.T, repo, base string, fill byte) applease.Lease {
	t.Helper()
	runID, attempt := identity(fill)
	created, err := applease.Create(applease.Request{
		RepoDir:  repo,
		Run:      runID,
		Attempt:  attempt,
		Owner:    "odachi-worker",
		Base:     base,
		Surfaces: []string{"internal/app/lease"},
	}, realDeps())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	return created
}

// leasePaths is the record and worktree of one created lease.
func leasePaths(t *testing.T, repo string, created applease.Lease) (record, worktree string) {
	t.Helper()
	storeRoot := storeRootOf(t, repo)
	record, err := applease.RecordPath(storeRoot, created.Record.ID)
	if err != nil {
		t.Fatalf("RecordPath() error = %v", err)
	}
	worktree, err = applease.WorktreePath(storeRoot, created.Record.ID)
	if err != nil {
		t.Fatalf("WorktreePath() error = %v", err)
	}
	return record, worktree
}

// mustID mints the canonical identity of a run and attempt pair a test never
// creates a lease for.
func mustID(t *testing.T, fill byte) domainlease.ID {
	t.Helper()
	runID, attempt := identity(fill)
	id, err := domainlease.NewID(runID, attempt)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	return id
}

// requireMissing asserts the path holds nothing, without following a link.
func requireMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("%s still exists: %v", path, err)
	}
}

// requirePresent asserts the path still holds its entry.
func requirePresent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("%s was removed: %v", path, err)
	}
}

// tombstonePathOf names the durable tombstone of one identity, spelled the way
// the store publishes it.
func tombstonePathOf(t *testing.T, repo string, id domainlease.ID) string {
	t.Helper()
	return filepath.Join(store.Path(storeRootOf(t, repo), store.Leases), id.String()+".recovered")
}

// publishTombstone writes the bytes a recovery publishes before it deletes, so a
// test can model a run that crashed after the tombstone became durable.
func publishTombstone(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir tombstone: %v", err)
	}
	if err := fsx.PublishRecord(path, data, 0o600); err != nil {
		t.Fatalf("publish tombstone: %v", err)
	}
}

// recordBytes reads the canonical bytes a published record carries.
func recordBytes(t *testing.T, recordPath string) []byte {
	t.Helper()
	data, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	return data
}

// registeredWorktrees lists the paths the repository advertises, so a test can
// prove a registry entry outlived the directory it names.
func registeredWorktrees(t *testing.T, repoDir string) []string {
	t.Helper()
	var paths []string
	for _, line := range strings.Split(git(t, repoDir, "worktree", "list", "--porcelain"), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if printed, found := strings.CutPrefix(line, "worktree "); found {
			paths = append(paths, filepath.Clean(filepath.FromSlash(strings.TrimSpace(printed))))
		}
	}
	return paths
}

// requireRegistration asserts whether the repository still advertises one
// worktree path.
func requireRegistration(t *testing.T, repoDir, worktreePath string, want bool) {
	t.Helper()
	target := filepath.Clean(worktreePath)
	for _, registered := range registeredWorktrees(t, repoDir) {
		if registered == target || (runtime.GOOS == "windows" && strings.EqualFold(registered, target)) {
			if !want {
				t.Fatalf("the worktree registry still lists %s", target)
			}
			return
		}
	}
	if want {
		t.Fatalf("the worktree registry does not list %s", target)
	}
}

// TestRecoverRemovesASettledLeaseWorktreeBeforeItsRecord: a settled attempt is
// the only proof recovery accepts, and the worktree goes first because the record
// is the claim that lets a later run finish the cleanup.
func TestRecoverRemovesASettledLeaseWorktreeBeforeItsRecord(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)

	spy := &spyGit{}
	files := &orderedFiles{worktree: worktreePath}
	attempts := &fixedAttempts{settled: true}

	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: files, Attempts: attempts,
	})
	if err != nil {
		t.Fatalf("Recover() error = %v", err)
	}
	if len(outcomes) != 1 {
		t.Fatalf("outcomes = %d, want exactly one lease", len(outcomes))
	}
	got := outcomes[0]
	if got.Kind != domainlease.KindStale {
		t.Fatalf("outcome kind = %v, want stale", got.Kind)
	}
	if !got.WorktreeRemoved || !got.RecordRemoved {
		t.Fatalf("outcome removed worktree=%v record=%v, want both", got.WorktreeRemoved, got.RecordRemoved)
	}
	if !files.worktreeGone {
		t.Error("the record was removed before its worktree")
	}
	if want := []string{created.Record.Run.String() + "/" + created.Record.Attempt.String()}; !slices.Equal(attempts.calls, want) {
		t.Fatalf("settlement evidence asked for %v, want the record's attempt %v", attempts.calls, want)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	// The tombstone outlives the cleanup as durable evidence, so the same
	// identity can never be reused and a crashed run can be finished.
	requirePresent(t, tombstonePathOf(t, repo, created.Record.ID))
	if count := worktreeCount(t, repo); count != 1 {
		t.Fatalf("worktree count = %d, want only the main one", count)
	}
}

// TestRecoverPrunesAnOrphanRecordAfterASurvivableGitRefusal: a settled record
// whose worktree git already forgot is still an orphan; the cleanup asks git
// once, and the refusal is accepted only because a fresh inspection proves the
// path gone, so the record goes and the registry stays clean.
func TestRecoverPrunesAnOrphanRecordAfterASurvivableGitRefusal(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	git(t, repo, "worktree", "remove", "--force", worktreePath)

	spy := &spyGit{}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: &orderedFiles{worktree: worktreePath}, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Recover() error = %v", err)
	}
	if len(outcomes) != 1 {
		t.Fatalf("outcomes = %d, want exactly one lease", len(outcomes))
	}
	got := outcomes[0]
	if got.Kind != domainlease.KindOrphan {
		t.Fatalf("outcome kind = %v, want orphan", got.Kind)
	}
	if !got.WorktreeRemoved || !got.RecordRemoved {
		t.Fatalf("outcome removed worktree=%v record=%v, want both", got.WorktreeRemoved, got.RecordRemoved)
	}
	if len(spy.removals) != 1 || spy.removals[0] != worktreePath {
		t.Fatalf("orphan cleanup asked git to remove %v, want %s once", spy.removals, worktreePath)
	}
	requireMissing(t, recordPath)
	if count := worktreeCount(t, repo); count != 1 {
		t.Fatalf("worktree count = %d, want only the main one", count)
	}
}

// TestRecoverPrunesTheRegistryOfAWorktreeWhoseDirectoryVanished: deleting a
// detached worktree's directory leaves its registry entry behind, so a settled
// record authorizes one cleanup that asks git to prune the entry before the
// record goes.
func TestRecoverPrunesTheRegistryOfAWorktreeWhoseDirectoryVanished(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	if err := os.RemoveAll(worktreePath); err != nil {
		t.Fatalf("remove the worktree directory: %v", err)
	}
	requireRegistration(t, repo, worktreePath, true)

	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: realGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Recover() error = %v", err)
	}
	if len(outcomes) != 1 {
		t.Fatalf("outcomes = %d, want exactly one lease", len(outcomes))
	}
	if got := outcomes[0]; got.Kind != domainlease.KindOrphan {
		t.Fatalf("outcome kind = %v, want orphan", got.Kind)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	requireRegistration(t, repo, worktreePath, false)
	if count := worktreeCount(t, repo); count != 1 {
		t.Fatalf("worktree count = %d, want only the main one", count)
	}
}

// TestRecoverPreservesAPendingLease: a dispatched attempt with no result may be
// live, so its bytes and its worktree stay exactly as they were.
func TestRecoverPreservesAPendingLease(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	before, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}

	spy := &spyGit{}
	files := &orderedFiles{worktree: worktreePath}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: files, Attempts: &fixedAttempts{settled: false},
	})
	if err != nil {
		t.Fatalf("Recover() error = %v", err)
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindLiveOrUnknown {
		t.Fatalf("outcomes = %+v, want one live-or-unknown", outcomes)
	}
	after, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatalf("re-read record: %v", err)
	}
	if string(before) != string(after) {
		t.Fatal("recovery rewrote a pending record")
	}
	requirePresent(t, worktreePath)
	if len(spy.removals) != 0 || len(files.removals) != 0 {
		t.Fatalf("recovery touched a pending lease: git=%v files=%v", spy.removals, files.removals)
	}
}

// TestRecoverPreservesALeaseWhenTheJournalCannotBeRead: unreadable run evidence
// is not proof of death, so the failure is reported and nothing is removed.
func TestRecoverPreservesALeaseWhenTheJournalCannotBeRead(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	cause := errors.New("journal unreadable")

	spy := &spyGit{}
	files := &orderedFiles{worktree: worktreePath}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: files, Attempts: &fixedAttempts{err: cause},
	})
	if !errors.Is(err, cause) {
		t.Fatalf("Recover() error = %v, want the journal cause", err)
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindUnclassifiable {
		t.Fatalf("outcomes = %+v, want one unclassifiable", outcomes)
	}
	if outcomes[0].Err == nil {
		t.Fatal("the unclassifiable outcome hides the journal failure")
	}
	requirePresent(t, recordPath)
	requirePresent(t, worktreePath)
	if len(spy.removals) != 0 || len(files.removals) != 0 {
		t.Fatalf("recovery mutated a lease it could not prove: git=%v files=%v", spy.removals, files.removals)
	}
}

// TestRecoverPreservesAnUnrecordedWorktree: a checkout with no lease record is
// bound to no attempt, so it is reported and never deleted.
func TestRecoverPreservesAnUnrecordedWorktree(t *testing.T) {
	repo, _ := newRepo(t)
	id := mustID(t, 9)
	storeRoot := storeRootOf(t, repo)
	worktreePath, err := applease.WorktreePath(storeRoot, id)
	if err != nil {
		t.Fatalf("WorktreePath() error = %v", err)
	}
	if err := os.MkdirAll(worktreePath, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	spy := &spyGit{}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Recover() error = %v", err)
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindUnclassifiable {
		t.Fatalf("outcomes = %+v, want one unclassifiable", outcomes)
	}
	if outcomes[0].Name != id.String() {
		t.Fatalf("outcome name = %q, want the directory name %q", outcomes[0].Name, id.String())
	}
	requirePresent(t, worktreePath)
	if len(spy.removals) != 0 {
		t.Fatalf("an unrecorded worktree reached git: %v", spy.removals)
	}
}

// TestRecoverPreservesAMalformedRecord: a record this build cannot read proves
// no settlement, so its bytes stay and the failure is reported.
func TestRecoverPreservesAMalformedRecord(t *testing.T) {
	repo, _ := newRepo(t)
	id := mustID(t, 11)
	recordPath, err := applease.RecordPath(storeRootOf(t, repo), id)
	if err != nil {
		t.Fatalf("RecordPath() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(recordPath), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	broken := []byte(`{"schema":`)
	if err := os.WriteFile(recordPath, broken, 0o600); err != nil {
		t.Fatalf("write record: %v", err)
	}

	spy := &spyGit{}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err == nil {
		t.Fatal("Recover() error = nil, want the malformed record reported")
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindUnclassifiable {
		t.Fatalf("outcomes = %+v, want one unclassifiable", outcomes)
	}
	after, readErr := os.ReadFile(recordPath)
	if readErr != nil {
		t.Fatalf("the malformed record was removed: %v", readErr)
	}
	if string(after) != string(broken) {
		t.Fatalf("the malformed record changed to %q", after)
	}
	if len(spy.removals) != 0 {
		t.Fatalf("a malformed record reached git: %v", spy.removals)
	}
}

// TestRecoverPreservesAForeignRecord: a record whose own identity is another
// lease proves nothing about the name it sits under.
func TestRecoverPreservesAForeignRecord(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	sourceRecord, sourceWorktree := leasePaths(t, repo, created)
	data, err := os.ReadFile(sourceRecord)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	git(t, repo, "worktree", "remove", "--force", sourceWorktree)
	if err := os.Remove(sourceRecord); err != nil {
		t.Fatalf("remove source record: %v", err)
	}

	foreign := mustID(t, 20)
	foreignPath, err := applease.RecordPath(storeRootOf(t, repo), foreign)
	if err != nil {
		t.Fatalf("RecordPath() error = %v", err)
	}
	if err := os.WriteFile(foreignPath, data, 0o600); err != nil {
		t.Fatalf("write foreign record: %v", err)
	}

	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: &spyGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err == nil {
		t.Fatal("Recover() error = nil, want the foreign record reported")
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindUnclassifiable {
		t.Fatalf("outcomes = %+v, want one unclassifiable", outcomes)
	}
	if !errors.Is(outcomes[0].Err, applease.ErrLeaseForeign) {
		t.Fatalf("outcome error = %v, want ErrLeaseForeign", outcomes[0].Err)
	}
	requirePresent(t, foreignPath)
}

// TestRecoverKeepsTheRecordWhenTheWorktreeCannotBeRemoved: a failed worktree
// removal leaves the lease whole, because a record without its worktree would
// hide the failure.
func TestRecoverKeepsTheRecordWhenTheWorktreeCannotBeRemoved(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	busy := errors.New("worktree busy")

	spy := &spyGit{removeErr: busy}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if !errors.Is(err, busy) {
		t.Fatalf("Recover() error = %v, want the removal failure", err)
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindStale {
		t.Fatalf("outcomes = %+v, want one stale", outcomes)
	}
	if outcomes[0].RecordRemoved {
		t.Fatal("the record was removed after its worktree removal failed")
	}
	requirePresent(t, recordPath)
	requirePresent(t, worktreePath)
}

// TestRecoverReportsARecordRemovalFailure: the worktree is gone but the record is
// not, and that half-finished cleanup is an error, not a success.
func TestRecoverReportsARecordRemovalFailure(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	busy := errors.New("record busy")

	files := &orderedFiles{worktree: worktreePath, removeErr: busy}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: &spyGit{}, Files: files, Attempts: &fixedAttempts{settled: true},
	})
	if !errors.Is(err, busy) {
		t.Fatalf("Recover() error = %v, want the record removal failure", err)
	}
	if len(outcomes) != 1 || !outcomes[0].WorktreeRemoved || outcomes[0].RecordRemoved {
		t.Fatalf("outcomes = %+v, want the worktree removed and the record kept", outcomes)
	}
	requirePresent(t, recordPath)
	requireMissing(t, worktreePath)
}

// pairedAttempts blocks every recovery call until two have read settlement, so
// the marker claim race is exercised without waiting on a shelf.
type pairedAttempts struct {
	settled bool
	mu      sync.Mutex
	reached int
	ready   chan struct{}
}

func newPairedAttempts(settled bool) *pairedAttempts {
	return &pairedAttempts{settled: settled, ready: make(chan struct{})}
}

func (attempts *pairedAttempts) Settled(ctx context.Context, _ run.RunID, _ run.AttemptID) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	attempts.mu.Lock()
	attempts.reached++
	if attempts.reached == 2 {
		close(attempts.ready)
	}
	ready := attempts.ready
	attempts.mu.Unlock()
	select {
	case <-ready:
		return attempts.settled, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// Aborted keeps the paired fake's answer pinned: the race tests never rely on an
// abort, so an abort proof is never cleanup authority here.
func (attempts *pairedAttempts) Aborted(ctx context.Context, _ applease.AbortProof) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return false, nil
}

// tombstoneRaceFiles models the no-replace tombstone publication: exactly one
// recovery call wins, and every later publisher meets ErrRecordExists.
type tombstoneRaceFiles struct {
	applease.Disk
	mu        sync.Mutex
	published bool
	publishes []string
	removals  []string
}

func (files *tombstoneRaceFiles) Publish(path string, data []byte, perm fs.FileMode) error {
	if !strings.HasSuffix(path, ".recovered") {
		return files.Disk.Publish(path, data, perm)
	}
	files.mu.Lock()
	defer files.mu.Unlock()
	if files.published {
		return fmt.Errorf("stage: %w", fsx.ErrRecordExists)
	}
	files.published = true
	files.publishes = append(files.publishes, path)
	return files.Disk.Publish(path, data, perm)
}

func (files *tombstoneRaceFiles) RemoveRecord(path string) error {
	files.mu.Lock()
	files.removals = append(files.removals, path)
	files.mu.Unlock()
	return files.Disk.RemoveRecord(path)
}

// countingGit records concurrent worktree removals safely.
type countingGit struct {
	realGit
	mu       sync.Mutex
	removals []string
}

func (git *countingGit) RemoveWorktree(root, path string) error {
	git.mu.Lock()
	git.removals = append(git.removals, path)
	git.mu.Unlock()
	return realGit{}.RemoveWorktree(root, path)
}

// TestRecoverPublishesOneTombstoneForTwoConcurrentFreshCleanups: two recoveries
// prove the same lease dead, but only the one that publishes the tombstone may
// delete; the loser observes no tombstone at its start, loses the publication and
// reports in-progress without a false failure or any mutation.
func TestRecoverPublishesOneTombstoneForTwoConcurrentFreshCleanups(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	tombstone := tombstonePathOf(t, repo, created.Record.ID)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	git := &countingGit{}
	files := &tombstoneRaceFiles{}
	recovery := applease.Recovery{Git: git, Files: files, Attempts: newPairedAttempts(true)}

	type result struct {
		outcomes []applease.Outcome
		err      error
	}
	results := make([]result, 2)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for index := range results {
		wg.Go(func() {
			<-start
			results[index].outcomes, results[index].err = applease.Recover(ctx, repo, recovery)
		})
	}
	close(start)
	wg.Wait()

	cleaned, spurned := 0, 0
	for _, result := range results {
		if result.err != nil {
			t.Fatalf("Recover() error = %v, want the loser spared", result.err)
		}
		for _, outcome := range result.outcomes {
			switch {
			case outcome.Kind == domainlease.KindStale && outcome.WorktreeRemoved && outcome.RecordRemoved:
				cleaned++
			case outcome.Kind == domainlease.KindLiveOrUnknown:
				spurned++
			}
		}
	}
	if cleaned != 1 {
		t.Fatalf("cleaned leases = %d, want exactly one", cleaned)
	}
	if spurned != 1 {
		t.Fatalf("in-progress outcomes = %d, want exactly one losing recovery", spurned)
	}
	if len(files.publishes) != 1 || files.publishes[0] != tombstone {
		t.Fatalf("tombstone publications = %v, want %s once", files.publishes, tombstone)
	}
	if len(git.removals) != 1 || git.removals[0] != worktreePath {
		t.Fatalf("worktree removals = %v, want %s once", git.removals, worktreePath)
	}
	recordRemovals := 0
	for _, path := range files.removals {
		if path == recordPath {
			recordRemovals++
		}
	}
	if recordRemovals != 1 {
		t.Fatalf("record removals = %v, want the record once", files.removals)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	requirePresent(t, tombstone)
}

// replacingGit rewrites the record while removing the worktree, so recovery must
// re-read immediately before the unlink and refuse to delete the new value.
type replacingGit struct {
	realGit
	recordPath string
}

func (git replacingGit) RemoveWorktree(root, path string) error {
	if err := gitx.RemoveWorktree(root, path); err != nil {
		return err
	}
	data, err := os.ReadFile(git.recordPath)
	if err != nil {
		return err
	}
	changed := strings.Replace(string(data), `"owner":"odachi-worker"`, `"owner":"intruder"`, 1)
	return os.WriteFile(git.recordPath, []byte(changed), 0o600)
}

// TestRecoverRefusesWhenTheRecordChangesDuringCleanup: the record inspected is
// not the record on disk any more, so the unlink is refused and the value stays.
func TestRecoverRefusesWhenTheRecordChangesDuringCleanup(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	before, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}

	files := &orderedFiles{worktree: worktreePath}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: replacingGit{recordPath: recordPath}, Files: files, Attempts: &fixedAttempts{settled: true},
	})
	if err == nil {
		t.Fatal("Recover() error = nil, want the changed record refused")
	}
	if len(outcomes) != 1 || outcomes[0].RecordRemoved {
		t.Fatalf("outcomes = %+v, want the record preserved", outcomes)
	}
	after, readErr := os.ReadFile(recordPath)
	if readErr != nil {
		t.Fatalf("the changed record was removed: %v", readErr)
	}
	if string(after) == string(before) {
		t.Fatal("the replacement record was not preserved")
	}
	for _, path := range files.removals {
		if path == recordPath {
			t.Fatal("recovery unlinked a record that changed under it")
		}
	}
	requireMissing(t, worktreePath)
}

// vanishingGit deletes the record while removing the worktree, so the unlink
// finds an absent name that is already gone.
type vanishingGit struct {
	realGit
	recordPath string
}

func (git vanishingGit) RemoveWorktree(root, path string) error {
	if err := gitx.RemoveWorktree(root, path); err != nil {
		return err
	}
	return os.Remove(git.recordPath)
}

// TestRecoverTreatsARecordGoneBeforeUnlinkAsAlreadyRemoved: a record that
// vanished under the cleanup is not a failure, because there is nothing left to
// unlink and the worktree is already gone.
func TestRecoverTreatsARecordGoneBeforeUnlinkAsAlreadyRemoved(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)

	files := &orderedFiles{worktree: worktreePath}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: vanishingGit{recordPath: recordPath}, Files: files, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Recover() error = %v, want no false failure", err)
	}
	if errors.Is(err, fsx.ErrRecordMissing) {
		t.Fatalf("Recover() error = %v, want the absent record accepted", err)
	}
	if len(outcomes) != 1 || !outcomes[0].WorktreeRemoved || !outcomes[0].RecordRemoved {
		t.Fatalf("outcomes = %+v, want the worktree and the absent record settled", outcomes)
	}
	for _, path := range files.removals {
		if path == recordPath {
			t.Fatal("recovery unlinked a record that was already gone")
		}
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
}

// vanishOnPublishFiles publishes the tombstone and then unlinks the record, so a
// test can model the crash window where the durable evidence exists and the claim
// it replaces is already gone.
type vanishOnPublishFiles struct {
	applease.Disk
	recordPath string
}

func (files *vanishOnPublishFiles) Publish(path string, data []byte, perm fs.FileMode) error {
	if err := files.Disk.Publish(path, data, perm); err != nil {
		return err
	}
	if !strings.HasSuffix(path, ".recovered") {
		return nil
	}
	return files.RemoveRecord(files.recordPath)
}

// TestRecoverRemovesTheWorktreeWhenTheRecordVanishesBeforeCleanup: the tombstone
// is the cleanup authority, so a record that vanished between its classification
// and the worktree removal must not leave the checked-out worktree alive.
func TestRecoverRemovesTheWorktreeWhenTheRecordVanishesBeforeCleanup(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	tombstone := tombstonePathOf(t, repo, created.Record.ID)

	spy := &spyGit{}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: &vanishOnPublishFiles{recordPath: recordPath}, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Recover() error = %v, want no false failure", err)
	}
	if len(outcomes) != 1 {
		t.Fatalf("outcomes = %+v, want one cleanup", outcomes)
	}
	got := outcomes[0]
	if !got.WorktreeRemoved || !got.RecordRemoved {
		t.Fatalf("outcome removed worktree=%v record=%v, want both", got.WorktreeRemoved, got.RecordRemoved)
	}
	if len(spy.removals) != 1 || spy.removals[0] != worktreePath {
		t.Fatalf("worktree removals = %v, want %s once", spy.removals, worktreePath)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	requirePresent(t, tombstone)
	requireRegistration(t, repo, worktreePath, false)
}

// missingUnlinkFiles deletes the record and then reports ErrRecordMissing, so a
// test can prove that losing the unlink race is not a false failure.
type missingUnlinkFiles struct {
	applease.Disk
	recordPath string
	removals   []string
}

func (files *missingUnlinkFiles) RemoveRecord(path string) error {
	files.removals = append(files.removals, path)
	if path != files.recordPath {
		return files.Disk.RemoveRecord(path)
	}
	if err := files.Disk.RemoveRecord(path); err != nil {
		return err
	}
	return fmt.Errorf("stage: %w", fsx.ErrRecordMissing)
}

// TestRecoverResumesWhenTheTombstoneAndRecordMatch: a crash after the tombstone
// became durable and before any deletion leaves both entries; the pair resumes
// the cleanup, and the tombstone stays as the durable evidence.
func TestRecoverResumesWhenTheTombstoneAndRecordMatch(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	tombstone := tombstonePathOf(t, repo, created.Record.ID)
	publishTombstone(t, tombstone, recordBytes(t, recordPath))

	attempts := &fixedAttempts{settled: true}
	spy := &spyGit{}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: attempts,
	})
	if err != nil {
		t.Fatalf("Recover() error = %v", err)
	}
	if len(outcomes) != 1 {
		t.Fatalf("outcomes = %+v, want one resumed cleanup", outcomes)
	}
	got := outcomes[0]
	if got.Kind != domainlease.KindStale || !got.WorktreeRemoved || !got.RecordRemoved {
		t.Fatalf("outcome = %+v, want the tombstoned lease cleaned", got)
	}
	if len(attempts.calls) != 1 || attempts.calls[0] != created.Record.Run.String()+"/"+created.Record.Attempt.String() {
		t.Fatalf("settlement calls = %v, want the tombstone's run/attempt once", attempts.calls)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	requirePresent(t, tombstone)
}

// TestRecoverResumesWorktreeCleanupFromATombstoneWithoutItsRecord: a crash after
// the record was unlinked but before the worktree was removed leaves the
// tombstone as the only claim; it resumes the worktree and registry cleanup and
// stays afterwards.
func TestRecoverResumesWorktreeCleanupFromATombstoneWithoutItsRecord(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	tombstone := tombstonePathOf(t, repo, created.Record.ID)
	publishTombstone(t, tombstone, recordBytes(t, recordPath))
	if err := os.Remove(recordPath); err != nil {
		t.Fatalf("remove record: %v", err)
	}

	spy := &spyGit{}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Recover() error = %v", err)
	}
	if len(outcomes) != 1 {
		t.Fatalf("outcomes = %+v, want one resumed cleanup", outcomes)
	}
	got := outcomes[0]
	if got.Kind != domainlease.KindStale || !got.WorktreeRemoved || !got.RecordRemoved {
		t.Fatalf("outcome = %+v, want the worktree and the absent record settled", got)
	}
	if len(spy.removals) != 1 || spy.removals[0] != worktreePath {
		t.Fatalf("worktree removals = %v, want %s once", spy.removals, worktreePath)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	requirePresent(t, tombstone)
	requireRegistration(t, repo, worktreePath, false)
}

// TestRecoverPreservesAChangedRecordBesideItsTombstone: a record that no longer
// matches its tombstone is not the value the tombstone proved dead, so it is
// preserved and reported and nothing is removed.
func TestRecoverPreservesAChangedRecordBesideItsTombstone(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	tombstone := tombstonePathOf(t, repo, created.Record.ID)
	publishTombstone(t, tombstone, recordBytes(t, recordPath))

	changed := bytes.Replace(recordBytes(t, recordPath), []byte(`"owner":"odachi-worker"`), []byte(`"owner":"intruder"`), 1)
	if err := os.WriteFile(recordPath, changed, 0o600); err != nil {
		t.Fatalf("write changed record: %v", err)
	}

	spy := &spyGit{}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err == nil {
		t.Fatal("Recover() error = nil, want the changed record reported")
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindUnclassifiable {
		t.Fatalf("outcomes = %+v, want one unclassifiable", outcomes)
	}
	after, readErr := os.ReadFile(recordPath)
	if readErr != nil {
		t.Fatalf("the changed record was removed: %v", readErr)
	}
	if !bytes.Equal(after, changed) {
		t.Fatalf("the changed record changed to %q", after)
	}
	requirePresent(t, worktreePath)
	requirePresent(t, tombstone)
	if len(spy.removals) != 0 {
		t.Fatalf("a changed record reached git: %v", spy.removals)
	}
}

// TestRecoverTreatsAnUnlinkThatFindsTheRecordGoneAsSuccess: the unlink loser is
// not a false failure, because the record is already gone and the cleanup is done.
func TestRecoverTreatsAnUnlinkThatFindsTheRecordGoneAsSuccess(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)

	files := &missingUnlinkFiles{recordPath: recordPath}
	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: &spyGit{}, Files: files, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Recover() error = %v, want the missing record accepted", err)
	}
	if len(outcomes) != 1 || !outcomes[0].WorktreeRemoved || !outcomes[0].RecordRemoved {
		t.Fatalf("outcomes = %+v, want the worktree and the absent record settled", outcomes)
	}
	requireMissing(t, recordPath)
	requireMissing(t, worktreePath)
	requirePresent(t, tombstonePathOf(t, repo, created.Record.ID))
}

// TestRecoverPreservesAMalformedTombstone: a tombstone this build cannot read is
// not cleanup authority, so its bytes stay and the failure is reported.
func TestRecoverPreservesAMalformedTombstone(t *testing.T) {
	repo, _ := newRepo(t)
	id := mustID(t, 13)
	tombstone := tombstonePathOf(t, repo, id)
	broken := []byte(`{"schema":`)
	publishTombstone(t, tombstone, broken)

	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: &spyGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err == nil {
		t.Fatal("Recover() error = nil, want the malformed tombstone reported")
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindUnclassifiable {
		t.Fatalf("outcomes = %+v, want one unclassifiable", outcomes)
	}
	after, readErr := os.ReadFile(tombstone)
	if readErr != nil {
		t.Fatalf("the malformed tombstone was removed: %v", readErr)
	}
	if !bytes.Equal(after, broken) {
		t.Fatalf("the malformed tombstone changed to %q", after)
	}
}

// TestRecoverPreservesAMismatchedTombstone: a tombstone whose encoded identity is
// another lease proves nothing about the name it sits under, so it is preserved
// and reported.
func TestRecoverPreservesAMismatchedTombstone(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)
	data := recordBytes(t, recordPath)
	git(t, repo, "worktree", "remove", "--force", worktreePath)
	if err := os.Remove(recordPath); err != nil {
		t.Fatalf("remove record: %v", err)
	}

	other := mustID(t, 22)
	tombstone := tombstonePathOf(t, repo, other)
	publishTombstone(t, tombstone, data)

	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: &spyGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err == nil {
		t.Fatal("Recover() error = nil, want the mismatched tombstone reported")
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindUnclassifiable {
		t.Fatalf("outcomes = %+v, want one unclassifiable", outcomes)
	}
	if !errors.Is(outcomes[0].Err, applease.ErrLeaseForeign) {
		t.Fatalf("outcome error = %v, want ErrLeaseForeign", outcomes[0].Err)
	}
	requirePresent(t, tombstone)
}

// TestRecoverPerformsNoMutationOnACancelledContext: cancellation is not evidence,
// so a run that starts cancelled touches nothing.
func TestRecoverPerformsNoMutationOnACancelledContext(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	spy := &spyGit{}
	files := &orderedFiles{worktree: worktreePath}
	outcomes, err := applease.Recover(ctx, repo, applease.Recovery{
		Git: spy, Files: files, Attempts: &fixedAttempts{settled: true},
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Recover() error = %v, want context.Canceled", err)
	}
	if len(outcomes) != 0 {
		t.Fatalf("outcomes = %+v, want none", outcomes)
	}
	requirePresent(t, recordPath)
	requirePresent(t, worktreePath)
	if len(spy.removals) != 0 || len(files.removals) != 0 {
		t.Fatalf("a cancelled run mutated the lease: git=%v files=%v", spy.removals, files.removals)
	}
}

// TestRecoverPreservesANonDirectoryWorktreeEntry: a file or a link where a lease
// worktree belongs is an entry this build did not create, so it is reported and
// kept.
func TestRecoverPreservesANonDirectoryWorktreeEntry(t *testing.T) {
	repo, _ := newRepo(t)
	id := mustID(t, 12)
	storeRoot := storeRootOf(t, repo)
	worktreePath, err := applease.WorktreePath(storeRoot, id)
	if err != nil {
		t.Fatalf("WorktreePath() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(worktreePath), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(worktreePath, []byte("not a worktree"), 0o600); err != nil {
		t.Fatalf("write worktree entry: %v", err)
	}

	outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
		Git: &spyGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
	})
	if err != nil {
		t.Fatalf("Recover() error = %v, want the entry reported, not failed", err)
	}
	if len(outcomes) != 1 || outcomes[0].Kind != domainlease.KindUnclassifiable {
		t.Fatalf("outcomes = %+v, want one unclassifiable", outcomes)
	}
	requirePresent(t, worktreePath)
}

// unregisteredGit removes the worktree and then answers the refusal git gives for
// a path it does not register, so the one accepted race is provable: the path is
// gone and only the record is left to prune.
type unregisteredGit struct{ realGit }

func (unregisteredGit) RemoveWorktree(root, path string) error {
	if err := gitx.RemoveWorktree(root, path); err != nil {
		return err
	}
	return fmt.Errorf("%w: %s", gitx.ErrWorktreeMissing, path)
}

// TestRecoverAcceptsAnUnregisteredWorktreeOnlyWhenItIsGone: git refusing a path
// it does not register is survivable only when nothing exists there; a path that
// is still present is not a lease to delete.
func TestRecoverAcceptsAnUnregisteredWorktreeOnlyWhenItIsGone(t *testing.T) {
	t.Run("the path is gone", func(t *testing.T) {
		repo, base := newRepo(t)
		created := leaseOf(t, repo, base, 1)
		recordPath, worktreePath := leasePaths(t, repo, created)

		outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
			Git: unregisteredGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
		})
		if err != nil {
			t.Fatalf("Recover() error = %v", err)
		}
		if len(outcomes) != 1 || !outcomes[0].RecordRemoved {
			t.Fatalf("outcomes = %+v, want the record pruned", outcomes)
		}
		requireMissing(t, recordPath)
		requireMissing(t, worktreePath)
	})

	t.Run("the path is still present", func(t *testing.T) {
		repo, base := newRepo(t)
		created := leaseOf(t, repo, base, 1)
		recordPath, worktreePath := leasePaths(t, repo, created)

		spy := &spyGit{removeErr: fmt.Errorf("%w: %s", gitx.ErrWorktreeMissing, worktreePath)}
		outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
			Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true},
		})
		if !errors.Is(err, gitx.ErrWorktreeMissing) {
			t.Fatalf("Recover() error = %v, want the refusal reported", err)
		}
		if len(outcomes) != 1 || outcomes[0].RecordRemoved {
			t.Fatalf("outcomes = %+v, want the record kept", outcomes)
		}
		requirePresent(t, recordPath)
		requirePresent(t, worktreePath)
	})
}

// TestRecoverRefusesANilContext: a service without a context cannot be cancelled,
// so it refuses instead of running unbounded.
func TestRecoverRefusesANilContext(t *testing.T) {
	repo, _ := newRepo(t)
	//nolint:staticcheck // a nil context is the very input this test proves refused.
	if _, err := applease.Recover(nil, repo, applease.Recovery{Git: &spyGit{}, Files: applease.Disk{}, Attempts: &fixedAttempts{}}); err == nil {
		t.Fatal("Recover(nil context) error = nil, want a refusal")
	}
}

// TestRecoverRefusesAnUnwiredService: a nil edge fails closed before anything is
// inspected or removed.
func TestRecoverRefusesAnUnwiredService(t *testing.T) {
	repo, base := newRepo(t)
	created := leaseOf(t, repo, base, 1)
	recordPath, worktreePath := leasePaths(t, repo, created)

	cases := map[string]applease.Recovery{
		"no git":      {Files: applease.Disk{}, Attempts: &fixedAttempts{settled: true}},
		"no files":    {Git: &spyGit{}, Attempts: &fixedAttempts{settled: true}},
		"no attempts": {Git: &spyGit{}, Files: applease.Disk{}},
	}
	for name, recovery := range cases {
		t.Run(name, func(t *testing.T) {
			outcomes, err := applease.Recover(t.Context(), repo, recovery)
			if err == nil {
				t.Fatal("Recover() error = nil, want the missing dependency")
			}
			if len(outcomes) != 0 {
				t.Fatalf("outcomes = %+v, want none", outcomes)
			}
			requirePresent(t, recordPath)
			requirePresent(t, worktreePath)
		})
	}
}

// journalFixture is one real run store and the attempt it records.
type journalFixture struct {
	repo    string
	store   string
	run     run.RunID
	attempt run.AttemptID
}

// journalRunID mints a canonical run identity.
func journalRunID(fill byte) run.RunID {
	runID, _ := identity(fill)
	return runID
}

// journalAttemptID mints a canonical attempt identity distinct from the run.
func journalAttemptID(fill byte) run.AttemptID {
	_, attempt := identity(fill)
	return attempt
}

// journalGrant mints a canonical grant identity.
func journalGrant(fill byte) grant.ID {
	var id grant.ID
	id[0], id[31] = fill, fill
	return id
}

// journalAuthority is the authorization a seeded run holds.
func journalAuthority(t *testing.T) run.Authority {
	t.Helper()
	digest, err := run.ParseDigest(strings.Repeat("a", 64))
	if err != nil {
		t.Fatalf("digest is invalid: %v", err)
	}
	return run.Authority{
		Mode: run.ModeChange,
		Task: run.Task{
			Path:        "odd/tasks/0370-deliver-recoverable-leased.md",
			Digest:      digest,
			Step:        "T1",
			Requirement: "R1",
		},
		Candidate: run.Candidate{Base: strings.Repeat("1", 40), Tree: strings.Repeat("2", 40)},
		Surfaces:  []string{"internal/app/lease"},
		Commands:  []string{"go test ./internal/app/lease"},
		Policy:    run.Revision(3),
		Timeout:   30 * time.Minute,
	}
}

// journalRouting is the delegated writer route a seeded run records.
func journalRouting() run.Routing {
	return run.Routing{
		Phase:     run.PhaseImplement,
		Evidence:  run.Evidence{Calls: 1, Lookups: 2, Output: 3000, Context: 9000},
		Resumable: true,
		Risks:     []run.Risk{run.RiskConcurrency},
		Route: run.Route{
			Kind:    run.RouteDelegated,
			Reason:  run.ReasonContextBackstop,
			Trigger: "T1 exceeds the inline evidence budget",
			Mission: &run.Mission{
				Role:        run.RoleWorker,
				Surfaces:    []string{"internal/app/lease"},
				Commands:    []string{"go test ./internal/app/lease"},
				Skills:      []string{".agents/skills/tests/SKILL.md"},
				ReturnBound: 2200,
			},
		},
	}
}

// seedJournal writes a real run store: a planned run, then one dispatched
// worker attempt, settled when the test asks for terminal evidence.
func seedJournal(t *testing.T, settled bool) journalFixture {
	t.Helper()
	repo, _ := newRepo(t)
	storeRoot := storeRootOf(t, repo)
	runsRoot := store.Path(storeRoot, store.Runs)
	fixture := journalFixture{
		repo:    repo,
		store:   storeRoot,
		run:     journalRunID(1),
		attempt: journalAttemptID(10),
	}
	if _, err := runstore.Start(runsRoot, fixture.run, run.StepID(fixture.run), journalAuthority(t), journalRouting()); err != nil {
		t.Fatalf("runstore.Start() error = %v", err)
	}
	latest, err := runstore.Latest(runsRoot, fixture.run)
	if err != nil {
		t.Fatalf("runstore.Latest() error = %v", err)
	}
	key, err := run.ParseIdempotencyKey("plan-1")
	if err != nil {
		t.Fatalf("ParseIdempotencyKey() error = %v", err)
	}
	planned, _, err := runstore.Apply(runsRoot, run.Command{
		RunID: fixture.run, Expected: latest.Revision, Key: key, Kind: run.CommandPlan,
	})
	if err != nil {
		t.Fatalf("runstore.Apply(plan) error = %v", err)
	}

	mission, err := planned.MissionFor(run.RoleWorker)
	if err != nil {
		t.Fatalf("MissionFor(worker) error = %v", err)
	}
	attempt := run.Attempt{
		ID:        fixture.attempt,
		Run:       fixture.run,
		Role:      run.RoleWorker,
		Runtime:   "opencode",
		Grant:     journalGrant(20),
		Session:   "ses_recover_1",
		Candidate: planned.Candidate,
		Mission:   mission,
		Outcome:   run.OutcomePending,
	}
	if _, _, err := runstore.Apply(runsRoot, run.Command{
		RunID: fixture.run, Expected: planned.Revision, Key: run.IdempotencyKey("dispatch-1"),
		Kind: run.CommandDispatch, Attempt: &attempt,
	}); err != nil {
		t.Fatalf("runstore.Apply(dispatch) error = %v", err)
	}
	if !settled {
		return fixture
	}

	latest, err = runstore.Latest(runsRoot, fixture.run)
	if err != nil {
		t.Fatalf("runstore.Latest(after dispatch) error = %v", err)
	}
	finished := attempt
	finished.Outcome = run.OutcomeSucceeded
	finished.ObservedModel = "vendor/default"
	finished.OutputTree = strings.Repeat("3", 40)
	finished.StartedAt = "2026-11-28T10:00:00Z"
	finished.FinishedAt = "2026-11-28T10:05:00Z"
	if _, _, err := runstore.Apply(runsRoot, run.Command{
		RunID: fixture.run, Expected: latest.Revision, Key: run.IdempotencyKey("settle-1"),
		Kind: run.CommandSettle, Attempt: &finished,
	}); err != nil {
		t.Fatalf("runstore.Apply(settle) error = %v", err)
	}
	return fixture
}

// TestJournalProvesASettledAttempt: a terminal outcome is the one answer that
// authorizes cleanup.
func TestJournalProvesASettledAttempt(t *testing.T) {
	fixture := seedJournal(t, true)
	journal := applease.NewJournal(fixture.store)

	settled, err := journal.Settled(t.Context(), fixture.run, fixture.attempt)
	if err != nil {
		t.Fatalf("Settled() error = %v", err)
	}
	if !settled {
		t.Fatal("Settled() = false for a succeeded attempt")
	}
}

// TestJournalTreatsPendingMissingAndUnknownAsNoProof: only a terminal outcome is
// proof, so a pending attempt, an absent run and an absent attempt answer false
// without an error.
func TestJournalTreatsPendingMissingAndUnknownAsNoProof(t *testing.T) {
	tests := []struct {
		name      string
		repo      func(t *testing.T) (string, run.RunID, run.AttemptID)
		wantError bool
	}{
		{
			name: "pending attempt",
			repo: func(t *testing.T) (string, run.RunID, run.AttemptID) {
				t.Helper()
				fixture := seedJournal(t, false)
				return fixture.store, fixture.run, fixture.attempt
			},
		},
		{
			name: "missing run",
			repo: func(t *testing.T) (string, run.RunID, run.AttemptID) {
				t.Helper()
				repo, _ := newRepo(t)
				return storeRootOf(t, repo), journalRunID(70), journalAttemptID(71)
			},
		},
		{
			name: "attempt never dispatched",
			repo: func(t *testing.T) (string, run.RunID, run.AttemptID) {
				t.Helper()
				fixture := seedJournal(t, true)
				return fixture.store, fixture.run, journalAttemptID(72)
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			storeRoot, runID, attemptID := tc.repo(t)
			settled, err := applease.NewJournal(storeRoot).Settled(t.Context(), runID, attemptID)
			if tc.wantError && err == nil {
				t.Fatal("Settled() error = nil, want a refusal")
			}
			if !tc.wantError {
				if err != nil {
					t.Fatalf("Settled() error = %v", err)
				}
				if settled {
					t.Fatal("Settled() = true without a terminal outcome")
				}
			}
		})
	}
}

// TestJournalFailsClosedOnMalformedEvidence: damaged run evidence is an error,
// never a false answer that would preserve or delete on a guess.
func TestJournalFailsClosedOnMalformedEvidence(t *testing.T) {
	fixture := seedJournal(t, true)
	runsRoot := store.Path(fixture.store, store.Runs)
	snapshots := filepath.Join(runsRoot, fixture.run.String(), "snapshots")
	entries, err := os.ReadDir(snapshots)
	if err != nil {
		t.Fatalf("ReadDir(snapshots) error = %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("the seeded run holds no snapshot")
	}
	tail := filepath.Join(snapshots, entries[len(entries)-1].Name())
	if err := os.WriteFile(tail, []byte(`{"schema":`), 0o600); err != nil {
		t.Fatalf("corrupt the tail snapshot: %v", err)
	}

	settled, err := applease.NewJournal(fixture.store).Settled(t.Context(), fixture.run, fixture.attempt)
	if err == nil {
		t.Fatalf("Settled() = %v, nil after a corrupt snapshot, want an error", settled)
	}
	if settled {
		t.Fatal("Settled() = true from malformed evidence")
	}
}

// TestRecoverRemovesOnlyTheExactAbortProof: recovery accepts an abort as proof
// of death only for the exact lease binding it names; a changed proof preserves
// the record, the worktree and publishes no tombstone.
func TestRecoverRemovesOnlyTheExactAbortProof(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*applease.AbortProof)
		aborted bool
		want    domainlease.Kind
	}{
		{name: "exact proof", aborted: true, want: domainlease.KindStale},
		{name: "another lease", aborted: true, change: func(proof *applease.AbortProof) { proof.Lease = "ff" + proof.Lease[2:] }},
		{name: "another base tree", aborted: true, change: func(proof *applease.AbortProof) { proof.BaseTree = alternateCloseHash(proof.BaseTree) }},
		{name: "another created at", aborted: true, change: func(proof *applease.AbortProof) { proof.CreatedAt = "2026-11-29T10:00:01Z" }},
		{name: "not recorded", aborted: false},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			repo, base := newRepo(t)
			created := leaseOf(t, repo, base, 12)
			recordPath, worktreePath := leasePaths(t, repo, created)
			proof := applease.AbortProofOf(created.Record)
			if testCase.change != nil {
				testCase.change(&proof)
			}
			spy := &spyGit{}

			outcomes, err := applease.Recover(t.Context(), repo, applease.Recovery{
				Git: spy, Files: applease.Disk{}, Attempts: &fixedAttempts{aborted: testCase.aborted, proof: proof},
			})
			if err != nil {
				t.Fatalf("Recover() error = %v", err)
			}
			if len(outcomes) != 1 {
				t.Fatalf("outcomes = %+v, want one lease", outcomes)
			}
			removed := outcomes[0].WorktreeRemoved && outcomes[0].RecordRemoved
			wantRemoved := testCase.want == domainlease.KindStale
			if removed != wantRemoved {
				t.Fatalf("Recover() removed = %v, want %v (outcome %+v)", removed, wantRemoved, outcomes[0])
			}
			if wantRemoved {
				requireMissing(t, recordPath)
				requireMissing(t, worktreePath)
				return
			}
			requirePresent(t, recordPath)
			requirePresent(t, worktreePath)
			requireMissing(t, tombstonePathOf(t, repo, created.Record.ID))
			if len(spy.removals) != 0 {
				t.Fatalf("an unproven abort reached git: %v", spy.removals)
			}
		})
	}
}

// TestJournalProvesOnlyAMatchingAbort: the journal answers an abort proof from
// the run it reconstructs, and every field of the binding must match.
func TestJournalProvesOnlyAMatchingAbort(t *testing.T) {
	fixture := newJournalAbortFixture(t)
	journal := applease.NewJournal(fixture.storeRoot)

	proved, err := journal.Aborted(t.Context(), fixture.proof)
	if err != nil || !proved {
		t.Fatalf("Aborted(exact proof) = %v, %v; want true", proved, err)
	}
	changed := []struct {
		name   string
		change func(*applease.AbortProof)
	}{
		{name: "lease", change: func(proof *applease.AbortProof) { proof.Lease = "ff" + proof.Lease[2:] }},
		{name: "owner", change: func(proof *applease.AbortProof) { proof.Owner = "intruder" }},
		{name: "base commit", change: func(proof *applease.AbortProof) { proof.BaseCommit = alternateCloseHash(proof.BaseCommit) }},
		{name: "base tree", change: func(proof *applease.AbortProof) { proof.BaseTree = alternateCloseHash(proof.BaseTree) }},
		{name: "surfaces", change: func(proof *applease.AbortProof) { proof.Surfaces = []string{"other.txt"} }},
		{name: "created at", change: func(proof *applease.AbortProof) { proof.CreatedAt = "2026-11-29T10:00:01Z" }},
		{name: "attempt", change: func(proof *applease.AbortProof) { proof.Attempt = journalAttemptID(77) }},
	}
	for _, testCase := range changed {
		t.Run(testCase.name, func(t *testing.T) {
			proof := fixture.proof
			proof.Surfaces = slices.Clone(proof.Surfaces)
			testCase.change(&proof)
			proved, err := journal.Aborted(t.Context(), proof)
			if err != nil {
				t.Fatalf("Aborted(%s) error = %v", testCase.name, err)
			}
			if proved {
				t.Fatalf("Aborted(%s) = true for a changed binding", testCase.name)
			}
		})
	}
	if proved, err := journal.Aborted(t.Context(), applease.AbortProof{Run: fixture.run}); err == nil || proved {
		t.Fatalf("Aborted(incomplete proof) = %v, %v; want a refusal", proved, err)
	}
}

// journalAbortFixture is a real run store holding a plan and one durable abort,
// plus the exact lease binding that abort names.
type journalAbortFixture struct {
	storeRoot string
	run       run.RunID
	proof     applease.AbortProof
}

// newJournalAbortFixture writes a planned run and appends the abort a failed
// dispatch records. The lease identity is the one the lease domain derives, so
// the proof is the binding a real record would carry.
func newJournalAbortFixture(t *testing.T) journalAbortFixture {
	t.Helper()
	repo, _ := newRepo(t)
	storeRoot := storeRootOf(t, repo)
	runsRoot := store.Path(storeRoot, store.Runs)
	runID := journalRunID(3)
	if _, err := runstore.Start(runsRoot, runID, run.StepID(runID), journalAuthority(t), journalRouting()); err != nil {
		t.Fatalf("runstore.Start() error = %v", err)
	}
	genesis, err := runstore.Latest(runsRoot, runID)
	if err != nil {
		t.Fatalf("runstore.Latest() error = %v", err)
	}
	planned, _, err := runstore.Apply(runsRoot, run.Command{
		RunID: runID, Expected: genesis.Revision, Key: run.IdempotencyKey("plan-1"), Kind: run.CommandPlan,
	})
	if err != nil {
		t.Fatalf("runstore.Apply(plan) error = %v", err)
	}
	key, err := run.ParseIdempotencyKey("dispatch-1")
	if err != nil {
		t.Fatalf("ParseIdempotencyKey() error = %v", err)
	}
	attempt, err := run.AttemptIDFor(runID, key)
	if err != nil {
		t.Fatalf("AttemptIDFor() error = %v", err)
	}
	lease, err := domainlease.NewID(runID, attempt)
	if err != nil {
		t.Fatalf("domainlease.NewID() error = %v", err)
	}
	record := domainlease.Record{
		ID: lease, Run: runID, Attempt: attempt,
		Owner:      "odachi/" + runID.String(),
		BaseCommit: planned.Candidate.Base, BaseTree: planned.Candidate.Tree,
		Surfaces: []string{"internal/app/lease"}, CreatedAt: "2026-11-29T10:00:00Z",
	}
	if err := record.Validate(); err != nil {
		t.Fatalf("lease record is invalid: %v", err)
	}
	abort := run.Abort{
		Run: runID, Key: key, Attempt: attempt, Stage: run.AbortGrantIssue,
		Reason: "the delegation grant could not be issued",
		Lease:  run.LeaseID(lease), Owner: record.Owner,
		BaseCommit: record.BaseCommit, BaseTree: record.BaseTree,
		Surfaces: record.Surfaces, CreatedAt: record.CreatedAt, OccurredAt: "2026-11-29T10:00:05Z",
	}
	if _, _, err := runstore.Apply(runsRoot, run.Command{
		RunID: runID, Expected: planned.Revision, Key: key, Kind: run.CommandAbort, Abort: &abort,
	}); err != nil {
		t.Fatalf("runstore.Apply(abort) error = %v", err)
	}
	return journalAbortFixture{storeRoot: storeRoot, run: runID, proof: applease.AbortProofOf(record)}
}
