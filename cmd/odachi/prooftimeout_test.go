package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// buildProofSleeper builds the smallest program that sleeps the number of
// seconds its argument names and answers the built path, quoted for the shell
// the proof command runs under. The handler seam this file pins — which
// timeout `check --run` hands the runner — is observable only through the
// gate's refusal on a timed-out proof, so the command has to be able to hang
// past a one-second budget on every platform CI runs (0498).
func buildProofSleeper(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "main.go")
	body := "package main\n\nimport (\n\t\"os\"\n\t\"strconv\"\n\t\"time\"\n)\n\n" +
		"func main() {\n\tn, _ := strconv.Atoi(os.Args[1])\n\ttime.Sleep(time.Duration(n) * time.Second)\n}\n"
	if err := os.WriteFile(source, []byte(body), 0o644); err != nil {
		t.Fatalf("write the sleeper source: %v", err)
	}
	path := filepath.Join(dir, "sleeper")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	build := exec.Command("go", "build", "-o", path, "main.go")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the sleeper: %v\n%s", err, out)
	}
	quoted := filepath.ToSlash(path)
	if strings.Contains(quoted, " ") {
		quoted = strconv.Quote(quoted)
	}
	return quoted
}

// TestCheckProofTimeoutResolvesGlobalProjectFlagAndDefault pins the handler
// wiring (0498): without --timeout the budget check hands the runner is the
// resolved proof_timeout_s — global over project over the shipped default —
// and a typed --timeout outranks both layers for that run. A one-second
// budget against a thirty-second sleeper makes the handed budget readable in
// the refusal; the shipped default's exact 1800 is pinned where a fake shell
// can record it (domain resolution and app/check), because no fixture waits
// half an hour to watch it expire. Deliberately not parallel: ODACHI_HOME is
// process-wide (machineHome).
func TestCheckProofTimeoutResolvesGlobalProjectFlagAndDefault(t *testing.T) {
	sleeper := buildProofSleeper(t)

	run := func(t *testing.T, global, project string, extra ...string) (int, string, string) {
		t.Helper()
		machine := machineHome(t)
		dir := changedProject(t)
		if global != "" {
			if err := os.WriteFile(globalReviewPath(t, machine), []byte(global), 0o644); err != nil {
				t.Fatalf("write the global file: %v", err)
			}
		}
		if project != "" {
			writeFile(t, dir, "odd/review.toml", project)
		}
		args := []string{"check", "--run", sleeper + " 30"}
		args = append(args, extra...)
		return runDir(t, dir, args, "")
	}

	t.Run("global one second beats project forty-five", func(t *testing.T) {
		code, out, errOut := run(t,
			"mode = \"off\"\nproof_timeout_s = 1\n",
			"mode = \"off\"\nproof_timeout_s = 45\n")
		if code == 0 || !strings.Contains(out+errOut, "the proof did not finish in 1s") {
			t.Fatalf("code = %d, want the 1s global budget in the refusal (stdout: %q, stderr: %q)", code, out, errOut)
		}
	})

	t.Run("project one second applies when the global is silent", func(t *testing.T) {
		code, out, errOut := run(t,
			"mode = \"off\"\n",
			"mode = \"off\"\nproof_timeout_s = 1\n")
		if code == 0 || !strings.Contains(out+errOut, "the proof did not finish in 1s") {
			t.Fatalf("code = %d, want the 1s project budget in the refusal (stdout: %q, stderr: %q)", code, out, errOut)
		}
	})

	t.Run("a typed timeout outranks both layers", func(t *testing.T) {
		code, out, errOut := run(t,
			"mode = \"off\"\nproof_timeout_s = 45\n",
			"mode = \"off\"\nproof_timeout_s = 45\n",
			"--timeout", "1")
		if code == 0 || !strings.Contains(out+errOut, "the proof did not finish in 1s") {
			t.Fatalf("code = %d, want the typed 1s budget in the refusal (stdout: %q, stderr: %q)", code, out, errOut)
		}
	})

	t.Run("no layer and no flag ships the long default", func(t *testing.T) {
		machine := machineHome(t)
		dir := changedProject(t)
		if err := os.WriteFile(globalReviewPath(t, machine), []byte("mode = \"off\"\n"), 0o644); err != nil {
			t.Fatalf("write the global file: %v", err)
		}
		writeFile(t, dir, "odd/review.toml", "mode = \"off\"\n")
		// A two-second sleeper finishes under any budget this suite has ever
		// shipped; the exact equality with 1800 is the fake-shell pin in
		// app/check and the resolution pin in domain/review.
		code, out, errOut := runDir(t, dir, []string{"check", "--run", sleeper + " 2"}, "")
		if code != 0 {
			t.Fatalf("code = %d, want 0: the shipped default outwaits a two-second proof (stdout: %q, stderr: %q)", code, out, errOut)
		}
	})
}

// TestCheckProofTimeoutTypedZeroIsRefused pins the handler guard at the
// seam the resolution subtests cannot see (0498 review): a typed
// `--timeout 0` is not the untyped sentinel, so it is refused naming the
// valid form instead of falling through to the resolved default. Deleting
// the guard would let this run proceed and fail these assertions.
func TestCheckProofTimeoutTypedZeroIsRefused(t *testing.T) {
	machineHome(t)
	dir := t.TempDir()

	code, out, errOut := runDir(t, dir, []string{"check", "--run", "true", "--timeout", "0"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	for _, want := range []string{"--timeout has to be greater than zero seconds", "odachi check -h"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr %q does not name %q", errOut, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "proof")); !os.IsNotExist(err) {
		t.Errorf("a refused typed zero ran the proof anyway (stat proof err = %v)", err)
	}
}

// TestCheckProofTimeoutTypedNegativeIsRefused pins the same guard below
// zero (0498 review): a typed negative timeout names the valid form and
// runs nothing, where an untyped --timeout still resolves from config.
func TestCheckProofTimeoutTypedNegativeIsRefused(t *testing.T) {
	machineHome(t)
	dir := t.TempDir()

	code, out, errOut := runDir(t, dir, []string{"check", "--run", "true", "--timeout=-1"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	for _, want := range []string{"--timeout has to be greater than zero seconds", "odachi check -h"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr %q does not name %q", errOut, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "proof")); !os.IsNotExist(err) {
		t.Errorf("a refused negative timeout ran the proof anyway (stat proof err = %v)", err)
	}
}
