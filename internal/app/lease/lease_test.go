package lease_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	"github.com/biggs-100/odachi/internal/adapters/gitx"
	applease "github.com/biggs-100/odachi/internal/app/lease"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// git runs one git command in dir and fails the test on a non-zero exit.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(gitx.Binary(), append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=echo")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out))
}

// newRepo builds a real temporary repository with one commit.
func newRepo(t *testing.T) (root, base string) {
	t.Helper()
	root = t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "odachi test")
	git(t, root, "config", "user.email", "test@odachi.local")
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/demo\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "base")
	return root, git(t, root, "rev-parse", "HEAD")
}

// identity builds a non-zero run and attempt pair of the kind the run domain
// mints; the value only has to be present and canonical.
func identity(fill byte) (run.RunID, run.AttemptID) {
	var runID run.RunID
	var attemptID run.AttemptID
	runID[0] = fill
	attemptID[0] = fill + 1
	return runID, attemptID
}

// realGit wires the adapter the command wires in production.
type realGit struct{}

func (realGit) CommonDir(dir string) (string, error)       { return gitx.CommonDir(dir) }
func (realGit) Resolve(root, ref string) (string, error)   { return gitx.Resolve(root, ref) }
func (realGit) TreeOf(root, commit string) (string, error) { return gitx.TreeOf(root, commit) }
func (realGit) AddDetachedWorktree(root, path, base string) error {
	return gitx.AddDetachedWorktree(root, path, base)
}
func (realGit) RemoveWorktree(root, path string) error { return gitx.RemoveWorktree(root, path) }

// fixedClock pins the instant so the record's canonical spelling is assertable.
func fixedClock() time.Time { return time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC) }

func realDeps() applease.Deps {
	return applease.Deps{Git: realGit{}, Files: applease.Disk{}, Now: fixedClock}
}

// recordingFiles is the disk port with an injectable publication failure; the
// directories are real so collision and rollback behavior are observable.
type recordingFiles struct {
	publishErr error
	publishes  []string
}

func (files *recordingFiles) EnsureDir(path string, perm fs.FileMode) error {
	return os.MkdirAll(path, perm)
}

func (files *recordingFiles) Publish(path string, data []byte, perm fs.FileMode) error {
	files.publishes = append(files.publishes, path)
	if files.publishErr != nil {
		return files.publishErr
	}
	return fsx.PublishRecord(path, data, perm)
}

func (files *recordingFiles) RemoveRecord(path string) error { return fsx.RemoveRecord(path) }

// fakeGit records every edge it is asked to cross, so a refusal that must not
// reach git is provable.
type fakeGit struct {
	common    string
	commit    string
	tree      string
	addErr    error
	removeErr error
	calls     []string
}

func (fake *fakeGit) CommonDir(string) (string, error) {
	fake.calls = append(fake.calls, "CommonDir")
	return fake.common, nil
}

func (fake *fakeGit) Resolve(string, string) (string, error) {
	fake.calls = append(fake.calls, "Resolve")
	if fake.commit == "" {
		return "", errors.New("unknown revision")
	}
	return fake.commit, nil
}

func (fake *fakeGit) TreeOf(string, string) (string, error) {
	fake.calls = append(fake.calls, "TreeOf")
	return fake.tree, nil
}

func (fake *fakeGit) AddDetachedWorktree(string, string, string) error {
	fake.calls = append(fake.calls, "AddDetachedWorktree")
	return fake.addErr
}

func (fake *fakeGit) RemoveWorktree(string, string) error {
	fake.calls = append(fake.calls, "RemoveWorktree")
	return fake.removeErr
}

// storeRootOf is the clone store the lease hangs from, derived the way the
// command derives it.
func storeRootOf(t *testing.T, repoDir string) string {
	t.Helper()
	root, err := store.Root(repoDir, realGit{})
	if err != nil {
		t.Fatalf("store.Root() error = %v", err)
	}
	return root
}

