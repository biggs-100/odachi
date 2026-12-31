// Package plan implements `odachi plan`: adding the next step to the current
// task document and closing a step that is done.
//
// The agent used to add steps by editing Markdown by hand. A hand-written
// section that the canonical renderer does not know made every later `ask` fail
// and the project got stuck. `plan` closes that hole: the step is added to the
// parsed document and the whole file is written back through the canonical
// renderer, using the same write guard as `ask`.
package plan

import (
	"errors"
	"fmt"
	"strings"

	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/authorship"
	"github.com/biggs-100/odachi/internal/domain/gate"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// Exit codes (Contract IX). Unlike `ask`, plan never needs a human answer: it
// either writes or explains what is wrong.
const (
	// CodeOK means the document was written, or the step was already done.
	CodeOK = 0
	// CodeBlocked means the flags contradict, the text is invalid, or there is
	// nothing to plan into.
	CodeBlocked = 1
)

// Options is one `odachi plan` invocation. Either Text (add a step) or Done
// (close a step) is set, never both.
type Options struct {
	Dir string

	// Text is the new step's text.
	Text string
	// Requirement links the new step to an R the document declares.
	Requirement string
	// Specs are the brief specs the new step answers, cited by number
	// (S1, S2…): repeatable, and each entry may be comma-separated. The
	// step records the numbers; the texts stay in brief.md (0496).
	Specs []string
	// Done is the T id to mark as done.
	Done string
	// Route is who runs the new step: inline, delegated, or empty when nobody
	// declared it. Agent names the other agent, and only exists with delegated.
	Route, Agent string
	// Skills are the craft a delegated step owes, by name: the plan records them
	// and `odachi delegate` resolves them to the exact paths the worker reads.
	Skills []string
	// Commit is the commit that closed the step; it only makes sense with Done.
	Commit string
	// Git answers the two trees the done form compares. It is optional: without
	// it a step closes with no mark, which is what the first day and a test
	// without a repository need.
	Git Git
	// Feature is the number of the task document to write to. Zero means the
	// highest, which is the feature the human is working on now.
	Feature int
	// WaiveExam records the human's decision that a documentation-only skill
	// change closes without paying a new exam; WaiveExamReason is required.
	WaiveExam       bool
	WaiveExamReason string
	// Correction opens a step that answers a review finding after the planned
	// steps closed. It bypasses the 400-line cap and does not reopen old steps;
	// its own authored lines are bounded by the correction budget.
	Correction bool
	// CorrectionReason is the human's reason when a correction needs more than
	// its proportional budget; it is recorded in the task document.
	CorrectionReason string
	// TaskExternal says the task document lives outside the worktree (in the
	// project's Engram store), so closing a step neither stages it in git nor
	// asks for a task-doc commit.
	TaskExternal bool
}

// Git answers the questions both forms ask. Closing a step needs the two trees to
// compare -whether the bytes the step produced are the commit that carries them,
// and which tree a commit carries- because a mark is only honest when the worktree
// is that commit. Opening one needs the diff of the feature so far, which is how
// the plan weighs a feature that has already written more than one task may carry.
type Git interface {
	HeadTree(root string) (string, error)
	WorktreeTree(root string) (string, error)
	// Between names the paths that differ between two trees: a worktree that is
	// not HEAD owes the names of what keeps it dirty, not only that it differs.
	Between(root, from, to string) ([]string, error)
	TreeOf(root, commit string) (string, error)
	// Diff is the text of the change between base and the tree that stands: the
	// same bytes the plan weighs before a step opens and the close names after
	// it, so no two doors can disagree about what this feature already authored
	// (0334, 0339).
	Diff(root, base string) (string, error)
	// Stage adds one path to the real index. The close writes the task doc after
	// the proof was taken, so it stages that one path itself: the tree the proof
	// describes and the tree the commit carries become the same tree. It must
	// never sweep the rest of the worktree in - that is the human's decision.
	Stage(root, path string) error
	// EmptyTreeBase answers the base a document that records none stamps at
	// its first plan: git's empty tree, written into the object database,
	// when the repository has no commit yet, and "" when one exists (0487).
	// Stamping only that case is the point: HEAD now would name the
	// feature's own first commits as its start, and the empty tree over a
	// project that began from a commit would count history nobody here
	// authored. An error reads as "no stamp", keeping the not-taken
	// sentence for a repository git cannot answer.
	EmptyTreeBase(root string) (string, error)
	// Head answers the commit HEAD points at, or an error when there is
	// none: the successor a recorded empty-tree placeholder restamps to
	// once the scaffolding is committed (0487 correction). Only the
	// placeholder restamps -a real recorded base never moves.
	Head(root string) (string, error)
	// IsEmptyTree answers whether base is this repository's empty tree, in
	// the repository's own hash. The adapter answers it, never a sha
	// typed in this package, so a placeholder stamped by a repository
	// with a longer hash is still recognized here.
	IsEmptyTree(root, base string) bool
	// Parent answers the commit before commit in three states: a true
	// root ("", true, nil), a readable parent (sha, false, nil), and a
	// parent present in the commit object but unreadable here ("", false,
	// an error wrapping ErrParentUnreadable) -unknown, never a sha to
	// trust or persist. An unreadable commit itself is a plain error.
	// Parent is the restamp target at a close, where HEAD is usually the
	// step's own commit and counting from it would count from the step
	// itself.
	Parent(root, commit string) (string, bool, error)
	// CommitWithTree answers the oldest commit reachable from HEAD
	// carrying the tree a recorded mark names, by prefix: how the commit
	// a done step landed in is found from the tree the document stored,
	// so its parent can resolve the weighing base without ever
	// restamping past that step (0487 second correction).
	CommitWithTree(root, tree string) (string, error)
}

// ErrParentUnreadable marks Parent's third state: the step commit is
// readable and names a parent, but that parent object is not readable in
// this repository (a shallow clone's boundary). Adapters implementing
// Parent wrap it (errors.Is) so a close can keep the readable placeholder
// base instead of trusting or persisting a sha git cannot diff against.
// An unreadable step commit itself is a plain error, never this one.
var ErrParentUnreadable = errors.New("plan: the parent commit is not readable in this repository")

// Files is the disk port: enough to find the document, read it, back it up and
// replace it.
type Files interface {
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
	Write(path string, data []byte) error
	Backup(path string) (string, error)
}

// Result is what the CLI prints and exits with. It has the same shape as
// start.Result so the CLI reports every verb the same way.
type Result struct {
	Code    int
	Message string
	Task    string
	Files   []string
}

// The two forms of the command, once the flags are validated.
const (
	formAdd   = "add"
	formDone  = "done"
	formWaive = "waive"
)

// usage is the one-line reminder of the two shapes, repeated in errors because
// a blocked message must name the command that unblocks it.
const usage = `odachi plan "<text>" [--req R1] [--spec S1,S2] [--route inline | --route delegated --agent <name> --skill <name>] · odachi plan --done T2 [--commit abc1234]`

// Run performs one `odachi plan`.
func Run(opts Options, files Files) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}

	form, problem := validate(opts)
	if problem != "" {
		return blocked(problem)
	}

	current, err := tasks.Feature(files, opts.Dir, opts.Feature)
	if err != nil {
		return blocked(oneLine(err.Error()))
	}

	if form == formWaive {
		return waiveExam(current, files, opts)
	}
	if form == formDone {
		return markDone(current, files, opts)
	}
	return add(current, files, opts)
}

