package plan

import (
	"errors"
	"strings"

	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// emptyTreeStamp answers the base a document that records none stamps at
// its first plan (0487): the empty tree when the repository has no commit
// yet, and "" in every other case -a base already recorded, no repository
// wired, a commit already present, or a repository that could not answer.
// The stamp is the only base a first plan may invent, because it is the
// one start could not have recorded: when the document was written there
// was no commit, and the empty tree is the truthful name for that start.
// Anything else already had its chance to be recorded, and guessing it
// now would name a start nobody made.
func emptyTreeStamp(base string, opts Options) string {
	if strings.TrimSpace(base) != "" || opts.Git == nil {
		return ""
	}
	stamp, err := opts.Git.EmptyTreeBase(opts.Dir)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(stamp)
}

// isEmptyTreeBase reports whether base is the empty-tree placeholder. The
// adapter answers, in the repository's own hash: this package never types
// the empty-tree sha as the deciding test, so a placeholder a repository
// with a longer hash stamped is still recognized (0487 correction).
func isEmptyTreeBase(base string, opts Options) bool {
	if strings.TrimSpace(base) == "" || opts.Git == nil {
		return false
	}
	return opts.Git.IsEmptyTree(opts.Dir, base)
}

// headCommit answers the commit HEAD points at, or "" when there is none
// or git cannot answer: both read as "no successor for the placeholder
// yet", never as a base to weigh against.
func headCommit(opts Options) string {
	if opts.Git == nil {
		return ""
	}
	head, err := opts.Git.Head(opts.Dir)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(head)
}

// addBase resolves the two bases one add run needs: the base it weighs
// against, and the base the written document records. They differ in
// exactly one state -the empty-tree placeholder with no commit yet, which
// persists as recorded but weighs as nothing, like the no-base document
// it came from: the diff against it is the bootstrap scaffolding, and
// weighing scaffolding would refuse the first step and every step after
// it, because the placeholder stays recorded. Once a commit exists the
// placeholder restamps to HEAD -what a start in a repository with a
// commit stamps- and both answers are that HEAD from this run on. A real
// recorded base is returned untouched, and a document with no base in a
// repository that already has commits stays base-less, as it always was:
// only the placeholder has a successor to restamp to.
//
// The persisted restamp to HEAD happens only while no step is marked
// done (0487 second correction): commits before any closed step are
// bootstrap scaffolding, but a HEAD that already carries a closed step
// is not -restamping to it would start every later reader of the
// recorded base (count, Risk log, judged diff) after that step, and the
// feature could close approved with its first step outside the
// candidate. With a done step the placeholder persists untouched, and
// weighing resolves the parent of the earliest done step's commit for
// this run only (earliestDoneParent); when that parent is the empty
// tree or cannot be resolved, the step opens unweighed.
func addBase(current tasks.Document, opts Options) (effective, persist string) {
	recorded := strings.TrimSpace(current.Doc.Base)
	effective, persist = recorded, recorded
	if recorded == "" {
		if stamp := emptyTreeStamp(recorded, opts); stamp != "" {
			effective, persist = stamp, stamp
		}
	}
	if !isEmptyTreeBase(effective, opts) {
		return effective, persist
	}
	if hasDoneStep(current.Doc) {
		return earliestDoneParent(current.Doc, opts), persist
	}
	if head := headCommit(opts); head != "" {
		return head, head
	}
	return "", persist
}

// hasDoneStep reports whether any step in the document is marked done:
// the line between bootstrap scaffolding, which a restamp may absorb
// into the base, and closed feature work, which it must never jump over.
func hasDoneStep(doc taskdoc.TaskDoc) bool {
	for _, step := range doc.Steps {
		if step.Done {
			return true
		}
	}
	return false
}

// earliestDoneParent resolves the weighing base for an add over a
// document that still records the empty-tree placeholder beside a done
// step: the parent of the earliest done step's commit, found from the
// tree that step recorded. It answers "" -open unweighed, never
// persist- when that commit or its parent cannot be resolved, and when
// the parent is the empty tree itself (a root-commit step): weighing
// against the empty tree would count the scaffolding again.
func earliestDoneParent(doc taskdoc.TaskDoc, opts Options) string {
	if opts.Git == nil {
		return ""
	}
	for _, step := range doc.Steps {
		if !step.Done {
			continue
		}
		commit := doneStepCommit(step, opts)
		if commit == "" {
			return ""
		}
		parent, isRoot, err := opts.Git.Parent(opts.Dir, commit)
		if err != nil || isRoot || strings.TrimSpace(parent) == "" {
			return ""
		}
		return strings.TrimSpace(parent)
	}
	return ""
}

// doneStepCommit finds the commit a done step landed in from what the
// step recorded: a tree: mark names bytes, so the commit is the oldest
// in HEAD's history carrying that tree (by prefix, for a short recorded
// tree); a bare sha is the commit itself. "" when neither resolves.
func doneStepCommit(step taskdoc.Step, opts Options) string {
	recorded := strings.TrimSpace(step.Commit)
	if recorded == "" {
		return ""
	}
	if tree, ok := strings.CutPrefix(recorded, "tree:"); ok {
		tree = strings.TrimSpace(tree)
		if tree == "" {
			return ""
		}
		commit, err := opts.Git.CommitWithTree(opts.Dir, tree)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(commit)
	}
	return recorded
}

// hasOtherDoneStep reports whether a step other than the one closing is
// already marked done. The step being closed never counts against
// itself: a repair names its own done step, and an open close names a
// step that is not done yet.
func hasOtherDoneStep(doc taskdoc.TaskDoc, closingID string) bool {
	for _, step := range doc.Steps {
		if step.Done && !strings.EqualFold(step.ID, closingID) {
			return true
		}
	}
	return false
}

// doneBase resolves the same two bases at a close, with the restamp
// target the step's own history decides. The choice, stated once: at a
// close HEAD is usually the step's own commit, so restamping a
// placeholder base to HEAD would count from the step itself -zero lines
// for work already paid. The counting target is therefore the parent of
// the step's commit, the scaffolding commit the step forked from. Edges:
// a step commit that is the repository's first has no parent, and its
// parent is the empty tree itself, so counting and the recorded base
// stay at the placeholder -and later adds weigh from that same parent
// resolution without ever persisting past the closed step (addBase); a
// parent the header names but this repository cannot read
// (ErrParentUnreadable, a shallow boundary) is unknown, not a root: the
// placeholder stays for counting and for the record, and the unreadable
// sha is never persisted nor trusted; and a step commit nobody can name
// -a recorded tree:, or a spelling this repository cannot read- has no
// parent to ask for, so the legacy fallback counts against HEAD. With no
// commit at all there is nothing to restamp to, and the count reads
// against the empty tree, the whole tree a first feature authored.
//
// Persistence is guarded separately from counting (0487 third
// correction): a restamp -parent or HEAD fallback- is persisted only
// when no other step is already done. That parent or HEAD may carry a
// closed step, and persisting it would start every later reader of the
// recorded base after that step. Counting for this close may still use
// the parent in memory, which is this step's own correct count; the
// placeholder simply stays recorded. A recorded empty-tree base with a
// commit present therefore always leaves this helper with a readable
// counting base: never the not-taken sentence.
func doneBase(current tasks.Document, opts Options, stepCommit, closingID string) (effective, persist string) {
	recorded := strings.TrimSpace(current.Doc.Base)
	effective, persist = recorded, recorded
	if recorded == "" {
		if stamp := emptyTreeStamp(recorded, opts); stamp != "" {
			effective, persist = stamp, stamp
		}
	}
	if !isEmptyTreeBase(effective, opts) {
		return effective, persist
	}
	head := headCommit(opts)
	if head == "" {
		return effective, persist
	}
	persistRestamp := !hasOtherDoneStep(current.Doc, closingID)
	if strings.TrimSpace(stepCommit) != "" {
		parent, isRoot, err := opts.Git.Parent(opts.Dir, stepCommit)
		switch {
		case errors.Is(err, ErrParentUnreadable):
			return effective, persist
		case err == nil && isRoot:
			return effective, persist
		case err == nil && strings.TrimSpace(parent) != "":
			effective = strings.TrimSpace(parent)
			if persistRestamp {
				persist = effective
			}
			return effective, persist
		}
	}
	effective = head
	if persistRestamp {
		persist = head
	}
	return effective, persist
}
