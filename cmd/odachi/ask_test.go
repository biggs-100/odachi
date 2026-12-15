package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// startedProject runs `odachi start` once and returns the directory plus the
// task document path it wrote.
func startedProject(t *testing.T) (dir, taskPath string) {
	t.Helper()
	dir = t.TempDir()
	if code, _, stderr := runDir(t, dir, allFlags(), ""); code != 0 {
		t.Fatalf("start: exit %d, stderr=%s", code, stderr)
	}
	taskPath = onlyTask(t, tree(t, dir))
	return dir, taskPath
}

// historyOf reads the task document and returns its history lines.
func historyOf(t *testing.T, dir, taskPath string) []string {
	t.Helper()
	files := tree(t, dir)
	content, ok := files[taskPath]
	if !ok {
		t.Fatalf("%s disappeared; files: %v", taskPath, files)
	}
	return taskdoc.Parse(content).History
}

// TestAskRecordsTheThreeShapesEndToEnd is the CLI contract for T6: the agent's
// question, the human's answer and the agent's own decision all live in the
// same append-only log, in that order.
func TestAskRecordsTheThreeShapesEndToEnd(t *testing.T) {
	t.Parallel()
	dir, taskPath := startedProject(t)

	steps := []struct {
		args []string
		want string
	}{
		{[]string{"ask", "¿Los turnos se pueden cancelar?"}, `L2 · PREGUNTA P1 · "¿Los turnos se pueden cancelar?"`},
		{[]string{"ask", "--answer", "No en la primera versión"}, `L3 · VOS P1 · "No en la primera versión"`},
		{[]string{"ask", "--craft", "Guardé los turnos en SQLite", "--because", "dos personas no pueden escribir el mismo archivo"}, `L4 · OFICIO · "Guardé los turnos en SQLite" (porque dos personas no pueden escribir el mismo archivo)`},
	}

	for _, step := range steps {
		code, stdout, stderr := runDir(t, dir, step.args, "")
		if code != 0 {
			t.Fatalf("%v: exit %d, stderr=%s", step.args, code, stderr)
		}
		if !strings.Contains(stdout, taskPath) {
			t.Errorf("%v: stdout %q does not name the task document", step.args, stdout)
		}

		history := historyOf(t, dir, taskPath)
		if got := history[len(history)-1]; got != step.want {
			t.Fatalf("%v: appended line = %q, want %q", step.args, got, step.want)
		}
	}

	if history := historyOf(t, dir, taskPath); len(history) != 4 {
		t.Errorf("history has %d lines, want 4: %v", len(history), history)
	}
}

// TestAskBlocksWithoutATaskDocument: a project with no feature cannot record
// anything, and the message names `odachi start`.
func TestAskBlocksWithoutATaskDocument(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	code, stdout, stderr := runDir(t, dir, []string{"ask", "¿Y esto?"}, "")

	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stdout=%s stderr=%s)", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "odachi start") {
		t.Errorf("stderr %q does not name odachi start", stderr)
	}
	if files := tree(t, dir); len(files) != 0 {
		t.Errorf("a blocked ask wrote files: %v", files)
	}
}

// TestAskCraftWithoutBecauseIsBlocked keeps the tutor rule at the CLI: every
// blocked message names the flag that unblocks it.
func TestAskCraftWithoutBecauseIsBlocked(t *testing.T) {
	t.Parallel()
	dir, _ := startedProject(t)

	code, _, stderr := runDir(t, dir, []string{"ask", "--craft", "usé SQLite"}, "")

	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%s)", code, stderr)
	}
	if !strings.Contains(stderr, "--because") {
		t.Errorf("stderr %q does not name --because", stderr)
	}
}

