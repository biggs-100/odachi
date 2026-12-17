package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ackTokenFrom reads the token the store printed: the rest of the line that
// names the ack command. The command is the deliverable, so the test reads the
// token from it instead of reaching into the store JSON.
func ackTokenFrom(t *testing.T, out string) string {
	t.Helper()
	const command = "odachi review --ack "
	for _, line := range strings.Split(out, "\n") {
		if i := strings.Index(line, command); i >= 0 {
			if token := strings.TrimSpace(line[i+len(command):]); token != "" {
				return token
			}
		}
	}
	t.Fatalf("no ack command in the output:\n%s", out)
	return ""
}

// ackStored seals the approval a review just stored: a stored approval is
// pending until its exact token is acknowledged, so a test about the gate has
// to seal it before the gate can count it. The token is read from the run's own
// printed command, never guessed.
func ackStored(t *testing.T, dir, reviewOut string) {
	t.Helper()
	token := ackTokenFrom(t, reviewOut)
	if code, out, errOut := runDir(t, dir, []string{"review", "--ack", token}, ""); code != 0 {
		t.Fatalf("ack after review: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
}

// pendingProject is changedProject with one approved verdict stored, the state
// every ack test starts from. It returns the project and the token the store
// printed. The store's ignore file and the proof are written first, so taking
// the proof later cannot move the tree the verdict was sealed for.
func pendingProject(t *testing.T) (string, string) {
	t.Helper()
	dir := changedProject(t)
	writeFile(t, dir, ".gitignore", "/proof/\n*.bak-*\n")

	verdict := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, verdict, `{"reviewer":"humano",`+declared(t, dir)+`"findings":[],"passes":[{"path":"internal/app/turnos.go","lens":"reliability"},{"path":".gitignore","lens":"reliability"}]}`)
	code, out, errOut := runDir(t, dir, []string{"review", "--attach", verdict}, "")
	if code != 0 {
		t.Fatalf("attach: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	return dir, ackTokenFrom(t, out)
}

// storedVerdict is the bytes of the one verdict the store holds, and its path.
func storedVerdict(t *testing.T, dir string) (string, []byte) {
	t.Helper()
	verdicts := reviewsIn(t, dir)
	if len(verdicts) != 1 {
		t.Fatalf("stored verdicts = %v, want exactly one", verdicts)
	}
	path := filepath.Join(dir, ".git", "odachi", "reviews", verdicts[0])
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return path, data
}

// TestReviewStoresAPendingApprovalAndPrintsTheAck: an approval is not authority
// by itself, and the run that stores it is where the token is read for the
// first time. --show names the same pending state, with the same command.
func TestReviewStoresAPendingApprovalAndPrintsTheAck(t *testing.T) {
	t.Parallel()
	dir, token := pendingProject(t)

	code, out, errOut := runDir(t, dir, []string{"review", "--show"}, "")
	if code != 0 {
		t.Fatalf("show: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	for _, want := range []string{"pending", "odachi review --ack " + token} {
		if !strings.Contains(out, want) {
			t.Errorf("--show does not name %q:\n%s", want, out)
		}
	}
}

// TestCheckBlocksAPendingApprovalUntilTheAck: the gate does not count a
// pending verdict. It names the exact ack command, and the same check passes
// once the token is sealed.
func TestCheckBlocksAPendingApprovalUntilTheAck(t *testing.T) {
	t.Parallel()
	dir, token := pendingProject(t)

	code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok", "--require-review"}, "")
	if code != 2 {
		t.Fatalf("check before ack: code = %d, want 2 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if want := "odachi review --ack " + token; !strings.Contains(errOut, want) {
		t.Errorf("the blocked line does not name %q:\n%s", want, errOut)
	}

	if code, out, errOut := runDir(t, dir, []string{"review", "--ack", token}, ""); code != 0 {
		t.Fatalf("ack: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	if code, out, errOut := runDir(t, dir, []string{"check", "--require-review"}, ""); code != 0 {
		t.Fatalf("check after ack: code = %d, want 0 (stdout: %q, stderr: %q)", code, out, errOut)
	}
}

// TestReviewAckReplayAnswersTheSameAndWritesNothing: the same command twice is
// one seal. The second answers exactly what the first did, and the file on disk
// is byte-identical.
func TestReviewAckReplayAnswersTheSameAndWritesNothing(t *testing.T) {
	t.Parallel()
	dir, token := pendingProject(t)

	code, first, errOut := runDir(t, dir, []string{"review", "--ack", token}, "")
	if code != 0 {
		t.Fatalf("first ack: code = %d (stdout: %q, stderr: %q)", code, first, errOut)
	}
	path, before := storedVerdict(t, dir)

	code, second, errOut := runDir(t, dir, []string{"review", "--ack", token}, "")
	if code != 0 {
		t.Fatalf("replayed ack: code = %d (stdout: %q, stderr: %q)", code, second, errOut)
	}
	if second != first {
		t.Errorf("the replay answered\n %q\nwant the first\n %q", second, first)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s after the replay: %v", path, err)
	}
	if string(after) != string(before) {
		t.Errorf("the replay rewrote the verdict:\n before %s\n after %s", before, after)
	}
}

// TestReviewAckRefusesAForeignTokenWithoutTouchingTheStore: a token from
// another tree (or a typo) is refused naming where the valid one is read, and
// the store is not one byte different.
func TestReviewAckRefusesAForeignTokenWithoutTouchingTheStore(t *testing.T) {
	t.Parallel()
	dir, _ := pendingProject(t)
	_, before := storedVerdict(t, dir)

	code, _, errOut := runDir(t, dir, []string{"review", "--ack", "deadbeef"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stderr: %q)", code, errOut)
	}
	if !strings.Contains(errOut, "odachi review --show") {
		t.Errorf("the refusal does not name where the valid token is read:\n%s", errOut)
	}
	_, after := storedVerdict(t, dir)
	if string(after) != string(before) {
		t.Error("the refused ack changed the stored verdict")
	}
}

// TestReviewAckWithoutAVerdictNamesTheReview: there is nothing to seal, and
// the answer is the command that produces a verdict.
func TestReviewAckWithoutAVerdictNamesTheReview(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	code, _, errOut := runDir(t, dir, []string{"review", "--ack", "deadbeef"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stderr: %q)", code, errOut)
	}
	if !strings.Contains(errOut, "odachi review") {
		t.Errorf("the refusal does not name the review command:\n%s", errOut)
	}
}

// TestReviewShowReadsALegacyVerdictAsFinal: a verdict stored before the verb
// carries no record and is final. Nothing asks it for an ack, because nobody
// could give one.
func TestReviewShowReadsALegacyVerdictAsFinal(t *testing.T) {
	t.Parallel()
	dir, _ := pendingProject(t)
	path, data := storedVerdict(t, dir)

	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("decoding the stored verdict: %v", err)
	}
	if _, ok := document["ack"]; !ok {
		t.Fatalf("the stored verdict carries no ack to strip:\n%s", data)
	}
	delete(document, "ack")
	document["schema"] = 13
	legacy, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		t.Fatalf("encoding the legacy verdict: %v", err)
	}
	if err := os.WriteFile(path, append(legacy, '\n'), 0o644); err != nil {
		t.Fatalf("rewriting the verdict as a legacy one: %v", err)
	}

	code, out, errOut := runDir(t, dir, []string{"review", "--show"}, "")
	if code != 0 {
		t.Fatalf("show: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if strings.Contains(out, "pending") {
		t.Errorf("a legacy verdict reads as pending:\n%s", out)
	}

	if code, _, errOut := runDir(t, dir, []string{"review", "--ack", "deadbeef"}, ""); code != 1 {
		t.Errorf("ack on a legacy verdict: code = %d, want 1 (stderr: %q)", code, errOut)
	}
}
