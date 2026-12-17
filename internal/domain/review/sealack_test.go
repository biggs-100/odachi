package review_test

import (
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestSealAckMintsAPendingTokenForAnApprovalThatCarriesNone: an approval is
// authority only through its ack, and a record that seals other bytes is no
// record at all - both are answered with a fresh pending token.
func TestSealAckMintsAPendingTokenForAnApprovalThatCarriesNone(t *testing.T) {
	minted := review.SealAck(review.Verdict{Verdict: review.Approved, Reviewer: "humano"})

	if minted.Ack == nil || minted.AckToken() == "" {
		t.Fatal("an approval came out of the rule with no token")
	}
	if !minted.Pending() {
		t.Errorf("the minted record is sealed: %+v, want a pending one", minted.Ack)
	}
	if minted.AckToken() != review.AckTokenFor(minted) {
		t.Errorf("token = %q, want the token of the content %q", minted.AckToken(), review.AckTokenFor(minted))
	}

	// A token that seals other bytes is stale, not authority.
	stale := review.Verdict{Verdict: review.Approved, Reviewer: "humano", Ack: &review.Acknowledgement{Token: "deadbeef"}}
	if got := review.SealAck(stale); got.AckToken() == "deadbeef" {
		t.Error("a stale token survived the rule")
	}
}

// TestSealAckKeepsARecordThatMatchesTheContent: the rule is idempotent - a
// pending token that already describes the file is the same token again.
func TestSealAckKeepsARecordThatMatchesTheContent(t *testing.T) {
	first := review.SealAck(review.Verdict{Verdict: review.Approved, Reviewer: "humano"})
	second := review.SealAck(first)

	if second.AckToken() != first.AckToken() {
		t.Errorf("token moved from %q to %q on a second application", first.AckToken(), second.AckToken())
	}
}

// TestSealAckDropsTheRecordOfAChangesRequested: a verdict that asks for changes
// is answered by the changes, so a token over it would ask for an ack that
// decides nothing.
func TestSealAckDropsTheRecordOfAChangesRequested(t *testing.T) {
	got := review.SealAck(review.Verdict{
		Verdict: review.ChangesRequested,
		Ack:     &review.Acknowledgement{Token: "0123456789abcdef"},
	})

	if got.Ack != nil {
		t.Errorf("ack = %+v, want none on a changes_requested", got.Ack)
	}
}
