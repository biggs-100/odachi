package check_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	domainverify "github.com/biggs-100/odachi/internal/domain/verify"
)

// TestAVerificationOfADocumentsOnlyTreeSpeaksForThisOne: `odachi verify` signs the
// worktree it read, and a later close differs from that tree by documents alone. The
// verifier read the same code, and the gate says which tree it is for instead of
// paying a second run for paperwork (0382).
func TestAVerificationOfADocumentsOnlyTreeSpeaksForThisOne(t *testing.T) {
	const judged = "1111222233334444555566667777888899990000"

	files, git := closedRiskFixture()
	files.files[verifyPath(judged)] = []byte(verificationFile(t, judged, "otro/modelo", domainverify.Verified, nil))
	// The only thing that moved since that tree is the close's own document.
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {"odd/tasks/0007-turnos.md"}}

	result := run(t, files, git, check.Options{NoReview: true, RequireReview: true})

	if result.Code != 0 {
		t.Fatalf("code = %d, want 0: a documents-only delta owed a second verifier (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "only documents moved") || !strings.Contains(lines, judged) {
		t.Errorf("the report does not say which tree the verification is for:\n%s", lines)
	}
}

// TestAVerificationOfACodeDeltaDoesNotSpeakForThisOne: the same store, and the delta
// between that tree and this one carries code. The verifier read other bytes, so the
// close owes its own record.
func TestAVerificationOfACodeDeltaDoesNotSpeakForThisOne(t *testing.T) {
	const judged = "1111222233334444555566667777888899990000"

	files, git := closedRiskFixture()
	files.files[verifyPath(judged)] = []byte(verificationFile(t, judged, "otro/modelo", domainverify.Verified, nil))
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {"internal/gastos/x.go"}}

	result := run(t, files, git, check.Options{NoReview: true, RequireReview: true})

	if result.Code == 0 {
		t.Fatalf("code = 0, want a refusal: code moved since the verified tree")
	}
	if !strings.Contains(result.Message, "contract") {
		t.Errorf("the refusal does not name the risk that asked: %s", result.Message)
	}
}

// TestARefutedRecordOfADocumentsOnlyTreeStillBlocks: the delta is paperwork, and the
// record in that tree says the requirement does not hold. Paperwork never turns a
// refutation into an approval.
func TestARefutedRecordOfADocumentsOnlyTreeStillBlocks(t *testing.T) {
	const judged = "1111222233334444555566667777888899990000"

	files, git := closedRiskFixture()
	files.files[verifyPath(judged)] = []byte(verificationFile(t, judged, "otro/modelo", domainverify.Refuted,
		[]string{"the gate stopped naming the tree it read"}))
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {"odd/tasks/0007-turnos.md"}}

	result := run(t, files, git, check.Options{NoReview: true, RequireReview: true})

	if result.Code == 0 {
		t.Fatalf("code = 0, want a refusal: the record it would reuse is a refutation")
	}
	if !strings.Contains(result.Message, "naming the tree it read") {
		t.Errorf("the refusal does not carry the note that refuted it: %s", result.Message)
	}

	// The same refutation blocks with review mode off too: paperwork never
	// turns it into an approval, and neither does the mode (0485).
	plain := run(t, files, git, check.Options{})
	if plain.Code == 0 {
		t.Fatalf("code = 0, want a refusal with review mode off: a reused refutation is still a refutation (%s)", plain.Message)
	}
	if !strings.Contains(plain.Message, "naming the tree it read") {
		t.Errorf("the mode-off refusal does not carry the note that refuted it: %s", plain.Message)
	}
}
