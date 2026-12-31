package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/profile"
)

func TestTUIWalksTheRouterTable(t *testing.T) {
	for _, step := range tuiSteps {
		if _, ok := tuiRoutes[step]; !ok {
			t.Errorf("step %d has no row in the router table", step)
		}
	}

	m := newTUIModel(tuiState{Project: true, Clients: "both", Skills: "home", Voice: "novato"})
	var forward []tuiStep
	m.step = stepState
	for i := 0; i < len(tuiSteps); i++ {
		next := m.forwardStep()
		if next == m.step {
			break
		}
		m.step = next
		forward = append(forward, next)
	}
	if len(forward) == 0 || forward[len(forward)-1] != stepApply {
		t.Fatalf("forward = %v, want it to end on the apply screen", forward)
	}
	for _, skipped := range forward {
		if skipped == stepScope {
			t.Errorf("a project walked through the scope screen: %v", forward)
		}
	}

	forward = nil
	m = newTUIModel(tuiState{Project: false, Clients: "both", Skills: "home", Voice: "novato"})
	m.step = stepState
	for i := 0; i < len(tuiSteps); i++ {
		next := m.forwardStep()
		if next == m.step {
			break
		}
		m.step = next
		forward = append(forward, next)
	}
	if !slices.Contains(forward, stepScope) {
		t.Errorf("a folder that is not a project skipped the scope question: %v", forward)
	}
	if slices.Contains(forward, stepSkills) {
		t.Errorf("a machine-only setup asked which skills to install in the project: %v", forward)
	}

	m.step = stepApply
	for i := 0; i < len(tuiSteps); i++ {
		next := m.backStep()
		if next == m.step {
			break
		}
		m.step = next
	}
	if m.step != stepState {
		t.Errorf("walking back ended on step %d, want the first screen", m.step)
	}
}

// plainTUI makes the layer render without colour: a terminal that refuses
// escape codes still has to read, and the assertions below are about the words
// and the glyphs, not the bytes (0338).
func plainTUI(t *testing.T) {
	t.Helper()
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
}

// colouredTUI forces the profile a modern terminal reports, so a test can prove
// the layer actually styles a row instead of being a no-op (0338).
func colouredTUI(t *testing.T) {
	t.Helper()
	previous := lipgloss.ColorProfile()
	dark := lipgloss.HasDarkBackground()
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	t.Cleanup(func() {
		lipgloss.SetColorProfile(previous)
		lipgloss.SetHasDarkBackground(dark)
	})
}

// TestTUIEveryScreenDrawsTheCursorAsAGlyph: the hub, a choice screen and the
// models section mark the cursor with the layer's glyph instead of composing a
// raw "> " row, and exactly one row carries it (0338).
func TestTUIEveryScreenDrawsTheCursorAsAGlyph(t *testing.T) {
	plainTUI(t)

	hub := newTUIModel(wizard()).View()
	choice := newTUIModel(wizard())
	choice.step = stepClients
	models := toModels(t, newTUIModel(wizard())).View()

	for name, view := range map[string]string{"hub": hub, "choice": choice.View(), "models": models} {
		if !strings.Contains(view, cursorGlyph) {
			t.Errorf("the %s does not draw the cursor glyph %q:\n%s", name, cursorGlyph, view)
		}
		if strings.Contains(view, "> ") {
			t.Errorf("the %s still composes a raw \"> \" row:\n%s", name, view)
		}
		if got := strings.Count(view, cursorGlyph); got != 1 {
			t.Errorf("the %s draws the cursor %d times, want one:\n%s", name, got, view)
		}
	}
}

// TestTUISelectedRowIsStyledNotJustMarked: under colour the selected row is
// actually styled and the unselected one stays plain, so the layer cannot
// silently become a no-op; with colour refused both keep the label column (0338).
func TestTUISelectedRowIsStyledNotJustMarked(t *testing.T) {
	colouredTUI(t)
	selected := tuiLook.row(true, "opciones")
	plain := tuiLook.row(false, "opciones")

	if selected == plain {
		t.Fatalf("the selected row renders like an unselected one: %q", selected)
	}
	if !strings.Contains(selected, "\x1b[") {
		t.Errorf("the selected row carries no colour: %q", selected)
	}
	if strings.Contains(plain, "\x1b[") {
		t.Errorf("the unselected row is styled: %q", plain)
	}
	selectedCol := lipgloss.Width(selected[:strings.Index(selected, "opciones")])
	plainCol := lipgloss.Width(plain[:strings.Index(plain, "opciones")])
	if selectedCol != plainCol {
		t.Errorf("the label column moves: column %d vs %d", selectedCol, plainCol)
	}
}

