package skilleval_test

import (
	"testing"

	"github.com/biggs-100/odachi/internal/domain/skilleval"
)

// TestAReadOfTheSkillFileIsALoad: the client can reach a skill two ways, and the
// second one is the agent opening the file the client points at. A table that counts
// only the skill tool says "did not load" about a run that read the text (0404).
func TestAReadOfTheSkillFileIsALoad(t *testing.T) {
	t.Parallel()

	for _, path := range []string{
		`.agents/skills/drive/SKILL.md`,
		`C:\work\.agents\skills\drive\SKILL.md`,
		`/home/ana/.agents/skills/drive/SKILL.md`,
	} {
		read, ok := skilleval.SkillRead(skilleval.Event{Tool: "read", Path: path}, "drive")
		if !ok {
			t.Errorf("the read of %s did not count as a load", path)
			continue
		}
		if read != path {
			t.Errorf("the load names %q, want the path it read %q", read, path)
		}
	}
}

// TestAnotherSkillsFileIsNotThisLoad: two skills in one folder, and the exam of one
// is not answered by the other's text.
func TestAnotherSkillsFileIsNotThisLoad(t *testing.T) {
	t.Parallel()

	if _, ok := skilleval.SkillRead(skilleval.Event{Tool: "read", Path: `.agents/skills/tests/SKILL.md`}, "drive"); ok {
		t.Error("another skill's file counted as this one")
	}
	if _, ok := skilleval.SkillRead(skilleval.Event{Tool: "read", Path: `.agents/skills/drive/references/gate.md`}, "drive"); ok {
		t.Error("a reference of the skill counted as the skill's own text")
	}
	if _, ok := skilleval.SkillRead(skilleval.Event{Tool: "read", Path: `skills/drive/SKILL.md`}, "drive"); ok {
		t.Error("a file outside .agents/skills counted as the client's copy")
	}
}

// TestAWriteOfTheSkillFileIsNotALoad: the arm that has the skill writes it there
// before the client starts; a write is the setup, not the run reading it.
func TestAWriteOfTheSkillFileIsNotALoad(t *testing.T) {
	t.Parallel()

	if _, ok := skilleval.SkillRead(skilleval.Event{Tool: "write", Path: `.agents/skills/drive/SKILL.md`}, "drive"); ok {
		t.Error("a write of the skill's file counted as a load")
	}
}

// TestAShellLineThatReadsTheSkillIsALoad: a run can open the text from a command
// line, and the stream names the line (0439).
func TestAShellLineThatReadsTheSkillIsALoad(t *testing.T) {
	t.Parallel()

	for _, command := range []string{
		`Get-Content .agents/skills/drive/SKILL.md`,
		`cat ~/.agents/skills/drive/SKILL.md`,
		`gc C:\work\.agents\skills\drive\SKILL.md`,
	} {
		read, ok := skilleval.SkillRead(skilleval.Event{Tool: "bash", Command: command}, "drive")
		if !ok {
			t.Errorf("the shell line %q did not count as a load", command)
			continue
		}
		if read != command {
			t.Errorf("the load names %q, want the line it ran %q", read, command)
		}
	}
}

// TestAMentionOfTheSkillIsNotALoad: the line must read the file, not name it.
func TestAMentionOfTheSkillIsNotALoad(t *testing.T) {
	t.Parallel()

	for _, command := range []string{
		`git commit -m "read .agents/skills/drive/SKILL.md first"`,
		`echo .agents/skills/drive/SKILL.md`,
	} {
		if _, ok := skilleval.SkillRead(skilleval.Event{Tool: "bash", Command: command}, "drive"); ok {
			t.Errorf("the line %q counted as a load", command)
		}
	}
}
