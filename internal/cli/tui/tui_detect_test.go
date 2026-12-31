package tui

import (
	"io"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/biggs-100/odachi/internal/cli"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/profile"
	"github.com/biggs-100/odachi/internal/domain/review"
)

func TestTUIDetectsTheState(t *testing.T) {
	dir := t.TempDir()
	seedTUIProject(t, dir)
	home := withTempHome(t)
	writeFile(t, home, filepath.FromSlash(".config/opencode/opencode.json"), `{"model": "opencode-go/x"}`)
	writeFile(t, home, filepath.FromSlash(".claude/settings.json"), `{"model": "sonnet"}`)
	writeFile(t, home, filepath.FromSlash(".commandcode/settings.json"), `{"model": "moonshotai/Kimi-K2.6"}`)

	got, err := detectTUIState(dir)
	if err != nil {
		t.Fatalf("detectTUIState: %v", err)
	}

	want := tuiState{
		Version:      cli.Version,
		Project:      true,
		Clients:      persona.SelectionOpenCode,
		Skills:       persona.SkillsProject,
		Voice:        "senior",
		VoiceScope:   "project",
		Review:       review.ModeOn,
		Models:       map[string]string{"reliability": "opencode-go/deepseek-v4.1-flash"},
		ClientModels: map[string]string{"opencode": "opencode-go/x", "claude": "sonnet", "commandcode": "moonshotai/Kimi-K2.6"},
		Axes:         profile.Axes(profile.Builtin()["senior"]),
		KeepVerdicts: 10,
		CheckTimeout: 300,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("state = %+v, want %+v", got, want)
	}
}

// TestTUIDetectsAModelsRowItCannotRead: one unreadable client file is a row that
// says so, not a verb that refuses to open -the wizard has three sections and the
// other two have nothing to do with that file (0337, the review's warning).
func TestTUIDetectsAModelsRowItCannotRead(t *testing.T) {
	dir := t.TempDir()
	seedTUIProject(t, dir)
	home := withTempHome(t)
	writeFile(t, home, filepath.FromSlash(".config/opencode/opencode.json"), `{"model": "opencode-go/x"}`)
	writeFile(t, home, filepath.FromSlash(".claude/settings.json"), `{"model": `)

	got, err := detectTUIState(dir)
	if err != nil {
		t.Fatalf("detectTUIState: %v, want the broken file named instead of the verb refused", err)
	}
	if got.ClientModels["opencode"] != "opencode-go/x" {
		t.Errorf("opencode = %q, want the file that could be read", got.ClientModels["opencode"])
	}
	if !strings.Contains(got.ClientModelErrs["claude"], "settings.json") {
		t.Errorf("errs = %v, want the broken file named", got.ClientModelErrs)
	}

	// The row that cannot be read says so instead of claiming there is no model.
	got.Clients = persona.SelectionBoth
	m := toModels(t, newTUIModel(got))
	m, _ = press(t, m, downKey) // verifier -> opencode
	m, _ = press(t, m, downKey) // opencode -> claude
	if view := m.View(); !strings.Contains(view, "(ilegible)") {
		t.Errorf("the row does not say it could not read the file:\n%s", view)
	}
	if view := m.View(); !strings.Contains(view, "settings.json") {
		t.Errorf("the section does not name the file:\n%s", view)
	}
}

// TestTUIDetectsAFreshFolder: a folder odachi never touched reads as not a
// project, with the machine's defaults -and the review on: since 0495 no
// layer deciding resolves on, which is what a born project was always
// seeded with, so a fresh folder opens showing the shipped answer.
func TestTUIDetectsAFreshFolder(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)
	withTempHome(t)

	got, err := detectTUIState(dir)
	if err != nil {
		t.Fatalf("detectTUIState: %v", err)
	}

	if got.Project {
		t.Error("Project = true, want false: there is no block")
	}
	if got.Clients != persona.SelectionBoth {
		t.Errorf("Clients = %q, want both", got.Clients)
	}
	if got.Skills != persona.SkillsHome {
		t.Errorf("Skills = %q, want home", got.Skills)
	}
	if got.Voice != "novato" {
		t.Errorf("Voice = %q, want the inferred novato", got.Voice)
	}
	if got.Review != review.ModeOn {
		t.Errorf("Review = %q, want on (the default when no layer decides, 0495)", got.Review)
	}
}

