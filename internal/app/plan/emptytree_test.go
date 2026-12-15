package plan_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// emptyTreeBaseSHA is git's well-known empty tree: the base of a project
// that started before its first commit. A test types it because the plan
// must treat it as the ordinary readable base it receives.
const emptyTreeBaseSHA = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// EmptyTreeBase is the port method the first plan asks when a document
// records no base. The doubles that predate it answer no stamp, so a
// repository that already has a commit -and every test built on those
// doubles- keeps the no-base sentence it always printed.
func (g fakeGit) EmptyTreeBase(string) (string, error) { return "", nil }

// Head answers the head field: in these doubles the same string plays the
// commit and its tree, so a restamp test reads it as the commit HEAD names
// and the committed-tree tests read it as the tree.
func (g fakeGit) Head(string) (string, error) { return g.head, nil }

// IsEmptyTree answers the one spelling the doubles know: the well-known
// sha1 empty tree a test seeds.
func (g fakeGit) IsEmptyTree(_, base string) bool {
	return strings.TrimSpace(base) == emptyTreeBaseSHA
}

// Parent answers a true root -no parent- unless a wrapper below
// overrides it. A recorded empty tree whose step commit is a root keeps
// counting against the empty tree itself.
func (g fakeGit) Parent(string, string) (string, bool, error) { return "", true, nil }

// CommitWithTree finds the commit carrying a tree by prefix, the reverse
// of TreeOf: the trees map reads commit -> tree, so a recorded tree
// prefix answers the commit whose tree starts with it.
func (g fakeGit) CommitWithTree(_, tree string) (string, error) {
	for commit, carried := range g.trees {
		if strings.HasPrefix(carried, strings.TrimSpace(tree)) {
			return commit, nil
		}
	}
	return "", nil
}

// dirtyGit answers the same no-stamp, no head and no parent.
func (dirtyGit) EmptyTreeBase(string) (string, error)        { return "", nil }
func (dirtyGit) Head(string) (string, error)                 { return "", nil }
func (dirtyGit) IsEmptyTree(_, base string) bool             { return strings.TrimSpace(base) == emptyTreeBaseSHA }
func (dirtyGit) Parent(string, string) (string, bool, error) { return "", true, nil }
func (dirtyGit) CommitWithTree(string, string) (string, error) {
	return "", nil
}

// seedWithNoDoneStep is the bootstrap document: a base and steps, none
// closed yet. The shared seed carries a done T1, which under the restamp
// rules is a different state -a closed step blocks the persisted restamp
// - so the scaffolding-restamp tests start from this shape instead.
func seedWithNoDoneStep(base string) string {
	doc := taskdoc.Parse(seed())
	doc.Base = base
	for i := range doc.Steps {
		doc.Steps[i].Done = false
		doc.Steps[i].Commit = ""
	}
	return doc.Render()
}

// stampingGit is a repository with no commit yet: it answers the empty tree
// as the base a document with none records at its first plan. Its parent
// answer is the parent a test gives the step's commit, when the commit
// has one.
type stampingGit struct {
	fakeGit
	stamp     string
	err       error
	parent    string
	parentErr error
}

func (g stampingGit) EmptyTreeBase(string) (string, error) { return g.stamp, g.err }
func (g stampingGit) Parent(string, string) (string, bool, error) {
	if g.parentErr != nil {
		return "", false, g.parentErr
	}
	if g.parent != "" {
		return g.parent, false, nil
	}
	return "", true, nil
}

// TestAFirstPlanStampsTheEmptyTreeButDoesNotWeighAgainstIt: a document an
// older binary wrote before the first commit carries no base. The first
// plan stamps the empty tree onto it -the same rules start applies- as a
// placeholder for "no commit existed", and opens the step without weighing
// it, exactly like a base-less document: weighing against the empty tree
// would count the bootstrap scaffolding odachi itself wrote and refuse
// the project's first step (0487 correction). The stamp is persisted; the
// weighing starts once a real commit gives the placeholder a successor.
func TestAFirstPlanStampsTheEmptyTreeButDoesNotWeighAgainstIt(t *testing.T) {
	files := project()
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: stampingGit{
			fakeGit: fakeGit{diff: authoredDiff("internal/app/thing.go", 5), asked: &asked},
			stamp:   emptyTreeBaseSHA,
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	doc := taskdoc.Parse(files.content(t))
	if doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the empty tree stamped at the first plan", doc.Base)
	}
	if asked != "" {
		t.Errorf("measured against %q, want no weighing while the base is the empty-tree placeholder", asked)
	}
	if want := "step T3 added to " + taskRel + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
	if step := lastStep(t, files); step.ID != "T3" {
		t.Errorf("last step = %+v, want T3 added beside the stamp", step)
	}
}

