package gitx

import (
	"errors"
	"path/filepath"
	"testing"
)

// TestCommonDirAsksGitOnce: every store operation resolves the clone's common
// directory, and the same repository asked twice for the same question paid two
// git processes for one answer. The answer is a property of the repository, not
// of the moment it is asked, so a process asks once (0540).
func TestCommonDirAsksGitOnce(t *testing.T) {
	root := remoteRepo(t)

	before := gitProcesses.Load()
	if _, err := CommonDir(root); err != nil {
		t.Fatalf("CommonDir: %v", err)
	}
	first := gitProcesses.Load() - before
	if _, err := CommonDir(root); err != nil {
		t.Fatalf("CommonDir again: %v", err)
	}
	second := gitProcesses.Load() - before - first

	if first != 1 {
		t.Errorf("the first call asked git %d times, want 1", first)
	}
	if second != 0 {
		t.Errorf("the second call asked git %d times, want 0: the answer was already known", second)
	}
}

// TestOneCommonDirPerRepository: the cache is keyed by the repository, so two
// repositories in one process keep two answers. A single remembered directory
// would hand the second repository the first one's store (0540).
func TestOneCommonDirPerRepository(t *testing.T) {
	first, second := remoteRepo(t), remoteRepo(t)

	fromFirst, err := CommonDir(first)
	if err != nil {
		t.Fatalf("CommonDir(first): %v", err)
	}
	fromSecond, err := CommonDir(second)
	if err != nil {
		t.Fatalf("CommonDir(second): %v", err)
	}
	if filepath.Clean(fromFirst) == filepath.Clean(fromSecond) {
		t.Errorf("both repositories answered %q; one answer cannot name two stores", fromFirst)
	}
}

// TestACommonDirFailureIsNotRemembered: a folder that is not a repository can
// become one -`git init` is the first verb of a project-, so the failure is an
// answer about now, not a fact to keep (0540).
func TestACommonDirFailureIsNotRemembered(t *testing.T) {
	plain := t.TempDir()

	if _, err := CommonDir(plain); !errors.Is(err, ErrNoRepository) {
		t.Fatalf("CommonDir outside a repository = %v, want ErrNoRepository", err)
	}
	if _, err := run(plain, "init", "-q"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	if _, err := CommonDir(plain); err != nil {
		t.Fatalf("CommonDir after init: %v: the earlier failure was remembered", err)
	}
}