// worktreeCount counts every registered worktree of the repository, main
// included, so a leftover lease is visible.
func worktreeCount(t *testing.T, repoDir string) int {
	t.Helper()
	count := 0
	for _, line := range strings.Split(git(t, repoDir, "worktree", "list", "--porcelain"), "\n") {
		if strings.HasPrefix(line, "worktree ") {
			count++
		}
	}
	return count
}

// TestCreateMakesOneDetachedWorktreePerAttemptAtTheBase: two attempts of one run
// are two leases, each a detached checkout of the same base tree, and each
// record is durably readable under the clone store.
func TestCreateMakesOneDetachedWorktreePerAttemptAtTheBase(t *testing.T) {
	repo, base := newRepo(t)
	runID, firstAttempt := identity(1)
	_, secondAttempt := identity(60)

	first, err := applease.Create(applease.Request{
		RepoDir:  repo,
		Run:      runID,
		Attempt:  firstAttempt,
		Owner:    "odachi-worker",
		Base:     base,
		Surfaces: []string{"internal/app/lease"},
	}, realDeps())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	wantTree := git(t, repo, "rev-parse", base+"^{tree}")
	if first.BaseTree != wantTree {
		t.Fatalf("BaseTree = %q, want %q", first.BaseTree, wantTree)
	}
	if first.Record.BaseCommit != base {
		t.Fatalf("record base commit = %q, want %q", first.Record.BaseCommit, base)
	}
	if first.Record.CreatedAt != "2026-11-28T10:00:00Z" {
		t.Fatalf("record created at = %q, want the canonical UTC instant", first.Record.CreatedAt)
	}
	if head := git(t, first.Worktree, "rev-parse", "HEAD"); head != base {
		t.Fatalf("worktree HEAD = %q, want %q", head, base)
	}
	if branch := git(t, first.Worktree, "rev-parse", "--abbrev-ref", "HEAD"); branch != "HEAD" {
		t.Fatalf("worktree branch = %q, want a detached HEAD", branch)
	}

	storeRoot := storeRootOf(t, repo)
	wantWorktree, err := applease.WorktreePath(storeRoot, first.Record.ID)
	if err != nil {
		t.Fatalf("WorktreePath() error = %v", err)
	}
	if first.Worktree != wantWorktree {
		t.Fatalf("Worktree = %q, want the store-derived %q", first.Worktree, wantWorktree)
	}
	recordPath, err := applease.RecordPath(storeRoot, first.Record.ID)
	if err != nil {
		t.Fatalf("RecordPath() error = %v", err)
	}
	if got, want := filepath.Dir(recordPath), store.Path(storeRoot, store.Leases); got != want {
		t.Fatalf("record directory = %q, want %q", got, want)
	}
	if _, err := os.Stat(recordPath); err != nil {
		t.Fatalf("published record: %v", err)
	}

	second, err := applease.Create(applease.Request{
		RepoDir:  repo,
		Run:      runID,
		Attempt:  secondAttempt,
		Owner:    "odachi-worker",
		Base:     base,
		Surfaces: []string{"internal/app/lease"},
	}, realDeps())
	if err != nil {
		t.Fatalf("Create(second attempt) error = %v", err)
	}
	if second.Worktree == first.Worktree {
		t.Fatal("two attempts share one worktree")
	}
	if second.BaseTree != first.BaseTree {
		t.Fatalf("second BaseTree = %q, want the same %q", second.BaseTree, first.BaseTree)
	}
	if count := worktreeCount(t, repo); count != 3 {
		t.Fatalf("worktree count = %d, want the main one plus two leases", count)
	}
}

