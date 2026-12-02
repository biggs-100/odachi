package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// stagedRepo makes a repository with three staged files and returns its root.
func stagedRepo(t *testing.T) string {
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
	for _, name := range []string{"a.md", "b.md", "c.md"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("# "+name+"\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	git("add", "-A")
	return root
}

// TestOneStagedTreePerIndex: the commit hook reads every artifact of one commit
// from the index, and every read copied the index and asked git for its tree
// again -two processes per artifact, two hundred artifacts, three and a half
// minutes per commit (0377). The tree is a function of the index and nothing
// else, so one read of one index is one tree.
func TestOneStagedTreePerIndex(t *testing.T) {
	root := stagedRepo(t)

	before := stagedWriteTrees.Load()
	for _, name := range []string{"a.md", "b.md", "c.md"} {
		if _, ok, err := StagedFile(root, name); err != nil || !ok {
			t.Fatalf("StagedFile(%s) = %v, %v", name, ok, err)
		}
	}
	if got := stagedWriteTrees.Load() - before; got != 1 {
		t.Errorf("three reads of one index asked git for the tree %d times, want 1", got)
	}
}

// TestAChangedIndexIsReadAgain: the cache is only right while its key is the
// whole input. Staging another file changes the index, and the next read must
// see the new bytes instead of the tree the old index produced (0377).
func TestAChangedIndexIsReadAgain(t *testing.T) {
	root := stagedRepo(t)

	if _, ok, err := StagedFile(root, "a.md"); err != nil || !ok {
		t.Fatalf("StagedFile(a.md) = %v, %v", ok, err)
	}
	path := filepath.Join(root, "d.md")
	if err := os.WriteFile(path, []byte("# d\n"), 0o644); err != nil {
		t.Fatalf("write d.md: %v", err)
	}
	if out, err := exec.Command(gitBinary(), "-C", root, "add", "-A").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v: %s", err, out)
	}

	body, ok, err := StagedFile(root, "d.md")
	if err != nil || !ok {
		t.Fatalf("StagedFile(d.md) after staging it = %v, %v", ok, err)
	}
	if string(body) != "# d\n" {
		t.Errorf("the changed index was read from the old tree: %q", body)
	}
}

// TestAStagedListingKeepsItsSubdirectories: the gate lists one directory and
// expects the names os.ReadDir would give, subdirectories included. A recursive
// ls-tree without -t emits no directory entries, so `odd` answered its files and
// lost `tasks`: the listing telling the gate less than the tree holds (0377).
func TestAStagedListingKeepsItsSubdirectories(t *testing.T) {
	root := stagedRepo(t)
	if err := os.MkdirAll(filepath.Join(root, "odd", "tasks"), 0o755); err != nil {
		t.Fatalf("mkdir odd/tasks: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "odd", "fence.toml"), []byte("# fence\n"), 0o644); err != nil {
		t.Fatalf("write fence: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "odd", "tasks", "0001-x.md"), []byte("# x\n"), 0o644); err != nil {
		t.Fatalf("write task: %v", err)
	}
	if out, err := exec.Command(gitBinary(), "-C", root, "add", "-A").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v: %s", err, out)
	}

	names, err := StagedList(root, "odd")
	if err != nil {
		t.Fatalf("StagedList(odd): %v", err)
	}
	want := "fence.toml,tasks"
	if strings.Join(names, ",") != want {
		t.Errorf("StagedList(odd) = %v, want %s", names, want)
	}
}
