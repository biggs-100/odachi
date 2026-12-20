package fsx_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
)

// makeJunction links target as link with a Windows directory junction, or
// skips the test when this machine cannot make one. A junction is what
// verify's scratch gets when Windows refuses a directory symlink.
func makeJunction(t *testing.T, link, target string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("a junction is a Windows reparse point")
	}
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatalf("make %s: %v", filepath.Dir(link), err)
	}
	cmd := exec.Command("cmd", "/c", "mklink", "/J", link, target)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("this filesystem refused a junction: %v (%s)", err, out)
	}
	// The target lives inside the same temp tree, so a failed removal is not a
	// risk to real files; the junction goes before TempDir cleanup walks it.
	t.Cleanup(func() { _ = os.Remove(link) })
}

// writeTree creates one file with its parent directories.
func writeTree(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("make %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// TestSnapshotIsStableAndIndependentOfCreationOrder: the digest names content and
// relative paths, not the order in which a filesystem created the entries.
func TestSnapshotIsStableAndIndependentOfCreationOrder(t *testing.T) {
	first := t.TempDir()
	writeTree(t, first, "a/one.txt", "one\n")
	writeTree(t, first, "b/two.txt", "two\n")

	second := t.TempDir()
	writeTree(t, second, "b/two.txt", "two\n")
	writeTree(t, second, "a/one.txt", "one\n")

	firstDigest, err := fsx.Snapshot(first)
	if err != nil {
		t.Fatalf("Snapshot(first): %v", err)
	}
	again, err := fsx.Snapshot(first)
	if err != nil {
		t.Fatalf("Snapshot(first) again: %v", err)
	}
	if firstDigest != again {
		t.Errorf("two reads of one tree differ: %q then %q", firstDigest, again)
	}
	secondDigest, err := fsx.Snapshot(second)
	if err != nil {
		t.Fatalf("Snapshot(second): %v", err)
	}
	if firstDigest != secondDigest {
		t.Errorf("two trees with the same bytes and paths differ: %q and %q", firstDigest, secondDigest)
	}
}

// TestSnapshotChangesWhenAFileChanges: a frozen candidate that moved is no longer
// the same content identity, even when the new bytes have the same length.
func TestSnapshotChangesWhenAFileChanges(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "internal/x.go", "package x\n")

	before, err := fsx.Snapshot(root)
	if err != nil {
		t.Fatalf("Snapshot(before): %v", err)
	}
	writeTree(t, root, "internal/x.go", "package y\n")
	after, err := fsx.Snapshot(root)
	if err != nil {
		t.Fatalf("Snapshot(after): %v", err)
	}
	if before == after {
		t.Errorf("a changed file kept the digest %q", before)
	}
}

// TestSnapshotChangesWhenAPathChanges: the path is part of the identity.
func TestSnapshotChangesWhenAPathChanges(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "one.txt", "same\n")
	before, err := fsx.Snapshot(root)
	if err != nil {
		t.Fatalf("Snapshot(before): %v", err)
	}
	if err := os.Rename(filepath.Join(root, "one.txt"), filepath.Join(root, "two.txt")); err != nil {
		t.Fatalf("rename: %v", err)
	}
	after, err := fsx.Snapshot(root)
	if err != nil {
		t.Fatalf("Snapshot(after): %v", err)
	}
	if before == after {
		t.Errorf("a renamed file kept the digest %q", before)
	}
}

// TestSnapshotIncludesAnEmptyDirectory: an empty directory is a fact of the
// frozen tree, so adding one changes the identity.
func TestSnapshotIncludesAnEmptyDirectory(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "one.txt", "one\n")
	before, err := fsx.Snapshot(root)
	if err != nil {
		t.Fatalf("Snapshot(before): %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatalf("make the empty directory: %v", err)
	}
	after, err := fsx.Snapshot(root)
	if err != nil {
		t.Fatalf("Snapshot(after): %v", err)
	}
	if before == after {
		t.Errorf("an added empty directory kept the digest %q", before)
	}
}

// TestSnapshotRefusesAMissingRoot: a directory that is not there has no content
// identity, and guessing one would let a missing freeze look unchanged.
func TestSnapshotRefusesAMissingRoot(t *testing.T) {
	if _, err := fsx.Snapshot(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("Snapshot() accepted a missing directory")
	}
}

// TestSnapshotReadsAJunctionAsALink: verify links installed dependency
// directories read-only into its scratch, and on Windows that link can be a
// junction - Go reports it as neither a directory nor a symlink, but its target
// is readable. The snapshot must name it as a link instead of refusing the whole
// tree, which is what stopped the verifier before it started (0516).
func TestSnapshotReadsAJunctionAsALink(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "deps/pkg/index.js", "module.exports = 1\n")
	link := filepath.Join(root, "scratch", "node_modules")
	makeJunction(t, link, filepath.Join(root, "deps"))

	first, err := fsx.Snapshot(filepath.Join(root, "scratch"))
	if err != nil {
		t.Fatalf("Snapshot() refused a junction: %v", err)
	}
	again, err := fsx.Snapshot(filepath.Join(root, "scratch"))
	if err != nil {
		t.Fatalf("Snapshot() again: %v", err)
	}
	if first != again {
		t.Errorf("two reads of one junction differ: %q then %q", first, again)
	}

	// The digest names the target: a junction to other bytes is another tree.
	writeTree(t, root, "other/pkg/index.js", "module.exports = 2\n")
	moved := filepath.Join(root, "moved", "node_modules")
	makeJunction(t, moved, filepath.Join(root, "other"))
	second, err := fsx.Snapshot(filepath.Join(root, "moved"))
	if err != nil {
		t.Fatalf("Snapshot(moved): %v", err)
	}
	if first == second {
		t.Errorf("a retargeted junction kept the digest %q", first)
	}
}
