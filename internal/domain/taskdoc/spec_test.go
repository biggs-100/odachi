package taskdoc_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// TestStepSpecsRoundTripThroughRenderAndParse: a step cites specs by number,
// the citation is written in the tail beside requirement, route and skills,
// and reading the line back yields the same specs.
func TestStepSpecsRoundTripThroughRenderAndParse(t *testing.T) {
	doc := canonical(t)

	grown, err := doc.AddStepBySkillsSpecs("mostrar la agenda", "R1",
		taskdoc.Route{Kind: taskdoc.RouteDelegated, Agent: "odachi-worker"},
		[]string{"tests"}, []string{"S1", "S3"})
	if err != nil {
		t.Fatalf("AddStepBySkillsSpecs: %v", err)
	}

	rendered := grown.Render()
	if !strings.Contains(rendered, "S1,S3") {
		t.Fatalf("the rendered step does not cite its specs:\n%s", rendered)
	}

	back := taskdoc.Parse(rendered)
	step := back.Steps[len(back.Steps)-1]
	if !reflect.DeepEqual(step.Specs, []string{"S1", "S3"}) {
		t.Errorf("Specs = %v, want [S1 S3]", step.Specs)
	}
	if !reflect.DeepEqual(back, grown) {
		t.Errorf("round-trip changed the document:\n got %+v\nwant %+v", back, grown)
	}
}

// TestAStepSpecWithoutARequirementRendersAfterTheDot: a spec-only tail opens
// with the lone "·" the renderer uses when there is no requirement to open
// it, and parses back to the same specs instead of to a requirement.
func TestAStepSpecWithoutARequirementRendersAfterTheDot(t *testing.T) {
	doc := canonical(t)

	grown, err := doc.AddStepBySkillsSpecs("mostrar la agenda", "", taskdoc.Route{}, nil, []string{"S2"})
	if err != nil {
		t.Fatalf("AddStepBySkillsSpecs: %v", err)
	}
	if !strings.Contains(grown.Render(), "· S2\n") {
		t.Fatalf("the rendered step does not cite S2 after the dot:\n%s", grown.Render())
	}

	back := taskdoc.Parse(grown.Render())
	step := back.Steps[len(back.Steps)-1]
	if step.Requirement != "" {
		t.Errorf("Requirement = %q, want empty: S2 is a spec, not a requirement", step.Requirement)
	}
	if !reflect.DeepEqual(step.Specs, []string{"S2"}) {
		t.Errorf("Specs = %v, want [S2]", step.Specs)
	}
	if !reflect.DeepEqual(back, grown) {
		t.Errorf("round-trip changed the document:\n got %+v\nwant %+v", back, grown)
	}
}

// TestALegacyStepLineWithoutSpecsRoundTripsUnchanged: a document written
// before specs existed parses with no specs and renders byte-identical, so
// closing old work never rewrites its lines.
func TestALegacyStepLineWithoutSpecsRoundTripsUnchanged(t *testing.T) {
	legacy := `# reserva-de-turno
Base: abc1234

## Requirements (verbatim, from the user)
R1 · "reservar turnos"

## Done when
- Reservo un turno

## Steps
- [x] T1 · horario libre u ocupado   R1 · tree:4a1c9f
- [ ] T2 · agenda del día   R1 · route:delegated/odachi-worker · skills:tests

## History
L1 · "reservar turnos"
`
	doc := taskdoc.Parse(legacy)
	for _, step := range doc.Steps {
		if len(step.Specs) != 0 {
			t.Errorf("step %s has specs %v, want none", step.ID, step.Specs)
		}
	}
	if got := doc.Render(); got != legacy {
		t.Errorf("the legacy document did not round-trip byte-identical:\n got:\n%s\nwant:\n%s", got, legacy)
	}
}

// TestAMalformedSpecIsRefusedAndNothingIsAppended: a citation that is not
// S<n> is refused where the step is built, and the document stays untouched.
func TestAMalformedSpecIsRefusedAndNothingIsAppended(t *testing.T) {
	doc := canonical(t)

	for _, bad := range []string{"2", "S0", "SX", "S-1", "spec2"} {
		grown, err := doc.AddStepBySkillsSpecs("mostrar la agenda", "", taskdoc.Route{}, nil, []string{bad})
		if err == nil {
			t.Errorf("spec %q was accepted", bad)
			continue
		}
		if !strings.Contains(err.Error(), bad) {
			t.Errorf("error %q does not name the refused spec %q", err, bad)
		}
		if len(grown.Steps) != len(doc.Steps) {
			t.Errorf("the refused spec %q appended a step: %v", bad, grown.Steps)
		}
	}
}

// TestSpecNamesAreCanonicalizedOnce: case does not matter and a citation
// repeated means one citation, in the order it was first written.
func TestSpecNamesAreCanonicalizedOnce(t *testing.T) {
	got, err := taskdoc.CanonicalSpecs([]string{"s2,S1", "S2"})
	if err != nil {
		t.Fatalf("CanonicalSpecs: %v", err)
	}
	if want := []string{"S2", "S1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("CanonicalSpecs = %v, want %v", got, want)
	}
}

// TestAStepCitesASpecIgnoringCase: the match T2 will reopen by ignores case,
// because an agent typing `--spec s2` means S2.
func TestAStepCitesASpecIgnoringCase(t *testing.T) {
	step := taskdoc.Step{ID: "T1", Text: "algo", Specs: []string{"S2"}}
	if !step.CitesSpec("s2") {
		t.Error("CitesSpec(s2) = false, want true")
	}
	if step.CitesSpec("S1") {
		t.Error("CitesSpec(S1) = true, want false")
	}
}
