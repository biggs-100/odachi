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

// limitedState is a wizard state with the four scalars the new section shows, so
// a row kept as it was compares equal to what the file carries (0342).
func limitedState() tuiState {
	in := wizard()
	in.MaxPromptKB = 120
	in.KeepVerdicts = 4
	in.KeepPrompts = 2
	in.CheckTimeout = 45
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
		profileKeys = "↑↓ elegir · enter cambiar · esc volver · q salir"
		sectionKeys = "enter cambiar · esc volver · se aplican en el resumen"
		pickerKeys  = "↑↓ elegir · enter cambiar · esc volver"
		editorKeys  = "escribir · enter cambiar · esc volver"
		checksKeys  = "enter editar · esc volver · se aplican en el resumen"
		fieldKeys   = "↑↓ campo · enter editar · esc cerrar"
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
	for _, want := range []string{"prompt KB", "veredictos", "prompts", "timeout s"} {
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
	if run.limits.KeepVerdicts != nil || run.limits.KeepPrompts != nil || run.limits.CheckTimeout != nil {
		t.Errorf("untouched scalars were written: %+v", run.limits)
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
