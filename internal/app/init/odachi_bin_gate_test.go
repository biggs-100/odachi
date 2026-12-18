package init_test

import (
	"strings"
	"testing"
)

func TestOwnGateRecognizesTheODACHIBinHook(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	if got := run(files); got.Code != 0 {
		t.Fatalf("init code = %d (%s)", got.Code, got.Message)
	}
	hook, ok := files.get(".git/hooks/commit-msg")
	if !ok {
		t.Fatal("init wrote no commit-msg hook")
	}
	if !strings.Contains(hook, "then ODACHI='odachi'") {
		t.Fatalf("the hook does not carry the static ODACHI path:\n%s", hook)
	}
	second := run(files)
	if second.Code != 0 || !strings.Contains(second.Message, "unchanged") {
		t.Fatalf("rerun = %d %q, want unchanged", second.Code, second.Message)
	}
}