// TestTUIFirstScreenNamesTheState: the first thing a human reads is where they
// are and what odachi will configure.
func TestTUIFirstScreenNamesTheState(t *testing.T) {
	view := newTUIModel(tuiState{
		Version: "9.9.9",
		Project: true,
		Clients: persona.SelectionBoth,
		Skills:  persona.SkillsHome,
		Voice:   "novato",
		Review:  review.ModeOn,
	}).View()

	for _, want := range []string{
		"odachi 9.9.9", "instalación y configuración",
		"Proyecto", "sí", "Clientes", "todos (opencode, claude, commandcode y antigravity)", "Skills", "home", "Voz", "novato", "Review", "on",
		"q salir",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the first screen does not carry %q:\n%s", want, view)
		}
	}
}

// TestTUIDetectionWritesNothing: opening the wizard is a read. This tree is the
// one the human will configure, and looking at it must not move it.
func TestTUIDetectionWritesNothing(t *testing.T) {
	dir := t.TempDir()
	seedTUIProject(t, dir)
	withTempHome(t)
	before := manifest(t, dir)

	if _, err := detectTUIState(dir); err != nil {
		t.Fatalf("detectTUIState: %v", err)
	}
	newTUIModel(tuiState{Version: cli.Version}).View()

	if after := manifest(t, dir); after != before {
		t.Errorf("the tree moved while detecting:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// TestTUIRefusesWithoutATerminal: a pipe is not a screen, and the refusal names
// the command that configures without one.
func TestTUIRefusesWithoutATerminal(t *testing.T) {
	var out, errOut strings.Builder
	code := Run(t.TempDir(), nil, strings.NewReader(""), &out, &errOut)

	if code == 0 {
		t.Fatalf("code = 0, want blocked (stdout %q)", out.String())
	}
	message := out.String() + errOut.String()
	for _, want := range []string{"terminal", "odachi setup"} {
		if !strings.Contains(message, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, message)
		}
	}
}

// TestTUIWithAFlagIsRefused: the wizard has no flags; the flags belong to the
// verbs it applies.
func TestTUIWithAFlagIsRefused(t *testing.T) {
	var errOut strings.Builder
	code := Run(t.TempDir(), []string{"--json"}, strings.NewReader(""), io.Discard, &errOut)

	if code == 0 {
		t.Fatal("code = 0, want blocked")
	}
	if !strings.Contains(errOut.String(), "takes no flags") {
		t.Errorf("the refusal does not say the verb takes no flags:\n%s", errOut.String())
	}
}

// TestTUITheMenuOffersEachSectionAndEscReturnsToIt: the wizard opens on a menu,
// enter walks the section the cursor names, and esc comes back to the menu from
// any of them, so a person can change one thing and leave (0336).
func TestTUITheMenuOffersEachSectionAndEscReturnsToIt(t *testing.T) {
	m := newTUIModel(tuiState{Project: true, Clients: "both", Skills: "home", Voice: "novato"})

	if m.step != stepState {
		t.Fatalf("the wizard opened on step %d, want the menu", m.step)
	}
	view := m.View()
	for _, want := range []string{"instalar y configurar", "perfil"} {
		if !strings.Contains(view, want) {
			t.Errorf("the menu does not offer %q:\n%s", want, view)
		}
	}

	install, _ := m.next()
	if got := install.(tuiModel).step; got != stepClients {
		t.Errorf("install landed on step %d, want the first choice of the section", got)
	}

	m.menu = 1
	opened, _ := m.next()
	editor := opened.(tuiModel)
	if editor.step != stepProfile {
		t.Fatalf("perfil landed on step %d, want the profile editor", editor.step)
	}
	profileView := editor.View()
	for _, want := range []string{"brief_source", "output", "explain"} {
		if !strings.Contains(profileView, want) {
			t.Errorf("the profile screen does not show %q:\n%s", want, profileView)
		}
	}
	if back := editor.back(); back.step != stepState {
		t.Errorf("esc from the profile landed on step %d, want the menu", back.step)
	}
}

// advance presses enter through next and gives the model back, which next returns
// as the tea.Model interface.
func advance(t *testing.T, m tuiModel) tuiModel {
	t.Helper()
	next, _ := m.next()
	model, ok := next.(tuiModel)
	if !ok {
		t.Fatalf("next returned %T, want tuiModel", next)
	}
	return model
}

// TestTheProfileEditorWritesOnlyWhenApplied: a value chosen in the editor stays in
// the model, esc leaves the section with the file untouched, and only the apply row
// writes -one field at a time (0336).
func TestTheProfileEditorWritesOnlyWhenApplied(t *testing.T) {
	run := &fakeRun{axes: profile.Axes(profile.Builtin()["novato"])}
	m := newTUIModel(tuiState{Project: true, Clients: "both", Skills: "home", Voice: "novato"})
	m.run = run
	m.menu = 1
	m = advance(t, m)
	if m.step != stepProfile {
		t.Fatalf("step = %d, want the profile editor", m.step)
	}

	// output is the fourth axis, and detail is its second value.
	m.profileCursor = 3
	m, _ = press(t, m, enterKey)
	m, _ = press(t, m, downKey)
	m, _ = press(t, m, enterKey)
	if len(run.calls) != 0 {
		t.Fatalf("choosing a value wrote %v", run.calls)
	}
	if got := m.value(m.state.Axes[3]); got != "detail" {
		t.Fatalf("the row shows %q, want detail", got)
	}

	m, _ = press(t, m, escKey)
	if m.step != stepState {
		t.Fatalf("esc landed on step %d, want the menu", m.step)
	}
	if len(run.calls) != 0 {
		t.Fatalf("leaving the section wrote %v", run.calls)
	}

	m.menu = 1
	m = advance(t, m)
	m.profileCursor = len(m.state.Axes)
	m, _ = press(t, m, enterKey)
	if want := []string{"field"}; !slices.Equal(run.calls, want) {
		t.Fatalf("calls = %v, want %v", run.calls, want)
	}
	if want := []string{"output=detail"}; !slices.Equal(run.fields, want) {
		t.Errorf("fields = %v, want %v", run.fields, want)
	}
	if !strings.Contains(m.fieldMsg, "output=detail") {
		t.Errorf("the apply line does not say what it wrote: %q", m.fieldMsg)
	}
}

// TestTheEditorReadsTheProfileAgainOnEntry: the hub applies the voice in one
// section and edits the profile in another, so the rows describe the file that
// stands when the section opens, not the one the wizard read at the start (0336).
func TestTheEditorReadsTheProfileAgainOnEntry(t *testing.T) {
	axes := profile.Axes(profile.Builtin()["novato"])
	for i := range axes {
		if axes[i].Name == "output" {
			axes[i].Value = "json"
		}
	}
	run := &fakeRun{axes: axes}
	m := newTUIModel(tuiState{Project: true, Clients: "both", Skills: "home", Voice: "novato"})
	m.run = run
	m.menu = 1

	m = advance(t, m)

	if run.reRead != 1 {
		t.Errorf("the section read the profile %d times, want one", run.reRead)
	}
	if got := m.value(m.state.Axes[3]); got != "json" {
		t.Errorf("output reads %q, want the value the file carries now", got)
	}
}

// TestTheExplicitEditsSurviveTheVoice: the voice op recomputes every field from the
// builtin, whatever order the sections ran in, so an axis written in this run is
// re-applied after it: the last word is the human's edit (0336).
func TestTheExplicitEditsSurviveTheVoice(t *testing.T) {
	run := &fakeRun{axes: profile.Axes(profile.Builtin()["novato"])}
	m := newTUIModel(tuiState{Project: true, Clients: "both", Skills: "home", Voice: "novato", Review: review.ModeOff})
	m.run = run
	m.menu = 1
	m = advance(t, m)

	// The human edits one axis and applies it in the editor.
	m.profileCursor = 3
	m, _ = press(t, m, enterKey)
	m, _ = press(t, m, downKey)
	m, _ = press(t, m, enterKey)
	m.profileCursor = len(m.state.Axes)
	m, _ = press(t, m, enterKey)

	// Then a voice is chosen and the install section applies: the voice rewrites
	// the profile from the builtin, and the edit has to survive it.
	run.calls = nil
	run.fields = nil
	m.state.Voice = "senior"
	m.step = stepSummary
	m, _ = press(t, m, enterKey)

	voice := slices.Index(run.calls, "voice")
	if voice < 0 {
		t.Fatalf("the voice was not applied: %v", run.calls)
	}
	last := len(run.calls) - 1
	if run.calls[last] != "field" || last < voice {
		t.Fatalf("the edit was not re-applied after the voice: %v", run.calls)
	}
	if want := []string{"output=detail"}; !slices.Equal(run.fields, want) {
		t.Errorf("fields = %v, want %v", run.fields, want)
	}
}

// withTempHome points the home at a folder the test owns: the models section
// reads the client configs there, and no test touches the real home (0337).
// ODACHI_HOME is pinned to the same folder's .odachi for the same reason:
// since 0495 the machine-global review file is read from there when the
// variable is set, and a developer's own override must not leak machine
// policy into these fixtures (no test in this package runs parallel, so the
// process-wide pin is safe here).
func withTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	previous := cli.HomeDir
	cli.HomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { cli.HomeDir = previous })
	t.Setenv("ODACHI_HOME", filepath.Join(home, ".odachi"))
	return home
}