// validate picks the form and rejects the combinations that plan nothing. A
// contradictory call is blocked before the document is even read.
func validate(opts Options) (string, string) {
	text := strings.TrimSpace(opts.Text)
	done := strings.TrimSpace(opts.Done)
	requirement := strings.TrimSpace(opts.Requirement)
	commit := strings.TrimSpace(opts.Commit)
	route := strings.TrimSpace(opts.Route)
	agent := strings.TrimSpace(opts.Agent)
	waiveReason := strings.TrimSpace(opts.WaiveExamReason)
	correctionReason := strings.TrimSpace(opts.CorrectionReason)

	if opts.WaiveExam {
		if waiveReason == "" {
			return "", `--waive-exam needs --because "<why>": a waiver nobody can read is a silence with a flag`
		}
		if text != "" || done != "" || requirement != "" || commit != "" || route != "" || agent != "" || len(opts.Skills) > 0 || len(opts.Specs) > 0 || opts.Correction {
			return "", `--waive-exam records only the exam waiver: give no step flags`
		}
		return formWaive, ""
	}
	if opts.Correction && (done != "" || text == "") {
		return "", `--correction opens a new correction step: write odachi plan "<fix>" --req R<n> --correction`
	}
	if waiveReason != "" && !opts.WaiveExam {
		return "", `--because only goes with --waive-exam or --correction in this verb: run odachi plan --waive-exam --because "<why>" or odachi plan "<fix>" --correction --because "<why>"`
	}
	if correctionReason != "" && !opts.Correction {
		return "", `--because only goes with --waive-exam or --correction in this verb: run odachi plan "<fix>" --correction --because "<why>"`
	}

	switch {
	case done == "" && commit != "":
		return "", `--commit only goes with a step you are marking: run odachi plan --done T2 --commit <sha>`
	case done != "" && (route != "" || agent != "" || len(opts.Skills) > 0):
		return "", `--route, --agent and --skill describe a step you open, and this run closes one: run odachi plan "<text>" --route inline, or --route delegated --agent <name> --skill <name>`
	case done != "" && len(opts.Specs) > 0:
		return "", `--spec describes a step you open, and this run closes one: run odachi plan "<text>" --spec S1, or odachi plan --done T2`
	case text != "" && done != "":
		return "", "use one form of odachi plan at a time: " + usage
	case done != "" && requirement != "":
		return "", `--req only goes with the text of a new step: run odachi plan "<text>" --req ` + requirement
	case done != "":
		return formDone, ""
	case text == "":
		return "", `missing the step: write odachi plan "<text>" to add one or odachi plan --done T2 to mark one done`
	}
	return formAdd, ""
}