// TestAPlanCloseStampsAndCountsAgainstTheEmptyTree: a first close over a
// document that records no base stamps the empty tree and counts against
// it in the same run, instead of reporting a count that was not taken for
// a project whose base is perfectly readable.
func TestAPlanCloseStampsAndCountsAgainstTheEmptyTree(t *testing.T) {
	files := project()
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2",
		Git: stampingGit{
			fakeGit: fakeGit{head: "aaa", worktree: "aaa", diff: authoredDiff("internal/app/thing.go", 7), asked: &asked},
			stamp:   emptyTreeBaseSHA,
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	for _, want := range []string{"7 authored lines since base 4b825dc", "400"} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("Message = %q does not name %q", res.Message, want)
		}
	}
	if strings.Contains(res.Message, "the count was not taken") {
		t.Errorf("Message = %q says the count was not taken over a readable base", res.Message)
	}
	if asked != emptyTreeBaseSHA {
		t.Errorf("measured against %q, want the stamped empty tree", asked)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the empty tree the close stamped", doc.Base)
	}
}

// TestAPlanCloseWithARecordedEmptyTreeBaseCounts: a document start stamped
// with the empty tree closes with the count against every line in the
// tree, which for a first feature is the truthful one.
func TestAPlanCloseWithARecordedEmptyTreeBaseCounts(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase(emptyTreeBaseSHA))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2",
		Git: fakeGit{head: "aaa", worktree: "aaa", diff: authoredDiff("internal/app/thing.go", 9), asked: &asked},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, "9 authored lines since base 4b825dc") {
		t.Errorf("Message = %q, want the count against the empty tree", res.Message)
	}
	if strings.Contains(res.Message, "the count was not taken") {
		t.Errorf("Message = %q says the count was not taken over a recorded base", res.Message)
	}
	if asked != emptyTreeBaseSHA {
		t.Errorf("measured against %q, want the base the document records", asked)
	}
}

// TestARepairOverADocumentWithNoBaseStampsTheEmptyTreeWithTheMark: giving
// a mark to a step that closed with none is a plan write like any other,
// so a base-less document in a commit-less repository stamps the empty
// tree beside the repair instead of staying base-less for the next close.
func TestARepairOverADocumentWithNoBaseStampsTheEmptyTreeWithTheMark(t *testing.T) {
	files := project()
	doc := taskdoc.TaskDoc{
		Title:        "reserva-de-turno",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "horario libre u ocupado", Requirement: "R1", Done: true},
			{ID: "T2", Text: "agenda del día", Requirement: "R1"},
		},
		History: []string{`L1 · "reservar turnos"`},
	}
	files.files[taskPath] = []byte(doc.Render())

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T1", Commit: "deadbee",
		Git: stampingGit{fakeGit: fakeGit{}, stamp: emptyTreeBaseSHA},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	grown := taskdoc.Parse(files.content(t))
	if grown.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the empty tree stamped with the repair", grown.Base)
	}
	if step := grown.Steps[0]; !step.Done || step.Commit != "deadbee" {
		t.Errorf("step = %+v, want the repair recorded", step)
	}
}

// TestAPlanStampsNothingWhenTheRepositoryAnswersNoEmptyTree: a repository
// that already has a commit answers no stamp, and the document keeps
// recording no base. Inventing one at the first plan -HEAD now, or the
// empty tree over history- would name a start nobody made.
func TestAPlanStampsNothingWhenTheRepositoryAnswersNoEmptyTree(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: stampingGit{fakeGit: fakeGit{diffErr: errors.New("nothing to measure against")}, stamp: ""},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != "" {
		t.Errorf("Base = %q, want nothing stamped", doc.Base)
	}
	if want := "step T3 added to " + taskRel + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
}

