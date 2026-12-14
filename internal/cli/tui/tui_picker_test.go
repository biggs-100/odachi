package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/review"
)

func TestTUITheFailedProbeIsExplainedAndStillWrites(t *testing.T) {
	plainTUI(t)

	run := &fakeRun{catalogOK: false}
	m := newTUIModel(wizard())
	m.run = run
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)

	if m.probe != catalogFailed {
		t.Fatalf("probe = %d, want the failed state", m.probe)
	}
	view := m.View()
	if !strings.Contains(view, tuiLook.warningLine(catalogFailedNote)) {
		t.Errorf("the screen does not explain the failed probe in the warning tone:\n%s", view)
	}
	if strings.Contains(view, catalogEmptyNote) {
		t.Errorf("a failed probe reads as an empty answer:\n%s", view)
	}
	for _, claim := range []string{tuiLook.mutedLine("0 modelos"), tuiLook.mutedLine("1 modelo")} {
		if strings.Contains(view, claim) {
			t.Errorf("the failed screen claims a count %q:\n%s", claim, view)
		}
	}

	m, _ = press(t, m, enterKey)
	if m.pickingModel || !m.editing {
		t.Fatalf("picking = %v editing = %v, want the editor as the door", m.pickingModel, m.editing)
	}

	m.buffer = "open code"
	m, _ = press(t, m, enterKey)
	if m.editErr != modelRefusal || !m.editing {
		t.Fatalf("editErr = %q editing = %v, want the refusal to keep the editor open", m.editErr, m.editing)
	}

	m.buffer = "a/one"
	m, _ = press(t, m, enterKey)
	if m.editing {
		t.Fatal("the editor stayed open after a valid value")
	}
	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if run.verify != "a/one" {
		t.Fatalf("verify = %q, want the typed model written by the apply", run.verify)
	}
	if run.catalogCalls != 1 {
		t.Errorf("catalogCalls = %d, want the probe to stay at one", run.catalogCalls)
	}
}

// TestTUIAnEmptyCatalogIsAnAnswerAndNotAFailure: "the host named nothing" and
// "the host could not be asked" are different facts, so they get different
// sentences; either way the editor stays the door and the value the file carries
// is still on its row (0338).
func TestTUIAnEmptyCatalogIsAnAnswerAndNotAFailure(t *testing.T) {
	plainTUI(t)

	in := wizard()
	in.Verify = "a/one" // a row may keep a model the host does not list
	run := &fakeRun{catalogOK: true}
	m := newTUIModel(in)
	m.run = run
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)

	if m.probe != catalogReady {
		t.Fatalf("probe = %d, want the host's empty answer remembered as ready", m.probe)
	}
	if catalogEmptyNote == catalogFailedNote {
		t.Fatal("the two probe questions share one sentence")
	}
	view := m.View()
	if !strings.Contains(view, tuiLook.warningLine(catalogEmptyNote)) {
		t.Errorf("the screen does not explain the empty answer in the warning tone:\n%s", view)
	}
	if strings.Contains(view, catalogFailedNote) {
		t.Errorf("an empty answer reads as a failed probe:\n%s", view)
	}
	if !strings.Contains(view, "a/one") {
		t.Errorf("the row lost the value the file carries:\n%s", view)
	}

	m, _ = press(t, m, enterKey)
	if m.pickingModel || !m.editing {
		t.Fatalf("picking = %v editing = %v, want the editor as the door", m.pickingModel, m.editing)
	}
}