// TestAskJSONReportsTheTaskDocument keeps the machine output shape.
func TestAskJSONReportsTheTaskDocument(t *testing.T) {
	t.Parallel()
	dir, taskPath := startedProject(t)

	code, stdout, stderr := runDir(t, dir, []string{"ask", "¿Y esto?", "--json"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, stderr=%s", code, stderr)
	}

	var payload struct {
		Code    int      `json:"code"`
		Message string   `json:"message"`
		Task    string   `json:"task"`
		Files   []string `json:"files"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if payload.Code != 0 {
		t.Errorf("code = %d, want 0", payload.Code)
	}
	if payload.Task != taskPath {
		t.Errorf("task = %q, want %q", payload.Task, taskPath)
	}
	if len(payload.Files) != 1 || payload.Files[0] != taskPath {
		t.Errorf("files = %v, want [%s]", payload.Files, taskPath)
	}
}

// TestAskChangeReopensTheStepThatCitedTheRequirementEndToEnd is the CLI contract
// for the fourth shape: the words land verbatim, the step that claimed the
// requirement reopens, and the requirement itself is not rewritten.
func TestAskChangeReopensTheStepThatCitedTheRequirementEndToEnd(t *testing.T) {
	t.Parallel()
	dir, taskPath := startedProject(t)

	if code, _, stderr := runDir(t, dir, []string{"plan", "reservar un turno", "--req", "R1"}, ""); code != 0 {
		t.Fatalf("plan: exit %d, stderr=%s", code, stderr)
	}
	if code, _, stderr := runDir(t, dir, []string{"plan", "--done", "T1"}, ""); code != 0 {
		t.Fatalf("plan --done: exit %d, stderr=%s", code, stderr)
	}

	code, stdout, stderr := runDir(t, dir, []string{"ask", "--change", "el turno dura 45 minutos", "--req", "R1"}, "")
	if code != 0 {
		t.Fatalf("ask --change: exit %d, stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, "reopened T1") {
		t.Errorf("stdout %q does not name the reopened step", stdout)
	}

	doc := taskdoc.Parse(tree(t, dir)[taskPath])
	if last := doc.History[len(doc.History)-1]; last != `L2 · CAMBIO R1 · "el turno dura 45 minutos"` {
		t.Errorf("history last line = %q, want the change with the words as given", last)
	}
	if doc.Steps[0].Done {
		t.Errorf("T1 = %+v, want it reopened", doc.Steps[0])
	}
	if doc.Requirements[0].Text != "Quiero reservar turnos desde el teléfono" {
		t.Errorf("R1 = %q, want the vision untouched", doc.Requirements[0].Text)
	}
}

// specBriefFor writes a numbered brief block with three specs over the
// started project's own feature, so --spec has a block to resolve against.
func specBriefFor(t *testing.T, dir, taskPath string) {
	t.Helper()
	doc := planDoc(t, dir, taskPath)
	number := filepath.Base(taskPath)[:4]
	brief := "# otra-cosa\n\n## " + number + " · " + doc.Title + "\n\n## What must exist\n" +
		"- primera cosa que debe existir\n" +
		"- segunda cosa que debe existir\n" +
		"- tercera cosa que debe existir\n\n" +
		"## Done when\n- algo observable\n"
	if err := os.WriteFile(filepath.Join(dir, "brief.md"), []byte(brief), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestAskChangeBySpecReopensOnlyItsStepsEndToEnd: with S1 and S2 steps
// both done, a change to S2 reopens only the S2 step and records CAMBIO S2.
func TestAskChangeBySpecReopensOnlyItsStepsEndToEnd(t *testing.T) {
	t.Parallel()
	dir, taskPath := startedProject(t)
	specBriefFor(t, dir, taskPath)

	steps := [][]string{
		{"plan", "reservar un turno", "--req", "R1", "--spec", "S1"},
		{"plan", "--done", "T1"},
		{"plan", "ver la agenda", "--req", "R1", "--spec", "S2"},
		{"plan", "--done", "T2"},
	}
	for _, args := range steps {
		if code, _, stderr := runDir(t, dir, args, ""); code != 0 {
			t.Fatalf("%v: exit %d, stderr=%s", args, code, stderr)
		}
	}

	code, stdout, stderr := runDir(t, dir, []string{"ask", "--change", "la agenda se ve por semana", "--spec", "S2"}, "")
	if code != 0 {
		t.Fatalf("ask --change --spec: exit %d, stderr=%s stdout=%s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "reopened T2") {
		t.Errorf("stdout %q does not name the reopened step", stdout)
	}

	doc := taskdoc.Parse(tree(t, dir)[taskPath])
	if last := doc.History[len(doc.History)-1]; last != `L2 · CAMBIO S2 · "la agenda se ve por semana"` {
		t.Errorf("history last line = %q, want the change naming S2", last)
	}
	if !doc.Steps[0].Done {
		t.Errorf("T1 = %+v, want it still done: it cites S1", doc.Steps[0])
	}
	if doc.Steps[1].Done {
		t.Errorf("T2 = %+v, want it reopened: it cites S2", doc.Steps[1])
	}
}

// TestAskChangeByInvalidSpecAtTheCLINamesTheValidOnes: S9 against a block
// of three is refused at the CLI naming S1..S3, and history does not grow.
func TestAskChangeByInvalidSpecAtTheCLINamesTheValidOnes(t *testing.T) {
	t.Parallel()
	dir, taskPath := startedProject(t)
	specBriefFor(t, dir, taskPath)
	before := len(historyOf(t, dir, taskPath))

	code, _, stderr := runDir(t, dir, []string{"ask", "--change", "palabras", "--spec", "S9"}, "")
	if code != 1 {
		t.Fatalf("ask --change --spec S9: exit %d, want 1 (stderr=%s)", code, stderr)
	}
	for _, want := range []string{"S9", "S1..S3"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not name %s", stderr, want)
		}
	}
	if got := len(historyOf(t, dir, taskPath)); got != before {
		t.Errorf("history grew to %d lines, want %d: a refused change records nothing", got, before)
	}
}

// TestAskOptionFlagDeclaresOptionsAndRefusalNamesThem is the CLI contract for
// 0345: a repeatable --option writes the bracketed suffix, and an answer
// outside that set is blocked with every option in the message.
func TestAskOptionFlagDeclaresOptionsAndRefusalNamesThem(t *testing.T) {
	t.Parallel()
	dir, taskPath := startedProject(t)

	code, stdout, stderr := runDir(t, dir, []string{"ask", "¿Sí o no?", "--option", "sí", "--option", "no"}, "")
	if code != 0 {
		t.Fatalf("ask --option: exit %d, stdout=%s stderr=%s", code, stdout, stderr)
	}
	want := `L2 · PREGUNTA P1 · "¿Sí o no?" · ["sí" | "no"]`
	if got := historyOf(t, dir, taskPath)[1]; got != want {
		t.Fatalf("appended line = %q, want %q", got, want)
	}

	code, _, stderr = runDir(t, dir, []string{"ask", "--answer", "quizá"}, "")
	if code != 1 {
		t.Fatalf("an outside answer: exit %d, want 1 (stderr=%s)", code, stderr)
	}
	for _, option := range []string{"sí", "no"} {
		if !strings.Contains(stderr, option) {
			t.Errorf("stderr %q does not name option %q", stderr, option)
		}
	}
	if got := len(historyOf(t, dir, taskPath)); got != 2 {
		t.Errorf("a refused answer grew history to %d lines, want 2", got)
	}
}
