package taskdoc_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// TestRenderCarriesTheMirrorLocatorAndParsesItBack: a doc that carries its
// mirror locator writes it in the header, reads it back, and the write
// guard accounts for the line instead of refusing every later rewrite.
func TestRenderCarriesTheMirrorLocatorAndParsesItBack(t *testing.T) {
	doc := taskdoc.TaskDoc{
		Title:        "reservar-turnos",
		Mirror:       "odd/reservar-turnos/tasks",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "reservar", Requirement: "R1"}},
		History:      []string{`L1 · "reservar turnos"`},
	}

	rendered := doc.Render()
	if !strings.Contains(rendered, "Mirror: odd/reservar-turnos/tasks\n") {
		t.Fatalf("the rendered header does not carry the mirror locator:\n%s", rendered)
	}
	back := taskdoc.Parse(rendered)
	if back.Mirror != "odd/reservar-turnos/tasks" {
		t.Errorf("Mirror = %q, want the locator read back", back.Mirror)
	}
	if !reflect.DeepEqual(back, doc) {
		t.Errorf("round-trip changed the document:\n got %+v\nwant %+v", back, doc)
	}
	if lost := taskdoc.Unaccounted(rendered); len(lost) != 0 {
		t.Errorf("the write guard flags the mirror line: %v", lost)
	}
}

// TestALegacyDocWithoutMirrorRendersUnchanged: a document written before
// the locator existed parses with none and renders byte-identical, so no
// existing fixture moves until a verb rewrites the document.
func TestALegacyDocWithoutMirrorRendersUnchanged(t *testing.T) {
	legacy := `# reserva-de-turno
Base: abc1234

## Requirements (verbatim, from the user)
R1 · "reservar turnos"

## Done when
- Reservo un turno

## Steps
- [x] T1 · horario libre u ocupado   R1 · tree:4a1c9f

## History
L1 · "reservar turnos"
`
	doc := taskdoc.Parse(legacy)
	if doc.Mirror != "" {
		t.Errorf("Mirror = %q, want empty on a legacy doc", doc.Mirror)
	}
	if got := doc.Render(); got != legacy {
		t.Errorf("the legacy document did not render unchanged:\n got:\n%s\nwant:\n%s", got, legacy)
	}
}

// TestMirrorTopicDerivesFromTheDocsOwnSlug: the topic is named after the
// doc's slug, and a locator already recorded wins over the derivation.
func TestMirrorTopicDerivesFromTheDocsOwnSlug(t *testing.T) {
	doc := taskdoc.TaskDoc{Title: "reservar-turnos"}
	if got := doc.MirrorTopic(); got != "odd/reservar-turnos/tasks" {
		t.Errorf("MirrorTopic() = %q, want odd/reservar-turnos/tasks", got)
	}
	doc.Mirror = "odd/otro/tasks"
	if got := doc.MirrorTopic(); got != "odd/otro/tasks" {
		t.Errorf("MirrorTopic() = %q, want the recorded locator", got)
	}
}
