package ask_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/ask"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// specBriefPath is where the fake project keeps its brief.
var specBriefPath = filepath.Join("raiz", "brief.md")

// specBrief is a brief whose 0001 block carries three specs.
const specBrief = `# reservar-turnos

## 0001 · reservar-turnos

## What must exist
- reservar turnos desde el telefono
- ver la agenda completa cada manana
- cancelar un turno sin llamar

## Done when
- Reservo un turno y aparece en la agenda (R1)
`

// specDoc is one feature whose steps cite different specs: T1 cites S1,
// T2 cites S2 and S3, T3 cites none, T4 cites S2 and is still open, T5
// cites S3. All but T4 are done with their mark.
func specDoc() taskdoc.TaskDoc {
	return taskdoc.TaskDoc{
		Title:        "reservar-turnos",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"Reservo un turno y aparece en la agenda (R1)"},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "uno", Requirement: "R1", Specs: []string{"S1"}, Done: true, Commit: "tree:aaa"},
			{ID: "T2", Text: "dos", Requirement: "R1", Specs: []string{"S2", "S3"}, Done: true, Commit: "tree:bbb"},
			{ID: "T3", Text: "tres", Requirement: "R1", Done: true, Commit: "tree:ccc"},
			{ID: "T4", Text: "cuatro", Requirement: "R1", Specs: []string{"S2"}},
			{ID: "T5", Text: "cinco", Requirement: "R1", Specs: []string{"S3"}, Done: true, Commit: "tree:ddd"},
		},
		History: []string{`L1 · "reservar turnos"`},
	}
}

func specProject() *fakeFiles {
	return newFakeFiles(map[string]string{taskPath: specDoc().Render(), specBriefPath: specBrief})
}

// TestAChangeBySpecReopensOnlyTheStepsThatCiteIt: the words land naming
// the spec, only the done steps citing S2 reopen, and every other step
// keeps its done state and its recorded tree.
func TestAChangeBySpecReopensOnlyTheStepsThatCiteIt(t *testing.T) {
	files := specProject()

	res := ask.Run(ask.Options{Dir: "raiz", Change: "la agenda se ve por semana", Spec: "s2"}, files)

	if res.Code != ask.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, ask.CodeOK, res.Message)
	}
	grown := taskdoc.Parse(files.content(t, taskPath))
	if last := grown.History[len(grown.History)-1]; last != `L2 · CAMBIO S2 · "la agenda se ve por semana"` {
		t.Errorf("history last line = %q, want the change naming S2", last)
	}
	steps := grown.Steps
	if steps[1].Done || steps[1].Commit != "" {
		t.Errorf("T2 = %+v, want it open and with no mark: it cites S2", steps[1])
	}
	for i, mark := range map[int]string{0: "tree:aaa", 2: "tree:ccc", 4: "tree:ddd"} {
		if !steps[i].Done || steps[i].Commit != mark {
			t.Errorf("%s = %+v, want it done with %s untouched", steps[i].ID, steps[i], mark)
		}
	}
	if steps[3].Done {
		t.Errorf("T4 = %+v, want it still open, as it was", steps[3])
	}
	if !strings.Contains(res.Message, "reopened T2") {
		t.Errorf("message %q does not say which step reopened", res.Message)
	}
	if strings.Contains(res.Message, "reopened T1") || strings.Contains(res.Message, "reopened T3") || strings.Contains(res.Message, "reopened T5") {
		t.Errorf("message %q names a step the change did not reopen", res.Message)
	}
}

// TestAChangeByOutOfRangeSpecNamesTheValidOnes: S9 does not exist in a
// block of three, and the refusal says which ones do, writing nothing.
func TestAChangeByOutOfRangeSpecNamesTheValidOnes(t *testing.T) {
	files := specProject()

	message := assertBlocked(t, ask.Run(ask.Options{Dir: "raiz", Change: "palabras", Spec: "S9"}, files))

	for _, want := range []string{"S9", "S1..S3"} {
		if !strings.Contains(message, want) {
			t.Errorf("message %q does not name %s", message, want)
		}
	}
	if len(files.wrote) != 0 {
		t.Errorf("a refused spec wrote %v", files.wrote)
	}
}

