package main

import (
	"strings"
	"testing"
)

// TestReviewShowForecastRefusesRunsOverCeiling: --show prices the forecast
// instead of paying it, but the count still obeys the same ceiling a paid
// run obeys, and the refusal names the count and the bound.
func TestReviewShowForecastRefusesRunsOverCeiling(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	code, _, errOut := runDir(t, dir, []string{"review", "--show", "--runs", "11"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stderr: %q)", code, errOut)
	}
	for _, want := range []string{"--runs 11", "1 and 10"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the refusal does not contain %q: %q", want, errOut)
		}
	}
}

// TestReviewShowForecastRefusesInvalidModel: a forecast names the model each
// lens would pay, so the flag value is checked as the identifier the exec
// path would refuse to run with.
func TestReviewShowForecastRefusesInvalidModel(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	code, out, errOut := runDir(t, dir, []string{"review", "--show", "--model", "bad model"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if !strings.Contains(errOut, "a model is an identifier") {
		t.Errorf("the refusal is not the model validation: %q", errOut)
	}
	// --show lines go to stderr when there is no verdict yet, so the pricing
	// of an invalid model would land there, not on stdout.
	if strings.Contains(errOut, "bad model (1 draw)") {
		t.Errorf("an invalid model reached the forecast: %q", errOut)
	}
}

// TestReviewShowForecastPricesWithoutRunning: --show with --runs and --model
// typed prices that many draws with that model for the lenses this tree
// requires, and runs no reviewer to say so.
func TestReviewShowForecastPricesWithoutRunning(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	code, out, errOut := runDir(t, dir, []string{"review", "--show", "--runs", "3", "--model", "flag/model"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (no verdict yet) (stdout: %q, stderr: %q)", code, out, errOut)
	}
	// A show with no verdict yet is code 1, and ReportReview sends its lines
	// to stderr beside the message.
	if !strings.Contains(errOut, "model reliability: flag/model (3 draws)") {
		t.Errorf("the forecast does not price reliability as typed:\n%s", errOut)
	}
}