// waiveExam records the human's waiver so check stops demanding a new exam for
// a documentation-only skill change. The reason is part of the record.
func waiveExam(current tasks.Document, files Files, opts Options) Result {
	grown := current.Doc
	grown.ExamWaived = true
	grown.ExamWaiverReason = strings.TrimSpace(opts.WaiveExamReason)
	topic := stampMirror(current, &grown)
	if err := tasks.SaveWithBackup(files, current, grown); err != nil {
		return blocked(err.Error())
	}
	return Result{
		Code:    CodeOK,
		Message: "exam waived for " + current.Rel + ": " + grown.ExamWaiverReason + " · mirror to " + topic,
		Task:    current.Rel,
		Files:   []string{current.Rel},
	}
}

// add appends the next step. The number and the link are decided by the domain,
// and the write is canonical by construction.
func add(current tasks.Document, files Files, opts Options) Result {
	// The specs are checked against this feature's brief block before
	// anything else: an invalid citation is refused naming the valid ones,
	// including on a light feature, whose only spec is S1 (0496).
	specs, refusal := checkSpecs(current, files, opts)
	if refusal != "" {
		return blocked(refusal)
	}

	// A light feature is one line, and its document says so. A second step would
	// leave a document that still claims the lane while carrying a plan: the way
	// out is a brief, not a quieter lie (0166). A correction cannot open a second
	// step either: it stays in the one step and points at the re-record lane (0547).
	if current.Doc.Light {
		return blocked(lightStepRefusal(current, opts.Correction))
	}

	// The base this run weighs against is resolved before the step exists
	// (addBase): a document that records none stamps the empty tree here,
	// at its first plan, with the same rules start applies -and the empty
	// tree is only a placeholder for "no commit existed". While no commit
	// exists the step opens unweighed, like a base-less document, because
	// the diff against the placeholder is the bootstrap scaffolding
	// itself; once that scaffolding is committed the placeholder restamps
	// to HEAD and this same run weighs from there (0487 correction).
	effective, persist := addBase(current, opts)
	weighed := current
	weighed.Doc.Base = effective

	// The feature is weighed before the step exists. The close measures the same
	// candidate once the work is paid; this is the one moment the number can stop
	// more of it from arriving (0334). A correction step answers a review finding
	// after the plan closed and is paid work, so it does not pay that cap twice.
	refusal, note := sliceVerdict(weighed, opts)
	if opts.Correction {
		refusal = ""
		note = "correction step: it bypasses the 400-line cap and does not reopen earlier steps"
		if original := current.Doc.AuthoredLines; original > 0 {
			m := measure(weighed, opts)
			if m.took() {
				budget := (original + 1) / 2
				if budget > 200 {
					budget = 200
				}
				extra := m.lines - original
				if extra < 0 {
					extra = 0
				}
				if extra > budget {
					if strings.TrimSpace(opts.CorrectionReason) == "" {
						return blocked(fmt.Sprintf(
							"this correction authored %d lines beyond the feature's original %d, over the correction budget of %d (min(200, ceil(%d/2))): name why with odachi plan --correction --because \"<why>\"",
							extra, original, budget, original))
					}
					note += fmt.Sprintf("; %d lines over the correction budget of %d, accepted because: %s", extra-budget, budget, strings.TrimSpace(opts.CorrectionReason))
				}
			} else if m.why != noRepo && m.why != noBase {
				note += "; correction budget was not measured: " + m.why
			}
		}
	}
	if refusal != "" {
		return blocked(refusal)
	}

	grown, err := current.Doc.AddStepBySkillsSpecs(opts.Text, opts.Requirement, taskdoc.Route{Kind: opts.Route, Agent: opts.Agent}, opts.Skills, specs)
	if err != nil {
		return blocked(oneLine(err.Error()) + " (en " + current.Rel + ")")
	}
	if opts.Correction {
		grown.Steps[len(grown.Steps)-1].Correction = true
		if reason := strings.TrimSpace(opts.CorrectionReason); reason != "" {
			grown = grown.AppendHistory("Correction " + grown.Steps[len(grown.Steps)-1].ID + ": " + reason)
		}
	}
	grown.Base = persist
	topic := stampMirror(current, &grown)

	if err := tasks.SaveWithBackup(files, current, grown); err != nil {
		return blocked(err.Error())
	}

	step := grown.Steps[len(grown.Steps)-1]
	message := fmt.Sprintf("step %s added to %s", step.ID, current.Rel)
	if note != "" {
		message += " · " + note
	}
	message += " · mirror to " + topic
	return Result{
		Code:    CodeOK,
		Message: message,
		Task:    current.Rel,
		Files:   []string{current.Rel},
	}
}

