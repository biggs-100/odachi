package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestTUIHelpOpensWithQuestionMarkAndEscRestoresTheHubExactly: ? in navigation
// opens the complete key list grouped by context, every other key is ignored
// while it stands -q and enter included, ctrl+c alone keeps its global quit-,
// and esc (or ? again) brings the exact prior frame back, hub cursor included
// (0482).
func TestTUIHelpOpensWithQuestionMarkAndEscRestoresTheHubExactly(t *testing.T) {
	plainTUI(t)
	question := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")}

	m := newTUIModel(wizard())
	m.menu = 1 // the hub cursor sits on "perfil": returning must keep it there
	before := frameText(m.View())

	m, _ = press(t, m, question)
	view := frameText(m.View())
	for _, want := range []string{
		"· teclas", "global", "ctrl+c salir siempre", "q salir al navegar",
		"navegación", "↑↓ o j/k elegir", "enter seguir/abrir", "esc volver",
		"tab: voz ámbito", "review: tab resumen, enter alterna",
		"perfil · modelos · límites", "enter abre o elige", "esc cierra/vuelve",
		"filtro de modelos", "escribir filtra (j/k/q incluidos)", "ctrl+u limpia",
		"backspace borra", "esc limpia o cierra",
		"editor", "escribir inserta", "←→ mueven", "inicio/fin", "enter guarda",
		"supr borra", "esc descarta",
		"checks", "campo", "enter abre o edita",
		"al aplicar: ni esc ni q abandonan",
		// The frame's footer stays standing under the overlay (0490): the
		// keys that close it are named in the body, not in a footer of its own.
		"↑↓ elegir · enter abrir · q salir · ? ayuda",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the help opened by ? does not carry %q:\n%s", want, view)
		}
	}
	if view == before {
		t.Fatal("? left the hub frame untouched, want the help screen")
	}

	// While the help stands, q and enter do nothing: they neither quit nor
	// open the section under the cursor.
	for name, key := range map[string]tea.KeyMsg{"q": qKey, "enter": enterKey} {
		still, cmd := rawPress(t, m, key)
		if cmd != nil {
			t.Errorf("%s while help is open returned a command, want it ignored", name)
		}
		if got := frameText(still.View()); got != view {
			t.Errorf("%s while help is open changed the frame:\n%s", name, got)
		}
		if still.step != m.step || still.menu != m.menu {
			t.Errorf("%s while help is open moved the underlying state", name)
		}
	}
	// ctrl+c keeps the precedence it has everywhere else.
	if _, cmd := rawPress(t, m, tea.KeyMsg{Type: tea.KeyCtrlC}); cmd == nil {
		t.Error("ctrl+c while help is open returned no command, want the global quit")
	}

	m, _ = press(t, m, escKey)
	if got := frameText(m.View()); got != before {
		t.Errorf("esc did not restore the hub frame exactly:\n--- before ---\n%s\n--- after ---\n%s", before, got)
	}
	if m.menu != 1 || m.step != stepState {
		t.Errorf("esc left menu=%d step=%d, want the hub cursor kept at 1", m.menu, m.step)
	}

	// ? closes it too, by the same way back.
	m, _ = press(t, m, question)
	m, _ = press(t, m, question)
	if got := frameText(m.View()); got != before {
		t.Errorf("? did not close the help back to the hub frame:\n%s", got)
	}

	// The same overlay stands over a section: the profile cursor and its open
	// value picker survive a round trip untouched.
	profile := newTUIModel(wizard())
	profile.menu = 1
	profile = advance(t, profile)
	profile, _ = press(t, profile, enterKey) // open the value picker
	if !profile.picking {
		t.Fatal("enter on an axis did not open the profile picker")
	}
	profileBefore := frameText(profile.View())
	profile, _ = press(t, profile, question)
	if !strings.Contains(frameText(profile.View()), "· teclas") {
		t.Fatalf("? over the profile picker did not open the help:\n%s", frameText(profile.View()))
	}
	profile, _ = press(t, profile, escKey)
	if got := frameText(profile.View()); got != profileBefore {
		t.Errorf("esc from help did not restore the picker frame:\n--- before ---\n%s\n--- after ---\n%s", profileBefore, got)
	}
	if !profile.picking || profile.pickCursor != 0 {
		t.Errorf("the round trip closed the picker (picking=%v pickCursor=%d), want it untouched", profile.picking, profile.pickCursor)
	}

	// Mid-apply the block of 0482 wins over the help key: ? opens nothing.
	applying := newTUIModel(wizard())
	applying.step = stepApply
	applying.applying = true
	applyView := frameText(applying.View())
	applying, _ = press(t, applying, question)
	if got := frameText(applying.View()); got != applyView || strings.Contains(got, "· teclas") {
		t.Errorf("? while applying opened the help over the blocked apply:\n%s", got)
	}
}