// TestAChangeByMalformedSpecNamesTheValidOnes: a citation that is not S<n>
// is refused naming the same range, so the human sees what to write.
func TestAChangeByMalformedSpecNamesTheValidOnes(t *testing.T) {
	files := specProject()

	message := assertBlocked(t, ask.Run(ask.Options{Dir: "raiz", Change: "palabras", Spec: "spec2"}, files))

	if !strings.Contains(message, "S1..S3") {
		t.Errorf("message %q does not name the valid specs", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a malformed spec wrote %v", files.wrote)
	}
}

// TestAChangeBySpecWithoutABlockIsRefused: a citation against a feature
// whose block the brief does not carry names the missing brief instead of
// inventing a range.
func TestAChangeBySpecWithoutABlockIsRefused(t *testing.T) {
	files := newFakeFiles(map[string]string{taskPath: specDoc().Render()})

	message := assertBlocked(t, ask.Run(ask.Options{Dir: "raiz", Change: "palabras", Spec: "S1"}, files))

	if !strings.Contains(message, "brief.md") {
		t.Errorf("message %q does not name brief.md", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("an uncitable spec wrote %v", files.wrote)
	}
}

// TestAChangeWithReqAndSpecIsRefused: one change names one link. --req and
// --spec together would reopen by two rules at once, so the run refuses
// and names both forms instead of silently picking one.
func TestAChangeWithReqAndSpecIsRefused(t *testing.T) {
	files := specProject()

	message := assertBlocked(t, ask.Run(ask.Options{Dir: "raiz", Change: "palabras", Requirement: "R1", Spec: "S2"}, files))

	if !strings.Contains(message, "--req") || !strings.Contains(message, "--spec") {
		t.Errorf("message %q does not name --req and --spec", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a refused combination wrote %v", files.wrote)
	}
}

// TestASpecOnlyGoesWithAChange: next to a question the spec would be
// silently ignored, so it is refused by name.
func TestASpecOnlyGoesWithAChange(t *testing.T) {
	files := specProject()

	message := assertBlocked(t, ask.Run(ask.Options{Dir: "raiz", Question: "Se puede?", Spec: "S2"}, files))

	if !strings.Contains(message, "--spec only goes with --change") {
		t.Errorf("message %q does not explain --spec", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a refused spec wrote %v", files.wrote)
	}
}

// lightSpecPath is the one light document of its project.
var lightSpecPath = filepath.Join("raiz", "odd", "tasks", "0007-una-linea.md")

// lightSpecProject is a light feature stamped as start now writes it: the
// single step cites S1, and there is no brief to read.
func lightSpecProject() *fakeFiles {
	doc := taskdoc.TaskDoc{
		Title:        "una-linea",
		Light:        true,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "quiero una cosa simple"}},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "quiero una cosa simple", Requirement: "R1", Specs: []string{"S1"}, Done: true, Commit: "tree:xyz"}},
		History:      []string{`L1 · "quiero una cosa simple"`},
	}
	return newFakeFiles(map[string]string{lightSpecPath: doc.Render()})
}

// TestAChangeByS1OnALightFeatureReopensItsOnlyStep: S1 is the light
// feature's one spec, and a change to it reopens the single step, leaving
// the lane's shape otherwise untouched.
func TestAChangeByS1OnALightFeatureReopensItsOnlyStep(t *testing.T) {
	files := lightSpecProject()

	res := ask.Run(ask.Options{Dir: "raiz", Change: "quiero otra cosa simple", Spec: "S1"}, files)

	if res.Code != ask.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, ask.CodeOK, res.Message)
	}
	grown := taskdoc.Parse(files.content(t, lightSpecPath))
	if len(grown.Steps) != 1 || grown.Steps[0].Done || grown.Steps[0].Commit != "" {
		t.Errorf("steps = %+v, want the one step reopened with no mark", grown.Steps)
	}
	if !grown.Light {
		t.Error("the document lost its light lane")
	}
	if last := grown.History[len(grown.History)-1]; last != `L2 · CAMBIO S1 · "quiero otra cosa simple"` {
		t.Errorf("history last line = %q, want the change naming S1", last)
	}
}

// TestAChangeByS2OnALightFeatureNamesS1: a light feature has exactly one
// spec, and S2 is refused naming S1 alone, writing nothing.
func TestAChangeByS2OnALightFeatureNamesS1(t *testing.T) {
	files := lightSpecProject()

	message := assertBlocked(t, ask.Run(ask.Options{Dir: "raiz", Change: "palabras", Spec: "S2"}, files))

	if !strings.Contains(message, "S1") || strings.Contains(message, "S1..") {
		t.Errorf("message %q does not name S1 as the only valid spec", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a refused light spec wrote %v", files.wrote)
	}
}
