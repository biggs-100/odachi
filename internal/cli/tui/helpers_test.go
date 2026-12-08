package tui

// These helpers mirror the ones cmd/odachi's tests keep, copied here because the
// wizard's tests moved to this package and Go test helpers do not cross packages
// (0454). A shared test package would delete the copies.

import (
	"crypto/sha256"
	"fmt"
	"io/fs"

	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// initRepo makes dir a git repository with no commit yet, which is the state a
// project is in right after `git init`. It copies the template TestMain built:
// same repository, without the process per test.
func initRepo(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "-C", dir, "init", "-q")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
}

// writeFile writes one file, creating its directory.
func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

// reviewsIn lists the verdict files inside the clone's store.
//

// manifest is every path and content digest under dir, in walk order.
func manifest(t *testing.T, dir string) string {
	t.Helper()
	var out strings.Builder
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			fmt.Fprintf(&out, "%s/\n", filepath.ToSlash(rel))
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&out, "%s %x\n", filepath.ToSlash(rel), sha256.Sum256(data))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return out.String()
}
