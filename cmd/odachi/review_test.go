package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/hostmodel"
	"github.com/biggs-100/odachi/internal/cli"
	"github.com/biggs-100/odachi/internal/domain/layout"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// headOf is the commit the repository is on: the base a feature starts from.
func headOf(t *testing.T, dir string) string {
	t.Helper()
	out, err := gitCommand("-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("git rev-parse HEAD: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// commitAll commits everything in dir, so the next change is a real diff against
// a base. A review needs a base to compare against, and a review of nothing is
// not a review.
func commitAll(t *testing.T, dir, message string) {
	t.Helper()
	commands := [][]string{
		{"add", "--all"},
		{"-c", "user.email=odachi@example.com", "-c", "user.name=odachi", "commit", "-q", "-m", message},
	}
	for _, args := range commands {
		cmd := gitCommand(append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
}

// commitEmpty records a historical declaration without moving the candidate's
// uncommitted paths into the range a verdict has to declare.
func commitEmpty(t *testing.T, dir, message string) {
	t.Helper()
	cmd := gitCommand("-C", dir,
		"-c", "user.email=odachi@example.com", "-c", "user.name=odachi",
		"commit", "--allow-empty", "-q", "-m", message)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit --allow-empty: %v: %s", err, out)
	}
}

// reviewsIn lists the verdict files inside the clone's store.
//
// declared is the inspection a complete answer carries: every path the fixture's
// repository changed, asked of git the way the gate measures it. A hardcoded list
// drifts the moment a fixture seeds one more file, and the drift reads as a gate
// refusing the wrong thing.
func declared(t *testing.T, dir string) string {
	t.Helper()
	cmd := gitCommand("-C", dir, "status", "--porcelain", "--untracked-files=all")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git status: %v", err)
	}

	paths := []string{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) < 4 {
			continue
		}
		path := strings.TrimSpace(line[3:])
		if i := strings.Index(path, " -> "); i >= 0 {
			path = path[i+4:]
		}
		paths = append(paths, path)
	}
	quoted, _ := json.Marshal(paths)
	return `"inspection":{"status":"completed","paths":` + string(quoted) + `},"model":"fixture/reviewer",`
}

// reviewsIn lists the verdicts inside the clone's store. The question each verdict
// answered is filed beside it (0088), and a test that says "nothing was stored"
// means nothing was judged.
func reviewsIn(t *testing.T, dir string) []string {
	t.Helper()

	var verdicts []string
	for _, name := range storeEntries(t, dir) {
		if strings.Contains(name, ".prompt") {
			continue
		}
		verdicts = append(verdicts, name)
	}
	return verdicts
}

// storeEntries lists everything the clone's store holds, question files included.
func storeEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, ".git", "odachi", "reviews"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatalf("reading the store: %v", err)
	}

	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// changedProject is a project with a real commit and one real change on top of
// it: the state a candidate is in when someone asks for a review.
func changedProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	initRepo(t, dir)
	seedProject(t, dir)
	writeFile(t, dir, "internal/app/turnos.go", "package app\n\nfunc Reservar() string { return \"viejo\" }\n")
	commitAll(t, dir, "primer turno")

	writeFile(t, dir, "internal/app/turnos.go", "package app\n\nfunc Reservar() string { return \"nuevo\" }\n")
	return dir
}

// TestReviewPrintsThePromptForTheCandidate: no flags prints the review prompt,
// built from the brief and the diff, with the six rules and the schema.
func TestReviewPrintsThePromptForTheCandidate(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	code, out, errOut := runDir(t, dir, []string{"review"}, "")

	if code != 0 {
		t.Fatalf("code = %d, want 0 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	for _, want := range []string{
		"# odachi review",
		"## The six rules",
		"reservar turnos",                            // the brief
		"internal/app/turnos.go",                     // the changed path
		"not an operator",                            // rule 1: the reviewer reads, it does not run
		"When in doubt, say nothing.",                // rule 2
		"BLOCKER, CRITICAL, WARNING, SUGGESTION",     // rule 3
		"No findings.",                               // rule 4
		"introduced it, activated it or worsened it", // rule 5
		"One pass per lens",                          // rule 6
		"Answer with the JSON only",                  // the answer shape
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the prompt does not contain %q\n%s", want, out)
		}
	}
	if verdicts := reviewsIn(t, dir); len(verdicts) != 0 {
		t.Errorf("the store holds %v, want no verdict", verdicts)
	}
	if files := storeEntries(t, dir); len(files) != 1 || !strings.HasSuffix(files[0], ".prompt.md") {
		t.Errorf("the store holds %v, want exactly the prompt file", files)
	}
	// The prompt has a home and the human is told where: the store copy is what an
	// agent hands to a reviewer, and stdout stays the prompt alone so a pipe into
	// that reviewer carries nothing else.
	if !strings.Contains(errOut, ".prompt.md") {
		t.Errorf("stderr does not name the prompt file: %q", errOut)
	}
	if !strings.HasPrefix(out, "# odachi review") {
		t.Errorf("stdout does not start with the prompt: %q", out)
	}
}