// TestTUIQuestionMarkWritesTextInEditorAndPickerFilter: the help key only
// exists where no text is written. In the line editor ? lands at the cursor
// like any rune, and in the model picker it is filter text the way 0481 left
// it -the two doors the footer never names ? ayuda for (0482).
func TestTUIQuestionMarkWritesTextInEditorAndPickerFilter(t *testing.T) {
	plainTUI(t)
	question := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")}

	// Editor: type "ab", step the cursor back onto the middle, and ? inserts
	// there instead of opening anything.
	m := toModels(t, newTUIModel(wizard()))
	m, _ = press(t, m, enterKey)
	if !m.editing {
		t.Fatal("enter on the verifier row did not open the editor")
	}
	m = typeModel(t, m, "ab")
	m, _ = press(t, m, leftKey)
	m, _ = press(t, m, question)
	if m.buffer != "a?b" {
		t.Fatalf("buffer = %q, want ? inserted at the cursor as %q", m.buffer, "a?b")
	}
	if m.editCursor != 2 {
		t.Fatalf("editCursor = %d, want 2 (right after the inserted ?)", m.editCursor)
	}
	if view := frameText(m.View()); strings.Contains(view, "? ayuda") || strings.Contains(view, "· teclas") {
		t.Errorf("? in the editor opened help instead of writing:\n%s", view)
	}

	// Picker filter: ? filters, it does not open the help over the list.
	in := wizard()
	in.Verify = "b/two"
	picker := newTUIModel(in)
	picker.run = &fakeRun{catalog: []string{"a/one", "b/two", "c/three"}, catalogOK: true}
	picker, cmd := openModelsSection(t, picker)
	picker = deliver(t, picker, cmd)
	picker, _ = press(t, picker, enterKey)
	if !picker.pickingModel {
		t.Fatal("enter on the verifier row did not open the model picker")
	}
	picker, _ = press(t, picker, question)
	if picker.modelFilter != "?" {
		t.Fatalf("modelFilter = %q, want ? kept as filter text", picker.modelFilter)
	}
	if !picker.pickingModel {
		t.Fatal("? closed the model picker instead of filtering")
	}
	if view := frameText(picker.View()); !strings.Contains(view, "filtro: ?_") || strings.Contains(view, "? ayuda") {
		t.Errorf("the picker filter did not draw the ? as filter text:\n%s", view)
	}
}