// toModels opens the models section from the hub.
func toModels(t *testing.T, m tuiModel) tuiModel {
	t.Helper()
	m.menu = 2
	m = advance(t, m)
	if m.step != stepModels {
		t.Fatalf("step = %d, want the models section", m.step)
	}
	return m
}

// typeModel types a whole value into the open editor.
func typeModel(t *testing.T, m tuiModel, value string) tuiModel {
	t.Helper()
	m, _ = press(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)})
	return m
}

// TestTUITheMenuOffersTheModelsSection: the hub lists the third section, enter
// opens it, esc comes back to the hub and q still quits (0337).
func TestTUITheMenuOffersTheModelsSection(t *testing.T) {
	m := newTUIModel(tuiState{Project: true, Clients: persona.SelectionBoth, Skills: persona.SkillsHome, Voice: "novato"})

	if view := m.View(); !strings.Contains(view, "modelos") {
		t.Fatalf("the hub does not offer the models section:\n%s", view)
	}

	opened := toModels(t, m)
	if view := opened.View(); !strings.Contains(view, "verificador") {
		t.Errorf("the section does not show the verifier:\n%s", view)
	}

	if back := opened.back(); back.step != stepState {
		t.Errorf("esc landed on step %d, want the hub", back.step)
	}

	if _, cmd := press(t, opened, qKey); cmd == nil {
		t.Error("q does not quit from the models section")
	}
}