// TestAPlanAddOverTheEmptyTreeWithNoCommitOpensWithoutWeighing: the
// recorded empty tree is a placeholder while no commit exists. The diff
// against it is the whole bootstrap scaffolding, so weighing it would
// refuse the first step of every project odachi scaffolds -and, because
// the placeholder stays recorded, every later one (0487 correction).
func TestAPlanAddOverTheEmptyTreeWithNoCommitOpensWithoutWeighing(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase(emptyTreeBaseSHA))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: fakeGit{diff: authoredDiff("internal/app/thing.go", 401), asked: &asked},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if want := "step T3 added to " + taskRel + mirrorSuffix; res.Message != want {
		t.Errorf("Message = %q, want %q", res.Message, want)
	}
	if asked != "" {
		t.Errorf("measured against %q, want no weighing against the empty-tree placeholder", asked)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the placeholder kept until a commit exists", doc.Base)
	}
}

// TestAPlanAddRestampsTheEmptyTreeToHeadAndWeighsFromThere: once the
// scaffolding is committed, the placeholder's successor is that first real
// HEAD -exactly what a start in a repository with a commit would have
// stamped. The step is weighed against it in the same run and the written
// document records it, so the placeholder never becomes a permanent base.
func TestAPlanAddRestampsTheEmptyTreeToHeadAndWeighsFromThere(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithNoDoneStep(emptyTreeBaseSHA))
	asked := ""
	const headSHA = "c0ffee1234567890abcdef1234567890abcdef12"

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: fakeGit{head: headSHA, diff: authoredDiff("internal/app/thing.go", 5), asked: &asked},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != headSHA {
		t.Errorf("measured against %q, want the restamped HEAD", asked)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != headSHA {
		t.Errorf("Base = %q, want HEAD restamped at the first plan with a commit", doc.Base)
	}
	if step := lastStep(t, files); step.ID != "T3" {
		t.Errorf("last step = %+v, want T3 added against the restamped base", step)
	}
}

// TestAPlanAddPastTheSliceStillRefusesAfterRestampingToHead: the gate
// keeps its teeth once a real base exists. A candidate past the slice
// measured from the restamped HEAD is refused, and a refusal writes
// nothing -the document on disk still records the placeholder, so the
// next plan restamps again instead of weighing from a base never saved.
func TestAPlanAddPastTheSliceStillRefusesAfterRestampingToHead(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithNoDoneStep(emptyTreeBaseSHA))
	asked := ""
	const headSHA = "c0ffee1234567890abcdef1234567890abcdef12"

	message := assertBlocked(t, plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: fakeGit{head: headSHA, diff: authoredDiff("internal/app/thing.go", 401), asked: &asked},
	}, files))

	for _, want := range []string{"401", "400", "odachi start"} {
		if !strings.Contains(message, want) {
			t.Errorf("message %q does not name %s", message, want)
		}
	}
	if asked != headSHA {
		t.Errorf("measured against %q, want the restamped HEAD", asked)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a refused step wrote %v", files.wrote)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the placeholder untouched by a refusal", doc.Base)
	}
}

// TestAPlanCloseOverTheEmptyTreeCountsAgainstTheParentButPersistsNoRestampOverADoneStep:
// at a close, HEAD is the step's own commit, so counting from HEAD would
// count from the step itself -zero lines. The count reads against the
// parent of the step's commit in memory. But the shared seed already has
// a done T1, and that parent carries T1: persisting it as the feature
// base would start every later reader after closed work (0487 third
// correction, flipped from persisting the parent). The placeholder stays
// recorded; with no other done step the same parent does persist, as the
// next test pins.
func TestAPlanCloseOverTheEmptyTreeCountsAgainstTheParentButPersistsNoRestampOverADoneStep(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase(emptyTreeBaseSHA))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2",
		Git: stampingGit{
			fakeGit: fakeGit{head: "stepcommit123", worktree: "stepcommit123", diff: authoredDiff("internal/app/thing.go", 7), asked: &asked},
			parent:  "scaffoldsha123",
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != "scaffoldsha123" {
		t.Errorf("measured against %q, want the parent of the step's commit in memory", asked)
	}
	if !strings.Contains(res.Message, "7 authored lines since base scaffol") {
		t.Errorf("Message = %q, want the count against the parent", res.Message)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the placeholder kept -persisting the parent would jump past the done T1", doc.Base)
	}
}