// TestTUINoticesCarryTheirMarkers: a file that could not be read is a warning
// with a "!" and a refused value is a failure with a "×", each on its own line
// and outside the plain body voice (0338).
func TestTUINoticesCarryTheirMarkers(t *testing.T) {
	plainTUI(t)

	in := wizard()
	in.ClientModelErrs = map[string]string{persona.SelectionClaude: "no se pudo leer ~/.claude/settings.json"}
	m := toModels(t, newTUIModel(in))
	m, _ = press(t, m, downKey) // verifier -> opencode
	m, _ = press(t, m, downKey) // opencode -> claude
	if view := m.View(); !strings.Contains(view, "! no se pudo leer") {
		t.Errorf("the unreadable file is not a warning notice:\n%s", view)
	}

	lens := toReview(t, newTUIModel(wizard()))
	lens, _ = press(t, lens, downKey) // modo -> risk
	lens, _ = press(t, lens, enterKey)
	lens = typeModel(t, lens, "a b")
	lens, _ = press(t, lens, enterKey)
	if view := lens.View(); !strings.Contains(view, "× "+modelRefusal) {
		t.Errorf("the refusal is not a failure notice:\n%s", view)
	}
}

// TestTUINoticeTonesAreDistinct: the warning and the failure are different
// colours, so two states the eye must tell apart cannot collapse into one (0338).
func TestTUINoticeTonesAreDistinct(t *testing.T) {
	colouredTUI(t)

	if got := tuiLook.warning.Render("x"); got == tuiLook.failure.Render("x") {
		t.Errorf("warning and failure render the same: %q", got)
	}
	for name, line := range map[string]string{
		"warning": tuiLook.warningLine("falta un modelo"),
		"failure": tuiLook.failureLine("no se pudo leer"),
	} {
		if !strings.Contains(line, "\x1b[") {
			t.Errorf("the %s notice carries no colour: %q", name, line)
		}
	}
	if !strings.Contains(tuiLook.warningLine("falta un modelo"), "! falta un modelo") {
		t.Error("the warning does not carry its marker")
	}
	if !strings.Contains(tuiLook.failureLine("no se pudo leer"), "× no se pudo leer") {
		t.Error("the failure does not carry its marker")
	}
}

// TestTUINoModelReadsAsAWarning: an empty model is a notice, not the same voice
// as a value that exists (0338).
func TestTUINoModelReadsAsAWarning(t *testing.T) {
	colouredTUI(t)
	view := toModels(t, newTUIModel(wizard())).View()
	if !strings.Contains(view, tuiLook.warning.Render("(ninguno)")) {
		t.Errorf("the missing model is not toned as a notice:\n%q", view)
	}
}

