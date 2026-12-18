package init_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheHookHonorsODACHIBin(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	if got := run(files); got.Code != 0 {
		t.Fatalf("init code = %d (%s)", got.Code, got.Message)
	}
	hook, ok := files.get(".git/hooks/commit-msg")
	if !ok {
		t.Fatal("init wrote no commit-msg hook")
	}
	if !strings.Contains(hook, "ODACHI_BIN") || !strings.Contains(hook, `ODACHI="${ODACHI_BIN:-}"`) {
		t.Errorf("the hook does not select ODACHI_BIN:\n%s", hook)
	}

	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not on PATH: the hook runs under /bin/sh")
	}
	root := t.TempDir()
	hookPath := filepath.Join(root, "commit-msg")
	if err := os.WriteFile(hookPath, []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	stubs := filepath.Join(root, "stubs")
	if err := os.MkdirAll(stubs, 0o755); err != nil {
		t.Fatal(err)
	}
	gitStub := "#!/bin/sh\nexit 1\n"
	if err := os.WriteFile(filepath.Join(stubs, "git"), []byte(gitStub), 0o755); err != nil {
		t.Fatal(err)
	}
	seen := filepath.Join(root, "seen")
	selected := filepath.Join(root, "branch-odachi")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"" + filepath.ToSlash(seen) + "\"\nexit 0\n"
	if err := os.WriteFile(selected, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	message := filepath.Join(root, "msg")
	if err := os.WriteFile(message, []byte("fix: test\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(sh, hookPath, message)
	cmd.Env = append(os.Environ(), "PATH="+stubs+string(os.PathListSeparator)+os.Getenv("PATH"), "ODACHI_BIN="+selected)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hook = %v: %s", err, out)
	}
	got, err := os.ReadFile(seen)
	if err != nil {
		t.Fatalf("ODACHI_BIN was not invoked: %v", err)
	}
	if !strings.HasPrefix(string(got), "check\n--message\n") || !strings.Contains(string(got), "--quiet") {
		t.Errorf("args = %q, want the check --message command", got)
	}
}
