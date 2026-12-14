package tui

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// seedOffReviewFile rewrites the seeded project's review file with the switch
// off and the lenses the hub tests start from, so a hub edit is measured
// against a file that stands with review off (0490).
func seedOffReviewFile(t *testing.T, dir string) {
	t.Helper()
	config, err := reviewtoml.Render(review.ProjectConfig{
		Mode:   review.ModeOff,
		Lenses: map[string]string{"reliability": "opencode-go/deepseek-v4.1-flash"},
	})
	if err != nil {
		t.Fatalf("reviewtoml.Render: %v", err)
	}
	writeFile(t, dir, filepath.FromSlash(review.ModePath), string(config))
}

// hubLensModel opens a wizard over a real seeded project whose review is off,
// in the hub's models section, with the install/voice/review verbs stubbed so
// only the models write reaches the file (0490).
func hubLensModel(t *testing.T) (string, tuiModel) {
	t.Helper()
	plainTUI(t)
	dir := t.TempDir()
	seedTUIProject(t, dir)
	seedOffReviewFile(t, dir)
	withTempHome(t)

	state, err := detectTUIState(dir)
	if err != nil {
		t.Fatalf("detectTUIState: %v", err)
	}
	m := newTUIModel(state)
	m.dir = dir
	runner := newTUIRunner(dir)
	noopArgs := func(string, []string, io.Writer, io.Writer) int { return 0 }
	noopIO := func(string, []string, io.Reader, io.Writer, io.Writer) int { return 0 }
	runner.initFn = noopArgs
	runner.setupFn = func([]string, io.Writer, io.Writer) int { return 0 }
	runner.levelFn = noopIO
	runner.modeFn = noopArgs
	m.run = runner
	return dir, toModels(t, m)
}

// downToLens walks the models cursor from the verifier row to a lens row,
// however many client rows the seeded selection drew before the lenses (0490).
func downToLens(t *testing.T, m tuiModel, lens string) tuiModel {
	t.Helper()
	at := slices.Index(m.modelRows(), lens)
	if at < 0 {
		t.Fatalf("the models section has no %q row: %v", lens, m.modelRows())
	}
	for i := 0; i < at; i++ {
		m, _ = press(t, m, downKey)
	}
	return m
}

// TestTheModelsSectionListsTheFourLensesSeededFromTheFile: the hub's models
// section carries the four lens rows after the verifier and the clients, in
// the review screen's order, showing the model the file declares and the
// session fallback for the ones it does not (0490).
func TestTheModelsSectionListsTheFourLensesSeededFromTheFile(t *testing.T) {
	_, m := hubLensModel(t)

	view := m.View()
	positions := []int{}
	for _, lens := range []string{"risk", "readability", "reliability", "resilience"} {
		at := strings.Index(view, lens)
		if at < 0 {
			t.Fatalf("the models section does not list the %q lens:\n%s", lens, view)
		}
		positions = append(positions, at)
	}
	for i := 1; i < len(positions); i++ {
		if positions[i] <= positions[i-1] {
			t.Fatalf("the lens rows are out of the review screen's order: %v\n%s", positions, view)
		}
	}
	if !strings.Contains(view, "opencode-go/deepseek-v4.1-flash") {
		t.Errorf("the reliability row does not show the model the file carries:\n%s", view)
	}
	if !strings.Contains(view, "(la sesión)") {
		t.Errorf("an unset lens does not name the session fallback:\n%s", view)
	}
}

// TestTheHubLensPickerWritesTheSharedLensTable: a lens chosen with the hub's
// picker lands in the same table the review screen reads, never in the
// models section's pending map, so the install screen shows it in this run
// (0490).
func TestTheHubLensPickerWritesTheSharedLensTable(t *testing.T) {
	plainTUI(t)
	in := wizard()
	m := newTUIModel(in)
	m.run = &fakeRun{catalog: []string{"a/one", "b/two"}, catalogOK: true}
	m, cmd := openModelsSection(t, m)
	m = deliver(t, m, cmd)

	m = downToLens(t, m, "risk")
	m, _ = press(t, m, enterKey)
	if !m.pickingModel {
		t.Fatal("pickingModel = false, want the host's list open on the lens row")
	}
	// The choices are the empty value first, then the catalog: two downs land
	// on b/two.
	m, _ = press(t, m, downKey)
	m, _ = press(t, m, downKey)
	m, _ = press(t, m, enterKey)

	if m.pickingModel || m.editing {
		t.Fatalf("picking = %v editing = %v, want both closed", m.pickingModel, m.editing)
	}
	if got := m.state.Models["risk"]; got != "b/two" {
		t.Fatalf("risk = %q, want the picked entry in the shared lens table", got)
	}
	if _, ok := m.modelPending["risk"]; ok {
		t.Fatalf("risk = %q, want no pending entry: the hub shares the lens table", m.modelPending["risk"])
	}

	m.step = stepReview
	m.reviewCursor = 1 // modo -> risk
	if view := m.View(); !strings.Contains(view, "b/two") {
		t.Errorf("the review screen does not reflect the hub edit:\n%s", view)
	}
}

