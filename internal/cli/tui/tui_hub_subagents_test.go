package tui

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/biggs-100/odachi/internal/adapters/reviewtoml"
	"github.com/biggs-100/odachi/internal/app/configure"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// seedSubagentReviewFile rewrites the seeded project's review file with the
// switch off and a subagent table, so a hub edit is measured against the file
// the wizard read (0490).
func seedSubagentReviewFile(t *testing.T, dir string) {
	t.Helper()
	config, err := reviewtoml.Render(review.ProjectConfig{
		Mode:      review.ModeOff,
		Subagents: map[string]string{"worker": "acme/worker-x"},
	})
	if err != nil {
		t.Fatalf("reviewtoml.Render: %v", err)
	}
	writeFile(t, dir, filepath.FromSlash(review.ModePath), string(config))
}

// hubSubagentModel opens a wizard over a real seeded project whose review is
// off, in the hub's models section, with the install/voice/review verbs
// stubbed so only the models writes reach the disk (0490).
func hubSubagentModel(t *testing.T) (string, string, tuiModel) {
	t.Helper()
	plainTUI(t)
	dir := t.TempDir()
	seedTUIProject(t, dir)
	seedSubagentReviewFile(t, dir)
	home := withTempHome(t)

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
	return dir, home, toModels(t, m)
}

// TestTheModelsSectionListsTheSubagentsAfterTheLenses: the hub carries the
// three subagent rows after the lenses, showing the model the file declares
// and the session fallback for the ones it does not (0490).
func TestTheModelsSectionListsTheSubagentsAfterTheLenses(t *testing.T) {
	_, _, m := hubSubagentModel(t)
	// At the designed 80x24 the ninth row waits below the fold; a taller
	// terminal shows the whole section at once (0490).
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = next.(tuiModel)

	view := m.View()
	lensAt := strings.Index(view, "resilience")
	workerAt := strings.Index(view, "worker")
	verifyAt := strings.Index(view, "verify")
	reviewerAt := strings.Index(view, "reviewer")
	for name, at := range map[string]int{"worker": workerAt, "verify": verifyAt, "reviewer": reviewerAt} {
		if at < 0 {
			t.Fatalf("the models section does not list the %q subagent:\n%s", name, view)
		}
	}
	if lensAt < 0 || lensAt >= workerAt || workerAt >= verifyAt || verifyAt >= reviewerAt {
		t.Fatalf("the subagent rows are not after the lenses in order:\n%s", view)
	}
	if !strings.Contains(view, "acme/worker-x") {
		t.Errorf("the worker row does not show the model the file carries:\n%s", view)
	}
	if !strings.Contains(view, "(la sesión)") {
		t.Errorf("an unset subagent does not name the session fallback:\n%s", view)
	}
}

