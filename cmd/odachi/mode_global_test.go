package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/cli"
)

// machineHome points ODACHI_HOME at a folder this test owns. These tests are
// deliberately not parallel: the variable is process-wide, and TestMain's
// pinned temp home is shared by every parallel test in the package.
func machineHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("ODACHI_HOME", home)
	return home
}

func globalReviewPath(t *testing.T, machine string) string {
	t.Helper()
	path, err := cli.GlobalReviewPath()
	if err != nil {
		t.Fatalf("GlobalReviewPath: %v", err)
	}
	if filepath.Dir(path) != machine {
		t.Fatalf("global path = %s, want under the test's ODACHI_HOME %s", path, machine)
	}
	return path
}

// TestReviewModeOnWritesTheMachineGlobalAndNotTheProject: round-trip through
// the real CLI -the switch lands in ~/.odachi/review.toml, the project's file
// keeps its bytes, and check then obeys the machine's switch.
func TestReviewModeOnWritesTheMachineGlobalAndNotTheProject(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	project := "mode = \"off\"\nkeep_verdicts = 3\n"
	writeFile(t, dir, "odd/review.toml", project)

	if code, out, errOut := runDir(t, dir, []string{"review", "mode", "on"}, ""); code != 0 {
		t.Fatalf("mode on: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	global, err := os.ReadFile(globalReviewPath(t, machine))
	if err != nil {
		t.Fatalf("read the global file: %v", err)
	}
	if !strings.Contains(string(global), `mode = "on"`) {
		t.Errorf("global file = %q, want mode = \"on\"", global)
	}
	stored, err := os.ReadFile(filepath.Join(dir, "odd", "review.toml"))
	if err != nil || string(stored) != project {
		t.Errorf("project file = %q, %v; want untouched %q", stored, err, project)
	}

	if code, _, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 2 || !strings.Contains(errOut, "no review for this tree") {
		t.Fatalf("check under the global on: code = %d, want 2 (stderr: %q)", code, errOut)
	}
	if code, _, errOut := runDir(t, dir, []string{"review", "mode", "off"}, ""); code != 0 {
		t.Fatalf("mode off: code = %d (stderr: %q)", code, errOut)
	}
	if code, out, errOut := runDir(t, dir, []string{"review", "mode", "status"}, ""); code != 0 || !strings.Contains(out, "review: off") || !strings.Contains(out, "global") {
		t.Fatalf("status after off: code = %d, out = %q, stderr = %q; want off named from the global layer", code, out, errOut)
	}
}

// TestReviewModeStatusNamesTheDecidingLayer: with the project saying on and
// the machine saying off, status tells the human which layer decided.
func TestReviewModeStatusNamesTheGlobalLayer(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	writeFile(t, dir, "odd/review.toml", "mode = \"on\"\n")
	if err := os.WriteFile(globalReviewPath(t, machine), []byte("mode = \"off\"\n"), 0o644); err != nil {
		t.Fatalf("write the global file: %v", err)
	}

	code, out, errOut := runDir(t, dir, []string{"review", "mode", "status"}, "")
	if code != 0 {
		t.Fatalf("status: code = %d (stderr: %q)", code, errOut)
	}
	if !strings.Contains(out, "review: off") || !strings.Contains(out, "global") {
		t.Errorf("status = %q, want off decided by the global layer", out)
	}
}

// TestCheckBlockedLineNamesTheGlobalLayer: at the binary level, with the
// machine global on and the project seeded off, the gate's refusal names
// the layer that required the verdict -not the project file that said the
// opposite (0495/T3 seam).
func TestCheckBlockedLineNamesTheGlobalLayer(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	writeFile(t, dir, "odd/review.toml", "mode = \"off\"\n")
	if err := os.WriteFile(globalReviewPath(t, machine), []byte("mode = \"on\"\n"), 0o644); err != nil {
		t.Fatalf("write the global file: %v", err)
	}

	code, _, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, "")
	if code != 2 {
		t.Fatalf("check under the global on: code = %d, want 2 (stderr: %q)", code, errOut)
	}
	if !strings.Contains(errOut, "the global review file declares on") {
		t.Errorf("stderr = %q, want the global layer named as the decider", errOut)
	}
	if strings.Contains(errOut, "odd/review.toml declares on") {
		t.Errorf("stderr = %q, credits the project file, which said off", errOut)
	}
}

// TestCheckCloneOffOverridesGlobalOnAtTheBinaryLevel: the full chain through
// the CLI -global on, project on, clone off written by `review mode off
// --clone`- and the gate stands down.
func TestCheckCloneOffOverridesGlobalOnAtTheBinaryLevel(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	writeFile(t, dir, "odd/review.toml", "mode = \"on\"\n")
	if err := os.WriteFile(globalReviewPath(t, machine), []byte("mode = \"on\"\n"), 0o644); err != nil {
		t.Fatalf("write the global file: %v", err)
	}

	if code, _, errOut := runDir(t, dir, []string{"review", "mode", "off", "--clone"}, ""); code != 0 {
		t.Fatalf("mode off --clone: code = %d (stderr: %q)", code, errOut)
	}
	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 0 {
		t.Fatalf("check under the clone off: code = %d, want 0 (stdout: %q, stderr: %q)", code, out, errOut)
	}
}

// TestReviewShowBlockedNamesTheModeLayer: the human --show output names
// the layer that decided the mode even in the blocked shape -the verdict
// -less tree whose report goes to stderr- and not only in --json (0495
// review correction).
func TestReviewShowBlockedNamesTheModeLayer(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	writeFile(t, dir, "odd/review.toml", "mode = \"off\"\n")
	if err := os.WriteFile(globalReviewPath(t, machine), []byte("mode = \"on\"\n"), 0o644); err != nil {
		t.Fatalf("write the global file: %v", err)
	}

	_, out, errOut := runDir(t, dir, []string{"review", "--show"}, "")
	combined := out + errOut
	if !strings.Contains(combined, "the global review file declares on") {
		t.Errorf("human --show output does not name the deciding layer:\nstdout: %s\nstderr: %s", out, errOut)
	}
}

// TestCloneOverrideWithModelsRefusesNamingTheGlobalFile: a clone override
// that tries to fix lens models is refused naming where models live -the
// machine global file, by its resolved path- instead of a bare unknown-key
// complaint (0495 review correction).
func TestCloneOverrideWithModelsRefusesNamingTheGlobalFile(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	writeFile(t, dir, ".git/odachi/review-mode.toml", "mode = \"off\"\n\n[lenses]\nrisk = \"clone/model\"\n")

	code, _, errOut := runDir(t, dir, []string{"review", "mode", "status"}, "")
	if code == 0 {
		t.Fatal("status over a clone override carrying models succeeded")
	}
	want := globalReviewPath(t, machine)
	if !strings.Contains(errOut, want) {
		t.Errorf("stderr = %q, want the global file path %s named as where models are set", errOut, want)
	}
}

// TestDoctorNamesTheGlobalLayerAtTheBinaryLevel: through the real CLI,
// doctor resolves the same chain the gate obeys -global on with no
// project file reads on-from-global (never "off by default"), and the
// quorum counts the global's lens models (0495 review correction).
func TestDoctorNamesTheGlobalLayerAtTheBinaryLevel(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	if err := os.Remove(filepath.Join(dir, "odd", "review.toml")); err != nil {
		t.Fatalf("remove the seeded project file: %v", err)
	}
	if err := os.WriteFile(globalReviewPath(t, machine), []byte("mode = \"on\"\n\n[lenses]\nrisk = \"machine/one\"\nreliability = \"machine/two\"\n"), 0o644); err != nil {
		t.Fatalf("write the global file: %v", err)
	}

	code, out, errOut := runDir(t, dir, []string{"doctor"}, "")
	body := out + errOut
	if !strings.Contains(body, "the global review file declares on") {
		t.Errorf("doctor does not name the global layer:\n%s", body)
	}
	if strings.Contains(body, "off by default") {
		t.Errorf("doctor narrates an off-by-absence under a global on:\n%s", body)
	}
	for _, want := range []string{"2 of 2", "machine/one", "machine/two"} {
		if !strings.Contains(body, want) {
			t.Errorf("doctor quorum does not count the global models (%q):\n%s", want, body)
		}
	}
	_ = code
}

// TestReviewModeFlipPreservesAnExplicitZeroInTheGlobal: a global layer
// that declared max_prompt_kb = 0 and lens_timeout_s = 0 decided those
// zeros over the project; flipping the switch through the real CLI must
// not drop them and resurrect the project's numbers underneath (0495
// review correction).
func TestReviewModeFlipPreservesAnExplicitZeroInTheGlobal(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	writeFile(t, dir, "odd/review.toml", "mode = \"on\"\nmax_prompt_kb = 96\nlens_timeout_s = 900\n")
	path := globalReviewPath(t, machine)
	if err := os.WriteFile(path, []byte("mode = \"off\"\nmax_prompt_kb = 0\nlens_timeout_s = 0\n"), 0o644); err != nil {
		t.Fatalf("write the global file: %v", err)
	}

	if code, _, errOut := runDir(t, dir, []string{"review", "mode", "on"}, ""); code != 0 {
		t.Fatalf("mode on: code = %d (stderr: %q)", code, errOut)
	}
	global, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the global file: %v", err)
	}
	for _, want := range []string{`mode = "on"`, "max_prompt_kb = 0", "lens_timeout_s = 0"} {
		if !strings.Contains(string(global), want) {
			t.Errorf("global after the flip = %q, want %q preserved", global, want)
		}
	}
}

// TestReviewModeWriteRefusesACorruptGlobalNamingIt: a machine file nobody
// can parse is never overwritten blind -the refusal names it and its bytes
// survive for the human to fix or remove.
func TestReviewModeWriteRefusesACorruptGlobalNamingIt(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	path := globalReviewPath(t, machine)
	corrupt := "mode = \"on\n"
	writeFile(t, filepath.Dir(path), "review.toml", corrupt)

	code, _, errOut := runDir(t, dir, []string{"review", "mode", "on"}, "")
	if code == 0 {
		t.Fatal("mode on over a corrupt global succeeded")
	}
	if !strings.Contains(errOut, path) {
		t.Errorf("stderr = %q, want the global path named", errOut)
	}
	stored, err := os.ReadFile(path)
	if err != nil || string(stored) != corrupt {
		t.Errorf("global after refusal = %q, %v; want the corrupt bytes untouched", stored, err)
	}
}
