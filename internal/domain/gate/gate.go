// Package gate answers one question: can this work be called done? It is pure
// and ordered, so the first unanswered thing is always the one the human sees.
package gate

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/layout"
)

// Code is the exit code of `odachi check`.
type Code int

const (
	// Ready means proof exists for the exact tree.
	Ready Code = 0
	// NeedsWork means the agent can act without asking the human anything.
	NeedsWork Code = 1
	// NeedsDecision means only the human can unblock this.
	NeedsDecision Code = 2
)

// Reasons are stable identifiers; the Message is what a human reads.
const (
	ReasonReady           = "ready"
	ReasonNoBrief         = "no_brief"
	ReasonBriefIncomplete = "brief_incomplete"
	ReasonOutOfScope      = "out_of_scope"
	ReasonFenceLoosened   = "fence_loosened"
	// ReasonFlakyDeclaration is a quarantine list the gate cannot trust: an
	// entry with no test name or no reason, or one test declared twice. The list
	// is the human's, its grammar is the tool's, and a typo would quarantine
	// nothing while looking like a declaration (0517).
	ReasonFlakyDeclaration = "flaky_declaration_invalid"
	ReasonOpenQuestion     = "open_question"
	// ReasonUnplanned is a requirement the feature declares and no step names: the
	// plan and the vision disagree, and only the agent can close the gap.
	ReasonUnplanned    = "requirement_unplanned"
	ReasonProofMissing = "proof_missing"
	ReasonProofStale   = "proof_stale"
	ReasonProofFailed  = "proof_failed"
	// ReasonFlakyRan is a quarantined test the proof shows running. Quarantine
	// is the promise that it is skipped; a PASS or FAIL line is that promise
	// broken, and a green suite would otherwise hide it (0517).
	ReasonFlakyRan = "flaky_test_ran"
	// ReasonFlakyUnproven is a quarantined test the proof shows no verdict for:
	// neither SKIP nor PASS/FAIL. Without -v go test prints no per-test line at
	// all, so the skip the quarantine promises is invisible, and a promise
	// nobody can see kept is not evidence it was (0517).
	ReasonFlakyUnproven = "flaky_test_unproven"
	// ReasonQuoteMismatch is a requirement whose words are not the brief's: the tool
	// wrote the sentence twice and only the human edits either, so a drift is an
	// agent rewriting what it was asked for (0314).
	ReasonQuoteMismatch = "requirement_not_the_human_words"
	// ReasonRiskDeclaration is a strict close whose commits do not declare a
	// readable, known risk, or whose none declaration carries no written reason.
	ReasonRiskDeclaration = "risk_declaration_invalid"
	// ReasonUndoMissed is a suite that stayed green with the change undone: the
	// tests do not notice the code being reverted, so a green proof certifies
	// nothing about this behavior (0052).
	ReasonUndoMissed = "undo_missed"
	// ReasonUndoMissing is a close whose row was never taken for this tree. The
	// close owes it the way it owes the proof, and a stored proof without it is
	// the skip that would make the row a coincidence of one invocation.
	ReasonUndoMissing = "undo_missing"
	// ReasonMutationFailed is a guard proven by breaking it: the run took a string
	// out of the source of truth and the suite either stayed green or failed for a
	// cause that did not name what the run expected. A guard that does not fire is
	// a comment with a test's name on it (0297).
	ReasonMutationFailed = "mutation_failed"
	// ReasonExamUnpaid is a close that changes a skill whose exam exists and has
	// no record for the identity the tree gives it: the measurement is the price
	// of editing shipped text, and the record is the only proof it was paid (0410).
	ReasonExamUnpaid = "exam_unpaid"
	// ReasonVerifyMissing is a close whose commits declared a risk and whose tree
	// carries no verification an independent verifier signed: who writes does not
	// verify itself, and the record is what makes it checkable (0315).
	ReasonVerifyMissing = "verification_missing"
	// ReasonVerifyRefuted is the record that exists and says the requirement does
	// not hold. It is not the same sentence as a missing record, and calling it one
	// would send the human to produce what is already there (0315).
	ReasonVerifyRefuted = "verification_refuted"
)