// Why a count was not taken. The first two are not failures -a document that
// records no base has nothing to be measured against, and a caller that wired no
// repository has no trees to compare- so the plan stays silent for them, which is
// the sentence it always printed. Anything else is a repository that could not
// answer, and both moments name it (0332, 0334, 0339).
const (
	noBase = "this task doc records no base"
	noRepo = "no repository is wired"
)

// measurement is the one reading of what a feature has authored: the lines
// between the base the document records and the tree that stands, and that base.
// Why is empty when Lines is a number; when it is not, Lines carries no value and
// Why is the clause that explains the absence.
//
// This package asks the question twice -the plan weighs a feature before another
// step opens, the close records it once the work is paid- and both read measure,
// which counts with the same authorship.Lines the gate counts with. A second
// count would let the moments speak about different bytes (0331, 0334, 0339).
type measurement struct {
	lines int
	base  string
	why   string
}

// took reports whether the reading produced a number.
func (m measurement) took() bool { return m.why == "" }

// measure reads the feature's cost, or says why it could not be read.
func measure(current tasks.Document, opts Options) measurement {
	if opts.Git == nil {
		return measurement{why: noRepo}
	}
	base := strings.TrimSpace(current.Doc.Base)
	if base == "" {
		return measurement{why: noBase}
	}

	m := measurement{base: base}
	diff, err := opts.Git.Diff(opts.Dir, base)
	if err != nil {
		m.why = oneLine(err.Error())
		return m
	}
	m.lines = authorship.Lines(diff)
	return m
}

// sliceVerdict answers whether this feature may still grow a step. A refusal
// carries the number it measured, the limit one task carries and the door that
// starts the rest as a feature of its own; a note says the number could not be
// taken, because a measurement nobody could read is not a candidate under it, and
// a repository a caller did not wire -or a document with no base- has nothing to
// weigh against (0334). The reading itself is measure's, so the close cannot
// disagree with this door about the same feature (0339).
func sliceVerdict(current tasks.Document, opts Options) (refusal, note string) {
	m := measure(current, opts)
	switch {
	case m.why == noRepo || m.why == noBase:
		// Nothing to weigh, and no note: the step opens with the sentence it
		// always printed.
		return "", ""
	case !m.took():
		return "", "the slice was not measured: " + m.why
	case m.lines > gate.SliceLines:
		return fmt.Sprintf("the candidate is %d authored lines and one feature authors at most %d: plan the rest with odachi start",
			m.lines, gate.SliceLines), ""
	}
	return "", ""
}

