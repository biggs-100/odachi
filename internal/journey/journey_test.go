package journey

// This package is the acceptance layer `go test ./...` did not have: journeys
// that run the built binary as a person would, in throwaway git repositories,
// and assert the artifacts and refusals a full lifecycle produces. The unit
// suites call handlers in process; bench classifies blocked messages. Neither
// proves that init leaves what usage promises, that a close survives its own
// commit hook, or that the gate refuses with the tree it names. These tests do,
// by executing the binary the tree builds, with no network and no model: every
// command a journey runs is `odachi`, `git` or the sandbox module's own test.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

var (
	buildOnce sync.Once
	binPath   string
	binDir    string
	buildErr  error
	goCache   string
)

// TestMain captures the build cache of the invoking environment before any
// sandbox redirects HOME: an inner `go test` with a cold cache pays the
// toolchain's own compile on every journey, which measures nothing and slows
// the suite the gate already bounds at 900 seconds.
func TestMain(m *testing.M) {
	if out, err := exec.Command("go", "env", "GOCACHE").Output(); err == nil {
		goCache = strings.TrimSpace(string(out))
	}
	os.Exit(m.Run())
}

// binary builds the tree's binary once for every journey in this package. The
// build lands beside an extensionless copy of itself: the commit-msg hook init
// writes looks `odachi` up by that exact name through git's shell, which does
// not apply PATHEXT, so a lone odachi.exe would let the hook find some other
// odachi - or none - and the journey would test the wrong binary.
func binary(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("the Go toolchain is unavailable (%v); journeys unblock when go is on PATH", err)
	}
	buildOnce.Do(func() {
		root, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			buildErr = err
			return
		}
		dir, err := os.MkdirTemp("", "odachi-journey-bin-")
		if err != nil {
			buildErr = err
			return
		}
		binDir = dir
		name := "odachi"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		binPath = filepath.Join(dir, name)
		build := exec.Command("go", "build", "-o", binPath, "./cmd/odachi")
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			buildErr = fmt.Errorf("go build: %v\n%s", err, out)
			return
		}
		if runtime.GOOS == "windows" {
			data, err := os.ReadFile(binPath)
			if err == nil {
				err = os.WriteFile(filepath.Join(dir, "odachi"), data, 0o755)
			}
			if err != nil {
				buildErr = fmt.Errorf("copy the binary for the hook's PATH lookup: %w", err)
			}
		}
	})
	if buildErr != nil {
		t.Fatalf("building the binary under test: %v", buildErr)
	}
	return binPath
}

// sandbox is one throwaway world: a home the binary may write and a git
// repository inside it, both removed with the test.
type sandbox struct {
	root string
	home string
	repo string
	env  []string
}

// newSandbox creates the world and initializes an empty repository. Each
// journey commits its fixture first, because the close reads HEAD: undo's
// row, the fence's base and the proof's tree all assume a first commit exists.
func newSandbox(t *testing.T) *sandbox {
	t.Helper()
	binary(t)
	root := t.TempDir()
	s := &sandbox{
		root: root,
		home: filepath.Join(root, "home"),
		repo: filepath.Join(root, "repo"),
	}
	s.env = childEnv(s.home)
	for _, dir := range []string{s.home, s.repo} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("create %s: %v", dir, err)
		}
	}
	s.git(t, "init", "-q")
	s.git(t, "config", "user.email", "journey@example.invalid")
	s.git(t, "config", "user.name", "Journey")
	return s
}

// childEnv is the environment every command in a sandbox inherits: the
// invoking one, with HOME pointed at the sandbox (on Windows USERPROFILE is
// the same fact), the build cache kept warm, and the binary's directory first
// on PATH so the hook init writes resolves the binary under test.
func childEnv(home string) []string {
	var out []string
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		switch key {
		case "HOME", "USERPROFILE", "GOCACHE", "ODACHI_PROJECT_STORE":
			continue
		}
		out = append(out, kv)
	}
	path := os.Getenv("PATH")
	if binDir != "" {
		path = binDir + string(filepath.ListSeparator) + path
	}
	out = append(out,
		"HOME="+home,
		"USERPROFILE="+home,
		"PATH="+path,
		// The journeys exercise the legacy repository-file layout.
		"ODACHI_PROJECT_STORE=legacy",
	)
	if goCache != "" {
		out = append(out, "GOCACHE="+goCache)
	}
	return out
}

