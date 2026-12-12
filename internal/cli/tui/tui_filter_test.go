package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// openVerifierModelPicker opens the models section, delivers the fake catalog
// and opens the picker on the verifier row, the way a key does (0481).
func openVerifierModelPicker(t *testing.T, catalog []string, verify string) tuiModel {
	t.Helper()
	in := wizard()
	in.Verify = verify
	m := newTUIModel(in)
	m.run = &fakeRun{catalog: catalog, catalogOK: true}
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)
	m, _ = press(t, m, enterKey)
	if !m.pickingModel {
		t.Fatalf("the verifier row did not open the picker:\n%s", m.View())
	}
	return m
}

// typePickerFilter types a filter one rune at a time, the way a terminal
// delivers printable keys to an open picker (0481).
func typePickerFilter(t *testing.T, m tuiModel, text string) tuiModel {
	t.Helper()
	for _, r := range text {
		m, _ = press(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

// TestTUIModelPickerTypingFiltersLiveAndEnterSelectsTheHighlightedRealChoice:
// typing narrows the catalog in the same frame, matching is case-insensitive,
// and enter confirms the first filtered entry -the real choice it names, not
// the catalog entry that happens to sit at that filtered position (0481).
func TestTUIModelPickerTypingFiltersLiveAndEnterSelectsTheHighlightedRealChoice(t *testing.T) {
	plainTUI(t)

	m := openVerifierModelPicker(t, []string{"a/one", "b/two", "ab/three", "c/four"}, "")
	if view := m.View(); strings.Contains(view, "filtro:") {
		t.Fatalf("an unfiltered picker already draws a filter row:\n%s", view)
	}

	m = typePickerFilter(t, m, "AB")
	view := m.View()
	for _, want := range []string{"filtro: AB_", "› ab/three", "escribir a mano", "1 de 4 modelos"} {
		if !strings.Contains(view, want) {
			t.Errorf("the filtered picker does not show %q:\n%s", want, view)
		}
	}
	for _, gone := range []string{"a/one", "b/two", "c/four"} {
		if strings.Contains(view, gone) {
			t.Errorf("the filtered picker still shows the non-match %q:\n%s", gone, view)
		}
	}
	if !strings.Contains(view, "escribir filtra") || !strings.Contains(view, "ctrl+u") {
		t.Errorf("the footer does not name the filter keys while the picker is open:\n%s", view)
	}

	m, _ = press(t, m, enterKey)
	if m.pickingModel || m.editing {
		t.Fatalf("picking = %v editing = %v, want both closed after enter", m.pickingModel, m.editing)
	}
	if got := m.modelPending[modelVerifier]; got != "ab/three" {
		t.Fatalf("pending = %q, want the highlighted filtered choice", got)
	}

	// Confirming resets the filter: a reopened picker is unfiltered again.
	m, _ = press(t, m, enterKey)
	if !m.pickingModel {
		t.Fatal("the verifier row did not reopen the picker")
	}
	if view := m.View(); strings.Contains(view, "filtro:") {
		t.Errorf("a reopened picker kept the old filter:\n%s", view)
	}
}

// TestTUIModelPickerJKAndQAreFilterTextNotNavigationOrQuit: the filter owns
// the keyboard as soon as the picker opens, so the letters that used to move
// the cursor -and q, which used to quit- are text now (0481).
func TestTUIModelPickerJKAndQAreFilterTextNotNavigationOrQuit(t *testing.T) {
	plainTUI(t)

	m := openVerifierModelPicker(t, []string{"a/joke", "b/two", "q/model"}, "")

	m, _ = press(t, m, jKey)
	view := m.View()
	if !strings.Contains(view, "filtro: j_") || !strings.Contains(view, "› a/joke") {
		t.Errorf("j did not filter to %q:\n%s", "a/joke", view)
	}
	if strings.Contains(view, "b/two") {
		t.Errorf("j still navigated to an entry the filter hides:\n%s", view)
	}

	m, _ = press(t, m, kKey)
	if view := m.View(); !strings.Contains(view, "filtro: jk_") {
		t.Errorf("k did not append to the filter:\n%s", view)
	}
	if !m.pickingModel {
		t.Fatal("filter letters closed the picker")
	}

	m, _ = press(t, m, ctrlUKey)
	m, cmd := press(t, m, qKey)
	if cmd != nil {
		t.Error("q in the picker returned a command, want it to filter instead of quitting")
	}
	if view := m.View(); !strings.Contains(view, "filtro: q_") || !strings.Contains(view, "› q/model") {
		t.Errorf("q did not filter to %q:\n%s", "q/model", view)
	}
	if !m.pickingModel {
		t.Fatal("q closed the picker instead of filtering")
	}
}

// TestTUIModelPickerBackspaceDeletesAndCtrlUClearsTheFilter: backspace eats
// the filter one rune at a time and ctrl+u drops it whole, both leaving the
// cursor on the first match and the filter row gone once empty (0481).
func TestTUIModelPickerBackspaceDeletesAndCtrlUClearsTheFilter(t *testing.T) {
	plainTUI(t)

	m := openVerifierModelPicker(t, []string{"a/one", "b/onething", "c/two"}, "")
	m = typePickerFilter(t, m, "one")
	if view := m.View(); !strings.Contains(view, "filtro: one_") || strings.Contains(view, "c/two") {
		t.Fatalf("the filter %q did not narrow the list:\n%s", "one", m.View())
	}

	m, _ = press(t, m, backspaceKey)
	view := m.View()
	if !strings.Contains(view, "filtro: on_") {
		t.Errorf("backspace did not delete one rune from the filter:\n%s", view)
	}
	for _, want := range []string{"a/one", "b/onething"} {
		if !strings.Contains(view, want) {
			t.Errorf("backspace lost the match %q the shorter filter admits:\n%s", want, view)
		}
	}

	m, _ = press(t, m, ctrlUKey)
	view = m.View()
	if strings.Contains(view, "filtro:") {
		t.Errorf("ctrl+u left the filter row on the screen:\n%s", view)
	}
	for _, want := range []string{"a/one", "b/onething", "c/two", "› (ninguno)"} {
		if !strings.Contains(view, want) {
			t.Errorf("ctrl+u did not restore %q:\n%s", want, view)
		}
	}
	if !m.pickingModel {
		t.Fatal("ctrl+u closed the picker instead of clearing its filter")
	}
}

// TestTUIModelPickerEscClearsTheFilterBeforeClosing: esc is two-stage -with
// a filter it clears the filter and resets the cursor, keeping the picker
// open; only a second esc, on an empty filter, closes it as before (0481).
func TestTUIModelPickerEscClearsTheFilterBeforeClosing(t *testing.T) {
	plainTUI(t)

	m := openVerifierModelPicker(t, []string{"a/one", "b/two"}, "")
	m = typePickerFilter(t, m, "two")
	if view := m.View(); strings.Contains(view, "a/one") {
		t.Fatalf("the filter did not hide a/one:\n%s", view)
	}

	m, _ = press(t, m, escKey)
	if !m.pickingModel {
		t.Fatal("the first esc closed the picker instead of clearing the filter")
	}
	view := m.View()
	if strings.Contains(view, "filtro:") {
		t.Errorf("the first esc left the filter row on the screen:\n%s", view)
	}
	for _, want := range []string{"a/one", "b/two", "› (ninguno)"} {
		if !strings.Contains(view, want) {
			t.Errorf("the first esc did not restore %q with the cursor reset:\n%s", want, view)
		}
	}

	m, _ = press(t, m, escKey)
	if m.pickingModel || m.editing {
		t.Fatalf("picking = %v editing = %v, want the second esc to close the picker", m.pickingModel, m.editing)
	}

	// Closing resets the filter: a reopened picker is unfiltered.
	m, _ = press(t, m, enterKey)
	if !m.pickingModel {
		t.Fatal("the verifier row did not reopen the picker")
	}
	if view := m.View(); strings.Contains(view, "filtro:") {
		t.Errorf("a reopened picker kept the old filter:\n%s", view)
	}
}

// TestTUIModelPickerZeroMatchesShowsTheEmptyStateAndManualRowOpensTheEditor:
// with no matches the picker names the manual exit in a muted line above the
// manual row, and that row -the only one left- still confirms into the
// existing manual editor (0481).
func TestTUIModelPickerZeroMatchesShowsTheEmptyStateAndManualRowOpensTheEditor(t *testing.T) {
	plainTUI(t)

	m := openVerifierModelPicker(t, []string{"a/one", "b/two"}, "a/one")
	m = typePickerFilter(t, m, "zzz")

	view := m.View()
	if !strings.Contains(view, "filtro: zzz_") {
		t.Errorf("the filter row does not show the typed text with its cursor:\n%s", view)
	}
	emptyAt := strings.Index(view, "sin coincidencias: escribe el id a mano")
	manualAt := strings.Index(view, "› escribir a mano")
	if emptyAt < 0 {
		t.Errorf("the zero-match picker does not name the manual exit:\n%s", view)
	}
	if manualAt < 0 {
		t.Errorf("the zero-match picker lost the manual row:\n%s", view)
	}
	if emptyAt >= 0 && manualAt >= 0 && emptyAt > manualAt {
		t.Errorf("the empty-state line is not above the manual row:\n%s", view)
	}
	if strings.Contains(view, tuiLook.mutedLine("b/two")) {
		t.Errorf("the zero-match picker still draws a catalog entry:\n%s", view)
	}

	m, _ = press(t, m, enterKey)
	if m.pickingModel || !m.editing {
		t.Fatalf("picking = %v editing = %v, want the manual editor", m.pickingModel, m.editing)
	}
	if m.buffer != "a/one" {
		t.Fatalf("buffer = %q, want the value in force in the manual editor", m.buffer)
	}
}

// TestTUIModelPickerArrowsWalkOnlyTheFilteredSubset: the arrow keys move
// inside the filtered matches plus the manual row, clamped at both ends, and
// enter confirms the real choice under the filtered cursor (0481).
func TestTUIModelPickerArrowsWalkOnlyTheFilteredSubset(t *testing.T) {
	plainTUI(t)

	m := openVerifierModelPicker(t, []string{"a/one", "b/two", "a/three", "c/four"}, "")
	m = typePickerFilter(t, m, "a/")
	if view := m.View(); strings.Contains(view, "c/four") || strings.Contains(view, "b/two") {
		t.Fatalf("the filter %q admitted entries it should hide:\n%s", "a/", view)
	}

	m, _ = press(t, m, downKey)
	if view := m.View(); !strings.Contains(view, "› a/three") {
		t.Fatalf("down did not land on the second filtered match:\n%s", view)
	}
	m, _ = press(t, m, downKey)
	if view := m.View(); !strings.Contains(view, "› escribir a mano") {
		t.Fatalf("down did not land on the manual row after the matches:\n%s", view)
	}
	m, _ = press(t, m, downKey)
	if view := m.View(); !strings.Contains(view, "› escribir a mano") {
		t.Fatalf("down past the manual row left the filtered subset:\n%s", view)
	}
	m, _ = press(t, m, upKey)
	if view := m.View(); !strings.Contains(view, "› a/three") {
		t.Fatalf("up did not walk back into the filtered matches:\n%s", view)
	}

	m, _ = press(t, m, enterKey)
	if got := m.modelPending[modelVerifier]; got != "a/three" {
		t.Fatalf("pending = %q, want the real choice under the filtered cursor", got)
	}
}

// TestTUIModelPickerAtSixtyColumnsWithLongFilterAndLongEntriesFits: at 60
// columns no line passes the width with the filter open either -the filter
// row middle-truncates keeping both ends and its trailing cursor, and a long
// matching entry is cut the same way (0481).
func TestTUIModelPickerAtSixtyColumnsWithLongFilterAndLongEntriesFits(t *testing.T) {
	plainTUI(t)

	matching := "proveedora/" + strings.Repeat("muylargo", 10) + "/modelo#variantefinal"
	other := "otraproveedora/" + strings.Repeat("otracosa", 10) + "/modelo#otra"
	m := newTUIModel(wizard())
	m.run = &fakeRun{catalog: []string{matching, other}, catalogOK: true}
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)
	m = frameAfter(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
	m, _ = press(t, m, enterKey)
	if !m.pickingModel {
		t.Fatalf("the verifier row did not open the picker:\n%s", m.View())
	}
	m = typePickerFilter(t, m, strings.Repeat("muylargo", 10))

	got := frameText(m.View())
	assertSizedFrame(t, got, 60, 20, "escribir filtra · ↑↓ · enter · ctrl+u limpia · esc")
	for i, line := range strings.Split(got, "\n") {
		if n := frameLineWidth(line); n > 60 {
			t.Errorf("line %d is %d cells at 60 columns with the filter open: %q", i+1, n, line)
		}
	}
	if !strings.Contains(got, "filtro:") || !strings.Contains(got, "_\n") {
		t.Errorf("the long filter lost its row or its trailing cursor:\n%s", got)
	}
	if !strings.Contains(got, "…") {
		t.Errorf("the long filter or entry was not middle-truncated:\n%s", got)
	}
	for _, whole := range []string{matching, other} {
		if strings.Contains(got, whole) {
			t.Errorf("the long entry %q was drawn whole past 60 columns:\n%s", whole, got)
		}
	}
}
