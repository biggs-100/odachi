package plan_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/gate"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// taskPath is where the first feature lives once odachi start wrote it.
var taskPath = filepath.Join("raiz", "odd", "tasks", "0001-reserva-de-turno.md")

const taskRel = "odd/tasks/0001-reserva-de-turno.md"

// fakeFiles is the disk in memory with a ledger: a test can assert what was
// written, what was backed up and in which order.
type fakeFiles struct {
	files   map[string][]byte
	wrote   []string
	backups []string
	order   []string
}

func newFakeFiles(seed map[string]string) *fakeFiles {
	f := &fakeFiles{files: map[string][]byte{}}
	for path, content := range seed {
		f.files[path] = []byte(content)
	}
	return f
}

func (f *fakeFiles) List(dir string) ([]string, error) {
	var names []string
	for path := range f.files {
		if filepath.Dir(path) == dir {
			names = append(names, filepath.Base(path))
		}
	}
	slices.Sort(names)
	return names, nil
}

func (f *fakeFiles) Read(path string) ([]byte, error) {
	data, ok := f.files[path]
	if !ok {
		return nil, fmt.Errorf("missing file: %s", path)
	}
	return data, nil
}

func (f *fakeFiles) Write(path string, data []byte) error {
	f.wrote = append(f.wrote, path)
	f.order = append(f.order, "write "+path)
	f.files[path] = data
	return nil
}

func (f *fakeFiles) Backup(path string) (string, error) {
	f.backups = append(f.backups, path)
	f.order = append(f.order, "backup "+path)
	return path + ".bak-1a2b3c4d", nil
}

func (f *fakeFiles) content(t *testing.T) string {
	t.Helper()
	data, ok := f.files[taskPath]
	if !ok {
		t.Fatalf("%s does not exist; files: %v", taskPath, f.paths())
	}
	return string(data)
}

func (f *fakeFiles) paths() []string {
	out := make([]string, 0, len(f.files))
	for path := range f.files {
		out = append(out, path)
	}
	slices.Sort(out)
	return out
}

// seed is a task document in the exact canonical shape `odachi start` writes,
// with two requirements, one step already done and one open.
func seed() string {
	return taskdoc.TaskDoc{
		Title:        "reserva-de-turno",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}, {ID: "R2", Text: "ver la agenda"}},
		DoneWhen:     []string{"Reservo un turno y aparece en la agenda (R1)"},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "horario libre u ocupado", Requirement: "R1", Commit: "4a1c9f", Done: true},
			{ID: "T2", Text: "agenda del día", Requirement: "R2"},
		},
		History: []string{`L1 · "reservar turnos"`},
	}.Render()
}

func project() *fakeFiles {
	return newFakeFiles(map[string]string{taskPath: seed()})
}

func assertBlocked(t *testing.T, res plan.Result) string {
	t.Helper()
	if res.Code != plan.CodeBlocked {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeBlocked, res.Message)
	}
	if strings.TrimSpace(res.Message) == "" {
		t.Error("a blocked result must say why")
	}
	if strings.Contains(res.Message, "\n") {
		t.Errorf("the message must be one line: %q", res.Message)
	}
	return res.Message
}

func lastStep(t *testing.T, files *fakeFiles) taskdoc.Step {
	t.Helper()
	steps := taskdoc.Parse(files.content(t)).Steps
	return steps[len(steps)-1]
}

// TestPlanAddsTheNextStep: the message Contract IX pins, and the document it
// leaves behind is canonical.
func TestPlanAddsTheNextStep(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Text: "cancelar desde el teléfono"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "step T3 added to " + taskRel + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
	if res.Task != taskRel {
		t.Errorf("Task = %q, want %q", res.Task, taskRel)
	}

	step := lastStep(t, files)
	if step.ID != "T3" || step.Text != "cancelar desde el teléfono" || step.Requirement != "" || step.Done {
		t.Errorf("new step = %+v, want T3 open without a requirement", step)
	}
	if got := files.content(t); got != taskdoc.Parse(got).Render() {
		t.Errorf("the document left on disk is not canonical:\n%s", got)
	}
	if want := []string{"backup " + taskPath, "write " + taskPath}; !slices.Equal(files.order, want) {
		t.Errorf("order = %v, want %v (backup before write)", files.order, want)
	}
}

