package plan_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// stepWithSharedTree is a document whose done T1 already recorded tree:shared
// and whose T2 is open: the shape `--commit HEAD` sees when the T2 code commit
// failed and HEAD still is T1's commit.
func stepWithSharedTree(shared string) string {
	return taskdoc.TaskDoc{
		Title:        "reserva-de-turno",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}, {ID: "R2", Text: "ver la agenda"}},
		DoneWhen:     []string{"Reservo un turno y aparece en la agenda (R1)"},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "horario libre u ocupado", Requirement: "R1", Commit: "tree:" + shared, Done: true},
			{ID: "T2", Text: "agenda del día", Requirement: "R2"},
		},
		History: []string{`L1 · "reservar turnos"`},
	}.Render()
}

// TestPlanDoneRefusesACommitCarryingAnotherStepsTree: passing the previous
// commit for T2 because the T2 commit failed records T2 over T1's bytes. The
// refusal names the previous step and leaves T2 open.
func TestPlanDoneRefusesACommitCarryingAnotherStepsTree(t *testing.T) {
	const shared = "5055fcf605aaf853f750b93dc95f6f1fdc21569b"
	const moved = "7bc78db4200c32c2d4fb706b78a5b40c485170ac"
	files := project()
	files.files[taskPath] = []byte(stepWithSharedTree(shared))

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2", Commit: "oldhead",
		Git: fakeGit{
			trees:    map[string]string{"oldhead": shared},
			worktree: moved,
			between:  []string{"internal/app/plan/plan.go"},
		},
	}, files)

	message := assertBlocked(t, res)
	for _, want := range []string{"T1", "oldhead", "did not close"} {
		if !strings.Contains(message, want) {
			t.Errorf("Message = %q, want it to name %q", message, want)
		}
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; step.Done {
		t.Errorf("step = %+v, want T2 to stay open", step)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a refused close wrote %v, want nothing", files.wrote)
	}
}

// docWithT2Done is stepWithSharedTree with T2 already done on another tree:
// the repair path a repeated --commit reaches.
func docWithT2Done(shared, t2 string) string {
	return taskdoc.TaskDoc{
		Title:        "reserva-de-turno",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}, {ID: "R2", Text: "ver la agenda"}},
		DoneWhen:     []string{"Reservo un turno y aparece en la agenda (R1)"},
		Steps: []taskdoc.Step{
			{ID: "T1", Text: "horario libre u ocupado", Requirement: "R1", Commit: "tree:" + shared, Done: true},
			{ID: "T2", Text: "agenda del día", Requirement: "R2", Commit: "tree:" + t2, Done: true},
		},
		History: []string{`L1 · "reservar turnos"`},
	}.Render()
}

// TestPlanDoneRepairRefusesACommitCarryingAnotherStepsTree: repairing a done
// step must not bypass the duplicate-tree guard and overwrite T2 with T1's tree.
func TestPlanDoneRepairRefusesACommitCarryingAnotherStepsTree(t *testing.T) {
	const shared = "5055fcf605aaf853f750b93dc95f6f1fdc21569b"
	const t2 = "7bc78db4200c32c2d4fb706b78a5b40c485170ac"
	files := project()
	files.files[taskPath] = []byte(docWithT2Done(shared, t2))

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2", Commit: "oldhead",
		Git: fakeGit{trees: map[string]string{"oldhead": shared}},
	}, files)

	message := assertBlocked(t, res)
	for _, want := range []string{"T1", "oldhead", "did not close"} {
		if !strings.Contains(message, want) {
			t.Errorf("Message = %q, want it to name %q", message, want)
		}
	}
	if got := taskdoc.Parse(files.content(t)).Steps[1].Commit; got != "tree:"+t2 {
		t.Errorf("T2 mark = %q, want the recorded %q untouched", got, "tree:"+t2)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a refused repair wrote %v, want nothing", files.wrote)
	}
}

// TestPlanDoneWarningIgnoresTheClosingTaskDoc: plan itself rewrites the task doc
// it is about to stage, and that paperwork must not turn into a missed-work
// warning on every --commit close.
func TestPlanDoneWarningIgnoresTheClosingTaskDoc(t *testing.T) {
	const stepTree = "5055fcf605aaf853f750b93dc95f6f1fdc21569b"
	const worktree = "7bc78db4200c32c2d4fb706b78a5b40c485170ac"
	files := project()

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2", Commit: "stepcommit",
		Git: fakeGit{
			trees:    map[string]string{"stepcommit": stepTree},
			worktree: worktree,
			between:  []string{taskRel, "internal/app/plan/plan.go"},
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	warning := warningAfter(res.Message, "the commit named does not carry the worktree changes")
	if warning == "" {
		t.Fatalf("Message = %q, want the uncommitted-work warning", res.Message)
	}
	if strings.Contains(warning, taskRel) {
		t.Errorf("warning = %q names the task document plan itself rewrote", warning)
	}
	if !strings.Contains(warning, "internal/app/plan/plan.go") {
		t.Errorf("warning = %q lost the real uncommitted work", warning)
	}

	onlyDoc := project()
	clean := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2", Commit: "stepcommit",
		Git: fakeGit{
			trees:    map[string]string{"stepcommit": stepTree},
			worktree: worktree,
			between:  []string{taskRel},
		},
	}, onlyDoc)
	if clean.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", clean.Code, plan.CodeOK, clean.Message)
	}
	if strings.Contains(clean.Message, "does not carry the worktree") {
		t.Errorf("Message = %q warns about the task document alone", clean.Message)
	}
}

// warningAfter slices the clause that starts at prefix and ends at the next
// sentence separator, so a test can tell the warning from the close guidance.
func warningAfter(message, prefix string) string {
	at := strings.Index(message, prefix)
	if at < 0 {
		return ""
	}
	rest := message[at+len(prefix):]
	if end := strings.Index(rest, " · "); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

// TestPlanDoneWarnsWhenTheNamedCommitMissesUncommittedWork: a commit whose
// tree differs from the worktree is an explicit choice the human can make for
// unrelated leftovers, but the close must name the files it does not carry so
// an uncommitted step is never recorded in silence.
func TestPlanDoneWarnsWhenTheNamedCommitMissesUncommittedWork(t *testing.T) {
	const stepTree = "5055fcf605aaf853f750b93dc95f6f1fdc21569b"
	const worktree = "7bc78db4200c32c2d4fb706b78a5b40c485170ac"
	files := project()

	res := plan.Run(plan.Options{
		Dir: "raiz", Done: "T2", Commit: "stepcommit",
		Git: fakeGit{
			trees:    map[string]string{"stepcommit": stepTree},
			worktree: worktree,
			between:  []string{"internal/app/plan/plan.go", "docs/next-session.md"},
		},
	}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	for _, want := range []string{"does not carry the worktree", "internal/app/plan/plan.go", "docs/next-session.md"} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("Message = %q, want it to name %q", res.Message, want)
		}
	}
	if step := taskdoc.Parse(files.content(t)).Steps[1]; !step.Done || step.Commit != "tree:"+stepTree {
		t.Errorf("step = %+v, want T2 done with the named commit's tree", step)
	}
}