// Commands that resolve a block. Every blocked result names one.
const (
	nextStart = "odachi start"
	// nextAsk carries the shape of the answer. A bare `odachi ask` prints usage:
	// naming it would be a dead end for a human too, and the bench measures exactly
	// that.
	nextAsk        = "odachi ask \"<your decision>\""
	nextCheckProof = `odachi check --run "<command>"`
	nextVerify     = "odachi verify --exec \"<command>\""
)

// SliceLines is the number one feature authors, measured by the method. It is context, not a
// gate: volume stopped deciding a close when the verifier's own limits -its
// deadline and its silence clock- began measuring what a verifier can finish, and
// the review's prompt limit measures what a reviewer can read whole. A number of
// lines says how big the work was, never whether it may land (0374).
const SliceLines = 400

// Reasons is every reason the gate can answer with, in the order the constants
// declare them. It exists so the rulebook can point at one: a rule enforced by
// "the gate refuses" names the refusal, and a name that is not in this list is a
// promise the tool does not keep (0314).
func Reasons() []string {
	return []string{
		ReasonReady,
		ReasonNoBrief,
		ReasonBriefIncomplete,
		ReasonOutOfScope,
		ReasonFenceLoosened,
		ReasonFlakyDeclaration,
		ReasonOpenQuestion,
		ReasonUnplanned,
		ReasonQuoteMismatch,
		ReasonRiskDeclaration,
		ReasonExamUnpaid,
		ReasonProofMissing,
		ReasonProofStale,
		ReasonProofFailed,
		ReasonFlakyRan,
		ReasonFlakyUnproven,
		ReasonUndoMissed,
		ReasonUndoMissing,
		ReasonMutationFailed,
		ReasonVerifyMissing,
		ReasonVerifyRefuted,
	}
}

// IsReason reports whether the name is one the gate answers with.
func IsReason(name string) bool {
	return slices.Contains(Reasons(), name)
}

