package gitx

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// remoteRepo makes a repository with one commit and no remote.
func remoteRepo(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command(gitBinary(), append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(root, "a.md"), []byte("# a\n"), 0o644); err != nil {
		t.Fatalf("write a.md: %v", err)
	}
	git("add", "-A")
	git("commit", "-qm", "base")
	return root
}

// TestAProjectWithoutOriginAsksOnce: a project that never had an origin is the
// common case, and every check paid four git processes to learn it -a symref
// probe, two ref probes and the remote list. One question answers it (0378).
func TestAProjectWithoutOriginAsksOnce(t *testing.T) {
	root := remoteRepo(t)

	// Warm the answer path so the counter measures the probe, not the fixture.
	before := gitProcesses.Load()
	_, err := RemoteBase(root)
	asked := gitProcesses.Load() - before

	if !errors.Is(err, ErrNoOrigin) {
		t.Fatalf("RemoteBase on a repository without origin = %v, want ErrNoOrigin", err)
	}
	if asked != 1 {
		t.Errorf("a project without origin asked git %d times, want 1", asked)
	}
}

// TestAProjectWithOriginStillAnswers: the question is only cheap when the answer
// is absent. An origin with a fetched default branch still names it (0378).
func TestAProjectWithOriginStillAnswers(t *testing.T) {
	root := remoteRepo(t)
	for _, args := range [][]string{
		{"remote", "add", "origin", "https://example.com/odachi.git"},
		{"update-ref", "refs/remotes/origin/main", "HEAD"},
		{"symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main"},
	} {
		cmd := exec.Command(gitBinary(), append([]string{"-C", root}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}

	got, err := RemoteBase(root)
	if err != nil {
		t.Fatalf("RemoteBase with origin: %v", err)
	}
	if got != "origin/main" {
		t.Errorf("RemoteBase = %q, want origin/main", got)
	}
}

// TestTheRemoteListIsAskedOnce: every verb resolves the base before it reads a
// candidate, and each resolution listed the remotes again. The remotes of one
// repository do not change inside one process -odachi never adds or removes
// one-, so the list is asked once (0541).
func TestTheRemoteListIsAskedOnce(t *testing.T) {
	root := remoteRepo(t)

	before := gitProcesses.Load()
	if _, err := RemoteBase(root); !errors.Is(err, ErrNoOrigin) {
		t.Fatalf("RemoteBase = %v, want ErrNoOrigin", err)
	}
	first := gitProcesses.Load() - before
	if _, err := RemoteBase(root); !errors.Is(err, ErrNoOrigin) {
		t.Fatalf("RemoteBase again = %v, want ErrNoOrigin", err)
	}
	second := gitProcesses.Load() - before - first

	if first != 1 {
		t.Errorf("the first call asked git %d times, want 1", first)
	}
	if second != 0 {
		t.Errorf("the second call asked git %d times, want 0: the remote list was already known", second)
	}
}

// TestOneRemoteListPerRepository: the list is keyed by the repository, so a
// project that has an origin does not inherit the empty answer of another one
// that has none (0541).
func TestOneRemoteListPerRepository(t *testing.T) {
	withoutOrigin := remoteRepo(t)
	withOrigin := remoteRepo(t)
	for _, args := range [][]string{
		{"remote", "add", "origin", "https://example.com/odachi.git"},
		{"update-ref", "refs/remotes/origin/main", "HEAD"},
		{"symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main"},
	} {
		cmd := exec.Command(gitBinary(), append([]string{"-C", withOrigin}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}

	if _, err := RemoteBase(withoutOrigin); !errors.Is(err, ErrNoOrigin) {
		t.Fatalf("RemoteBase(without origin) = %v, want ErrNoOrigin", err)
	}
	got, err := RemoteBase(withOrigin)
	if err != nil {
		t.Fatalf("RemoteBase(with origin): %v", err)
	}
	if got != "origin/main" {
		t.Errorf("RemoteBase(with origin) = %q, want origin/main: one repository's answer was kept for another", got)
	}
}