// TestTUIAClaudeRowShowsTheAliasesAndNeverTheOpenCodeCatalog: the probe answers
// OpenCode's catalogue, and a Claude row would be naming models that client does
// not serve. It opens Claude Code's declared aliases plus the manual door, and the
// muted note says what those names are; the OpenCode row keeps the host's list
// because that client is the host the probe asks (0338).
func TestTUIAClaudeRowShowsTheAliasesAndNeverTheOpenCodeCatalog(t *testing.T) {
	plainTUI(t)

	run := &fakeRun{catalog: []string{"opencode-go/x", "b/two"}, catalogOK: true}
	in := wizard()
	in.ClientModels = map[string]string{persona.SelectionClaude: "claude-sonnet-4-5-20250929"}
	m := newTUIModel(in)
	m.run = run
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)

	// The OpenCode row belongs to the host the probe asks, so it keeps its list.
	m, _ = press(t, m, downKey)
	m, _ = press(t, m, enterKey)
	if !m.pickingModel || !strings.Contains(m.View(), "opencode-go/x") {
		t.Fatalf("the OpenCode row did not show the host's list:\n%s", m.View())
	}
	m, _ = press(t, m, escKey)

	// The Claude row is another client: its list is the three declared aliases.
	m, _ = press(t, m, downKey)
	m, _ = press(t, m, enterKey)
	if !m.pickingModel {
		t.Fatal("the Claude row did not open its declared list")
	}
	view := m.View()
	for _, alias := range claudeModelAliases {
		if !strings.Contains(view, alias) {
			t.Errorf("the Claude list does not carry the alias %q:\n%s", alias, view)
		}
	}
	if strings.Contains(view, "opencode-go/x") || strings.Contains(view, "b/two") {
		t.Errorf("the Claude list shows the OpenCode catalogue:\n%s", view)
	}
	if !strings.Contains(view, tuiLook.mutedLine(claudeAliasNote)) {
		t.Errorf("the Claude list does not say the names are aliases:\n%s", view)
	}
	if !strings.Contains(view, "escribir a mano") {
		t.Errorf("the Claude list lost the manual door:\n%s", view)
	}
	if !strings.Contains(view, "    › claude-sonnet-4-5-20250929\n") {
		t.Errorf("the value in force is not the selected row:\n%s", view)
	}

	// The last row is the way to type a full identifier, and it reaches the editor.
	for i := 0; i < len(m.modelChoices(m.pickedValue()))-1; i++ {
		m, _ = press(t, m, downKey)
	}
	m, _ = press(t, m, enterKey)
	if m.pickingModel || !m.editing {
		t.Fatalf("picking = %v editing = %v, want the manual door to open the editor", m.pickingModel, m.editing)
	}
	m.buffer = "sonnet"
	m, _ = press(t, m, enterKey)
	if got := m.modelPending[persona.SelectionClaude]; got != "sonnet" {
		t.Fatalf("pending = %q, want the alias typed by hand", got)
	}
}

// TestTUIAModelTheHostStoppedListingIsItsOwnRow: a project may name a model the
// host no longer serves, so the picker shows it first and selects it instead of
// hiding the value in force behind an entry nobody chose (0338).
func TestTUIAModelTheHostStoppedListingIsItsOwnRow(t *testing.T) {
	in := wizard()
	in.Verify = "gone/model"
	m := newTUIModel(in)
	m.run = &fakeRun{catalog: []string{"a/one"}, catalogOK: true}
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)
	m, _ = press(t, m, enterKey)

	view := m.View()
	if !strings.Contains(view, "    › gone/model\n") {
		t.Errorf("the value the host does not list is not the selected row:\n%s", view)
	}
	if !strings.Contains(view, tuiLook.mutedLine("1 modelo")) {
		t.Errorf("the count does not read as one model:\n%q", view)
	}
}

// TestTUIEscribirAManoOpensTheEditor: the picker's last row is the door out of the
// list, and it opens the line editor with the value in force in it, refusal
// included (0338).
func TestTUIEscribirAManoOpensTheEditor(t *testing.T) {
	in := wizard()
	in.Verify = "a/one"
	m := newTUIModel(in)
	m.run = &fakeRun{catalog: []string{"a/one", "b/two"}, catalogOK: true}
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)

	m, _ = press(t, m, enterKey) // the verifier row
	for i := 0; i < len(m.modelChoices("a/one"))-1; i++ {
		m, _ = press(t, m, downKey)
	}
	if !m.pickingModel {
		t.Fatal("the walk through the list closed the picker")
	}
	m, _ = press(t, m, enterKey)

	if m.pickingModel || !m.editing {
		t.Fatalf("picking = %v editing = %v, want the line editor", m.pickingModel, m.editing)
	}
	if m.buffer != "a/one" {
		t.Fatalf("buffer = %q, want the value in force", m.buffer)
	}

	m = typeModel(t, m, "#fast")
	m, _ = press(t, m, enterKey)
	if got := m.modelPending[modelVerifier]; got != "a/one#fast" {
		t.Fatalf("pending = %q, want the typed value", got)
	}
}