// State is everything Evaluate needs, gathered by the caller. The gate itself
// reads no files and runs no commands.
type State struct {
	HasBrief     bool
	BriefMissing []string
	// BriefRetireProblems names the retirement declarations the brief could not
	// resolve: no bullet, more than one, or one already retired. It is the same
	// gate as a missing section -the same command fixes both- and a different
	// sentence: "missing" would be a lie about a brief that is written and wrong.
	BriefRetireProblems []string

	TreeHash      string
	ProofTreeHash string
	ProofOutput   string

	// ProofFailed says the command that produced the proof exited non-zero. The
	// gate cannot see an exit code, so the caller that ran the command reports
	// it, together with the last line it printed and the command itself: the
	// continuation has to name the exact command, not a generic one.
	ProofFailed   bool
	ProofLastLine string
	ProofCommand  string

	// ProofTimedOut is the other way a proof command fails: it never finished.
	// The sentence says how long the tool waited, which is what the human has to
	// raise or what they have to fix.
	ProofTimedOut       bool
	ProofTimeoutSeconds int
	// ProofPackageTimedOut says the command exited non-zero because go test's
	// own per-package timeout fired, which is a different flag to raise than the
	// proof budget.
	ProofPackageTimedOut bool

	// UndoMissed says the suite stayed green with the change undone.
	// UndoCommand is what ran, so the continuation names it exactly instead of a
	// generic command.
	//
	// An undo that could not be judged -the reverted copy did not build- is not
	// here on purpose: it is neither a pass nor a miss, and blocking on it would
	// stop every change that adds a symbol its tests call. The caller reports it
	// as a note, by name, and the row's silence is what it must never be.
	UndoMissed  bool
	UndoCommand string
	// MutationFailed says the guard did not fire: the suite stayed green with the
	// string taken out, or it failed for a cause that did not name what the run
	// expected. MutationNote carries which of the two, and the three fields after it
	// let the continuation reproduce the exact question (0297).
	MutationFailed   bool
	MutationNote     string
	MutationCommand  string
	MutationFile     string
	MutationRemoved  string
	MutationExpected string
	// UndoMissing says the close has no row for this tree. The close owes it the
	// way it owes the proof, and a stored proof without it is the skip that turns
	// the row into a coincidence of one invocation (0052).
	UndoMissing bool
	// UndoNoCommit says the row could not be taken because the repository has no
	// first commit: the row reads the change from HEAD, and an unborn HEAD has
	// nothing to read. The row is still missing; the cause only changes what the
	// block says and which command it names, because rerunning the check would
	// read the same missing commit (0453).
	UndoNoCommit bool

	OpenQuestions int
	// Unplanned names the requirements the feature declares and no step names. It
	// is gathered when the feature closes: at the close, a requirement nobody
	// planned is a requirement nobody built, and the plan is the artifact that
	// says so. Mid-feature the list is empty on purpose -a requirement added by a
	// change waits for its step, and the steps are planned before the work.
	Unplanned []string
	// QuoteMismatch names the requirements whose words are not the brief's, each
	// with both sentences. It is gathered at the close: mid-feature the requirement
	// may still be waiting for a `ask --change`, and the quote is the human's
	// decision, not a shape of the plan.
	QuoteMismatch []string
	// RiskProblem names every invalid risk declaration a strict, non-passive close
	// found. The commit has to answer before a verifier or review can be spent.
	RiskProblem []string
	// ExamUnpaid names the changed skills whose exam exists and whose identity has
	// no record: shipped text that changes without a measurement is a number
	// nobody paid for, and the close cannot ship it (0410). A skill with no exam is
	// the caller's note, never this list: the close cannot ask for a measurement
	// that does not exist.
	ExamUnpaid []string
	// VerificationMissing names the risks whose commits asked for a verifier and
	// whose record this tree does not have, or the file it cannot read. It is
	// gathered at the close, like the quote: mid-feature the record would name a
	// tree that still moves (0315).
	VerificationMissing []string
	// VerificationRecordFound says the store holds a file under this tree's name.
	// It is what tells the slice apart from the missing row: bytes that decode to a
	// record for another tree, or to nothing at all, and a store the runner could not
	// probe, all count, because the record for the tree that stands is what resolves
	// them and `odachi start` cannot write one. A close with no record at all owns
	// the number and the door that starts the rest as a feature of its own (0331).
	VerificationRecordFound bool
	// VerificationRefuted holds the notes of a record that answered refuted: the
	// verifier ran, it read these bytes, and the requirement does not hold.
	VerificationRefuted []string
	Violations          []string
	// ProofDeferred says the feature is still open, so the proof is not owed yet:
	// it is owed by the tree that closes the feature, which is the one a pull
	// request and CI judge. Absence and staleness stop blocking; a proof this run
	// took and watched fail still blocks, because a failure somebody just saw is
	// not a formality of the closing.
	ProofDeferred bool
	// ProofPaperwork says the proof is stale only because documents moved since it,
	// and the feature had already closed: a release note cannot fail a suite, and
	// the tree that judges the change -the pull request, with the suite run from
	// the base ref- is where it is proved again. Staleness stops blocking; a
	// missing proof does not become paperwork, and neither does the tree that
	// closes the feature.
	ProofPaperwork bool
	// FenceLoosened names the rules, paths or dependencies the base fence had
	// and the candidate no longer has. Only the caller with --fence-from can
	// answer it: without a base ref, the worktree fence is the policy.
	FenceLoosened []string
	// FlakyProblems names every entry odd/flaky.toml declares wrong: a missing
	// test name or reason, or the same test twice. The caller decodes the file;
	// the gate decides what a broken declaration means (0517).
	FlakyProblems []string
	// FlakyRan names the quarantined tests the proof output shows running: a
	// PASS or FAIL line, never a SKIP. The caller reads the proof; the gate
	// decides what a quarantine that did not hold means (0517).
	FlakyRan []string
	// FlakyUnproven names the quarantined tests the proof carries no verdict for,
	// neither SKIP nor PASS/FAIL. The caller reads the proof; the gate decides
	// what a quarantine nobody can see kept means (0517).
	FlakyUnproven []string
}

