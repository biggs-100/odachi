package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestTUIEditorInsertsAtTheCursorAndEnterKeepsTheCorrectedBuffer: typed text
// lands at the end, the left arrow walks the cursor back, a rune typed there
// corrects the buffer in the middle, and enter keeps the corrected value
// (0481).
func TestTUIEditorInsertsAtTheCursorAndEnterKeepsTheCorrectedBuffer(t *testing.T) {
	plainTUI(t)

	m := toModels(t, newTUIModel(wizard()))
	m, _ = press(t, m, enterKey) // the verifier row, no catalog to pick from
	if !m.editing {
		t.Fatal("editing = false, want the line editor open")
	}
	m = typeModel(t, m, "a/oe")
	m, _ = press(t, m, leftKey)
	if view := m.View(); !strings.Contains(view, "a/o_e") {
		t.Errorf("the cursor is not drawn one rune before the end:\n%s", view)
	}
	m = typeModel(t, m, "n")
	if m.buffer != "a/one" {
		t.Fatalf("buffer = %q, want the rune inserted at the cursor", m.buffer)
	}
	m, _ = press(t, m, enterKey)
	if m.editing {
		t.Fatal("the editor stayed open after a valid value")
	}
	if got := m.modelPending[modelVerifier]; got != "a/one" {
		t.Fatalf("pending = %q, want the corrected buffer kept", got)
	}
}

// TestTUIEditorHomeEndDeleteBackspaceAndClampingAtBothEnds: Home and End go
// to the extremes, Delete removes at the cursor, Backspace removes before it,
// and every key past either end is a no-op that leaves buffer and drawn
// cursor where they were (0481).
func TestTUIEditorHomeEndDeleteBackspaceAndClampingAtBothEnds(t *testing.T) {
	plainTUI(t)

	m := toModels(t, newTUIModel(wizard()))
	m, _ = press(t, m, enterKey)
	m = typeModel(t, m, "a/one")

	m, _ = press(t, m, homeKey)
	if view := m.View(); !strings.Contains(view, "_a/one") {
		t.Fatalf("home did not draw the cursor at the start:\n%s", view)
	}
	m, _ = press(t, m, leftKey)
	m, _ = press(t, m, backspaceKey)
	if m.buffer != "a/one" {
		t.Fatalf("buffer = %q, want left and backspace at the start to be no-ops", m.buffer)
	}
	if view := m.View(); !strings.Contains(view, "_a/one") {
		t.Fatalf("the clamped cursor left the start:\n%s", view)
	}

	m, _ = press(t, m, deleteKey)
	if m.buffer != "/one" {
		t.Fatalf("buffer = %q, want delete to remove the rune at the cursor", m.buffer)
	}
	if view := m.View(); !strings.Contains(view, "_/one") {
		t.Fatalf("the cursor moved after a delete at the start:\n%s", view)
	}

	m, _ = press(t, m, endKey)
	if view := m.View(); !strings.Contains(view, "/one_") {
		t.Fatalf("end did not draw the cursor at the tail:\n%s", view)
	}
	m, _ = press(t, m, rightKey)
	m, _ = press(t, m, deleteKey)
	if m.buffer != "/one" {
		t.Fatalf("buffer = %q, want right and delete at the end to be no-ops", m.buffer)
	}
	if view := m.View(); !strings.Contains(view, "/one_") {
		t.Fatalf("the clamped cursor left the end:\n%s", view)
	}

	m, _ = press(t, m, leftKey)
	if view := m.View(); !strings.Contains(view, "/on_e") {
		t.Fatalf("left did not draw the cursor before the last rune:\n%s", view)
	}
	m, _ = press(t, m, backspaceKey)
	if m.buffer != "/oe" {
		t.Fatalf("buffer = %q, want backspace to remove the rune before the cursor", m.buffer)
	}
	if view := m.View(); !strings.Contains(view, "/o_e") {
		t.Fatalf("the cursor did not step back with the backspace:\n%s", view)
	}

	// Space is typed text too: it lands at the cursor, not at the tail.
	m, _ = press(t, m, tea.KeyMsg{Type: tea.KeySpace})
	if m.buffer != "/o e" {
		t.Fatalf("buffer = %q, want the space inserted at the cursor", m.buffer)
	}
	if view := m.View(); !strings.Contains(view, "/o _e") {
		t.Fatalf("the cursor did not advance past the inserted space:\n%s", view)
	}
}