// TestPlanLinksARequirement: --req links the step to an existing R and the link
// survives the canonical render.
func TestPlanLinksARequirement(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Text: "agenda ordenada por hora", Requirement: "R2"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	step := lastStep(t, files)
	if step.Requirement != "R2" {
		t.Errorf("Requirement = %q, want R2", step.Requirement)
	}
}

// TestPlanUnknownRequirementListsTheRequirements: the error tells the agent
// which links exist instead of only refusing.
func TestPlanUnknownRequirementListsTheRequirements(t *testing.T) {
	files := project()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "algo", Requirement: "R9"}, files))

	for _, want := range []string{"R9", "R1", "R2"} {
		if !strings.Contains(message, want) {
			t.Errorf("message %q does not name %s", message, want)
		}
	}
	if len(files.wrote) != 0 || len(files.backups) != 0 {
		t.Errorf("a blocked plan wrote %v / backed up %v", files.wrote, files.backups)
	}
}

// TestPlanRejectsBadTextBeforeWriting is the guard on `<texto>`: one line,
// short, not a bullet.
func TestPlanRejectsBadTextBeforeWriting(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"empty", ""},
		{"only spaces", "   "},
		{"multiline", "una linea\notra linea"},
		{"leading dash", "- un paso"},
		{"121 characters", strings.Repeat("a", 121)},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := project()

			message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: c.text}, files))

			if strings.TrimSpace(message) == "" {
				t.Error("the rejection must say what is wrong with the text")
			}
			if len(files.wrote) != 0 || len(files.backups) != 0 {
				t.Errorf("a rejected text wrote %v / backed up %v", files.wrote, files.backups)
			}
			if got := files.content(t); got != seed() {
				t.Errorf("a rejected text rewrote the document:\n%s", got)
			}
		})
	}
}

// TestPlanNumbersStepsAcrossRuns: two runs append T3 and T4, and the document
// stays canonical, which is the whole reason plan exists.
func TestPlanNumbersStepsAcrossRuns(t *testing.T) {
	files := project()

	for _, text := range []string{"cancelar desde el teléfono", "confirmar por WhatsApp"} {
		if res := plan.Run(plan.Options{Dir: "raiz", Text: text}, files); res.Code != plan.CodeOK {
			t.Fatalf("plan %q: code %d (message: %s)", text, res.Code, res.Message)
		}
	}

	doc := taskdoc.Parse(files.content(t))
	ids := make([]string, 0, len(doc.Steps))
	for _, step := range doc.Steps {
		ids = append(ids, step.ID)
	}
	if want := []string{"T1", "T2", "T3", "T4"}; !slices.Equal(ids, want) {
		t.Fatalf("step ids = %v, want %v", ids, want)
	}
	if got := files.content(t); got != taskdoc.Parse(got).Render() {
		t.Errorf("the document left on disk is not canonical:\n%s", got)
	}
}

// TestPlanDoneMarksAndRecordsTheCommit: Contract IX's second message, and the
// step on disk carries the commit.
func TestPlanDoneMarksAndRecordsTheCommit(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Commit: "deadbee"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "step T2 done · deadbee" + notCountedNoRepo + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}

	step := taskdoc.Parse(files.content(t)).Steps[1]
	if !step.Done || step.Commit != "deadbee" {
		t.Errorf("step = %+v, want done with commit deadbee", step)
	}
	if res.Task != taskRel {
		t.Errorf("Task = %q, want %q", res.Task, taskRel)
	}
	if want := []string{"backup " + taskPath, "write " + taskPath}; !slices.Equal(files.order, want) {
		t.Errorf("order = %v, want %v (backup before write)", files.order, want)
	}
}

// fakeGit answers the trees the done form asks about -HEAD, the worktree, and the
// tree of a commit a test says the repository can read- and the diff the add form
// weighs when a feature opens another step.
type fakeGit struct {
	head     string
	worktree string
	trees    map[string]string
	err      error

	// diff is what the candidate carries, and diffErr is the answer of a
	// repository that cannot read it. asked records the base the plan measured,
	// so a test can say the document's own base is the one that was read.
	diff    string
	diffErr error
	asked   *string

	// between is the path list a worktree that is not HEAD answers.
	between []string
}

func (g fakeGit) HeadTree(string) (string, error) {
	if g.err != nil {
		return "", g.err
	}
	return g.head, nil
}

func (g fakeGit) WorktreeTree(string) (string, error) { return g.worktree, nil }

