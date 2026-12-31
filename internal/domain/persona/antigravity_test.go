package persona_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/persona"
)

// TestAntigravityFileIsAPrimaryAgent: Antigravity selects a primary agent with
// /agents or agy --agent, and mainAgent: true is what makes those agents
// selectable; the odachi door is not offered as a subagent.
func TestAntigravityFileIsAPrimaryAgent(t *testing.T) {
	for _, file := range persona.Files("bloque\n") {
		if file.Path != ".agents/agents/odachi.md" {
			continue
		}
		for _, want := range []string{"name: odachi", "mainAgent: true", "subagent: false", "description:", "odachi:"} {
			if !strings.Contains(file.Content, want) {
				t.Errorf("%s does not carry %q:\n%s", file.Path, want, file.Content)
			}
		}
		return
	}
	t.Fatalf("Files() did not write the Antigravity agent")
}

// TestAntigravityAgentsLiveInItsFolders: the workspace agents live under
// .agents/agents and the personal ones under ~/.gemini/config/agents, where
// Antigravity App and CLI discover them.
func TestAntigravityAgentsLiveInItsFolders(t *testing.T) {
	primary, ok := persona.FilesFor("antigravity", "block")
	if !ok || primary.Path != ".agents/agents/odachi.md" {
		t.Fatalf("FilesFor(antigravity) = %q, %v; want .agents/agents/odachi.md", primary.Path, ok)
	}
	door, ok := persona.GlobalFilesFor("antigravity")
	if !ok || door.Path != ".gemini/config/agents/odachi.md" {
		t.Fatalf("GlobalFilesFor(antigravity) = %q, %v; want .gemini/config/agents/odachi.md", door.Path, ok)
	}
	if !strings.Contains(door.Content, "mainAgent: true") || !strings.Contains(door.Content, "subagent: false") {
		t.Errorf("the global door does not declare Antigravity's primary selector:\n%s", door.Content)
	}
	project := persona.SubagentFilesFor("antigravity")
	if len(project) != len(persona.SubagentNames()) {
		t.Fatalf("SubagentFilesFor(antigravity) = %d files, want %d", len(project), len(persona.SubagentNames()))
	}
	for _, file := range project {
		if !strings.HasPrefix(file.Path, ".agents/agents/") {
			t.Errorf("Path = %q, want the Antigravity project agents folder", file.Path)
		}
	}
	home := persona.GlobalSubagentFilesFor("antigravity")
	if len(home) != len(persona.SubagentNames()) {
		t.Fatalf("GlobalSubagentFilesFor(antigravity) = %d files, want %d", len(home), len(persona.SubagentNames()))
	}
	for _, file := range home {
		if !strings.HasPrefix(file.Path, ".gemini/config/agents/") {
			t.Errorf("Path = %q, want the Antigravity personal agents folder", file.Path)
		}
	}
}
