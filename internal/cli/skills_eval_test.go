package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/skills"
)

func writeTreeSkill(t *testing.T, root, name, main string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(root, "skills", name)
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	for rel, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSkillsEvalReadsTheWorktreeSkill(t *testing.T) {
	dir := t.TempDir()
	writeTreeSkill(t, dir, "drive", "worktree text", map[string]string{
		"references/a.md":  "a",
		"references/b.txt": "ignored",
		"assets/icon.svg":  "<svg/>",
	})

	files, ok, err := worktreeSkill(dir, "drive")
	if err != nil || !ok {
		t.Fatalf("worktreeSkill = ok %v err %v", ok, err)
	}
	got := map[string]string{}
	for _, file := range files {
		got[file.Path] = string(file.Content)
	}
	if got["SKILL.md"] != "worktree text" || got["references/a.md"] != "a" || got["assets/icon.svg"] != "<svg/>" {
		t.Errorf("worktree files = %v", got)
	}
	if _, present := got["references/b.txt"]; present {
		t.Error("worktreeSkill kept a non-markdown reference")
	}

	if _, ok, _ := worktreeSkill(t.TempDir(), "drive"); ok {
		t.Error("worktreeSkill found a skill in a folder with no skills tree")
	}
}

func TestSkillsEvalNamesBothIdentitiesWhenTreeDiffers(t *testing.T) {
	dir := t.TempDir()
	writeTreeSkill(t, dir, "drive", "different worktree text", nil)

	var out, errOut bytes.Buffer
	code := runSkillsEval(dir, []string{"drive"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d (stderr %q)", code, errOut.String())
	}
	text := out.String()
	for _, want := range []string{"measured from the worktree (identity ", "this binary embeds another text (identity "} {
		if !strings.Contains(text, want) {
			t.Errorf("output does not carry %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "measured already") {
		t.Errorf("the eval refused because of the embedded identity:\n%s", text)
	}
}

func TestSkillsEvalDoesNotWarnWhenTreeMatchesTheBinary(t *testing.T) {
	dir := t.TempDir()
	all, err := skills.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, skill := range all {
		if skill.Name != "drive" {
			continue
		}
		files := map[string]string{}
		for _, file := range skill.Files {
			if file.Path != "SKILL.md" {
				files[file.Path] = string(file.Content)
			}
		}
		writeTreeSkill(t, dir, "drive", string(skill.Main()), files)
	}
	var out, errOut bytes.Buffer
	if code := runSkillsEval(dir, []string{"drive"}, &out, &errOut); code != 0 {
		t.Fatalf("code = %d (stderr %q)", code, errOut.String())
	}
	if strings.Contains(out.String(), "this binary embeds another text") {
		t.Errorf("matching tree and binary produced a mismatch note:\n%s", out.String())
	}
}
