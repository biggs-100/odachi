package verify_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/verify"
	"github.com/biggs-100/odachi/internal/domain/canary"
)

// seededCandidate puts one readable changed file inside the frozen candidate,
// so the access canary has a real line to ask for.
func seededCandidate(files *fakeFiles, git *fakeGit) {
	files.files[filepath.Join(git.frozenCandidate(), "a.go")] = "package probe\n"
}

// TestTheFrozenPromptAsksTheCanaryAndTheBareOneDoesNot: the canary belongs to
// the run that reads a frozen candidate; the bare form prints a prompt nobody
// can answer it from.
func TestTheFrozenPromptAsksTheCanaryAndTheBareOneDoesNot(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree}
	seededCandidate(files, git)
	shell := &fakeShell{stdout: answer("")}
	opts := options()
	opts.Changed = []string{"a.go"}

	verify.Run(opts, files, git, shell)

	for _, want := range []string{
		"## Access canary",
		"canary: package probe",
		"canary: " + canary.AbsentPath + " is absent",
	} {
		if !strings.Contains(shell.input, want) {
			t.Errorf("the frozen prompt does not ask %q:\n%s", want, shell.input)
		}
	}
	if bare := verify.Prompt(options(), tree); strings.Contains(bare, "Access canary") {
		t.Fatal("the bare prompt asks a canary nobody can answer")
	}
}

// TestTheVerifierAnswerIsCheckedAgainstTheCanary: an answer that does not carry
// both canary lines is refused as one that never showed it read the candidate,
// and an answer that carries them is stored as before.
func TestTheVerifierAnswerIsCheckedAgainstTheCanary(t *testing.T) {
	files := newFakeFiles()
	git := &fakeGit{tree: tree}
	seededCandidate(files, git)
	opts := options()
	opts.Changed = []string{"a.go"}

	blind := &fakeShell{stdout: answer("")}
	refused := verify.Run(opts, files, git, blind)
	if refused.Code != verify.CodeBlocked {
		t.Fatalf("Code = %d, want %d for an answer without the canary (%s)", refused.Code, verify.CodeBlocked, refused.Message)
	}
	if !strings.Contains(refused.Message, "access canary") {
		t.Errorf("the refusal does not name the canary: %s", refused.Message)
	}
	if _, stored := files.files[storedRecordPath()]; stored {
		t.Error("a record was stored for an answer without the canary")
	}

	read := &fakeShell{stdout: `{"schema":1,"tree":"` + tree + `","by":"otro/modelo","verdict":"verified","notes":["canary: package probe","canary: ` + canary.AbsentPath + ` is absent"]}`}
	result := verify.Run(opts, files, git, read)
	if result.Code != verify.CodeOK {
		t.Fatalf("Code = %d, want %d for an answer carrying both canary lines (%s)", result.Code, verify.CodeOK, result.Message)
	}
}
