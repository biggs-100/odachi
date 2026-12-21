package probe_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/biggs-100/odachi/internal/probe"
)

// TestTheBundledArmsCompileAndTheCleanOnePasses builds each arm into a module
// the go tool can run, vets both and runs the clean arm's tests. A fixture that
// does not compile measures nothing, and one whose clean tests fail is not
// clean. The seeded arm is only vetted: its defects are meant to survive its
// tests - one of them retries without a cap - so running them could hang the
// suite instead of measuring it.
func TestTheBundledArmsCompileAndTheCleanOnePasses(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs the fixture with the go tool")
	}

	for _, arm := range []string{probe.Clean, probe.Seeded} {
		t.Run(arm, func(t *testing.T) {
			t.Parallel()
			dir := materialize(t, arm)

			run(t, dir, "go", "vet", "./...")
			if arm == probe.Clean {
				run(t, dir, "go", "test", "./...")
			}
		})
	}
}

// materialize writes the base and one arm into a temp module and returns its
// directory. The fixture lives under testdata so the go tool never builds it,
// which is why this copies it somewhere it will.
func materialize(t *testing.T, arm string) string {
	t.Helper()
	dir := t.TempDir()

	for _, part := range []string{probe.Base, arm} {
		source := probe.Root + "/" + part
		err := fs.WalkDir(probe.Fixture(), source, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := fs.ReadFile(probe.Fixture(), path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(filepath.FromSlash(source), filepath.FromSlash(path))
			if err != nil {
				return err
			}
			target := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			return os.WriteFile(target, data, 0o644)
		})
		if err != nil {
			t.Fatalf("write the %s part: %v", part, err)
		}
	}

	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module probe\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	return dir
}

// run executes one go command in the module and fails with its own output:
// the first line of a go error is the file, and the rest is the reason.
func run(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}