// markDone closes a step and records the commit that closed it. Closing a
// closed step without a new commit is a no-op that writes nothing; a different
// --commit repairs the recorded tree, appends the old mark to the history and
// keeps the document's memory of the work.
//
// It also names what the feature has authored since its base. The number cannot
// stop this work any more -it is paid- so the close reports it and the limit the
// feature's own close applies, instead of refusing what is already written (0339).
func markDone(current tasks.Document, files Files, opts Options) Result {
	id := strings.ToUpper(strings.TrimSpace(opts.Done))

	step, ok := findStep(current.Doc, id)
	if !ok {
		return blocked(unknownStep(current, id))
	}
	// The document's own spelling wins: a hand-written `t2` stays `t2` when the
	// tool marks it, because Record matches the id it has.
	id = step.ID
	given := strings.TrimSpace(opts.Commit)

	// A light feature has one step, so a correction after a review has nowhere
	// else to live: the step is re-recorded with the corrected tree and the
	// history keeps the one it had. The lane stays one line and the document
	// stops naming a tree the work left behind (0166).
	if step.Done && current.Doc.Light && given != "" {
		mark := canonicalMark(opts, given)
		if !sameMark(step.Commit, mark) {
			if reason := duplicateStepTree(current.Doc, id, mark, given); reason != "" {
				return blocked(reason)
			}
			grown, problem := recordRepairedStep(current, id, step.Commit, mark)
			if problem != nil {
				return *problem
			}
			topic := stampMirror(current, &grown)
			if err := tasks.SaveWithBackup(files, current, grown); err != nil {
				return blocked(err.Error())
			}
			return Result{
				Code:    CodeOK,
				Message: fmt.Sprintf("step %s re-recorded · %s -> %s · mirror to %s", id, shortMark(step.Commit), shortMark(mark), topic),
				Task:    current.Rel,
				Files:   []string{current.Rel},
			}
		}
	}

	// A step already done is the memory of work finished: re-running without a
	// different mark writes nothing, and the same --commit is a no-op. A step
	// that closed with no mark can still be given the bytes it produced (0164),
	// and a mark the work moved past is replaced while the history keeps the old
	// one.
	if step.Done {
		if given == "" {
			if step.Commit != "" {
				return Result{
					Code:    CodeOK,
					Message: fmt.Sprintf("step %s was already done · mirror to %s", id, mirrorTopic(current)),
					Task:    current.Rel,
				}
			}
			return Result{
				Code: CodeOK,
				Message: fmt.Sprintf("step %s was already done with no mark; pass --commit <sha> to record the tree it produced · mirror to %s",
					id, mirrorTopic(current)),
				Task: current.Rel,
			}
		}

		mark := canonicalMark(opts, given)
		if sameMark(step.Commit, mark) {
			return Result{
				Code:    CodeOK,
				Message: fmt.Sprintf("step %s was already done · mirror to %s", id, mirrorTopic(current)),
				Task:    current.Rel,
			}
		}
		if reason := duplicateStepTree(current.Doc, id, mark, given); reason != "" {
			return blocked(reason)
		}
		grown, problem := recordRepairedStep(current, id, step.Commit, mark)
		if problem != nil {
			return *problem
		}
		// This repair is a write like any other first plan over a document
		// whose base is none or the empty-tree placeholder: doneBase
		// stamps the placeholder while no commit exists, and restamps it
		// to the parent of the commit being recorded once one does, so
		// the next close counts against a recorded real base (0487).
		_, persist := doneBase(current, opts, given, id)
		grown.Base = persist
		topic := stampMirror(current, &grown)
		if err := tasks.SaveWithBackup(files, current, grown); err != nil {
			return blocked(err.Error())
		}
		message := fmt.Sprintf("step %s already done · recorded %s", id, shortMark(mark))
		if step.Commit != "" {
			message = fmt.Sprintf("step %s updated · %s -> %s", id, shortMark(step.Commit), shortMark(mark))
		}
		message += closeGuidance(current, id, opts)
		message += " · mirror to " + topic
		return Result{
			Code:    CodeOK,
			Message: message,
			Task:    current.Rel,
			Files:   []string{current.Rel},
		}
	}

	// A commit recorded on an open step is not thrown away when the caller does
	// not pass one: plan records, it never erases.
	mark := step.Commit
	if given != "" {
		// --commit names a commit; the document records its bytes, because a rebase
		// rewrites the commit and keeps the tree.
		mark = canonicalMark(opts, given)
		if reason := duplicateStepTree(current.Doc, id, mark, given); reason != "" {
			return blocked(reason)
		}
	}
	// No commit was given: the step is remembered by the bytes it produced, when
	// those bytes are a commit. The sha of a local commit does not survive a
	// rebase; a tree does, and it is the identity a proof and a verdict already use.
	var note string
	var detail string
	if mark == "" {
		if hasDoneAfter(current.Doc, id) {
			// Marking an older step after a later one is done: HEAD is not this
			// step's commit, and guessing would attach the wrong bytes.
			note = "pass --commit: a later step is already done"
		} else {
			mark, detail = committedTree(opts)
			if mark == "" && detail != "" {
				// A step closes on the bytes it produced. Closing one over a worktree
				// that is not HEAD leaves the feature done over uncommitted work, and
				// from there the proof, the message lane and the hook refuse each
				// other: no commit declares the risk, the message lane will not run a
				// command, and the hook demands the proof the other two owe (0381).
				return blocked(fmt.Sprintf("step %s did not close: %s, so there is no tree to record; commit the code first (the staged task doc is committed after proof and review), or pass odachi plan --done %s --commit <sha>", id, detail, id))
			}
		}
	}

	// The step's commit, for the restamp decision in doneBase: the commit
	// the human named, else a sha the document already recorded on the
	// open step, else HEAD when the mark came from committedTree. A
	// recorded tree: names bytes, not a commit, so it answers "" here and
	// doneBase falls back to HEAD.
	stepCommit := ""
	switch {
	case given != "":
		stepCommit = given
	case step.Commit != "" && !strings.HasPrefix(step.Commit, "tree:"):
		stepCommit = step.Commit
	case mark != "" && step.Commit == "":
		stepCommit = headCommit(opts)
	}

	// The count below reads against the base doneBase resolves -recorded,
	// stamped placeholder, or restamped successor- and the resolved base
	// is written with the mark, so the next plan reads it from the
	// document like any other (0487).
	effective, persist := doneBase(current, opts, stepCommit, id)
	weighed := current
	weighed.Doc.Base = effective

	// The number is read before the document is written: the mark and the backup
	// are the close's own paperwork, not authored work, and counting them would
	// make the line a human reads depend on the act of printing it (0339).
	cost := measure(weighed, opts)

	grown, err := current.Doc.Record(id, mark)
	if err != nil {
		return blocked(oneLine(err.Error()) + " (en " + current.Rel + ")")
	}
	if !step.Correction && grown.AuthoredLines == 0 && cost.took() {
		hasCorrection := false
		for _, s := range grown.Steps {
			if s.Correction {
				hasCorrection = true
				break
			}
		}
		done, total := grown.Progress()
		if !hasCorrection && total > 0 && done == total {
			grown.AuthoredLines = cost.lines
		}
	}
	grown.Base = persist
	topic := stampMirror(current, &grown)
	// The warning must read the worktree before this close rewrites the task
	// document, or the tool's own paperwork would be reported as missed work.
	warning := ""
	if given != "" {
		warning = uncommittedNamedCommitNote(opts, mark, current.Rel)
	}
	if err := tasks.SaveWithBackup(files, current, grown); err != nil {
		return blocked(err.Error())
	}

	message := fmt.Sprintf("step %s done", id)
	if mark != "" {
		message += " · " + shortMark(mark)
	}
	if note != "" {
		message += " · " + note
	}
	if warning != "" {
		message += " · " + warning
	}
	message += " · " + closingSentence(cost)
	message += closeGuidance(current, id, opts)
	message += " · mirror to " + topic
	return Result{
		Code:    CodeOK,
		Message: message,
		Task:    current.Rel,
		Files:   []string{current.Rel},
	}
}

