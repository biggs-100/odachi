package reviewtoml_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// TestDecodeGlobalRefusesDeclaredChecksNamingTheKey: the global file carries
// the machine's judges, never the project's tools -a check declared there
// would run the declaring repository's commands on every machine that cloned
// it, so the key is invalid and the error names it.
func TestDecodeGlobalRefusesDeclaredChecksNamingTheKey(t *testing.T) {
	data := []byte("mode = \"on\"\n\n[[check]]\nname = \"lint\"\ncommand = \"lint ./...\"\nseverity = \"WARNING\"\nremedy = \"fix it\"\n")
	_, err := reviewtoml.DecodeGlobal(data)
	if err == nil {
		t.Fatal("DecodeGlobal accepted declared checks in the global file")
	}
	if !strings.Contains(err.Error(), "check") {
		t.Errorf("error = %q, want the check key named", err)
	}
}

// TestDecodeGlobalWithoutAModeLeavesTheModeUnset: a global file that never
// decided the switch must read as silence, not as the project's old refusal -
// per-key fallthrough needs to tell "absent" from "off".
func TestDecodeGlobalWithoutAModeLeavesTheModeUnset(t *testing.T) {
	got, err := reviewtoml.DecodeGlobal([]byte("[lenses]\nrisk = \"machine/judge\"\n"))
	if err != nil {
		t.Fatalf("DecodeGlobal = %v", err)
	}
	if got.ModeSet {
		t.Errorf("ModeSet = true with mode %q, want unset", got.Mode)
	}
	if got.Lenses["risk"] != "machine/judge" {
		t.Errorf("risk = %q, want machine/judge", got.Lenses["risk"])
	}
}

// TestDecodeGlobalReadsModelsTimeoutsAndBudget: same vocabulary as the
// project file minus the checks -mode, lenses, verifier, subagents and the
// three numbers.
func TestDecodeGlobalReadsModelsTimeoutsAndBudget(t *testing.T) {
	data := []byte(`mode = "off"
verify = "machine/verifier"
reviewer = "machine/reviewer"
max_prompt_kb = 64
check_timeout_s = 45
lens_timeout_s = 1200

[lenses]
risk = "machine/judge"

[subagents]
worker = "machine/worker"
`)
	got, err := reviewtoml.DecodeGlobal(data)
	if err != nil {
		t.Fatalf("DecodeGlobal = %v", err)
	}
	if !got.ModeSet || got.Mode != review.ModeOff {
		t.Errorf("mode = %q set=%v, want off set", got.Mode, got.ModeSet)
	}
	if got.Verify != "machine/verifier" || !got.VerifySet {
		t.Errorf("verify = %q set=%v, want machine/verifier set", got.Verify, got.VerifySet)
	}
	if got.Reviewer != "machine/reviewer" || !got.ReviewerSet {
		t.Errorf("reviewer = %q set=%v, want machine/reviewer set", got.Reviewer, got.ReviewerSet)
	}
	if got.Lenses["risk"] != "machine/judge" || got.Subagents["worker"] != "machine/worker" {
		t.Errorf("models = %v / %v, want both machine models", got.Lenses, got.Subagents)
	}
	if got.MaxPromptKB != 64 || !got.MaxPromptKBSet {
		t.Errorf("max_prompt_kb = %d set=%v, want 64 set", got.MaxPromptKB, got.MaxPromptKBSet)
	}
	if got.LensTimeout != 1200 || !got.LensTimeoutSet {
		t.Errorf("lens_timeout_s = %d set=%v, want 1200 set", got.LensTimeout, got.LensTimeoutSet)
	}
	if got.CheckTimeout != 45 || !got.CheckTimeoutSet {
		t.Errorf("check_timeout_s = %d set=%v, want 45 set", got.CheckTimeout, got.CheckTimeoutSet)
	}
}

// TestDecodeGlobalRefusesAModeItCannotRead: a typo in the global switch is a
// refusal, never a guessed off -the same rule the project file obeys.
func TestDecodeGlobalRefusesAModeItCannotRead(t *testing.T) {
	if _, err := reviewtoml.DecodeGlobal([]byte("mode = \"maybe\"\n")); err == nil {
		t.Fatal("DecodeGlobal accepted a mode that is neither on nor off")
	}
	if _, err := reviewtoml.DecodeGlobal([]byte("mode = \"\"\n")); err == nil {
		t.Fatal("DecodeGlobal accepted an empty mode")
	}
}

// TestDecodePartialWithoutAModeKeepsTheProjectChecks: the fixture this
// feature is judged on -a project file with checks and no mode or models-
// reads as a layer, and the tools it declares survive.
func TestDecodePartialWithoutAModeKeepsTheProjectChecks(t *testing.T) {
	data := []byte("[[check]]\nname = \"lint\"\ncommand = \"lint ./...\"\nseverity = \"WARNING\"\nremedy = \"fix it\"\n")
	got, err := reviewtoml.DecodePartial(data)
	if err != nil {
		t.Fatalf("DecodePartial = %v", err)
	}
	if got.ModeSet {
		t.Errorf("ModeSet = true, want the project silent on the switch")
	}
	if len(got.Checks) != 1 || got.Checks[0].Name != "lint" {
		t.Errorf("checks = %+v, want the project's lint", got.Checks)
	}
}

// TestDecodeCloneOverrideReadsOffAndInherit: the clone store file the writer
// (a later step) will write admits exactly two answers -off, which this clone
// obeys, and inherit, which decides nothing.
func TestDecodeCloneOverrideReadsOffAndInherit(t *testing.T) {
	off, err := reviewtoml.DecodeCloneOverride([]byte("mode = \"off\"\n"))
	if err != nil || !off {
		t.Errorf("off file = %v, %v; want off", off, err)
	}
	inherit, err := reviewtoml.DecodeCloneOverride([]byte("mode = \"inherit\"\n"))
	if err != nil || inherit {
		t.Errorf("inherit file = %v, %v; want inherit", inherit, err)
	}
	empty, err := reviewtoml.DecodeCloneOverride([]byte(""))
	if err != nil || empty {
		t.Errorf("empty file = %v, %v; want inherit", empty, err)
	}
}

// TestDecodeCloneOverrideRefusesOnNamingTheGlobalExit: a clone cannot turn
// review on -that decision lives in the machine's global file, and the
// refusal names that exit instead of silently inheriting.
func TestDecodeCloneOverrideRefusesOnNamingTheGlobalExit(t *testing.T) {
	_, err := reviewtoml.DecodeCloneOverride([]byte("mode = \"on\"\n"))
	if err == nil {
		t.Fatal("DecodeCloneOverride accepted on from a clone override")
	}
	if !strings.Contains(err.Error(), "global") {
		t.Errorf("error = %q, want the global file named as the exit", err)
	}
}