// TestTUILongModelListWindows: the picker is a list like every other one, so a
// catalog of forty draws a window with its marks, not forty rows, and the selected
// entry stays on screen (0338).
func TestTUILongModelListWindows(t *testing.T) {
	plainTUI(t)

	catalog := make([]string, 40)
	for i := range catalog {
		catalog[i] = fmt.Sprintf("host/model-%02d", i)
	}
	in := wizard()
	in.Verify = catalog[39]
	m := newTUIModel(in)
	m.run = &fakeRun{catalog: catalog, catalogOK: true}
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)
	m, _ = press(t, m, enterKey)

	view := m.View()
	for _, want := range []string{"↑ más", "host/model-39", "40 modelos"} {
		if !strings.Contains(view, want) {
			t.Errorf("the windowed picker does not show %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "host/model-00") {
		t.Errorf("the picker drew an entry hidden above its window:\n%s", view)
	}
	// One cursor, and it belongs to the list: the row that opened it drops its
	// glyph so the keys have a single owner (0338).
	if got := strings.Count(view, cursorGlyph); got != 1 {
		t.Errorf("the cursor glyph appears %d times, want only the picker's entry:\n%s", got, view)
	}
}

// TestTUITheLensRowOffersTheHostsList: the review screen's lens rows open the same
// picker, and a chosen entry lands in the lens table the apply writes -the editor
// stays as the door for a value nobody lists (0338).
func TestTUITheLensRowOffersTheHostsList(t *testing.T) {
	in := wizard()
	in.Models = map[string]string{"risk": "a/one"}
	m := newTUIModel(in)
	m.run = &fakeRun{catalog: []string{"a/one", "b/two"}, catalogOK: true}

	var cmd tea.Cmd
	for i := 0; i < 4; i++ {
		m, cmd = press(t, m, enterKey)
	}
	if m.step != stepReview {
		t.Fatalf("step = %d, want the review screen", m.step)
	}
	m = deliver(t, m, cmd)

	m, _ = press(t, m, downKey) // modo -> risk
	m, _ = press(t, m, enterKey)
	if !m.pickingModel {
		t.Fatal("the lens row did not open the host's list")
	}
	m, _ = press(t, m, downKey) // a/one -> b/two; j is filter text since 0481
	m, _ = press(t, m, enterKey)

	if m.pickingModel || m.editing {
		t.Fatalf("picking = %v editing = %v, want both closed", m.pickingModel, m.editing)
	}
	if got := m.state.Models["risk"]; got != "b/two" {
		t.Fatalf("risk = %q, want the picked entry", got)
	}
}

// TestTUIRunnerCatalogAsksTheProbeFromTheProject: the wizard's catalog is the same
// bounded probe the review verb validates its lens table against, run from the
// folder the wizard configures (0338).
func TestTUIRunnerCatalogAsksTheProbeFromTheProject(t *testing.T) {
	var dir string
	r := newTUIRunner("proyecto")
	r.catalogFn = func(want string) ([]string, bool) {
		dir = want
		return []string{"a/one"}, true
	}

	models, ok := r.Catalog()
	if !ok || len(models) != 1 || models[0] != "a/one" {
		t.Fatalf("Catalog = %v %v, want the probe's answer", models, ok)
	}
	if dir != "proyecto" {
		t.Fatalf("probe dir = %q, want the folder the wizard configures", dir)
	}
}

// limitedState is a wizard state with the five scalars the section shows, so
// a row kept as it was compares equal to what the file carries (0342).
func limitedState() tuiState {
	in := wizard()
	in.MaxPromptKB = 120
	in.KeepVerdicts = 4
	in.KeepPrompts = 2
	in.CheckTimeout = 45
	in.LensTimeout = 1200
	return in
}

// frameAfter drives the model the way the keys do and hands it the answers a
// runtime would deliver, in order. A golden that waits for the machine measures
// the renderer's repaints, not the screen (0386).
func frameAfter(t *testing.T, m tuiModel, msgs ...tea.Msg) tuiModel {
	t.Helper()
	for _, msg := range msgs {
		next, _ := m.Update(msg)
		m = next.(tuiModel)
	}
	return m
}

// frameText is the frame as the eye reads it: no escape codes, and no trailing
// blank line standing in for the end of the screen (0342).
func frameText(view string) string {
	return strings.TrimRight(stripANSI(view), " \t\r\n")
}

// TestTheFrameEndsWithTheFooterAcrossNestedStates: every section draws its footer
// last, with the nested control open, and after it closes, and no line runs past
// the column budget. The frame is View() and not the terminal's stream: bubbletea
// repaints only the lines that changed, so a probe that answers late lands after
// the footer in the stream while the screen still puts it above (0343, 0386).
func TestTheFrameEndsWithTheFooterAcrossNestedStates(t *testing.T) {
	const (
		profileKeys = "↑↓ elegir · enter cambiar · esc volver · q salir · ? ayuda"
		sectionKeys = "enter cambiar · esc volver · al aplicar · ? ayuda"
		pickerKeys  = "↑↓ elegir · enter cambiar · esc volver · ? ayuda"
		editorKeys  = "escribir · enter cambiar · esc volver"
		checksKeys  = "enter editar · esc volver · al aplicar · ? ayuda"
		fieldKeys   = "↑↓ campo · enter editar · esc cerrar · ? ayuda"
	)
	cases := []struct {
		name        string
		downs       int
		state       tuiState
		defaultKeys string
		nestedKeys  string
	}{
		{"profile picker", 1, limitedState(), profileKeys, pickerKeys},
		{"models editor", 2, limitedState(), sectionKeys, editorKeys},
		{"limits editor", 3, limitedState(), sectionKeys, editorKeys},
		{"checks fields", 4, checkedState(), checksKeys, fieldKeys},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := newTUIModel(c.state)
			m.run = &fakeRun{}
			msgs := make([]tea.Msg, 0, c.downs+2)
			for i := 0; i < c.downs; i++ {
				msgs = append(msgs, tea.KeyMsg{Type: tea.KeyDown})
			}
			msgs = append(msgs, tea.KeyMsg{Type: tea.KeyEnter})
			// The host's answer arrives as a message, the way the runtime delivers
			// it: the screen never waits for a process in a golden (0386).
			msgs = append(msgs, catalogMsg{})
			m = frameAfter(t, m, msgs...)

			if view := frameText(m.View()); !strings.HasSuffix(view, c.defaultKeys) {
				t.Fatalf("the section's frame does not end with its footer:\n%s", view)
			}

			m = frameAfter(t, m, tea.KeyMsg{Type: tea.KeyEnter})
			nested := frameText(m.View())
			if !strings.HasSuffix(nested, c.nestedKeys) {
				t.Fatalf("the frame with the control open does not end with its keys:\n%s", nested)
			}
			if strings.HasSuffix(nested, c.defaultKeys) {
				t.Errorf("the frame with the control open still ends with the section footer:\n%s", nested)
			}

			m = frameAfter(t, m, tea.KeyMsg{Type: tea.KeyEsc})
			restored := frameText(m.View())
			if !strings.HasSuffix(restored, c.defaultKeys) {
				t.Fatalf("closing the control did not restore the section footer:\n%s", restored)
			}
		})
	}
}

