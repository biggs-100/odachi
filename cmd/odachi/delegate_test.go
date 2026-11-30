package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rundomain "github.com/biggs-100/odachi/internal/domain/run"
)

// delegatedProject writes a task doc with one delegated step that owes `tests`,
// and installs that skill in the project, so the delegation resolves it.
func delegatedProject(t *testing.T) (dir, taskPath, skillPath string) {
	t.Helper()
	dir = t.TempDir()

	craft := filepath.Join(dir, ".agents", "skills", "tests")
	if err := os.MkdirAll(craft, 0o755); err != nil {
		t.Fatalf("mkdir craft: %v", err)
	}
	skillPath = filepath.Join(craft, "SKILL.md")
	if err := os.WriteFile(skillPath, []byte("---\nname: tests\ndescription: x\n---\n"), 0o644); err != nil {
		t.Fatalf("write skill: %v", err)
	}

	tasks := filepath.Join(dir, "odd", "tasks")
	if err := os.MkdirAll(tasks, 0o755); err != nil {
		t.Fatalf("mkdir tasks: %v", err)
	}
	taskPath = filepath.Join(tasks, "0001-x.md")
	doc := `# demo

## Requirements (verbatim, from the user)
R1 · "implementalo"

## Steps
- [ ] T1 · implementar el parser   R1 · route:delegated/odachi-worker · skills:tests
- [ ] T2 · escribir la nota   R1 · route:inline
`
	if err := os.WriteFile(taskPath, []byte(doc), 0o644); err != nil {
		t.Fatalf("write task doc: %v", err)
	}
	return dir, filepath.Join("odd", "tasks", "0001-x.md"), skillPath
}

// TestDelegateComposesThePromptForADelegatedStep: one command prints the whole
// hand-off, and the mission it records is part of it: role, reason, trigger,
// task, requirement, surfaces, commands, exact skill paths and return bound.
func TestDelegateComposesThePromptForADelegatedStep(t *testing.T) {
	t.Parallel()
	dir, taskPath, skillPath := delegatedProject(t)

	code, stdout, stderr := runDir(t, dir, []string{
		"delegate", taskPath,
		"--step", "T1",
		"--reason", "independent-parallelism",
		"--trigger", "two disjoint surfaces exceed one writer",
		"--return-bound", "2000",
		"--surface", "config/config.go",
		"--command", "go test ./...",
	}, "")
	if code != 0 {
		t.Fatalf("delegate: exit %d, stderr=%s", code, stderr)
	}

	for _, want := range []string{
		"# T1 · implementar el parser",
		"Task doc: " + filepath.Join(dir, taskPath),
		"Role: worker",
		"Reason: independent-parallelism",
		"Trigger: two disjoint surfaces exceed one writer",
		"Return bound: 2000",
		"Requirement R1 (verbatim):",
		"> implementalo",
		"- config/config.go",
		"- go test ./...",
		"## Skills to load before work",
		"- " + skillPath,
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the prompt does not carry %q:\n%s", want, stdout)
		}
	}
}

// TestDelegateRefusesAnIncompleteMission: the three flags name the mission the
// worker receives, so a hand-off without them is refused before any prompt is
// printed. The parent reads the missing flag on stderr, never a partial hand-off.
func TestDelegateRefusesAnIncompleteMission(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		drop string
		flag string
	}{
		{name: "missing reason", drop: "--reason", flag: "--reason"},
		{name: "missing trigger", drop: "--trigger", flag: "--trigger"},
		{name: "missing return bound", drop: "--return-bound", flag: "--return-bound"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir, taskPath, _ := delegatedProject(t)
			args := []string{
				"delegate", taskPath,
				"--step", "T1",
				"--reason", "independent-parallelism",
				"--trigger", "two disjoint surfaces exceed one writer",
				"--return-bound", "2000",
				"--surface", "config/config.go",
				"--command", "go test ./...",
			}
			args = without(args, tc.drop)

			code, stdout, stderr := runDir(t, dir, args, "")
			if code != 1 {
				t.Fatalf("delegate: exit %d, want 1", code)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing on a refusal", stdout)
			}
			if !strings.Contains(stderr, tc.flag) {
				t.Errorf("stderr %q does not name %s", stderr, tc.flag)
			}
		})
	}
}

// without drops one flag and its value from an argv.
func without(args []string, flag string) []string {
	for i, arg := range args {
		if arg == flag && i+1 < len(args) {
			return append(append([]string{}, args[:i]...), args[i+2:]...)
		}
	}
	return args
}

// TestDelegateReasonHelpNamesOnlyTheWriterReasons: the flag text and the refusal a
// missing --reason prints say the same two reasons. This verb prepares a writer,
// so a help that advertises the explorer or the per-action reason sends a parent
// to a value the verb refuses.
func TestDelegateReasonHelpNamesOnlyTheWriterReasons(t *testing.T) {
	t.Parallel()
	dir, taskPath, _ := delegatedProject(t)

	code, stdout, stderr := runDir(t, dir, []string{"delegate", taskPath, "--step", "T1"}, "")
	if code != 1 {
		t.Fatalf("delegate: exit %d, want 1", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing on a refusal", stdout)
	}

	for _, message := range []struct {
		name string
		text string
	}{
		{name: "the flag help", text: delegateReasonHelp},
		{name: "the refusal", text: stderr},
	} {
		for _, want := range []string{
			string(rundomain.ReasonIndependentParallelism),
			string(rundomain.ReasonContextBackstop),
		} {
			if !strings.Contains(message.text, want) {
				t.Errorf("%s %q does not name %q", message.name, message.text, want)
			}
		}
		for _, unwanted := range []string{
			string(rundomain.ReasonMappingExploration),
			string(rundomain.ReasonPerActionVerification),
		} {
			if strings.Contains(message.text, unwanted) {
				t.Errorf("%s %q advertises %q, which this verb never accepts", message.name, message.text, unwanted)
			}
		}
	}
}

// TestDelegateHelpPrintsTheFlagSemantics: a refusal sends a parent to
// `odachi delegate -h`, and the FlagSet's own strings are discarded, so the verb's
// printed help is the only reachable place the flag values live. It must carry the
// delegate flags section, with the reason values and the repeatability (0366).
func TestDelegateHelpPrintsTheFlagSemantics(t *testing.T) {
	t.Parallel()
	dir, _, _ := delegatedProject(t)

	code, stdout, stderr := runDir(t, dir, []string{"delegate", "-h"}, "")
	if code != 0 {
		t.Fatalf("delegate -h: exit %d, stderr=%s", code, stderr)
	}

	section := helpSection(t, stdout, "delegate flags:")
	for _, want := range delegateFlagText {
		if !strings.Contains(section, want) {
			t.Errorf("`delegate -h` does not name %q:\n%s", want, section)
		}
	}
	for _, name := range []string{"--surface", "--command"} {
		if line := flagLine(t, section, name); !strings.Contains(line, "repeatable") {
			t.Errorf("the %s line of `delegate -h` does not say it repeats:\n%s", name, line)
		}
	}
}

// TestDelegateRefusesAnInlineStep: a step the parent runs has no hand-off.
func TestDelegateRefusesAnInlineStep(t *testing.T) {
	t.Parallel()
	dir, taskPath, _ := delegatedProject(t)

	code, _, stderr := runDir(t, dir, []string{"delegate", taskPath, "--step", "T2"}, "")
	if code == 0 {
		t.Fatal("an inline step got a prompt")
	}
	if !strings.Contains(stderr, "inline") {
		t.Errorf("stderr %q does not name the route", stderr)
	}
}