// Between answers the paths that differ between two trees; the close names them
// when the worktree is not the commit.
func (g fakeGit) Between(string, string, string) ([]string, error) { return g.between, nil }

// Stage is the close's stage port. Closes that do not assert on it just need a
// healthy answer; the one that does overrides it on its own double.
func (g fakeGit) Stage(string, string) error { return nil }

func (g fakeGit) TreeOf(_, commit string) (string, error) {
	tree, ok := g.trees[commit]
	if !ok {
		return "", errors.New("unknown commit")
	}
	return tree, nil
}

func (g fakeGit) Diff(_, base string) (string, error) {
	if g.asked != nil {
		*g.asked = base
	}
	if g.diffErr != nil {
		return "", g.diffErr
	}
	return g.diff, nil
}

// authoredDiff is a candidate that creates path with n authored lines: enough to
// cross the slice without a repository, and shaped the way a real one arrives.
func authoredDiff(path string, n int) string {
	var b strings.Builder
	b.WriteString("diff --git a/" + path + " b/" + path + "\n")
	b.WriteString("new file mode 100644\n")
	b.WriteString("--- /dev/null\n")
	b.WriteString("+++ b/" + path + "\n")
	b.WriteString("@@ -0,0 +1," + strconv.Itoa(n) + " @@\n")
	for i := 1; i <= n; i++ {
		b.WriteString("+linea " + strconv.Itoa(i) + "\n")
	}
	return b.String()
}

// seedWithBase is the document of a feature that records where it started: the
// base a step is weighed against.
func seedWithBase(base string) string {
	doc := taskdoc.Parse(seed())
	doc.Base = base
	return doc.Render()
}

// TestAPlanPastTheSliceIsRefused: a feature that already authored more than one
// task may carry does not grow another step. The number appears before the step
// is written, where it can prevent the work, not at the close where it can only
// refuse what is paid; the message names the number, the limit and the door
// (0334).
func TestAPlanPastTheSliceIsRefused(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase("abc1234"))
	asked := ""

	message := assertBlocked(t, plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: fakeGit{diff: authoredDiff("internal/app/thing.go", 401), asked: &asked},
	}, files))

	for _, want := range []string{"401", "400", "odachi start"} {
		if !strings.Contains(message, want) {
			t.Errorf("message %q does not name %s", message, want)
		}
	}
	if asked != "abc1234" {
		t.Errorf("measured against %q, want the base the document records", asked)
	}
	if len(files.wrote) != 0 || len(files.backups) != 0 {
		t.Errorf("a refused step wrote %v / backed up %v", files.wrote, files.backups)
	}
}

// TestAPlanAtTheSliceIsOpened: the limit is inclusive, exactly as the close's own
// test says. A candidate of 400 authored lines is a feature that may still plan.
func TestAPlanAtTheSliceIsOpened(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase("abc1234"))

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: fakeGit{diff: authoredDiff("internal/app/thing.go", 400)},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if step := lastStep(t, files); step.ID != "T3" {
		t.Errorf("last step = %+v, want T3", step)
	}
}

// TestAPlanThatCannotMeasureSaysSo: a repository that cannot read the diff is not
// a candidate under the limit. The step opens -nobody can be refused for a number
// that was never taken- and the run says the slice was not measured instead of
// passing it in silence (0332, 0334).
func TestAPlanThatCannotMeasureSaysSo(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase("abc1234"))

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: fakeGit{diffErr: errors.New("bad object abc1234")},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	for _, want := range []string{"not measured", "bad object abc1234"} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("Message = %q, does not name %s", res.Message, want)
		}
	}
	if step := lastStep(t, files); step.ID != "T3" {
		t.Errorf("last step = %+v, want T3", step)
	}
}

// TestAPlanWithNoBaseIsNotMeasured: a document that records no base has nothing to
// be measured against, and the run keeps the sentence it always printed instead of
// inventing a slice.
func TestAPlanWithNoBaseIsNotMeasured(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: fakeGit{diffErr: errors.New("nothing to measure against")},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "step T3 added to " + taskRel + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
}