// TestTUIEditorRefusalKeepsBufferAndCursorAndEscCancelsBoth: a refused enter
// leaves the editor open with buffer, cursor and error intact, and esc then
// cancels the draft and its error without keeping anything (0481).
func TestTUIEditorRefusalKeepsBufferAndCursorAndEscCancelsBoth(t *testing.T) {
	plainTUI(t)

	m := toModels(t, newTUIModel(wizard()))
	m, _ = press(t, m, enterKey)
	m = typeModel(t, m, "a b")
	m, _ = press(t, m, leftKey)
	m, _ = press(t, m, leftKey)
	m, _ = press(t, m, enterKey)
	if !m.editing || m.editErr != modelRefusal {
		t.Fatalf("editing = %v editErr = %q, want the refusal keeping the editor open", m.editing, m.editErr)
	}
	if m.buffer != "a b" {
		t.Fatalf("buffer = %q, want the refused text intact", m.buffer)
	}
	if view := m.View(); !strings.Contains(view, "a_ b") {
		t.Fatalf("the refusal moved or hid the cursor:\n%s", view)
	}

	m, _ = press(t, m, escKey)
	if m.editing || m.buffer != "" || m.editErr != "" {
		t.Fatalf("editing = %v buffer = %q editErr = %q, want esc to cancel all three", m.editing, m.buffer, m.editErr)
	}
	if _, ok := m.modelPending[modelVerifier]; ok {
		t.Fatalf("esc kept a value: %v", m.modelPending)
	}
	if view := m.View(); strings.Contains(view, "a b") {
		t.Errorf("the row kept what esc dropped:\n%s", view)
	}
}

// TestTUIEditorDrawsAMidTextCursorInTheLensLimitAndCheckEditors: the models
// editor draws its cursor mid-text above, and the same shared helper draws it
// in the review lens editor, the limit editor and the check-field editor, so
// no site keeps the old trailing underscore (0481).
func TestTUIEditorDrawsAMidTextCursorInTheLensLimitAndCheckEditors(t *testing.T) {
	plainTUI(t)

	lens := toReview(t, newTUIModel(wizard()))
	lens, _ = press(t, lens, downKey) // modo -> risk
	lens, _ = press(t, lens, enterKey)
	if !lens.editing {
		t.Fatal("editing = false, want the lens line editor open")
	}
	lens = typeModel(t, lens, "a/one")
	lens, _ = press(t, lens, leftKey)
	lens, _ = press(t, lens, leftKey)
	if view := lens.View(); !strings.Contains(view, "a/o_ne") {
		t.Errorf("the lens editor does not draw the cursor mid-text:\n%s", view)
	}
	lens, _ = press(t, lens, deleteKey)
	lens = typeModel(t, lens, "n")
	lens, _ = press(t, lens, enterKey)
	if got := lens.state.Models[tuiLenses[0]]; got != "a/one" {
		t.Fatalf("lens model = %q, want the corrected buffer kept", got)
	}

	limits := toLimits(t, newTUIModel(limitedState()))
	limits, _ = press(t, limits, enterKey) // prompt KB
	limits = typeModel(t, limits, "120")
	limits, _ = press(t, limits, leftKey)
	if view := limits.View(); !strings.Contains(view, "12_0") {
		t.Errorf("the limit editor does not draw the cursor mid-text:\n%s", view)
	}
	limits, _ = press(t, limits, enterKey)
	if got := limits.limitsPending[limitMaxPromptKB]; got != 120 {
		t.Fatalf("limit = %d, want the value kept after the cursor moves", got)
	}

	checks := toChecks(t, newTUIModel(checkedState()))
	checks, _ = press(t, checks, enterKey) // open the check
	checks, _ = press(t, checks, enterKey) // name field editor
	if !checks.editing {
		t.Fatal("editing = false, want the check-field editor open")
	}
	checks = typeModel(t, checks, "vetx")
	checks, _ = press(t, checks, leftKey)
	if view := checks.View(); !strings.Contains(view, "vet_x") {
		t.Errorf("the check-field editor does not draw the cursor mid-text:\n%s", view)
	}
	checks, _ = press(t, checks, deleteKey)
	if checks.buffer != "vet" {
		t.Fatalf("buffer = %q, want delete at the cursor to drop the extra rune", checks.buffer)
	}
	checks, _ = press(t, checks, enterKey)
	if got := checks.checksPending["lint"].Name; got != "vet" {
		t.Fatalf("pending name = %q, want the corrected field kept", got)
	}
}