// mirrorTopic names the Engram topic this feature's doc mirrors to: the
// locator the doc records, else the topic derived from its slug (0496).
func mirrorTopic(current tasks.Document) string {
	if topic := current.Doc.MirrorTopic(); topic != "" {
		return topic
	}
	return "odd/" + current.Slug + "/tasks"
}

// stampMirror records the mirror locator on a doc this run rewrites, so a
// legacy doc gains in its header the line start writes from now on. It
// returns the topic to name in the answer.
func stampMirror(current tasks.Document, grown *taskdoc.TaskDoc) string {
	topic := mirrorTopic(current)
	if grown.Mirror == "" {
		grown.Mirror = topic
	}
	return topic
}

// closeGuidance is the one line a close adds about the proof that follows it.
// The doc it just wrote is staged, so a single run on this tree is the whole
// evidence and the command is named instead of a proof file from a tree that no
// longer stands. The staged doc still owes its record commit -the second commit
// every step close carries- so only a staging this run actually made names it:
// a close that staged nothing has no phantom commit to send the human after,
// and a close whose stage failed says to stage by hand without claiming one
// (0344, 0487).
func closeGuidance(current tasks.Document, id string, opts Options) string {
	if opts.Git == nil {
		return ""
	}
	const nextProof = `next: odachi check --run "<command>"`
	if opts.TaskExternal {
		return " · the task doc lives in Engram, outside this tree, so there is no task-doc commit · " + nextProof +
			" · then odachi review --show, odachi review --exec \"<command>\" and odachi review --ack <token> when review mode is on"
	}
	if err := opts.Git.Stage(opts.Dir, current.Rel); err != nil {
		return " · could not stage " + current.Rel + ": " + oneLine(err.Error()) +
			"; stage it by hand, then run one proof · " + nextProof
	}
	correction := " · if review finds a finding after all steps closed: odachi plan \"<fix>\" --req <req> --correction, commit the code as fix(NNNN) with its own proof and review, and keep this docs commit separate"
	if current.Doc.Light {
		correction = lightCorrectionGuidance(id)
	}
	return " · the task doc is staged, so one proof run on this tree suffices · " + nextProof +
		" · then odachi review --show, odachi review --exec \"<command>\" and odachi review --ack <token> when review mode is on" +
		" · before amending the code commit for a review finding, unstage the task doc with git restore --staged " + current.Rel + " so it never enters the amend" +
		correction +
		fmt.Sprintf(" · then commit the staged task doc as docs(%04d): record %s done", current.Number, id)
}