// TestAPlanCloseWithNoOtherDoneStepPersistsTheParentRestamp: the first
// close of a placeholder document, with no other step done, restamps the
// parent into the recorded base -the scaffolding commit every later
// step counts from. Persistence is guarded by closed work, not banned.
func TestAPlanCloseWithNoOtherDoneStepPersistsTheParentRestamp(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithNoDoneStep(emptyTreeBaseSHA))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T1",
		Git: stampingGit{
			fakeGit: fakeGit{head: "stepcommit123", worktree: "stepcommit123", diff: authoredDiff("internal/app/thing.go", 7), asked: &asked},
			parent:  "scaffoldsha123",
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != "scaffoldsha123" {
		t.Errorf("measured against %q, want the parent of the step's commit", asked)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != "scaffoldsha123" {
		t.Errorf("Base = %q, want the parent persisted when no other step is done", doc.Base)
	}
}

// TestAPlanCloseOnTheFirstCommitCountsAgainstTheEmptyTree: when the
// step's commit is the repository's first, its parent is the empty tree
// itself -the placeholder already names it. The count is the whole tree,
// which is the step's work, and the placeholder stays recorded until the
// next add restamps it to HEAD.
func TestAPlanCloseOnTheFirstCommitCountsAgainstTheEmptyTree(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase(emptyTreeBaseSHA))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2",
		Git: fakeGit{head: "firstcommit123", worktree: "firstcommit123", diff: authoredDiff("internal/app/thing.go", 9), asked: &asked},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != emptyTreeBaseSHA {
		t.Errorf("measured against %q, want the empty tree the first commit forked from", asked)
	}
	if !strings.Contains(res.Message, "9 authored lines since base 4b825dc") {
		t.Errorf("Message = %q, want the count against the empty tree", res.Message)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the placeholder kept for the next add to restamp", doc.Base)
	}
}

// TestAPlanCloseOverTheEmptyTreeWithAnUnreadableStepCommitCountsAgainstHeadWithoutPersistingOverADoneStep:
// when the commit a close names cannot be read, there is no parent to
// restamp to, and the legacy fallback counts against HEAD in memory: a
// real base the repository can diff against beats a count that was not
// taken. But the seed's T1 is already done and HEAD carries it, so the
// fallback is not persisted (0487 third correction, flipped from
// persisting HEAD).
func TestAPlanCloseOverTheEmptyTreeWithAnUnreadableStepCommitCountsAgainstHeadWithoutPersistingOverADoneStep(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase(emptyTreeBaseSHA))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2", Commit: "deadbee",
		Git: stampingGit{
			fakeGit:   fakeGit{head: "headcommit999", diff: authoredDiff("internal/app/thing.go", 3), asked: &asked},
			parentErr: errors.New("unknown commit deadbee"),
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != "headcommit999" {
		t.Errorf("measured against %q, want HEAD as the fallback in memory", asked)
	}
	if !strings.Contains(res.Message, "3 authored lines since base headcom") {
		t.Errorf("Message = %q, want the count against HEAD", res.Message)
	}
	if strings.Contains(res.Message, "the count was not taken") {
		t.Errorf("Message = %q says the count was not taken over a restamped base", res.Message)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the placeholder kept -persisting HEAD would jump past the done T1", doc.Base)
	}
}