// TestTheHubLensEditorClearsALensToTheSessionModel: clearing a lens in the
// hub removes it from the shared table, which is the session fallback, and
// the review screen reads the same absence (0490).
func TestTheHubLensEditorClearsALensToTheSessionModel(t *testing.T) {
	in := wizard()
	in.Models = map[string]string{"reliability": "opencode-go/x"}
	m := toModels(t, newTUIModel(in))
	m = downToLens(t, m, "reliability")

	m, _ = press(t, m, enterKey)
	if !m.editing {
		t.Fatal("editing = false, want the line editor open")
	}
	if m.buffer != "opencode-go/x" {
		t.Fatalf("buffer = %q, want the value the file carries", m.buffer)
	}
	for i := 0; i < len("opencode-go/x"); i++ {
		m, _ = press(t, m, backspaceKey)
	}
	m, _ = press(t, m, enterKey)

	if _, ok := m.state.Models["reliability"]; ok {
		t.Fatalf("reliability = %q, want the line removed from the shared table", m.state.Models["reliability"])
	}
	if _, ok := m.modelPending["reliability"]; ok {
		t.Fatalf("reliability = %q, want no pending entry", m.modelPending["reliability"])
	}
}

// TestTheHubLensEditWritesTheReviewFileWhileTheReviewIsOff: a lens fixed in
// the hub is inert configuration while the switch is off -the apply writes
// the lens table and the file's mode stays off (0490).
func TestTheHubLensEditWritesTheReviewFileWhileTheReviewIsOff(t *testing.T) {
	dir, m := hubLensModel(t)
	m = downToLens(t, m, "risk")
	m, _ = press(t, m, enterKey)
	if !m.editing {
		t.Fatal("editing = false, want the line editor open")
	}
	m = typeModel(t, m, "sharp/model")
	m, _ = press(t, m, enterKey)

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if m.step != stepApply || !m.applied || m.result.Code != 0 {
		t.Fatalf("apply = step %d applied %v code %d (%s), want a clean apply", m.step, m.applied, m.result.Code, m.result.Message)
	}

	stored, err := os.ReadFile(filepath.Join(dir, "odd", "review.toml"))
	if err != nil {
		t.Fatalf("read odd/review.toml: %v", err)
	}
	for _, want := range []string{`mode = "off"`, `risk = "sharp/model"`, `reliability = "opencode-go/deepseek-v4.1-flash"`} {
		if !strings.Contains(string(stored), want) {
			t.Errorf("the file does not carry %q:\n%s", want, stored)
		}
	}
	if strings.Contains(string(stored), `mode = "on"`) {
		t.Errorf("writing a lens flipped the review on:\n%s", stored)
	}
}

// TestTheHubLensClearWritesTheReviewFileWithoutTheLens: clearing the last
// lens model in the hub removes its line from the file at apply, while the
// switch stays off (0490).
func TestTheHubLensClearWritesTheReviewFileWithoutTheLens(t *testing.T) {
	dir, m := hubLensModel(t)
	m = downToLens(t, m, "reliability")
	m, _ = press(t, m, enterKey)
	if !m.editing {
		t.Fatal("editing = false, want the line editor open")
	}
	for i, n := 0, len(m.buffer); i < n; i++ {
		m, _ = press(t, m, backspaceKey)
	}
	m, _ = press(t, m, enterKey)

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if m.step != stepApply || !m.applied || m.result.Code != 0 {
		t.Fatalf("apply = step %d applied %v code %d (%s), want a clean apply", m.step, m.applied, m.result.Code, m.result.Message)
	}

	stored, err := os.ReadFile(filepath.Join(dir, "odd", "review.toml"))
	if err != nil {
		t.Fatalf("read odd/review.toml: %v", err)
	}
	if strings.Contains(string(stored), "reliability =") {
		t.Errorf("the cleared lens kept its line:\n%s", stored)
	}
	if !strings.Contains(string(stored), `mode = "off"`) {
		t.Errorf("clearing a lens changed the switch:\n%s", stored)
	}
}
