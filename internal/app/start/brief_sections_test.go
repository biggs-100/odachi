package start_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/domain/brief"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// TestBriefFlagKeepsShortSectionHeaders: a draft written with `## Not included`
// and `## Decisions` must arrive in brief.md with its bullets intact, not as
// empty canonical sections whose content was discarded in silence.
func TestBriefFlagKeepsShortSectionHeaders(t *testing.T) {
	draft := `# turnos

## What must exist
- reservar un turno

## Done when
- el turno aparece en la agenda

## Not included
- pagos con tarjeta
- login social
- mobile app
- export csv

## Decisions
- la agenda se guarda local
- el recordatorio llega un dia antes
- no se guardan datos de pacientes
`

	files := newFakeFiles(map[string]string{"draft.md": draft}, nil)

	got := start.Run(start.Options{BriefPath: "draft.md", Machine: true}, nil, files, nil)

	if got.Code != start.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeOK, got.Message)
	}
	recorded := files.content(t, "brief.md")
	parsed := brief.Parse(recorded)
	if len(parsed.NonGoals) != 4 {
		t.Errorf("brief.md has %d non-goals, want 4:\n%s", len(parsed.NonGoals), recorded)
	}
	if len(parsed.Decisions) != 3 {
		t.Errorf("brief.md has %d decisions, want 3:\n%s", len(parsed.Decisions), recorded)
	}
	for _, want := range []string{"pagos con tarjeta", "la agenda se guarda local"} {
		if !strings.Contains(recorded, want) {
			t.Errorf("brief.md lost %q:\n%s", want, recorded)
		}
	}
	task := taskdoc.Parse(files.content(t, "odd/tasks/0001-turnos.md"))
	if len(task.DoneWhen) != 1 || !strings.Contains(files.content(t, "odd/tasks/0001-turnos.md"), "el turno aparece en la agenda") {
		t.Errorf("task doc lost the draft's done-when:\n%s", files.content(t, "odd/tasks/0001-turnos.md"))
	}
}