// TestARepairOverTheEmptyTreeRestampsToTheParentOfTheGivenCommit: the
// repair write follows the same restamp rule as an open close -the parent
// of the commit it records, not HEAD- so later closes keep counting the
// feature from the scaffolding commit instead of losing the repaired
// step's lines behind a HEAD restamp.
func TestARepairOverTheEmptyTreeRestampsToTheParentOfTheGivenCommit(t *testing.T) {
	files := project()
	doc := taskdoc.TaskDoc{
		Title:        "reserva-de-turno",
		Base:         emptyTreeBaseSHA,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "horario libre u ocupado", Requirement: "R1", Done: true},
			{ID: "T2", Text: "agenda del día", Requirement: "R1"},
		},
		History: []string{`L1 · "reservar turnos"`},
	}
	files.files[taskPath] = []byte(doc.Render())

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T1", Commit: "stepcommit123",
		Git: stampingGit{
			fakeGit: fakeGit{head: "stepcommit123"},
			parent:  "scaffoldsha123",
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	grown := taskdoc.Parse(files.content(t))
	if grown.Base != "scaffoldsha123" {
		t.Errorf("Base = %q, want the parent of the given commit restamped", grown.Base)
	}
	if step := grown.Steps[0]; !step.Done || step.Commit != "stepcommit123" {
		t.Errorf("step = %+v, want the repair recorded", step)
	}
}

// doneStepDoc is a document still recording the empty-tree placeholder
// with its first step already done and remembered by a recorded tree -
// the state a root-commit close leaves behind (0487 second correction).
// The recorded mark is a tree prefix, the spelling a short recorded tree
// carries, so the commit is found by tree in HEAD's history.
func doneStepDoc(recorded string) string {
	return taskdoc.TaskDoc{
		Title:        "reserva-de-turno",
		Base:         emptyTreeBaseSHA,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "horario libre u ocupado", Requirement: "R1", Commit: recorded, Done: true},
			{ID: "T2", Text: "agenda del día", Requirement: "R1"},
		},
		History: []string{`L1 · "reservar turnos"`},
	}.Render()
}

// TestAPlanAddWithADoneRootStepDoesNotRestampPastIt: the reviewer's
// killing scenario, unit-shaped. The first step landed as the root
// commit and closed there, leaving the placeholder recorded. Restamping
// to HEAD at the next add would start every later reader -count, Risk
// log, judged diff- after that step, closing the feature approved with
// its first step outside the candidate. The add opens unweighed (the
// root commit's parent is the empty tree, scaffolding included) and the
// placeholder stays recorded.
func TestAPlanAddWithADoneRootStepDoesNotRestampPastIt(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(doneStepDoc("tree:treeroot12"))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: fakeGit{
			head:  "rootcommit123",
			trees: map[string]string{"rootcommit123": "treeroot123full"},
			diff:  authoredDiff("internal/app/thing.go", 401),
			asked: &asked,
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != "" {
		t.Errorf("measured against %q, want no weighing from a root step's empty-tree parent", asked)
	}
	doc := taskdoc.Parse(files.content(t))
	if doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the placeholder kept -restamping to HEAD would jump past the done step", doc.Base)
	}
	if step := lastStep(t, files); step.ID != "T3" {
		t.Errorf("last step = %+v, want T3 added", step)
	}
	if step := doc.Steps[0]; !step.Done || step.Commit != "tree:treeroot12" {
		t.Errorf("first step = %+v, want its recorded tree untouched", step)
	}
}