// closingSentence is what a close adds to the one line a person reads: the
// authored lines accumulated since the feature's base, that base, and the number
// the feature budget carries beside them. A step owes no verifier, and since
// 0374 a line count refuses nothing anywhere: the sentence is a record of how big
// the work was, and the step closes either way (0339).
//
// A count nobody could take is named as such, with why and with no number: a
// figure invented at the close would be a claim the diff never made.
func closingSentence(m measurement) string {
	if !m.took() {
		return "the count was not taken: " + m.why + "; why: there is no readable base tree to count from, and inventing a number would claim a diff nobody made, so the step closes without one"
	}
	return fmt.Sprintf("%d authored lines since base %s, beside the %d one feature authors",
		m.lines, shortBase(m.base), gate.SliceLines)
}

// shortBase names the base in the seven characters a human reads, the way the
// mark is already shortened; a base shorter than that keeps its spelling.
func shortBase(base string) string {
	if len(base) > 7 {
		return base[:7]
	}
	return base
}

// canonicalMark names the bytes of a commit the repository can read: the same
// identity the default records, so an explicit --commit survives a rebase too. A
// commit the repository cannot read keeps the spelling it came with, because that
// is all there is.
func canonicalMark(opts Options, commit string) string {
	if opts.Git == nil {
		return commit
	}
	tree, err := opts.Git.TreeOf(opts.Dir, commit)
	if err != nil || strings.TrimSpace(tree) == "" {
		return commit
	}
	return "tree:" + tree
}

// hasDoneAfter reports whether a step later than id is already done. Marking an
// older step then would read HEAD, which is a later commit, and record its bytes
// as this step's: a wrong mark is worse than none.
func hasDoneAfter(doc taskdoc.TaskDoc, id string) bool {
	seen := false
	for _, step := range doc.Steps {
		if seen && step.Done {
			return true
		}
		if strings.EqualFold(step.ID, id) {
			seen = true
		}
	}
	return false
}

// committedTree is the mark a step can honestly carry: the tree of HEAD, and only
// when the worktree is that commit. The detail it returns when they differ is the
// refusal: a step does not close over bytes the repository cannot back (0381), and
// the paths that keep the worktree dirty are named so a human knows what to clean.
func committedTree(opts Options) (string, string) {
	if opts.Git == nil {
		return "", ""
	}
	head, err := opts.Git.HeadTree(opts.Dir)
	if err != nil || strings.TrimSpace(head) == "" {
		return "", ""
	}
	worktree, err := opts.Git.WorktreeTree(opts.Dir)
	if err != nil {
		return "", ""
	}
	if worktree != head {
		detail := "the worktree is not a commit"
		if paths, err := opts.Git.Between(opts.Dir, head, worktree); err == nil && len(paths) > 0 {
			detail += " (changed since HEAD: " + pathNote(paths) + ")"
		}
		return "", detail
	}
	return "tree:" + head, ""
}

// duplicateStepTree refuses a commit whose tree another done step already
// recorded: the usual cause is a failed code commit, leaving HEAD on the
// previous step. Recording T2 over T1's bytes would close a step nobody did.
func duplicateStepTree(doc taskdoc.TaskDoc, closingID, mark, given string) string {
	if !strings.HasPrefix(mark, "tree:") {
		return ""
	}
	for _, other := range doc.Steps {
		if strings.EqualFold(other.ID, closingID) || !other.Done || other.Commit == "" {
			continue
		}
		if sameMark(other.Commit, mark) {
			return fmt.Sprintf("step %s did not close: commit %s carries the tree already recorded by %s; the step's commit may not have landed, so commit the work first or pass the commit that closed %s",
				closingID, given, other.ID, closingID)
		}
	}
	return ""
}

