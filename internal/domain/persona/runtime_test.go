package persona_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/persona"
)

// TestRuntimeFileNamesEachClientAndItsGateCommand: the user-level instruction
// file of each client carries a marked section that says which client it is,
// where its door or subagents live, and the reviewer command this client uses.
func TestRuntimeFileNamesEachClientAndItsGateCommand(t *testing.T) {
	cases := []struct {
		client   string
		path     string
		label    string
		cli      string
		agents   string
		reviewer string
	}{
		{
			client:   persona.SelectionOpenCode,
			path:     ".config/opencode/AGENTS.md",
			label:    "OpenCode",
			cli:      "opencode run",
			agents:   "~/.config/opencode/agents",
			reviewer: `opencode run --agent odachi-reviewer --model {model} --file {prompt}`,
		},
		{
			client:   persona.SelectionClaude,
			path:     ".claude/CLAUDE.md",
			label:    "Claude Code",
			cli:      "claude -p",
			agents:   "~/.claude/agents",
			reviewer: `claude -p --agent odachi-reviewer --model {model}`,
		},
		{
			client:   persona.SelectionCommandCode,
			path:     ".commandcode/AGENTS.md",
			label:    "Command Code",
			cli:      "commandcode",
			agents:   "~/.commandcode/agents",
			reviewer: "",
		},
		{
			client:   persona.SelectionAntigravity,
			path:     ".gemini/AGENTS.md",
			label:    "Antigravity CLI",
			cli:      "agy --agent odachi",
			agents:   "~/.gemini/config/agents",
			reviewer: `agy --agent odachi-reviewer --model {model}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.client, func(t *testing.T) {
			file, ok := persona.RuntimeFileFor(tc.client)
			if !ok {
				t.Fatalf("RuntimeFileFor(%s) = none", tc.client)
			}
			if file.Path != tc.path {
				t.Errorf("Path = %q, want %q", file.Path, tc.path)
			}
			for _, want := range []string{
				persona.RuntimeBegin,
				persona.RuntimeEnd,
				tc.label,
				tc.cli,
				tc.agents,
				"~/.agents/skills/bootstrap/SKILL.md",
				"`AGENTS.md`",
			} {
				if !strings.Contains(file.Content, want) {
					t.Errorf("%s runtime section does not name %q:\n%s", tc.client, want, file.Content)
				}
			}
			if tc.reviewer != "" {
				if !strings.Contains(file.Content, tc.reviewer) {
					t.Errorf("%s runtime section does not carry the reviewer command %q:\n%s", tc.client, tc.reviewer, file.Content)
				}
				if !strings.Contains(file.Content, "odachi-verify") {
					t.Errorf("%s runtime section does not name the verifier:\n%s", tc.client, file.Content)
				}
			}
		})
	}
}

// TestRuntimeFilesCoverTheFourClients: every client the selection knows has a
// runtime file, in the client table's order, and an unknown name gets none.
func TestRuntimeFilesCoverTheFourClients(t *testing.T) {
	files := persona.RuntimeFiles()
	if len(files) != len(persona.Clients()) {
		t.Fatalf("RuntimeFiles() = %d files, want %d", len(files), len(persona.Clients()))
	}
	for i, client := range persona.Clients() {
		if files[i].Path == "" {
			t.Errorf("RuntimeFiles()[%d] is empty for %s", i, client.Agent)
		}
		if _, ok := persona.RuntimeFileFor(client.Agent); !ok {
			t.Errorf("RuntimeFileFor(%s) = none", client.Agent)
		}
	}
	if _, ok := persona.RuntimeFileFor("inventado"); ok {
		t.Error("RuntimeFileFor(inventado) = ok, want none")
	}
}

// TestCommandCodeRuntimeDoesNotInventAReviewerCommand: Command Code has no
// primary-agent headless selector; its section names the subagents and the
// agent tool instead of shipping a command nobody verified.
func TestCommandCodeRuntimeDoesNotInventAReviewerCommand(t *testing.T) {
	file, ok := persona.RuntimeFileFor(persona.SelectionCommandCode)
	if !ok {
		t.Fatal("RuntimeFileFor(commandcode) = none")
	}
	if strings.Contains(file.Content, "odachi review --exec") {
		t.Errorf("Command Code runtime section invents a headless reviewer command:\n%s", file.Content)
	}
	for _, want := range []string{"agent tool", "odachi-reviewer", "odachi-verify", "no headless reviewer command"} {
		if !strings.Contains(file.Content, want) {
			t.Errorf("Command Code runtime section does not say %q:\n%s", want, file.Content)
		}
	}
}

// TestWithRuntimeBlockAppendsAndReplacesInPlace: the section is appended after
// the human's content, replaced in place when its markers are already there,
// idempotent on a second call, and never touches a byte outside its markers.
func TestWithRuntimeBlockAppendsAndReplacesInPlace(t *testing.T) {
	block, ok := persona.RuntimeFileFor(persona.SelectionOpenCode)
	if !ok {
		t.Fatal("RuntimeFileFor(opencode) = none")
	}
	human := "# My global instructions\n\nKeep this line.\n"

	first, changed := persona.WithRuntimeBlock(human, block.Content)
	if !changed {
		t.Fatal("WithRuntimeBlock on a file without the section reported unchanged")
	}
	if !strings.HasPrefix(first, human) {
		t.Errorf("WithRuntimeBlock lost the human's bytes:\n%s", first)
	}
	if !strings.Contains(first, block.Content) {
		t.Errorf("WithRuntimeBlock did not write the section:\n%s", first)
	}
	again, changed := persona.WithRuntimeBlock(first, block.Content)
	if changed || again != first {
		t.Errorf("second WithRuntimeBlock changed the file:\n%s", again)
	}

	updatedByte := strings.Replace(block.Content, "You are running odachi inside OpenCode", "You are running odachi inside OpenCode (updated)", 1)
	updated, changed := persona.WithRuntimeBlock(first, updatedByte)
	if !changed {
		t.Fatal("WithRuntimeBlock did not report the in-place update")
	}
	if !strings.HasPrefix(updated, human) {
		t.Errorf("in-place update lost the human's bytes:\n%s", updated)
	}
	if strings.Contains(updated, "inside OpenCode (`") || !strings.Contains(updated, "(updated)") {
		t.Errorf("in-place update did not replace the old section:\n%s", updated)
	}
	if !strings.HasSuffix(strings.TrimRight(updated, "\n"), persona.RuntimeEnd) {
		t.Errorf("the section is not the last block:\n%s", updated)
	}
}

// TestWithRuntimeBlockCreatesAndPreservesLineEndingsAndRepairsTruncation: an
// empty file gets the section alone; a CRLF file keeps its line endings outside
// the section; an unterminated marker is repaired instead of doubled.
func TestWithRuntimeBlockCreatesAndPreservesLineEndingsAndRepairsTruncation(t *testing.T) {
	block, _ := persona.RuntimeFileFor(persona.SelectionAntigravity)

	empty, changed := persona.WithRuntimeBlock("", block.Content)
	if !changed || empty != block.Content {
		t.Errorf("WithRuntimeBlock(\"\") = %q, %v; want the block alone", empty, changed)
	}

	crlf := "line one\r\nline two"
	out, changed := persona.WithRuntimeBlock(crlf, block.Content)
	if !changed {
		t.Fatal("WithRuntimeBlock on CRLF content reported unchanged")
	}
	if !strings.HasPrefix(out, "line one\r\nline two\n") {
		t.Errorf("WithRuntimeBlock damaged the CRLF prefix: %q", out)
	}

	truncated := "human\n\n" + persona.RuntimeBegin + "\nold section without an end\n"
	repaired, changed := persona.WithRuntimeBlock(truncated, block.Content)
	if !changed {
		t.Fatal("WithRuntimeBlock did not repair a truncated section")
	}
	if strings.Count(repaired, persona.RuntimeBegin) != 1 || strings.Count(repaired, persona.RuntimeEnd) != 1 {
		t.Errorf("truncated repair left duplicate or missing markers:\n%s", repaired)
	}
	if !strings.Contains(repaired, block.Content) {
		t.Errorf("truncated repair did not write the new section:\n%s", repaired)
	}
}
