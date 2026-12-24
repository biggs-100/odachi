package start_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/start"
)

// TestExistingBriefRefusalSaysForceAppendsInsteadOfDeleting: --force does not
// overwrite brief.md; it appends this feature's block and keeps the previous
// ones. The refusal must not invite the human to delete the accumulated brief.
func TestExistingBriefRefusalSaysForceAppendsInsteadOfDeleting(t *testing.T) {
	var events []string
	files := newFakeFiles(map[string]string{"brief.md": "viejo\n"}, &events)

	got := start.Run(flagsCarryTheSameAnswers(), nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	for _, want := range []string{"--force", "appends", "keeps the previous", "backed up"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("message %q does not say %q", got.Message, want)
		}
	}
	if strings.Contains(strings.ToLower(got.Message), "delete brief.md") {
		t.Errorf("message %q suggests deleting the accumulated brief", got.Message)
	}
}

// TestBriefFlagRefusalSaysForceAppendsInsteadOfDeleting: the --brief lane
// reads a draft from another path and appends its block to an existing brief
// with --force; the refusal names the append and never asks to delete brief.md.
func TestBriefFlagRefusalSaysForceAppendsInsteadOfDeleting(t *testing.T) {
	const previous = "# otra\n\n## What must exist\n- lo de antes\n"
	draft := "# turnos\n\n## What must exist\n- reservar turnos\n\n## Done when\n- reservo un turno\n"
	files := newFakeFiles(map[string]string{"brief.md": previous, "draft.md": draft}, nil)

	got := start.Run(start.Options{BriefPath: "draft.md", Machine: true}, nil, files, nil)

	if got.Code != start.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", got.Code, start.CodeBlocked, got.Message)
	}
	for _, want := range []string{"--force", "appends", "keeps the previous", "backed up", "--brief", "draft.md"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("message %q does not say %q", got.Message, want)
		}
	}
	if strings.Contains(strings.ToLower(got.Message), "delete brief.md") {
		t.Errorf("message %q suggests deleting the accumulated brief", got.Message)
	}
}
