package review_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// attachApproved stores one approved verdict for the current tree through the
// real attach lane and returns what landed on disk with the run that stored it.
// Every ack test starts from a stored verdict, because the token lives in the
// file and nowhere else.
func attachApproved(t *testing.T, p *project) (domainreview.Verdict, review.Result) {
	t.Helper()
	p.host.model = "host/default"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeOK {
		t.Fatalf("attach: code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	return stored, result
}

// TestAStoredApprovalIsBornPendingWithAPrintedToken: an approval is not
// authority until somebody acks it, and the run is where the token is read
// for the first time - the file is the only source, and nobody would go
// looking for it.
func TestAStoredApprovalIsBornPendingWithAPrintedToken(t *testing.T) {
	p := newProject()

	stored, result := attachApproved(t, p)

	if stored.Verdict != domainreview.Approved {
		t.Fatalf("stored verdict = %q, want approved", stored.Verdict)
	}
	if !stored.Pending() {
		t.Fatal("a newly stored approval is not pending: the gate would count it before the ack")
	}
	token := stored.AckToken()
	if token == "" {
		t.Fatal("the stored approval carries no token: nothing could ever seal it")
	}

	if !strings.Contains(strings.Join(result.Lines, "\n"), "odachi review --ack "+token) {
		t.Errorf("the run does not print the ack command for %s:\n%s", token, strings.Join(result.Lines, "\n"))
	}
}

// TestTheStoredRunPrintsTheAckCommand: the first run that stores the verdict
// prints the exact command, token included, so the human copies one line
// instead of assembling it from a field name.
func TestTheStoredRunPrintsTheAckCommand(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeOK {
		t.Fatalf("attach: code = %d, want 0 (%s)", result.Code, result.Message)
	}
	token := result.Verdict.AckToken()
	if token == "" {
		t.Fatal("the result carries no token")
	}
	if result.Ack != token {
		t.Errorf("result.Ack = %q, want %q: the JSON field and the stored token are one value", result.Ack, token)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "odachi review --ack "+token) {
		t.Errorf("the lines do not name the ack command:\n%s", strings.Join(result.Lines, "\n"))
	}
}

// TestTheExactAckSealsTheStoredVerdict: the token compared byte for byte, and
// the seal is the tool's own clock written into the file.
func TestTheExactAckSealsTheStoredVerdict(t *testing.T) {
	p := newProject()
	stored, _ := attachApproved(t, p)
	token := stored.AckToken()

	result := p.run(review.Options{Ack: token})
	if result.Code != review.CodeOK {
		t.Fatalf("ack: code = %d, want 0 (%s)", result.Code, result.Message)
	}

	sealed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the sealed verdict does not parse: %v", err)
	}
	if sealed.Pending() {
		t.Error("the verdict is still pending after its exact ack")
	}
	if want := "2026-10-21T20:31:00Z"; sealed.Ack.At != want {
		t.Errorf("ack time = %q, want the stamped %q", sealed.Ack.At, want)
	}
	if sealed.AckToken() != token {
		t.Errorf("AckToken = %q, want the preserved %q: a replay compares it", sealed.AckToken(), token)
	}
}

// TestAReplayedAckAnswersTheSameAndWritesNoByte: the second ack is the same
// answer to the same question. It prints what the first printed and touches
// nothing, because the seal is already in the file.
func TestAReplayedAckAnswersTheSameAndWritesNoByte(t *testing.T) {
	p := newProject()
	stored, _ := attachApproved(t, p)
	token := stored.AckToken()

	first := p.run(review.Options{Ack: token})
	if first.Code != review.CodeOK {
		t.Fatalf("first ack: code = %d, want 0 (%s)", first.Code, first.Message)
	}
	before := append([]byte{}, p.files.files[storePath(currentTree)]...)
	writes := len(p.files.writes)

	second := p.run(review.Options{Ack: token})

	if second.Code != review.CodeOK {
		t.Fatalf("replayed ack: code = %d, want 0 (%s)", second.Code, second.Message)
	}
	if second.Message != first.Message {
		t.Errorf("replayed message = %q, want the first %q", second.Message, first.Message)
	}
	if !slices.Equal(second.Lines, first.Lines) {
		t.Errorf("replayed lines = %v, want the first %v", second.Lines, first.Lines)
	}
	if len(p.files.writes) != writes {
		t.Errorf("the replay wrote %v, want no write", p.files.writes[writes:])
	}
	if after := p.files.files[storePath(currentTree)]; string(after) != string(before) {
		t.Errorf("the replay changed the stored verdict:\n before %s\n after %s", before, after)
	}
}

// TestAWrongTokenIsRefusedAndTheStoreKeepsItsBytes: a token from another tree
// (or a typo) reads exactly like any other wrong one, and the refusal names
// where the valid token is read. The store is not touched: no write, no byte.
func TestAWrongTokenIsRefusedAndTheStoreKeepsItsBytes(t *testing.T) {
	p := newProject()
	_, _ = attachApproved(t, p)
	before := append([]byte{}, p.files.files[storePath(currentTree)]...)
	writes := len(p.files.writes)

	result := p.run(review.Options{Ack: "deadbeef"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "odachi review --show") {
		t.Errorf("message = %q, want it to name where the valid token is read", result.Message)
	}
	if len(p.files.writes) != writes {
		t.Errorf("the refusal wrote %v, want no write", p.files.writes[writes:])
	}
	if after := p.files.files[storePath(currentTree)]; string(after) != string(before) {
		t.Error("the refusal changed the stored verdict")
	}
}

// TestAnAckWithoutAVerdictNamesTheReview: there is nothing to seal, and the
// answer is the command that produces the verdict, not a token mismatch.
func TestAnAckWithoutAVerdictNamesTheReview(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{Ack: "deadbeef"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "odachi review") {
		t.Errorf("message = %q, want it to name the review command", result.Message)
	}
}

// TestAnAckAgainstChangesRequestedSaysAFixAnswersIt: a changes-requested
// verdict carries no acknowledgement record either, and acking it must not
// claim the verdict is an already final approval.
func TestAnAckAgainstChangesRequestedSaysAFixAnswersIt(t *testing.T) {
	p := newProject()
	p.files.files[storePath(currentTree)] = domainreview.Render(domainreview.Verdict{
		Schema:   17,
		Tree:     currentTree,
		Base:     "HEAD",
		Reviewer: "humano",
		Lenses:   []string{domainreview.Reliability},
		Verdict:  domainreview.ChangesRequested,
	})

	result := p.run(review.Options{Ack: "deadbeef"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "asks for changes") {
		t.Errorf("message = %q, want it to say a fix answers the changes", result.Message)
	}
	if strings.Contains(result.Message, "already final needs no acknowledgement") {
		t.Errorf("message = %q, want no final-approval text for changes_requested", result.Message)
	}
}

// TestALegacyVerdictIsFinalAndNeedsNoAck: a file stored before the verb has no
// token to compare, and it already counted as a review. An ack against it is
// refused as unnecessary, with the verdict still on disk byte for byte.
func TestALegacyVerdictIsFinalAndNeedsNoAck(t *testing.T) {
	p := newProject()
	legacy := `{"schema":13,"tree":"` + currentTree + `","base":"HEAD","reviewer":"humano","at":"2026-10-20T10:00:00Z","findings":[],"verdict":"approved"}`
	p.files.files[storePath(currentTree)] = []byte(legacy)

	result := p.run(review.Options{Ack: "deadbeef"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"final", "needs no acknowledgement"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("message = %q, want it to say the verdict is already final and needs no acknowledgement", result.Message)
		}
	}
	if strings.Contains(result.Message, "odachi review --show") {
		t.Errorf("message = %q, want no --show pointer for an already final verdict", result.Message)
	}
	if got := string(p.files.files[storePath(currentTree)]); got != legacy {
		t.Error("the refusal rewrote a legacy verdict")
	}
}