// The clause a close prints when there is nothing to count: a document that
// records no base, or a caller that wired no repository. Neither invents a
// number, and neither stops the step from closing (0339).
const (
	notCountedNoBase = " · the count was not taken: this task doc records no base; why: there is no readable base tree to count from, and inventing a number would claim a diff nobody made, so the step closes without one"
	notCountedNoRepo = " · the count was not taken: no repository is wired; why: there is no readable base tree to count from, and inventing a number would claim a diff nobody made, so the step closes without one"
	// stagedClose is the guidance a close with a repository appends: the doc is
	// staged, so the one command it names is the proof that stands, and the
	// staged doc still owes its record commit -docs(0001): record T2 done for
	// the feature and step these tests close.
	stagedClose = " · the task doc is staged, so one proof run on this tree suffices · next: odachi check --run \"<command>\" · then odachi review --show, odachi review --exec \"<command>\" and odachi review --ack <token> when review mode is on · before amending the code commit for a review finding, unstage the task doc with git restore --staged odd/tasks/0001-reserva-de-turno.md so it never enters the amend · if review finds a finding after all steps closed: odachi plan \"<fix>\" --req <req> --correction, commit the code as fix(NNNN) with its own proof and review, and keep this docs commit separate · then commit the staged task doc as docs(0001): record T2 done"
	// mirrorSuffix is the clause every plan success appends since 0496: the
	// seed feature mirrors to this topic.
	mirrorSuffix = " · mirror to odd/reserva-de-turno/tasks"
)

// closeClause reads the count clause of the one line a person reads, whatever
// the close appended after it (0344). A test reads it alone so it can say no
// digit was invented there.
func closeClause(message string) string {
	for _, clause := range strings.Split(message, " · ") {
		if strings.HasPrefix(clause, "the count was not taken:") || strings.Contains(clause, "authored lines since base") {
			return clause
		}
	}
	return message
}

// TestAPlanCloseNamesTheCountTheBaseAndTheLimit: the third moment that weighs a
// feature is the close of a step. It reads the base the document records -the
// same diff the plan weighs before a step opens- and says the accumulated lines
// and the limit the feature's own close applies to them (0339).
func TestAPlanCloseNamesTheCountTheBaseAndTheLimit(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase("abc1234"))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2",
		Git: fakeGit{head: "aaa", worktree: "aaa", diff: authoredDiff("internal/app/thing.go", 128), asked: &asked},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.HasPrefix(res.Message, "step T2 done · tree:aaa") {
		t.Errorf("Message = %q, want the mark first", res.Message)
	}
	for _, want := range []string{"128 authored lines", "since base abc1234", "400"} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("Message = %q does not name %s", res.Message, want)
		}
	}
	if strings.Contains(res.Message, "feature of its own") {
		t.Errorf("Message = %q names the slice under the limit", res.Message)
	}
	if asked != "abc1234" {
		t.Errorf("measured against %q, want the base the document records", asked)
	}
}

// TestAPlanClosePastTheLimitSaysWhatFollows: past the limit the close is still a
// close. It owes no verifier, so the sentence only says what follows -in the
// gate's words- and the step is marked done (0339).
func TestAPlanClosePastTheLimitSaysWhatFollows(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase("abc1234"))

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2",
		Git: fakeGit{head: "aaa", worktree: "aaa", diff: authoredDiff("internal/app/thing.go", gate.SliceLines+1)},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("a close past the limit closes anyway: Code = %d (message: %s)", res.Code, res.Message)
	}
	if !strings.HasPrefix(res.Message, "step T2 done · tree:aaa") {
		t.Errorf("Message = %q, want the mark first", res.Message)
	}
	for _, want := range []string{
		strconv.Itoa(gate.SliceLines+1) + " authored lines",
		"beside the " + strconv.Itoa(gate.SliceLines) + " one feature authors",
	} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("Message = %q does not name %s", res.Message, want)
		}
	}
	if strings.Contains(res.Message, "belongs to a feature of its own") {
		t.Errorf("Message = %q still turns the count into a refusal", res.Message)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; !step.Done {
		t.Errorf("step = %+v, want it done", step)
	}
}

