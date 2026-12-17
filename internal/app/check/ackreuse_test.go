package check_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	domainverify "github.com/biggs-100/odachi/internal/domain/verify"
)

// runFormattingDeltaWithAck is the reviewed-close-then-gofmt scenario with one
// variable: the acknowledgement record of the verdict that judged the tree.
func runFormattingDeltaWithAck(t *testing.T, ack *domainreview.Acknowledgement) check.Result {
	t.Helper()
	const base = "abc1234"
	const judged = "1111222233334444555566667777888899990000"
	const path = "internal/gastos/x.go"

	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	// The judged tree carried the file unformatted; this tree carries gofmt's output.
	files.files[filepath.Join(dir, filepath.FromSlash(path))] = []byte("package gastos\n\nfunc X() {\n}\n")

	git := &fakeGit{
		tree:     currentTree,
		changed:  []string{"odd/tasks/0007-turnos.md"},
		between:  []string{path},
		messages: []string{"pay the invoice\n\nRisk: contract\n"},
	}
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {path}}
	git.filesAt = map[string]string{judged + ":" + path: "package gastos\n\nfunc X(){\n}\n"}
	files.files[verifyPath(judged)] = []byte(verificationFile(t, judged, "otro/modelo", domainverify.Verified, nil))

	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   domainreview.Lenses(domainreview.Full),
		Passes:   []domainreview.Pass{{Path: path, Blob: checkBlob, Lens: domainreview.Reliability}},
		Ack:      ack,
	}, judged, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	files.files[reviewPath(judged)] = domainreview.Render(sealed)

	return run(t, files, git, check.Options{ReviewMode: true})
}

// TestAPendingApprovalDoesNotAnswerAFormattingDelta: the gofmt-only delta reuses
// the approval of the judged tree, and a pending approval is not authority yet.
// The reuse path must refuse it with the same reason and command the exact-tree
// gate uses, instead of closing green on a token nobody burned.
func TestAPendingApprovalDoesNotAnswerAFormattingDelta(t *testing.T) {
	result := runFormattingDeltaWithAck(t, &domainreview.Acknowledgement{Token: ackToken})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	if result.Reason != check.ReasonReviewPendingAck {
		t.Errorf("reason = %q, want %q", result.Reason, check.ReasonReviewPendingAck)
	}
	// The pending verdict is filed under the JUDGED tree, and --ack reads only
	// the worktree's: the named exit must be reachable from here.
	if !strings.Contains(result.Message, "run odachi review") {
		t.Errorf("message = %q, want it to name the review of this tree", result.Message)
	}
	if strings.Contains(result.Message, "--ack") {
		t.Errorf("message = %q names the ack of a verdict filed under another tree", result.Message)
	}
}

// TestASealedApprovalAnswersAFormattingDelta: the same delta with the seal on the
// record passes, exactly as an approval always did - the pending rule is the only
// difference.
func TestASealedApprovalAnswersAFormattingDelta(t *testing.T) {
	result := runFormattingDeltaWithAck(t, &domainreview.Acknowledgement{Token: ackToken, At: "2026-10-21T20:31:00Z"})

	if result.Code != 0 {
		t.Fatalf("code = %d, want 0: a sealed approval answers the formatting delta (%s)\n%s",
			result.Code, result.Message, strings.Join(result.Lines, "\n"))
	}
}