// menuStep finds the hub row that opens a step. A new section is a new row, so a
// helper that assumed "last" would silently open the wrong screen (0346).
func menuStep(step tuiStep) int {
	for i, section := range tuiMenu {
		if section.step == step {
			return i
		}
	}
	return -1
}

// toLimits opens the limits section from the hub.
func toLimits(t *testing.T, m tuiModel) tuiModel {
	t.Helper()
	m.menu = menuStep(stepLimits)
	m = advance(t, m)
	if m.step != stepLimits {
		t.Fatalf("step = %d, want the limits section", m.step)
	}
	return m
}

// checkedState is a wizard state that carries one declared check, the kind the
// checks section edits. The severity is the project's gate and stays in the file
// (0346).
func checkedState() tuiState {
	in := limitedState()
	in.Checks = []review.Check{
		{Name: "lint", Command: "go vet ./...", Severity: review.Critical, Remedy: "fix it"},
	}
	return in
}

// toChecks opens the checks section from the hub.
func toChecks(t *testing.T, m tuiModel) tuiModel {
	t.Helper()
	m.menu = menuStep(stepChecks)
	m = advance(t, m)
	if m.step != stepChecks {
		t.Fatalf("step = %d, want the checks section", m.step)
	}
	return m
}

// editCheckField edits one of an open check's fields, by its index, and keeps the
// value. The check must already be open with its cursor on the first field.
func editCheckField(t *testing.T, m tuiModel, field int, value string) tuiModel {
	t.Helper()
	m.checkField = field
	m, _ = press(t, m, enterKey)
	m = typeModel(t, m, value)
	m, _ = press(t, m, enterKey)
	return m
}