// TestTUITheCheckSeverityIsNamedFixedAndMuted: a check's severity is the
// project's declared gate, so no key in this screen can change it. It is drawn
// muted -never in the value style the editable fields carry- and it names its
// reason in text, so fixed and editable never differ by colour alone (0482).
func TestTUITheCheckSeverityIsNamedFixedAndMuted(t *testing.T) {
	colouredTUI(t)

	const fixed = "severity CRITICAL · fijo"
	m := toChecks(t, newTUIModel(checkedState()))
	view := m.View()
	if text := frameText(view); !strings.Contains(text, fixed) {
		t.Errorf("the severity does not name why it cannot be touched %q:\n%s", fixed, text)
	}
	if !strings.Contains(view, tuiLook.factLabel.Render(fixed)) {
		t.Errorf("the severity is not drawn muted:\n%q", view)
	}
	if strings.Contains(view, tuiLook.value.Render(fixed)) {
		t.Errorf("the severity is drawn like an editable value:\n%q", view)
	}

	// At sixty columns the reason survives and no line passes the width: the
	// name's truncation budget already pays for the severity text (0482).
	narrow := frameAfter(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
	for i, line := range strings.Split(frameText(narrow.View()), "\n") {
		if n := lipgloss.Width(line); n > 60 {
			t.Errorf("narrow line %d is %d cells, wider than 60: %q", i+1, n, line)
		}
	}
	if text := frameText(narrow.View()); !strings.Contains(text, fixed) {
		t.Errorf("the narrow frame lost the severity's reason %q:\n%s", fixed, text)
	}

	// There is still no severity field to land on: the cursor walks the three
	// editable fields and stops at the last one.
	m, _ = press(t, m, enterKey) // open the check's fields
	for i := 0; i < checkFieldCount; i++ {
		m, _ = press(t, m, downKey)
	}
	if m.checkField != checkFieldCount-1 {
		t.Errorf("checkField after walking past the end = %d, want the last editable field %d", m.checkField, checkFieldCount-1)
	}
}

// TestTUIEveryScreenPutsItsKeysInTheSameHelpLine: every screen ends with the
// footer the layer renders, so the keys are one piece of the design and not a
// sentence each screen invents (0338).
func TestTUIEveryScreenPutsItsKeysInTheSameHelpLine(t *testing.T) {
	plainTUI(t)

	type screen struct {
		name string
		view string
		keys string
	}
	screens := []screen{
		{"hub", newTUIModel(wizard()).View(), "↑↓ elegir · enter abrir · q salir · ? ayuda"},
		{"summary", toSummary(t, newTUIModel(wizard())).View(), "enter aplicar · q salir · ? ayuda"},
	}
	choice := newTUIModel(wizard())
	choice.step = stepClients
	screens = append(screens, screen{"choice", choice.View(), "↑↓ elegir · enter seguir · esc volver · q salir · ? ayuda"})
	screens = append(screens, screen{"review", toReview(t, newTUIModel(wizard())).View(), "enter elegir · tab seguir · esc volver · q salir · ? ayuda"})
	screens = append(screens, screen{"models", toModels(t, newTUIModel(wizard())).View(), "enter cambiar · esc volver · al aplicar · ? ayuda"})

	profile := newTUIModel(wizard())
	profile.menu = 1
	profile = advance(t, profile)
	screens = append(screens, screen{"profile", profile.View(), "↑↓ elegir · enter cambiar · esc volver · q salir · ? ayuda"})

	apply := newTUIModel(wizard())
	apply.step = stepApply
	screens = append(screens, screen{"apply", apply.View(), "q salir · ? ayuda"})

	for _, s := range screens {
		if want := tuiLook.helpLine(s.keys); !strings.HasSuffix(s.view, want) {
			t.Errorf("the %s does not end with the layer's help line:\nwant suffix %q\ngot:\n%s", s.name, want, s.view)
		}
	}
}

// TestTUIFooterFollowsTheOpenControl: while a picker or an editor owns the keys,
// the footer names that control's keys; closing it returns the section's own
// footer. The three sections share one state-driven decision, so a given state
// renders the same bytes wherever the control appears (0343).
func TestTUIFooterFollowsTheOpenControl(t *testing.T) {
	plainTUI(t)

	const (
		profileKeys = "↑↓ elegir · enter cambiar · esc volver · q salir · ? ayuda"
		sectionKeys = "enter cambiar · esc volver · al aplicar · ? ayuda"
		pickerKeys  = "↑↓ elegir · enter cambiar · esc volver · ? ayuda"
		// The model picker filters as its keys are typed, so its footer names
		// the filter keys instead of the profile picker's (0481).
		modelPickerKeys = "escribir filtra · ↑↓ · enter · ctrl+u limpia · esc"
		editorKeys      = "escribir · enter cambiar · esc volver"
	)

	assertFooter := func(name, view, want string) {
		t.Helper()
		if got := tuiLook.helpLine(want); !strings.HasSuffix(view, got) {
			t.Errorf("%s footer:\nwant suffix %q\ngot:\n%s", name, got, view)
		}
	}

	// Profile: the value picker opens under a row and esc closes it.
	profile := newTUIModel(wizard())
	profile.menu = 1
	profile = advance(t, profile)
	assertFooter("profile default", profile.View(), profileKeys)
	picking := profile
	picking.picking = true
	assertFooter("profile picker", picking.View(), pickerKeys)
	picking.picking = false
	assertFooter("profile restored", picking.View(), profileKeys)

	// Models: the host list opens the picker; the manual entry opens the editor.
	models := toModels(t, newTUIModel(wizard()))
	assertFooter("models default", models.View(), sectionKeys)
	modelPick := models
	modelPick.pickingModel = true
	assertFooter("models picker", modelPick.View(), modelPickerKeys)
	modelPick.pickingModel = false
	assertFooter("models picker restored", modelPick.View(), sectionKeys)
	modelEdit := models
	modelEdit.editing = true
	assertFooter("models editor", modelEdit.View(), editorKeys)
	modelEdit.editing = false
	assertFooter("models editor restored", modelEdit.View(), sectionKeys)

	// Limits: the number editor opens under a row and esc closes it.
	limits := toLimits(t, newTUIModel(limitedState()))
	assertFooter("limits default", limits.View(), sectionKeys)
	editing := limits
	editing.editing = true
	assertFooter("limits editor", editing.View(), editorKeys)
	editing.editing = false
	assertFooter("limits restored", editing.View(), sectionKeys)
}

// TestTUIWindowMathAnswersEveryEdge: the window is arithmetic, not state, so it
// answers every corner -an empty list, a cursor outside it, a maximum of zero, a
// list exactly as long as the window- without panicking, and the cursor that
// exists is always inside the slice it returns (0338).
func TestTUIWindowMathAnswersEveryEdge(t *testing.T) {
	cases := []struct {
		name                    string
		cursor, length, maxRows int
		want                    tuiWindow
	}{
		{"empty list", 0, 0, 8, tuiWindow{}},
		{"empty list, maximum zero", 0, 0, 0, tuiWindow{}},
		{"maximum zero still shows one row", 3, 10, 0, tuiWindow{start: 3, end: 4, above: true, below: true}},
		{"cursor before the list", -4, 10, 8, tuiWindow{start: 0, end: 8, below: true}},
		{"cursor after the list", 99, 10, 8, tuiWindow{start: 2, end: 10, above: true}},
		{"exactly as long as the window", 0, 8, 8, tuiWindow{start: 0, end: 8}},
		{"exactly as long, cursor at the end", 7, 8, 8, tuiWindow{start: 0, end: 8}},
		{"cursor at the top", 0, 12, 5, tuiWindow{start: 0, end: 5, below: true}},
		{"cursor just past the window", 5, 12, 5, tuiWindow{start: 1, end: 6, above: true, below: true}},
		{"cursor at the bottom", 11, 12, 5, tuiWindow{start: 7, end: 12, above: true}},
	}

	for _, c := range cases {
		got := windowFor(c.cursor, c.length, c.maxRows)
		if got != c.want {
			t.Errorf("%s: windowFor(%d, %d, %d) = %+v, want %+v",
				c.name, c.cursor, c.length, c.maxRows, got, c.want)
		}
		// The guarantee that matters to the screen: when there is a row at all,
		// the cursor that exists is drawn.
		if c.length > 0 {
			cursor := clamp(c.cursor, c.length)
			if cursor < got.start || cursor >= got.end {
				t.Errorf("%s: cursor %d falls outside the window [%d,%d)", c.name, cursor, got.start, got.end)
			}
		}
	}
}

// TestTUILongListSaysWhatIsHidden: a windowed list draws the rows it keeps and
// says in the muted voice that more waits above or below, while the selected row
// stays on screen (0338).
func TestTUILongListSaysWhatIsHidden(t *testing.T) {
	plainTUI(t)

	const length, maxRows, cursor = 12, 5, 6
	view := tuiLook.windowLines(windowFor(cursor, length, maxRows), func(i int) string {
		return tuiLook.row(i == cursor, fmt.Sprintf("fila-%02d", i))
	})

	for _, want := range []string{"↑ más", "↓ más", "fila-06"} {
		if !strings.Contains(view, want) {
			t.Errorf("the clipped list does not show %q:\n%s", want, view)
		}
	}
	for _, hidden := range []string{"fila-00", "fila-01", "fila-11"} {
		if strings.Contains(view, hidden) {
			t.Errorf("the clipped list draws the hidden row %q:\n%s", hidden, view)
		}
	}
	if got := strings.Count(view, cursorGlyph); got != 1 {
		t.Errorf("the cursor glyph appears %d times, want the selected row once:\n%s", got, view)
	}
}

// TestTUIClippingMarksUseTheMutedTone: the marks are the layer's quiet voice,
// not the plain body and not a notice, so they never compete with a row (0338).
func TestTUIClippingMarksUseTheMutedTone(t *testing.T) {
	colouredTUI(t)

	view := tuiLook.windowLines(windowFor(6, 12, 5), func(i int) string {
		return tuiLook.row(i == 6, fmt.Sprintf("fila-%02d", i))
	})
	for _, mark := range []string{clipAbove, clipBelow} {
		if !strings.Contains(view, tuiLook.subtitle.Render(mark)) {
			t.Errorf("the clipping mark %q does not carry the muted tone:\n%q", mark, view)
		}
	}
}

// TestTUIShortListIsUnchanged: the window is the one thing a person should not
// notice. A list that fits draws exactly the bytes T1 drew, with no mark (0338).
func TestTUIShortListIsUnchanged(t *testing.T) {
	plainTUI(t)

	m := newTUIModel(wizard())
	m.step = stepClients
	want := "odachi 9.9.9 · Clientes\n\n" +
		"  › todos (opencode, claude, commandcode y antigravity)\n" +
		"    opencode\n" +
		"    claude\n" +
		"    commandcode\n" +
		"    antigravity\n" +
		"\n  ↑↓ elegir · enter seguir · esc volver · q salir · ? ayuda\n"
	if got := m.View(); got != want {
		t.Errorf("the short list changed:\nwant %q\ngot  %q", want, got)
	}
	if strings.Contains(m.View(), "más") {
		t.Errorf("a list that fits draws a clipping mark:\n%s", m.View())
	}
}

// axesForTest is a profile long enough to scroll: the shipped profiles have six
// axes, but the screen must not depend on that being short (0338).
func axesForTest(count int) []profile.Axis {
	axes := make([]profile.Axis, count)
	for i := range axes {
		axes[i] = profile.Axis{
			Name:    fmt.Sprintf("eje-%02d", i),
			Allowed: []string{"a", "b"},
			Value:   "a",
		}
	}
	return axes
}

// TestTUILongProfileKeepsTheCursorVisible: the profile axes go through the
// window too, and the keys move the cursor exactly as before -only what is drawn
// changes (0338).
func TestTUILongProfileKeepsTheCursorVisible(t *testing.T) {
	plainTUI(t)

	in := wizard()
	in.Axes = axesForTest(12)
	m := newTUIModel(in)
	m.step = stepProfile

	for i := 0; i < 10; i++ {
		m, _ = press(t, m, downKey)
	}
	if m.profileCursor != 10 {
		t.Fatalf("profileCursor after 10 downs = %d, want 10", m.profileCursor)
	}
	view := m.View()
	for _, want := range []string{"↑ más", "↓ más", "eje-10"} {
		if !strings.Contains(view, want) {
			t.Errorf("the scrolled profile does not show %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "eje-00") {
		t.Errorf("the scrolled profile draws a row hidden above:\n%s", view)
	}
	if got := strings.Count(view, cursorGlyph); got != 1 {
		t.Errorf("the cursor glyph appears %d times, want one:\n%s", got, view)
	}

	for i := 0; i < 5; i++ {
		m, _ = press(t, m, upKey)
	}
	if m.profileCursor != 5 {
		t.Fatalf("profileCursor after 5 ups = %d, want 5", m.profileCursor)
	}
	if view := m.View(); !strings.Contains(view, "eje-05") {
		t.Errorf("the selected row after scrolling back is not drawn:\n%s", view)
	}
}

// TestTUIValuePickerScrollsItsOwnWindow: the picker under an axis is a list of
// its own, and its window follows the pick cursor without hiding it (0338).
func TestTUIValuePickerScrollsItsOwnWindow(t *testing.T) {
	plainTUI(t)

	allowed := make([]string, 12)
	for i := range allowed {
		allowed[i] = fmt.Sprintf("valor-%02d", i)
	}
	in := wizard()
	in.Axes = []profile.Axis{{Name: "matiz", Allowed: allowed, Value: allowed[0]}}
	m := newTUIModel(in)
	m.step = stepProfile

	m, _ = press(t, m, enterKey) // open the picker
	if !m.picking {
		t.Fatal("enter on an axis did not open its picker")
	}
	for i := 0; i < 10; i++ {
		m, _ = press(t, m, downKey)
	}
	if m.pickCursor != 10 {
		t.Fatalf("pickCursor = %d, want 10", m.pickCursor)
	}

	view := m.View()
	if !strings.Contains(view, "    › valor-10\n") {
		t.Errorf("the scrolled picker does not draw its selected value:\n%s", view)
	}
	for _, want := range []string{"↑ más", "↓ más"} {
		if !strings.Contains(view, want) {
			t.Errorf("the scrolled picker does not show %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "      valor-00\n") {
		t.Errorf("the scrolled picker draws a value hidden above:\n%s", view)
	}
}

// openModelsSection opens the models section the way a key does, so the test
// receives the command the wizard returns: the probe is fired from the screen that
// shows the rows, never from Init, and a test proves it by running that command
// itself (0338).
func openModelsSection(t *testing.T, m tuiModel) (tuiModel, tea.Cmd) {
	t.Helper()
	m.menu = 2
	next, cmd := rawPress(t, m, enterKey)
	if next.step != stepModels {
		t.Fatalf("step = %d, want the models section", next.step)
	}
	return next, cmd
}

// deliver runs a command and hands its message back to the model, which is the
// step the tea runtime takes between a key and the next frame (0338).
func deliver(t *testing.T, m tuiModel, cmd tea.Cmd) tuiModel {
	t.Helper()
	if cmd == nil {
		t.Fatal("cmd = nil, want the probe's command")
	}
	next, _ := m.Update(cmd())
	got, ok := next.(tuiModel)
	if !ok {
		t.Fatalf("Update returned %T, want tuiModel", next)
	}
	return got
}

// TestTUITheVerifierRowOffersTheHostsList: entering the verifier's row opens the
// catalog the host answered with the value in force marked and selected, and the
// count in the muted voice so the list reads as the host's and not the screen's
// invention (0338).
func TestTUITheVerifierRowOffersTheHostsList(t *testing.T) {
	plainTUI(t)

	in := wizard()
	in.Verify = "b/two"
	m := newTUIModel(in)
	m.run = &fakeRun{catalog: []string{"a/one", "b/two", "c/three"}, catalogOK: true}
	m, cmd := openModelsSection(t, m)

	if view := m.View(); !strings.Contains(view, tuiLook.mutedLine("detectando…")) {
		t.Errorf("the screen does not say the probe is in flight in the muted voice:\n%q", view)
	}
	if m.pickingModel || m.editing {
		t.Fatalf("picking = %v editing = %v, want the rows readable while the probe runs", m.pickingModel, m.editing)
	}

	m = deliver(t, m, cmd)
	m, _ = press(t, m, enterKey)

	if !m.pickingModel {
		t.Fatal("pickingModel = false, want the host's list open")
	}
	view := m.View()
	for _, want := range []string{"    › b/two\n", "a/one", "c/three", "escribir a mano"} {
		if !strings.Contains(view, want) {
			t.Errorf("the picker does not carry %q:\n%s", want, view)
		}
	}
	if !strings.Contains(view, tuiLook.mutedLine("3 modelos")) {
		t.Errorf("the count is not in the muted voice:\n%q", view)
	}
}

// TestTUIEnterKeepsThePickedModelWithoutTyping: the down arrow moves the
// picker, enter keeps the entry in the section's pending map, and the apply
// writes it through the verb that owns the file -no keystroke of the
// identifier ever happens; j and k are filter text since 0481, so the arrows
// alone navigate (0337, 0338, 0481).
func TestTUIEnterKeepsThePickedModelWithoutTyping(t *testing.T) {
	in := wizard()
	in.Verify = "a/one"
	m := newTUIModel(in)
	run := &fakeRun{catalog: []string{"a/one", "b/two"}, catalogOK: true}
	m.run = run
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)

	m, _ = press(t, m, enterKey)
	if !m.pickingModel {
		t.Fatal("the verifier's row did not open the list")
	}
	m, _ = press(t, m, downKey)
	m, _ = press(t, m, enterKey)

	if m.pickingModel || m.editing {
		t.Fatalf("picking = %v editing = %v, want both closed", m.pickingModel, m.editing)
	}
	if got := m.modelPending[modelVerifier]; got != "b/two" {
		t.Fatalf("pending = %q, want the picked entry", got)
	}
	if !strings.Contains(m.View(), "b/two") {
		t.Errorf("the row does not show the picked entry:\n%s", m.View())
	}

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if run.verify != "b/two" {
		t.Fatalf("verify = %q, want the picked model", run.verify)
	}
}

// TestTUIEscLeavesThePickerAsItWas: esc closes the list and leaves the row with
// the value it had, with nothing pending -the picker writes nothing until enter
// (0338).
func TestTUIEscLeavesThePickerAsItWas(t *testing.T) {
	plainTUI(t)

	in := wizard()
	in.Verify = "a/one"
	m := newTUIModel(in)
	m.run = &fakeRun{catalog: []string{"a/one", "b/two"}, catalogOK: true}
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)

	m, _ = press(t, m, enterKey)
	m, _ = press(t, m, upKey)
	m, _ = press(t, m, downKey)
	m, _ = press(t, m, escKey)

	if m.pickingModel || m.editing {
		t.Fatalf("picking = %v editing = %v, want both closed", m.pickingModel, m.editing)
	}
	if _, ok := m.modelPending[modelVerifier]; ok {
		t.Fatalf("pending = %v, want nothing kept", m.modelPending)
	}
	view := m.View()
	if !strings.Contains(view, "a/one") {
		t.Errorf("the row lost the value in force:\n%s", view)
	}
	if strings.Contains(view, "escribir a mano") {
		t.Errorf("esc left the list on the screen:\n%s", view)
	}
}

// TestTUITheHostIsAskedOncePerRun: the catalog costs one process, so a second
// visit finds the answer the first asked for instead of spawning again (0338).
func TestTUITheHostIsAskedOncePerRun(t *testing.T) {
	run := &fakeRun{catalog: []string{"a/one"}, catalogOK: true}
	m := newTUIModel(wizard())
	m.run = run
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)

	m, _ = press(t, m, escKey)
	m, again := openModelsSection(t, m)
	if again != nil {
		t.Fatal("the second visit fired the probe again")
	}
	if run.catalogCalls != 1 {
		t.Fatalf("catalogCalls = %d, want one", run.catalogCalls)
	}
	m, _ = press(t, m, enterKey)
	if !m.pickingModel {
		t.Fatal("the second visit lost the list the first one asked for")
	}
}

// TestTUIAFailedProbeLeavesTheEditorAsTheDoor: a host that cannot answer is
// remembered as unable, the picker is not offered, and enter goes straight to the
// line editor the section already had -without retrying on every keystroke (0338).
func TestTUIAFailedProbeLeavesTheEditorAsTheDoor(t *testing.T) {
	run := &fakeRun{catalogOK: false}
	m := newTUIModel(wizard())
	m.run = run
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)

	m, _ = press(t, m, enterKey)
	if m.pickingModel {
		t.Fatal("the picker was offered without a catalog")
	}
	if !m.editing {
		t.Fatal("editing = false, want the line editor")
	}

	m, _ = press(t, m, escKey) // the editor
	m, _ = press(t, m, escKey) // the section
	if _, again := openModelsSection(t, m); again != nil {
		t.Error("the failed probe was retried")
	}
	if run.catalogCalls != 1 {
		t.Errorf("catalogCalls = %d, want one", run.catalogCalls)
	}
}

// TestTUITheFailedProbeIsExplainedAndStillWrites: a host that cannot answer is a
// warning sentence on the screen, not a silent empty picker; enter still opens the
// editor, a value that is not an identifier is still refused, and a value that is
// typed still reaches the apply -the failure explains a list, it does not block the
// verb (0338).