// TransitionKind says who can resolve a block. The kind is the gate's own answer
// about the next actor, so a caller never has to infer it from the reason (0348).
type TransitionKind string

const (
	// TransitionExecute is work the agent can do without asking anyone.
	TransitionExecute TransitionKind = "execute"
	// TransitionCollect is an answer only the human can give.
	TransitionCollect TransitionKind = "collect"
	// TransitionStop means there is nothing to do: the gate is ready.
	TransitionStop TransitionKind = "stop"
)

// Transition is the typed continuation of a verdict: the kind says who acts and
// the command is what they run. It travels beside Next, which stays a plain
// string for output compatibility (0348).
type Transition struct {
	Kind    TransitionKind
	Command string
}

// Result is the verdict plus what to do next.
type Result struct {
	Code    Code
	Reason  string
	Message string
	Next    string
	// Transition is the typed form of Next. Every refusal carries one, so a
	// caller can branch on the kind instead of parsing the printed command.
	Transition Transition
}

// withTransition derives the typed transition from a verdict the gate already
// reached. The kind follows the code, which is the gate's own answer about who
// acts; the command is the continuation Next already holds, so the printable
// line and the typed field cannot disagree (0348).
func withTransition(r Result) Result {
	switch r.Code {
	case NeedsDecision:
		r.Transition.Kind = TransitionCollect
	case NeedsWork:
		r.Transition.Kind = TransitionExecute
	default:
		r.Transition.Kind = TransitionStop
	}
	r.Transition.Command = r.Next
	return r
}

// Evaluate applies the documented order: no brief -> brief incomplete -> out of
// scope -> fence loosened -> open question -> proof missing -> proof stale ->
// proof failed -> undo missed -> ready. The order decides the Code too: a block
// only the human can clear is NeedsDecision, a block the agent can clear is
// NeedsWork.
func Evaluate(s State) Result {
	return withTransition(evaluate(s))
}

