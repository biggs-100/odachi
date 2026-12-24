package main

import (
	"strings"
	"testing"
)

// TestSinceDoesNotGoWithTheReadOnlyForms: --since corrects a verdict, and a
// correction of a read-only form would be a flag nobody reads. The refusal names
// the three forms it does not go with, before anything is read or written.
func TestSinceDoesNotGoWithTheReadOnlyForms(t *testing.T) {
	for _, other := range [][]string{
		{"--show"},
		{"--refute", "abc"},
		{"--dismiss", "a.go:1", "--because", "why"},
	} {
		args := append([]string{"review", "--since", "1111111111111111111111111111111111111111"}, other...)

		code, _, errOut := runDir(t, t.TempDir(), args, "")

		if code != 1 {
			t.Errorf("%v: code = %d, want 1", args, code)
		}
		if !strings.Contains(errOut, "--since corrects a verdict") {
			t.Errorf("%v: the refusal does not name the flag: %s", args, errOut)
		}
	}
}

// TestSinceComposesWithFill: a refused correction answer is kept under its own
// tree, so the fill lane can re-ask its declaration while --since keeps the run on
// the correction lane. The CLI must not refuse the combination before the app sees
// it (0547).
func TestSinceComposesWithFill(t *testing.T) {
	code, _, errOut := runDir(t, t.TempDir(),
		[]string{"review", "--since", "1111111111111111111111111111111111111111", "--fill"}, "")

	if code == 0 {
		t.Log("the empty folder answered without blocking; the guard is what this test checks")
	}
	if strings.Contains(errOut, "does not go with") {
		t.Fatalf("--since --fill was refused by the CLI guard: %s", errOut)
	}
}

// TestSinceRefusesABaseItWouldSilentlyReplace: a correction keeps the base of the
// verdict it completes. Accepting --base beside it would let the flag do nothing and
// say nothing, which is a lie about what the run obeyed.
func TestSinceRefusesABaseItWouldSilentlyReplace(t *testing.T) {
	code, _, errOut := runDir(t, t.TempDir(),
		[]string{"review", "--since", "1111111111111111111111111111111111111111", "--base", "main"}, "")

	if code != 1 {
		t.Errorf("code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "keeps the base of the verdict it corrects") {
		t.Errorf("the refusal does not name the substitution: %s", errOut)
	}
}
