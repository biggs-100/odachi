package check_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
)

// TestARefusalOutsideTheToolDoesNotInventANext: a refusal whose fix is not a command
// this tool owns used to print "next: odachi check", the invocation that had just
// refused and could change nothing. The message names the fix; the tool no longer
// pretends the same verb clears it (0383).
func TestARefusalOutsideTheToolDoesNotInventANext(t *testing.T) {
	files, git := newFakeFiles(readyFiles()), codeChange()

	result := run(t, files, git, check.Options{Dir: dir, Store: store, Message: "the message the hook was handed", Run: "echo ok", TimeoutSeconds: 120})

	if result.Code == 0 {
		t.Fatalf("code = 0: --message and --run together must refuse")
	}
	if strings.TrimSpace(result.Next) != "" {
		t.Errorf("Next = %q, want empty: no command of this tool clears the conflict", result.Next)
	}
	for _, line := range result.Lines {
		if strings.HasPrefix(strings.TrimSpace(line), "next:") {
			t.Errorf("the refusal prints %q, a next line that changes nothing", line)
		}
	}
	if !strings.Contains(result.Message, "drop one of the two") {
		t.Errorf("the refusal does not name the fix: %s", result.Message)
	}
}