// evaluate is the verdict before its typed transition is attached.
func evaluate(s State) Result {
	switch {
	case !s.HasBrief:
		return Result{Code: NeedsDecision, Reason: ReasonNoBrief, Message: "there is no brief: we do not know yet what must exist", Next: nextStart}
	case len(s.BriefMissing) > 0 || len(s.BriefRetireProblems) > 0:
		return Result{Code: NeedsDecision, Reason: ReasonBriefIncomplete, Message: briefProblem(s.BriefMissing, s.BriefRetireProblems), Next: nextStart}
	case len(s.Violations) > 0:
		return Result{Code: NeedsDecision, Reason: ReasonOutOfScope, Message: "out of scope: " + strings.Join(s.Violations, "; "), Next: nextAsk}
	case len(s.FenceLoosened) > 0:
		return Result{Code: NeedsDecision, Reason: ReasonFenceLoosened,
			Message: "the fence was loosened without new non-goals in the brief: " + strings.Join(s.FenceLoosened, "; ") +
				"; the fence may only change with the brief's non-goals. Restore it, or write the non-goals first",
			Next: nextAsk}
	// A quarantine file the gate cannot trust is agent work, like a fence that
	// does not decode: the list is the human's, its grammar is the tool's, and
	// the fix is a line in the file (0517).
	case len(s.FlakyProblems) > 0:
		return Result{Code: NeedsWork, Reason: ReasonFlakyDeclaration,
			Message: "the quarantine list is not valid: " + strings.Join(s.FlakyProblems, "; ") +
				"; fix " + layout.Flaky + ": one [[flaky]] per test, with test and because",
			Next: nextCheckProof}
	case s.OpenQuestions > 0:
		return Result{Code: NeedsDecision, Reason: ReasonOpenQuestion, Message: openQuestions(s.OpenQuestions), Next: nextAsk}
	// The plan and the vision disagree: the feature declares a requirement and no
	// step names it, so a close would ship a promise nobody worked on. It is
	// NeedsWork and not a decision: the agent plans the step the human already
	// asked for.
	case len(s.Unplanned) > 0:
		verb := "names it"
		if len(s.Unplanned) > 1 {
			verb = "names them"
		}
		return Result{Code: NeedsWork, Reason: ReasonUnplanned,
			Message: "the feature declares " + strings.Join(s.Unplanned, ", ") + " and no step " + verb +
				": a requirement nobody planned is a requirement nobody built",
			Next: nextPlan(s.Unplanned[0])}
	// The plan is written in the agent's words: the tool wrote the sentence twice,
	// only the human edits either, and a drift means the requirement was rewritten
	// instead of quoted. It is NeedsWork because the fix is a copy, and the
	// continuation names the other door: a human who changed their mind records it
	// with `ask --change`, and the quote stops being the original's (0314).
	case len(s.QuoteMismatch) > 0:
		return Result{Code: NeedsWork, Reason: ReasonQuoteMismatch,
			Message: "the plan does not quote the human: " + strings.Join(s.QuoteMismatch, "; ") +
				"; copy the brief's words into the requirement, or record the change with odachi ask --change",
			Next: `odachi ask --change "<the human's words>" --req R1`}
	// A declaration that cannot name a known risk asks the next gates to judge a
	// question nobody answered. It is cheap agent work and comes before spending
	// an independent verifier or looking for the feature's verdict.
	case len(s.RiskProblem) > 0:
		return Result{Code: NeedsWork, Reason: ReasonRiskDeclaration,
			Message: "the commits do not declare a valid risk: " + strings.Join(s.RiskProblem, "; ") +
				"; amend the commit with a valid Risk: line (Risk: none - <reason> is the none form)",
			Next: "git commit --amend"}
	// A skill whose exam exists and whose text changed owes the record for the
	// identity this tree gives it: the measurement is the price of editing shipped
	// text, and paying it is agent work, not a decision (0410). It comes before a
	// verifier is spent, because a verifier reading a skill nobody measured would
	// second a number that does not exist.
	case len(s.ExamUnpaid) > 0:
		return Result{Code: NeedsWork, Reason: ReasonExamUnpaid,
			Message: "the close changes " + strings.Join(s.ExamUnpaid, ", ") +
				" and the exam has no record for the identity this tree gives it; the exam runs both arms (with, without) x 3 draws = 6 paid runs by default, or pass --runs 1 for 2 (one per arm); for a documentation-only change record the waiver with odachi plan --waive-exam --because \"<why>\"",
			Next: examNext(s.ExamUnpaid[0])}
	// A close that owes a verifier measures its candidate first: a verifier spent
	// on a tree nobody can finish is a verdict that cannot land, and the rest of
	// the work is a feature of its own, not the tail of this one (0331). The
	// question only exists while the store holds no record for this tree at all:
	// once the verifier signed this tree there is nothing left to spend, and a
	// record that exists and answers nothing here -it speaks for another tree, or
	// nobody can read it- earns the row that names it, because the record for the
	// tree that stands is what resolves it and `odachi start` cannot write one. It
	// A close that declared a risk owes the record an independent verifier leaves,
	// and the rule is the one the catalog already states: who writes does not verify
	// itself. It is NeedsWork because the agent can run the verifier; the record,
	// not a sentence in a task document, is what the gate reads (0315). The size of
	// the candidate is not part of this row: the verifier's own deadline and its
	// silence clock are what measure a tree nobody can finish, and a line count
	// never refused a close (0374).
	case len(s.VerificationMissing) > 0:
		message := "the commits declared a risk and this tree has no verification it can read: " + strings.Join(s.VerificationMissing, "; ")
		return Result{Code: NeedsWork, Reason: ReasonVerifyMissing, Message: message, Next: nextVerify}
	// The record exists and says the requirement does not hold. The tree does not
	// close on the words of the person who wrote it, and the notes say what showed
	// it (0315).
	case len(s.VerificationRefuted) > 0:
		return Result{Code: NeedsWork, Reason: ReasonVerifyRefuted,
			Message: "the verifier refuted this tree: " + strings.Join(s.VerificationRefuted, "; "),
			Next:    nextVerify}
	// A proof exists as soon as it names the tree it came from. An empty body is
	// still a proof: `go vet`, `tsc --noEmit` and `gofmt -l` all succeed while
	// printing nothing, and telling a human "the proof is missing" right after
	// they ran one is a dead end that names a command which cannot resolve it.
	case !s.ProofDeferred && s.ProofTreeHash == "":
		return Result{Code: NeedsWork, Reason: ReasonProofMissing, Message: "the proof for this change is missing", Next: nextCheckProof}
	case !s.ProofDeferred && !s.ProofPaperwork && s.ProofTreeHash != s.TreeHash:
		return Result{Code: NeedsWork, Reason: ReasonProofStale, Message: "the proof is from another state of the code", Next: nextCheckProof}
	case s.ProofTimedOut:
		return Result{Code: NeedsWork, Reason: ReasonProofFailed, Message: "the proof did not finish in " + strconv.Itoa(s.ProofTimeoutSeconds) + "s", Next: nextRunWithTimeout(s.ProofCommand, s.ProofTimeoutSeconds)}
	case s.ProofPackageTimedOut:
		return Result{Code: NeedsWork, Reason: ReasonProofFailed,
			Message: "the proof package timed out inside go test (Go's default per-package timeout is 10m): rerun the proof with -timeout 30m",
			Next:    nextRunWithGoTimeout(s.ProofCommand)}
	case s.ProofFailed:
		return Result{Code: NeedsWork, Reason: ReasonProofFailed, Message: "the proof failed: " + proofLastLine(s.ProofLastLine), Next: nextRun(s.ProofCommand)}
	// The quarantine is a promise that the test is skipped, and the proof is the
	// evidence of what the suite did: a PASS or FAIL line for a quarantined test
	// is the promise broken, and a green suite would otherwise hide it (0517).
	case len(s.FlakyRan) > 0:
		return Result{Code: NeedsWork, Reason: ReasonFlakyRan,
			Message: "quarantined tests ran: " + strings.Join(s.FlakyRan, ", ") +
				"; skip each by name, or remove it from " + layout.Flaky,
			Next: nextCheckProof}
	// A quarantined test with no verdict line is the quarantine nobody can see
	// kept: without -v go test prints no per-test line, so the proof cannot tell
	// a skip from a run that never happened (0517).
	case len(s.FlakyUnproven) > 0:
		return Result{Code: NeedsWork, Reason: ReasonFlakyUnproven,
			Message: "quarantined tests have no verdict in the proof: " + strings.Join(s.FlakyUnproven, ", ") +
				"; run the suite with -v so the skip is visible, or remove it from " + layout.Flaky,
			Next: nextCheckProof}
	// The row reads the change from the first commit, and there is none to
	// read: a next that reruns the check would fail exactly the same way, so
	// the block names the commit and the command that creates it (0453).
	case s.UndoMissing && s.UndoNoCommit:
		return Result{Code: NeedsWork, Reason: ReasonUndoMissing,
			Message: "the row that reverts the change reads the first commit, and this repository has none: commit this tree and take the row again",
			Next:    `git add -A && git commit -m "<message>"`}
	// An undo that could not be judged is not a miss and not a pass: it is the
	// caller's note, and it never blocks. Blocking on it would stop every change
	// that adds a symbol its tests call, which is most of them (0052).
	case s.UndoMissing:
		return Result{Code: NeedsWork, Reason: ReasonUndoMissing,
			Message: "the row that reverts the change was not taken for this tree, and the close owes it",
			Next:    nextRun(s.ProofCommand)}
	case s.UndoMissed:
		return Result{Code: NeedsWork, Reason: ReasonUndoMissed,
			Message: "the tests do not notice the change being undone: the suite stayed green without it",
			Next:    nextRun(s.UndoCommand)}
	case s.MutationFailed:
		return Result{Code: NeedsWork, Reason: ReasonMutationFailed,
			Message: "the mutation row failed: " + s.MutationNote,
			Next: fmt.Sprintf("odachi check --run %q --mutate %q --remove %q --expect %q",
				s.MutationCommand, s.MutationFile, s.MutationRemoved, s.MutationExpected)}
	default:
		if s.ProofDeferred && s.ProofTreeHash != s.TreeHash {
			return Result{Code: Ready, Reason: ReasonReady, Message: "ready for a step: the proof is owed when this feature closes, and the tree that closes it is the one CI judges"}
		}
		if s.ProofPaperwork && s.ProofTreeHash != s.TreeHash {
			return Result{Code: Ready, Reason: ReasonReady, Message: "ready: the proof belongs to the code it ran on, and only documents moved since"}
		}
		return Result{Code: Ready, Reason: ReasonReady, Message: "ready: there is proof for this tree"}
	}
}