// TestTheHubSubagentEditWritesTheFileAndRegeneratesTheAgent: a subagent fixed
// in the hub is written to the machine global's [subagents] with no switch
// written anywhere -the project's off stands- and the generated home agent
// file carries the model line while an unassigned subagent's file does not
// (0490, retargeted by 0495).
func TestTheHubSubagentEditWritesTheFileAndRegeneratesTheAgent(t *testing.T) {
	dir, home, m := hubSubagentModel(t)
	m = downToModelRow(t, m, "reviewer")
	m, _ = press(t, m, enterKey)
	if !m.editing {
		t.Fatal("editing = false, want the line editor open on the reviewer row")
	}
	m = typeModel(t, m, "sharp/judge")
	m, _ = press(t, m, enterKey)
	before := projectReview(t, dir)

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if m.step != stepApply || !m.applied || m.result.Code != 0 {
		t.Fatalf("apply = step %d applied %v code %d (%s), want a clean apply", m.step, m.applied, m.result.Code, m.result.Message)
	}

	global := readGlobalReview(t)
	for _, want := range []string{"[subagents]", `worker = "acme/worker-x"`, `reviewer = "sharp/judge"`} {
		if !strings.Contains(global, want) {
			t.Errorf("the global file does not carry %q:\n%s", want, global)
		}
	}
	if strings.Contains(global, "mode =") {
		t.Errorf("writing subagents wrote a switch into the global file:\n%s", global)
	}
	if stored := projectReview(t, dir); stored != before {
		t.Errorf("the hub subagent write touched the project file:\n%s\nwant untouched:\n%s", stored, before)
	}

	reviewer, err := os.ReadFile(filepath.Join(home, ".config", "opencode", "agents", "odachi-reviewer.md"))
	if err != nil {
		t.Fatalf("read the regenerated reviewer: %v", err)
	}
	if !strings.Contains(string(reviewer), "\nmodel: sharp/judge\n") {
		t.Errorf("the regenerated reviewer does not declare its model:\n%s", reviewer)
	}
	worker, err := os.ReadFile(filepath.Join(home, ".config", "opencode", "agents", "odachi-worker.md"))
	if err != nil {
		t.Fatalf("read the regenerated worker: %v", err)
	}
	if !strings.Contains(string(worker), "\nmodel: acme/worker-x\n") {
		t.Errorf("the seeded worker assignment was lost in regeneration:\n%s", worker)
	}
	verify, err := os.ReadFile(filepath.Join(home, ".config", "opencode", "agents", "odachi-verify.md"))
	if err != nil {
		t.Fatalf("read the regenerated verifier: %v", err)
	}
	if strings.Contains(string(verify), "\nmodel:") {
		t.Errorf("the unassigned verifier declares a model:\n%s", verify)
	}
}

// TestTheHubSubagentClearRemovesTheAssignment: clearing a subagent row removes
// it from the shared table -the session fallback- and the regenerated file
// loses its model line (0490).
func TestTheHubSubagentClearRemovesTheAssignment(t *testing.T) {
	dir, home, m := hubSubagentModel(t)
	m = downToModelRow(t, m, "worker")
	m, _ = press(t, m, enterKey)
	if !m.editing {
		t.Fatal("editing = false, want the line editor open on the worker row")
	}
	for i, n := 0, len(m.buffer); i < n; i++ {
		m, _ = press(t, m, backspaceKey)
	}
	m, _ = press(t, m, enterKey)
	if _, ok := m.state.Subagents["worker"]; ok {
		t.Fatalf("worker = %q, want the assignment removed", m.state.Subagents["worker"])
	}
	before := projectReview(t, dir)

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if m.step != stepApply || !m.applied || m.result.Code != 0 {
		t.Fatalf("apply = step %d applied %v code %d (%s), want a clean apply", m.step, m.applied, m.result.Code, m.result.Message)
	}
	global := readGlobalReview(t)
	if strings.Contains(global, "acme/worker-x") {
		t.Errorf("the cleared assignment kept its line in the global file:\n%s", global)
	}
	if stored := projectReview(t, dir); stored != before {
		t.Errorf("clearing a subagent touched the project file:\n%s\nwant untouched:\n%s", stored, before)
	}
	worker, err := os.ReadFile(filepath.Join(home, ".config", "opencode", "agents", "odachi-worker.md"))
	if err != nil {
		t.Fatalf("read the regenerated worker: %v", err)
	}
	if strings.Contains(string(worker), "\nmodel:") {
		t.Errorf("the regenerated worker still declares a model:\n%s", worker)
	}
}

// TestTheHubSubagentFailureReachesTheApplyLine: the apply chain does not
// swallow a failed regeneration: the step is drawn failed with its reason, and
// the result line carries it (0490).
func TestTheHubSubagentFailureReachesTheApplyLine(t *testing.T) {
	plainTUI(t)
	in := wizard()
	in.Subagents = map[string]string{"worker": "acme/worker-x"}
	m := toSummary(t, newTUIModel(in))
	m.subagentsFromHub = true
	m.run = &fakeRun{failAt: "subagents"}

	m, cmd := rawPress(t, m, enterKey)
	for cmd != nil {
		m, cmd = stepOnce(t, m, cmd)
	}

	if m.result.Code != configure.CodeBlocked {
		t.Fatalf("result = %d, want the blocked code", m.result.Code)
	}
	want := "fijar el modelo de cada subagente: the operation failed"
	if !strings.Contains(m.result.Message, want) {
		t.Errorf("the result line = %q, want it to carry %q", m.result.Message, want)
	}
	if view := m.View(); !strings.Contains(view, "✗ "+want) {
		t.Errorf("the screen does not draw the failure:\n%s", view)
	}
}