// TestTheModelsSectionShowsTheVerifierAndTheInstalledClients: the rows are the
// verifier and the clients the hub detected, with the model each file carries
// today and a word for the ones that carry none (0337).
func TestTheModelsSectionShowsTheVerifierAndTheInstalledClients(t *testing.T) {
	both := tuiState{
		Project: true, Clients: persona.SelectionBoth, Skills: persona.SkillsHome, Voice: "novato",
		Verify:       "cheap/model",
		ClientModels: map[string]string{"opencode": "opencode-go/x"},
	}
	view := toModels(t, newTUIModel(both)).View()
	for _, want := range []string{"verificador", "cheap/model", "OpenCode", "opencode-go/x", "Claude", "(ninguno)"} {
		if !strings.Contains(view, want) {
			t.Errorf("the section does not carry %q:\n%s", want, view)
		}
	}

	one := both
	one.Clients = persona.SelectionClaude
	view = toModels(t, newTUIModel(one)).View()
	if strings.Contains(view, "OpenCode") {
		t.Errorf("a machine that runs Claude alone was asked about OpenCode:\n%s", view)
	}
	if !strings.Contains(view, "Claude") || !strings.Contains(view, "(ninguno)") {
		t.Errorf("the Claude row is missing:\n%s", view)
	}
}

// TestTheModelsSectionEditsTheVerifier: enter opens the buffer, enter keeps the
// value in the model, and esc drops what was typed without dropping the choice
// that was already there (0337).
func TestTheModelsSectionEditsTheVerifier(t *testing.T) {
	m := toModels(t, newTUIModel(wizard()))
	m, _ = press(t, m, enterKey) // the verifier row
	if !m.editing {
		t.Fatal("editing = false, want the line editor open")
	}

	m = typeModel(t, m, "cheap/model")
	m, _ = press(t, m, enterKey)
	if m.editing {
		t.Fatal("editing = true, want the editor closed")
	}
	if got := m.modelPending[modelVerifier]; got != "cheap/model" {
		t.Fatalf("pending = %q, want the value kept", got)
	}
	if !strings.Contains(m.View(), "cheap/model") {
		t.Errorf("the row does not show what was kept:\n%s", m.View())
	}

	m, _ = press(t, m, enterKey)
	m = typeModel(t, m, "dropped")
	m, _ = press(t, m, escKey)
	if m.editing {
		t.Fatal("editing = true, want esc to close the editor")
	}
	if got := m.modelPending[modelVerifier]; got != "cheap/model" {
		t.Fatalf("pending = %q, want the value esc did not touch", got)
	}
	if strings.Contains(m.View(), "dropped") {
		t.Errorf("the row kept what esc dropped:\n%s", m.View())
	}
}