// TestCreateRefusesADuplicateIdentityWithoutTouchingTheFirstLease: the identity
// is the run and the attempt, so a retry cannot move a lease to another base and
// cannot disturb the first worktree or record.
func TestCreateRefusesADuplicateIdentityWithoutTouchingTheFirstLease(t *testing.T) {
	repo, base := newRepo(t)
	runID, attempt := identity(1)
	request := applease.Request{
		RepoDir:  repo,
		Run:      runID,
		Attempt:  attempt,
		Owner:    "odachi-worker",
		Base:     base,
		Surfaces: []string{"internal/app/lease"},
	}

	first, err := applease.Create(request, realDeps())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	storeRoot := storeRootOf(t, repo)
	recordPath, err := applease.RecordPath(storeRoot, first.Record.ID)
	if err != nil {
		t.Fatalf("RecordPath() error = %v", err)
	}
	before, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatalf("read the published record: %v", err)
	}

	if err := os.WriteFile(filepath.Join(repo, "later.txt"), []byte("second\n"), 0o644); err != nil {
		t.Fatalf("write later.txt: %v", err)
	}
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-m", "later")

	request.Base = git(t, repo, "rev-parse", "HEAD")
	if _, err := applease.Create(request, realDeps()); !errors.Is(err, applease.ErrLeaseHeld) {
		t.Fatalf("Create(duplicate) error = %v, want ErrLeaseHeld", err)
	}

	after, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatalf("re-read the published record: %v", err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("the refused retry rewrote the first record")
	}
	if head := git(t, first.Worktree, "rev-parse", "HEAD"); head != base {
		t.Fatalf("first worktree HEAD = %q, want the untouched %q", head, base)
	}
	if count := worktreeCount(t, repo); count != 2 {
		t.Fatalf("worktree count = %d, want the main one plus the lease", count)
	}
}

// TestCreateRefusesAPathOrRecordThatIsAlreadyHeld: a lease is the pair, so a
// directory with no record and a record with no directory both name a held
// identity instead of being overwritten.
func TestCreateRefusesAPathOrRecordThatIsAlreadyHeld(t *testing.T) {
	t.Run("worktree path without a record", func(t *testing.T) {
		repo, base := newRepo(t)
		runID, attempt := identity(1)
		id, err := domainlease.NewID(runID, attempt)
		if err != nil {
			t.Fatalf("NewID() error = %v", err)
		}
		storeRoot := storeRootOf(t, repo)
		worktree, err := applease.WorktreePath(storeRoot, id)
		if err != nil {
			t.Fatalf("WorktreePath() error = %v", err)
		}
		if err := os.MkdirAll(worktree, 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}

		_, err = applease.Create(applease.Request{
			RepoDir: repo, Run: runID, Attempt: attempt, Owner: "odachi-worker",
			Base: base, Surfaces: []string{"internal/app/lease"},
		}, realDeps())
		if !errors.Is(err, applease.ErrLeaseHeld) {
			t.Fatalf("Create() error = %v, want ErrLeaseHeld", err)
		}
		recordPath, err := applease.RecordPath(storeRoot, id)
		if err != nil {
			t.Fatalf("RecordPath() error = %v", err)
		}
		if _, err := os.Stat(recordPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("refused Create() published a record: %v", err)
		}
	})

	t.Run("record without a worktree", func(t *testing.T) {
		repo, base := newRepo(t)
		runID, attempt := identity(1)
		id, err := domainlease.NewID(runID, attempt)
		if err != nil {
			t.Fatalf("NewID() error = %v", err)
		}
		storeRoot := storeRootOf(t, repo)
		recordPath, err := applease.RecordPath(storeRoot, id)
		if err != nil {
			t.Fatalf("RecordPath() error = %v", err)
		}
		if err := os.MkdirAll(filepath.Dir(recordPath), 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(recordPath, []byte("{}"), 0o600); err != nil {
			t.Fatalf("write record: %v", err)
		}

		_, err = applease.Create(applease.Request{
			RepoDir: repo, Run: runID, Attempt: attempt, Owner: "odachi-worker",
			Base: base, Surfaces: []string{"internal/app/lease"},
		}, realDeps())
		if !errors.Is(err, applease.ErrLeaseHeld) {
			t.Fatalf("Create() error = %v, want ErrLeaseHeld", err)
		}
		worktree, err := applease.WorktreePath(storeRoot, id)
		if err != nil {
			t.Fatalf("WorktreePath() error = %v", err)
		}
		if _, err := os.Stat(worktree); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("refused Create() created a worktree: %v", err)
		}
		if count := worktreeCount(t, repo); count != 1 {
			t.Fatalf("worktree count = %d, want only the main one", count)
		}
	})
}