// TestTUILimitsSectionIsInTheMenuAndRoute: the fourth section is a row of the hub
// and a row of the route table, reachable forward and back like the other two
// (0336, 0342).
func TestTUILimitsSectionIsInTheMenuAndRoute(t *testing.T) {
	m := newTUIModel(limitedState())
	if view := m.View(); !strings.Contains(view, "límites") {
		t.Fatalf("the hub does not offer the limits section:\n%s", view)
	}
	if got := menuStep(stepLimits); got < 0 {
		t.Errorf("the menu has no row opening the limits step")
	}
	route, ok := tuiRoutes[stepLimits]
	if !ok || route.back != stepState {
		t.Errorf("the limits route = %+v, want back to the menu", route)
	}
	opened := toLimits(t, m)
	for _, want := range []string{"prompt KB", "veredictos", "prompts", "timeout s", "lente s"} {
		if view := opened.View(); !strings.Contains(view, want) {
			t.Errorf("the section does not show %q:\n%s", want, view)
		}
	}
	if back := opened.back(); back.step != stepState {
		t.Errorf("esc from the limits section landed on step %d, want the menu", back.step)
	}
}

// TestTheLimitsSectionEditsAndAppliesOnlyOnApply: a scalar chosen in the section
// stays in the model, nothing is written before the summary, and only the scalar
// that changed reaches the review writer on apply (0342).
func TestTheLimitsSectionEditsAndAppliesOnlyOnApply(t *testing.T) {
	run := &fakeRun{}
	m := toLimits(t, newTUIModel(limitedState()))
	m.run = run

	m, _ = press(t, m, enterKey) // prompt KB opens the editor
	if !m.editing {
		t.Fatal("enter did not open the number editor")
	}
	m = typeModel(t, m, "200")
	m, _ = press(t, m, enterKey)
	if view := m.View(); !strings.Contains(view, "200") {
		t.Errorf("the row does not show the chosen value:\n%s", view)
	}
	if len(run.calls) != 0 {
		t.Fatalf("choosing a value wrote %v", run.calls)
	}

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if m.step != stepApply {
		t.Fatalf("step = %d, want the apply screen", m.step)
	}
	if want := []string{"install", "voice", "review", "models", "limits"}; !slices.Equal(run.calls, want) {
		t.Fatalf("calls = %v, want %v", run.calls, want)
	}
	if run.limits.MaxPromptKB == nil || *run.limits.MaxPromptKB != 200 {
		t.Errorf("MaxPromptKB = %v, want 200", run.limits.MaxPromptKB)
	}
	if run.limits.KeepVerdicts != nil || run.limits.KeepPrompts != nil || run.limits.CheckTimeout != nil || run.limits.LensTimeout != nil {
		t.Errorf("untouched scalars were written: %+v", run.limits)
	}
}