// TestTheModelsSectionRefusesAValueThatIsNotAnIdentifier: the section obeys the
// lens screen's rule and gives its sentence, because a second rule is how two
// screens start disagreeing (0337).
func TestTheModelsSectionRefusesAValueThatIsNotAnIdentifier(t *testing.T) {
	m := toModels(t, newTUIModel(wizard()))
	m, _ = press(t, m, enterKey)
	m = typeModel(t, m, "a b")
	m, _ = press(t, m, enterKey)

	if !m.editing {
		t.Fatal("editing = false, want the editor still open")
	}
	if m.editErr == "" {
		t.Fatal("editErr is empty, want the refusal on the screen")
	}
	if _, ok := m.modelPending[modelVerifier]; ok {
		t.Fatalf("the refused value was kept: %q", m.modelPending[modelVerifier])
	}

	lens := toReview(t, newTUIModel(wizard()))
	lens, _ = press(t, lens, downKey) // modo -> risk
	lens, _ = press(t, lens, enterKey)
	lens = typeModel(t, lens, "a b")
	lens, _ = press(t, lens, enterKey)
	if lens.editErr != m.editErr {
		t.Errorf("the lens screen says %q and the models section %q: one rule, one sentence", lens.editErr, m.editErr)
	}
}

// TestTheModelsSectionNamesNoModelWhenCleared: an empty value is the row going
// back to none, and the plan will remove the verifier's line (0337).
func TestTheModelsSectionNamesNoModelWhenCleared(t *testing.T) {
	in := wizard()
	in.Verify = "cheap/model"
	m := toModels(t, newTUIModel(in))
	m, _ = press(t, m, enterKey)
	for i := 0; i < len("cheap/model"); i++ {
		m, _ = press(t, m, backspaceKey)
	}
	m, _ = press(t, m, enterKey)

	value, ok := m.modelPending[modelVerifier]
	if !ok || value != "" {
		t.Fatalf("pending = %q (present %v), want an explicit empty choice", value, ok)
	}
	if !strings.Contains(m.View(), "(ninguno)") {
		t.Errorf("the row does not say there is no model:\n%s", m.View())
	}
}

// TestTheModelsSectionRefusesToClearAClientRow: no verb removes a client's key,
// so a row that showed itself empty while the file kept its model would be lying
// about what the run wrote. The verifier's row is the one that can be cleared,
// because its line is written by the review file's own writer (0337).
func TestTheModelsSectionRefusesToClearAClientRow(t *testing.T) {
	in := wizard()
	in.ClientModels = map[string]string{persona.SelectionOpenCode: "opencode-go/x"}
	m := toModels(t, newTUIModel(in))

	m, _ = press(t, m, downKey) // verifier -> opencode
	m, _ = press(t, m, enterKey)
	for i := 0; i < len("opencode-go/x"); i++ {
		m, _ = press(t, m, backspaceKey)
	}
	m, _ = press(t, m, enterKey)

	if !m.editing {
		t.Fatal("editing = false, want the editor still open")
	}
	if m.editErr == "" {
		t.Fatal("editErr is empty, want the refusal on the screen")
	}
	if _, ok := m.modelPending[persona.SelectionOpenCode]; ok {
		t.Fatalf("the refused empty value was kept: %q", m.modelPending[persona.SelectionOpenCode])
	}
	if !strings.Contains(m.View(), "borra la clave model") {
		t.Errorf("the refusal does not say where the line lives:\n%s", m.View())
	}
}