// run executes the binary under test in dir and returns its exit code and both
// streams separately, because the contract a person reads splits between them.
func (s *sandbox) run(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	cmd := exec.Command(binary(t), args...)
	cmd.Dir = dir
	cmd.Env = s.env
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("running %v: %v", args, err)
		}
		code = exit.ExitCode()
	}
	return code, stdout.String(), stderr.String()
}

// must runs the binary and fails unless it exits 0, naming what it said.
func (s *sandbox) must(t *testing.T, dir string, args ...string) (string, string) {
	t.Helper()
	code, out, errOut := s.run(t, dir, args...)
	if code != 0 {
		t.Fatalf("odachi %s exited %d, want 0\nstdout:\n%s\nstderr:\n%s", strings.Join(args, " "), code, out, errOut)
	}
	return out, errOut
}

// blocked runs the binary and fails unless it refuses, returning the message a
// person would read for the assertions that follow.
func (s *sandbox) blocked(t *testing.T, dir string, args ...string) string {
	t.Helper()
	code, out, errOut := s.run(t, dir, args...)
	if code == 0 {
		t.Fatalf("odachi %s exited 0, want a refusal\nstdout:\n%s\nstderr:\n%s", strings.Join(args, " "), out, errOut)
	}
	return out + errOut
}

// git runs git inside the repository with the sandbox environment.
func (s *sandbox) git(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = s.repo
	cmd.Env = s.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// writeFile creates a sandbox-relative file with its parent directories.
func (s *sandbox) writeFile(t *testing.T, rel, content string) {
	t.Helper()
	path := filepath.Join(s.repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

// commitAll stages everything and commits, through the hook init installed.
// The hook is part of the journey: a close that cannot pass its own commit-msg
// gate is a close that does not exist for a person.
func (s *sandbox) commitAll(t *testing.T, message string) string {
	t.Helper()
	s.git(t, "add", "-A")
	s.git(t, "commit", "-q", "-m", message)
	return s.git(t, "rev-parse", "HEAD")
}

// readFile returns one repository file's bytes as text.
func (s *sandbox) readFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := readBytes(filepath.Join(s.repo, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func readBytes(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// TestAdoptionLeavesWhatInitPromises: a repository that already lives gets the
// minimal footprint usage promises - the rules block, the ignores and the
// hook - and a light start writes the requirement verbatim into its task doc.
func TestAdoptionLeavesWhatInitPromises(t *testing.T) {
	s := newSandbox(t)
	s.writeFile(t, "hello.txt", "hola\n")
	s.commitAll(t, "initial commit")

	s.must(t, s.repo, "init")

	agents := s.readFile(t, "AGENTS.md")
	if !strings.Contains(agents, "<!-- odachi:begin -->") {
		t.Fatalf("AGENTS.md has no odachi block:\n%s", agents)
	}
	if ignore := s.readFile(t, ".gitignore"); !strings.Contains(ignore, "/proof/") {
		t.Fatalf(".gitignore does not keep proofs out of the tree:\n%s", ignore)
	}
	hook := filepath.Join(s.repo, ".git", "hooks", "commit-msg")
	info, err := os.Stat(hook)
	if err != nil {
		t.Fatalf("init left no commit-msg hook: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode()&0o100 == 0 {
		t.Fatalf("the commit-msg hook is not executable: %v", info.Mode())
	}

	s.must(t, s.repo, "start", "--light", "reservar turnos para la clinica")
	docs, err := filepath.Glob(filepath.Join(s.repo, "odd", "tasks", "0001-*.md"))
	if err != nil || len(docs) != 1 {
		t.Fatalf("want exactly one light task doc, got %v (%v)", docs, err)
	}
	data, err := os.ReadFile(docs[0])
	if err != nil {
		t.Fatalf("read the task doc: %v", err)
	}
	if !strings.Contains(string(data), `"reservar turnos para la clinica"`) {
		t.Fatalf("the task doc does not carry the requirement verbatim:\n%s", data)
	}
}