// TestTheLensTimeoutRowEditsAndAppliesOnlyOnApply: the fifth row is seeded
// from the value the file carries, a value typed there stays in the model
// until the apply, and only that scalar reaches the review writer (0490).
func TestTheLensTimeoutRowEditsAndAppliesOnlyOnApply(t *testing.T) {
	run := &fakeRun{}
	m := toLimits(t, newTUIModel(limitedState()))
	m.run = run

	if got := len(limitRows()); got != 5 {
		t.Fatalf("limit rows = %d, want 5: prompt KB, two lifetimes, check timeout and lens timeout", got)
	}
	if got := m.limitValue(limitLensTimeout); got != 1200 {
		t.Fatalf("the lens row shows %d, want the seeded file value 1200", got)
	}
	for _, want := range []string{"lente s", "1200"} {
		if view := m.View(); !strings.Contains(view, want) {
			t.Errorf("the section does not show the seeded %q:\n%s", want, view)
		}
	}

	for i := 0; i < 4; i++ { // prompt KB -> ... -> lente s, the last row
		m, _ = press(t, m, downKey)
	}
	m, _ = press(t, m, enterKey)
	if !m.editing {
		t.Fatal("enter did not open the number editor on the lens row")
	}
	m = typeModel(t, m, "900")
	m, _ = press(t, m, enterKey)
	if got := m.limitsPending[limitLensTimeout]; got != 900 {
		t.Fatalf("pending lens timeout = %d, want the kept 900", got)
	}
	if len(run.calls) != 0 {
		t.Fatalf("choosing a value wrote %v", run.calls)
	}

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if m.step != stepApply {
		t.Fatalf("step = %d, want the apply screen", m.step)
	}
	if !slices.Contains(run.calls, "limits") {
		t.Fatalf("calls = %v, want the limits write", run.calls)
	}
	if run.limits.LensTimeout == nil || *run.limits.LensTimeout != 900 {
		t.Errorf("LensTimeout = %v, want 900", run.limits.LensTimeout)
	}
	if run.limits.MaxPromptKB != nil || run.limits.KeepVerdicts != nil || run.limits.KeepPrompts != nil || run.limits.CheckTimeout != nil {
		t.Errorf("untouched scalars were written: %+v", run.limits)
	}
}

// TestSetLensTimeoutRefusesPastTheCap: a budget past the domain ceiling keeps
// the editor open with the cap named on the screen, and nothing is pending.
func TestSetLensTimeoutRefusesPastTheCap(t *testing.T) {
	m := toLimits(t, newTUIModel(limitedState()))
	for i := 0; i < 4; i++ {
		m, _ = press(t, m, downKey)
	}
	m, _ = press(t, m, enterKey)
	m = typeModel(t, m, "3601")
	m, _ = press(t, m, enterKey)
	if !m.editing || m.editErr == "" {
		t.Fatalf("editing = %v editErr = %q, want the refusal on the screen", m.editing, m.editErr)
	}
	if !strings.Contains(m.editErr, "3600") {
		t.Errorf("editErr = %q, want it to name the 3600 cap", m.editErr)
	}
	if _, ok := m.limitsPending[limitLensTimeout]; ok {
		t.Fatalf("a refused budget was kept: %v", m.limitsPending)
	}
}