// TestCreateRefusesWhileATombstoneExists: a tombstone owns the identity even
// after the old record is gone, so Create creates neither a worktree nor a
// record under it and never reuses the identity.
func TestCreateRefusesWhileATombstoneExists(t *testing.T) {
	repo, base := newRepo(t)
	runID, attempt := identity(1)
	id, err := domainlease.NewID(runID, attempt)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	storeRoot := storeRootOf(t, repo)
	tombstone := filepath.Join(store.Path(storeRoot, store.Leases), id.String()+".recovered")
	if err := os.MkdirAll(filepath.Dir(tombstone), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := fsx.PublishRecord(tombstone, []byte("tombstone\n"), 0o600); err != nil {
		t.Fatalf("publish tombstone: %v", err)
	}

	_, err = applease.Create(applease.Request{
		RepoDir: repo, Run: runID, Attempt: attempt, Owner: "odachi-worker",
		Base: base, Surfaces: []string{"internal/app/lease"},
	}, realDeps())
	if !errors.Is(err, applease.ErrLeaseHeld) {
		t.Fatalf("Create() error = %v, want ErrLeaseHeld", err)
	}

	worktree, err := applease.WorktreePath(storeRoot, id)
	if err != nil {
		t.Fatalf("WorktreePath() error = %v", err)
	}
	if _, err := os.Stat(worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("refused Create() created a worktree: %v", err)
	}
	recordPath, err := applease.RecordPath(storeRoot, id)
	if err != nil {
		t.Fatalf("RecordPath() error = %v", err)
	}
	if _, err := os.Stat(recordPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("refused Create() published a record: %v", err)
	}
	if count := worktreeCount(t, repo); count != 1 {
		t.Fatalf("worktree count = %d, want only the main one", count)
	}
}

// TestCreateRemovesTheWorktreeWhenTheRecordCannotBePublished: a lease without its
// record is not a lease, so a failed publication removes only the worktree this
// call created and reports the failure.
func TestCreateRemovesTheWorktreeWhenTheRecordCannotBePublished(t *testing.T) {
	repo, base := newRepo(t)
	runID, attempt := identity(1)
	files := &recordingFiles{publishErr: errors.New("disk full")}

	_, err := applease.Create(applease.Request{
		RepoDir: repo, Run: runID, Attempt: attempt, Owner: "odachi-worker",
		Base: base, Surfaces: []string{"internal/app/lease"},
	}, applease.Deps{Git: realGit{}, Files: files, Now: fixedClock})
	if err == nil {
		t.Fatal("Create() error = nil, want the publication failure")
	}
	if errors.Is(err, applease.ErrLeaseHeld) {
		t.Fatalf("Create() error = %v, want the publication failure, not a held lease", err)
	}
	if !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("Create() error = %v, want the publication cause", err)
	}
	if len(files.publishes) != 1 {
		t.Fatalf("publication attempts = %d, want exactly one", len(files.publishes))
	}

	id, err := domainlease.NewID(runID, attempt)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	worktree, err := applease.WorktreePath(storeRootOf(t, repo), id)
	if err != nil {
		t.Fatalf("WorktreePath() error = %v", err)
	}
	if _, err := os.Stat(worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unrecorded worktree was left behind: %v", err)
	}
	if count := worktreeCount(t, repo); count != 1 {
		t.Fatalf("worktree count = %d, want only the main one", count)
	}
}

// TestCreateRollsBackAndReportsHeldWhenTheRecordRaceIsLost: two creators can pass
// the existence check together; the loser of the no-replace publication removes
// its own worktree and names the held identity.
func TestCreateRollsBackAndReportsHeldWhenTheRecordRaceIsLost(t *testing.T) {
	repo, base := newRepo(t)
	runID, attempt := identity(1)
	files := &recordingFiles{publishErr: fmt.Errorf("stage: %w", fsx.ErrRecordExists)}

	_, err := applease.Create(applease.Request{
		RepoDir: repo, Run: runID, Attempt: attempt, Owner: "odachi-worker",
		Base: base, Surfaces: []string{"internal/app/lease"},
	}, applease.Deps{Git: realGit{}, Files: files, Now: fixedClock})
	if !errors.Is(err, applease.ErrLeaseHeld) {
		t.Fatalf("Create() error = %v, want ErrLeaseHeld", err)
	}

	id, err := domainlease.NewID(runID, attempt)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	worktree, err := applease.WorktreePath(storeRootOf(t, repo), id)
	if err != nil {
		t.Fatalf("WorktreePath() error = %v", err)
	}
	if _, err := os.Stat(worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the losing creator left its worktree behind: %v", err)
	}
}