// uncommittedNamedCommitNote names the paths that differ between the commit a
// caller named with --commit and the worktree. An explicit commit may be chosen
// with leftovers present, but a step's uncommitted work must not disappear in
// silence. The closing task document is excluded: plan rewrites and stages it
// after the named code commit by design, so it is never missed work.
func uncommittedNamedCommitNote(opts Options, mark, closingDoc string) string {
	if opts.Git == nil {
		return ""
	}
	tree, ok := strings.CutPrefix(mark, "tree:")
	if !ok || strings.TrimSpace(tree) == "" {
		return ""
	}
	worktree, err := opts.Git.WorktreeTree(opts.Dir)
	if err != nil || strings.TrimSpace(worktree) == "" || worktree == tree {
		return ""
	}
	paths, err := opts.Git.Between(opts.Dir, tree, worktree)
	if err != nil {
		return "the commit named does not carry the worktree changes"
	}
	var missed []string
	for _, path := range paths {
		if sameTreePath(path, closingDoc) {
			continue
		}
		missed = append(missed, path)
	}
	if len(missed) == 0 {
		if len(paths) == 0 {
			return "the commit named does not carry the worktree changes"
		}
		return ""
	}
	return "the commit named does not carry the worktree changes: " + pathNote(missed)
}

// sameTreePath compares two project-relative paths in the spelling git uses.
func sameTreePath(a, b string) bool {
	canon := func(path string) string {
		path = strings.ReplaceAll(strings.TrimSpace(path), "\\", "/")
		path = strings.TrimPrefix(path, "./")
		return strings.ToLower(path)
	}
	return canon(a) == canon(b)
}

// pathNote names paths in one line, capped so a refusal stays readable: the human
// needs to recognize what is dirty, not to read a manifest.
func pathNote(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	const limit = 8
	if len(paths) > limit {
		return strings.Join(paths[:limit], ", ") + fmt.Sprintf(" and %d more", len(paths)-limit)
	}
	return strings.Join(paths, ", ")
}

// recordRepairedStep rewrites a done step's tree mark and appends the old mark
// to the history when there was one: the light and general repair lanes share
// this record update.
func recordRepairedStep(current tasks.Document, id, oldMark, mark string) (taskdoc.TaskDoc, *Result) {
	grown, err := current.Doc.Record(id, mark)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + " (en " + current.Rel + ")")
		return grown, &problem
	}
	if oldMark != "" {
		grown.History = append(grown.History, fmt.Sprintf("L%d · %s corrected from %s to %s",
			len(grown.History)+1, id, shortMark(oldMark), shortMark(mark)))
	}
	return grown, nil
}

// sameMark reports whether two recorded marks name the same tree: an existing
// short `tree:` prefix and the full tree the commit expands to are one mark,
// so repeating --commit stays a no-op.
func sameMark(recorded, canonical string) bool {
	if recorded == canonical {
		return true
	}
	short, okShort := strings.CutPrefix(recorded, "tree:")
	full, okFull := strings.CutPrefix(canonical, "tree:")
	if !okShort || !okFull || short == "" || full == "" {
		return false
	}
	return strings.HasPrefix(full, short) || strings.HasPrefix(short, full)
}

// shortMark is what the message prints: a tree or a commit in the seven characters
// a human reads, while the document keeps the whole value.
func shortMark(mark string) string {
	if tree, ok := strings.CutPrefix(mark, "tree:"); ok && len(tree) > 7 {
		return "tree:" + tree[:7]
	}
	return mark
}

// findStep returns the step with the given id, ignoring case.
func findStep(doc taskdoc.TaskDoc, id string) (taskdoc.Step, bool) {
	for _, step := range doc.Steps {
		if strings.EqualFold(step.ID, id) {
			return step, true
		}
	}
	return taskdoc.Step{}, false
}

// unknownStep explains an id the document does not have, naming the steps the
// agent can still close.
func unknownStep(current tasks.Document, id string) string {
	open := make([]string, 0, len(current.Doc.Steps))
	for _, step := range current.Doc.Steps {
		if !step.Done {
			open = append(open, step.ID)
		}
	}

	if len(open) == 0 {
		return fmt.Sprintf("unknown step: %s; this task doc has no open steps (in %s); add one with odachi plan \"<text>\"",
			id, current.Rel)
	}
	return fmt.Sprintf("unknown step: %s; the open steps are %s (in %s)", id, strings.Join(open, ", "), current.Rel)
}

// blocked is a Result with exit code 1.
func blocked(message string) Result {
	return Result{Code: CodeBlocked, Message: oneLine(message)}
}

// oneLine keeps every message to a single line, whatever came in from a flag.
func oneLine(message string) string {
	return oneline.Line(message)
}
