package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// TestVerifySilenceSecondsSetsBothSilenceBudgets: --silence-seconds n is the
// single silence budget the verifier exposes; zero disables the silence clock
// and leaves --timeout as the only stop, and a negative value is refused
// naming the flag.
func TestVerifySilenceSecondsSetsBothSilenceBudgets(t *testing.T) {
	for _, tc := range []struct {
		seconds int
		want    time.Duration
	}{
		{0, 0},
		{45, 45 * time.Second},
	} {
		first, idle, err := verifySilence(tc.seconds)
		if err != nil {
			t.Fatalf("verifySilence(%d): %v", tc.seconds, err)
		}
		if first != tc.want || idle != tc.want {
			t.Errorf("verifySilence(%d) = %s/%s, want %s for both", tc.seconds, first, idle, tc.want)
		}
	}
	if _, _, err := verifySilence(-1); err == nil || !strings.Contains(err.Error(), "--silence-seconds") {
		t.Errorf("verifySilence(-1) error = %v, want a refusal naming --silence-seconds", err)
	}
}

// verifyStepDoc is a document with three steps tied to two requirements: the
// step a scoped verification closes reads its own text and its own tied
// requirement, never a neighbour's.
func verifyStepDoc() taskdoc.TaskDoc {
	return taskdoc.Parse(`# turnos

Base: 0123456789abcdef0123456789abcdef01234567

## Requirements (verbatim, from the user)
R1 · "the first requirement words"
R2 · "the second requirement words"

## Done when
- the feature promise

## Steps
- [ ] T1 · the first step   R1
- [ ] T2 · the second step   R2
- [ ] T3 · the third step   R1

## History
L1 · "the first requirement words"
`)
}

// TestVerifyStepResolvesTheNamedStepAndItsTiedRequirement: --step picks one
// step out of the document and the requirement that step cites, so the
// verifier is asked about that step's acceptance and no other.
func TestVerifyStepResolvesTheNamedStepAndItsTiedRequirement(t *testing.T) {
	scope, err := verifyStep(verifyStepDoc(), "T2")
	if err != nil {
		t.Fatalf("verifyStep(T2): %v", err)
	}
	if scope.ID != "T2" || scope.Text != "the second step" {
		t.Errorf("scope = %+v, want T2 with its own text", scope)
	}
	if scope.RequirementID != "R2" || scope.Requirement != "the second requirement words" {
		t.Errorf("scope requirement = %q (%q), want R2 and its words", scope.RequirementID, scope.Requirement)
	}
}

// TestVerifyStepRefusesAnUnknownStepNamingTheValidOnes: a step the document
// does not declare is refused with the ids it does declare, so the human can
// fix the flag without opening the file.
func TestVerifyStepRefusesAnUnknownStepNamingTheValidOnes(t *testing.T) {
	for _, id := range []string{"T9", "T-2", "2"} {
		_, err := verifyStep(verifyStepDoc(), id)
		if err == nil {
			t.Errorf("verifyStep(%q) resolved, want a refusal", id)
			continue
		}
		for _, want := range []string{`"` + id + `"`, "T1", "T2", "T3"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("the refusal for %q does not name %q: %v", id, want, err)
			}
		}
	}
}

// TestVerifyStepReadsTheRequirementWordsTheHumanLastChanged: a step tied to a
// requirement the human changed (`ask --change`) is judged on the new words,
// exactly as the whole-feature path reads them.
func TestVerifyStepReadsTheRequirementWordsTheHumanLastChanged(t *testing.T) {
	doc := verifyStepDoc()
	doc.History = append(doc.History, `L2 · CAMBIO R2 · "the changed second requirement"`)

	scope, err := verifyStep(doc, "T2")
	if err != nil {
		t.Fatalf("verifyStep(T2): %v", err)
	}
	if scope.Requirement != "the changed second requirement" {
		t.Errorf("requirement = %q, want the words the human changed it to", scope.Requirement)
	}
}

// writeVerifyDoc writes one feature document under dir/odd/tasks.
func writeVerifyDoc(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, "odd", "tasks", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

const verifyStepDocText = `# turnos

Base: 0123456789abcdef0123456789abcdef01234567

## Requirements (verbatim, from the user)
R1 · "the first requirement words"

## Done when
- the feature promise

## Steps
- [ ] T1 · the first step   R1
- [ ] T2 · the second step   R1

## History
L1 · "the first requirement words"
`

// TestRunVerifyRefusesAnUnknownStepBeforeRunningAnybody: --step T9 against a
// document that declares T1 and T2 stops the verb before a prompt is printed
// or a verifier could run, and the refusal names the valid ids.
func TestRunVerifyRefusesAnUnknownStepBeforeRunningAnybody(t *testing.T) {
	dir := t.TempDir()
	writeVerifyDoc(t, dir, "0001-turnos.md", verifyStepDocText)

	var stdout, stderr bytes.Buffer
	code := RunVerify(dir, []string{"--step", "T9"}, &stdout, &stderr)

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stdout: %q, stderr: %q)", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{`"T9"`, "T1", "T2"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr %q does not name %q", stderr.String(), want)
		}
	}
	if strings.Contains(stdout.String(), "the prompt the verifier will read") {
		t.Errorf("a prompt was printed for a step that does not exist:\n%s", stdout.String())
	}
}

// TestRunVerifyStepResolvesInsideTheFeatureTheFlagNames: --feature picks the
// document and --step picks inside it: a refusal under --feature 1 names only
// that document's steps, never the newest document's.
func TestRunVerifyStepResolvesInsideTheFeatureTheFlagNames(t *testing.T) {
	dir := t.TempDir()
	writeVerifyDoc(t, dir, "0001-turnos.md", verifyStepDocText)
	writeVerifyDoc(t, dir, "0002-otro.md", `# otro

Base: 0123456789abcdef0123456789abcdef01234567

## Requirements (verbatim, from the user)
R1 · "another feature"

## Done when
- another promise

## Steps
- [ ] T7 · a step of the newer feature   R1

## History
L1 · "another feature"
`)

	var stdout, stderr bytes.Buffer
	code := RunVerify(dir, []string{"--feature", "1", "--step", "T9"}, &stdout, &stderr)

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stdout: %q, stderr: %q)", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{"T1", "T2"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr %q does not name %q from feature 1", stderr.String(), want)
		}
	}
	if strings.Contains(stderr.String(), "T7") {
		t.Errorf("stderr %q names a step of the newest feature, not the one --feature picked", stderr.String())
	}
}
