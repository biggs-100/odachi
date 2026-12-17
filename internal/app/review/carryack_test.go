package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// ackedPredecessor stores the approved predecessor the way an acknowledged
// review left it: sealed, with a token minted over the stored file.
func ackedPredecessor(t *testing.T, p *project) string {
	t.Helper()
	sealed, err := domainreview.Seal(approvedPredecessor(), correctedTree, correctedBase, now)
	if err != nil {
		t.Fatalf("sealing the predecessor: %v", err)
	}
	sealed.Ack = &domainreview.Acknowledgement{Token: domainreview.AckTokenFor(sealed), At: "2026-10-21T20:31:00Z"}
	p.files.files[storePath(correctedTree)] = domainreview.Render(sealed)
	return sealed.AckToken()
}

// TestACarryFromAnAckedPredecessorIsStoredPendingWithAFreshToken: a seal covers
// the bytes it was made for, and a carry writes another tree, base, snapshot and
// instant. The carried approval must not inherit the predecessor's seal: it is
// pending under a token of its own, and the run prints the command that burns it.
func TestACarryFromAnAckedPredecessorIsStoredPendingWithAFreshToken(t *testing.T) {
	p := docsCarryProject(t)
	predecessorToken := ackedPredecessor(t, p)

	result := p.run(review.Options{Since: correctedTree})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := storedVerdictAt(t, p, currentTree)
	if stored.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q, want approved", stored.Verdict)
	}
	if !stored.Pending() {
		t.Fatalf("the carried approval kept a seal for bytes it never covered: ack = %+v", stored.Ack)
	}
	if stored.AckToken() == predecessorToken {
		t.Errorf("the token is the predecessor's %q: a seal is not a name that travels", predecessorToken)
	}
	command := "odachi review --ack " + stored.AckToken()
	if lines := strings.Join(result.Lines, "\n"); !strings.Contains(lines, command) {
		t.Errorf("the carry does not print %q:\n%s", command, lines)
	}
}

// TestAReplayedAckOfACarriedApprovalWritesNothing: the token the carry minted
// seals once, and the replay answers the same line without one write.
func TestAReplayedAckOfACarriedApprovalWritesNothing(t *testing.T) {
	p := docsCarryProject(t)
	ackedPredecessor(t, p)
	if got := p.run(review.Options{Since: correctedTree}); got.Code != review.CodeOK {
		t.Fatalf("the carry: code = %d (%s)", got.Code, got.Message)
	}
	token := storedVerdictAt(t, p, currentTree).AckToken()

	first := p.run(review.Options{Ack: token})
	if first.Code != review.CodeOK {
		t.Fatalf("first ack: code = %d (%s)", first.Code, first.Message)
	}
	before := append([]byte{}, p.files.files[storePath(currentTree)]...)
	writes := len(p.files.writes)

	second := p.run(review.Options{Ack: token})

	if second.Code != review.CodeOK {
		t.Fatalf("replayed ack: code = %d (%s)", second.Code, second.Message)
	}
	if len(p.files.writes) != writes {
		t.Errorf("the replay wrote %v, want no write", p.files.writes[writes:])
	}
	if after := p.files.files[storePath(currentTree)]; string(after) != string(before) {
		t.Error("the replay changed the carried verdict")
	}
}