// TestCreateJoinsAPublicationFailureWithACleanupFailure: when the rollback itself
// fails, that failure is reported beside the publication failure instead of being
// swallowed.
func TestCreateJoinsAPublicationFailureWithACleanupFailure(t *testing.T) {
	root, base := newRepo(t)
	runID, attempt := identity(1)
	fake := &fakeGit{
		common:    filepath.Join(root, ".git"),
		commit:    base,
		tree:      strings.Repeat("b", 40),
		removeErr: errors.New("worktree busy"),
	}
	files := &recordingFiles{publishErr: errors.New("disk full")}

	_, err := applease.Create(applease.Request{
		RepoDir: root, Run: runID, Attempt: attempt, Owner: "odachi-worker",
		Base: base, Surfaces: []string{"internal/app/lease"},
	}, applease.Deps{Git: fake, Files: files, Now: fixedClock})
	if err == nil {
		t.Fatal("Create() error = nil, want both failures")
	}
	for _, want := range []string{"disk full", "worktree busy"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("Create() error = %v, want it to join %q", err, want)
		}
	}
	if !slices.Contains(fake.calls, "RemoveWorktree") {
		t.Fatalf("cleanup calls = %v, want the rollback attempt", fake.calls)
	}
}

// TestCreateRefusesAnUnresolvableBaseBeforeAnyStoreMutation: a base that does not
// name a commit cannot produce a record, so nothing is created under the store.
func TestCreateRefusesAnUnresolvableBaseBeforeAnyStoreMutation(t *testing.T) {
	repo, _ := newRepo(t)
	runID, attempt := identity(1)

	_, err := applease.Create(applease.Request{
		RepoDir: repo, Run: runID, Attempt: attempt, Owner: "odachi-worker",
		Base: "no-such-ref", Surfaces: []string{"internal/app/lease"},
	}, realDeps())
	if !errors.Is(err, applease.ErrBaseUnresolved) {
		t.Fatalf("Create() error = %v, want ErrBaseUnresolved", err)
	}
	if _, err := os.Stat(storeRootOf(t, repo)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a refused base created the store: %v", err)
	}
	if count := worktreeCount(t, repo); count != 1 {
		t.Fatalf("worktree count = %d, want only the main one", count)
	}
}

// TestInvalidInputsReachNeitherGitNorTheStore: the draft is validated first, so a
// hostile owner, an identity-less attempt or a bad surface performs no mutation
// and asks git nothing.
func TestInvalidInputsReachNeitherGitNorTheStore(t *testing.T) {
	repo, base := newRepo(t)
	runID, attempt := identity(1)

	cases := map[string]struct {
		request applease.Request
		want    error
	}{
		"empty owner": {
			request: applease.Request{RepoDir: repo, Run: runID, Attempt: attempt, Owner: " ", Base: base, Surfaces: []string{"internal/app"}},
			want:    domainlease.ErrInvalidOwner,
		},
		"zero attempt": {
			request: applease.Request{RepoDir: repo, Run: runID, Owner: "odachi-worker", Base: base, Surfaces: []string{"internal/app"}},
			want:    domainlease.ErrInvalidIdentity,
		},
		"no surfaces": {
			request: applease.Request{RepoDir: repo, Run: runID, Attempt: attempt, Owner: "odachi-worker", Base: base},
			want:    domainlease.ErrInvalidSurface,
		},
		"absolute surface": {
			request: applease.Request{RepoDir: repo, Run: runID, Attempt: attempt, Owner: "odachi-worker", Base: base, Surfaces: []string{"/etc"}},
			want:    domainlease.ErrInvalidSurface,
		},
	}

	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			fake := &fakeGit{common: filepath.Join(repo, ".git")}
			_, err := applease.Create(testCase.request, applease.Deps{Git: fake, Files: &recordingFiles{}, Now: fixedClock})
			if !errors.Is(err, testCase.want) {
				t.Fatalf("Create() error = %v, want %v", err, testCase.want)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("refused Create() reached git: %v", fake.calls)
			}
			if _, err := os.Stat(filepath.Join(repo, ".git", "odachi")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("refused Create() touched the store: %v", err)
			}
		})
	}
}

