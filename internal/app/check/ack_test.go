package check_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// ackToken is a real-shaped acknowledgement token: hex, opaque.
const ackToken = "0f1e2d3c4b5a69788796a5b4c3d2e1f0"

// verdictFileWithAck seals a complete verdict for tree carrying one pass row,
// with the acknowledgement record a stored approval has: token only while it
// waits, token and time once it is sealed.
func verdictFileWithAck(t *testing.T, tree string, ack *domainreview.Acknowledgement) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Reliability},
		Passes:   []domainreview.Pass{{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability}},
		Ack:      ack,
	}, tree, "HEAD", reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	return string(domainreview.Render(sealed))
}

// TestRequireReviewDoesNotCountAPendingAck: an approval that waits for its
// acknowledgement is not authority. The gate blocks naming the exact command,
// not the review it already has.
func TestRequireReviewDoesNotCountAPendingAck(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = []byte(verdictFileWithAck(t, currentTree, &domainreview.Acknowledgement{Token: ackToken}))

	result := run(t, files, codeChange(), check.Options{RequireReview: true})

	if result.Code != 2 {
		t.Fatalf("code = %d, want 2 (%s)", result.Code, result.Message)
	}
	if result.Reason != check.ReasonReviewPendingAck {
		t.Errorf("reason = %q, want %q", result.Reason, check.ReasonReviewPendingAck)
	}
	command := "odachi review --ack " + ackToken
	if !strings.Contains(result.Message, command) {
		t.Errorf("message = %q, want it to name %q", result.Message, command)
	}
	if result.Next != command {
		t.Errorf("next = %q, want %q", result.Next, command)
	}
}

// TestRequireReviewCountsAnAcknowledgedVerdict: the same file with the seal
// answers the gate exactly as an approval always did.
func TestRequireReviewCountsAnAcknowledgedVerdict(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = []byte(verdictFileWithAck(t, currentTree, &domainreview.Acknowledgement{Token: ackToken, At: "2026-10-21T20:31:00Z"}))

	result := run(t, files, codeChange(), check.Options{RequireReview: true})

	if result.Code != 0 {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
}

// TestRequireReviewReadsAVerdictWithoutTheRecordAsFinal: every verdict stored
// before the verb carries no acknowledgement, and the gate passes a complete
// one without asking for an ack nobody could give.
func TestRequireReviewReadsAVerdictWithoutTheRecordAsFinal(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[reviewPath(currentTree)] = []byte(verdictFileWithRows(t, currentTree, nil, []domainreview.Pass{
		{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability},
	}))

	result := run(t, files, codeChange(), check.Options{RequireReview: true})

	if result.Code != 0 {
		t.Fatalf("code = %d, want 0: a verdict without the record is final (%s)", result.Code, result.Message)
	}
	if strings.Contains(result.Message, "--ack") {
		t.Errorf("message = %q, want no ack demanded from a verdict without the record", result.Message)
	}
}
