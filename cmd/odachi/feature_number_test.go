package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// paddedNumberProject builds a project whose task documents are the pair the
// padded number confuses, plus the one that only exists if a leading zero is
// accepted: 0374 is what a human copies from the file name, 0252 is what an int
// flag makes of it read as octal, and 0008 is written 8 (0375).
func paddedNumberProject(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	initRepo(t, dir)
	seedProject(t, dir)
	for _, doc := range []struct{ number, title string }{
		{"0008", "ocho"},
		{"0252", "otro"},
		{"0374", "el-turno"},
	} {
		writeFile(t, dir, "odd/tasks/"+doc.number+"-"+doc.title+".md", taskdoc.TaskDoc{
			Title:        doc.title,
			Requirements: []taskdoc.Requirement{{ID: "R1", Text: "el turno se reserva una sola vez"}},
			DoneWhen:     []string{"nobody books the same shift twice"},
			History:      []string{`L1 · "el turno se reserva una sola vez"`},
		}.Render())
	}
	return dir
}

// TestThePaddedFeatureNumberSelectsItsDocument: the number a human copies from a
// task document is four digits, and every verb that takes --feature has to read
// it as that number. An int flag reads 0374 as octal 252, which silently selects
// another document -the failure 0374 ended for verify and this feature ends for
// the other four- and refuses 08 outright (0375).
func TestThePaddedFeatureNumberSelectsItsDocument(t *testing.T) {
	t.Parallel()

	t.Run("plan writes the step to the named feature", func(t *testing.T) {
		t.Parallel()
		dir := paddedNumberProject(t)

		code, _, errOut := runDir(t, dir, []string{"plan", "an extra step", "--feature", "0374", "--req", "R1"}, "")
		if code != 0 {
			t.Fatalf("plan --feature 0374 = %d, want 0 (%s)", code, normalize(errOut))
		}
		if !strings.Contains(featureText(t, dir, "0374-el-turno.md"), "an extra step") {
			t.Errorf("the step did not land in 0374")
		}
		if strings.Contains(featureText(t, dir, "0252-otro.md"), "an extra step") {
			t.Errorf("the step landed in 0252: the padded number was read as octal")
		}
	})

	t.Run("ask writes the question to the named feature", func(t *testing.T) {
		t.Parallel()
		dir := paddedNumberProject(t)

		code, _, errOut := runDir(t, dir, []string{"ask", "who cancels the shift?", "--feature", "0374"}, "")
		if code != 0 {
			t.Fatalf("ask --feature 0374 = %d, want 0 (%s)", code, normalize(errOut))
		}
		if !strings.Contains(featureText(t, dir, "0374-el-turno.md"), "who cancels the shift?") {
			t.Errorf("the question did not land in 0374")
		}
		if strings.Contains(featureText(t, dir, "0252-otro.md"), "who cancels the shift?") {
			t.Errorf("the question landed in 0252: the padded number was read as octal")
		}
	})

	t.Run("progress reports the named feature", func(t *testing.T) {
		t.Parallel()
		dir := paddedNumberProject(t)

		code, out, errOut := runDir(t, dir, []string{"progress", "--feature", "0374"}, "")
		if code != 0 {
			t.Fatalf("progress --feature 0374 = %d, want 0 (%s)", code, normalize(errOut))
		}
		if !strings.Contains(out, "0374-el-turno") {
			t.Errorf("the report does not name 0374:\n%s", out)
		}
		if strings.Contains(out, "0252-otro") {
			t.Errorf("the report names 0252: the padded number was read as octal:\n%s", out)
		}
	})

	t.Run("check writes the proof of the named feature", func(t *testing.T) {
		t.Parallel()
		dir := paddedNumberProject(t)

		code, out, errOut := runDir(t, dir, []string{"check", "--feature", "0374", "--run", "exit 0"}, "")
		if code != 0 {
			t.Fatalf("check --feature 0374 --run = %d, want 0 (%s%s)", code, normalize(out), normalize(errOut))
		}
		if _, err := os.Stat(filepath.Join(dir, "proof", "0374-el-turno.txt")); err != nil {
			t.Errorf("the proof is not named after 0374: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "proof", "0252-otro.txt")); err == nil {
			t.Errorf("the proof is named after 0252: the padded number was read as octal")
		}
	})

	t.Run("a number without its padding is accepted", func(t *testing.T) {
		t.Parallel()
		dir := paddedNumberProject(t)

		code, out, errOut := runDir(t, dir, []string{"progress", "--feature", "08"}, "")
		if code != 0 {
			t.Fatalf("progress --feature 08 = %d, want 0 (%s)", code, normalize(errOut))
		}
		if !strings.Contains(out, "0008-ocho") {
			t.Errorf("the report does not name 0008:\n%s", out)
		}
	})
}

// TestFeatureNumberReadsText: the parser reads the number a human copies, padded
// or not, and refuses what is not a number by naming it (0375).
func TestFeatureNumberReadsText(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   string
		want int
	}{
		{"", 0},
		{"0374", 374},
		{"374", 374},
		{"08", 8},
		{" 0374 ", 374},
	} {
		got, err := featureNumber(tc.in)
		if err != nil {
			t.Errorf("featureNumber(%q): %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("featureNumber(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}

	if _, err := featureNumber("three"); err == nil || !strings.Contains(err.Error(), "three") {
		t.Errorf("a value that is not a number is not refused by name: %v", err)
	}
	if _, err := featureNumber("-1"); err == nil {
		t.Errorf("a negative number is accepted")
	}
}