// nextPlan names the command that plans the requirement nobody planned: the
// shape plan already documents, with the id the message named. A bare
// `odachi plan` would print usage, which the bench calls a dead end.
func nextPlan(requirement string) string {
	return `odachi plan "<text>" --req ` + requirement
}

// examNext is the command that pays one skill's exam. The model is not filled
// in: the record names who answered, and choosing the model is the human's
// budget, not the gate's (0404, 0410).
func examNext(skill string) string {
	return `odachi skills eval ` + skill + ` --exec "<command>" --model <id>`
}

// proofLastLine says what the failing command last printed. A command that
// failed in silence is still a failure, and the message never ends in a colon
// with nothing after it.
func proofLastLine(line string) string {
	line = strings.Join(strings.Fields(line), " ")
	if line == "" {
		return "no output"
	}
	return line
}

// nextRun names the command that produced the failing proof, quoted so a
// human can paste it back exactly. Without a known command the continuation
// keeps the placeholder the other blocked results use.
func nextRun(command string) string {
	command = strings.TrimSpace(command)
	if command == "" {
		return `odachi check --run "<command>"`
	}
	return `odachi check --run "` + strings.ReplaceAll(command, `"`, `\"`) + `"`
}

// nextRunWithTimeout is nextRun for the one case where repeating the command
// would repeat the failure: the command did not finish in time. The suggestion
// doubles the wait, so a human who pastes it gets a real chance to finish
// instead of the same timeout again.
func nextRunWithTimeout(command string, seconds int) string {
	next := nextRun(command)
	if seconds <= 0 {
		return next + " --timeout 300"
	}
	return next + " --timeout " + strconv.Itoa(seconds*2)
}