// TestAPlanAddWithADoneStepWeighsFromItsParentsCommitWithoutPersistingIt:
// with a done step the persisted restamp is refused, but weighing still
// resolves a real base: the parent of the earliest done step's commit,
// found from its recorded tree. That base is used for this run only; the
// document keeps recording the placeholder, so no later reader starts
// after closed work.
func TestAPlanAddWithADoneStepWeighsFromItsParentsCommitWithoutPersistingIt(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(doneStepDoc("tree:treestep12"))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: stampingGit{
			fakeGit: fakeGit{
				head:  "headcommit999",
				trees: map[string]string{"stepcommit123": "treestep123full"},
				diff:  authoredDiff("internal/app/thing.go", 5),
				asked: &asked,
			},
			parent: "scaffoldsha123",
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != "scaffoldsha123" {
		t.Errorf("measured against %q, want the parent of the earliest done step's commit", asked)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the placeholder persisted -no restamp over a done step", doc.Base)
	}
}

// TestAPlanAddAfterADoneStepKeepsTheBaseDoneBaseRestamped: scaffolding
// C0, first step C1 closed through doneBase, which restamped Base to C0.
// A later add records that same C0 -never HEAD, which by then also
// carries the done step's work.
func TestAPlanAddAfterADoneStepKeepsTheBaseDoneBaseRestamped(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase("scaffoldsha123"))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Text: "cancelar desde el teléfono",
		Git: fakeGit{head: "stepcommit999", diff: authoredDiff("internal/app/thing.go", 7), asked: &asked},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != "scaffoldsha123" {
		t.Errorf("measured against %q, want the base doneBase restamped, not HEAD", asked)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != "scaffoldsha123" {
		t.Errorf("Base = %q, want doneBase's restamp kept", doc.Base)
	}
}

// TestAPlanCloseOverTheEmptyTreeWithAnUnreadableParentKeepsThePlaceholder:
// the step commit is readable but its parent object is not -a shallow
// clone's boundary. Parent answers ErrParentUnreadable, and the close
// counts against the readable placeholder exactly like a root close
// instead of persisting a sha git can never diff against, which would
// leave every later count not taken and the feature range unreadable.
func TestAPlanCloseOverTheEmptyTreeWithAnUnreadableParentKeepsThePlaceholder(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(seedWithBase(emptyTreeBaseSHA))
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2",
		Git: stampingGit{
			fakeGit:   fakeGit{head: "stepcommit123", worktree: "stepcommit123", diff: authoredDiff("internal/app/thing.go", 7), asked: &asked},
			parentErr: fmt.Errorf("probe failed: %w", plan.ErrParentUnreadable),
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != emptyTreeBaseSHA {
		t.Errorf("measured against %q, want the readable placeholder, never the unreadable parent", asked)
	}
	if !strings.Contains(res.Message, "7 authored lines since base 4b825dc") {
		t.Errorf("Message = %q, want the count against the placeholder", res.Message)
	}
	if strings.Contains(res.Message, "the count was not taken") {
		t.Errorf("Message = %q says the count was not taken over a readable placeholder", res.Message)
	}
	if doc := taskdoc.Parse(files.content(t)); doc.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the placeholder kept", doc.Base)
	}
}

// TestAPlanCloseOfAnOlderStepAfterALaterDoneStepPersistsNoHeadBase: the
// empty-mark sibling. Closing T1 after T2 is already done records no
// tree for T1, so doneBase reaches its HEAD fallback to count in memory;
// HEAD carries the done T2, so persisting it would jump past closed
// work. The placeholder stays recorded.
func TestAPlanCloseOfAnOlderStepAfterALaterDoneStepPersistsNoHeadBase(t *testing.T) {
	files := project()
	doc := taskdoc.TaskDoc{
		Title:        "reserva-de-turno",
		Base:         emptyTreeBaseSHA,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "horario libre u ocupado", Requirement: "R1"},
			{ID: "T2", Text: "agenda del día", Requirement: "R1", Commit: "tree:treelater123", Done: true},
		},
		History: []string{`L1 · "reservar turnos"`},
	}
	files.files[taskPath] = []byte(doc.Render())
	asked := ""

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T1",
		Git: fakeGit{head: "headcommit999", diff: authoredDiff("internal/app/thing.go", 3), asked: &asked},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if asked != "headcommit999" {
		t.Errorf("measured against %q, want HEAD counted in memory by the legacy fallback", asked)
	}
	if !strings.Contains(res.Message, "3 authored lines since base headcom") {
		t.Errorf("Message = %q, want the count against HEAD in memory", res.Message)
	}
	grown := taskdoc.Parse(files.content(t))
	if grown.Base != emptyTreeBaseSHA {
		t.Errorf("Base = %q, want the placeholder kept -persisting HEAD would jump past the done T2", grown.Base)
	}
	if step := grown.Steps[0]; !step.Done {
		t.Errorf("first step = %+v, want it closed", step)
	}
}