// TestTheModelsSectionReachesTheInstallOperation: a client's model is applied by
// the verb that owns the client file, so the install receives --model instead of
// the wizard writing opencode.json itself (0337).
func TestTheModelsSectionReachesTheInstallOperation(t *testing.T) {
	m := toModels(t, newTUIModel(wizard()))
	run := &fakeRun{}
	m.run = run

	m, _ = press(t, m, downKey) // verifier -> opencode
	m, _ = press(t, m, enterKey)
	m = typeModel(t, m, "opencode-go/x")
	m, _ = press(t, m, enterKey)

	m.step = stepSummary
	m, _ = press(t, m, enterKey)

	if m.step != stepApply {
		t.Fatalf("step = %d, want the apply screen", m.step)
	}
	if got := run.clientModels["opencode"]; got != "opencode-go/x" {
		t.Fatalf("install models = %v, want opencode=opencode-go/x", run.clientModels)
	}
	if slices.Contains(run.calls, "verify") {
		t.Errorf("calls = %v, want no verifier write", run.calls)
	}
}

// TestTheModelsSectionHasNoAntigravityRow: Antigravity's model lives in its own
// CLI settings by label, not in a file odachi writes, so the models section
// does not offer a row it could not write.
func TestTheModelsSectionHasNoAntigravityRow(t *testing.T) {
	m := toModels(t, newTUIModel(wizard()))
	if slices.Contains(m.modelRows(), persona.SelectionAntigravity) {
		t.Fatalf("model rows = %v, want no antigravity row", m.modelRows())
	}
}

// TestTheModelsSectionEditsCommandCode: the Command Code row is reachable in the
// models section, accepts a hand-written id, and reaches the install operation as
// --model commandcode=<id>.
func TestTheModelsSectionEditsCommandCode(t *testing.T) {
	m := toModels(t, newTUIModel(wizard()))
	run := &fakeRun{}
	m.run = run

	m, _ = press(t, m, downKey) // verifier -> opencode
	m, _ = press(t, m, downKey) // opencode -> claude
	m, _ = press(t, m, downKey) // claude -> commandcode
	m, _ = press(t, m, enterKey)
	m = typeModel(t, m, "moonshotai/Kimi-K2.6")
	m, _ = press(t, m, enterKey)

	m.step = stepSummary
	m, _ = press(t, m, enterKey)

	if m.step != stepApply {
		t.Fatalf("step = %d, want the apply screen", m.step)
	}
	if got := run.clientModels["commandcode"]; got != "moonshotai/Kimi-K2.6" {
		t.Fatalf("install models = %v, want commandcode=moonshotai/Kimi-K2.6", run.clientModels)
	}
}

// TestAnUnchangedModelsSectionWritesNothing: a section the human never opened,
// and a row that was opened and kept as it was, add no operation and no --model
// (0337).
func TestAnUnchangedModelsSectionWritesNothing(t *testing.T) {
	never := toSummary(t, newTUIModel(wizard()))
	run := &fakeRun{}
	never.run = run
	never, _ = press(t, never, enterKey)
	if slices.Contains(run.calls, "verify") {
		t.Errorf("calls = %v, want no verifier write from a section nobody opened", run.calls)
	}
	if run.clientModels != nil {
		t.Errorf("install models = %v, want none", run.clientModels)
	}

	in := wizard()
	in.Verify = "cheap/model"
	in.ClientModels = map[string]string{"opencode": "opencode-go/x"}
	m := toModels(t, newTUIModel(in))
	run = &fakeRun{}
	m.run = run
	m, _ = press(t, m, enterKey) // open the verifier
	m, _ = press(t, m, enterKey) // keep the value it shows

	m.step = stepSummary
	m, _ = press(t, m, enterKey)

	if slices.Contains(run.calls, "verify") {
		t.Errorf("calls = %v, want no verifier write for the value already there", run.calls)
	}
	if run.clientModels != nil {
		t.Errorf("install models = %v, want none: the client row did not change", run.clientModels)
	}
}