// TestTUINavigationFootersNameHelpAndControlFootersDoNot: every navigation
// footer names ? ayuda -the hub, the choice screens, the sections at rest and
// their nested navigation lists included- while the footers of the controls
// that own the keyboard for writing -the editor and the filter picker- and
// the applying footer never do (0482).
func TestTUINavigationFootersNameHelpAndControlFootersDoNot(t *testing.T) {
	plainTUI(t)

	assertFooter := func(name, view, want string) {
		t.Helper()
		if got := tuiLook.helpLine(want); !strings.HasSuffix(view, got) {
			t.Errorf("%s footer:\nwant suffix %q\ngot:\n%s", name, got, view)
		}
	}
	assertNoHelp := func(name, view string) {
		t.Helper()
		if strings.Contains(view, "? ayuda") {
			t.Errorf("%s footer names ? ayuda where ? writes or waits:\n%s", name, view)
		}
	}

	// Hardcoded navigation footers.
	assertFooter("hub", newTUIModel(wizard()).View(), "↑↓ elegir · enter abrir · q salir · ? ayuda")
	choice := newTUIModel(wizard())
	choice.step = stepClients
	assertFooter("choice", choice.View(), "↑↓ elegir · enter seguir · esc volver · q salir · ? ayuda")
	assertFooter("summary", toSummary(t, newTUIModel(wizard())).View(), "enter aplicar · q salir · ? ayuda")
	assertFooter("review", toReview(t, newTUIModel(wizard())).View(), "enter elegir · tab seguir · esc volver · q salir · ? ayuda")
	apply := newTUIModel(wizard())
	apply.step = stepApply
	assertFooter("apply at rest", apply.View(), "q salir · ? ayuda")

	// Sections at rest go through helpKeys: one reworded line -the long
	// "se aplican en el resumen" becomes "al aplicar"- so ? ayuda fits the
	// sixty columns the frames are saved at.
	profile := newTUIModel(wizard())
	profile.menu = 1
	profile = advance(t, profile)
	assertFooter("profile", profile.View(), "↑↓ elegir · enter cambiar · esc volver · q salir · ? ayuda")
	assertFooter("models", toModels(t, newTUIModel(wizard())).View(), "enter cambiar · esc volver · al aplicar · ? ayuda")
	assertFooter("limits", toLimits(t, newTUIModel(limitedState())).View(), "enter cambiar · esc volver · al aplicar · ? ayuda")
	assertFooter("checks", toChecks(t, newTUIModel(checkedState())).View(), "enter editar · esc volver · al aplicar · ? ayuda")

	// Nested navigation that does not write text names it too.
	picking := profile
	picking.picking = true
	assertFooter("profile picker", picking.View(), "↑↓ elegir · enter cambiar · esc volver · ? ayuda")
	fields := toChecks(t, newTUIModel(checkedState()))
	fields, _ = press(t, fields, enterKey)
	assertFooter("checks fields", fields.View(), "↑↓ campo · enter editar · esc cerrar · ? ayuda")

	// The writing controls and the blocked apply do not.
	models := toModels(t, newTUIModel(wizard()))
	editing := models
	editing.editing = true
	assertFooter("models editor", editing.View(), "escribir · enter cambiar · esc volver")
	assertNoHelp("models editor", editing.View())
	pickModel := models
	pickModel.pickingModel = true
	assertFooter("models picker", pickModel.View(), modelPickerHelp)
	assertNoHelp("models picker", pickModel.View())
	applying := newTUIModel(wizard())
	applying.step = stepApply
	applying.applying = true
	assertFooter("applying", applying.View(), "aplicando… esc y q no salen")
	assertNoHelp("applying", applying.View())
}

// TestTUIHelpFitsSixtyColumnsAtTwentyRows: the help is composed for the
// smallest designed size, so at 60x20 -the standing chrome header and footer
// included, the overlay replacing only the body between them (0490)- no line
// passes the width and the frame keeps every row (0482).
func TestTUIHelpFitsSixtyColumnsAtTwentyRows(t *testing.T) {
	plainTUI(t)
	question := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")}

	m := newTUIModel(wizard())
	m = frameAfter(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
	m, _ = press(t, m, question)
	view := frameText(m.View())
	lines := strings.Split(view, "\n")
	for i, line := range lines {
		if n := frameLineWidth(line); n > 60 {
			t.Errorf("help line %d is %d cells, wider than 60: %q", i+1, n, line)
		}
	}
	if len(lines) > 20 {
		t.Errorf("the help draws %d lines at 20 rows, so its footer scrolls away:\n%s", len(lines), view)
	}
	if !strings.HasSuffix(view, "↑↓ elegir · enter abrir · q salir · ? ayuda") {
		t.Errorf("the help does not end with the standing chrome footer:\n%s", view)
	}
}
