package tui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/biggs-100/odachi/internal/app/configure"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/profile"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// rawPress sends one key without draining the command it returns: the apply
// progress tests drive the step chain one message at a time, and the catalog
// tests hold the probe's command until deliver runs it (0482).
func rawPress(t *testing.T, m tuiModel, key tea.KeyMsg) (tuiModel, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(key)
	got, ok := next.(tuiModel)
	if !ok {
		t.Fatalf("Update returned %T, want tuiModel", next)
	}
	return got, cmd
}

// stepOnce runs one command of the apply chain and feeds its message back,
// which is the one step at a time the progress tests assert (0482).
func stepOnce(t *testing.T, m tuiModel, cmd tea.Cmd) (tuiModel, tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatal("cmd = nil, want the next apply step's command")
	}
	next, nextCmd := m.Update(cmd())
	got, ok := next.(tuiModel)
	if !ok {
		t.Fatalf("Update returned %T, want tuiModel", next)
	}
	return got, nextCmd
}

// TestTUIApplyReportsProgressOneStepAtATime: confirming on the summary hands
// back a command for the first step instead of running the whole apply inside
// Update, and each step's answer draws that step done and the next one in
// progress, in today's order, until the applied state is today's (0482).
func TestTUIApplyReportsProgressOneStepAtATime(t *testing.T) {
	plainTUI(t)
	in := wizard()
	in.Models = map[string]string{"reliability": "opencode-go/x"}
	m := toSummary(t, newTUIModel(in))
	run := &fakeRun{}
	m.run = run

	m, cmd := rawPress(t, m, enterKey)
	if m.step != stepApply {
		t.Fatalf("step = %d, want the apply screen", m.step)
	}
	if cmd == nil {
		t.Fatal("cmd = nil, want the first apply step's command")
	}
	if len(run.calls) != 0 {
		t.Fatalf("calls = %v, want no step run before its command is executed", run.calls)
	}
	view := m.View()
	for _, want := range []string{cursorGlyph + " instalar y configurar los clientes", "· aplicar la voz", "· configurar el review", "· fijar el modelo de cada lente"} {
		if !strings.Contains(view, want) {
			t.Errorf("the in-flight frame does not carry %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "✓") {
		t.Errorf("the in-flight frame already marks a step done:\n%s", view)
	}
	if strings.Contains(view, "la configuración quedó aplicada") {
		t.Errorf("the in-flight frame already claims the apply finished:\n%s", view)
	}

	wantCalls := []string{"install", "voice", "review", "models"}
	for i, want := range wantCalls {
		m, cmd = stepOnce(t, m, cmd)
		if got := strings.Join(run.calls, ","); got != strings.Join(wantCalls[:i+1], ",") {
			t.Fatalf("after step %d calls = %q, want the steps up to %q", i+1, got, want)
		}
		view = m.View()
		if !strings.Contains(view, "✓ "+planLabel(want)) {
			t.Errorf("after step %d the frame does not mark %q done:\n%s", i+1, want, view)
		}
		if i+1 < len(wantCalls) {
			if !strings.Contains(view, cursorGlyph+" "+planLabel(wantCalls[i+1])+" …") {
				t.Errorf("after step %d the frame does not draw %q in progress:\n%s", i+1, wantCalls[i+1], view)
			}
		}
	}
	if cmd != nil {
		t.Fatal("cmd != nil after the last step, want the chain finished")
	}
	if !m.applied {
		t.Fatal("applied = false after the chain drained, want the applied state")
	}
	if view := m.View(); !strings.Contains(view, "la configuración quedó aplicada") {
		t.Errorf("the finished frame lost the applied message:\n%s", view)
	}
}

// planLabel is the label the plan gives one core operation, by the fake's name
// for the runner call that runs it.
func planLabel(call string) string {
	state := configure.State{
		Clients: persona.SelectionBoth, Skills: persona.SkillsHome,
		Voice: "novato", VoiceScope: configure.VoiceProject,
		ReviewMode: review.ModeOn, LensModels: map[string]string{"reliability": "opencode-go/x"},
	}
	for _, op := range configure.Plan(state) {
		if op.ID == call {
			return op.Label
		}
	}
	return call
}

// TestTUIApplyFailureStopsTheChainAndEscWorksAgain: a failed step is drawn
// with its error, the core steps behind it stay pending and are never invoked,
// the chain ends there, and esc leaves the finished screen as it did (0482).
func TestTUIApplyFailureStopsTheChainAndEscWorksAgain(t *testing.T) {
	plainTUI(t)
	in := wizard()
	in.Models = map[string]string{"reliability": "opencode-go/x"}
	m := toSummary(t, newTUIModel(in))
	run := &fakeRun{failAt: "voice"}
	m.run = run

	m, cmd := rawPress(t, m, enterKey)
	m, cmd = stepOnce(t, m, cmd) // install
	m, cmd = stepOnce(t, m, cmd) // voice fails

	if cmd != nil {
		t.Fatal("cmd != nil after the failed step, want the chain stopped")
	}
	if got := strings.Join(run.calls, ","); got != "install,voice" {
		t.Fatalf("calls = %q, want install,voice: later steps must never run", got)
	}
	if !m.applied {
		t.Fatal("applied = false after the failure, want the finished state")
	}
	view := m.View()
	for _, want := range []string{"✗ aplicar la voz: the operation failed", "· configurar el review", "· fijar el modelo de cada lente"} {
		if !strings.Contains(view, want) {
			t.Errorf("the failed frame does not carry %q:\n%s", want, view)
		}
	}

	m, _ = rawPress(t, m, escKey)
	if m.step != stepSummary {
		t.Fatalf("esc after the failure landed on step %d, want summary", m.step)
	}
}

// TestTUIApplyIgnoresEscAndQWhileApplying: while a step is in flight neither
// esc nor q abandons the apply and enter does nothing, but ctrl+c keeps its
// global precedence; once the chain finishes q quits again (0482).
func TestTUIApplyIgnoresEscAndQWhileApplying(t *testing.T) {
	plainTUI(t)
	in := wizard()
	in.Models = map[string]string{"reliability": "opencode-go/x"}
	m := toSummary(t, newTUIModel(in))
	m.run = &fakeRun{}

	m, cmd := rawPress(t, m, enterKey)
	if cmd == nil {
		t.Fatal("cmd = nil, want the first apply step's command")
	}
	before := m.View()
	for name, key := range map[string]tea.KeyMsg{"esc": escKey, "q": qKey, "enter": enterKey} {
		next, got := rawPress(t, m, key)
		if got != nil {
			t.Errorf("%s mid-apply returned a command, want none", name)
		}
		if next.step != stepApply {
			t.Errorf("%s mid-apply landed on step %d, want the apply screen", name, next.step)
		}
		if view := next.View(); view != before {
			t.Errorf("%s mid-apply changed the frame:\n--- before ---\n%s\n--- after ---\n%s", name, before, view)
		}
	}

	_, quit := rawPress(t, m, tea.KeyMsg{Type: tea.KeyCtrlC})
	if quit == nil {
		t.Fatal("ctrl+c mid-apply returned no command, want tea.Quit")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Fatal("ctrl+c mid-apply does not quit")
	}

	for cmd != nil {
		m, cmd = stepOnce(t, m, cmd)
	}
	_, quit = rawPress(t, m, qKey)
	if quit == nil {
		t.Fatal("q after the apply returned no command, want tea.Quit")
	}
}

// TestTUIApplyFieldReaffirmStillRunsAfterCoreFailure pins today's per-flow
// semantics: the core plan stops at its failure and the limits write behind it
// never runs, but the field reaffirm the voice op needs still runs -one flow
// stops, the other continues, exactly as the synchronous apply left it (0482).
func TestTUIApplyFieldReaffirmStillRunsAfterCoreFailure(t *testing.T) {
	plainTUI(t)
	in := limitedState()
	in.Models = map[string]string{"reliability": "opencode-go/x"}
	in.Axes = []profile.Axis{{Name: "output", Allowed: []string{"json", "detail"}, Value: "json"}}
	m := toSummary(t, newTUIModel(in))
	run := &fakeRun{failAt: "voice"}
	m.run = run
	m.edited = map[string]string{"output": "detail"}
	m.limitsPending[limitMaxPromptKB] = 200

	m, cmd := rawPress(t, m, enterKey)
	for cmd != nil {
		m, cmd = stepOnce(t, m, cmd)
	}

	if got := strings.Join(run.calls, ","); got != "install,voice,field" {
		t.Fatalf("calls = %q, want install,voice,field", got)
	}
	view := m.View()
	for _, want := range []string{"✗ aplicar la voz: the operation failed", "· configurar el review", "✓ reafirmar output=detail"} {
		if !strings.Contains(view, want) {
			t.Errorf("the finished frame does not carry %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "fijar los límites") {
		t.Errorf("the limits step was drawn after the core failure:\n%s", view)
	}
}

// TestTUICancelBeforeApplyLeavesTheRunnerAlone: q on the summary is the way out
// that writes nothing.
func TestTUICancelBeforeApplyLeavesTheRunnerAlone(t *testing.T) {
	m := toSummary(t, newTUIModel(wizard()))
	run := &fakeRun{}
	m.run = run

	_, cmd := press(t, m, qKey)

	if len(run.calls) != 0 {
		t.Fatalf("calls = %q, want none", strings.Join(run.calls, ","))
	}
	if cmd == nil {
		t.Fatal("cmd = nil, want tea.Quit")
	}
}

// TestTUIRunnerInstallChoosesInitOrSetup: a project is initialized, a folder that
// is not one configures the machine only.
func TestTUIRunnerInstallChoosesInitOrSetup(t *testing.T) {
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

	if err := r.Install(true, persona.SelectionOpenCode, persona.SkillsProject, nil); err != nil {
		t.Fatalf("Install(project): %v", err)
	}
	if got := strings.Join(initArgs, " "); got != "--agents opencode --skills project" {
		t.Fatalf("init args = %q", got)
	}

	if err := r.Install(false, persona.SelectionBoth, persona.SkillsHome, nil); err != nil {
		t.Fatalf("Install(machine): %v", err)
	}
	if got := strings.Join(setupArgs, " "); got != "--agents both" {
		t.Fatalf("setup args = %q", got)
	}
}

// TestTUIRunnerReportsTheVerbError: the verb's own first line is the failure the
// apply screen shows.
func TestTUIRunnerReportsTheVerbError(t *testing.T) {
	r := newTUIRunner("proyecto")
	r.initFn = func(_ string, _ []string, _, stderr io.Writer) int {
		_, _ = fmt.Fprintln(stderr, "odachi: the store is broken")
		return 1
	}

	err := r.Install(true, persona.SelectionBoth, persona.SkillsHome, nil)
	if err == nil || !strings.Contains(err.Error(), "the store is broken") {
		t.Fatalf("err = %v, want the verb's line", err)
	}
}

// TestTUIRunnerModelsWritesTheFile: the lens table reaches the machine's
// global review file through the same writer `review mode` uses, and the
// project gains no review file from the write (0495).
func TestTUIRunnerModelsWritesTheFile(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)
	withTempHome(t)
	r := newTUIRunner(dir)

	if err := r.Models(map[string]string{"reliability": "opencode-go/x"}); err != nil {
		t.Fatalf("Models: %v", err)
	}
	global := readGlobalReview(t)
	if !strings.Contains(global, `reliability = "opencode-go/x"`) {
		t.Errorf("the global file does not carry the model:\n%s", global)
	}
	if _, err := os.Stat(filepath.Join(dir, "odd", "review.toml")); !os.IsNotExist(err) {
		t.Errorf("the hub write created the project's review file (stat err = %v), want it untouched", err)
	}
}

// TestTUIRunnerFieldWritesTheProfile: the editor's apply row reaches level.Set over
// a real project, and Axes reads the same file back: the two halves of the editor
// are pinned together instead of only against a fake (0336).
func TestTUIRunnerFieldWritesTheProfile(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)
	withTempHome(t)
	r := newTUIRunner(dir)

	if err := r.Field("output", "detail"); err != nil {
		t.Fatalf("Field: %v", err)
	}
	stored, err := os.ReadFile(filepath.Join(dir, "odd", "profile.toml"))
	if err != nil {
		t.Fatalf("read odd/profile.toml: %v", err)
	}
	if !strings.Contains(strings.Join(strings.Fields(string(stored)), " "), `output = "detail"`) {
		t.Errorf("the file does not carry the value:\n%s", stored)
	}

	axes, err := r.Axes()
	if err != nil {
		t.Fatalf("Axes: %v", err)
	}
	for _, axis := range axes {
		if axis.Name == "output" && axis.Value != "detail" {
			t.Errorf("Axes reads output = %q, want the value just written", axis.Value)
		}
	}
}

// TestTUIReviewScreenTogglesTheMode: the switch is one row, and enter flips it.
func TestTUIReviewScreenTogglesTheMode(t *testing.T) {
	m := toReview(t, newTUIModel(wizard()))

	m, _ = press(t, m, enterKey)
	if m.state.Review != review.ModeOff {
		t.Fatalf("Review = %q, want off", m.state.Review)
	}
	m, _ = press(t, m, enterKey)
	if m.state.Review != review.ModeOn {
		t.Fatalf("Review = %q, want on", m.state.Review)
	}
}

// TestTUIReviewScreenEditsALensModel: a lens row opens a line editor, and the
// identifier is saved on enter.
func TestTUIReviewScreenEditsALensModel(t *testing.T) {
	m := toReview(t, newTUIModel(wizard()))
	m, _ = press(t, m, downKey) // modo -> risk
	m, _ = press(t, m, enterKey)

	if !m.editing {
		t.Fatal("editing = false, want the line editor open")
	}
	m, _ = press(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("opencode-go/x")})
	m, _ = press(t, m, enterKey)

	if m.editing {
		t.Fatal("editing = true, want the editor closed")
	}
	if got := m.state.Models["risk"]; got != "opencode-go/x" {
		t.Fatalf("risk = %q, want opencode-go/x", got)
	}
}

// TestTUIReviewScreenRefusesAModelThatIsNotAnIdentifier: the editor stays open
// and the table is untouched.
func TestTUIReviewScreenRefusesAModelThatIsNotAnIdentifier(t *testing.T) {
	m := toReview(t, newTUIModel(wizard()))
	m, _ = press(t, m, downKey) // modo -> risk
	m, _ = press(t, m, enterKey)
	m, _ = press(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a b")})
	m, _ = press(t, m, enterKey)

	if !m.editing {
		t.Fatal("editing = false, want the editor still open")
	}
	if m.editErr == "" {
		t.Fatal("editErr is empty, want the refusal on the screen")
	}
	if _, ok := m.state.Models["risk"]; ok {
		t.Fatalf("risk was saved: %q", m.state.Models["risk"])
	}
}

// TestTUIReviewScreenRemovesAModelWhenCleared: an empty value means the lens has
// no model of its own, and the line goes away.
func TestTUIReviewScreenRemovesAModelWhenCleared(t *testing.T) {
	in := wizard()
	in.Models = map[string]string{"reliability": "opencode-go/x"}
	m := toReview(t, newTUIModel(in))

	for i := 0; i < 3; i++ { // modo -> risk -> readability -> reliability
		m, _ = press(t, m, downKey)
	}
	m, _ = press(t, m, enterKey)
	for i := 0; i < len("opencode-go/x"); i++ {
		m, _ = press(t, m, backspaceKey)
	}
	m, _ = press(t, m, enterKey)

	if _, ok := m.state.Models["reliability"]; ok {
		t.Fatalf("reliability = %q, want the line removed", m.state.Models["reliability"])
	}
}

// TestTUIReviewScreenTabReachesTheSummary: tab leaves the review screen, and the
// summary shows the model that will be written.
func TestTUIReviewScreenTabReachesTheSummary(t *testing.T) {
	in := wizard()
	in.Models = map[string]string{"reliability": "opencode-go/x"}
	m := toReview(t, newTUIModel(in))
	m, _ = press(t, m, tabKey)

	if m.step != stepSummary {
		t.Fatalf("step = %d, want summary", m.step)
	}
	if !strings.Contains(m.View(), "reliability=opencode-go/x") {
		t.Errorf("the summary does not show the lens model:\n%s", m.View())
	}
}

// TestTUIReviewScreenEscapesToVoice: back is one screen, also from the review.
func TestTUIReviewScreenEscapesToVoice(t *testing.T) {
	m := toReview(t, newTUIModel(wizard()))
	m, _ = press(t, m, escKey)
	if m.step != stepVoice {
		t.Fatalf("step = %d, want voice", m.step)
	}
}

// TestTUIDetectsTheState: the first screen starts from what the project already
// chose, not from the wizard's defaults. The models section reads the verifier's
// key and each client's own file; the limits section reads the four scalars from
// the same file, normalized the way the writer reads them (0337, 0342).
