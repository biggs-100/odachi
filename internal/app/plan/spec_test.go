package plan_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// briefPath is where the fake project keeps its brief.
var briefPath = filepath.Join("raiz", "brief.md")

// briefWithBlock is a brief whose 0001 block carries three specs with
// wording no step text in these tests repeats.
const briefWithBlock = `# reserva-de-turno

## 0001 · reserva-de-turno

## What must exist
- reservar turnos desde el telefono
- ver la agenda completa cada manana
- cancelar un turno sin llamar

## Done when
- Reservo un turno y aparece en la agenda (R1)
`

func projectWithBrief() *fakeFiles {
	return newFakeFiles(map[string]string{taskPath: seed(), briefPath: briefWithBlock})
}

// TestPlanSpecCitesTheNumberWithoutCopyingTheText: the new step records S2
// and the document never carries the bullet S2 names.
func TestPlanSpecCitesTheNumberWithoutCopyingTheText(t *testing.T) {
	files := projectWithBrief()

	res := plan.Run(plan.Options{Dir: "raiz", Text: "ordenar la agenda por hora", Requirement: "R2", Specs: []string{"S2"}}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	step := lastStep(t, files)
	if !slices.Equal(step.Specs, []string{"S2"}) {
		t.Errorf("Specs = %v, want [S2]", step.Specs)
	}
	for _, line := range strings.Split(files.content(t), "\n") {
		if strings.Contains(line, "T3") && strings.Contains(line, "ver la agenda completa") {
			t.Errorf("the step line copies the spec text: %q", line)
		}
	}
}

// TestPlanSpecListIsCanonicalized: comma-separated and repeated citations
// land as one ordered list without duplicates.
func TestPlanSpecListIsCanonicalized(t *testing.T) {
	files := projectWithBrief()

	res := plan.Run(plan.Options{Dir: "raiz", Text: "un paso", Specs: []string{"s1,S3", "S1"}}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if step := lastStep(t, files); !slices.Equal(step.Specs, []string{"S1", "S3"}) {
		t.Errorf("Specs = %v, want [S1 S3]", step.Specs)
	}
}

// TestPlanOutOfRangeSpecNamesTheValidOnes: S9 does not exist in a block of
// three, and the refusal says which ones do, writing nothing.
func TestPlanOutOfRangeSpecNamesTheValidOnes(t *testing.T) {
	files := projectWithBrief()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "un paso", Specs: []string{"S9"}}, files))

	for _, want := range []string{"S9", "S1..S3"} {
		if !strings.Contains(message, want) {
			t.Errorf("message %q does not name %s", message, want)
		}
	}
	if len(files.wrote) != 0 || len(files.backups) != 0 {
		t.Errorf("a refused spec wrote %v / backed up %v", files.wrote, files.backups)
	}
}

// TestPlanMalformedSpecNamesTheValidOnes: a citation that is not S<n> is
// refused with the same naming, so the human sees what to write instead.
func TestPlanMalformedSpecNamesTheValidOnes(t *testing.T) {
	files := projectWithBrief()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "un paso", Specs: []string{"spec2"}}, files))

	if !strings.Contains(message, "S1..S3") {
		t.Errorf("message %q does not name the valid specs", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a malformed spec wrote %v", files.wrote)
	}
}

// TestPlanSpecWithDoneIsBlocked: --spec describes a step being opened, and
// with --done it says so instead of being silently ignored.
func TestPlanSpecWithDoneIsBlocked(t *testing.T) {
	files := projectWithBrief()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Done: "T2", Specs: []string{"S1"}}, files))

	if !strings.Contains(message, "--spec") {
		t.Errorf("message %q does not name --spec", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a blocked --done --spec wrote %v", files.wrote)
	}
}

// TestPlanSpecWithoutABriefBlockIsRefused: a citation against a feature
// whose block the brief does not carry has nothing valid to name, and the
// refusal says there is no block instead of inventing a range.
func TestPlanSpecWithoutABriefBlockIsRefused(t *testing.T) {
	files := project()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "un paso", Specs: []string{"S1"}}, files))

	if !strings.Contains(message, "brief.md") {
		t.Errorf("message %q does not name brief.md", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("an uncitable spec wrote %v", files.wrote)
	}
}

// lightProject is one light feature: one line, marked as the lane, no brief.
func lightProject() *fakeFiles {
	doc := taskdoc.TaskDoc{
		Title:        "una-linea",
		Light:        true,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "quiero una cosa simple"}},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "quiero una cosa simple", Requirement: "R1"}},
		History:      []string{`L1 · "quiero una cosa simple"`},
	}
	path := filepath.Join("raiz", "odd", "tasks", "0007-una-linea.md")
	return newFakeFiles(map[string]string{path: doc.Render()})
}

// TestPlanLightFeatureRejectsS2NamingS1: a light feature has exactly one
// spec, its one line, and S2 is refused naming S1 alone.
func TestPlanLightFeatureRejectsS2NamingS1(t *testing.T) {
	files := lightProject()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "otro paso", Specs: []string{"S2"}}, files))

	if !strings.Contains(message, "S1") || strings.Contains(message, "S1..") {
		t.Errorf("message %q does not name S1 as the only valid spec", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a refused light spec wrote %v", files.wrote)
	}
}

// TestPlanLightFeatureValidSpecStillRefusesASecondStep: S1 is the valid
// citation for a light feature, and the refusal that follows is the lane's,
// not the spec's -a second step is the signal to leave the lane.
func TestPlanLightFeatureValidSpecStillRefusesASecondStep(t *testing.T) {
	files := lightProject()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "otro paso", Specs: []string{"S1"}}, files))

	if !strings.Contains(message, "light feature") {
		t.Errorf("message %q does not refuse as the light lane does", message)
	}
}