// TestAPlanCloseWithNoBaseInventsNoCount: a document that records no base has
// nothing to be measured against. The close says the count was not taken and
// why, prints no number, and does not even ask the repository (0339).
func TestAPlanCloseWithNoBaseInventsNoCount(t *testing.T) {
	files := project()
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2",
		Git: fakeGit{diff: authoredDiff("internal/app/thing.go", 900), asked: &asked},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if clause, want := closeClause(res.Message), "the count was not taken: this task doc records no base; why: there is no readable base tree to count from, and inventing a number would claim a diff nobody made, so the step closes without one"; clause != want {
		t.Errorf("clause = %q, want %q", clause, want)
	}
	if strings.ContainsAny(closeClause(res.Message), "0123456789") {
		t.Errorf("the close invented a number: %q", res.Message)
	}
	if asked != "" {
		t.Errorf("a document with no base was diffed against %q", asked)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; !step.Done {
		t.Errorf("step = %+v, want it done", step)
	}
}

// TestAPlanCloseWithNoRepositoryInventsNoCount: a caller that wired no
// repository has no trees to compare. The step closes, and the count is named as
// not taken instead of passed in silence (0339).
func TestAPlanCloseWithNoRepositoryInventsNoCount(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase("abc1234"))

	res := plan.Run(plan.Options{Dir: "raiz", Done: "t2"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if clause, want := closeClause(res.Message), "the count was not taken: no repository is wired; why: there is no readable base tree to count from, and inventing a number would claim a diff nobody made, so the step closes without one"; clause != want {
		t.Errorf("clause = %q, want %q", clause, want)
	}
	if strings.ContainsAny(closeClause(res.Message), "0123456789") {
		t.Errorf("the close invented a number: %q", res.Message)
	}
}

// TestAPlanCloseThatCannotReadTheDiffSaysSo: a repository that cannot answer is
// named the way the plan names it, and the close still stands (0332, 0339).
func TestAPlanCloseThatCannotReadTheDiffSaysSo(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase("abc1234"))

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2",
		Git: fakeGit{diffErr: errors.New("bad object abc1234")},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if clause, want := closeClause(res.Message), "the count was not taken: bad object abc1234; why: there is no readable base tree to count from, and inventing a number would claim a diff nobody made, so the step closes without one"; clause != want {
		t.Errorf("clause = %q, want %q", clause, want)
	}
	if strings.Contains(res.Message, "authored lines") {
		t.Errorf("Message = %q names a count nobody took", res.Message)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; !step.Done {
		t.Errorf("step = %+v, want it done", step)
	}
}

// TestPlanDoneDoesNotGuessAnOlderStep: marking a step after a later one is done
// would read HEAD -a later commit- and record its bytes as this step's. The tool
// refuses to guess and names --commit.
func TestPlanDoneDoesNotGuessAnOlderStep(t *testing.T) {
	files := project()
	swapped := taskdoc.TaskDoc{
		Title:        "reserva-de-turno",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}, {ID: "R2", Text: "ver la agenda"}},
		DoneWhen:     []string{"Reservo un turno y aparece en la agenda (R1)"},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "horario libre u ocupado", Requirement: "R1"},
			{ID: "T2", Text: "agenda del día", Requirement: "R2", Commit: "deadbee", Done: true},
		},
		History: []string{`L1 · "reservar turnos"`},
	}.Render()
	files.files[taskPath] = []byte(swapped)

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Git: fakeGit{head: "aaa", worktree: "aaa"}}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, "--commit") {
		t.Errorf("Message = %q, want it to name --commit", res.Message)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[0]; step.Commit != "" {
		t.Errorf("step = %+v, want no guessed mark", step)
	}
}

// TestPlanDoneCanonicalizesTheCommitItWasGiven: --commit names a commit; the
// document records its tree, so the mark survives the rebase that rewrites the
// commit. The message says what was recorded.
func TestPlanDoneCanonicalizesTheCommitItWasGiven(t *testing.T) {
	files := project()
	const tree = "5055fcf605aaf853f750b93dc95f6f1fdc21569b"

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2", Commit: "6c0847c",
		Git: fakeGit{trees: map[string]string{"6c0847c": tree}},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "step T2 done · tree:5055fcf" + notCountedNoBase + stagedClose + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; step.Commit != "tree:"+tree {
		t.Errorf("step = %+v, want the bytes of the commit", step)
	}
}

// TestPlanDoneKeepsTheShaItCannotRead: a commit this clone cannot read -collected,
// misspelled, from another repository- keeps the spelling it came with. Inventing
// a tree there would be worse than a sha that may not resolve.
func TestPlanDoneKeepsTheShaItCannotRead(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Commit: "deadbee", Git: fakeGit{}}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "step T2 done · deadbee" + notCountedNoBase + stagedClose + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; step.Commit != "deadbee" {
		t.Errorf("step = %+v, want the sha as it came", step)
	}
}