// TestTheHubNamesAnUnresolvableSelectionAndKeepsTheFiles: a stored client choice
// the store cannot decode is never replaced by "all clients". The subagent
// table is written to the machine global -it is the record- and the agent
// files are left alone, with the failure and the retry on the line (0490).
func TestTheHubNamesAnUnresolvableSelectionAndKeepsTheFiles(t *testing.T) {
	dir := t.TempDir()
	seedTUIProject(t, dir)
	home := withTempHome(t)
	writeFile(t, dir, ".git/odachi/agents.toml", "schema = 1\nagents = \"everyone\"\n")
	r := newTUIRunner(dir)

	err := r.Subagents(map[string]string{"worker": "acme/worker-x"})
	if err == nil {
		t.Fatal("Subagents = nil, want the client selection it could not resolve named")
	}
	for _, want := range []string{"the global review file keeps the subagent table", "not regenerated", "agents.toml", "odachi setup or odachi init"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the failure does not name %q: %v", want, err)
		}
	}
	global := readGlobalReview(t)
	for _, want := range []string{"[subagents]", `worker = "acme/worker-x"`} {
		if !strings.Contains(global, want) {
			t.Errorf("the written global table lost %q:\n%s", want, global)
		}
	}
	agents := filepath.Join(home, ".config", "opencode", "agents")
	if entries, statErr := os.ReadDir(agents); statErr == nil && len(entries) > 0 {
		t.Errorf("the agent files were regenerated from a guess: %v", entries)
	}
}

// TestTheHubSaysWhatLandedWhenRegenerationFails: the subagent table is the
// record and lands first -in the machine global since 0495-; when the agent
// files cannot be rewritten the failure says what was written, what was
// not, and the exact command that retries it (0490).
//
// The failure is injected at the agents destination only: a regular file
// where the agents folder belongs. Blocking the whole home (the pre-0495
// setup) no longer works, because the record itself now lands under the
// home and would fail first -the failure under test is regeneration's, and
// the landed-files report must stay accurate about the record that did
// land.
func TestTheHubSaysWhatLandedWhenRegenerationFails(t *testing.T) {
	dir := t.TempDir()
	seedTUIProject(t, dir)
	home := withTempHome(t)
	writeFile(t, home, ".config/opencode/agents", "x")
	r := newTUIRunner(dir)

	err := r.Subagents(map[string]string{"worker": "acme/worker-x"})
	if err == nil {
		t.Fatal("Subagents = nil, want the regeneration failure reported")
	}
	for _, want := range []string{"the global review file keeps the subagent table", "not regenerated", "odachi setup or odachi init"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the failure does not name %q: %v", want, err)
		}
	}
	global := readGlobalReview(t)
	if !strings.Contains(global, `worker = "acme/worker-x"`) {
		t.Errorf("the record did not land before the failure:\n%s", global)
	}
	// Absence is proven by ANY stat error, not os.IsNotExist alone: on
	// Windows stat-ing under the blocking file reports not-exist (ENOENT),
	// but on Unix it reports ENOTDIR ("not a directory") -both mean no
	// agent file was written, and IsNotExist rejects the Unix answer.
	// Only a successful stat is the failure here.
	if _, statErr := os.Stat(filepath.Join(home, ".config", "opencode", "agents", "odachi-worker.md")); statErr == nil {
		t.Errorf("an agent file exists despite the blocked destination, want regeneration to have written nothing")
	}
}
