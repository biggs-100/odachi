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
	"github.com/biggs-100/odachi/internal/cli"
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
// in the hub is written to [subagents] with the switch left off, and the
// generated home agent file carries the model line while an unassigned
// subagent's file does not (0490).
func TestTheHubSubagentEditWritesTheFileAndRegeneratesTheAgent(t *testing.T) {
	dir, home, m := hubSubagentModel(t)
	m = downToModelRow(t, m, "reviewer")
	m, _ = press(t, m, enterKey)
	if !m.editing {
		t.Fatal("editing = false, want the line editor open on the reviewer row")
	}
	m = typeModel(t, m, "sharp/judge")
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
	for _, want := range []string{`mode = "off"`, "[subagents]", `worker = "acme/worker-x"`, `reviewer = "sharp/judge"`} {
		if !strings.Contains(string(stored), want) {
			t.Errorf("the file does not carry %q:\n%s", want, stored)
		}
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

	m.step = stepSummary
	m, _ = press(t, m, enterKey)
	if m.step != stepApply || !m.applied || m.result.Code != 0 {
		t.Fatalf("apply = step %d applied %v code %d (%s), want a clean apply", m.step, m.applied, m.result.Code, m.result.Message)
	}
	stored, err := os.ReadFile(filepath.Join(dir, "odd", "review.toml"))
	if err != nil {
		t.Fatalf("read odd/review.toml: %v", err)
	}
	if strings.Contains(string(stored), "acme/worker-x") {
		t.Errorf("the cleared assignment kept its line:\n%s", stored)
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
// the store cannot decode is never replaced by "all clients". The review table is
// written -it is the record- and the agent files are left alone, with the failure
// and the retry on the line (0490).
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
	for _, want := range []string{"odd/review.toml", "not regenerated", "agents.toml", "odachi setup or odachi init"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the failure does not name %q: %v", want, err)
		}
	}
	stored, readErr := os.ReadFile(filepath.Join(dir, "odd", "review.toml"))
	if readErr != nil {
		t.Fatalf("read odd/review.toml: %v", readErr)
	}
	for _, want := range []string{"[subagents]", `worker = "acme/worker-x"`} {
		if !strings.Contains(string(stored), want) {
			t.Errorf("the written table lost %q:\n%s", want, stored)
		}
	}
	agents := filepath.Join(home, ".config", "opencode", "agents")
	if entries, statErr := os.ReadDir(agents); statErr == nil && len(entries) > 0 {
		t.Errorf("the agent files were regenerated from a guess: %v", entries)
	}
}

// TestTheHubSaysWhatLandedWhenRegenerationFails: the review table is the record
// and lands first; when the agent files cannot be rewritten the failure says what
// was written, what was not, and the exact command that retries it (0490).
func TestTheHubSaysWhatLandedWhenRegenerationFails(t *testing.T) {
	dir := t.TempDir()
	seedTUIProject(t, dir)
	// A home that is a file: every path under it fails to be checked, which is
	// the same answer a home with a permission problem gives.
	blockedHome := filepath.Join(t.TempDir(), "home-is-a-file")
	if err := os.WriteFile(blockedHome, []byte("x"), 0o644); err != nil {
		t.Fatalf("write the blocked home: %v", err)
	}
	previous := cli.HomeDir
	cli.HomeDir = func() (string, error) { return blockedHome, nil }
	t.Cleanup(func() { cli.HomeDir = previous })
	r := newTUIRunner(dir)

	err := r.Subagents(map[string]string{"worker": "acme/worker-x"})
	if err == nil {
		t.Fatal("Subagents = nil, want the regeneration failure reported")
	}
	for _, want := range []string{"odd/review.toml keeps the subagent table", "not regenerated", "odachi setup or odachi init"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the failure does not name %q: %v", want, err)
		}
	}
	stored, readErr := os.ReadFile(filepath.Join(dir, "odd", "review.toml"))
	if readErr != nil {
		t.Fatalf("read odd/review.toml: %v", readErr)
	}
	if !strings.Contains(string(stored), `worker = "acme/worker-x"`) {
		t.Errorf("the record did not land before the failure:\n%s", stored)
	}
}