// TestAnUnchangedLimitsSectionWritesNothing: a section nobody opened and a row
// retyped with the value it already carried add no write at all (0342).
func TestAnUnchangedLimitsSectionWritesNothing(t *testing.T) {
	never := toSummary(t, newTUIModel(limitedState()))
	never.run = &fakeRun{}
	never, _ = press(t, never, enterKey)
	if slices.Contains(never.run.(*fakeRun).calls, "limits") {
		t.Errorf("calls = %v, want no limits write from a section nobody opened", never.run.(*fakeRun).calls)
	}

	m := toLimits(t, newTUIModel(limitedState()))
	run := &fakeRun{}
	m.run = run
	m, _ = press(t, m, enterKey) // prompt KB
	m = typeModel(t, m, "120")   // the value the file already carries
	m, _ = press(t, m, enterKey)

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if slices.Contains(run.calls, "limits") {
		t.Errorf("calls = %v, want no limits write for the value already there", run.calls)
	}
}

// TestSetLimitsRefusesAnInvalidValue: a value the domain cannot accept keeps the
// editor open with the refusal on the screen, and nothing is pending (0342).
func TestSetLimitsRefusesAnInvalidValue(t *testing.T) {
	m := toLimits(t, newTUIModel(limitedState()))
	m, _ = press(t, m, downKey) // prompt KB -> veredictos
	m, _ = press(t, m, enterKey)
	m = typeModel(t, m, "not a number")
	m, _ = press(t, m, enterKey)
	if !m.editing || m.editErr == "" {
		t.Fatalf("editing = %v editErr = %q, want the refusal on the screen", m.editing, m.editErr)
	}
	if _, ok := m.limitsPending[limitKeepVerdicts]; ok {
		t.Fatalf("a refused value was kept: %v", m.limitsPending)
	}
}

// TestTUITheMenuOffersTheChecksSection: the fifth section is a row of the hub and
// a row of the route table, reachable and left like the other four (0346).
func TestTUITheMenuOffersTheChecksSection(t *testing.T) {
	m := newTUIModel(checkedState())
	if view := m.View(); !strings.Contains(view, "checks") {
		t.Fatalf("the hub does not offer the checks section:\n%s", view)
	}
	route, ok := tuiRoutes[stepChecks]
	if !ok || route.back != stepState {
		t.Errorf("the checks route = %+v, want back to the menu", route)
	}
	opened := toChecks(t, m)
	if back := opened.back(); back.step != stepState {
		t.Errorf("esc from the checks section landed on step %d, want the menu", back.step)
	}
}

// TestTheChecksSectionListsEditsAndAppliesOnlyOnApply: the section lists the
// declared check with the severity it keeps, opens the three editable fields,
// writes nothing before the summary, and sends the identity with the three new
// values on apply (0346).
func TestTheChecksSectionListsEditsAndAppliesOnlyOnApply(t *testing.T) {
	run := &fakeRun{}
	m := toChecks(t, newTUIModel(checkedState()))
	m.run = run

	if view := m.View(); !strings.Contains(view, "lint") || !strings.Contains(view, "CRITICAL") {
		t.Fatalf("the section does not list the check and its severity:\n%s", view)
	}
	m, _ = press(t, m, enterKey) // open the check's fields
	if !m.checkOpen {
		t.Fatal("enter did not open the check fields")
	}
	view := m.View()
	for _, field := range []string{"nombre", "comando", "remedio"} {
		if !strings.Contains(view, field) {
			t.Errorf("the open check does not show %q:\n%s", field, view)
		}
	}

	m = editCheckField(t, m, checkFieldName, "vet")
	m = editCheckField(t, m, checkFieldCommand, "go vet ./...")
	m = editCheckField(t, m, checkFieldRemedy, "fix the vet findings")
	if len(run.calls) != 0 {
		t.Fatalf("editing a check wrote %v", run.calls)
	}

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if m.step != stepApply {
		t.Fatalf("step = %d, want the apply screen", m.step)
	}
	if !slices.Contains(run.calls, "checks") {
		t.Fatalf("calls = %v, want a checks write", run.calls)
	}
	if len(run.checks) != 1 {
		t.Fatalf("checks = %+v, want one edit", run.checks)
	}
	edit := run.checks[0]
	if edit.Identity != "lint" || edit.Name != "vet" || edit.Command != "go vet ./..." || edit.Remedy != "fix the vet findings" {
		t.Errorf("check edit = %+v, want the identity and the three new fields", edit)
	}
}

