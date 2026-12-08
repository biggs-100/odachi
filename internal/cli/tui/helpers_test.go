package tui

// These helpers mirror the ones cmd/odachi's tests keep, copied here because the
// wizard's tests moved to this package and Go test helpers do not cross packages
// (0454). A shared test package would delete the copies.

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

// tree reads every file under dir, keyed by a slash path.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return out
}

// between is the part of a text that starts at one marker and ends at the next,
// so a check reads one help section instead of the whole page.
func between(text, start, end string) (string, bool) {
	from := strings.Index(text, start)
	if from < 0 {
		return "", false
	}
	rest := text[from:]
	if to := strings.Index(rest, end); to >= 0 {
		return rest[:to], true
	}
	return rest, true
}

// reviewsIn lists the verdict files inside the clone's store.
//
// declared is the inspection a complete answer carries: every path the fixture's
// repository changed, asked of git the way the gate measures it. A hardcoded list
// drifts the moment a fixture seeds one more file, and the drift reads as a gate
// refusing the wrong thing.
func declared(t *testing.T, dir string) string {
	t.Helper()
	cmd := gitCommand("-C", dir, "status", "--porcelain", "--untracked-files=all")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git status: %v", err)
	}

	paths := []string{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) < 4 {
			continue
		}
		path := strings.TrimSpace(line[3:])
		if i := strings.Index(path, " -> "); i >= 0 {
			path = path[i+4:]
		}
		paths = append(paths, path)
	}
	quoted, _ := json.Marshal(paths)
	return `"inspection":{"status":"completed","paths":` + string(quoted) + `},"model":"fixture/reviewer",`
}

// keys lists a snapshot's paths, sorted: a failure reads better than a map dump.
func keys(files map[string]string) []string {
	out := make([]string, 0, len(files))
	for path := range files {
		out = append(out, path)
	}
	slices.Sort(out)
	return out
}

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

// without drops one flag and its value from an argv.
func without(args []string, flag string) []string {
	for i, arg := range args {
		if arg == flag && i+1 < len(args) {
			return append(append([]string{}, args[:i]...), args[i+2:]...)
		}
	}
	return args
}

// gitCommand is the git the adapters run, with the arguments a test names.
func gitCommand(args ...string) *exec.Cmd {
	return exec.Command(gitx.Binary(), args...)
}