// TestPlanDoneRecordsTheTreeItProduced: a step is remembered by its bytes. When
// the worktree is the commit, plan records "tree:<head tree>" instead of a sha a
// rebase may rewrite: the same identity the proof and the verdict already use.
func TestPlanDoneRecordsTheTreeItProduced(t *testing.T) {
	files := project()
	const tree = "7bc78db4200c32c2d4fb706b78a5b40c485170ac"

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Git: fakeGit{head: tree, worktree: tree}}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "step T2 done · tree:7bc78db" + notCountedNoBase + stagedClose + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; !step.Done || step.Commit != "tree:"+tree {
		t.Errorf("step = %+v, want done with the tree it produced", step)
	}
}

// TestPlanRefusesToCloseAStepWhoseWorkIsNotACommit: a step closes on the bytes it
// produced, and a worktree that is not HEAD has none. Closing it anyway leaves a
// feature marked done over uncommitted work, and from there the proof, the message
// lane and the hook refuse each other (0381).
func TestPlanRefusesToCloseAStepWhoseWorkIsNotACommit(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Git: fakeGit{head: "aaa", worktree: "bbb"}}, files)

	if res.Code == plan.CodeOK {
		t.Fatalf("Code = %d, want a refusal: the worktree is not the commit", res.Code)
	}
	if !strings.Contains(res.Message, "--commit") {
		t.Errorf("Message = %q, want it to name the way past: commit the work or pass --commit", res.Message)
	}
	for _, want := range []string{"odachi plan --done T2 --commit <sha>", "after proof and review"} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("Message = %q, want it to name %q", res.Message, want)
		}
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; step.Done {
		t.Errorf("step = %+v, want it to stay open until its work is a commit", step)
	}
}

// TestPlanDoneInARepositoryWithNoCommitClosesTheStep: the first day has no HEAD
// to remember; the step closes with no mark, exactly as before.
func TestPlanDoneInARepositoryWithNoCommitClosesTheStep(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Git: fakeGit{err: errors.New("no HEAD")}}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "step T2 done" + notCountedNoBase + stagedClose + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; step.Commit != "" {
		t.Errorf("step = %+v, want no mark", step)
	}
}

// TestPlanDonePrefersTheCommitItWasGiven: --commit stays as the explicit form.
// When the repository cannot read that commit, the sha is what is stored; the
// readable case is pinned by TestPlanDoneCanonicalizesTheCommitItWasGiven.
func TestPlanDonePrefersTheCommitItWasGiven(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Commit: "deadbee", Git: fakeGit{head: "aaa", worktree: "bbb"}}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; step.Commit != "deadbee" {
		t.Errorf("step = %+v, want the commit it was given", step)
	}
}

// TestPlanDoneWithoutCommitStillClosesTheStep: a step can be done before it is
// committed, or without a commit at all.
func TestPlanDoneWithoutCommitStillClosesTheStep(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Done: "t2"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "step T2 done" + notCountedNoRepo + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; !step.Done || step.Commit != "" {
		t.Errorf("step = %+v, want done with no commit", step)
	}
}

// TestPlanUnknownStepListsTheOpenOnes: the error names the ids the agent can
// use, and only the ones that are still open.
func TestPlanUnknownStepListsTheOpenOnes(t *testing.T) {
	files := project()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Done: "T9"}, files))

	if !strings.Contains(message, "T9") {
		t.Errorf("message %q does not name the unknown step", message)
	}
	if !strings.Contains(message, "T2") {
		t.Errorf("message %q does not list the open step T2", message)
	}
	if strings.Contains(message, "T1") {
		t.Errorf("message %q lists T1, which is already done", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a blocked --done wrote %v", files.wrote)
	}
}

// TestPlanAlreadyDoneIsANoOp: closing a closed step is not an error and writes
// nothing, because the log of the work must not change.
func TestPlanAlreadyDoneIsANoOp(t *testing.T) {
	files := project()
	before := files.content(t)

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, "was already done") {
		t.Errorf("Message = %q, want it to say was already done", res.Message)
	}
	if len(files.wrote) != 0 || len(files.backups) != 0 {
		t.Errorf("a no-op wrote %v / backed up %v", files.wrote, files.backups)
	}
	if got := files.content(t); got != before {
		t.Errorf("a no-op rewrote the document:\n%s", got)
	}
}