// TestReviewWithoutChangesHasNothingToReview: no diff, no prompt, exit 1, and not
// a single file written.
func TestReviewWithoutChangesHasNothingToReview(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)
	seedProject(t, dir)
	commitAll(t, dir, "everything committed")

	code, out, errOut := runDir(t, dir, []string{"review"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if !strings.Contains(errOut, "there is nothing to review in this tree") {
		t.Errorf("stderr %q does not say there is nothing to review", errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "odachi", "reviews")); !os.IsNotExist(err) {
		t.Errorf("the run created the store without a diff: %v", err)
	}
}

// TestReviewAttachStoresAndShowReads: the file is named after the tree, a second
// verdict for that tree is reported, and --show reads what was stored.
func TestReviewAttachStoresAndShowReads(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)
	// The answer lives outside the project: a document inside it would be part of
	// the change it judges.
	verdict := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, verdict, `{"reviewer":"humano","model":"fixture/reviewer","inspection":{"status":"completed","paths":["internal/app/turnos.go"]},"findings":[],"passes":[{"path":"internal/app/turnos.go","lens":"reliability"}]}`)

	code, out, errOut := runDir(t, dir, []string{"review", "--attach", verdict}, "")
	if code != 0 {
		t.Fatalf("attach: code = %d, want 0 (stdout: %q, stderr: %q)", code, out, errOut)
	}

	verdicts := reviewsIn(t, dir)
	if len(verdicts) != 1 {
		t.Fatalf("stored verdicts = %v, want exactly one", verdicts)
	}
	if !strings.HasSuffix(verdicts[0], ".json") {
		t.Errorf("stored file %q is not a verdict", verdicts[0])
	}

	code, out, errOut = runDir(t, dir, []string{"review", "--show"}, "")
	if code != 0 {
		t.Fatalf("show: code = %d, want 0 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	for _, want := range []string{"approved", "humano", "no findings"} {
		if !strings.Contains(out, want) {
			t.Errorf("shown review does not contain %q:\n%s", want, out)
		}
	}

	code, _, errOut = runDir(t, dir, []string{"review", "--attach", verdict}, "")
	if code != 1 {
		t.Fatalf("second attach: code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "this tree already has a verdict") {
		t.Errorf("stderr %q does not say the tree already has a verdict", errOut)
	}
}

// TestReviewShowAnotherTreeSaysThereIsNone: approval does not travel between
// trees, and the store's file name is the evidence.
func TestReviewShowAnotherTreeSaysThereIsNone(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)
	verdict := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, verdict, `{"reviewer":"humano","model":"fixture/reviewer","inspection":{"status":"completed","paths":["internal/app/turnos.go"]},"findings":[],"passes":[{"path":"internal/app/turnos.go","lens":"reliability"}]}`)
	if code, out, errOut := runDir(t, dir, []string{"review", "--attach", verdict}, ""); code != 0 {
		t.Fatalf("attach: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	// One real change later, this is a different tree with no verdict.
	writeFile(t, dir, "internal/app/turnos.go", "package app\n\nfunc Reservar() string { return \"otra vez\" }\n")

	code, _, errOut := runDir(t, dir, []string{"review", "--show"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "there is no review for this tree") {
		t.Errorf("stderr %q does not say there is no review", errOut)
	}
}

// TestReviewAttachRefusesGarbage: one Spanish line, exit 1, and no verdict file.
func TestReviewAttachRefusesGarbage(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)
	writeFile(t, dir, "veredicto.json", `{"reviewer":"humano","findings":[{"path":"a.go","severity":"MAJOR","why":"algo"}]}`)

	code, _, errOut := runDir(t, dir, []string{"review", "--attach", "veredicto.json"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "is no good") || !strings.Contains(errOut, "severity") {
		t.Errorf("stderr %q does not name what is wrong with the verdict", errOut)
	}
	if verdicts := reviewsIn(t, dir); len(verdicts) != 0 {
		t.Errorf("stored %v from an invalid verdict, want nothing", verdicts)
	}
}

// TestReviewExecFailureShowsTheOutputAndWritesNothing: a reviewer that fails is
// not a review.
func TestReviewExecFailureShowsTheOutputAndWritesNothing(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	code, out, errOut := runDir(t, dir, []string{"review", "--exec", "echo boom-chico && exit 1"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if !strings.Contains(out+errOut, "boom-chico") {
		t.Errorf("the command's output is not shown (stdout: %q, stderr: %q)", out, errOut)
	}
	if verdicts := reviewsIn(t, dir); len(verdicts) != 0 {
		t.Errorf("stored %v after a failed review, want nothing", verdicts)
	}
}

// TestReviewRefusesAPlaceholderWithoutAModel: {model} with no model behind it
// is a reviewer nobody can name, so the verb stops before it starts one.
func TestReviewRefusesAPlaceholderWithoutAModel(t *testing.T) {
	// The host is this process: cleared so the test does not depend on the
	// agent that runs the suite. It also means this test cannot be parallel.
	t.Setenv(hostmodel.EnvModel, "")
	t.Setenv(hostmodel.SessionEnv, "")

	dir := changedProject(t)
	code, _, errOut := runDir(t, dir, []string{"review", "--exec", "echo {model}"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stderr: %q)", code, errOut)
	}
	for _, want := range []string{"{model}", "--model"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr %q does not name %q", errOut, want)
		}
	}
	if verdicts := reviewsIn(t, dir); len(verdicts) != 0 {
		t.Errorf("stored %v without a model, want nothing", verdicts)
	}
}

// TestReviewModelFlagReplacesThePlaceholder: --model is the override the human
// asked for, and the command that runs is the one carrying the identity.
func TestReviewModelFlagReplacesThePlaceholder(t *testing.T) {
	t.Setenv(hostmodel.EnvModel, "")
	t.Setenv(hostmodel.SessionEnv, "")

	dir := changedProject(t)
	code, out, errOut := runDir(t, dir, []string{"review", "--exec", "echo {model}", "--model", "human/model"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1: an echo is not a verdict (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if !strings.Contains(out+errOut, "human/model") {
		t.Errorf("the resolved command is not shown (stdout: %q, stderr: %q)", out, errOut)
	}
	if strings.Contains(strings.ReplaceAll(out+errOut, "the command receives {prompt} and {model}", ""), "{model}") { // strip the refusal's contract hint: it names {model} as what was expected, so only a placeholder reaching the reviewer fails
		t.Errorf("the placeholder reached the reviewer (stdout: %q, stderr: %q)", out, errOut)
	}
}

// TestReviewFlagsAreExclusive: the three forms answer different questions, and
// asking for two at once is a mistake the CLI names.
func TestReviewFlagsAreExclusive(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	code, _, errOut := runDir(t, dir, []string{"review", "--exec", "revisor", "--show"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "do not go together") {
		t.Errorf("stderr %q does not say the flags are exclusive", errOut)
	}
}

// TestCheckRequireReviewInTheThreeSituations walks the optional gate end to end:
// without the flag the review never counts, with the flag a missing verdict is a
// human decision, and an approved one lets the gate through.
func TestCheckRequireReviewInTheThreeSituations(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	// A proof for this tree first, so the other gates are satisfied.
	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 0 {
		t.Fatalf("check --run: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	// 1. Without the flag, a missing verdict does not matter at all.
	if code, out, errOut := runDir(t, dir, []string{"check"}, ""); code != 0 {
		t.Errorf("check without the flag: code = %d, want 0 (stdout: %q, stderr: %q)", code, out, errOut)
	}

	// 2. With the flag and no verdict for this tree: exit 2, next `odachi review`.
	code, _, errOut := runDir(t, dir, []string{"check", "--require-review"}, "")
	if code != 2 {
		t.Fatalf("check --require-review without a verdict: code = %d, want 2 (stderr: %q)", code, errOut)
	}
	if !strings.Contains(errOut, "no review for this tree") || !strings.Contains(errOut, "odachi review") {
		t.Errorf("stderr %q does not name the missing review and the command", errOut)
	}

	// Storing a verdict creates the store's ignore file, so the tree moves once
	// and the proof has to be retaken. The message says exactly that. The verdict
	// says what it looked at: one pass row for the changed file, whose content
	// receipt the tool stamps.
	writeFile(t, dir, "veredicto.json", `{"reviewer":"humano","model":"fixture/reviewer","inspection":{"status":"completed","paths":["internal/app/turnos.go","veredicto.json","proof/.gitignore"]},"findings":[],"passes":[{"path":"internal/app/turnos.go","lens":"reliability"},{"path":"veredicto.json","lens":"reliability"}]}`)
	code, out, errOut := runDir(t, dir, []string{"review", "--attach", "veredicto.json"}, "")
	if code != 0 {
		t.Fatalf("attach: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	ackStored(t, dir, out)
	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 0 {
		t.Fatalf("check --run after the store appeared: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	// 3. An approved verdict with a current pass row lets the gate continue.
	code, out, errOut = runDir(t, dir, []string{"check", "--require-review"}, "")
	if code != 0 {
		t.Fatalf("check --require-review with an approved verdict: code = %d, want 0 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if !strings.Contains(out, "ready") {
		t.Errorf("stdout %q does not report the gate as ready", out)
	}
}

// TestReviewModeKeepsTheRetention: `review mode` used to rewrite the project
// file, so it had to carry the project's numbers forward instead of quietly
// resetting them to the defaults. The switch is the machine's now: the write
// lands in the global file and the project's retention survives by never
// being touched. Not parallel: the machine home is this test's own.
func TestReviewModeKeepsTheRetention(t *testing.T) {
	machine := machineHome(t)
	dir := changedProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "odd"), 0o755); err != nil {
		t.Fatalf("mkdir odd: %v", err)
	}
	project := "mode = \"on\"\nkeep_verdicts = 3\nkeep_prompts = 1\n"
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(layout.Review)),
		[]byte(project), 0o644); err != nil {
		t.Fatalf("write review.toml: %v", err)
	}

	if code, out, errOut := runDir(t, dir, []string{"review", "mode", "off"}, ""); code != 0 {
		t.Fatalf("mode off: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(layout.Review)))
	if err != nil {
		t.Fatalf("read review.toml: %v", err)
	}
	if string(data) != project {
		t.Errorf("the mode write touched the project file:\n%s\nwant it untouched:\n%s", data, project)
	}
	globalPath, err := cli.GlobalReviewPath()
	if err != nil {
		t.Fatalf("GlobalReviewPath: %v", err)
	}
	if filepath.Dir(globalPath) != machine {
		t.Fatalf("global path = %s, want under ODACHI_HOME %s", globalPath, machine)
	}
	global, err := os.ReadFile(globalPath)
	if err != nil {
		t.Fatalf("read the global file: %v", err)
	}
	if !strings.Contains(string(global), `mode = "off"`) {
		t.Errorf("global file = %q, want mode = \"off\"", global)
	}
}

// TestReviewModeOnMakesCheckRequireTheVerdict: the switch the machine file
// carries is what `check` obeys. Not parallel: the machine home is this
// test's own, so its writes cannot leak a switch into another fixture.
func TestReviewModeOnMakesCheckRequireTheVerdict(t *testing.T) {
	machineHome(t)
	dir := changedProject(t)

	if code, out, errOut := runDir(t, dir, []string{"review", "mode", "status"}, ""); code != 0 {
		t.Fatalf("mode status: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	} else if !strings.Contains(out, "review: off") {
		t.Errorf("status = %q, want the seeded project off", out)
	}

	if code, out, errOut := runDir(t, dir, []string{"review", "mode", "on"}, ""); code != 0 {
		t.Fatalf("mode on: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	globalPath, err := cli.GlobalReviewPath()
	if err != nil {
		t.Fatalf("GlobalReviewPath: %v", err)
	}
	data, err := os.ReadFile(globalPath)
	if err != nil {
		t.Fatalf("the switch was not written: %v", err)
	}
	if !strings.Contains(string(data), `mode = "on"`) {
		t.Errorf("switch = %q, want mode = \"on\" in the global file", data)
	}

	// The switch is part of the tree, so the proof taken before it is stale. Mode on
	// refuses the missing verdict even though --run has just written a fresh proof.
	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 2 || !strings.Contains(errOut, "no review for this tree") || !strings.Contains(errOut, "odachi review") {
		t.Fatalf("check under mode on: code = %d, want 2 with the missing review named (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if code, out, errOut := runDir(t, dir, []string{"check", "--no-review"}, ""); code != 0 {
		t.Fatalf("check --no-review: code = %d, want 0 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if code, _, errOut := runDir(t, dir, []string{"check", "--require-review"}, ""); code != 2 {
		t.Fatalf("check --require-review: code = %d, want 2 (stderr: %q)", code, errOut)
	}

	if code, out, errOut := runDir(t, dir, []string{"review", "mode", "off"}, ""); code != 0 {
		t.Fatalf("mode off: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if code, out, errOut := runDir(t, dir, []string{"review", "mode", "status"}, ""); code != 0 {
		t.Fatalf("mode status after off: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	} else if !strings.Contains(out, "review: off") {
		t.Errorf("status = %q, want off", out)
	}
	if code, out, errOut := runDir(t, dir, []string{"check"}, ""); code != 0 {
		t.Fatalf("check with mode off: code = %d, want 0 (stdout: %q, stderr: %q)", code, out, errOut)
	}
}

// TestReviewModeAsksOnceWhenTheFeatureCloses: the CLI reads the switch into the
// mode, and the feature's document decides the unit. An open feature is ready
// with its proof; the closed one owes the verdict of its base, and the message
// names the runnable review.
func TestReviewModeAsksOnceWhenTheFeatureCloses(t *testing.T) {
	machineHome(t)
	dir := changedProject(t)

	// The base the feature starts from is the commit the tree is on now. The
	// feature's first commit carries a valid declaration, so the close is refused
	// for its missing verdict rather than for an unrelated risk line.
	base := headOf(t, dir)
	commitAll(t, dir, "cambiar el turno\n\nRisk: none - the fixture declares no named risk\n")
	doc := taskdoc.TaskDoc{
		Title:            "turnos",
		Base:             base,
		Requirements:     []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:         []string{"reservo un turno"},
		Steps:            []taskdoc.Step{{ID: "T1", Text: "reservar un turno", Requirement: "R1"}},
		UndoWaived:       true,
		UndoWaiverReason: "the proof command is a stub: this fixture judges the review, not the suite",
		History:          []string{`L1 · "reservar turnos"`},
	}
	writeFile(t, dir, "odd/tasks/0001-turnos.md", doc.Render())
	if code, out, errOut := runDir(t, dir, []string{"review", "mode", "on"}, ""); code != 0 {
		t.Fatalf("mode on: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	// An open step: the mode asks nothing, the proof is the gate.
	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 0 {
		t.Fatalf("an open feature asked for a review: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	// The closed feature owes the verdict that judged its diff, not the commit
	// that closes it: the proof is taken, and the missing verdict refuses the run at
	// the feature's base.
	doc.Steps[0].Done = true
	doc.Steps[0].Commit = base
	writeFile(t, dir, "odd/tasks/0001-turnos.md", doc.Render())

	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 2 || !strings.Contains(errOut, "odachi review --base "+base) {
		t.Fatalf("check --run on a closed feature = %d, want 2 naming the review (stdout: %q, stderr: %q)", code, out, errOut)
	}
	code, _, errOut := runDir(t, dir, []string{"check"}, "")
	if code != 2 {
		t.Fatalf("check on a closed feature = %d, want 2 (stderr: %q)", code, errOut)
	}
	if want := "odachi review --base " + base; !strings.Contains(errOut, want) {
		t.Errorf("stderr %q does not name the runnable review %q", errOut, want)
	}

	// The hook runs `check --quiet`: a refusal still reaches stderr and keeps the
	// commit blocked, while stdout stays empty.
	if code, quietOut, quietErr := runDir(t, dir, []string{"check", "--quiet"}, ""); code != 2 || quietOut != "" || !strings.Contains(quietErr, "odachi review --base "+base) {
		t.Fatalf("the hook did not refuse the missing review: code = %d (stdout: %q, stderr: %q)", code, quietOut, quietErr)
	}
}

// TestCheckAcceptsAVerdictThatNamesTheBaseShort: a base is a commit, not a text.
// A receipt that spells it with seven characters judged exactly the same diff,
// and the gate used to refuse it - after the review was paid for.
func TestCheckAcceptsAVerdictThatNamesTheBaseShort(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)
	base := headOf(t, dir)
	commitEmpty(t, dir, "declarar el riesgo\n\nRisk: none - the fixture declares no named risk\n")

	doc := taskdoc.TaskDoc{
		Title:            "turnos",
		Base:             base,
		Requirements:     []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:         []string{"reservo un turno"},
		Steps:            []taskdoc.Step{{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: base}},
		UndoWaived:       true,
		UndoWaiverReason: "the proof command is a stub: this fixture judges the review, not the suite",
		History:          []string{`L1 · "reservar turnos"`},
	}
	writeFile(t, dir, "odd/tasks/0001-turnos.md", doc.Render())
	// The same two lines `odachi init` writes: the store and the proof are
	// evidence, not content, so taking a proof cannot change the tree it proves.
	writeFile(t, dir, ".gitignore", "/proof/\n*.bak-*\n")

	// The store arrives with the attach; the proof is taken after it, because a
	// proof is evidence about one tree and the store's own ignore file is part of
	// the project. A short spelling of the base is the same diff.
	verdict := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, verdict, `{"reviewer":"humano",`+declared(t, dir)+`"findings":[],"passes":[{"path":"internal/app/turnos.go","lens":"reliability"},{"path":".gitignore","lens":"reliability"}]}`)
	code, out, errOut := runDir(t, dir, []string{"review", "--attach", verdict, "--base", base[:7]}, "")
	if code != 0 {
		t.Fatalf("attach with a short base: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	ackStored(t, dir, out)

	code, out, errOut = runDir(t, dir, []string{"check", "--run", "echo ok", "--require-review"}, "")
	if code != 0 {
		t.Fatalf("a verdict naming the base short was refused: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
}

// TestStartWritesTheFeatureBaseEndToEnd: the wiring that reads HEAD before the
// task doc is written is the whole of "the document records where its feature
// started". Without it every document ships an empty base and the gate silently
// falls back to a verdict per tree, which is the regression the once-per-feature
// gate exists to prevent.
func TestStartWritesTheFeatureBaseEndToEnd(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)
	writeFile(t, dir, "README.md", "# demo\n")
	commitAll(t, dir, "base")
	base := headOf(t, dir)

	code, out, errOut := runDir(t, dir, []string{
		"start", "--force",
		"--outcome", "the base line is recorded",
		"--audience", "cpu",
		"--done", "the document names the commit the feature started from",
		"--exclude", "no UI",
		"--sensitive", "none",
		"--deadline", "today",
		"--learn", "how the base is read",
	}, "")
	if code != 0 {
		t.Fatalf("start: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	path := filepath.Join(dir, "odd", "tasks", "0001-the-base-line.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the task doc was not written: %v", err)
	}
	doc := taskdoc.Parse(string(data))
	if doc.Base != base {
		t.Errorf("Base = %q, want the commit the feature started from %q", doc.Base, base)
	}
}

// TestCommitMessageReadsTheStagedReviewMode: the policy Git will commit must
// decide whether the hook asks for a verdict. An unstaged mode-off draft cannot
// turn a staged mode-on code change into a ready commit.
func TestCommitMessageReadsTheStagedReviewMode(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)
	writeFile(t, dir, filepath.ToSlash(layout.Review), "mode = \"on\"\n")
	stage := gitCommand("-C", dir, "add", "--", filepath.ToSlash(layout.Review), "internal/app/turnos.go")
	if out, err := stage.CombinedOutput(); err != nil {
		t.Fatalf("stage the policy and code: %v: %s", err, out)
	}
	writeFile(t, dir, filepath.ToSlash(layout.Review), "mode = \"off\"\n")
	message := filepath.Join(dir, ".git", "COMMIT_EDITMSG")
	writeAt(t, message, "feat: reserve a slot\n\nRisk: none - the staged policy fixture declares no named risk\n")

	code, out, errOut := runDir(t, dir, []string{"check", "--message", message, "--json"}, "")

	if code != 2 {
		t.Fatalf("staged mode on with unreviewed code = %d, want 2 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	var payload struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("decode check JSON: %v: %s", err, out)
	}
	if payload.Reason != "review_missing" {
		t.Errorf("reason = %q, want review_missing (stdout: %q, stderr: %q)", payload.Reason, out, errOut)
	}
}

// TestStagedModeFilesRefusesWritesAndBackups: the commit hook only reads the
// staged policy. A mode command must never mutate the index through this adapter.
func TestStagedModeFilesRefusesWritesAndBackups(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	files := stagedModeFiles{Root: dir}
	path := filepath.Join(dir, filepath.FromSlash(layout.Review))

	if err := files.Write(path, []byte("mode = \"off\"\n")); err == nil {
		t.Error("staged mode files allowed a write")
	}
	if backup, err := files.Backup(path); err == nil || backup != "" {
		t.Errorf("Backup = %q, %v; want an empty path and a refusal", backup, err)
	}
}

// TestReviewModeRejectsAMangledSwitch: a typo in a human file blocks instead of
// silently meaning off.
func TestReviewModeRejectsAMangledSwitch(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, dir, "odd/review.toml", `mode = "maybe"`+"\n")

	code, _, errOut := runDir(t, dir, []string{"check"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stderr: %q)", code, errOut)
	}
	if !strings.Contains(errOut, "review.toml") || !strings.Contains(errOut, "on or off") {
		t.Errorf("stderr %q does not name the file and the valid values", errOut)
	}
}

// TestCheckRequireReviewReportsChangesRequested: a verdict that blocks is a human
// decision, and the sentence names the first finding that causes it.
func TestCheckRequireReviewReportsChangesRequested(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	// A proof first, then the verdict, then the proof again: the store's ignore
	// file moves the tree exactly once, when the store first appears. From then on
	// every run agrees, and that is the state this test asserts.
	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 0 {
		t.Fatalf("check --run: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	// The answer lives outside the project: a document inside it would be part of
	// the change it judges.
	verdict := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, verdict, `{
  "reviewer": "claude",
`+declared(t, dir)+`  "findings": [
    {"path": "internal/app/turnos.go", "line": 3, "severity": "CRITICAL", "causal": true,"evidence":"cited", "lens": "reliability", "proof": ["internal/app/turnos.go:3"], "why": "devuelve nuevo sin guardar el turno"}
  ]
}`)
	if code, out, errOut := runDir(t, dir, []string{"review", "--attach", verdict}, ""); code != 0 {
		t.Fatalf("attach: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 0 {
		t.Fatalf("check --run: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	code, _, errOut := runDir(t, dir, []string{"check", "--require-review"}, "")

	if code != 2 {
		t.Fatalf("code = %d, want 2 (stderr: %q)", code, errOut)
	}
	for _, want := range []string{"the review asks for changes", "internal/app/turnos.go:3", "CRITICAL", "devuelve nuevo sin guardar el turno"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr %q does not name %q", errOut, want)
		}
	}
}

// TestReviewDismissNeedsItsReason: the act is a flag on review, and its evidence is
// another one. A dismissal without a reason is the silent edit the file beside the
// verdict exists to replace, so the CLI refuses it before anything is written.
func TestReviewDismissNeedsItsReason(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	code, _, errOut := runDir(t, dir, []string{"review", "--dismiss", "internal/app/turnos.go:1"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stderr: %q)", code, errOut)
	}
	if !strings.Contains(errOut, "--because") {
		t.Errorf("stderr %q does not name the evidence the act needs", errOut)
	}
}

// TestTheHumanRetiresARowFromTheCLI: the act end to end - a stored verdict, the
// flag, the file beside it and the evidence in it. The two things only the CLI
// supplies (the parsed target and who is at the keyboard) have no other test.
func TestTheHumanRetiresARowFromTheCLI(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)
	verdict := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, verdict, `{"reviewer":"claude",`+declared(t, dir)+`"findings":[{"path":"internal/app/turnos.go","line":3,"severity":"WARNING","causal":true,"lens":"reliability","why":"la propagación no tiene prueba"}]}`)
	if code, _, errOut := runDir(t, dir, []string{"review", "--attach", verdict}, ""); code != 0 {
		t.Fatalf("attach: code = %d (stderr: %q)", code, errOut)
	}

	code, out, errOut := runDir(t, dir, []string{"review", "--dismiss", "internal/app/turnos.go:3", "--because", "la prueba existe en feature_test.go"}, "")
	if code != 0 {
		t.Fatalf("dismiss: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	dismissed, err := filepath.Glob(filepath.Join(dir, ".git", "odachi", "reviews", "*.dismissed.json"))
	if err != nil || len(dismissed) != 1 {
		t.Fatalf("dismissals = %v, %v, want one file beside the verdict", dismissed, err)
	}
	content, err := os.ReadFile(dismissed[0])
	if err != nil {
		t.Fatalf("reading the dismissals: %v", err)
	}
	for _, want := range []string{"la prueba existe en feature_test.go", "internal/app/turnos.go"} {
		if !strings.Contains(string(content), want) {
			t.Errorf("the file does not carry %q:\n%s", want, content)
		}
	}

	// The question the gate asks names the row it will not act on.
	code, shown, _ := runDir(t, dir, []string{"review", "--show"}, "")
	if code != 0 || !strings.Contains(shown, "dismissed by a person") {
		t.Errorf("--show = %d %q, want the retired row named", code, shown)
	}
}

// TestReviewRefusesAWrittenZeroDraws: a verdict paid by no draw is not a verdict,
// and the app reads a zero as "the caller said nothing" because that is the zero
// value of an int. The refusal has to happen where the flags can still tell a
// default from a choice, and before anything is read.
func TestReviewRefusesAWrittenZeroDraws(t *testing.T) {
	t.Parallel()
	dir := changedProject(t)

	code, out, errOut := runDir(t, dir, []string{"review", "--runs", "0"}, "")

	if code != 1 {
		t.Fatalf("code = %d, want 1 (stdout: %q, stderr: %q)", code, out, errOut)
	}
	for _, want := range []string{"--runs 0", "between 1 and 10"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr %q does not name %q", errOut, want)
		}
	}
	if files := storeEntries(t, dir); len(files) != 0 {
		t.Errorf("the store holds %v, want nothing", files)
	}
}

// promptLenses is what a printed prompt asked the reviewer to answer: one section
// per lens. The answer owes exactly this list, because a row the prompt asked for
// and the reviewer skipped is a hole, and a row nobody asked for is not a review.
func promptLenses(out string) []string {
	var asked []string
	for _, lens := range []string{"risk", "readability", "reliability", "resilience"} {
		if strings.Contains(out, "### "+lens) {
			asked = append(asked, lens)
		}
	}
	return asked
}

// proofTree reads the tree a proof names: its first line is "# tree <hash>", and
// the store names an evidence file after exactly that hash.
func proofTree(t *testing.T, dir, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read the proof %s: %v", rel, err)
	}
	first, _, _ := strings.Cut(string(data), "\n")
	tree, ok := strings.CutPrefix(strings.TrimSpace(first), "# tree ")
	if !ok {
		t.Fatalf("the proof does not name its tree: %q", first)
	}
	return strings.TrimSpace(tree)
}

// TestAReviewOfADeclaredRiskIsAcceptedByCheck is the cross-verb invariant behind
// 0373: review and check read the same commits, so the lenses a review asks for
// are exactly the rows the gate demands. A reviewer answers what the prompt asked,
// and the gate accepts the verdict without paying for a second review - which is
// what a feature that declares a risk could not do while review ignored the
// declaration and check did not.
func TestAReviewOfADeclaredRiskIsAcceptedByCheck(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initRepo(t, dir)
	seedProject(t, dir)
	// The same two lines `odachi init` writes: the proof is evidence about one
	// tree, so taking one must not move the tree it proves.
	writeFile(t, dir, ".gitignore", "/proof/\n*.bak-*\n")
	writeFile(t, dir, "internal/app/turnos.go", "package app\n\nfunc Reservar() string { return \"viejo\" }\n")
	commitAll(t, dir, "primer turno")
	base := headOf(t, dir)

	// The feature's commit declares what the change can hurt, and the table maps
	// that name to the resilience lens.
	commitEmpty(t, dir, "compartir el turno\n\nRisk: concurrency - the turno is shared between workers\n")
	writeFile(t, dir, "internal/app/turnos.go", "package app\n\nfunc Reservar() string { return \"nuevo\" }\n")
	doc := taskdoc.TaskDoc{
		Title:            "turnos",
		Base:             base,
		Requirements:     []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:         []string{"reservo un turno"},
		Steps:            []taskdoc.Step{{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: base}},
		UndoWaived:       true,
		UndoWaiverReason: "the proof command is a stub: this fixture judges the review, not the suite",
		History:          []string{`L1 · "reservar turnos"`},
	}
	writeFile(t, dir, "odd/tasks/0001-turnos.md", doc.Render())

	// The prompt is the question a reviewer answers.
	code, out, errOut := runDir(t, dir, []string{"review", "--base", base}, "")
	if code != 0 {
		t.Fatalf("review: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	lenses := promptLenses(out)
	if !slices.Contains(lenses, "resilience") {
		t.Fatalf("the review did not ask for resilience although a commit declared concurrency: lenses %v\n%s", lenses, out)
	}

	// A closed feature that declares a risk also owes the independent verifier.
	// The first run writes the proof that names the tree; the record is filed for
	// exactly that tree, because the gate reads the file the tree names. Without
	// --require-review the verify row is a note, so this run is ready.
	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 0 {
		t.Fatalf("check --run: code = %d, want 0 with the verify row as a note (stdout: %q, stderr: %q)", code, out, errOut)
	}
	tree := proofTree(t, dir, "proof/0001-turnos.txt")
	writeFile(t, dir, ".git/odachi/verifications/"+tree+".json",
		`{"schema":1,"tree":"`+tree+`","by":"fixture/verifier","at":"2026-01-01T00:00:00Z","verdict":"verified","notes":[]}`)

	// The answer carries one pass per lens the prompt printed, for the code path
	// the candidate changed: the reviewer answers the question it was asked.
	const changed = "internal/app/turnos.go"
	passes := make([]string, 0, len(lenses))
	for _, lens := range lenses {
		passes = append(passes, `{"path":"`+changed+`","lens":"`+lens+`"}`)
	}
	verdict := filepath.Join(t.TempDir(), "veredicto.json")
	writeAt(t, verdict, `{"reviewer":"humano",`+declared(t, dir)+`"findings":[],"passes":[`+strings.Join(passes, ",")+`]}`)
	code, out, errOut = runDir(t, dir, []string{"review", "--attach", verdict, "--base", base}, "")
	if code != 0 {
		t.Fatalf("attach: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	ackStored(t, dir, out)

	code, out, errOut = runDir(t, dir, []string{"check", "--require-review"}, "")
	if code != 0 {
		t.Fatalf("check refused the verdict the review wrote: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	if !strings.Contains(out, "ready") {
		t.Errorf("stdout %q does not report the gate as ready", out)
	}
}