// TestTheModelsSectionKeepsTheCursorInsideItsRows: the client choice lives in
// another section, and a row that is no longer shown cannot be the one enter
// edits (0337).
func TestTheModelsSectionKeepsTheCursorInsideItsRows(t *testing.T) {
	m := toModels(t, newTUIModel(wizard()))
	m = lastModelRow(t, m) // the row inventory decides which row is last (0490)
	m, _ = press(t, m, escKey)

	// Dropping Claude shrinks the rows by one: the cursor that stood on the
	// last row is now past the end and clamps to the row that exists (0490).
	m.state.Clients = persona.SelectionOpenCode
	m = toModels(t, m)
	if view := m.View(); strings.Contains(view, "Claude") {
		t.Fatalf("the section still shows a client the hub no longer names:\n%s", view)
	}

	m, _ = press(t, m, enterKey)
	if !m.editing {
		t.Fatal("enter on the row that exists did not open the editor")
	}
	m = typeModel(t, m, "opencode-go/x")
	m, _ = press(t, m, enterKey)
	if got := m.state.Subagents["reviewer"]; got != "opencode-go/x" {
		t.Fatalf("reviewer = %v, want the last row that exists", m.state.Subagents)
	}
	if _, ok := m.modelPending[persona.SelectionClaude]; ok {
		t.Fatalf("the row that is gone was edited: %v", m.modelPending)
	}
}

// TestTheVerifierRowReachesTheReviewWriter: a changed verifier is an operation of
// the plan, and it reaches the app that owns odd/review.toml (0337).
func TestTheVerifierRowReachesTheReviewWriter(t *testing.T) {
	m := toModels(t, newTUIModel(wizard()))
	run := &fakeRun{}
	m.run = run

	m, _ = press(t, m, enterKey) // the verifier row
	m = typeModel(t, m, "cheap/model#fast")
	m, _ = press(t, m, enterKey)

	m.step = stepSummary
	m, _ = press(t, m, enterKey)

	if !slices.Contains(run.calls, "verify") {
		t.Fatalf("calls = %v, want the verifier written", run.calls)
	}
	if run.verify != "cheap/model#fast" {
		t.Fatalf("verify = %q, want the chosen model", run.verify)
	}
}

// TestTheVerifierRowWritesTheReviewFile: the row reaches SetConfig over a real
// project and lands in the machine's global file, where the keys the section
// does not touch survive; the project's file -its lens table included- keeps
// its exact bytes, because the verifier model is the machine's since 0495
// (0337, retargeted).
func TestTheVerifierRowWritesTheReviewFile(t *testing.T) {
	dir := t.TempDir()
	seedTUIProject(t, dir)
	withTempHome(t)
	before := projectReview(t, dir)
	r := newTUIRunner(dir)

	if err := r.Verify("cheap/model#fast"); err != nil {
		t.Fatalf("Verify: %v", err)
	}

	global := readGlobalReview(t)
	if !strings.Contains(global, `verify = "cheap/model#fast"`) {
		t.Errorf("the global file does not carry the verifier:\n%s", global)
	}
	if strings.Contains(global, "reliability =") {
		t.Errorf("the verifier write copied the project's lens table into the global file:\n%s", global)
	}
	if stored := projectReview(t, dir); stored != before {
		t.Errorf("the project file changed under a verifier write:\n%s\nwant untouched:\n%s", stored, before)
	}
}

// TestTUIRunnerInstallCarriesTheClientModels: the client's model travels as the
// flag the verb already understands, in a stable order (0337).
func TestTUIRunnerInstallCarriesTheClientModels(t *testing.T) {
	var initArgs, setupArgs []string
	r := newTUIRunner("proyecto")
	r.initFn = func(_ string, args []string, _, _ io.Writer) int {
		initArgs = args
		return 0
	}
	r.setupFn = func(args []string, _, _ io.Writer) int {
		setupArgs = args
		return 0
	}
	models := map[string]string{"opencode": "opencode-go/x", "claude": "sonnet"}

	if err := r.Install(true, persona.SelectionBoth, persona.SkillsHome, models); err != nil {
		t.Fatalf("Install(project): %v", err)
	}
	if got := strings.Join(initArgs, " "); got != "--agents both --skills home --model claude=sonnet --model opencode=opencode-go/x" {
		t.Errorf("init args = %q", got)
	}

	if err := r.Install(false, persona.SelectionBoth, persona.SkillsHome, models); err != nil {
		t.Fatalf("Install(machine): %v", err)
	}
	if got := strings.Join(setupArgs, " "); got != "--agents both --model claude=sonnet --model opencode=opencode-go/x" {
		t.Errorf("setup args = %q", got)
	}
}

// TestTUIWalksTheRouterTable: every screen has a row, and walking forward then
// back returns to where it started. A screen without a row is a screen the
// keyboard can enter and not leave, and the conditional screens are walked past
// in both directions instead of being hardcoded in two switches (0336).