// TestPlanCommitWithoutDoneIsBlocked: a commit with no step names nothing to
// mark, and the message names --done.
func TestPlanCommitWithoutDoneIsBlocked(t *testing.T) {
	files := project()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Commit: "deadbee"}, files))

	if !strings.Contains(message, "--done") {
		t.Errorf("message %q does not name --done", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a blocked --commit wrote %v", files.wrote)
	}
}

// TestPlanOneFormAtATime: adding and closing are two different commands.
func TestPlanOneFormAtATime(t *testing.T) {
	files := project()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "un paso", Done: "T2"}, files))

	if !strings.Contains(message, "one form") {
		t.Errorf("message %q does not explain that one call does one thing", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a blocked mixed run wrote %v", files.wrote)
	}
}

// TestPlanRequirementWithoutTextIsBlocked: --req only makes sense with a new
// step, and the message says so instead of ignoring the flag.
func TestPlanRequirementWithoutTextIsBlocked(t *testing.T) {
	files := project()

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Requirement: "R1"}, files))

	if !strings.Contains(message, `odachi plan "<text>"`) {
		t.Errorf("message %q does not show the shape of the command", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a blocked --req wrote %v", files.wrote)
	}
}

// TestPlanWithoutATaskDocumentNamesStart: no document to plan into, and the
// message names the command that creates one.
func TestPlanWithoutATaskDocumentNamesStart(t *testing.T) {
	files := newFakeFiles(nil)

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "primer paso"}, files))

	if !strings.Contains(message, "odachi start") {
		t.Errorf("message %q does not name odachi start", message)
	}
	if len(files.wrote) != 0 || len(files.backups) != 0 {
		t.Errorf("a blocked plan wrote %v / backed up %v", files.wrote, files.backups)
	}
}

// TestPlanRefusesToDropAHandwrittenSection: the shared guard, exercised through
// the second verb that uses it. Nothing is written, asserted on the disk.
func TestPlanRefusesToDropAHandwrittenSection(t *testing.T) {
	handwritten := seed() + "\n## Notas\nuna idea que el humano agregó a mano\n"
	files := newFakeFiles(map[string]string{taskPath: handwritten})

	message := assertBlocked(t, plan.Run(plan.Options{Dir: "raiz", Text: "un paso más"}, files))

	if !strings.Contains(message, "## History") {
		t.Errorf("message %q does not say where the notes belong", message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a blocked plan wrote %v", files.wrote)
	}
	if len(files.backups) != 0 {
		t.Errorf("a blocked plan backed up %v", files.backups)
	}
	if got := files.content(t); got != handwritten {
		t.Errorf("the document was rewritten:\n%s", got)
	}
}

// TestPlanTouchesOnlyTheTaskDocument: brief, profile and fence belong to other
// verbs and are byte-identical after a plan.
func TestPlanTouchesOnlyTheTaskDocument(t *testing.T) {
	briefPath := filepath.Join("raiz", "brief.md")
	profilePath := filepath.Join("raiz", ".odachi", "profile.toml")
	fencePath := filepath.Join("raiz", ".odachi", "fence.toml")
	files := newFakeFiles(map[string]string{
		taskPath:    seed(),
		briefPath:   "# reserva-de-turno\n",
		profilePath: "name = \"novato\"\n",
		fencePath:   "[[rule]]\nnot = \"pagos\"\n",
	})

	res := plan.Run(plan.Options{Dir: "raiz", Text: "un paso más"}, files)
	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}

	if got := string(files.files[briefPath]); got != "# reserva-de-turno\n" {
		t.Errorf("brief.md changed: %q", got)
	}
	if got := string(files.files[profilePath]); got != "name = \"novato\"\n" {
		t.Errorf("profile.toml changed: %q", got)
	}
	if got := string(files.files[fencePath]); got != "[[rule]]\nnot = \"pagos\"\n" {
		t.Errorf("fence.toml changed: %q", got)
	}
	if len(files.backups) != 1 || files.backups[0] != taskPath {
		t.Errorf("backups = %v, want only the task document", files.backups)
	}
}

// stagingGit records the path and root the close hands to Stage. It builds on
// fakeGit so the test still compiles before Stage is part of the port: an extra
// method is a valid Git, and the RED is the behavior the close owes, not a
// missing field in a double.
type stagingGit struct {
	fakeGit
	stagedRoot string
	staged     []string
	stageErr   error
}

func (g *stagingGit) Stage(root, path string) error {
	g.stagedRoot = root
	g.staged = append(g.staged, path)
	return g.stageErr
}

