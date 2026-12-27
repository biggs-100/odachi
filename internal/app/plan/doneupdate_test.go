package plan_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// TestRepeatingAShortTreeMarkIsANoOp: an existing short tree mark names the
// same bytes the commit expands to, so repeating that commit writes nothing
// and appends no history line whose old and new marks read the same.
func TestRepeatingAShortTreeMarkIsANoOp(t *testing.T) {
	files := project()
	files.files[taskPath] = []byte(doneStepDoc("tree:treeroot12"))
	git := &stagingGit{fakeGit: fakeGit{trees: map[string]string{"rootcommit123": "treeroot123full"}}}

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Commit: "rootcommit123", Git: git}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, "was already done") {
		t.Errorf("Message = %q, want the already-done no-op", res.Message)
	}
	if len(files.wrote) != 0 || len(files.backups) != 0 || len(git.staged) != 0 {
		t.Errorf("wrote %v, backed up %v, staged %v; want no change", files.wrote, files.backups, git.staged)
	}
	if got := taskdoc.Parse(files.content(t)).Steps[0].Commit; got != "tree:treeroot12" {
		t.Errorf("Commit = %q, want the recorded mark untouched", got)
	}
}

// TestPlanUpdatesADoneStepsTreeWithTheCommitItWasGiven: a canonical readable
// commit updates a closed step's recorded tree and names old and new in the
// history; the close guidance stages the task doc for the docs commit.
func TestPlanUpdatesADoneStepsTreeWithTheCommitItWasGiven(t *testing.T) {
	const tree = "5055fcf605aaf853f750b93dc95f6f1fdc21569b"
	files := project()
	git := &stagingGit{fakeGit: fakeGit{trees: map[string]string{"fix1234": tree}}}

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1", Commit: "fix1234", Git: git}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !slices.Equal(git.staged, []string{taskRel}) {
		t.Errorf("staged %v, want [%s]", git.staged, taskRel)
	}
	if !strings.Contains(res.Message, "git restore --staged "+taskRel) {
		t.Errorf("Message = %q, want the amend guidance naming git restore --staged %s", res.Message, taskRel)
	}
	doc := taskdoc.Parse(files.content(t))
	if got := doc.Steps[0].Commit; got != "tree:"+tree {
		t.Errorf("Commit = %q, want tree:%s", got, tree)
	}
	if !strings.Contains(doc.History[len(doc.History)-1], "4a1c9f to tree:5055fcf") {
		t.Errorf("History = %v, want old and new marks", doc.History)
	}
	if len(files.wrote) != 1 || len(files.backups) != 1 {
		t.Errorf("wrote %v and backed up %v, want one write and one backup", files.wrote, files.backups)
	}
}