// nextRunWithGoTimeout names the same proof command with an explicit Go test
// budget when the command does not already carry one.
func nextRunWithGoTimeout(command string) string {
	command = strings.TrimSpace(command)
	if command == "" {
		return `odachi check --run "go test ./... -timeout 30m"`
	}
	if strings.Contains(command, "-timeout") {
		return nextRun(command)
	}
	return `odachi check --run "` + strings.ReplaceAll(command+" -timeout 30m", `"`, `\"`) + `"`
}

// briefProblem words the two ways a brief is not usable: a required part that
// is empty, and a retirement that does not resolve. They share one reason
// because `odachi start` resolves both, and keep two sentences because
// "missing" is not true of a section that is written and names nothing.
func briefProblem(missing, retire []string) string {
	var parts []string
	if len(missing) > 0 {
		parts = append(parts, "the brief is incomplete: missing "+strings.Join(missing, ", "))
	}
	if len(retire) > 0 {
		parts = append(parts, "the brief retires what it cannot resolve: "+strings.Join(retire, "; "))
	}
	return strings.Join(parts, "; ")
}

// openQuestions keeps the sentence readable for one and for many.
func openQuestions(n int) string {
	if n == 1 {
		return "1 unanswered question"
	}
	return fmt.Sprintf("%d unanswered questions", n)
}