// TestPlanDoneStagesTheDocItWroteAndNamesTheProofCommand: the close writes the
// task doc after the proof was taken, so it has to stage that doc itself. Then
// the one command it names is the one that regenerates the proof, not a hint to
// reuse a file from a tree that no longer stands.
func TestPlanDoneStagesTheDocItWroteAndNamesTheProofCommand(t *testing.T) {
	files := project()
	git := &stagingGit{fakeGit: fakeGit{head: "aaa", worktree: "aaa"}}

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Git: git}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if git.stagedRoot != "raiz" {
		t.Errorf("staged in %q, want raiz", git.stagedRoot)
	}
	if !slices.Equal(git.staged, []string{taskRel}) {
		t.Errorf("staged %v, want [%s]", git.staged, taskRel)
	}
	if want := `next: odachi check --run "<command>"`; !strings.Contains(res.Message, want) {
		t.Errorf("Message = %q, want it to name %q", res.Message, want)
	}
	if !strings.Contains(res.Message, "staged") {
		t.Errorf("Message = %q, want it to say the task doc is staged", res.Message)
	}
}

// TestPlanDoneNamesAStageFailureWithoutFailingTheClose: a repository that will
// not take the path still closes the step, but the human has to be told which
// path to stage by hand instead of believing one run will suffice.
func TestPlanDoneNamesAStageFailureWithoutFailingTheClose(t *testing.T) {
	files := project()
	git := &stagingGit{
		fakeGit:  fakeGit{head: "aaa", worktree: "aaa"},
		stageErr: errors.New("permission denied"),
	}

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Git: git}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; !step.Done {
		t.Error("Done = false, want the step to close even when staging failed")
	}
	if !slices.Equal(git.staged, []string{taskRel}) {
		t.Errorf("staged %v, want [%s]", git.staged, taskRel)
	}
	for _, want := range []string{"permission denied", taskRel, "by hand"} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("Message = %q, want it to name %q", res.Message, want)
		}
	}
	if strings.Contains(res.Message, "docs(") {
		t.Errorf("Message = %q names a record commit for a doc this run did not stage", res.Message)
	}
}

// TestPlanDoneNamesTheRecordCommitItStagesForThisFeature: the close stages the
// task doc it wrote, so the record only travels with a second commit. The next
// guidance names that commit with this feature's number and this step, instead
// of leaving the human to trip over a staged doc and a dirty tree (0487).
func TestPlanDoneNamesTheRecordCommitItStagesForThisFeature(t *testing.T) {
	path0487 := filepath.Join("raiz", "odd", "tasks", "0487-el-inicio-y.md")
	files := newFakeFiles(map[string]string{path0487: seed()})
	git := &stagingGit{fakeGit: fakeGit{head: "aaa", worktree: "aaa"}}

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Git: git}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "then commit the staged task doc as docs(0487): record T2 done"; !strings.Contains(res.Message, want) {
		t.Errorf("Message = %q, want it to name %q", res.Message, want)
	}
	if !strings.HasSuffix(res.Message, "docs(0487): record T2 done"+mirrorSuffix) {
		t.Errorf("Message = %q, want the record commit named after the proof and the mirror topic last (0496)", res.Message)
	}
	if !slices.Equal(git.staged, []string{"odd/tasks/0487-el-inicio-y.md"}) {
		t.Errorf("staged %v, want the 0487 task doc", git.staged)
	}
}

// TestPlanDoneThatStagedNothingNamesNoPhantomCommit: a step that was already
// done is a no-op -nothing is written or staged, so there is no second commit
// to name. Telling the human to commit one would send them after a phantom
// (0487).
func TestPlanDoneThatStagedNothingNamesNoPhantomCommit(t *testing.T) {
	files := project()
	git := &stagingGit{fakeGit: fakeGit{head: "aaa", worktree: "aaa"}}

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Commit: "4a1c9f", Git: git}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if res.Message != "step T1 was already done"+mirrorSuffix {
		t.Errorf("Message = %q, want the already-done sentence, no guidance appended, and the mirror topic named (0496)", res.Message)
	}
	if len(git.staged) != 0 {
		t.Errorf("staged %v, want nothing: a no-op stages nothing", git.staged)
	}
	if strings.Contains(res.Message, "docs(") || strings.Contains(res.Message, "record T1 done") {
		t.Errorf("Message = %q names a phantom record commit", res.Message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a no-op wrote %v, want nothing written", files.wrote)
	}
}