// TestReadReturnsTheExactRecordAndRefusesMissingForeignOrUnknownOnes: the record
// is the lease, so a reader gets the same value back or a typed refusal, and a
// strict decoder refuses an unknown field or an unknown schema.
func TestReadReturnsTheExactRecordAndRefusesMissingForeignOrUnknownOnes(t *testing.T) {
	repo, base := newRepo(t)
	runID, firstAttempt := identity(1)
	_, secondAttempt := identity(2)

	created, err := applease.Create(applease.Request{
		RepoDir: repo, Run: runID, Attempt: firstAttempt, Owner: "odachi-worker",
		Base: base, Surfaces: []string{"internal/app/lease", "internal/domain/lease"},
	}, realDeps())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	storeRoot := storeRootOf(t, repo)

	read, err := applease.Read(storeRoot, created.Record.ID)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if !reflect.DeepEqual(read, created.Record) {
		t.Fatalf("Read() = %+v, want the exact %+v", read, created.Record)
	}
	if read.Surfaces[0] != "internal/app/lease" || read.Surfaces[1] != "internal/domain/lease" {
		t.Fatalf("Read() surfaces = %q, want the published order", read.Surfaces)
	}

	missing, err := domainlease.NewID(runID, secondAttempt)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	if _, err := applease.Read(storeRoot, missing); !errors.Is(err, applease.ErrLeaseMissing) {
		t.Fatalf("Read(missing) error = %v, want ErrLeaseMissing", err)
	}

	firstPath, err := applease.RecordPath(storeRoot, created.Record.ID)
	if err != nil {
		t.Fatalf("RecordPath() error = %v", err)
	}
	firstBytes, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	foreignPath, err := applease.RecordPath(storeRoot, missing)
	if err != nil {
		t.Fatalf("RecordPath() error = %v", err)
	}
	if err := os.WriteFile(foreignPath, firstBytes, 0o600); err != nil {
		t.Fatalf("write foreign record: %v", err)
	}
	if _, err := applease.Read(storeRoot, missing); !errors.Is(err, applease.ErrLeaseForeign) {
		t.Fatalf("Read(foreign) error = %v, want ErrLeaseForeign", err)
	}

	if err := os.WriteFile(firstPath, []byte(`{"schema":2}`), 0o600); err != nil {
		t.Fatalf("rewrite record: %v", err)
	}
	if _, err := applease.Read(storeRoot, created.Record.ID); !errors.Is(err, applease.ErrSchemaUnknown) {
		t.Fatalf("Read(unknown schema) error = %v, want ErrSchemaUnknown", err)
	}

	// The published record is complete and valid; one extra member is the only
	// difference, so only a strict decoder can refuse it.
	if len(firstBytes) == 0 || firstBytes[0] != '{' {
		t.Fatalf("published record is not one JSON object: %q", firstBytes)
	}
	unknownField := append([]byte(`{"unexpected":true,`), firstBytes[1:]...)
	if err := os.WriteFile(firstPath, unknownField, 0o600); err != nil {
		t.Fatalf("rewrite record: %v", err)
	}
	if _, err := applease.Read(storeRoot, created.Record.ID); !errors.Is(err, fsx.ErrRecordUnknownField) {
		t.Fatalf("Read(unknown field) error = %v, want ErrRecordUnknownField", err)
	}

	if err := os.WriteFile(firstPath, firstBytes, 0o600); err != nil {
		t.Fatalf("restore record: %v", err)
	}
	if _, err := applease.Read(storeRoot, created.Record.ID); err != nil {
		t.Fatalf("Read(the same record without the extra member) error = %v, want it accepted", err)
	}
}