// TestAnUnchangedChecksSectionWritesNothing: a section nobody opened, and a field
// retyped with the value it already carried, add no write at all (0346).
func TestAnUnchangedChecksSectionWritesNothing(t *testing.T) {
	never := toSummary(t, newTUIModel(checkedState()))
	never.run = &fakeRun{}
	never, _ = press(t, never, enterKey)
	if slices.Contains(never.run.(*fakeRun).calls, "checks") {
		t.Errorf("calls = %v, want no checks write from a section nobody opened", never.run.(*fakeRun).calls)
	}

	m := toChecks(t, newTUIModel(checkedState()))
	run := &fakeRun{}
	m.run = run
	m, _ = press(t, m, enterKey)                     // open the check
	m = editCheckField(t, m, checkFieldName, "lint") // the value the file already carries
	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if slices.Contains(run.calls, "checks") {
		t.Errorf("calls = %v, want no checks write for the value already there", run.calls)
	}
}

// TestSetCheckRefusesAnEmptyNameOrCommand: a field the domain cannot accept stays
// in the editor with its refusal, and nothing is kept as a pending edit (0346).
func TestSetCheckRefusesAnEmptyNameOrCommand(t *testing.T) {
	m := toChecks(t, newTUIModel(checkedState()))
	m, _ = press(t, m, enterKey) // open the check

	m = editCheckField(t, m, checkFieldName, "  ")
	if !m.editing || m.editErr == "" {
		t.Fatalf("editing = %v editErr = %q, want the blank name refused", m.editing, m.editErr)
	}
	if edit, ok := m.checksPending["lint"]; ok && edit.Name == "" {
		t.Fatalf("a blank name was kept: %+v", m.checksPending)
	}

	m = typeModel(t, m, "vet")
	m, _ = press(t, m, enterKey)
	m = editCheckField(t, m, checkFieldCommand, "  ")
	if !m.editing || m.editErr == "" {
		t.Fatalf("editing = %v editErr = %q, want the blank command refused", m.editing, m.editErr)
	}
}

// TestChecksApplyNoticeNamesApprovalWhenTheFingerprintChanges: a new name or a
// new command is a new list, so the apply screen says the clone must approve it
// again with the exact command that does (0346).
func TestChecksApplyNoticeNamesApprovalWhenTheFingerprintChanges(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field int
		value string
	}{
		{"name", checkFieldName, "vet"},
		{"command", checkFieldCommand, "go test ./..."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := toChecks(t, newTUIModel(checkedState()))
			m.run = &fakeRun{}
			m, _ = press(t, m, enterKey) // open the check
			m = editCheckField(t, m, tc.field, tc.value)
			m.step = stepSummary
			m, _ = press(t, m, enterKey)
			if view := m.View(); !strings.Contains(view, "odachi review checks approve") {
				t.Errorf("the apply notice does not name the approval command:\n%s", view)
			}
		})
	}
}

// TestChecksApplyNoticeIsQuietForARemedyOnlyEdit: the remedy is advice, not part
// of the fingerprint, so rewording it alone asks nothing of the human (0346).
func TestChecksApplyNoticeIsQuietForARemedyOnlyEdit(t *testing.T) {
	m := toChecks(t, newTUIModel(checkedState()))
	m.run = &fakeRun{}
	m, _ = press(t, m, enterKey) // open the check
	m = editCheckField(t, m, checkFieldRemedy, "run go vet and fix what it says")
	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if view := m.View(); strings.Contains(view, "odachi review checks approve") {
		t.Errorf("a remedy-only edit asked for a new approval:\n%s", view)
	}
}

// ctrlUKey is the combo that clears the picker filter (0481).
var ctrlUKey = tea.KeyMsg{Type: tea.KeyCtrlU}
