package gitx_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
)

func TestReviewViewIsImmutableMaterialization(t *testing.T) {
	t.Parallel()
	root, base := newRepo(t)
	write(t, filepath.Join(root, "candidate.txt"), "candidate bytes\n")
	write(t, filepath.Join(root, "script.sh"), "#!/bin/sh\necho ok\n")
	if err := os.Chmod(filepath.Join(root, "script.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "untracked.txt"), "untracked bytes\n")
	write(t, filepath.Join(root, ".env"), "TOKEN=super-secret\n")
	git(t, root, "add", "-A")

	tree, _, _, err := gitx.Candidate(root, base)
	if err != nil {
		t.Fatalf("Candidate: %v", err)
	}
	beforeWorktrees := git(t, root, "worktree", "list", "--porcelain")
	write(t, filepath.Join(root, "candidate.txt"), "live edit after freezing\n")

	run, candidate, err := gitx.ArchiveRun(root, tree)
	if err != nil {
		t.Fatalf("ArchiveRun: %v", err)
	}
	defer func() { _ = gitx.Discard(run) }()

	got, err := os.ReadFile(filepath.Join(candidate, "candidate.txt"))
	if err != nil || string(got) != "candidate bytes\n" {
		t.Fatalf("candidate.txt = %q (%v), want the frozen bytes", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(candidate, "untracked.txt")); err != nil || string(got) != "untracked bytes\n" {
		t.Errorf("untracked.txt = %q (%v), want included in the view", got, err)
	}
	if _, err := os.Stat(filepath.Join(candidate, ".git")); err == nil {
		t.Error("the view contains a .git directory; it must not register or copy a worktree")
	}
	if _, err := os.Stat(filepath.Join(candidate, ".env")); !os.IsNotExist(err) {
		t.Errorf("sensitive path .env reached the review view: %v", err)
	}
	info, err := os.Stat(filepath.Join(candidate, "candidate.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o222 != 0 {
		t.Errorf("candidate.txt mode = %v, want read-only", info.Mode().Perm())
	}
	if err := os.WriteFile(filepath.Join(candidate, "candidate.txt"), []byte("write through"), 0o644); err == nil {
		t.Error("writing to the frozen view succeeded; the view is not read-only")
	}
	if after := git(t, root, "worktree", "list", "--porcelain"); after != beforeWorktrees {
		t.Errorf("worktree list changed:\nbefore:\n%s\nafter:\n%s", beforeWorktrees, after)
	}

	manifestBytes, err := os.ReadFile(filepath.Join(run, gitx.ViewManifestFile))
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	var manifest gitx.ViewManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("manifest JSON: %v", err)
	}
	if manifest.Tree != tree || manifest.Kind != "review" || !slices.IsSorted(manifest.Paths) {
		t.Errorf("manifest = %+v, want review tree %s with ordered paths", manifest, tree)
	}
	if !slices.Contains(manifest.Paths, "candidate.txt") || !slices.Contains(manifest.Paths, "untracked.txt") {
		t.Errorf("manifest paths = %v, want both candidate files", manifest.Paths)
	}
	if !slices.Contains(manifest.SkippedSensitive, ".env") {
		t.Errorf("skipped_sensitive = %v, want .env listed in the review manifest", manifest.SkippedSensitive)
	}
	if strings.Contains(strings.Join(manifest.Paths, ","), ".env") && !slices.Contains(manifest.SkippedSensitive, ".env") {
		t.Errorf("manifest paths = %v, want .env named as skipped", manifest.Paths)
	}
}

func TestScratchLinksDependenciesSkipsSensitiveAndWritesReceipt(t *testing.T) {
	root, base := newRepo(t)
	write(t, filepath.Join(root, ".gitignore"), "node_modules/\n.venv/\n")
	write(t, filepath.Join(root, "package.json"), `{"name":"demo"}`)
	write(t, filepath.Join(root, ".env"), "TOKEN=secret\n")
	for _, dir := range []string{filepath.Join(root, "node_modules", "pkg"), filepath.Join(root, ".venv", "bin")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(root, "node_modules", "pkg", "index.js"), "module.exports = 42\n")
	write(t, filepath.Join(root, ".venv", "bin", "python"), "#!/bin/sh\nexit 0\n")
	git(t, root, "add", "-A")

	tree, _, _, err := gitx.Candidate(root, base)
	if err != nil {
		t.Fatalf("Candidate: %v", err)
	}
	run, candidate, err := gitx.ArchiveScratch(root, tree)
	if err != nil {
		t.Fatalf("ArchiveScratch: %v", err)
	}

	if _, err := os.Stat(filepath.Join(candidate, ".env")); !os.IsNotExist(err) {
		t.Errorf("sensitive path .env reached the scratch: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(candidate, "node_modules", "pkg", "index.js")); err != nil || string(got) != "module.exports = 42\n" {
		t.Errorf("linked dependency read = %q (%v), want the workspace bytes", got, err)
	}
	receipt, err := gitx.ReadScratchReceipt(run)
	if err != nil {
		t.Fatalf("receipt: %v", err)
	}
	if !slices.Contains(receipt.SkippedSensitive, ".env") {
		t.Errorf("skipped_sensitive = %v, want .env", receipt.SkippedSensitive)
	}
	var linked []string
	for _, link := range receipt.Linked {
		linked = append(linked, link.Path)
		if !link.ReadOnly {
			t.Errorf("dependency %s is not marked read-only", link.Path)
		}
		if link.Kind != "symlink" && link.Kind != "junction" {
			t.Errorf("dependency %s kind = %q", link.Path, link.Kind)
		}
	}
	if !slices.Contains(linked, "node_modules") || !slices.Contains(linked, ".venv") {
		t.Errorf("linked = %v, want node_modules and .venv", linked)
	}
	if len(receipt.Missing) != 0 {
		t.Errorf("missing = %v, want none when both dependencies are linked", receipt.Missing)
	}

	if err := gitx.Discard(run); err != nil {
		t.Fatalf("Discard: %v", err)
	}
	if _, err := os.Stat(run); !os.IsNotExist(err) {
		t.Fatalf("scratch run survived Discard: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "node_modules", "pkg", "index.js")); err != nil {
		t.Fatalf("cleanup followed and removed the workspace dependency: %v", err)
	}
}

func TestScratchReceiptNamesMissingDependencies(t *testing.T) {
	t.Parallel()
	root, base := newRepo(t)
	write(t, filepath.Join(root, "package.json"), `{"name":"demo"}`)
	write(t, filepath.Join(root, "pyproject.toml"), "[project]\nname = \"demo\"\n")
	git(t, root, "add", "-A")
	tree, _, _, err := gitx.Candidate(root, base)
	if err != nil {
		t.Fatalf("Candidate: %v", err)
	}
	run, _, err := gitx.ArchiveScratch(root, tree)
	if err != nil {
		t.Fatalf("ArchiveScratch: %v", err)
	}
	defer func() { _ = gitx.Discard(run) }()
	receipt, err := gitx.ReadScratchReceipt(run)
	if err != nil {
		t.Fatalf("receipt: %v", err)
	}
	for _, want := range []string{"node_modules", ".venv or venv"} {
		if !slices.Contains(receipt.Missing, want) {
			t.Errorf("missing = %v, want %q", receipt.Missing, want)
		}
	}
}

func TestViewRefusesUnsafeSymlinkTargetBeforeMaterializing(t *testing.T) {
	t.Parallel()
	root, _ := newRepo(t)
	write(t, filepath.Join(root, "target.txt"), "../escape")
	oid := strings.TrimSpace(git(t, root, "hash-object", "-w", "target.txt"))
	git(t, root, "update-index", "--add", "--cacheinfo", "120000,"+oid+",badlink")
	tree := strings.TrimSpace(git(t, root, "write-tree"))

	_, _, err := gitx.ArchiveRun(root, tree)
	if !errors.Is(err, gitx.ErrViewUnsafePath) {
		t.Fatalf("ArchiveRun with escaping symlink = %v, want ErrViewUnsafePath", err)
	}
}

func TestViewMaterializesSafeSymlinkOrRefusesHostCapability(t *testing.T) {
	t.Parallel()
	root, _ := newRepo(t)
	write(t, filepath.Join(root, "target.txt"), "notes.txt")
	oid := strings.TrimSpace(git(t, root, "hash-object", "-w", "target.txt"))
	git(t, root, "update-index", "--add", "--cacheinfo", "120000,"+oid+",link.txt")
	tree := strings.TrimSpace(git(t, root, "write-tree"))

	run, candidate, err := gitx.ArchiveRun(root, tree)
	if err != nil {
		if !errors.Is(err, gitx.ErrViewSymlink) {
			t.Fatalf("ArchiveRun = %v, want either materialized symlink or ErrViewSymlink", err)
		}
		return
	}
	defer func() { _ = gitx.Discard(run) }()
	target, err := os.Readlink(filepath.Join(candidate, "link.txt"))
	if err != nil {
		if runtimeIsWindows() {
			t.Skipf("host materialized no symlink: %v", err)
		}
		t.Fatalf("Readlink: %v", err)
	}
	if target != "notes.txt" {
		t.Errorf("symlink target = %q, want notes.txt", target)
	}
}

func TestCleanupToleratesACorruptScratchReceipt(t *testing.T) {
	root, base := newRepo(t)
	write(t, filepath.Join(root, "package.json"), `{"name":"demo"}`)
	if err := os.MkdirAll(filepath.Join(root, "node_modules", "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "node_modules", "pkg", "index.js"), "module.exports = 1\n")
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("node_modules/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, root, "add", "-A")
	tree, _, _, err := gitx.Candidate(root, base)
	if err != nil {
		t.Fatalf("Candidate: %v", err)
	}
	run, _, err := gitx.ArchiveScratch(root, tree)
	if err != nil {
		t.Fatalf("ArchiveScratch: %v", err)
	}
	if err := os.WriteFile(filepath.Join(run, gitx.ScratchReceiptFile), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := gitx.Discard(run); err != nil {
		t.Fatalf("Discard with corrupt receipt = %v, want cleanup to recover", err)
	}
	if _, err := os.Stat(run); !os.IsNotExist(err) {
		t.Fatalf("run survived corrupt-receipt cleanup: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "node_modules", "pkg", "index.js")); err != nil {
		t.Fatalf("corrupt-receipt cleanup touched the workspace dependency: %v", err)
	}
}

func TestDiscardRefusesForeignRoot(t *testing.T) {
	t.Parallel()
	foreign := t.TempDir()
	if err := gitx.Discard(foreign); err == nil || !strings.Contains(err.Error(), "does not own") {
		t.Fatalf("Discard(foreign) = %v, want ownership refusal", err)
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Fatalf("foreign directory was removed: %v", err)
	}
}

func TestDiscardRefusesSymlinkRoot(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	target := t.TempDir()
	write(t, filepath.Join(target, "keep.txt"), "keep\n")
	link := filepath.Join(parent, "odachi-review-symlink")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("host cannot create a symlink: %v", err)
	}
	if err := gitx.Discard(link); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("Discard(symlink) = %v, want symlink refusal", err)
	}
	if _, err := os.Stat(filepath.Join(target, "keep.txt")); err != nil {
		t.Fatalf("Discard followed the symlink root: %v", err)
	}
}

func runtimeIsWindows() bool {
	return os.PathSeparator == '\\'
}
