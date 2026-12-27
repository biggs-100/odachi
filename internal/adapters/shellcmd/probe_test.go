package shellcmd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/shellcmd"
)

func TestProbeBuildsACleanEnvironmentAndWritesReceipt(t *testing.T) {
	t.Setenv("ODACHI_PROBE_SECRET", "do-not-leak")
	t.Setenv("ODACHI_PROBE_ALLOWED", "allowed-value")
	run := filepath.Join(t.TempDir(), "odachi-review-probe")
	if err := os.MkdirAll(filepath.Join(run, "candidate"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(run, ".odachi-scratch.json"), []byte(`{"linked":[{"path":"node_modules"}],"missing":["node_modules"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	receiptPath := filepath.Join(t.TempDir(), "receipt.json")

	blocked := shellcmd.RunProbe(shellcmd.ProbeOptions{
		Dir: filepath.Join(run, "candidate"), Command: envCommand("ODACHI_PROBE_SECRET"), TimeoutSeconds: 30, ReceiptPath: receiptPath,
	})
	if blocked.Err != nil || blocked.ExitCode != 0 {
		t.Fatalf("blocked probe = %+v", blocked)
	}
	if strings.Contains(blocked.Stdout, "do-not-leak") {
		t.Errorf("non-allowlisted variable reached the probe: %q", blocked.Stdout)
	}

	allowed := shellcmd.RunProbe(shellcmd.ProbeOptions{
		Dir: filepath.Join(run, "candidate"), Command: envCommand("ODACHI_PROBE_ALLOWED"), TimeoutSeconds: 30,
		PassEnv: []string{"ODACHI_PROBE_ALLOWED"}, ReceiptPath: receiptPath,
	})
	if allowed.Err != nil || allowed.ExitCode != 0 || !strings.Contains(allowed.Stdout, "allowed-value") {
		t.Fatalf("allowlisted probe = %+v", allowed)
	}

	data, err := os.ReadFile(receiptPath)
	if err != nil {
		t.Fatalf("receipt: %v", err)
	}
	var receipt shellcmd.ProbeReceipt
	if err := json.Unmarshal(data, &receipt); err != nil {
		t.Fatalf("receipt JSON: %v", err)
	}
	if !receipt.CleanEnv || receipt.Attempts != 1 || receipt.ExitCode != 0 || receipt.Stop == "" {
		t.Errorf("receipt = %+v", receipt)
	}
	if len(receipt.Linked) != 1 || receipt.Linked[0] != "node_modules" || len(receipt.Missing) != 1 {
		t.Errorf("receipt dependency fields = linked %v missing %v", receipt.Linked, receipt.Missing)
	}
}

// TestAPassedVariableOverridesTheProbesOwn: the probe points HOME and
// USERPROFILE at a private scratch, and a human who names one of them means it:
// the command reads the passed value, not the scratch written first.
func TestAPassedVariableOverridesTheProbesOwn(t *testing.T) {
	want := t.TempDir()
	t.Setenv("HOME", want)

	outcome := shellcmd.RunProbe(shellcmd.ProbeOptions{
		Dir: t.TempDir(), Command: envCommand("HOME"), TimeoutSeconds: 30,
		PassEnv: []string{"HOME"},
	})
	if outcome.Err != nil || outcome.ExitCode != 0 {
		t.Fatalf("probe = %+v", outcome)
	}
	if got := strings.TrimSpace(outcome.Stdout); got != want {
		t.Errorf("HOME = %q, want the passed %q, not the probe's scratch", got, want)
	}
}

// TestProbeInheritsThePOSIXConfigurationRoots: a client that reads its agents
// and credentials from XDG_CONFIG_HOME and XDG_DATA_HOME must find them inside
// the probe; the clean environment keeps HOME and TEMP private, but the
// configuration roots are the POSIX peers of Windows AppData and LocalAppData
// and cross by default.
func TestProbeInheritsThePOSIXConfigurationRoots(t *testing.T) {
	config := t.TempDir()
	data := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_DATA_HOME", data)

	for _, tc := range []struct {
		name, want string
	}{
		{"XDG_CONFIG_HOME", config},
		{"XDG_DATA_HOME", data},
	} {
		outcome := shellcmd.RunProbe(shellcmd.ProbeOptions{
			Dir: t.TempDir(), Command: envCommand(tc.name), TimeoutSeconds: 30,
		})
		if outcome.Err != nil || outcome.ExitCode != 0 {
			t.Fatalf("%s probe = %+v", tc.name, outcome)
		}
		if got := strings.TrimSpace(outcome.Stdout); got != tc.want {
			t.Errorf("%s = %q, want the parent's %q", tc.name, got, tc.want)
		}
	}
}

func TestProbeRetriesAStallAndKeepsTheSecondAnswer(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	command := "if test -f tried.marker; then echo recovered; else touch tried.marker; sleep 2; fi"
	if runtime.GOOS == "windows" {
		command = `if exist tried.marker (echo recovered) else (type nul > tried.marker & ping -n 3 127.0.0.1 >nul)`
	}
	outcome := shellcmd.RunProbe(shellcmd.ProbeOptions{
		Dir: dir, Command: command, TimeoutSeconds: 5,
		FirstOutput: 500 * time.Millisecond, Idle: 500 * time.Millisecond, CPUPoll: 20 * time.Millisecond,
	})
	if outcome.Err != nil || outcome.Stop != shellcmd.StopNone || outcome.ExitCode != 0 {
		t.Fatalf("recovering probe = %+v", outcome)
	}
	if outcome.Receipt.Attempts != 2 || !strings.Contains(outcome.Stdout, "recovered") {
		t.Errorf("attempts=%d stdout=%q, want recovered on the second bounded attempt", outcome.Receipt.Attempts, outcome.Stdout)
	}
}

// TestProbeSurvivesSilenceWhileTheChildBurnsCPU: a verifier that compiles or
// reasons is working even when it prints nothing. The silence clock measures
// progress, and process-tree CPU time is progress: only the total deadline may
// stop a child that keeps burning CPU.
func TestProbeSurvivesSilenceWhileTheChildBurnsCPU(t *testing.T) {
	t.Parallel()
	outcome := shellcmd.RunProbe(shellcmd.ProbeOptions{
		Dir: ".", Command: cpuBusyCommand(), TimeoutSeconds: 3,
		FirstOutput: 400 * time.Millisecond, Idle: 400 * time.Millisecond, CPUPoll: 20 * time.Millisecond,
	})
	if outcome.Err != nil {
		t.Fatalf("RunProbe: %v", outcome.Err)
	}
	if outcome.Stop == shellcmd.StopSilence {
		t.Fatalf("a child burning CPU was stopped by the silence clock: %+v", outcome.Receipt)
	}
	if outcome.Stop != shellcmd.StopDeadline {
		t.Errorf("Stop = %v, want the total deadline for a child that never answered", outcome.Stop)
	}
}

func TestProbeStalledCommandIsKilledAndRetriedAtMostOnce(t *testing.T) {
	t.Parallel()
	start := time.Now()
	outcome := shellcmd.RunProbe(shellcmd.ProbeOptions{
		Dir: ".", Command: quietCommand(), TimeoutSeconds: 8,
		FirstOutput: 80 * time.Millisecond, Idle: 80 * time.Millisecond, CPUPoll: 20 * time.Millisecond,
	})
	elapsed := time.Since(start)
	if outcome.Err != nil {
		t.Fatalf("RunProbe: %v", outcome.Err)
	}
	if outcome.Stop != shellcmd.StopSilence {
		t.Fatalf("Stop = %v, want StopSilence; exit=%d", outcome.Stop, outcome.ExitCode)
	}
	if outcome.Receipt.Attempts != 2 {
		t.Errorf("attempts = %d, want one bounded retry", outcome.Receipt.Attempts)
	}
	if outcome.ExitCode >= 0 {
		t.Errorf("ExitCode = %d, want a negative stopped code", outcome.ExitCode)
	}
	if elapsed > 5*time.Second {
		t.Errorf("stalled probe took %v, want the watchdog to stop both attempts well before the 8s deadline", elapsed)
	}
}
