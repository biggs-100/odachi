// Package check implements `odachi check`: the four gates — brief, fence, open
// questions and proof — in the order `gate.Evaluate` documents, so the first
// unanswered thing is always the one the human sees.
//
// It is pure orchestration over three ports: Files (the disk), Git (the tree and
// what changed) and Shell (the proof command). It reads nothing else and writes
// nothing except the proof that `--run` creates and the store's record of
// the warnings it printed (0489). The domain packages own the
// rules: this package only gathers the facts the gate needs.
package check

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"io"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/app/check/changecontext"
	"github.com/biggs-100/odachi/internal/app/clean"
	"github.com/biggs-100/odachi/internal/app/lock"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/brief"
	"github.com/biggs-100/odachi/internal/domain/change"
	"github.com/biggs-100/odachi/internal/domain/fence"
	"github.com/biggs-100/odachi/internal/domain/flaky"
	"github.com/biggs-100/odachi/internal/domain/gate"
	"github.com/biggs-100/odachi/internal/domain/layout"
	"github.com/biggs-100/odachi/internal/domain/mutated"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/proof"
	"github.com/biggs-100/odachi/internal/domain/quote"
	reviewdomain "github.com/biggs-100/odachi/internal/domain/review"
	domaineval "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
	"github.com/biggs-100/odachi/internal/domain/undone"
	verifydomain "github.com/biggs-100/odachi/internal/domain/verify"
)

// DefaultTimeout is how long the proof command may take when the caller
// handed no budget at all, in seconds. The shipped number lives once, in the
// domain's DefaultProofTimeout (1800 since 0498: a full suite repeatedly
// outlived the old 900 on a loaded machine, and every close needed
// --timeout 1800 by hand); this alias is only the app-level fallback for a
// direct caller that set no TimeoutSeconds. The CLI resolves
// proof_timeout_s — flag over global over project over that same default —
// and hands the runner the resolved number. --timeout still tightens it for
// one run (0209, 0217).
const DefaultTimeout = reviewdomain.DefaultProofTimeout

// EmptyTree is git's well-known hash of the empty tree. Comparing against it is
// what "no commits: everything uncommitted" means: every file is new because
// nothing was ever committed, and the fence still runs instead of failing.
const EmptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// head is the default base: what the worktree is compared against.
const head = "HEAD"

// The paths this command reads, and the directory it may write into. Every
// project path comes from layout, so its spelling lives in one place.
const (
	briefFile = layout.Brief
	fenceFile = layout.Fence
	flakyFile = layout.Flaky
	proofDir  = layout.Proof
)

// The proof of a project with no feature yet: a project can be verified before
// it has one, so the evidence needs a name even then.
const (
	noFeatureNumber = 0
	noFeatureSlug   = "check"
)

// The reasons the review gate can add. They are not domain gate reasons: the
// explicit flag or the project's review mode decides whether they refuse the run.
const (
	// ReasonReviewMissing means this tree has no verdict yet.
	ReasonReviewMissing = "review_missing"
	// ReasonReviewChanges means the verdict for this tree requests changes, and
	// the run names the first finding that blocks and nobody refuted.
	ReasonReviewChanges = "review_changes_requested"
	// ReasonReviewPendingAck means the verdict is approved but waits for the
	// acknowledgement that makes it final: the token is in the file and the
	// exact command is the only thing that seals it.
	ReasonReviewPendingAck = "review_pending_ack"
	// ReasonReviewLensMissing means the verdict exists but does not cover a lens
	// the evidence requires.
	ReasonReviewLensMissing = "review_lens_missing"
	// ReasonReviewRefutedUnreadable means the refutation beside the verdict cannot
	// be read, so nothing it might say can be taken into account.
	ReasonReviewRefutedUnreadable = "review_refutation_unreadable"
	// ReasonReviewCoverage means the verdict exists but its rows do not answer
	// about the bytes git measures now: stale receipts, missing rows, or the
	// old format that carries no receipts at all.
	ReasonReviewCoverage = "review_coverage"
	// ReasonReviewUnattributed means the proof names a model and the verdict
	// names none, so the identity gate has nothing to compare: a silence would
	// otherwise be the cheapest way past it.
	ReasonReviewUnattributed = "review_unattributed"
)

// nextReviewCmd is the resolved continuation for a missing or unusable
// verdict: the saving form, never the bare verb, which only prints a prompt
// and stores nothing. extra is the one flag the refusal already owes —the
// feature's --base, a correction's --since, a missing --lens— and the
// session model rides along when this run knows one, so the copied command
// pays with the reviewer already named instead of asking again.
func (r *runner) nextReviewCmd(extra string) string {
	next := "odachi review"
	if extra != "" {
		next += " " + extra
	}
	if model := strings.TrimSpace(r.opts.Model); model != "" {
		next += " --model " + model
	}
	return next + ` --exec "<your reviewer command>"`
}

// baseFlag is the --base extra a closing run's continuation owes: the
// verdict it pays must judge the feature's diff, so a command sealed at
// HEAD would be refused at the close as another diff. Empty when this run
// judges no feature diff.
func baseFlag(base string) string {
	if base == "" {
		return ""
	}
	return "--base " + base
}

// Growth is the store's accounting, answered by the verb that owns the policy.
// check never deletes: the switch is the human's, and a close only names what it
// would free.
type Growth interface {
	Measure(store string) (clean.Growth, error)
}

// Options is one `odachi check` invocation.
type Options struct {
	Dir string

	// Store is the absolute root of the clone's state, resolved by the caller
	// from the repository's git common directory. The review gate reads the
	// verdict for this tree from there; an empty value means no store was found
	// and no verdict can exist, which is the same answer as "not reviewed yet".
	Store string

	// Feature is the number of the task document this run judges. Zero means the
	// highest, which is the feature the human is working on now.
	Feature int

	// Run is the command to run. Its exit code is never the exit code of
	// `check`: the gate decides, and a failing command is a failed proof.
	Run string
	// Proof is a proof file an agent or CI already wrote.
	Proof string
	// Base is what the fence is compared against. "HEAD" by default; an empty
	// value means "compare against nothing", which is the empty tree.
	Base string
	// TimeoutSeconds bounds Run. Zero or less means DefaultTimeout.
	TimeoutSeconds int
	// Mutate names a file whose string is taken out in a copy, MutateRemove is the
	// string, and MutateExpect is the text the failure has to name: the row that
	// proves a guard by breaking it (0297). Empty Mutate means the row does not run.
	Mutate       string
	MutateRemove string
	MutateExpect string
	// Quiet changes nothing about this run's result: the printer decides whether a
	// ready run says anything; only the seen-warnings record reads it (0489).
	Quiet bool
	// JSON is the printer's machine-output branch, threaded the same way Quiet
	// arrives: it changes nothing about the result, and only the seen-warnings
	// record reads it, because that branch prints the lines quiet would drop.
	JSON bool
	// Out is where the proof command's output is mirrored while it runs, so a
	// human watching a lock sees the work instead of silence. Nil is quiet: the
	// proof still carries the bytes when the run ends.
	Out io.Writer
	// Progress receives a start line and a heartbeat while --run is working, so
	// a silent suite does not look hung. Nil is quiet; the CLI wires the stderr
	// target. Heartbeat is how long between beats; zero means 15s.
	Progress  io.Writer
	Heartbeat time.Duration
	// Model is the model of the session that runs --run, as the host reports it.
	// It travels into the proof so a verdict by the same model is named as a second
	// reading, not a second opinion, without stopping the close. Empty means there
	// is no agent to name.
	Model string
	// RequireReview makes every review and required-verification refusal block
	// for this run. On its own it asks for a verdict for this exact tree.
	RequireReview bool
	// ReviewMode is the resolved switch: whether review is required for this
	// run, decided by the caller across the layers (clone, global, project,
	// default). It asks once per feature: the tree that closes the feature
	// owes the one verdict that judged its diff, and the trees inside an
	// open feature owe only their proof. A named risk also owes an
	// independent verification at the close.
	ReviewMode bool
	// ReviewModeSource is the layer that decided ReviewMode, as resolved by
	// the caller, so the gate's lines name the decider instead of crediting
	// the project file (0495). Empty means the caller resolved nothing the
	// gate can name, and the source is read from the project file as before.
	ReviewModeSource reviewdomain.Source
	// NoReview turns the project's review mode off for one run. An explicit
	// RequireReview still applies.
	NoReview bool
	// FenceFrom is a git ref to read the fence from instead of the worktree. CI
	// uses it to obey the policy of the base branch, which the candidate cannot
	// loosen. Empty means the worktree's own fence.
	FenceFrom string
	// ChangeBase is the ref the trailer lane reads its commits from: the remote's
	// default branch, the same ref --ci uses. Empty means the lane is closed, and
	// the run keeps the answer it always gave.
	ChangeBase string
	// Message is the path git handed a commit-msg hook. Non-empty opens the lane
	// before the commit exists: the line and its risk are read from the message,
	// the fence and review are measured against what is staged, and the proof is
	// deferred to the tree the commit will carry. Empty keeps the answer a plain
	// run always gave.
	Message string

	// Growth measures the clone's store as a close names it. It is a port so the
	// verb that owns the policy answers, and nil means the caller wired none: the
	// close then says nothing about the store.
	Growth Growth
	// Lock keeps two `check --run` invocations from writing the same proof at
	// once. It is optional so direct callers without a store keep working; the
	// CLI wires the clone's store lock.
	Lock lock.Lock
}

// Files is the disk port: enough to read the project and write what a run mints.
type Files interface {
	Exists(path string) (bool, error)
	Read(path string) ([]byte, error)
	List(dir string) ([]string, error)
	Write(path string, data []byte) error
	// ModTime is when the store wrote a file. The newest verdict is the one
	// written last, not the one whose answer declares the latest clock: the
	// reviewer's `at` is its opinion, and `clean` orders the store by this fact.
	ModTime(path string) (time.Time, error)
	// Remove deletes one file. A missing file may be an error; the caller that
	// only needs the state ignores it.
	Remove(path string) error
}

// Git is the repository port: which tree is here, what changed since a base,
// which dependencies appeared, and whether the repository already ignores a path.
type Git interface {
	TreeHash(root string) (string, error)
	// Candidate is the one read of the worktree: its content tree, the paths
	// that differ from base, and the diff, from one throwaway index. The fence
	// reads the paths, the lens class reads the diff, and the proof is named
	// after the tree; all three describe the same bytes.
	Candidate(root, base string) (tree string, paths []string, diff string, err error)
	// StagedCandidate is Candidate for the real index: the tree a commit will
	// carry, independent of unstaged worktree changes.
	StagedCandidate(root, base string) (tree string, paths []string, diff string, err error)
	// StagedFile reads one project file from the tree the index will commit.
	StagedFile(root, path string) ([]byte, bool, error)
	// StagedFiles reads several of those files in one question: the message lane
	// reads every artifact of the project, and one batch is one git process
	// instead of one per file (0377).
	StagedFiles(root string, paths []string) (map[string][]byte, error)
	// StagedList names the immediate entries of a staged project directory.
	StagedList(root, dir string) ([]string, error)
	// Between names the paths that differ between two trees. The proof gate knows
	// the two hashes differ; this is what tells a human which file moved, because a
	// stray backup, an editor and a real edit look identical in one line.
	Between(root, from, to string) ([]string, error)
	// CommitTrees names the tree of every commit in a range, newest first: a
	// verification signed on a worktree became the tree of the commit after it, and
	// that is the record a documents-only tree may reuse (0382).
	CommitTrees(root, base string) ([]string, error)
	// FileAt reads a file from a git ref, which is how the fence is read from a
	// base branch the candidate cannot edit.
	FileAt(root, rev, path string) ([]byte, bool, error)
	AddedDeps(root, base string) ([]string, error)
	// StagedAddedDeps is AddedDeps for the real index.
	StagedAddedDeps(root, base string) ([]string, error)
	// Messages answers the commit messages of a range: every commit reachable
	// from HEAD and not from base, whole. The trailer lane reads them; nothing
	// about what a trailer means belongs to the repository.
	Messages(root, base string) ([]string, error)
	// MergeBase is the fork point of HEAD and a ref: the commit a document-less
	// change is measured from, and the base its review must name.
	MergeBase(root, ref string) (string, error)
	// Ancestor answers whether older is an ancestor of newer. A verdict that
	// judged from an earlier base saw this feature's whole diff; one that started
	// later never saw its beginning, and that is the base field's question (0268).
	Ancestor(root, older, newer string) (bool, error)
	// Branch names the branch HEAD is on, or "" for a detached HEAD. The message
	// lane reads the feature from it: the hook passes the branch's number as
	// --feature, and a plain `check --message` has to reach the same document for
	// the same staged candidate (0373). An error is "git could not tell", never a
	// reason to refuse a commit.
	Branch(root string) (string, error)
	// OnDefaultBranch answers whether HEAD sits on the branch this clone follows
	// for base, and names it. A detached HEAD has no name, so the repository
	// answers from the commits; a clone with no local default answers no, which is
	// the CI checkout the lane must keep working on. An error is the answer "git
	// could not tell", never a silent no.
	OnDefaultBranch(root, base string) (branch string, on bool, err error)
	// BlobHash is the receipt of one worktree file: the blob id git already
	// owns, measured now. The coverage answer compares a verdict's rows against
	// exactly this, so a measurement is load-bearing; it answers "" for a file
	// that is not in the worktree, and a real git failure is an err.
	BlobHash(root, path string) (string, error)
	// StagedBlobHash is BlobHash for the real index; a staged deletion answers "".
	StagedBlobHash(root, path string) (string, error)
	// Resolve names the commit a ref points at, in full. The review gate compares
	// bases by commit, not by spelling: `6aeb877` and its forty characters are the
	// same diff, and a receipt that names either one answers it.
	Resolve(root, ref string) (string, error)
	// RepairedBase answers the commit a stored verdict base judged from, in
	// its own epoch (0488): a symbolic spelling -the literal "HEAD" a
	// pre-fix verdict sealed- anchors to the parent of the commit that
	// landed the verdict's tree, a hex spelling resolves as a sha, and a
	// root anchor repairs to the empty tree. It is the same repair the
	// review correction lane seals through, so check reads a stored base
	// the way review wrote its correction. false names no commit.
	RepairedBase(root, tree, base string) (string, bool)
	// IsEmptyTree reports whether a base is the repository's empty-tree
	// placeholder, which covers every range there is.
	IsEmptyTree(root, base string) bool
	// Ignored reports whether the repository's own rules already keep path out
	// of the tree. It is what makes the lazy ignore file unnecessary in a project
	// that ran `odachi init`.
	Ignored(root, path string) (bool, error)
	// Archive exports a tree into a new directory the caller owns, and Discard
	// removes it. The undo row judges a copy: a tree is not a commit, so a
	// worktree cannot hold it, and the worktree itself is never touched (0052).
	Archive(root, tree string) (dir string, err error)
	Discard(dir string) error
	// PatchReverse reverts the diff inside dir, only for the paths given: the copy
	// keeps its tests and loses the change.
	PatchReverse(dir, diff string, paths []string) error
}

// Shell is the command port. A non-zero exit is the command's result, not an
// error: err means the command could not be run at all. The two streams are
// reported separately: the proof composes both, and the answer of a reviewer is
// stdout only.
type Shell interface {
	Run(dir, command string, timeoutSeconds int) (stdout, stderr string, exitCode int, timedOut bool, err error)
	// RunStream is Run with a window: what the command prints reaches w while it
	// is being captured. A nil w is Run exactly.
	RunStream(dir, command string, timeoutSeconds int, w io.Writer) (stdout, stderr string, exitCode int, timedOut bool, err error)
}

// Result is what the CLI prints and exits with. It has the same shape as the
// other verbs; Reason and Next make the gate's decision visible to machines and
// to the commit-msg hook.
type Result struct {
	Code    int
	Reason  string
	Message string
	Next    string
	Lines   []string
	Proof   string
	Files   []string
	// Note is what the run has to say and still be ready: the review a close did
	// not make, or the debt it leaves. It is printed even under --quiet, because
	// the hook is the only moment where a reminder is read.
	Note string
}

// Run performs one `odachi check`.
func Run(opts Options, files Files, git Git, shell Shell) (result Result) {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	if opts.TimeoutSeconds <= 0 {
		opts.TimeoutSeconds = DefaultTimeout
	}
	if opts.Message != "" {
		files = newStagedFiles(opts, files, git)
	}

	r := &runner{opts: opts, files: files, git: git, shell: shell}

	// The message lane judges a commit that does not exist yet, so it has nothing
	// to run: the proof is owed by the tree the commit will carry. Asking for
	// both would run the suite twice for one commit.
	if opts.Message != "" && opts.Run != "" {
		return blocked("--message and --run do not go together: the message judges a commit that does not exist yet, and its proof is owed after it; drop one of the two")
	}

	lockNotice := ""
	if opts.Run != "" && opts.Store != "" {
		held := lock.Take(opts.Lock, opts.Store, "check")
		if held.Refusal != "" {
			next := runCommand(opts.Run)
			message := held.Refusal + "; the proof run did not start and wrote nothing; if another check --run holds the lock, wait for it to finish, then run " + next + " again"
			return Result{
				Code:    int(gate.NeedsWork),
				Reason:  gate.ReasonProofMissing,
				Message: message,
				Next:    next,
				Lines: []string{
					held.Refusal + "; the proof run did not start and wrote nothing",
					"next: wait for it to finish, then run " + next,
				},
			}
		}
		lockNotice = held.Notice
		defer func() { _ = held.Release() }()
	}
	defer func() {
		if lockNotice != "" {
			result = withCheckLockNotice(result, lockNotice)
		}
	}()
	if opts.Run != "" {
		if problem := r.ensureProofDir(); problem != nil {
			return *problem
		}
	}

	// The feature and its claimed range are resolved before the candidate is
	// read. Otherwise a clean feature branch is measured from HEAD, the fence sees
	// no paths, and only afterwards does the trailer reveal the base that should
	// have described those same bytes.
	feature, problem := r.currentFeature()
	if problem != nil {
		return *problem
	}
	// A change that names itself in a commit trailer needs no document. When the
	// newest document is closed -or there is none-, the trailer is the feature:
	// its line is the vision, the merge-base is where it started, and the proof is
	// named after the line. An explicit --feature is a selector, not a default, so
	// it is never replaced; a feat/NNNN branch names its document the same way the
	// hook passes --feature, so a trailer never replaces the branch's own closed
	// document either. A project that never writes a trailer reaches the same
	// answer it always did (0181, 0373).
	if r.opts.Feature == 0 && !r.branchNamed && (feature == nil || documentClosed(feature)) {
		var claimed *tasks.Document
		if r.opts.Message != "" {
			claimed, problem = r.claimedMessage()
		} else {
			claimed, problem = r.claimedChange()
		}
		if problem != nil {
			return *problem
		}
		if claimed != nil {
			feature = claimed
		}
	}
	r.feature = feature

	work, problem := r.worktree()
	if problem != nil {
		return *problem
	}
	r.tree = work.tree

	state := gate.State{TreeHash: work.tree}

	hasBrief, missing, retireProblems, problem := r.brief()
	if problem != nil {
		return *problem
	}
	state.HasBrief = hasBrief
	state.BriefMissing = missing
	state.BriefRetireProblems = retireProblems

	violations, problem := r.fenceViolations()
	if problem != nil {
		return *problem
	}
	state.Violations = violations

	loosened, problem := r.fenceLoosenings()
	if problem != nil {
		return *problem
	}
	state.FenceLoosened = loosened

	// A light feature has no brief by design: its one line is the vision, and the
	// artifact says so. The brief question is the only one the lane skips -the
	// fence, the questions and the proof are asked exactly as before- and the
	// document, not the command line, is what decides (0166).
	if feature != nil && feature.Doc.Light {
		state.HasBrief = true
		state.BriefMissing = nil
		state.BriefRetireProblems = nil
	}

	// Every artifact this gate is about to interpret has to be text. The question is
	// asked first because everything after reads them, and a record that does not
	// decode is one the gate would judge blind (0274).
	if problem := r.artifactsDecode(); problem != nil {
		return *problem
	}
	// The quarantine list is the human's declaration of the tests the suite
	// must skip. It is read after the encoding gate, so a file saved with a BOM
	// is named as a BOM and not as a TOML typo. A file that decodes with a broken
	// entry becomes a gate reason the agent can fix (0517).
	quarantined, problem := r.quarantine()
	if problem != nil {
		return *problem
	}
	state.FlakyProblems = flaky.DeclaredProblems(quarantined)
	// A brief that carries the signature of a double encoding is a record somebody
	// rewrote: the bytes decode, so nothing before this can see it, and the gate names
	// it instead of judging the tree as if the words were the ones written (0274).
	if problem := r.briefSaysWhatItMeans(); problem != nil {
		return *problem
	}
	// The formatting CI refuses is refused here too. The workflow runs
	// `gofmt -l .` on the tree and a local close that says ready for the same bytes
	// sends a person to a red pull request and a second cycle (0397).
	if problem := r.formatGate(work); problem != nil {
		return *problem
	}
	closedNow := false
	if feature != nil {
		state.OpenQuestions = len(feature.Doc.OpenQuestions())
		// An open feature owes the proof at its close, not at every step: the tree
		// that closes it is the one a pull request and CI judge. A document with no
		// steps yet is open too - the plan lands before the work.
		if done, total := feature.Doc.Progress(); total == 0 || done < total {
			state.ProofDeferred = true
		} else {
			closedNow = true
			// The close ships the vision, so the plan has to name every requirement
			// it promises: a requirement nobody planned is a requirement nobody
			// built, and nothing else in this gate reads the requirements.
			state.Unplanned = unplannedRequirements(feature.Doc)
			// The close also ships the words: the brief and the task document carry
			// the same sentence, written by the tool, and only a human edits either.
			// A drift is the agent's rewrite, and the fix is a copy (0314).
			state.QuoteMismatch = r.quoteMismatches(feature)
			// A strict close must say what the change can hurt before it spends an
			// independent verifier or asks for the feature's verdict.
			state.RiskProblem = r.riskProblem(feature)
			// A skill whose exam exists owes the record for the identity this tree
			// gives it: editing shipped text is the price of measuring it, and the
			// record is the evidence the price was paid (0410).
			unpaid, examNote, examProblem := r.examDemand(feature)
			if examProblem != nil {
				return *examProblem
			}
			state.ExamUnpaid, r.examNote = unpaid, examNote
			// And it ships the record of somebody else reading the tree: a risk the
			// commits declared asks for an independent verifier, and the gate reads
			// the record instead of a sentence about one (0315).
			asking, owed := r.verifierOwed(feature)
			r.featureBase = feature.Doc.Base
			// The size of the candidate is context, not a verdict: the number the
			// task document expects and the number this tree authors are printed
			// beside the close, because a human reading the record wants to know how
			// big the work was. It never refuses anything -the verifier's deadline
			// and the review's prompt limit measure what can be finished (0374).
			r.sliceNote = r.sliceContext(feature, owed)
			state.VerificationMissing, state.VerificationRefuted, state.VerificationRecordFound = r.verification(asking, owed)
		}
		// The proof run is the early reading (0492): past 400 while splitting is still a plan.
		if opts.Run != "" {
			r.sliceWarningNote = r.sliceWarning(feature)
		}
	}

	// The message lane judges a commit that does not exist yet: the proof is owed
	// by the tree that commit will carry, while the review and the current message's
	// verification are judged now. The close's own questions -unplanned requirements
	// and paperwork- are asked after the commit.
	if r.opts.Message != "" && feature != nil && feature.Number == 0 {
		state.ProofDeferred = true
		closedNow = false
		state.Unplanned = nil
	}

	proofPath, proofRel := proofPathFor(opts.Dir, feature)
	r.proofRel = proofRel
	if opts.Proof != "" {
		r.proofRel = opts.Proof
	}

	recorded, haveProof, problem := r.recordedProof(proofPath)
	if problem != nil {
		return *problem
	}
	state.ProofTreeHash = recorded.Tree
	state.ProofOutput = recorded.Output
	state.ProofCommand = recorded.Command
	r.recordedCommand = recorded.Command
	// The model the evidence came from: the recorded proof's, or the one this
	// run stamps when it writes a new one.
	r.proofModel = recorded.Model

	if opts.Run != "" {
		ran, problem := r.runProof(proofPath)
		if problem != nil {
			return *problem
		}
		state.ProofTreeHash = work.tree
		state.ProofOutput = ran.output
		state.ProofLastLine = proof.Proof{Output: ran.output}.LastLine()
		state.ProofFailed = ran.failed
		state.ProofPackageTimedOut = ran.failed && goTestPackageTimedOut(ran.output)
		state.ProofTimedOut = ran.timedOut
		state.ProofTimeoutSeconds = opts.TimeoutSeconds
		state.ProofCommand = opts.Run
		r.proofModel = opts.Model
		haveProof = haveProof || (!ran.failed && !ran.timedOut)
		// A run that passed just wrote the proof that now stands, and it is the one
		// the close has to read: the copy read off disk describes the tree before it.
		if !ran.failed && !ran.timedOut {
			recorded.Covers = requirementIDs(feature)
		}
	}

	// The close names what its proof does not declare to cover. The line is written
	// by the agent that ran the command, so this is a note a reviewer can read, not
	// a gate: blocking on it would give a claim the weight of a test. It reads the
	// proof that stands now, never the one this run replaced.
	if closedNow && feature != nil {
		r.coverNote = coverageNote(feature.Doc, recorded.Covers)
	}

	// One read of what moved between the proof and this tree. The note a block
	// prints and the paperwork question below are the same evidence, and ask once:
	// an editor, a stray backup and a real edit look identical in one line, and two
	// questions about the same bytes is one question too many.
	var moved []string
	if state.ProofTreeHash != "" && state.ProofTreeHash != state.TreeHash {
		if paths, err := r.git.Between(r.opts.Dir, state.ProofTreeHash, state.TreeHash); err == nil {
			moved = paths
			r.staleNote = pathNote(paths)
		}
	}

	// The proof's twin of theCloseOwes: after the close, a tree that only moved
	// documents is paperwork -a release note cannot fail a suite- and the proof that
	// judged the code still speaks for it, because the pull request runs the suite
	// from the base ref. The question is the review's own, asked of the same
	// classifier, so the two gates cannot disagree about what a candidate is; the
	// close itself is not paperwork, and neither is a tree whose paths git cannot
	// name - nor one that moved shipped text, which the suite reads. The lane asks
	// ShippedText and not its own copy of the list: the installed skill under
	// .agents/ is plumbing for the lenses (0043) and still owes this suite.
	if closedNow && len(moved) > 0 && reviewdomain.Classify(moved) == reviewdomain.Passive && !reviewdomain.ShippedText(moved) {
		// The proof speaks for a closed tree when the proof itself ran on the
		// closed document (the closing docs commit before it reaches HEAD) or the
		// document at HEAD already had the close. A note added to the task doc
		// after proof and verdict moves only that document and keeps both.
		closed := false
		if already, problem := r.closedBefore(feature); problem == nil && already {
			closed = true
		}
		if !closed && strings.TrimSpace(state.ProofTreeHash) != "" {
			if atProof, problem := r.closedAtRevision(feature, state.ProofTreeHash); problem == nil && atProof {
				closed = true
			}
		}
		if closed {
			state.ProofPaperwork = true
			r.paperworkNote = fmt.Sprintf("the proof is for tree %s, and since then only documents moved: %s",
				state.ProofTreeHash, strings.Join(moved, ", "))
		}
	}

	// The row that reverts the change: only a suite that stayed green blocks
	// (0052). It runs on the closing tree, with the command that just passed, and
	// a run that could not be judged is a note: blocking on a copy that does not
	// build would stop every change that adds a symbol its tests call.
	if closedNow && opts.Message == "" && feature != nil {
		// A waiver is the human's decision and it is named: a close that skips
		// the row in silence is the silence the row exists to remove (0052).
		if feature.Doc.UndoWaived {
			r.undoNote = "waived by the human: " + feature.Doc.UndoWaiverReason
		} else {
			r.undoRow(&state, feature, proofPath)
		}
	}
	r.mutationRow(&state, feature, proofPath)

	// The proof is the only evidence of what the suite did, so the quarantine is
	// read against it once it stands: a quarantined test with a PASS or FAIL line
	// ran. An older proof kept for an open feature is not evidence of what the
	// tests do now; the run that just happened is, and so is a proof that only
	// documents outlived (0517).
	proofSpeaksForThisTree := opts.Run != "" || !state.ProofDeferred || state.ProofTreeHash == state.TreeHash || state.ProofPaperwork
	if proofSpeaksForThisTree {
		state.FlakyRan = flaky.Ran(quarantined, state.ProofOutput)
		// And the silence: without -v there is no per-test line, so a declared
		// test with no verdict at all is a promise nobody can see kept (0517).
		state.FlakyUnproven = flaky.Unproven(quarantined, state.ProofOutput)
	}

	verdict := gate.Evaluate(state)
	// The exam is evidence from the clone, like the verdict and the verifier: when
	// neither the flag nor the project's switch asks for a strict close, the row is
	// a note and the run keeps its answer. CI has no store and passes --no-review,
	// so the question it cannot answer never blocks it (0410).
	if !r.strictReview() && verdict.Reason == gate.ReasonExamUnpaid {
		note := verdict.Message
		if next := strings.TrimSpace(verdict.Next); next != "" {
			note += "; " + next
		}
		// The skills nobody can measure yet were named first, and this lane is the
		// only one where their warning survives: dropping it here would leave the
		// unmeasured skill silently unmentioned in exactly the case the brief asks
		// to keep as a warning (0410).
		if r.examNote != "" {
			r.examNote += "; " + note
		} else {
			r.examNote = note
		}
		state.ExamUnpaid = nil
		verdict = gate.Evaluate(state)
	}
	// A store this close could not look at is not a tree with "no verification it
	// can read": the sentence says the store could not be looked at, and it names
	// the fix in the same breath. The block carries no continuation, because no
	// verb of this tool repairs a filesystem: naming the check that just refused
	// would be the round trip ADR 0060 forbids. The row keeps its reason, so a
	// machine reads the same question it always did; only the words a human acts on
	// change (0332, 0384).
	if r.storeNote != "" && verdict.Reason == gate.ReasonVerifyMissing {
		verdict.Message = r.storeNote
		verdict.Next, verdict.Transition.Command = "", ""
	}
	// Verification is evidence from the clone. A missing or oversized record
	// keeps the mode rule: without the explicit flag or the project's review
	// mode it is named and the run stays ready, and strict mode keeps the
	// refusal. A refuted record is different -a verifier already ran and said
	// no- so it blocks in every mode, mode off included, with its reason and
	// next. Only the explicit one-run --no-review bypass turns it into a note,
	// and an explicit --require-review still applies over that bypass (0485).
	// The second evaluation is the same gate without that question.
	downgradeVerify := (!r.strictReview() && verdict.Reason == gate.ReasonVerifyMissing) ||
		(verdict.Reason == gate.ReasonVerifyRefuted && r.opts.NoReview && !r.opts.RequireReview)
	if downgradeVerify {
		note := verdict.Message
		if next := strings.TrimSpace(verdict.Next); next != "" {
			note += "; " + next
		}
		r.verifyNote = note
		state.VerificationMissing, state.VerificationRefuted = nil, nil
		verdict = gate.Evaluate(state)
	}
	if verdict.Code == gate.Ready {
		// The review gate is last on purpose: everything before it is something
		// the agent can act on, and sending an agent to `odachi review` while the
		// proof gate is still failing would be a dead end that resolves nothing.
		if problem := r.reviewGate(feature); problem != nil {
			return *problem
		}
	}

	return r.report(verdict, haveProof)
}

// proofIgnore keeps the evidence out of the tree the evidence describes:
// without it, writing the proof changes the worktree, the next run computes a
// different tree hash and every proof invalidates the one before it. The ignore
// file itself is versioned, so the rule that keeps proofs out of git lives with
// the project instead of inside the tool.
const proofIgnore = "# odachi: proofs are generated, not versioned\n*\n!.gitignore\n"

// ensureProofDir keeps the evidence out of the tree the evidence describes:
// without an ignore rule, writing the proof changes the worktree, the next run
// computes a different tree hash and every proof invalidates the one before it.
//
// The rule is asked of the repository first. A project that ran `odachi init`
// carries the block in its own .gitignore, and there the per-directory file would
// only be a new path in the worktree — the very shift this function exists to
// avoid. A probe that cannot answer is NOT a reason to write nothing: evidence
// must never be allowed to move the tree because git failed, so the fallback is
// the per-directory file, exactly as before, written before the tree is hashed.
func (r *runner) ensureProofDir() *Result {
	if ignored, err := r.git.Ignored(r.opts.Dir, proofDir); err == nil && ignored {
		return nil
	}

	path := filepath.Join(r.opts.Dir, proofDir, ".gitignore")

	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not check %s/.gitignore: %s; check the permissions and run odachi check --run %q again",
			proofDir, oneLine(err.Error()), r.opts.Run))
		return &problem
	}
	if exists {
		return nil
	}

	if err := r.files.Write(path, []byte(proofIgnore)); err != nil {
		problem := blocked(fmt.Sprintf("could not prepare %s/: %s; check the permissions and run odachi check --run %q again",
			proofDir, oneLine(err.Error()), r.opts.Run))
		return &problem
	}
	return nil
}

// runner holds the facts of one run.
type runner struct {
	opts  Options
	files Files
	git   Git
	shell Shell
	tree  string
	// feature is the open task document: the gate counts its open questions, and
	// the report names them. The domain gate reads no files, so the words live here.
	feature *tasks.Document
	// branchNamed says the message lane's branch proved a feature document in the
	// index. A branch names a feature the way --feature does, so the trailer lane
	// must not replace the document the hook selected for the same staged
	// candidate (0373).
	branchNamed bool
	proofRel    string
	// proofEmpty says the recorded proof carries no output: it is still this
	// tree's evidence, and a proof that says nothing is a warning, not a block.
	proofEmpty bool
	// failedRel is the failed output written by this run, empty when the run
	// passed or the output could not be kept.
	failedRel string
	// proofModel is the model the evidence came from: the recorded proof's, or
	// the one this run stamps. Empty when no session could be named.
	proofModel string
	// recordedCommand is the command the proof on disk names. The hook checks a
	// commit message without --run, so this is the source that tells a human how
	// to regenerate a stale proof (0344).
	recordedCommand string
	// staleNote names the paths that differ between the proof's tree and this
	// one, when the proof is stale. Empty means the diff could not be read.
	staleNote string
	// paperworkNote says which tree the proof belongs to when it is not owed
	// again: the documents that moved since are not the code the suite ran on.
	paperworkNote string
	// paperworkVerifyNote names the tree a verification speaks for when only
	// documents moved since, the way the proof's paperwork names its own (0382).
	paperworkVerifyNote string
	// featureBase is the feature's own base: the range whose commit trees a
	// documents-only delta may reuse a verification from (0382).
	featureBase string
	// sliceNote is the size of the candidate beside the size its plan wrote: the
	// number is context for the human and never a refusal (0374).
	sliceNote string
	// sliceWarningNote is sliceNote's early twin (0492): same sentence, past 400,
	// measured on a proof run whether or not a verifier is owed.
	sliceWarningNote string
	// reviewNote is what the review has to say when it did not stop the close:
	// the reminder the hook prints, and the line a ready report carries.
	reviewNote string
	// reviewSourceLine is the ready report's line naming the source that made
	// the gate require the verdict this tree satisfied. It is a line in the
	// report, never the hook's note: a satisfied gate is read at the close,
	// not repeated on every commit.
	reviewSourceLine string
	// verifyNote is the same for an independent verifier: the record is missing,
	// unreadable, unsigned or refuted. It is a note only when neither the explicit
	// flag nor the project's review mode makes it stop the tree.
	verifyNote string
	// storeNote is what the close says when it could not look at the store at all:
	// the sentence the verify row prints instead of claiming there is no record it
	// can read, and the fix that sentence names (0332).
	storeNote string
	// coverNote names the requirements the closing proof does not declare. It is a
	// note and never a block: the line is a claim the agent wrote, not evidence the
	// command produced.
	coverNote string
	// examNote is what the close says about shipped text it changed: a skill whose
	// exam is unpaid when the switch is off, or the skills nobody can measure yet.
	// It never carries the blocking answer the gate gives (0410).
	examNote string
	// work is the one read of the candidate: tree, changed paths and diff. The
	// fence, the lens class and the proof all describe these same bytes.
	work *worktree
	// undoNote is what the row that reverts the change has to say when it could
	// not judge, or when there is nothing to undo. It never blocks: only a suite
	// that stayed green does (0052).
	undoNote string
	// mutateNote is the same for the mutation row: a copy that did not build, a
	// command that did not run. Only a guard that did not fire blocks (0297).
	mutateNote string
	// coversCache memoizes verdictBaseCovers per stored verdict base within
	// one run: repairing a symbolic base is show-ref probes plus a
	// whole-history log, and the suggestion's two loops (and a second
	// suggestion pass) must not pay it per verdict per pass (0488 correction F1).
	coversCache map[string]bool
}

// worktree is one read of the candidate: the content tree that names the proof,
// the paths that differ from base, and the diff the lens class reads.
type worktree struct {
	tree  string
	base  string
	paths []string
	diff  string
	// noHead says HEAD could not be read and the empty tree could: the
	// repository has no first commit. The undo row reads the change from HEAD,
	// so this is the cause it carries to the gate instead of a next that reruns
	// the same failing read (0453).
	noHead bool
}

// candidate reads one snapshot for every gate question. A commit-msg hook judges
// the index that will become the commit; ordinary check and review keep reading
// the worktree.
func (r *runner) candidate(root, base string) (tree string, paths []string, diff string, err error) {
	if r.opts.Message != "" {
		return r.git.StagedCandidate(root, base)
	}
	return r.git.Candidate(root, base)
}

// blobHash measures coverage against the same snapshot candidate read.
func (r *runner) blobHash(root, path string) (string, error) {
	if r.opts.Message != "" {
		return r.git.StagedBlobHash(root, path)
	}
	return r.git.BlobHash(root, path)
}

// addedDeps applies the dependency fence to the same snapshot candidate read.
func (r *runner) addedDeps(root, base string) ([]string, error) {
	if r.opts.Message != "" {
		return r.git.StagedAddedDeps(root, base)
	}
	return r.git.AddedDeps(root, base)
}

// worktree reads the candidate once. A project with no commit yet has no HEAD,
// so the comparison falls back to the empty tree: everything uncommitted is the
// candidate. A base the human named is never silently replaced.
func (r *runner) worktree() (*worktree, *Result) {
	if r.work != nil {
		return r.work, nil
	}

	base := baseRef(r.opts.Base)
	tree, paths, diff, err := r.candidate(r.opts.Dir, base)
	noHead := false
	if err != nil && base == head {
		if retryTree, retryPaths, retryDiff, retryErr := r.candidate(r.opts.Dir, EmptyTree); retryErr == nil {
			tree, paths, diff, err = retryTree, retryPaths, retryDiff, nil
			base = EmptyTree
			noHead = true
		}
	}
	if err != nil {
		return nil, r.candidateReadProblem(base, err)
	}

	r.work = &worktree{tree: tree, base: base, paths: paths, diff: diff, noHead: noHead}
	return r.work, nil
}

// candidateReadProblem names a candidate git could not read. The worktree and a
// clean close's feature diff share the refusal, so neither can drift or grow a
// second unclassified dead end.
func (r *runner) candidateReadProblem(base string, err error) *Result {
	message := "could not read the git tree: " + oneLine(err.Error()) + "; run odachi check inside a git repository and check that git is installed"
	if base != head {
		message = baseProblem(base, err)
	}
	problem := blocked(message)
	return &problem
}

// brief reads brief.md when it exists. A missing brief is a state, not an
// error: it is the first gate and it belongs to the human.
func (r *runner) brief() (bool, []string, []string, *Result) {
	path := filepath.Join(r.opts.Dir, briefFile)

	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not check %s: %s; check the permissions and run odachi check again", briefFile, oneLine(err.Error())))
		return false, nil, nil, &problem
	}
	if !exists {
		return false, nil, nil, nil
	}

	data, err := r.files.Read(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read %s: %s; check the permissions and run odachi check again", briefFile, oneLine(err.Error())))
		return false, nil, nil, &problem
	}

	parsed := brief.Parse(string(data))
	// A retirement that does not resolve is a brief the human has to fix: it
	// rides the incomplete-brief reason instead of growing a second gate, and it
	// travels separately so the gate never calls a written section "missing".
	return true, parsed.Missing(), parsed.RetireProblems, nil
}

// quarantine reads odd/flaky.toml, the declared list of flaky tests. A missing
// file declares nothing -not every project has a flaky test- and a broken one
// blocks with the file named, the way the fence does: silently running with an
// empty list would stop protecting the suite without saying so (0517).
func (r *runner) quarantine() ([]flaky.Entry, *Result) {
	path := filepath.Join(r.opts.Dir, flakyFile)

	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not check %s: %s; check the permissions and run odachi check again", flakyFile, oneLine(err.Error())))
		return nil, &problem
	}
	if !exists {
		return nil, nil
	}

	data, err := r.files.Read(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read %s: %s; check the permissions and run odachi check again", flakyFile, oneLine(err.Error())))
		return nil, &problem
	}
	entries, err := flaky.Parse(data)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read %s: %s; fix the file and run odachi check again", flakyFile, oneLine(err.Error())))
		return nil, &problem
	}
	return entries, nil
}

// fenceViolations runs the human's fence against what changed. A project with
// no fence has no rules and nothing to compare, so git is not asked at all.
func (r *runner) fenceViolations() ([]string, *Result) {
	rules, problem := r.fenceRules()
	if problem != nil {
		return nil, problem
	}
	if len(rules) == 0 {
		return nil, nil
	}

	base := baseRef(r.opts.Base)

	work, problem := r.worktree()
	if problem != nil {
		return nil, problem
	}
	changed := work.paths

	deps, err := r.addedDeps(r.opts.Dir, base)
	if err != nil && base == head {
		deps, err = r.addedDeps(r.opts.Dir, EmptyTree)
	}
	if err != nil {
		problem := blocked(baseProblem(base, err))
		return nil, &problem
	}

	violations := fence.Check(rules, changed, deps)
	messages := make([]string, 0, len(violations))
	for _, violation := range violations {
		messages = append(messages, violation.Rule+": "+violation.What)
	}
	return messages, nil
}

// formatGate is the formatting truth the close shares with CI: the workflow runs
// `gofmt -l .` and refuses what it prints, so a gate that said ready for the same
// bytes made a person wait for a red pull request.
//
// The range is the feature's own -from the document's base to this tree, the same
// one featurePassive reads-, not the worktree against HEAD: a file the branch
// already committed is on both sides of HEAD and would never be read, which is the
// tree CI judges and the file most likely to be the slip. A file the change deleted
// is skipped; the bytes that remain are the ones gofmt would rewrite.
func (r *runner) formatGate(work *worktree) *Result {
	paths := work.paths
	if base, _, _, known := featureReview(r.feature); known && base != "" {
		between, err := r.git.Between(r.opts.Dir, base, work.tree)
		if err != nil {
			problem := blocked(fmt.Sprintf("could not read what changed since %s to check its format: %s; check git and run odachi check again", base, oneLine(err.Error())))
			return &problem
		}
		paths = between
	}

	var unformatted, unparseable []string
	for _, changed := range paths {
		if !strings.HasSuffix(changed, ".go") {
			continue
		}
		target := filepath.Join(r.opts.Dir, filepath.FromSlash(changed))
		exists, err := r.files.Exists(target)
		if err != nil {
			problem := blocked(fmt.Sprintf("could not check whether %s exists: %s; check the path and run odachi check again", changed, oneLine(err.Error())))
			return &problem
		}
		if !exists {
			// The change deleted it, or the candidate names a path it does not carry.
			continue
		}
		data, err := r.files.Read(target)
		if err != nil {
			problem := blocked(fmt.Sprintf("could not read %s to check its format: %s; check the permissions and run odachi check again", changed, oneLine(err.Error())))
			return &problem
		}
		formatted, err := format.Source(data)
		if err != nil {
			unparseable = append(unparseable, changed)
			continue
		}
		if !bytes.Equal(formatted, data) {
			unformatted = append(unformatted, changed)
		}
	}
	// The shape is refused before the spacing: gofmt cannot reformat a file it
	// cannot parse, so naming it as unformatted would send the reader to a command
	// that changes nothing.
	if len(unparseable) > 0 {
		problem := blocked(fmt.Sprintf("these files do not parse: %s; run gofmt -w . to see the position, fix the syntax and run odachi check again", strings.Join(unparseable, ", ")))
		return &problem
	}
	if len(unformatted) == 0 {
		return nil
	}
	problem := blocked(fmt.Sprintf("these files are not formatted: %s; run gofmt -w . and run odachi check again", strings.Join(unformatted, ", ")))
	return &problem
}

// documentClosed reports whether a document has started and finished its steps.
// A document with no steps is open -the plan lands before the work-, and a
// document-less change never overrides one.
func documentClosed(feature *tasks.Document) bool {
	done, total := feature.Doc.Progress()
	return total > 0 && done == total
}

// claimedChange reads the trailer from the commits since the remote's default
// branch. It answers nil when no commit names a change, and a refusal when the
// trailer cannot be trusted: an empty line, two different lines, a change that
// sits on the default branch, or a fork point git cannot find.
func (r *runner) claimedChange() (*tasks.Document, *Result) {
	base := strings.TrimSpace(r.opts.ChangeBase)
	if base == "" {
		return nil, nil
	}

	context, err := changecontext.Resolve(r.git, r.opts.Dir, baseRef(r.opts.Base), base)
	if err != nil {
		problem := blocked(oneLine(err.Error()))
		return nil, &problem
	}
	// The fork point is now the candidate's base. Every later fence, diff and
	// review question reads it instead of the HEAD snapshot that hid the change.
	r.opts.Base = context.Base
	if context.Line == "" {
		return nil, nil
	}
	return changeDocument(context.Line, context.Base), nil
}

// claimedMessage reads the trailer from the message git handed a commit-msg
// hook. Before the commit exists there is no range to read and no fork point to
// find: the message is the whole record, the fence is measured against what is
// staged, and the proof is owed by the tree the commit will carry.
func (r *runner) claimedMessage() (*tasks.Document, *Result) {
	base := strings.TrimSpace(r.opts.ChangeBase)
	if base == "" {
		return nil, nil
	}

	path := r.opts.Message
	if !filepath.IsAbs(path) {
		path = filepath.Join(r.opts.Dir, path)
	}
	data, err := r.files.Read(path)
	if err != nil {
		problem := blocked("could not read the commit message " + r.opts.Message + ": " + oneLine(err.Error()) + "; git runs the hook inside the repository")
		return nil, &problem
	}
	declared, ok, err := change.Parse([]string{string(data)})
	if err != nil {
		problem := blocked(oneLine(err.Error()))
		return nil, &problem
	}
	if !ok {
		return nil, nil
	}

	branch, onDefault, err := r.git.OnDefaultBranch(r.opts.Dir, r.opts.ChangeBase)
	if err != nil {
		problem := blocked("could not tell whether this change sits on the default branch: " +
			oneLine(err.Error()) + "; fix the repository and run odachi check again")
		return nil, &problem
	}
	if onDefault {
		problem := blocked("a change that names itself in a trailer lives on a branch, not on " + branch + ": move the commits to a branch and run again")
		return nil, &problem
	}

	return changeDocument(declared.Line, ""), nil
}

// changeDocument is the document a trailer names, built the same way whether the
// line came from the commits or from the message of the one being made. The base
// is empty before the commit exists: there is no fork point to name yet.
func changeDocument(line, base string) *tasks.Document {
	return &tasks.Document{
		Number: 0,
		Slug:   changeSlug(line),
		Doc: taskdoc.TaskDoc{
			Title:        line,
			Base:         base,
			Light:        true,
			Requirements: []taskdoc.Requirement{{ID: "R1", Text: line}},
			Steps:        []taskdoc.Step{{ID: "T1", Text: line, Requirement: "R1", Done: true}},
		},
	}
}

// changeSlug names a document-less change's proof after its line: lowercase
// words joined by dashes. A line with nothing to name it falls back to "change",
// because the proof still needs a file.
func changeSlug(line string) string {
	var out strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(line)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r > 127:
			out.WriteRune(r)
			dash = false
		case !dash && out.Len() > 0:
			out.WriteByte('-')
			dash = true
		}
		if out.Len() >= 48 {
			break
		}
	}
	slug := strings.Trim(out.String(), "-")
	if slug == "" {
		return "change"
	}
	return slug
}

// currentFeature is the feature this run judges: the one the caller selected, or
// the highest-numbered task document -the feature the human is working on now-.
// The message lane narrows that second answer to the feature its branch names,
// so the hook and a plain `check --message` judge the same document (0373).
// No document is not an error when no feature was named: a project with no
// features yet has no open questions and can still be verified. A named number on
// that project is an error, exactly as it is for every other verb: a selector
// never answers nothing.
func (r *runner) currentFeature() (*tasks.Document, *Result) {
	if r.opts.Feature > 0 {
		doc, err := tasks.Feature(r.files, r.opts.Dir, r.opts.Feature)
		if err != nil {
			problem := blocked(oneLine(err.Error()))
			return nil, &problem
		}
		return &doc, nil
	}

	docs, err := tasks.All(r.files, r.opts.Dir)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; check the permissions of " + tasks.Dir + " and run odachi check again")
		return nil, &problem
	}
	if len(docs) == 0 {
		return nil, nil
	}
	// The message lane judges a commit that does not exist yet, and the hook
	// derived its --feature from the branch. Reading the same feat/NNNN-slug here
	// is what makes a plain `check --message` and the hook judge one feature for
	// one staged candidate: before this, the hook judged 0007 and the plain run
	// judged the newest, for the same staged bytes (0373). A branch proves a
	// document only when that document is in the index -the same guard the hook
	// applies before it passes --feature-, and a branch that names no feature, a
	// number with no document, and a branch git cannot name all keep the newest
	// document: a commit is never refused for an unnamed branch.
	var branchDoc *tasks.Document
	if number := r.branchFeature(); number != 0 {
		for i := range docs {
			if docs[i].Number == number {
				r.branchNamed = true
				branchDoc = &docs[i]
				break
			}
		}
	}
	// Review resolves an explicit base the same way, so the two verbs judge one
	// tree against one vision. A default, empty or unknown base names no document
	// and keeps the newest one; the explicit --feature selector above still wins.
	if want := r.explicitFeatureBase(); want != "" {
		if doc := tasks.AtBase(docs, want); doc != nil {
			return doc, nil
		}
	}
	if branchDoc != nil {
		return branchDoc, nil
	}
	return &docs[len(docs)-1], nil
}

// branchFeature is the feature number the current branch names, and zero when
// there is nothing to read it from. Only the message lane asks: a plain run keeps
// judging the newest document it always judged, so interactive check answers
// what it answered before (0373).
func (r *runner) branchFeature() int {
	if r.opts.Message == "" {
		return 0
	}
	branch, err := r.git.Branch(r.opts.Dir)
	if err != nil {
		return 0
	}
	return featureFromBranch(branch)
}

// featureFromBranch reads feat/NNNN-slug as its number, with the same shape the
// commit-msg hook matches: four digits and then - or _ before the slug. main,
// release/2026-11, a detached HEAD's empty name and a feat/0007 with no slug all
// name no feature, because the hook passes no --feature for them and the two
// lanes must keep answering the same. The number is read as an int, so 0007 and
// 7 are one feature and a leading zero is not an octal literal.
func featureFromBranch(branch string) int {
	rest, ok := strings.CutPrefix(strings.TrimSpace(branch), "feat/")
	if !ok {
		return 0
	}
	separator := strings.IndexAny(rest, "-_")
	if separator < 0 {
		return 0
	}
	digits := rest[:separator]
	if len(digits) != 4 {
		return 0
	}
	number := 0
	for _, digit := range digits {
		if digit < '0' || digit > '9' {
			return 0
		}
		number = number*10 + int(digit-'0')
	}
	if number == 0 {
		return 0
	}
	return number
}

// explicitFeatureBase is the base the human named when it can belong to a
// feature. The default base means HEAD and the empty tree means "nothing
// committed yet": neither is a commit a task document records, so neither may
// move the feature away from the newest document.
func (r *runner) explicitFeatureBase() string {
	base := strings.TrimSpace(r.opts.Base)
	if base == "" || base == head || base == EmptyTree {
		return ""
	}
	return base
}

// recordedProof is the proof already on disk for this feature. Without --proof
// it is the feature's own file; an explicit --proof must carry the header,
// because a file that does not say which tree produced it proves nothing.
func (r *runner) recordedProof(proofPath string) (proof.Proof, bool, *Result) {
	if r.opts.Proof != "" {
		recorded, problem := r.readProof(explicitPath(r.opts.Dir, r.opts.Proof), r.opts.Proof)
		if problem != nil {
			return proof.Proof{}, false, problem
		}
		return recorded, true, nil
	}

	exists, err := r.files.Exists(proofPath)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not check the proof %s: %s; check the permissions and run odachi check again", r.proofRel, oneLine(err.Error())))
		return proof.Proof{}, false, &problem
	}
	if !exists {
		return proof.Proof{}, false, nil
	}

	recorded, problem := r.readProof(proofPath, r.proofRel)
	if problem != nil {
		return proof.Proof{}, false, problem
	}
	return recorded, true, nil
}

// readProof reads and parses one proof file. A file that cannot be read or does
// not carry the header is refused: it cannot say which tree produced it, and
// guessing is the defect this tool exists to prevent.
func (r *runner) readProof(path, shown string) (proof.Proof, *Result) {
	data, err := r.files.Read(path)
	if err != nil {
		problem := refused(shown, "could not read it: "+oneLine(err.Error()))
		return proof.Proof{}, &problem
	}

	parsed, err := proof.Parse(string(data))
	if err != nil {
		// The failed file is not a malformed proof: it is the evidence of a run
		// that did not pass, and saying so is more useful than "no tree header".
		if strings.HasPrefix(string(data), proof.FailedHeader) {
			problem := refused(shown, "it is the failed output of a run, not a proof: fix what failed and run the gate green")
			return proof.Proof{}, &problem
		}
		problem := refused(shown, oneLine(err.Error()))
		return proof.Proof{}, &problem
	}
	r.proofEmpty = strings.TrimSpace(parsed.Output) == ""
	return parsed, nil
}

// ranProof is the outcome of one `--run`.
type ranProof struct {
	output   string
	failed   bool
	timedOut bool
}

// runProof runs the proof command and records the proof when, and only when,
// the command succeeded: a failed command is not evidence. The exit code of the
// command never becomes the exit code of `check`.
func (r *runner) runProof(proofPath string) (ranProof, *Result) {
	stopProgress := r.startProofProgress()
	defer stopProgress()
	stdout, stderr, exitCode, timedOut, err := r.shell.RunStream(r.opts.Dir, r.opts.Run, r.opts.TimeoutSeconds, r.opts.Out)
	// The proof is what the command said, both streams: a failing test writes
	// its verdict to stdout and its build errors to stderr, and hiding either
	// would make the proof a partial quotation.
	output := stdout + stderr
	if err != nil {
		problem := Result{
			Code:    int(gate.NeedsWork),
			Reason:  gate.ReasonProofFailed,
			Message: "could not run the proof: " + oneLine(err.Error()),
			Next:    runCommand(r.opts.Run),
			Lines:   []string{"could not run the proof: " + oneLine(err.Error()), "next: " + runCommand(r.opts.Run)},
		}
		return ranProof{}, &problem
	}

	if timedOut {
		r.keepFailed(proofPath, output, exitCode, true)
		return ranProof{output: output, timedOut: true}, nil
	}
	if exitCode != 0 {
		r.keepFailed(proofPath, output, exitCode, false)
		return ranProof{output: output, failed: true}, nil
	}

	// A green command is evidence only for the candidate bytes it left behind.
	// Measure the same snapshot mode again before publishing: a formatter, generator
	// or test that rewrites a tracked file must not inherit the pre-command tree.
	if problem := r.proofTreeUnchanged(); problem != nil {
		return ranProof{}, problem
	}

	// A green run removes the failed evidence of an earlier run of the same
	// feature: proof/ must never show a failure beside the proof of the tree that
	// just passed. Best effort: the green proof is the truth either way.
	_ = r.files.Remove(failedFile(proofPath))

	// Toolchain is the Go toolchain that built odachi, not the `go` on PATH that
	// ran the command: runtime.Version() is this process's build toolchain, and a
	// command that shells out to another `go` may use another one.
	recorded := proof.Proof{Tree: r.tree, Command: r.opts.Run, Fence: r.opts.FenceFrom, Model: r.opts.Model, Toolchain: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH, Covers: requirementIDs(r.feature), Output: output}
	if err := r.files.Write(proofPath, []byte(proof.Render(recorded))); err != nil {
		problem := blocked(fmt.Sprintf("could not write the proof %s: %s; check the permissions and run odachi check --run %q again",
			r.proofRel, oneLine(err.Error()), r.opts.Run))
		return ranProof{}, &problem
	}
	// A green proof is the answer for this tree: an older undo verdict for the
	// same bytes must not keep speaking after it landed. The undo row will take
	// the question again when it is owed; a check that does not run it prints no
	// stale "could not be judged".
	r.retireUndone(proofPath)
	r.proofEmpty = strings.TrimSpace(output) == ""
	return ranProof{output: output}, nil
}

// retireUndone removes the undo evidence of an earlier run for this exact tree.
// Evidence about another tree is kept: a documents-only delta may still reuse it.
func (r *runner) retireUndone(proofPath string) {
	path := strings.TrimSuffix(proofPath, ".txt") + ".undone.txt"
	stored, ok := r.undoEvidence(path)
	if ok && strings.TrimSpace(stored.Tree) == r.tree {
		_ = r.files.Remove(path)
	}
}

// proofTreeUnchanged is the one pre/post comparison for a successful proof run.
// It reuses the candidate mode and resolved base from the pre-command snapshot,
// so ignored evidence stays ignored and the real index keeps its staged meaning.
// A changed or unreadable post-command candidate is not publishable evidence.
func (r *runner) proofTreeUnchanged() *Result {
	work, problem := r.worktree()
	if problem != nil {
		return problem
	}

	refuse := func(message string) *Result {
		next := runCommand(r.opts.Run)
		return new(Result{
			Code:    int(gate.NeedsWork),
			Reason:  gate.ReasonProofFailed,
			Message: message,
			Next:    next,
			Lines:   []string{message, "next: " + next},
		})
	}

	after, _, _, err := r.candidate(r.opts.Dir, work.base)
	if err != nil {
		return refuse(fmt.Sprintf("could not measure the candidate tree after the proof command: %s; no green proof was written; run odachi check --run %q again",
			oneLine(err.Error()), r.opts.Run))
	}
	if after == work.tree {
		return nil
	}

	changed := ""
	if paths, err := r.git.Between(r.opts.Dir, work.tree, after); err == nil && len(paths) > 0 {
		changed = ": " + pathNote(paths)
	}
	return refuse(fmt.Sprintf("the proof command changed the candidate tree%s (%s -> %s); no green proof was written; make the command leave those bytes unchanged and run odachi check --run %q again",
		changed, work.tree, after, r.opts.Run))
}

// goTestPackageTimedOut reports whether a failed proof output carries Go's
// per-package timeout panic rather than another failure of the command.
func goTestPackageTimedOut(output string) bool {
	return strings.Contains(output, "panic: test timed out after ")
}

// startProofProgress writes one visible line before the command starts and a
// heartbeat while it is silent. The stop function waits for the ticker goroutine
// so no progress line can land after the proof result is reported.
func (r *runner) startProofProgress() func() {
	w := r.opts.Progress
	if w == nil {
		return func() {}
	}
	_, _ = io.WriteString(w, fmt.Sprintf("proof: running %q (timeout %ds)\n", r.opts.Run, r.opts.TimeoutSeconds))
	every := r.opts.Heartbeat
	if every <= 0 {
		every = 15 * time.Second
	}
	started := time.Now()
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				_, _ = io.WriteString(w, fmt.Sprintf("proof: still running after %s: %s\n",
					time.Since(started).Round(time.Second), r.opts.Run))
			case <-stop:
				return
			}
		}
	}()
	return func() {
		close(stop)
		<-done
	}
}

// keepFailed writes the whole output of a run that did not pass, next to where
// the green proof would live, so a red gate can be diagnosed after its one-line
// message. It is best effort: the run already failed, and a write problem must
// not replace the failure the human has to fix. Nothing is claimed when the file
// is not written.
func (r *runner) keepFailed(proofPath, output string, exitCode int, timedOut bool) {
	recorded := proof.Proof{Tree: r.tree, Command: r.opts.Run, Fence: r.opts.FenceFrom, Output: output}
	path := failedFile(proofPath)
	if err := r.files.Write(path, []byte(proof.RenderFailed(recorded, exitCode, timedOut))); err != nil {
		return
	}
	if timedOut {
		// The undo row reads the timeout of this tree from the same sidecar a
		// later green proof retires. A timeout never replaces an undo verdict
		// that already exists: a blocked `missed` row must survive a cut run.
		pathUndone := strings.TrimSuffix(proofPath, ".txt") + ".undone.txt"
		if _, exists := r.undoEvidence(pathUndone); !exists {
			evidence := undone.Evidence{
				Tree: r.tree, Command: r.opts.Run, Verdict: undone.Unknown,
				Note: fmt.Sprintf("the proof timed out after %ds", r.opts.TimeoutSeconds), Output: output,
			}
			_ = r.files.Write(pathUndone, []byte(undone.Render(evidence)))
		}
	}
	rel, err := filepath.Rel(r.opts.Dir, path)
	if err != nil {
		return
	}
	r.failedRel = filepath.ToSlash(rel)
}

// failedFile names the evidence of a failed run next to the proof of a green
// one: proof/NNNN-<slug>.failed.txt. The suffix is the whole difference: a
// failed run is evidence, not a proof, and nothing looks for it as one.
func failedFile(path string) string {
	if strings.HasSuffix(path, ".txt") {
		return strings.TrimSuffix(path, ".txt") + ".failed.txt"
	}
	return path + ".failed.txt"
}

// reviewGate decides whether this tree owes a verdict and which one. The flag
// asks for this tree; the project mode asks once per feature, and names the base
// its verdict has to judge. A feature with no steps, or a document that records no
// base, has no unit to review once: the mode keeps asking per tree there.
func (r *runner) reviewGate(feature *tasks.Document) *Result {
	if r.opts.NoReview {
		return nil
	}
	// With neither the explicit flag nor the project mode there is no review to
	// evaluate, whatever the branch or the newest document says.
	if !r.opts.RequireReview && !r.opts.ReviewMode {
		return nil
	}
	base, closed, waived, known := featureReview(feature)

	// The human can waive this feature's review. The decision is recorded in the
	// document, it outranks the per-run flag -the lane exists so a small feature
	// does not pay a verdict in CI either- and it removes the verdict, never the
	// proof or the fence. The report names it.
	if known && closed && waived {
		return nil
	}

	if !r.opts.RequireReview {
		// Inside an open feature the proof is the gate: the review is asked once,
		// for the tree that closes it, not for every step that builds it.
		if known && !closed {
			return nil
		}
	}

	// A message-lane commit whose branch names no feature (and that carries no
	// --feature) is not a step of the last closed document: it is judged as its
	// own candidate against its staged diff. Before 0553 the hook on a policy,
	// release or docs branch inherited the newest closed feature and demanded its
	// whole-diff verdict at that feature's base, so a policy change could not be
	// committed without inventing an open task document. Judge the staged
	// candidate on its own diff instead: a documents-only change asks for
	// nothing, and any other change owes a review of this tree. An open feature
	// or a human waiver above still decides the message lane as it always did.
	if r.opts.Message != "" && r.opts.Feature == 0 && !r.branchNamed {
		return r.softened(r.requireReview(""))
	}

	if !r.opts.RequireReview {
		// A feature stays closed after its close. The verdict is owed by the change
		// that marked the last step, not by every document that follows it.
		if known && closed {
			owed, problem := r.theCloseOwes(feature)
			if problem != nil {
				return problem
			}
			if !owed {
				return nil
			}
		}
	}
	if known && closed {
		return r.softened(r.requireReview(base))
	}
	return r.softened(r.requireReview(""))
}

// waivedRow reports whether the open feature's document answers this exact
// blocking row. The fingerprint is the whole identity: another row, another tree
// or changed bytes are another decision.
func (r *runner) waivedRow(fingerprint string) bool {
	if r.feature == nil {
		return false
	}
	return r.feature.Doc.WaivedRow(fingerprint)
}

// pluralRows is the word for a count of rows: one row, two rows.
func pluralRows(n int) string {
	if n == 1 {
		return "row"
	}
	return "rows"
}

// strictReview is the one predicate shared by review and verification: the
// explicit flag always refuses, and the project's switch refuses unless this run
// names --no-review.
func (r *runner) strictReview() bool {
	return r.opts.RequireReview || (r.opts.ReviewMode && !r.opts.NoReview)
}

// reviewSource names where the requirement came from, in the same words
// status uses for the file: the flag for this run first -the project's own
// rule is required iff --require-review || (mode on && !--no-review)-, then
// the file the caller read into ReviewMode, whose on is only true when
// odd/review.toml declares it. An off the caller read is told apart by the
// file's presence: declared off is a decision, absence is the adopted
// project's default. A read that fails names neither story and says off.
func (r *runner) reviewSource() string {
	switch {
	case r.opts.RequireReview:
		return "--require-review"
	case r.opts.NoReview:
		return "--no-review"
	}
	// A caller that resolved the switch names its layer, and the layer -
	// clone, global, project or default -is the story, not the project
	// file alone: under resolution the file may have said the opposite
	// (0495).
	if r.opts.ReviewModeSource != "" {
		mode := reviewdomain.ModeOff
		if r.opts.ReviewMode {
			mode = reviewdomain.ModeOn
		}
		return reviewapp.ModeSourcePhrase(r.opts.ReviewModeSource, mode)
	}
	if r.opts.ReviewMode {
		return reviewdomain.ModeSource(reviewdomain.ModeOn, true)
	}
	if r.files != nil {
		path := filepath.Join(r.opts.Dir, filepath.FromSlash(reviewdomain.ModePath))
		if exists, err := r.files.Exists(path); err == nil {
			return reviewdomain.ModeSource(reviewdomain.ModeOff, exists)
		}
	}
	return "off"
}

// reviewAbsenceLine names an off that came from nowhere: the file that would
// decide the mode does not exist, so the shipped default -not a human's
// declaration- is what left this tree unreviewed, and the ready report says so
// in the same words status uses (0473). A declared off prints nothing: the
// human chose it, and repeating a decision back would turn it into noise. The
// line is a ready-close line only, never the hook's note. The file is asked of
// r.files, never the disk directly, so the message lane reads the index the
// same way reviewSource does.
func (r *runner) reviewAbsenceLine() string {
	if r.opts.ReviewMode || r.opts.RequireReview || r.opts.NoReview {
		return ""
	}
	// A resolved off is a layer's decision -clone, global or project- never
	// an absence to narrate: the missing project file decided nothing here
	// (0495).
	if r.opts.ReviewModeSource != "" {
		return ""
	}
	if _, closed, waived, known := featureReview(r.feature); known && closed && waived {
		return ""
	}
	if r.files == nil {
		return ""
	}
	path := filepath.Join(r.opts.Dir, filepath.FromSlash(reviewdomain.ModePath))
	exists, err := r.files.Exists(path)
	if err != nil || exists {
		return ""
	}
	return "review: off (" + reviewdomain.ModeSource(reviewdomain.ModeOff, false) + ")"
}

// softened turns a review refusal into a note only when neither the explicit flag
// nor the project's review mode asks for a refusal. A causal finding still blocks
// whenever the review gate evaluates it; --no-review bypasses the mode for one run.
func (r *runner) softened(result *Result) *Result {
	if result == nil || r.strictReview() {
		return result
	}
	if result.Reason == ReasonReviewChanges {
		return result
	}
	note := result.Message
	if next := strings.TrimSpace(result.Next); next != "" {
		note += "; " + next
	}
	r.reviewNote = note
	return nil
}

// theCloseOwes reports whether this tree is the one that closes the feature. Two
// things ask for the verdict: code, whenever it appears; and the documents that
// marked the last step done. A release note written after the close is paperwork:
// the verdict it would ask for already judged the same code.
func (r *runner) theCloseOwes(feature *tasks.Document) (bool, *Result) {
	required, _, _, problem := r.requiredLenses()
	if problem != nil {
		return false, problem
	}
	judged, hasJudged := r.lastVerdictTree(feature)

	if len(required) > 0 {
		// Code after the close is a change nobody reviewed: the gate stays on,
		// unless the only bytes that moved are gofmt's own output.
		if !hasJudged {
			return true, nil
		}
		paperwork, problem := r.paperwork(judged)
		if problem != nil {
			return false, problem
		}
		if paperwork {
			return false, nil
		}
		return true, nil
	}

	// The feature's own diff decides, and it is the diff a verdict would judge: from
	// the document's base to the tree that stands. A feature that only wrote documents
	// asks for no lens, so there is nothing to judge and the close is ready - the twin
	// 0096 gave the proof, asked of the same classifier the review uses. Measuring the
	// closing tree alone would answer "no code" about a feature that wrote plenty: that
	// tree only marks the last step.
	passive, problem := r.featurePassive(feature)
	if problem != nil {
		return false, problem
	}
	if passive {
		return false, nil
	}

	// The anchor is the verdict that judged the close: the store names the bytes a
	// review judged, so what arrived after them is the question. The candidate cannot
	// answer it - it is measured against HEAD, and a committed change has already
	// disappeared from it, which is how a local check answered "ready" for a tree CI
	// would block.
	if !hasJudged {
		// No verdict judged this feature's diff, and the diff carries code: this tree
		// owes the verdict. A tree after a close that judged the code is paperwork,
		// and `lastVerdictTree` above is what says so.
		return true, nil
	}

	work, problem := r.worktree()
	if problem != nil {
		return false, problem
	}
	paths, err := r.git.Between(r.opts.Dir, judged, work.tree)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read what changed since the verdict of %s: %s; check git and run odachi check again",
			judged, oneLine(err.Error())))
		return false, &problem
	}
	if len(paths) == 0 {
		// An empty delta means the verdict names this exact tree, not that the feature
		// became passive: validate that verdict against the feature diff.
		return true, nil
	}
	// A delta of documents or of gofmt's own output is paperwork: the verdict judged
	// the same code, and the bytes gofmt rewrites cannot change what it does.
	paperwork, problem := r.paperwork(judged)
	if problem != nil {
		return false, problem
	}
	return !paperwork, nil
}

// paperwork reports whether this tree differs from the judged bytes only in ways a
// suite cannot see: the documents, and -when the verdict it reuses still approves-
// the bytes gofmt itself writes. The review's classifier decides the first; the
// second needs the bytes, so it lives here. A formatting delta that reused a verdict
// asking for changes would answer a row with whitespace, and the row is the human's.
func (r *runner) paperwork(judged string) (bool, *Result) {
	work, problem := r.worktree()
	if problem != nil {
		return false, problem
	}
	paths, err := r.git.Between(r.opts.Dir, judged, work.tree)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read what changed since %s: %s; check git and run odachi check again", judged, oneLine(err.Error())))
		return false, &problem
	}
	if len(paths) == 0 {
		// The verdict names this exact tree. That is not paperwork: the caller has to
		// validate the verdict it already holds, blockers included.
		return false, nil
	}
	if reviewdomain.Classify(paths) == reviewdomain.Passive && !reviewdomain.ShippedText(paths) {
		return true, nil
	}
	formatting, problem := r.formattingOnly(judged, paths)
	if problem != nil || !formatting {
		return false, problem
	}
	approved, problem := r.judgedApproves(judged)
	if problem != nil {
		return false, problem
	}
	return approved, nil
}

// judgedApproves reads the verdict filed for tree and reports whether it approved
// those bytes. A verdict that asks for changes keeps asking: paperwork may reuse an
// approval, never an open decision, and nothing here re-derives a field the review
// already wrote.
// judgedApproves reports whether the gate itself would approve the verdict filed
// for tree: its rows after the exact-tree check dismissals, the waivers the document
// records and the refutations beside it. A formatting delta reuses an approval, and
// the stored string is not one: a verdict is never rewritten, so its rows are
// settled out of band.
func (r *runner) judgedApproves(tree string) (bool, *Result) {
	rel, err := reviewdomain.Path(tree)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; check the git tree and run odachi check again")
		return false, &problem
	}
	data, err := r.files.Read(filepath.Join(r.opts.Store, filepath.FromSlash(rel)))
	if err != nil {
		// A verdict the store cannot read is not an approval; the gate's review row
		// names the missing record when the close owes one.
		return false, nil
	}
	verdict, err := reviewdomain.Parse(data)
	if err != nil {
		return false, nil
	}
	verdict, problem := r.effectiveReviewVerdict(tree, verdict)
	if problem != nil {
		return false, problem
	}
	if strings.TrimSpace(verdict.Verdict) == reviewdomain.ChangesRequested && len(verdict.Findings) == 0 {
		// A verdict that asks for changes with no row under it is still a decision.
		return false, nil
	}
	// A pending approval is not authority here either. The formatting delta
	// reuses an approval, and an approval nobody acknowledged is not one the
	// exact-tree gate would count - the reuse must not be looser than the gate
	// it stands in for. The exit named is the review of this tree, never the
	// ack: --ack reads only this worktree's verdict, and the approval was filed
	// under the tree the delta was measured from, so its token cannot be burned
	// from here.
	if verdict.Verdict == reviewdomain.Approved && verdict.Pending() {
		return false, pendingAckRefusal(verdict, "odachi review",
			"why: that approval is filed under "+tree+", and --ack reads only this worktree's tree: run odachi review to judge this tree, then ack the token the stored verdict prints")
	}
	evidence := reviewdomain.CitationEvidence{Tree: tree, Diff: r.refutationDiff(tree)}
	// A refutation written before schema 13 carries no diff of its own, and the
	// prompt that would validate it may be pruned: its citation cannot be re-read, so
	// it lends no vote. Reading the file with empty evidence would call a valid
	// answer unreadable, which is a diagnosis this gate cannot support.
	var answers reviewdomain.Answers
	if strings.TrimSpace(evidence.Diff) != "" {
		var problem *Result
		answers, problem = r.refutationsAt(tree, verdict, evidence)
		if problem != nil {
			return false, problem
		}
	}
	for _, row := range reviewdomain.BlockingAllAfter(verdict.Findings, answers, evidence) {
		if strings.TrimSpace(row.Check) == "" && r.waivedRow(reviewdomain.Fingerprint(row)) {
			continue
		}
		return false, nil
	}
	return true, nil
}

// pendingAckRefusal is the one refusal for an approval that waits for its
// acknowledgement. exit is the command that actually unblocks it - the ack when
// the verdict is filed under this worktree's tree, a fresh review when it is not
// - and why is the last line, the reason in one sentence. Both gates that can
// count a stored approval answer a pending one the same way.
func pendingAckRefusal(verdict reviewdomain.Verdict, exit, why string) *Result {
	if exit == "" {
		exit = verdict.AckCommand()
	}
	if exit == "" {
		// A record with no token cannot be sealed: send the human to the verb
		// that shows the file instead of printing a command with a hole in it.
		exit = "odachi review --show"
	}
	message := "the review of this tree is approved but pending acknowledgement: run " + exit
	return &Result{
		Code:    int(gate.NeedsDecision),
		Reason:  ReasonReviewPendingAck,
		Message: message,
		Next:    exit,
		Lines:   []string{message, "next: " + exit, why},
	}
}

// refutationDiff answers the diff a refutation filed for tree carried: the answer
// holds the evidence it judged, which is what validates its citation once the prompt
// the store pruned is gone.
func (r *runner) refutationDiff(tree string) string {
	for _, round := range reviewdomain.Rounds() {
		rel, err := reviewdomain.RefutationPath(tree, round)
		if err != nil {
			return ""
		}
		data, err := r.files.Read(filepath.Join(r.opts.Store, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		parsed, err := reviewdomain.ParseRefutation(data)
		if err != nil || strings.TrimSpace(parsed.Tree) != tree {
			continue
		}
		if diff := strings.TrimSpace(parsed.Evidence); diff != "" {
			return parsed.Evidence
		}
	}
	return ""
}

// formattingOnly reports whether every path that is not a document is a Go file
// whose current bytes are exactly what gofmt makes of the bytes the judged tree
// carries. Comparing gofmt's output is what keeps the rule honest: whitespace
// stripped by hand would call two different string literals the same.
func (r *runner) formattingOnly(judged string, paths []string) (bool, *Result) {
	if len(paths) == 0 {
		return false, nil
	}
	for _, changed := range paths {
		if reviewdomain.Classify([]string{changed}) == reviewdomain.Passive && !reviewdomain.ShippedText([]string{changed}) {
			continue
		}
		if !strings.HasSuffix(changed, ".go") {
			return false, nil
		}
		before, ok, err := r.git.FileAt(r.opts.Dir, judged, changed)
		if err != nil {
			problem := blocked(fmt.Sprintf("could not read %s at %s: %s; check git and run odachi check again", changed, judged, oneLine(err.Error())))
			return false, &problem
		}
		if !ok {
			// A file the judged tree did not carry is new, and gofmt cannot have made it.
			return false, nil
		}
		after, err := r.files.Read(filepath.Join(r.opts.Dir, filepath.FromSlash(changed)))
		if err != nil {
			return false, nil
		}
		formatted, err := format.Source(before)
		if err != nil || !bytes.Equal(formatted, after) {
			return false, nil
		}
	}
	return true, nil
}

// lastVerdictTree names the bytes this feature's review judged. Preference
// order (0488): this feature's own verdict first -the newest verdict whose
// tree is the tree of a commit in the feature range AND whose repaired
// base covers the feature base, its correction chain tip when several
// qualify- and only then the newest verdict whose base covers the
// feature, the fallback that stood until now. The feature's own verdict
// may predate the sealing fix and store the literal base "HEAD": read
// today that names the closing commit and covers nothing, which sent the
// search to an older feature's verdict and named its tree in the closing
// refusal; repaired to the epoch its tree judged, a first-step verdict's
// base is the feature base itself and covers (the reporter's case), while
// a later step's verdict repairs inside the feature and qualifies for
// neither preference nor fallback (0488 F1). Membership in the range asks
// git once for the whole range (CommitTrees), never once per record
// (0376).
//
// "Newest" is when the store wrote the file, the same fact `clean` and
// `NewestTrees` order the store by. It is not the `at` the answer declares: a
// reviewer that writes a date where a time was expected once beat the correction
// it had just produced, and the gate went back to a tree it already judged. Two
// files written in the same instant tie-break on the tree, so the answer never
// depends on the order the directory was listed in.
func (r *runner) lastVerdictTree(feature *tasks.Document) (string, bool) {
	base, _, _, known := featureReview(feature)
	if !known || base == "" {
		return "", false
	}

	names, err := r.files.List(r.storeFile(reviewdomain.Dir))
	if err != nil {
		return "", false
	}

	// The store is read newest first. Asking git about every record cost a
	// process per verdict -24.6 seconds of a 29 second check on a 206 record
	// store- and the commit hook pays the check more than once (0376):
	// reading and parsing the records is the store's own clock, and git is
	// asked once for the range and then only about a base that must cover.
	// Ordering by the store's own clock keeps the answer independent of the
	// directory's listing order, and the tree breaks an instant the way it
	// always did.
	type stamped struct {
		name string
		at   time.Time
	}
	candidates := make([]stamped, 0, len(names))
	for _, name := range names {
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		// A file the store cannot date is skipped, the way one it cannot parse is:
		// an unreadable record is not evidence of when the answer arrived.
		at, err := r.files.ModTime(r.storeFile(reviewdomain.Dir + "/" + name))
		if err != nil {
			continue
		}
		candidates = append(candidates, stamped{name: name, at: at})
	}
	slices.SortFunc(candidates, func(a, b stamped) int {
		if c := b.at.Compare(a.at); c != 0 {
			return c
		}
		return cmp.Compare(b.name, a.name)
	})

	verdicts := make([]reviewdomain.Verdict, 0, len(candidates))
	for _, candidate := range candidates {
		data, err := r.files.Read(r.storeFile(reviewdomain.Dir + "/" + candidate.name))
		if err != nil {
			continue
		}
		// A scope record, a dismissal or a refused answer is not a verdict: the strict
		// parser is what tells them apart, and one it cannot read is not evidence.
		verdict, err := reviewdomain.Parse(data)
		if err != nil || strings.TrimSpace(verdict.Tree) == "" {
			continue
		}
		verdicts = append(verdicts, verdict)
	}

	if tree, ok := r.featureVerdictTree(verdicts, base); ok {
		return tree, true
	}
	for _, verdict := range verdicts {
		// A verdict that judged from this base or an earlier one speaks for the
		// feature: the wider diff contains it (0268). A later base began inside the
		// feature and never saw its start.
		if !r.verdictBaseCovers(verdict, base) {
			continue
		}
		return verdict.Tree, true
	}
	return "", false
}

// featureVerdictTree answers the tree of this feature's own verdict: the
// newest verdict, newest first as the store wrote them, whose tree a
// commit in the feature range carries AND whose repaired base covers the
// feature base -the same predicate the fallback uses. Both halves are the
// preference (0488 F1): a pre-fix verdict sealed "HEAD" from a later step
// commit repairs to a parent inside the feature, and a correction of it
// would seal that inside-feature base and be refused at close again, so
// suggesting it would print a --since that cannot clear the refusal it
// came from. When a step verdict and its correction both qualify, the
// chain tip wins -the verdict nobody corrects- because the correction is
// the last word on those bytes, even if the store's clock wrote the step
// verdict after it. A range git cannot read, or in-feature verdicts that
// none cover, answers nothing here: the covering fallback below still
// speaks for the feature, and when nothing covers there is no suggestion
// to print (0488).
func (r *runner) featureVerdictTree(verdicts []reviewdomain.Verdict, base string) (string, bool) {
	trees, err := r.git.CommitTrees(r.opts.Dir, base)
	if err != nil {
		return "", false
	}
	inFeature := make(map[string]bool, len(trees))
	for _, tree := range trees {
		if tree = strings.TrimSpace(tree); tree != "" {
			inFeature[tree] = true
		}
	}
	if len(inFeature) == 0 {
		return "", false
	}

	// Only a verdict that is both in the range and covering qualifies:
	// membership alone would suggest a verdict whose repaired base began
	// inside the feature, and seeming to close still loops (0488 F1).
	qualifies := func(verdict reviewdomain.Verdict) bool {
		return inFeature[strings.TrimSpace(verdict.Tree)] && r.verdictBaseCovers(verdict, base)
	}

	corrected := make(map[string]bool)
	newest := ""
	for _, verdict := range verdicts {
		if !qualifies(verdict) {
			continue
		}
		if newest == "" {
			newest = strings.TrimSpace(verdict.Tree)
		}
		if settles := strings.TrimSpace(verdict.Corrects); settles != "" {
			corrected[settles] = true
		}
	}
	if newest == "" {
		return "", false
	}
	for _, verdict := range verdicts {
		if tree := strings.TrimSpace(verdict.Tree); qualifies(verdict) && !corrected[tree] {
			return tree, true
		}
	}
	return newest, true
}

// verdictBaseCovers reports whether a stored verdict judged from the
// feature's base or an earlier one, repairing a symbolic stored base to
// the epoch its tree judged first (0488): a pre-fix verdict sealed the
// literal "HEAD", and covering asked of today's HEAD -the closing commit,
// inside the feature- the wrong question. The repair is the port's
// RepairedBase, the same one review's correction lane seals through; a
// base no commit can be named for covers nothing, and the empty tree a
// root anchor repairs to covers every range there is.
func (r *runner) verdictBaseCovers(verdict reviewdomain.Verdict, base string) bool {
	// One repair per stored base per run: the suggestion asks this predicate
	// in its membership loop, again in its tip loop, and sometimes in a
	// second pass entirely -each answer identical, each repair a history
	// walk for a symbolic base (0376's cost class, 0488 correction F1).
	key := strings.TrimSpace(verdict.Tree) + "|" + strings.TrimSpace(verdict.Base) + "|" + strings.TrimSpace(base)
	if covers, asked := r.coversCache[key]; asked {
		return covers
	}
	covers := r.verdictBaseCoversUncached(verdict, base)
	if r.coversCache == nil {
		r.coversCache = make(map[string]bool)
	}
	r.coversCache[key] = covers
	return covers
}

func (r *runner) verdictBaseCoversUncached(verdict reviewdomain.Verdict, base string) bool {
	repaired, ok := r.git.RepairedBase(r.opts.Dir, verdict.Tree, verdict.Base)
	if !ok {
		return false
	}
	if r.git.IsEmptyTree(r.opts.Dir, repaired) {
		return true
	}
	return r.baseCovers(repaired, base)
}

// featurePassive asks the review's classifier about the diff this feature merges:
// from the document's base to the tree that stands. It is the same function the
// review asks, so the gate and the tool cannot answer differently about whether a
// candidate deserves a verdict.
func (r *runner) featurePassive(feature *tasks.Document) (bool, *Result) {
	base, _, _, known := featureReview(feature)
	if !known || base == "" {
		return false, nil
	}
	work, problem := r.worktree()
	if problem != nil {
		return false, problem
	}
	paths, err := r.git.Between(r.opts.Dir, base, work.tree)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read what changed since %s: %s; check git and run odachi check again",
			base, oneLine(err.Error())))
		return false, &problem
	}
	return reviewdomain.Classify(paths) == reviewdomain.Passive, nil
}

// closedBefore says whether the document at HEAD already carried the close: the
// tree that closed a feature is the tree that owes its evidence, and the trees
// after it are paperwork. A document that was not at HEAD yet was closed here, and
// a document git cannot read is not paperwork either: the lane never opens on a
// question the tool could not answer.
func (r *runner) closedBefore(feature *tasks.Document) (bool, *Result) {
	return r.closedAtRevision(feature, "HEAD")
}

// closedAtRevision answers whether the document at rev already carried every
// step done. It is how a documents-only delta learns whether the proof or
// verdict it would reuse judged the closed tree.
func (r *runner) closedAtRevision(feature *tasks.Document, rev string) (bool, *Result) {
	before, ok, err := r.git.FileAt(r.opts.Dir, rev, feature.Rel)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read %s at %s: %s; check git and run odachi check again", feature.Rel, rev, oneLine(err.Error())))
		return false, &problem
	}
	if !ok {
		return false, nil
	}
	done, total := taskdoc.Parse(string(before)).Progress()
	return total > 0 && done == total, nil
}

// featureReview reads the feature's review state from its document: the base its
// diff starts from, whether every step is done, and whether the document is the
// one that can be reviewed once at all.
func featureReview(feature *tasks.Document) (base string, closed, waived, known bool) {
	if feature == nil {
		return "", false, false, false
	}
	base = strings.TrimSpace(feature.Doc.Base)
	done, total := feature.Doc.Progress()
	if base == "" {
		return "", false, false, false
	}
	// A document with no steps yet is open too: the plan lands before the work,
	// the same rule the proof follows above. Without it the plan commit -which
	// writes the fence, ordinary code on purpose because it is a human decision-
	// is a stranger, and check asks it for the verdict of a tree nobody built.
	if total == 0 {
		return base, false, feature.Doc.ReviewWaived, true
	}
	return base, done == total, feature.Doc.ReviewWaived, true
}

// ReviewOwed is the project-mode review question, exported so a report tells the
// truth the gate tells instead of its own version of it: whether this tree owes a
// verdict, and the base that review must name when it does. It writes nothing and
// starts nothing.
func ReviewOwed(opts Options, files Files, git Git) (bool, string, error) {
	// The question is about the tree that stands. A caller that names no base gets
	// HEAD, the default `odachi check` uses: an empty base means "compare against
	// nothing" for the fence, and here it would turn every file into code.
	if strings.TrimSpace(opts.Base) == "" {
		opts.Base = "HEAD"
	}

	r := &runner{opts: opts, files: files, git: git}

	feature, problem := r.currentFeature()
	if problem != nil {
		return false, "", errors.New(problem.Message)
	}

	// The same questions reviewGate asks, in the same order. Sharing the
	// answers is the point: two callers deriving them would drift.
	base, closed, waived, known := featureReview(feature)

	// A waived feature owes no verdict: the human decided it lands without one,
	// and the report says so instead of inventing a review.
	if known && closed && waived {
		return false, "", nil
	}

	if !opts.RequireReview {
		if !opts.ReviewMode {
			return false, "", nil
		}
		if known && !closed {
			return false, "", nil
		}
		if known && closed {
			owed, problem := r.theCloseOwes(feature)
			if problem != nil {
				return false, "", errors.New(problem.Message)
			}
			if !owed {
				return false, "", nil
			}
			return true, base, nil
		}
	}
	if known && closed {
		return true, base, nil
	}

	required, _, _, problem := r.requiredLenses()
	if problem != nil {
		return false, "", errors.New(problem.Message)
	}
	return len(required) > 0, "", nil
}

// effectiveReviewVerdict is the gate's read-side authority for stored verdicts.
// Verdict-embedded dismissals are always stripped; only a readable sidecar for
// this exact tree can retire a check. A missing sidecar is no judgment, while an
// unreadable one blocks instead of being mistaken for absence.
func (r *runner) effectiveReviewVerdict(tree string, verdict reviewdomain.Verdict) (reviewdomain.Verdict, *Result) {
	hasCheck := false
	for _, finding := range verdict.Findings {
		if strings.TrimSpace(finding.Check) != "" {
			hasCheck = true
			break
		}
	}

	var human reviewdomain.Dismissals
	if hasCheck {
		rel, err := reviewdomain.DismissedPath(tree)
		if err != nil {
			problem := unreadableCheckDismissals(verdict.Findings, rel, oneLine(err.Error()))
			return reviewdomain.Verdict{}, &problem
		}
		path := filepath.Join(r.opts.Store, filepath.FromSlash(rel))
		exists, err := r.files.Exists(path)
		if err != nil {
			problem := unreadableCheckDismissals(verdict.Findings, rel, "could not ask whether it exists: "+oneLine(err.Error()))
			return reviewdomain.Verdict{}, &problem
		}
		if exists {
			data, err := r.files.Read(path)
			if err != nil {
				problem := unreadableCheckDismissals(verdict.Findings, rel, oneLine(err.Error()))
				return reviewdomain.Verdict{}, &problem
			}
			human, err = reviewdomain.ParseDismissals(data)
			if err != nil {
				problem := unreadableCheckDismissals(verdict.Findings, rel, oneLine(err.Error()))
				return reviewdomain.Verdict{}, &problem
			}
		}
	}
	return reviewdomain.EffectiveVerdict(verdict, human), nil
}

// unreadableCheckDismissals keeps the gate closed when the only human authority
// for a deterministic row cannot be read. It uses the existing changes-requested
// reason: the rows remain standing, and the sidecar is the artifact to repair.
func unreadableCheckDismissals(findings []reviewdomain.Finding, rel, detail string) Result {
	message := fmt.Sprintf("this tree's check dismissals cannot be read (%s): %s; deterministic check rows remain blocking", rel, detail)
	for _, finding := range findings {
		if check := strings.TrimSpace(finding.Check); check != "" {
			message += ": check:" + check
			break
		}
	}
	return Result{
		Code:    int(gate.NeedsDecision),
		Reason:  ReasonReviewChanges,
		Message: message,
		Next:    "odachi review --show",
		Lines:   []string{message, "next: odachi review --show"},
	}
}

// requireReview is the design gate: a stored verdict for THIS tree, one that
// covers every lens the candidate requires, and no causal BLOCKER, CRITICAL or
// incomplete declared check left standing after the exact-tree human sidecar for
// check rows and refutations for reviewer rows are taken into account.
//
// The lenses come first because they answer whether this candidate asks for a
// review at all. A documentation-only candidate has nothing for a specialist lens
// to look at, so requiring a verdict would be ceremony, not evidence. A closed
// feature is the exception: its closing tree only carries the document, its own
// lenses are none, and it still owes the verdict that judged the feature's diff -
// base is that diff's base, and the verdict has to name it.
//
// It writes nothing. The store's ignore file is created by the verbs that produce
// a verdict, so a tree with no verdict has no store to prepare either.
func (r *runner) requireReview(base string) *Result {
	required, changed, diff, problem := r.reviewEvidence(base)
	if problem != nil {
		return problem
	}
	// The risk a commit declared asks for its lens, on top of what the paths ask for
	// and never instead of it. A change that asks for no lens at all -documents
	// only- keeps asking nothing: the declaration says what the change can hurt, and
	// a document is not where a lens looks (0301).
	risks := r.declaredRisks(base)
	if len(required) > 0 {
		required = reviewdomain.Add(required, reviewdomain.LensesForRisk(risks))
	}
	next := r.nextReviewCmd(baseFlag(base))

	rel, err := reviewdomain.Path(r.tree)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; check the git tree and run odachi check again")
		return &problem
	}

	if len(required) == 0 && base == "" {
		exists, existErr := r.files.Exists(filepath.Join(r.opts.Store, filepath.FromSlash(rel)))
		if existErr != nil {
			problem := blocked("could not ask whether the verdict for this tree exists: " + oneLine(existErr.Error()) + "; check the permissions and run odachi check again")
			return &problem
		}
		if !exists {
			return nil
		}
		// A verdict already stored for this tree is still judged against the
		// feature's own diff: a documents-only candidate asks for no lens of its
		// own, but an open feature carries the base its review judges. A partial
		// verdict must not pass because the tree stopped moving.
		if featureBase, _, _, known := featureReview(r.feature); known && featureBase != "" {
			featureRequired, featureChanged, featureDiff, featureProblem := r.reviewEvidence(featureBase)
			if featureProblem != nil {
				return featureProblem
			}
			featureRisks := r.declaredRisks(featureBase)
			required = reviewdomain.Add(featureRequired, reviewdomain.LensesForRisk(featureRisks))
			risks = featureRisks
			changed, diff = featureChanged, featureDiff
		}
	}

	data, err := r.files.Read(filepath.Join(r.opts.Store, filepath.FromSlash(rel)))
	if err != nil {
		// The blocked line names the source that required the verdict -the
		// file that declares the mode on, or this run's flag- so a born
		// project and an adopted one are told apart at the gate itself. The
		// next: line below is unchanged: naming the source never replaces
		// the command that answers it.
		source := r.reviewSource()
		message := "no review for this tree (review mode: " + source + ")"
		problem := Result{
			Code:    int(gate.NeedsDecision),
			Reason:  ReasonReviewMissing,
			Message: message,
			Next:    next,
			Lines:   []string{message, "next: " + next},
		}
		if base != "" {
			problem.Message = "the feature is closed and its tree has no verdict (review mode: " + source + ")"
			problem.Lines = []string{
				problem.Message,
				"next: " + next,
				"why: the closing commit only carries the document; the verdict judges the diff the feature merges",
				"staged tree or fix: run the review above on this staged tree, seal it with odachi review --ack <token>, then commit - the commit hook judges the staged tree",
			}
		}
		// A tree without a verdict may be a correction of one that has it: the
		// store keeps the predecessor, this run knows the feature's base, and the
		// command that pays for the delta is one line away instead of a hash the
		// human has to go looking for.
		if predecessor, ok := r.lastVerdictTree(r.feature); ok && predecessor != r.tree {
			problem.Lines = append(problem.Lines, "or correct it: "+r.nextReviewCmd("--since "+predecessor))
		}
		return &problem
	}

	verdict, err := reviewdomain.Parse(data)
	if err != nil {
		problem := Result{
			Code:   int(gate.NeedsDecision),
			Reason: ReasonReviewMissing,
			Message: fmt.Sprintf("this tree's review cannot be read (%s): %s; write it again with odachi review --attach <file>",
				r.storeFile(rel), oneLine(err.Error())),
			Next: next,
		}
		problem.Lines = []string{problem.Message, "next: odachi review --attach <file>"}
		return &problem
	}
	verdict, problem = r.effectiveReviewVerdict(r.tree, verdict)
	if problem != nil {
		return problem
	}

	// A closed feature owes the verdict of its own diff. A base earlier than the
	// feature's judged that diff and more, so it answers the question this tree
	// asks; a base after the feature's start never saw its beginning, and accepting
	// it would make the base decoration (0268).
	if base != "" && !r.baseCovers(verdict.Base, base) {
		message := fmt.Sprintf("the review of this tree judged another diff (base %q): the feature starts at %s", strings.TrimSpace(verdict.Base), base)
		problem := Result{
			Code:    int(gate.NeedsDecision),
			Reason:  ReasonReviewMissing,
			Message: message,
			Next:    next,
			Lines: []string{
				message,
				"next: " + next,
				"why: a verdict describes the bytes it judged; the closing commit is not the feature",
			},
		}
		return &problem
	}

	// A pending approval is not authority: the token lives in the file and only
	// the exact ack seals it. The gate names that command instead of counting
	// the verdict, and a verdict without the record is final, so the legacy
	// store passes exactly as it did.
	if verdict.Verdict == reviewdomain.Approved && verdict.Pending() {
		return pendingAckRefusal(verdict, "", "why: a stored token is not authority until it is acknowledged, and the store is the only source of it")
	}

	// Identity before coverage: a lens judged by the model that produced the proof
	// is the tree approving itself. Both names are declarations, and the comparison
	// is of the model, not of its setting: the same name at another effort is the
	// same judge. It is a warning, not a refusal: odd/review.toml names the judge,
	// and a project that names one model has said so on purpose (0380).
	if lenses := selfJudgedLenses(r.proofModel, verdict, required); len(lenses) > 0 {
		proofShown := strings.TrimSpace(r.proofModel)
		detail := "(" + proofShown + ")"
		if verdictShown := verdictModelFor(verdict, lenses[0]); !strings.EqualFold(verdictShown, proofShown) {
			detail = fmt.Sprintf("(the proof ran %s; the verdict names %s)", proofShown, verdictShown)
		}
		r.reviewNote = fmt.Sprintf("warning: the review of %s was written by the model that produced the proof %s: a second reading, not a second opinion; name another model in odd/review.toml when you want evidence instead",
			strings.Join(lenses, ", "), detail)
	}

	// Silence is not an identity. The gate compares two declarations, so a verdict
	// that names no model would pass it by saying less - the cheapest way around a
	// rule - and the tree would be approved by nobody in particular.
	if lenses := unattributedLenses(r.proofModel, verdict, required); len(lenses) > 0 {
		message := fmt.Sprintf("the review of %s (%s) does not say who judged it, and the proof names %s: a verdict that names no model cannot be compared with the tree's builder",
			strings.Join(lenses, ", "), r.storeFile(rel), strings.TrimSpace(r.proofModel))
		problem := Result{
			Code:    int(gate.NeedsDecision),
			Reason:  ReasonReviewUnattributed,
			Message: message,
			Next:    "odachi review --model <provider/model>",
			Lines: []string{
				message,
				"next: odachi review --model <provider/model>",
				"or record the decision that there is no second model: odachi start --waive-review",
				"why: an identity nobody declared is an identity nobody can check",
			},
		}
		return &problem
	}

	if missing := verdict.Missing(required); len(missing) > 0 {
		problem := r.lensMissing(missing, r.storeFile(rel), base)
		return &problem
	}
	evidence := reviewdomain.CitationEvidence{Tree: r.tree, Diff: diff}
	answers, problem := r.refutationsAt(r.tree, verdict, evidence)
	if problem != nil {
		return problem
	}

	// Every row the review stands behind has to be answered: a verdict can carry
	// more than one, and a waiver answers exactly one. Answering the first row and
	// stopping would hide the rest behind it.
	blockingRows := reviewdomain.BlockingAllAfter(verdict.Findings, answers, evidence)
	if len(blockingRows) > 0 {
		open := make([]reviewdomain.Finding, 0, len(blockingRows))
		waived := make([]string, 0, len(blockingRows))
		for _, row := range blockingRows {
			fingerprint := reviewdomain.Fingerprint(row)
			// A task-document waiver answers reviewer findings. Deterministic
			// check rows have one human authority: this exact tree's sidecar,
			// already applied by effectiveReviewVerdict above.
			if strings.TrimSpace(row.Check) == "" && r.waivedRow(fingerprint) {
				waived = append(waived, fingerprint)
				continue
			}
			open = append(open, row)
		}
		if len(open) == 0 {
			// The decision is the human's and it is written down: the close goes
			// through, and the line keeps saying both halves, because a waiver
			// that hides what it answered is the silent gate with a signature.
			r.reviewNote = "the review asked for changes and the human waived " +
				pluralRows(len(waived)) + " " + strings.Join(waived, ", ") +
				": " + oneLine(reviewFinding(blockingRows[0]))
			return nil
		}

		finding := open[0]
		message := "the review asks for changes: " + oneLine(reviewFinding(finding))
		if len(open) > 1 {
			message += fmt.Sprintf(" (and %d more %s that block)", len(open)-1, pluralRows(len(open)-1))
		}
		if len(waived) > 0 {
			message += "; waived: " + strings.Join(waived, ", ")
		}
		next := "odachi review waive --row " + reviewdomain.Fingerprint(finding) + ` --because "<why the tree ships with this row open>"`
		if check := strings.TrimSpace(finding.Check); check != "" {
			next = "odachi review --dismiss check:" + check + ` --because "<why this tool row is a false positive>"`
		}
		problem := Result{
			Code:    int(gate.NeedsDecision),
			Reason:  ReasonReviewChanges,
			Message: message,
			Next:    next,
			Lines: []string{
				message,
				"next: odachi review --show",
				next,
				"why: a row the review stands behind is a decision, and the decision is the human's to write down",
			},
		}
		if votes := blockVote(verdict.Findings, answers, finding, evidence); votes != "" {
			problem.Lines = append([]string{message, votes}, problem.Lines[1:]...)
		}
		return &problem
	}

	// The verdict's own sentence, when there is no row the gate can act on: a verdict
	// that was attached says changes_requested and carries no finding, and a ready
	// tree beside that file is the gate contradicting what it just read. A row that
	// exists keeps the rule above -refuted, waived or blocking-, because a sentence
	// with an argument under it has already been answered (0292, 0319).
	if verdict.Verdict == reviewdomain.ChangesRequested && len(verdict.Findings) == 0 {
		message := "the review asks for changes: the verdict says so, and no row blocks"
		next := `odachi review waive --because "<why the tree ships with this verdict open>"`
		problem := Result{
			Code:    int(gate.NeedsDecision),
			Reason:  ReasonReviewChanges,
			Message: message,
			Next:    next,
			Lines: []string{
				message,
				"next: odachi review --show",
				next,
				"why: a verdict that asks for changes is a decision, and the decision is the human's to write down",
			},
		}
		return &problem
	}

	// Coverage is per row: every changed file whose bytes git can measure owes
	// one current answer per lens its path class requires. A receipt that
	// describes other bytes is a file that changed since the verdict — its
	// answer is dead, and the gate names the gap instead of reusing it.
	blobs, problem := r.currentBlobs(changed)
	if problem != nil {
		return problem
	}
	need := reviewdomain.NeedWith(changed, diff, risks)
	for path, blob := range blobs {
		if blob == "" {
			delete(need, path)
		}
	}
	if gaps := verdict.Uncovered(need, blobs); len(gaps) > 0 {
		problem := r.coverageMissing(verdict, gaps, r.storeFile(rel), base)
		return &problem
	}

	// The verdict satisfied the gate: the ready report names the source that
	// required it, the same source the blocked line would have named.
	r.reviewSourceLine = "review: satisfied (" + r.reviewSource() + ")"
	return nil
}

// documentsOnlyVerification answers whether a record in the store judged a tree this
// one differs from only by documents, and names that tree when it did.
//
// The commit trees of the feature are what can answer it: `odachi verify` signs the
// worktree it read, that worktree becomes the tree of the commit after it, and a
// later change that moved documents alone leaves the code it judged untouched. The
// store alone cannot be asked -a record older than the store's newest ones would be
// skipped by any bound- and the document's mark cannot either, because the mark
// changes the tree it would compare against (0382).
func (r *runner) documentsOnlyVerification() (found bool, refuted []string, note string) {
	trees, err := r.git.CommitTrees(r.opts.Dir, r.featureBase)
	if err != nil {
		return false, nil, ""
	}

	for _, tree := range trees {
		tree = strings.TrimSpace(tree)
		if tree == "" || tree == r.tree {
			continue
		}
		paths, err := r.git.Between(r.opts.Dir, tree, r.tree)
		if err != nil || len(paths) == 0 {
			continue
		}
		// The classifier is the review's own, so the two gates cannot disagree about
		// what a candidate is, and shipped text still owes the verifier who read it.
		// A delta of gofmt's own output is the same code, so the record speaks too.
		formatting := false
		if reviewdomain.Classify(paths) != reviewdomain.Passive || reviewdomain.ShippedText(paths) {
			var problem *Result
			formatting, problem = r.formattingOnly(tree, paths)
			if problem != nil || !formatting {
				continue
			}
		}
		verdict, notes, ok := r.verificationFor(tree)
		if !ok {
			continue
		}
		switch verdict {
		case verifydomain.Refuted:
			// The bytes are the same code, so a refutation speaks here too: paperwork
			// never turns a refusal into an approval.
			if len(notes) == 0 {
				return true, []string{"the verifier said the requirement does not hold and wrote no note"}, ""
			}
			return true, notes, ""
		case verifydomain.Verified:
			if formatting {
				return true, nil, "the verification is for tree " + tree + ", and since then only its formatting moved"
			}
			return true, nil, "the verification is for tree " + tree + ", and since then only documents moved"
		}
	}
	return false, nil, ""
}

// verificationFor reads the record of another tree and reports the verdict it carries,
// when it is readable and covers that tree.
func (r *runner) verificationFor(tree string) (string, []string, bool) {
	rel, err := verifydomain.Path(tree)
	if err != nil {
		return "", nil, false
	}
	data, err := r.files.Read(filepath.Join(r.opts.Store, filepath.FromSlash(rel)))
	if err != nil {
		return "", nil, false
	}
	record, err := verifydomain.Parse(data)
	if err != nil || record.Validate() != nil || !record.Covers(tree) {
		return "", nil, false
	}
	return record.Verdict, record.Notes, true
}

// storeFile names a path inside the store as the file a human can delete: the
// absolute path, with forward slashes so a message reads the same on every
// platform. `odachi check` may run from anywhere, so a project-relative spelling
// would not be runnable.
func (r *runner) storeFile(rel string) string {
	return filepath.ToSlash(filepath.Join(r.opts.Store, filepath.FromSlash(rel)))
}

// baseCovers reports whether a verdict judged the diff this feature asks about:
// the same base, or an earlier one, whose diff contains the feature's whole. A
// base after the feature's start begins inside it and never saw its beginning,
// which is the one case the field exists for. A repository that cannot answer is
// "no": a verdict nobody can place is not evidence (0268).
func (r *runner) baseCovers(judged, start string) bool {
	if sameCommit(r.git, r.opts.Dir, judged, start) {
		return true
	}
	older, newer := strings.TrimSpace(judged), strings.TrimSpace(start)
	if older == "" || newer == "" {
		return false
	}
	covered, err := r.git.Ancestor(r.opts.Dir, older, newer)
	if err != nil {
		return false
	}
	return covered
}

// sameCommit reports whether two spellings name the same commit. A base is a
// commit, not a text: `6aeb877` and its forty characters describe the same diff,
// and comparing the strings made a paid review unusable the day the flag was
// typed short. What cannot be resolved is not accepted: a receipt that names an
// unreadable ref answers nothing.
func sameCommit(git Git, root, judged, start string) bool {
	judged = strings.TrimSpace(judged)
	start = strings.TrimSpace(start)
	if judged == start {
		return true
	}
	if judged == "" || start == "" {
		return false
	}
	left, err := git.Resolve(root, judged)
	if err != nil {
		return false
	}
	right, err := git.Resolve(root, start)
	if err != nil {
		return false
	}
	return left == right
}

// riskMessages is the one read of the declarations: every commit since the
// feature's base, plus the current commit-msg message before that commit exists.
// If the current file is unreadable, readable history is returned with the error
// so lens discovery can use known declarations while declaration validation blocks.
func (r *runner) riskMessages(base string) ([]string, error) {
	var messages []string
	if base != "" {
		var err error
		messages, err = r.git.Messages(r.opts.Dir, base)
		if err != nil {
			return nil, fmt.Errorf("could not read commit messages since %s: %w", base, err)
		}
	}
	if r.opts.Message != "" {
		data, err := r.files.Read(explicitPath(r.opts.Dir, r.opts.Message))
		if err != nil {
			return messages, fmt.Errorf("could not read the commit message %s: %w", r.opts.Message, err)
		}
		messages = append(messages, string(data))
	}
	return messages, nil
}

// declaredRisks is what the commits of the range and the current commit-msg
// message declared about their blast radius. Readable history still answers when
// the current hook file is unreadable; malformed declarations ask for no lens. The
// names come from the one helper review reads too, so both verbs select from the
// same declaration.
func (r *runner) declaredRisks(base string) []string {
	messages, _ := r.riskMessages(base)
	return change.NamedRisks(messages)
}

// riskProblem refuses every invalid declaration on a strict, closed,
// non-passive feature. A passive feature asks no risk question; without a feature
// base the current candidate is the unit, the same fallback per-tree review uses.
// An empty range has no commit to declare a risk and none to amend, so the
// question waits instead of refusing a project that could not have written the
// line yet (0451).
func (r *runner) riskProblem(feature *tasks.Document) []string {
	if feature == nil || !r.strictReview() || !documentClosed(feature) {
		return nil
	}

	if _, _, _, known := featureReview(feature); known {
		if passive, problem := r.featurePassive(feature); problem == nil && passive {
			return nil
		}
	} else if work, problem := r.worktree(); problem == nil && reviewdomain.Classify(work.paths) == reviewdomain.Passive {
		return nil
	}

	base := strings.TrimSpace(feature.Doc.Base)
	messages, readErr := r.riskMessages(base)
	// An empty range never refuses: amending a commit that is not in it would
	// clear nothing, because the gate reads no commits without a base. The
	// commit-msg hook enforces the line on the commit that carries it (0451).
	if len(messages) == 0 && readErr == nil {
		return nil
	}
	risk, parseErr := change.ParseRisk(messages)
	if readErr != nil && (parseErr != nil || !risk.Declared) {
		return []string{oneLine(readErr.Error())}
	}
	if parseErr != nil {
		return []string{"the commits' " + change.RiskKey + " line cannot be read: " + oneLine(parseErr.Error())}
	}
	if !risk.Declared {
		return []string{"no commit declares a " + change.RiskKey + " line"}
	}

	var problems []string
	if readErr != nil {
		problems = append(problems, oneLine(readErr.Error()))
	}
	if risk.NoneWithoutReason || (len(risk.Named) == 0 && strings.TrimSpace(risk.NoneReason) == "") {
		problems = append(problems, "Risk: none has no written reason: use Risk: none - <reason>")
	}
	for _, name := range risk.Named {
		if _, known := reviewdomain.LensForRisk(name); !known {
			problems = append(problems, fmt.Sprintf("unknown risk %q in the commits' %s line", name, change.RiskKey))
		}
	}
	return problems
}

// reviewEvidence is the candidate a verdict has to judge. A closed feature reads
// its whole diff from the document's base; a per-tree review keeps using the
// current candidate. Lenses, missing rows and content receipts all share it.
func (r *runner) reviewEvidence(base string) ([]string, []string, string, *Result) {
	var paths []string
	var diff string
	if base == "" {
		work, problem := r.worktree()
		if problem != nil {
			return nil, nil, "", problem
		}
		paths, diff = work.paths, work.diff
	} else {
		var err error
		_, paths, diff, err = r.candidate(r.opts.Dir, base)
		if err != nil {
			return nil, nil, "", r.candidateReadProblem(base, err)
		}
	}
	return reviewdomain.Lenses(reviewdomain.Assess(paths, diff)), paths, diff, nil
}

// requiredLenses is the lens set the current candidate asks for, with the paths
// and diff it was read from.
func (r *runner) requiredLenses() ([]string, []string, string, *Result) {
	return r.reviewEvidence("")
}

// verifierOwed answers whether this close owes an independent verifier, and names
// the risks that asked for it: a declared risk the table accepts, on a feature
// whose own diff is one a lens would read. The question is the feature's, not the
// closing candidate's: a close that only marks the last step and writes the note
// carries documents, and asking the candidate would let a feature whose code was
// committed step by step close without ever being asked (0318). A risk asks for a
// verifier the way it asks for a lens -only when the feature's own diff is one a
// lens would read-.
//
// Both the record and the slice are asked of this one answer, so a feature can
// never owe a slice without owing the verifier that makes the slice matter (0331).
func (r *runner) verifierOwed(feature *tasks.Document) (asking []string, owed bool) {
	for _, name := range r.declaredRisks(feature.Doc.Base) {
		if reviewdomain.AsksForVerifier(name) {
			asking = append(asking, name)
		}
	}
	if len(asking) == 0 {
		return nil, false
	}
	if passive, problem := r.featurePassive(feature); problem != nil || passive {
		return asking, false
	}
	return asking, true
}

// sliceContext prints the size of the candidate beside the size its plan wrote.
// It is the number a human reads to know how big the work was, and it refuses
// nothing: a line count never measured what a verifier can finish or what a
// reviewer can read whole, and those two have their own limits (0374).
func (r *runner) sliceContext(feature *tasks.Document, owed bool) string {
	if !owed {
		return ""
	}
	lines, expected, ok := r.sliceSize(feature)
	if !ok {
		return ""
	}
	return sliceText(lines, expected)
}

// verification is what an independent verifier left about this tree, or the reason
// the close should ask for it (0315). It reads the answer verifierOwed already
// gave, so the slice and the record cannot disagree about which close owes one. The
// record is read from the clone's store under the tree's name, so a record of
// another tree answers nothing here.
//
// found says the store holds a file under this tree's name. It is the question the
// slice must not answer: a record that exists and speaks for another tree, or one
// nobody can parse, has its own row and its own door, and `odachi start` resolves
// neither. A probe that cannot answer is not evidence of absence either -the close
// keeps the row that names the record instead of paying a slice for one nobody
// looked at- (0331).
//
// The two ways a probe cannot answer -the tree's name cannot address a record, and
// the existence question came back as an error- are the same answer, and it is the
// same one: found, so no slice. Answering them in opposite directions is how a store
// nobody can read fired the number while a tree nobody could name kept the row; and
// silence about the store is the second half of the defect, which storeNote carries
// (0332).
func (r *runner) verification(asking []string, owed bool) (missing, refuted []string, found bool) {
	if !owed {
		return nil, nil, false
	}

	rel, err := verifydomain.Path(r.tree)
	if err != nil {
		r.storeNote = "the store could not be looked at, so this tree's verification was not read: " + oneLine(err.Error()) + "; check the store's permissions"
		return asking, nil, true
	}
	path := filepath.Join(r.opts.Store, filepath.FromSlash(rel))
	exists, err := r.files.Exists(path)
	if err != nil {
		r.storeNote = "the store could not be looked at, so this tree's verification was not read: " + oneLine(err.Error()) + "; check the store's permissions"
		return asking, nil, true
	}
	if !exists {
		// A record written for a tree this one differs from only by documents still
		// speaks for the same code: the proof and the verdict already read that delta
		// as paperwork, and the verifier was the only row asking again (0382).
		if found, refuted, note := r.documentsOnlyVerification(); found {
			if len(refuted) > 0 {
				return nil, refuted, true
			}
			r.paperworkVerifyNote = note
			return nil, nil, true
		}
		return asking, nil, false
	}
	data, err := r.files.Read(path)
	if err != nil {
		return asking, nil, true
	}
	record, err := verifydomain.Parse(data)
	if err == nil {
		err = record.Validate()
	}
	if err != nil {
		// The file is there and is not a verification. Calling it missing would send
		// the human to produce what already exists, so the sentence names the file
		// and the reason, and the fix is to write it again.
		return []string{fmt.Sprintf("the record %s cannot be read: %s", r.storeFile(rel), oneLine(err.Error()))}, nil, true
	}
	if !record.Covers(r.tree) {
		return asking, nil, true
	}
	if record.Verdict == verifydomain.Refuted {
		if len(record.Notes) == 0 {
			return nil, []string{"the verifier said the requirement does not hold and wrote no note"}, true
		}
		return nil, record.Notes, true
	}
	return nil, nil, true
}

// currentBlobs measures the receipt each changed path earns now. A path the
// port answers "" for is not in the candidate — a deletion owes no coverage. A
// real git failure is reported, never swallowed: the measurement is what makes a
// receipt a receipt.
func (r *runner) currentBlobs(paths []string) (map[string]string, *Result) {
	blobs := make(map[string]string, len(paths))
	for _, path := range paths {
		blob, err := r.blobHash(r.opts.Dir, path)
		if err != nil {
			problem := blocked(fmt.Sprintf("could not measure the blob of %s: %s; fix git and run odachi check again", path, oneLine(err.Error())))
			return nil, &problem
		}
		blobs[path] = blob
	}
	return blobs, nil
}

// coverageMissing is the block for a verdict whose rows do not answer coverage:
// stale receipts, missing rows, or — for a verdict written before content
// receipts — nothing computable at all. The store cannot be rewritten, so the
// message names the file the human must delete and the command that replaces it;
// the gate never deletes anything itself.
func (r *runner) coverageMissing(verdict reviewdomain.Verdict, gaps []reviewdomain.Gap, rel, base string) Result {
	next := r.nextReviewCmd(baseFlag(base))

	// A verdict written before content receipts owes the diagnosis of its
	// format, not of its rows: an approval the tool cannot prove is an approval
	// it must not use.
	receipted := len(verdict.Passes) > 0
	for _, finding := range verdict.Findings {
		if strings.TrimSpace(finding.Blob) != "" {
			receipted = true
			break
		}
	}

	var message string
	if !receipted {
		message = fmt.Sprintf("this tree's review was written before content receipts (%s): it cannot serve coverage", rel)
	} else {
		gap := gaps[0]
		message = fmt.Sprintf("the review of this tree has no current answer for %s under the %s lens (%s)", gap.Path, gap.Lens, rel)
	}
	return Result{
		Code:    int(gate.NeedsDecision),
		Reason:  ReasonReviewCoverage,
		Message: message,
		Next:    next,
		Lines: []string{
			message,
			"a verdict is not rewritten: delete " + rel + " and run " + next,
			"next: " + next,
		},
	}
}

// refutations reads every refuter's answer filed beside this tree's verdict. A
// tree with none is the normal case and is not an error; a file that cannot be
// read is, because silence would let a broken artifact look like an approval.
func (r *runner) refutationsAt(tree string, verdict reviewdomain.Verdict, evidence reviewdomain.CitationEvidence) (reviewdomain.Answers, *Result) {
	var answers reviewdomain.Answers

	for _, round := range reviewdomain.Rounds() {
		rel, err := reviewdomain.RefutationPath(tree, round)
		if err != nil {
			break
		}

		// An absent answer is the normal state; a store that cannot answer is not.
		// Reading a missing file as "nobody answered" would let a permissions
		// problem hide a witness the gate should be counting.
		exists, err := r.files.Exists(filepath.Join(r.opts.Store, filepath.FromSlash(rel)))
		if err != nil {
			return nil, unreadableRefutation(verdict, rel, "could not ask whether it exists: "+oneLine(err.Error()))
		}
		if !exists {
			continue
		}

		data, err := r.files.Read(filepath.Join(r.opts.Store, filepath.FromSlash(rel)))
		if err != nil {
			return nil, unreadableRefutation(verdict, rel, oneLine(err.Error()))
		}

		parsed, err := reviewdomain.ParseRefutation(data)
		if err != nil {
			return nil, unreadableRefutation(verdict, rel, oneLine(err.Error()))
		}
		if strings.TrimSpace(parsed.Tree) != tree {
			return nil, unreadableRefutation(verdict, rel, fmt.Sprintf("it names tree %s, not %s", parsed.Tree, tree))
		}
		for _, result := range parsed.CitationResults(verdict.Findings, evidence) {
			if result.Status != reviewdomain.CitationValid {
				return nil, unreadableRefutation(verdict, rel, oneLine(result.Reason))
			}
		}
		answers = append(answers, parsed)
	}
	return answers, nil
}

// unreadableRefutation is the refusal for one witness the gate cannot read: the
// file, the error, and the finding that keeps blocking while it is unread. A
// refutation nobody can read never lifts a block, and silence about it would look
// like an approval.
func unreadableRefutation(verdict reviewdomain.Verdict, rel, detail string) *Result {
	findingLine := ""
	if finding, blocking := reviewdomain.Blocking(verdict.Findings); blocking {
		findingLine = "; the finding " + reviewFinding(finding) + " is still blocking"
	}
	message := fmt.Sprintf("this tree's refutation cannot be read (%s): %s%s", rel, detail, findingLine)
	problem := Result{
		Code:    int(gate.NeedsDecision),
		Reason:  ReasonReviewRefutedUnreadable,
		Message: message,
		Next:    "odachi review --show",
		Lines:   []string{message, "next: odachi review --show"},
	}
	return &problem
}

// blockVote says how many witnesses the blocking finding has and how many its
// class needs. Empty when nobody answered: a block nobody voted on has nothing to
// count, and saying "0 of 1" would read like a decision that was taken.
func blockVote(findings []reviewdomain.Finding, answers reviewdomain.Answers, finding reviewdomain.Finding, evidence reviewdomain.CitationEvidence) string {
	index := reviewdomain.IndexOf(findings, finding)
	if index < 0 {
		return ""
	}
	id := reviewdomain.FindingIDs(findings)[index]
	votes := answers.RefutedBy(id, finding, evidence)
	if votes == 0 {
		return ""
	}
	return fmt.Sprintf("%s has %d of the %d cited refutations it needs (%s finding)",
		id, votes, reviewdomain.RequiredWitnesses(finding), finding.EvidenceClass())
}

// lensMissing is the block for a verdict that does not cover a required lens.
// The store cannot be rewritten, so the message says which file to remove and
// which command produces a new verdict; the gate never deletes anything itself.
func (r *runner) lensMissing(missing []string, rel, base string) Result {
	message := fmt.Sprintf("missing the %s lens in this tree's review (%s)", missing[0], rel)
	lensExtra := "--lens " + strings.Join(missing, ",")
	if flag := baseFlag(base); flag != "" {
		lensExtra = flag + " " + lensExtra
	}
	resume := r.nextReviewCmd(lensExtra)
	return Result{
		Code:    int(gate.NeedsDecision),
		Reason:  ReasonReviewLensMissing,
		Message: message,
		Next:    resume,
		Lines: []string{
			message,
			"keep the verdict the store holds and resume the missing lens with " + resume,
			"next: " + resume,
		},
	}
}

// verdictModelFor is the model a verdict names for one lens, with the same
// precedence the identity gate uses: the lens entry, then the single model.
func verdictModelFor(verdict reviewdomain.Verdict, lens string) string {
	if model := strings.TrimSpace(verdict.Models[strings.ToLower(strings.TrimSpace(lens))]); model != "" {
		return model
	}
	return strings.TrimSpace(verdict.Model)
}

// selfJudgedLenses is the required lenses this verdict judged with the model that
// produced the proof, in the gate's order. A lens answers with its own model when
// the project assigned one, and with the verdict's single model otherwise.
//
// Two unknowns are not a match: an old proof, a verdict written by a human or a
// lens the command did not name has no model, and calling that a self-review
// would block every project that ran the gate before the field existed. The
// comparison is of the model, not of its setting: case and the #variant are both
// spellings of the same judge, and a variant is an effort, not a second opinion.
func selfJudgedLenses(proofModel string, verdict reviewdomain.Verdict, required []string) []string {
	proofModel = strings.TrimSpace(proofModel)
	if proofModel == "" {
		return nil
	}

	var lenses []string
	for _, lens := range required {
		name := strings.ToLower(strings.TrimSpace(lens))
		// Only a lens this verdict answered can be self-judged: an uncovered one
		// is the coverage gate's business, and naming it here would hide the gap
		// behind an identity refusal.
		if !answered(verdict.Lenses, name) {
			continue
		}
		model := verdictModelFor(verdict, name)
		if model != "" && reviewdomain.ModelIdentity(model) == reviewdomain.ModelIdentity(proofModel) {
			lenses = append(lenses, name)
		}
	}
	return lenses
}

// unattributedLenses is the required lenses this verdict answered while naming no
// model, on a tree whose proof names one. It is the mirror of selfJudgedLenses: one
// compares what both sides declare, and this one refuses the case where a side
// declares nothing at all.
func unattributedLenses(proofModel string, verdict reviewdomain.Verdict, required []string) []string {
	proofModel = strings.TrimSpace(proofModel)
	if proofModel == "" {
		return nil
	}

	var lenses []string
	for _, lens := range required {
		name := strings.ToLower(strings.TrimSpace(lens))
		if !answered(verdict.Lenses, name) {
			continue
		}
		model := strings.TrimSpace(verdict.Models[name])
		if model == "" {
			model = strings.TrimSpace(verdict.Model)
		}
		if model == "" {
			lenses = append(lenses, name)
		}
	}
	return lenses
}

// answered reports whether the verdict covers this lens.
func answered(lenses []string, name string) bool {
	for _, lens := range lenses {
		if strings.EqualFold(strings.TrimSpace(lens), name) {
			return true
		}
	}
	return false
}

// reviewFinding is the one finding a human has to read first, in one line: where
// it is, how bad it is, and the evidence.
func reviewFinding(finding reviewdomain.Finding) string {
	where := finding.Path
	if check := strings.TrimSpace(finding.Check); check != "" {
		where = "check:" + check
	} else if finding.Line > 0 {
		where = fmt.Sprintf("%s:%d", finding.Path, finding.Line)
	}
	return where + " " + string(finding.Severity) + " " + finding.Why
}

// pathNote names paths in one line, capped so a block stays readable: the human
// needs to recognize what moved, not to read a manifest.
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

// addedNote names what the diff adds and still keeps the gate ready: the new
// files, capped, and the dependency files that changed. It is a note, never a
// block: the gate cannot know the requirement, only report the scaffolding.
func (r *runner) addedNote() string {
	if r.work == nil {
		return ""
	}
	files := newFiles(r.work.diff)
	deps := dependencyPaths(r.work.paths)
	if len(files) == 0 && len(deps) == 0 {
		return ""
	}
	// The plan and the evidence are paperwork, not scaffolding: every feature adds
	// its task doc, and a note that always fires is a note nobody reads.
	scaffolding := make([]string, 0, len(files))
	for _, file := range files {
		if !paperworkPath(file) {
			scaffolding = append(scaffolding, file)
		}
	}
	files = scaffolding
	if len(files) == 0 && len(deps) == 0 {
		return ""
	}

	parts := make([]string, 0, 2)
	if len(files) > 0 {
		word := "files"
		if len(files) == 1 {
			word = "file"
		}
		parts = append(parts, fmt.Sprintf("adds %d new %s: %s", len(files), word, pathNote(files)))
	}
	if len(deps) > 0 {
		parts = append(parts, "dependency files changed: "+pathNote(deps))
	}
	return strings.Join(parts, "; ") + "; name the reason in the PR; why: the gate names the scaffolding but cannot know the requirement, so the reason goes with the commit or PR that adds the files"
}

// verdictNote names the tree the verdict judged, beside the proof. At a close the
// proof is for one tree and the verdict for another on purpose -the trees after
// the close only move documents-, and a reader who cannot tell them apart believes
// the tag itself was reviewed. It says nothing for an open feature or a close with
// no verdict: a silence here is not a claim.
func (r *runner) verdictNote() string {
	if r.feature == nil {
		return ""
	}
	if _, closed, _, known := featureReview(r.feature); !known || !closed {
		return ""
	}
	tree, ok := r.lastVerdictTree(r.feature)
	if !ok {
		return ""
	}
	return "verdict: " + tree
}

// riskNote contrasts what the review measures with what the commits declare: a
// full change needs an explicit answer, and an unknown risk or bare none is not
// one. A known named risk or a written none reason keeps the note silent.
func (r *runner) riskNote() string {
	if r.feature == nil {
		return ""
	}
	base, _, _, known := featureReview(r.feature)
	if !known || base == "" {
		return ""
	}
	work, problem := r.worktree()
	if problem != nil {
		return ""
	}
	// The same paths and the same classifier the gate already asks whether this
	// change owes a review: the note and the gate cannot disagree about the class.
	paths, err := r.git.Between(r.opts.Dir, base, work.tree)
	if err != nil || reviewdomain.Classify(paths) != reviewdomain.Full {
		return ""
	}

	messages, err := r.riskMessages(base)
	if err != nil {
		return ""
	}
	contrast := "the review classifies this change as full (it touches " + pathNote(paths) + ")"
	risk, err := change.ParseRisk(messages)
	switch {
	case err != nil:
		return contrast + ", and the commits' " + change.RiskKey + " line cannot be read (" + oneLine(err.Error()) + ")"
	case risk.Declared && (risk.NoneWithoutReason || (len(risk.Named) == 0 && strings.TrimSpace(risk.NoneReason) == "")):
		return contrast + ", and the commits declare " + change.RiskKey + " none without a written reason: name the risk or use " + change.RiskKey + " none - <reason>"
	}
	var unknown []string
	for _, name := range risk.Named {
		if _, known := reviewdomain.LensForRisk(name); !known {
			unknown = append(unknown, fmt.Sprintf("%q", name))
		}
	}
	if len(unknown) > 0 {
		return contrast + ", and the commits declare unknown risk " + strings.Join(unknown, ", ") +
			": name a known risk or use " + change.RiskKey + " none - <reason>"
	}
	if len(risk.Named) > 0 || risk.Declared {
		return ""
	}
	return contrast + ", and no commit declares a " + change.RiskKey + " line: name the risk or say why it is none"
}

// newFiles reads the paths the diff adds: a file is new when its only side in
// the patch is `--- /dev/null`, followed by the `+++ b/<path>` line. The diff is
// the one the candidate read already produced, so the gate asks git once.
func newFiles(diff string) []string {
	added := []string{}
	previous := ""
	for _, line := range strings.Split(diff, "\n") {
		if strings.HasPrefix(line, "+++ b/") && previous == "--- /dev/null" {
			added = append(added, strings.TrimPrefix(line, "+++ b/"))
		}
		previous = line
	}
	return added
}

// dependencyFiles is the data: a manifest or lockfile whose change means a
// dependency moved. A project that uses another ecosystem adds its file here.
var dependencyFiles = map[string]bool{
	"go.mod":            true,
	"go.sum":            true,
	"package.json":      true,
	"package-lock.json": true,
	"pnpm-lock.yaml":    true,
	"yarn.lock":         true,
	"Cargo.toml":        true,
	"Cargo.lock":        true,
	"requirements.txt":  true,
	"pyproject.toml":    true,
	"poetry.lock":       true,
	"Gemfile":           true,
	"Gemfile.lock":      true,
}

// dependencyPaths filters the changed paths to the files in the list above.
func dependencyPaths(paths []string) []string {
	out := []string{}
	for _, changed := range paths {
		if dependencyFiles[path.Base(changed)] {
			out = append(out, changed)
		}
	}
	return out
}

// paperworkPath reports the paths the feature writes for itself: the plan and
// the proof. They are not the scaffolding the reviewer came to see.
func paperworkPath(changed string) bool {
	return strings.HasPrefix(changed, "odd/") || strings.HasPrefix(changed, "proof/")
}

// report turns the gate's verdict into the verb's result.
// openQuestions is what the gate only counts: the words the human is being asked.
// It answers nothing and writes nothing; it only makes the block readable.
func (r *runner) openQuestions(verdict gate.Result) []taskdoc.Question {
	if verdict.Reason != gate.ReasonOpenQuestion || r.feature == nil {
		return nil
	}
	return r.feature.Doc.OpenQuestions()
}

// report is the block the human reads: the message, what moved, and the command
// that unblocks it.
// unplannedRequirements names the requirements no step names, in the order the
// document declares them. A step that names an id the document does not declare is
// a plan for nothing; that is not this question, and check 12 already owns what a
// document says about itself.
func unplannedRequirements(doc taskdoc.TaskDoc) []string {
	planned := make(map[string]bool, len(doc.Steps))
	for _, step := range doc.Steps {
		planned[strings.ToUpper(strings.TrimSpace(step.Requirement))] = true
	}

	missing := []string{}
	for _, requirement := range doc.Requirements {
		if !planned[strings.ToUpper(strings.TrimSpace(requirement.ID))] {
			missing = append(missing, requirement.ID)
		}
	}
	return missing
}

// coverageNote names the requirements a closing proof does not declare. It is a
// note and never a block: the line is written by the agent that ran the command,
// so it is a claim a reviewer can read, not evidence the suite produced.
func coverageNote(doc taskdoc.TaskDoc, covers []string) string {
	claimed := make(map[string]bool, len(covers))
	for _, id := range covers {
		claimed[strings.ToUpper(strings.TrimSpace(id))] = true
	}

	missing := []string{}
	for _, requirement := range doc.Requirements {
		if !claimed[strings.ToUpper(strings.TrimSpace(requirement.ID))] {
			missing = append(missing, requirement.ID)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	return "the proof does not declare covering " + strings.Join(missing, ", ") + ": the line the proof carries is the agent's claim, not evidence the command produced"
}

// requirementIDs is what a run claims to cover: the requirements the current
// feature declares, in the order the document lists them. A project with no task
// document covers nothing, and the proof says so by leaving the line out.
func requirementIDs(feature *tasks.Document) []string {
	if feature == nil {
		return nil
	}
	ids := make([]string, 0, len(feature.Doc.Requirements))
	for _, requirement := range feature.Doc.Requirements {
		ids = append(ids, requirement.ID)
	}
	return ids
}

// quoteMismatches compares the sentence the brief carries for this feature with
// the requirements the task document quotes. Each result carries both sentences,
// because the fix is a copy and a reader sent to open two files to find out what
// to copy is doing the check's job (0314).
//
// A brief that cannot be read is not this check's problem: its absence is another
// reason's, and inventing a mismatch here would block a project for a file
// somebody is already being told to write.
func (r *runner) quoteMismatches(feature *tasks.Document) []string {
	if feature == nil || feature.Number == 0 {
		return nil
	}
	data, err := r.files.Read(filepath.Join(r.opts.Dir, briefFile))
	if err != nil {
		return nil
	}

	mismatches := quote.Compare(string(data), feature.Raw, fmt.Sprintf("%04d", feature.Number))
	out := make([]string, 0, len(mismatches))
	for _, mismatch := range mismatches {
		if strings.TrimSpace(mismatch.Brief) == "" {
			out = append(out, fmt.Sprintf("%s: the brief has no line for it and the task doc says %q", mismatch.ID, mismatch.Doc))
			continue
		}
		out = append(out, fmt.Sprintf("%s: the brief says %q and the task doc says %q", mismatch.ID, mismatch.Brief, mismatch.Doc))
	}
	return out
}

// undoRow judges the closing tree by taking the change away: it reverts the
// production files in a copy, runs the same command that just passed, and reads
// the result. Only a suite that stayed green blocks; a copy that did not build is
// a note, because a change that adds a symbol its tests call cannot be undone
// into a compiling tree (0052).
//
// The evidence is read before the row runs. A stored run for this tree answers
// every later check the same way, so the block is not a coincidence of the one
// invocation that had `--run`; and a close without the row owes it the way it
// owes the proof.
//
// The copy is a plain directory exported from the tree, not a worktree: a tree is
// not a commit, so git cannot check it out, and the worktree is never touched.
func (r *runner) undoRow(state *gate.State, feature *tasks.Document, proofPath string) {
	path := strings.TrimSuffix(proofPath, ".txt") + ".undone.txt"

	if stored, ok := r.storedUndo(path); ok {
		r.applyUndo(state, stored)
		return
	}

	// The row reverts a change and reads what the suite says. A tree that differs
	// from the one the row judged only by documents adds nothing to revert and
	// cannot flip a test, so this tree owes no second run; a miss still speaks,
	// because paperwork never turns a refusal into a pass (0385).
	if stored, ok := r.documentsOnlyUndo(path); ok {
		r.applyUndo(state, stored)
		r.noteUndoPaperwork(stored.Tree)
		return
	}

	// The row reads the change from HEAD, and a repository with no first commit
	// has none: the worktree already proved it by falling back to the empty tree
	// for that same HEAD. The cause belongs to the gate, because a next that
	// reruns the check would read the same missing commit (0453).
	base := strings.TrimSpace(feature.Doc.Base)
	if base == "" {
		base = strings.TrimSpace(r.opts.Base)
	}
	noFirstCommit := base == head && r.work != nil && r.work.noHead

	if r.opts.Run == "" {
		state.UndoMissing = true
		state.UndoNoCommit = noFirstCommit
		return
	}

	if noFirstCommit {
		state.UndoMissing = true
		state.UndoNoCommit = true
		r.undoNote = "could not be prepared: the repository has no first commit to read the change from"
		return
	}

	if base == "" {
		r.undoNote = "not attempted: the feature names no base"
		return
	}

	tree, paths, diff, err := r.candidate(r.opts.Dir, base)
	if err != nil {
		r.undoNote = "could not be prepared: " + oneLine(err.Error())
		return
	}
	if tree != r.tree {
		r.undoNote = "could not be prepared: the change read from its base is not this tree"
		return
	}

	revert := undone.Revertable(paths)
	if len(revert) == 0 {
		evidence := undone.Evidence{
			Tree:    tree,
			Command: r.opts.Run,
			Verdict: undone.NotOwed,
			Note:    "the change adds no production behavior",
		}
		r.writeUndo(path, evidence)
		r.applyUndo(state, evidence)
		return
	}

	dir, err := r.git.Archive(r.opts.Dir, tree)
	if err != nil {
		r.undoNote = "could not be prepared: " + oneLine(err.Error())
		return
	}
	defer func() { _ = r.git.Discard(dir) }()

	if err := r.git.PatchReverse(dir, diff, revert); err != nil {
		r.undoNote = "could not be prepared: the change did not apply in reverse: " + oneLine(err.Error())
		return
	}

	stdout, stderr, code, timedOut, err := r.shell.Run(dir, r.opts.Run, r.opts.TimeoutSeconds)
	if err != nil {
		r.undoNote = "could not be judged: the command did not run: " + oneLine(err.Error())
		return
	}

	evidence := undone.Evidence{Tree: tree, Command: r.opts.Run, Output: stdout + stderr}
	switch {
	case timedOut:
		evidence.Verdict = undone.Unknown
		evidence.Note = fmt.Sprintf("the command did not finish in %ds", r.opts.TimeoutSeconds)
	default:
		verdict, name := undone.Classify(code, evidence.Output, undone.AddedNames(diff))
		evidence.Verdict = verdict
		switch {
		case name != "":
			// The revert took a symbol away and the tests that stayed behind named
			// it: that is the evidence, and the note says which name it was (0300).
			evidence.Note = "the copy did not build, and it names " + name + ": the change's own tests notice the revert"
		case verdict == undone.Unknown:
			evidence.Note = "the copy did not build"
		}
	}

	r.writeUndo(path, evidence)
	r.applyUndo(state, evidence)
}

// storedUndo reads the evidence of a row already taken for this tree. A file for
// another tree is not this tree's answer, and a file this binary cannot read is
// read the same way: the close takes the row again instead of trusting it.
func (r *runner) storedUndo(path string) (undone.Evidence, bool) {
	stored, ok := r.undoEvidence(path)
	if !ok || stored.Tree != r.tree {
		return undone.Evidence{}, false
	}
	return stored, true
}

// undoEvidence reads the row the file holds, whoever tree it judged. The tree is the
// caller's question: one caller wants this tree's row, and another wants the row a
// documents-only delta may reuse (0385).
func (r *runner) undoEvidence(path string) (undone.Evidence, bool) {
	data, err := r.files.Read(path)
	if err != nil {
		return undone.Evidence{}, false
	}
	stored, err := undone.Parse(string(data))
	if err != nil {
		return undone.Evidence{}, false
	}
	return stored, true
}

// documentsOnlyUndo answers whether the row was taken for a tree this one differs
// from only by documents. The row is evidence keyed by the tree it reverted, so the
// feature's commit trees are what can name a candidate, and the review's own
// classifier decides what a documents-only delta is, so the two gates cannot
// disagree (0385).
func (r *runner) documentsOnlyUndo(path string) (undone.Evidence, bool) {
	stored, ok := r.undoEvidence(path)
	if !ok {
		return undone.Evidence{}, false
	}
	tree := strings.TrimSpace(stored.Tree)
	if tree == "" || tree == r.tree {
		return undone.Evidence{}, false
	}
	trees, err := r.git.CommitTrees(r.opts.Dir, r.featureBase)
	if err != nil || !slices.ContainsFunc(trees, func(t string) bool { return strings.TrimSpace(t) == tree }) {
		return undone.Evidence{}, false
	}
	paths, err := r.git.Between(r.opts.Dir, tree, r.tree)
	if err != nil || len(paths) == 0 {
		return undone.Evidence{}, false
	}
	if reviewdomain.Classify(paths) != reviewdomain.Passive || reviewdomain.ShippedText(paths) {
		return undone.Evidence{}, false
	}
	return stored, true
}

// noteUndoPaperwork adds why the row is another tree's, and keeps what the row said:
// a documents-only delta reuses the verdict, not its explanation.
func (r *runner) noteUndoPaperwork(tree string) {
	note := "the row is for tree " + strings.TrimSpace(tree) + ", and since then only documents moved"
	if strings.TrimSpace(r.undoNote) == "" {
		r.undoNote = note
		return
	}
	r.undoNote += "; " + note
}

// writeUndo keeps the row as evidence and names it when it could not be kept.
func (r *runner) writeUndo(path string, e undone.Evidence) {
	if err := r.files.Write(path, []byte(undone.Render(e))); err != nil {
		r.undoNote = "ran, and its evidence could not be written: " + oneLine(err.Error())
	}
}

// applyUndo turns a stored verdict into the gate's state and the close's words.
// An unknown verdict is a note and never a block: a copy that does not build says
// nothing about the tests (0052).
func (r *runner) applyUndo(state *gate.State, e undone.Evidence) {
	switch e.Verdict {
	case undone.Missed:
		state.UndoMissed = true
		state.UndoCommand = e.Command
	case undone.Unknown:
		r.undoNote = "could not be judged: " + e.Note
	case undone.NotOwed:
		r.undoNote = "not owed: " + cmp.Or(strings.TrimSpace(e.Note), "the change adds no production behavior") + "; why: there is no production file to revert, so the revert question does not apply and there is nothing to do"
	}
}

func (r *runner) report(verdict gate.Result, haveProof bool) Result {
	result := Result{
		Code:    int(verdict.Code),
		Reason:  verdict.Reason,
		Message: verdict.Message,
		Next:    verdict.Next,
	}

	if verdict.Code != gate.Ready {
		result.Lines = []string{verdict.Message}
		if line := r.fenceLine(); line != "" {
			result.Lines = append(result.Lines, line)
		}
		// The gate counts what blocks; the document knows the words. A block that
		// only counts sends the human to read a file to discover what they are
		// being asked, and to guess the command that answers it.
		questions := r.openQuestions(verdict)
		for _, question := range questions {
			result.Lines = append(result.Lines, fmt.Sprintf("%s · %q", question.ID, question.Text))
		}
		if r.staleNote != "" {
			result.Lines = append(result.Lines, "changed since the proof: "+r.staleNote)
		}
		if r.failedRel != "" {
			result.Lines = append(result.Lines, "output: "+r.failedRel)
		}
		// The proof run's slice warning rides even on a refusal (0492).
		if line := r.earlySliceLine(); line != "" {
			result.Lines = append(result.Lines, line)
		}
		// The printed continuation comes from the gate's typed transition, with
		// the plain Next as the fallback for a verdict that carries none (0348).
		verdictNext := cmp.Or(verdict.Transition.Command, verdict.Next)
		next := ProofNext(r.opts.Run, r.recordedCommand, verdictNext)
		if next != verdict.Next {
			result.Next = next
		}
		if len(questions) > 0 {
			next = fmt.Sprintf("odachi ask --answer \"<answer>\" --for %s", questions[0].ID)
			result.Next = next
		}
		// A block whose fix is not a command of this tool prints no next: line and
		// says the fix in its sentence: an empty continuation is the honest answer,
		// and "next: " with nothing after it is a dead end that looks like a door
		// (0384).
		if strings.TrimSpace(next) != "" {
			result.Lines = append(result.Lines, "next: "+next)
		}
		return result
	}

	result.Lines = []string{verdict.Message}
	if line := r.fenceLine(); line != "" {
		result.Lines = append(result.Lines, line)
	}
	if haveProof && r.proofRel != "" {
		result.Proof = r.proofRel
		result.Lines = append(result.Lines, "proof: "+r.proofRel)
	}
	// An empty proof is evidence with nothing in it: the command exited 0 and
	// proved nothing a reader can check. It is the tree's proof and the gate stays
	// ready, but the line says what the bytes do not.
	if haveProof && r.proofEmpty {
		result.Lines = append(result.Lines, "warning: the proof produced no output: a proof that says nothing is weak evidence; run a command that prints what it proved")
	}
	// The proof names one tree and the verdict judged another: at the close both
	// are printed, so a reader can tell which bytes were reviewed and which were
	// published instead of believing the tag itself was reviewed.
	if note := r.verdictNote(); note != "" {
		result.Lines = append(result.Lines, note)
	}
	// What the diff adds, for the reviewer: new files and dependency files, in
	// one line and without moving the verdict. The gate cannot know the
	// requirement, so it names the scaffolding and leaves the reason to the PR.
	if note := r.addedNote(); note != "" {
		result.Lines = append(result.Lines, note)
	}
	// What the commits claim against what the paths measure: the reviewer reads
	// the contrast at the close, and the note never moves the verdict.
	if note := r.riskNote(); note != "" {
		result.Lines = append(result.Lines, note)
	}
	// A ready tree the suite never ran on says so: the proof it keeps proved the
	// code, and a silent ready would be the kind of quiet this gate exists to avoid.
	if r.paperworkNote != "" {
		result.Lines = append(result.Lines, r.paperworkNote)
	}
	// The verifier's twin of that note: a record written for the tree the step
	// produced, still speaking for this one because only documents moved (0382).
	if r.paperworkVerifyNote != "" {
		result.Lines = append(result.Lines, r.paperworkVerifyNote)
	}
	// Two warnings are named once per tree (0489): the slice note below and
	// the self-judge warning further down. A kind this tree already printed
	// is omitted from the lines and the note alike, and a kind printed now
	// is recorded for the next run. With no store there is no memory and
	// both print every time, as they always did. The dedupe is decided
	// here, before either channel, so a ready run's lines and note -and
	// the JSON built from the lines- shrink together on a repeat.
	//
	// Recording follows delivery, and the printer decides it (ReportCheck,
	// handlers_review.go): the JSON branch prints its payload -lines
	// included- first, then a ready+quiet run is silent except its note,
	// and every other run prints its lines. Ready+quiet without JSON is
	// therefore the one shape whose lines nobody sees, and the only one
	// where a built slice note is not recorded as seen; a later plain run
	// prints it. Quiet and JSON change nothing about this run's result -
	// they are read here, and only here, as presentation bookkeeping. The
	// self-judge warning travels in the note every shape prints, so it
	// records in all of them. Suppression reads the loaded record either
	// way; only delivering differs.
	//
	// The load/record coupling: `seen` below is handed to
	// recordSeenWarnings whenever anything printed, and that function
	// reloads before merging if it is handed nil -never an empty-based
	// map over the store (warnings.go).
	selfJudge := isSelfJudgeNote(r.reviewNote)
	// One slice sentence per report: the close's context outranks the early warning.
	sliceLine := r.sliceNote
	if sliceLine == "" {
		sliceLine = r.sliceWarningNote
	}
	var seen seenWarnings
	if sliceLine != "" || selfJudge {
		seen = r.loadSeenWarnings()
	}
	var printed []string
	// delivered mirrors ReportCheck's branch order above: the slice note
	// rides in Lines, and Lines go undelivered only for ready+quiet
	// without JSON.
	delivered := verdict.Code != gate.Ready || !r.opts.Quiet || r.opts.JSON
	// The size of the candidate beside the size the plan wrote: context a human
	// reads, never a refusal (0374).
	if sliceLine != "" && !seen.has(r.tree, warningSliceSize) {
		result.Lines = append(result.Lines, sliceLine)
		if delivered {
			printed = append(printed, warningSliceSize)
		}
	}
	// A close whose proof does not declare a requirement says it out loud: the
	// promise is what a reviewer reads, and a silence would read as coverage.
	if r.coverNote != "" {
		result.Lines = append(result.Lines, r.coverNote)
	}
	// The exam the close did not pay, or the changed skills nobody can measure yet:
	// a line a reader acts on, not a block the switch is allowed to soften (0410).
	if r.examNote != "" {
		result.Lines = append(result.Lines, "exam: "+r.examNote)
	}
	// The row that reverts the change says what it could not judge, or that it
	// was not owed: a row that disappears without a word is the silence this gate
	// exists to avoid.
	if r.undoNote != "" {
		result.Lines = append(result.Lines, "undo: "+r.undoNote)
	}
	// The mutation row says what it could not judge, for the same reason: a row
	// that disappears without a word is a silence a reader fills with a guess.
	if r.mutateNote != "" {
		result.Lines = append(result.Lines, "mutation: "+r.mutateNote)
	}
	// A waived review is a decision, not a silence: the ready tree says so, or
	// the next reader believes a verdict was made and lost.
	if _, closed, waived, known := featureReview(r.feature); known && closed && waived {
		result.Lines = append(result.Lines, "review: waived by the human")
	}
	// An off by absence is named at the close, beside the waiver and the
	// satisfied line, so an adopted project can see that no file ever decided
	// (0473). It stays out of result.Note: the hook reads that channel on
	// every commit, and this line is read once, here.
	if line := r.reviewAbsenceLine(); line != "" {
		result.Lines = append(result.Lines, line)
	}
	// The close names the debt it leaves. The rows are the list a person reads
	// before choosing the next feature; a close that does not name them leaves the
	// reading to memory, and memory is what the file exists to replace.
	if note := r.debtNote(); note != "" {
		result.Lines = append(result.Lines, note)
	}
	if r.verifyNote != "" {
		result.Lines = append(result.Lines, "verify: "+r.verifyNote)
		if result.Note == "" {
			result.Note = "verify: " + r.verifyNote
		}
	}
	// What the review has to say and did not stop: the missing verdict of a close,
	// or why the one on file does not count. A ready tree says it out loud -the hook
	// is where a reminder is read- and keeps its exit code.
	if r.reviewNote != "" && (!selfJudge || !seen.has(r.tree, warningSelfJudge)) {
		result.Lines = append(result.Lines, r.reviewNote)
		result.Note = r.reviewNote
		if selfJudge {
			printed = append(printed, warningSelfJudge)
		}
	}
	if r.reviewSourceLine != "" {
		result.Lines = append(result.Lines, r.reviewSourceLine)
	}
	// A close names what the store grew and what cleaning it would free. The
	// numbers come from the verb that owns the policy, the line removes nothing,
	// and neither the answer nor the exit code depends on it.
	if _, closed, _, known := featureReview(r.feature); known && closed {
		if note := r.growthNote(); note != "" {
			result.Lines = append(result.Lines, note)
		}
	}
	// What this run delivered, the next run on this tree need not repeat. A
	// run that delivered nothing -blocked, already told- records nothing.
	r.recordSeenWarnings(seen, printed...)
	return result
}

// growthNote is the store's growth as its owner measures it, or the reason it
// could not be measured: a read that fails is not a store of zero bytes.
func (r *runner) growthNote() string {
	if r.opts.Growth == nil {
		return ""
	}
	growth, err := r.opts.Growth.Measure(r.opts.Store)
	if err != nil {
		return "store: could not be measured: " + oneLine(err.Error())
	}
	return "store: " + growth.Line()
}

// fenceLine names the ref the policy came from, when it is not the worktree's
// own copy. A green against a ref and a green against the worktree are two
// different claims, and the run that made the first one has to say where: the
// ref is what a human compares with the base CI builds from.
func (r *runner) fenceLine() string {
	if ref := strings.TrimSpace(r.opts.FenceFrom); ref != "" {
		return "fence: " + ref
	}
	return ""
}

// debtNote is the review debt this tree leaves, read from the file a person reads:
// the open rows of docs/review-debt.md, never a second copy of the list. It is a
// note and not a gate -a row never blocks, and a file that cannot be read says
// nothing instead of failing a ready tree-.
func (r *runner) debtNote() string {
	data, err := r.files.Read(filepath.Join(r.opts.Dir, "docs", "review-debt.md"))
	if err != nil {
		return ""
	}
	rows := openDebtRows(string(data))
	if len(rows) == 0 {
		return ""
	}
	return fmt.Sprintf("review debt: %d open row(s) in docs/review-debt.md: %s", len(rows), strings.Join(rows, "; "))
}

// openDebtRows reads the labels under "## Open" until the next section. The file
// writes one row per "- **<label>**", and everything else in the section is the
// prose that explains them.
func openDebtRows(text string) []string {
	var rows []string
	open := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			open = strings.EqualFold(trimmed, "## Open")
			continue
		}
		if !open || !strings.HasPrefix(trimmed, "- **") {
			continue
		}
		label := strings.TrimPrefix(trimmed, "- **")
		if end := strings.Index(label, "**"); end >= 0 {
			label = label[:end]
		}
		if label = strings.TrimSpace(label); label != "" {
			rows = append(rows, label)
		}
	}
	return rows
}

// proofPathFor names the proof of one feature: proof/NNNN-<slug>.txt, the same
// shape as the task document, so one feature has exactly one proof. Before the
// first feature the number is 0000 and the slug is stable, so --run and a later
// check still agree on the same file.
func proofPathFor(dir string, feature *tasks.Document) (path, rel string) {
	number, slug := noFeatureNumber, noFeatureSlug
	if feature != nil {
		number, slug = feature.Number, feature.Slug
	}

	name := fmt.Sprintf("%04d-%s.txt", number, slug)
	// A document-less change has no number to borrow: its proof is named after
	// the line it declared, so two changes cannot overwrite each other's evidence.
	if feature != nil && number == 0 {
		name = "change-" + slug + ".txt"
	}
	return filepath.Join(dir, proofDir, name), proofDir + "/" + name
}

// baseRef is the base the fence compares against: an empty --base means the
// empty tree, which is "compare against nothing".
func baseRef(base string) string {
	if strings.TrimSpace(base) == "" {
		return EmptyTree
	}
	return strings.TrimSpace(base)
}

// baseProblem says which base failed and how to fix it, in one line.
func baseProblem(base string, err error) string {
	return fmt.Sprintf("could not compare the fence against %q: %s; fix --base %q or drop the flag to compare against HEAD",
		base, oneLine(err.Error()), base)
}

// runCommand is the continuation that reruns the exact command.
func runCommand(command string) string {
	return `odachi check --run "` + strings.ReplaceAll(command, `"`, `\"`) + `"`
}

// withCheckLockNotice puts the lock's announcement in front of the run's own
// answer, the same way every other store-writing verb reports a stale takeover.
func withCheckLockNotice(result Result, notice string) Result {
	result.Lines = append([]string{notice}, result.Lines...)
	if result.Message == "" {
		result.Message = notice
		return result
	}
	result.Message = notice + " " + result.Message
	return result
}

// proofHint is the domain's continuation for a proof that is missing or stale.
const proofHint = `odachi check --run "<command>"`

// ProofNext is the continuation a report prints when a proof does not stand.
// The command to run again comes from this invocation's --run, or from the proof
// already on disk: the commit-msg hook calls check --message with no --run, and
// the file it reads still names the command that produced it. Either way the
// human is told to regenerate the proof, not to reuse one from a tree that no
// longer stands -the dead end that made the close fail three times (0344). When
// neither source names a command, the domain's hint stays byte for byte, and
// every other next command is never rewritten.
func ProofNext(run, recorded, next string) string {
	if next != proofHint {
		return next
	}
	if run == "" {
		run = recorded
	}
	if run == "" {
		return next
	}
	return runCommand(run)
}

// refused is the result for a proof file the tool will not guess about. The
// message names --run because that is the command that writes a proof the tool
// can trust.
func refused(shown, reason string) Result {
	message := fmt.Sprintf(`the proof %s is not valid: %s; run odachi check --run "<command>" so the tool writes it`, shown, reason)
	return Result{
		Code:    int(gate.NeedsWork),
		Reason:  gate.ReasonProofMissing,
		Message: message,
		Next:    `odachi check --run "<command>"`,
		Lines:   []string{message, `next: odachi check --run "<command>"`},
	}
}

// blocked is a result the agent can act on, with the one command that unblocks
// it already in the message. It carries no gate reason: nothing was evaluated,
// the project could not be read.
// blocked is a refusal whose fix is outside the tool: the message names it, and no
// next line is invented. A generic "run odachi check again" was the dead end 0383
// removes: the invocation that just refused cannot be the one that clears it, and a
// block with no exit is a defect, not rigor.
func blocked(message string) Result {
	return Result{
		Code:    int(gate.NeedsWork),
		Message: message,
		Lines:   []string{message},
	}
}

// explicitPath resolves a path the human typed. A relative one lives inside the
// project, so the command works the same from any directory.
func explicitPath(dir, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}

// oneLine keeps every message to a single line, whatever an adapter said.
func oneLine(message string) string {
	return oneline.Line(message)
}

// mutationRow proves a guard by breaking it (0297). The run names a file and a
// string; the string is taken out of a copy of the tree, the same command runs
// there, and the failure has to name what the run expected. A row already stored
// for this tree answers a later check the same way the proof does, so the block is
// not a coincidence of the invocation that had --run.
//
// The copy is the same plain directory the undo row exports: a tree is not a
// commit, and the worktree is never touched.
func (r *runner) mutationRow(state *gate.State, feature *tasks.Document, proofPath string) {
	file := strings.TrimSpace(r.opts.Mutate)
	if file == "" {
		return
	}
	path := strings.TrimSuffix(proofPath, ".txt") + ".mutated.txt"
	// The question this run asks, before anything else: the stored row is only an
	// answer to this same question, and the comparison below is what keeps a new
	// question from passing on old evidence (0297).
	asked := mutated.Evidence{
		Tree:     r.tree,
		Command:  r.opts.Run,
		File:     file,
		Removed:  r.opts.MutateRemove,
		Expected: r.opts.MutateExpect,
	}
	if stored, ok := r.storedMutation(path, asked); ok {
		r.applyMutation(state, stored)
		return
	}
	if r.opts.Run == "" {
		return
	}

	evidence := asked
	if strings.TrimSpace(evidence.Removed) == "" || strings.TrimSpace(evidence.Expected) == "" {
		evidence.Verdict = mutated.Unknown
		evidence.Note = "the row names no string to remove or nothing to expect"
		r.writeMutation(path, evidence)
		r.applyMutation(state, evidence)
		return
	}

	root := filepath.Join(r.opts.Dir, filepath.FromSlash(file))
	source, err := r.files.Read(root)
	if err != nil {
		evidence.Verdict = mutated.Unknown
		evidence.Note = "the file could not be read: " + oneLine(err.Error())
		r.writeMutation(path, evidence)
		r.applyMutation(state, evidence)
		return
	}
	// A string that is not there is a question that did not apply. Running anyway
	// would find the suite green and call a real guard missing (0297).
	if !strings.Contains(string(source), evidence.Removed) {
		evidence.Verdict = mutated.NoText
		evidence.Note = "the string is not in the file"
		r.writeMutation(path, evidence)
		r.applyMutation(state, evidence)
		return
	}

	dir, err := r.git.Archive(r.opts.Dir, r.tree)
	if err != nil {
		evidence.Verdict = mutated.Unknown
		evidence.Note = "the copy could not be prepared: " + oneLine(err.Error())
		r.writeMutation(path, evidence)
		r.applyMutation(state, evidence)
		return
	}
	defer func() { _ = r.git.Discard(dir) }()

	copied := filepath.Join(dir, filepath.FromSlash(file))
	text, err := r.files.Read(copied)
	if err != nil {
		evidence.Verdict = mutated.Unknown
		evidence.Note = "the copy could not be read: " + oneLine(err.Error())
		r.writeMutation(path, evidence)
		r.applyMutation(state, evidence)
		return
	}
	mutatedText := strings.Replace(string(text), evidence.Removed, "", 1)
	if err := r.files.Write(copied, []byte(mutatedText)); err != nil {
		evidence.Verdict = mutated.Unknown
		evidence.Note = "the copy could not be written: " + oneLine(err.Error())
		r.writeMutation(path, evidence)
		r.applyMutation(state, evidence)
		return
	}

	stdout, stderr, code, timedOut, err := r.shell.Run(dir, r.opts.Run, r.opts.TimeoutSeconds)
	if err != nil {
		evidence.Verdict = mutated.Unknown
		evidence.Note = "the command did not run: " + oneLine(err.Error())
		r.writeMutation(path, evidence)
		r.applyMutation(state, evidence)
		return
	}
	evidence.Output = stdout + stderr
	if timedOut {
		evidence.Verdict = mutated.Unknown
		evidence.Note = fmt.Sprintf("the command did not finish in %ds", r.opts.TimeoutSeconds)
	} else {
		evidence.Verdict = mutated.Classify(code, evidence.Output, evidence.Expected)
		switch evidence.Verdict {
		case mutated.Unknown:
			evidence.Note = "the copy did not build"
		case mutated.Missed:
			evidence.Note = "the suite stayed green with the guard taken out"
		case mutated.WrongReason:
			evidence.Note = "it failed without naming " + evidence.Expected
		}
	}
	r.writeMutation(path, evidence)
	r.applyMutation(state, evidence)
}

// storedMutation reads the evidence of a row already taken for this tree and this
// question: the file, the string, the expected text and the command have to be the
// ones this run names. A row for another question is not an answer to this one -
// reusing it would let a new question pass on old evidence, or repeat a mistyped
// flag until the tree changes (0297).
func (r *runner) storedMutation(path string, asked mutated.Evidence) (mutated.Evidence, bool) {
	data, err := r.files.Read(path)
	if err != nil {
		return mutated.Evidence{}, false
	}
	stored, err := mutated.Parse(string(data))
	if err != nil || stored.Tree != r.tree {
		return mutated.Evidence{}, false
	}
	if stored.Command != asked.Command || stored.File != asked.File ||
		stored.Removed != asked.Removed || stored.Expected != asked.Expected {
		return mutated.Evidence{}, false
	}
	return stored, true
}

// writeMutation keeps the row as evidence and names it when it could not be kept.
func (r *runner) writeMutation(path string, e mutated.Evidence) {
	if err := r.files.Write(path, []byte(mutated.Render(e))); err != nil {
		r.mutateNote = "ran, and its evidence could not be written: " + oneLine(err.Error())
	}
}

// applyMutation turns a verdict into the gate's state and the close's words. Only a
// guard that did not fire blocks; a copy that could not build is a note, and a
// question that did not apply says so (0297).
func (r *runner) applyMutation(state *gate.State, e mutated.Evidence) {
	switch e.Verdict {
	case mutated.Missed, mutated.WrongReason, mutated.NoText:
		state.MutationFailed = true
		state.MutationNote = e.Note
		state.MutationCommand = e.Command
		state.MutationFile = e.File
		state.MutationRemoved = e.Removed
		state.MutationExpected = e.Expected
	case mutated.Unknown:
		r.mutateNote = "could not be judged: " + e.Note
	}
}

// The two folders one shipped skill owns in the tree: its text, which the client
// loads, and the exam that measures it. The exam travels beside the binary's
// source because it is a question with a world, not part of what the client reads
// (0410).
const (
	skillsFolder = "skills"
	examsFolder  = "internal/skilleval/testdata/exams"
)

// examDemand answers what this close owes the exam: the changed skills whose exam
// exists and whose identity has no record, and the changed skills nobody can
// measure yet. The identity is read from the tree, not from the binary: the close
// judges the bytes that stand, and the gate CI builds from the base asks about the
// worktree all the same (0410).
func (r *runner) examDemand(feature *tasks.Document) ([]string, string, *Result) {
	names, err := r.skillNames()
	if err != nil {
		problem := blocked("could not read the skills this tree ships: " + oneLine(err.Error()) + "; check the permissions and run odachi check again")
		return nil, "", &problem
	}
	if len(names) == 0 {
		return nil, "", nil
	}

	exams, err := r.examNames()
	if err != nil {
		problem := blocked("could not read the exams this tree carries: " + oneLine(err.Error()) + "; check the permissions and run odachi check again")
		return nil, "", &problem
	}

	// The feature's own range is the diff a verdict would judge; the candidate's
	// paths are measured against HEAD, and a committed change has already left
	// them. A document that names no base falls back to the candidate (0410).
	paths := r.work.paths
	if base := feature.Doc.Base; base != "" {
		between, err := r.git.Between(r.opts.Dir, base, r.work.tree)
		if err != nil {
			problem := blocked(fmt.Sprintf("could not read what the feature changed since %s: %s; check git and run odachi check again",
				base, oneLine(err.Error())))
			return nil, "", &problem
		}
		paths = between
	}

	changed := domaineval.Changed(paths, names)
	if len(changed.Text) == 0 && len(changed.Exam) == 0 {
		return nil, "", nil
	}
	if feature.Doc.ExamWaived {
		return nil, "waived by the human: " + feature.Doc.ExamWaiverReason, nil
	}

	recorded := make(map[string]bool, len(changed.Text)+len(changed.Exam))
	for _, name := range append(append([]string{}, changed.Text...), changed.Exam...) {
		if !slices.Contains(exams, name) || recorded[name] {
			continue
		}
		identity, err := r.skillIdentity(name)
		if err != nil {
			problem := blocked("the exam for " + name + " cannot be read: " + oneLine(err.Error()) + "; fix the exam and run odachi check again")
			return nil, "", &problem
		}
		paid, err := r.files.Exists(domaineval.Path(r.opts.Store, name, identity))
		if err != nil {
			problem := blocked("could not look at the store for " + name + "'s exam: " + oneLine(err.Error()) + "; check the permissions and run odachi check again")
			return nil, "", &problem
		}
		recorded[name] = paid
	}

	closed := domaineval.Demanded(changed, exams, recorded)
	notes := make([]string, 0, 2)
	if len(closed.Unmeasured) > 0 {
		notes = append(notes, "changed with no exam to pay yet: "+strings.Join(closed.Unmeasured, ", "))
	}
	if len(closed.ExamChanged) > 0 {
		notes = append(notes, "the exam changed and the record for its new identity is not paid: "+strings.Join(closed.ExamChanged, ", "))
	}
	return closed.Unpaid, strings.Join(notes, "; "), nil
}

// skillNames lists the skills this tree ships: a folder under skills/ that carries
// the file the client loads. The embed fixture is not shipped text, and a name
// that starts with a dot or an underscore is never a skill (0410).
func (r *runner) skillNames() ([]string, error) {
	entries, err := r.files.List(filepath.Join(r.opts.Dir, skillsFolder))
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasPrefix(entry, ".") || strings.HasPrefix(entry, "_") {
			continue
		}
		folder := filepath.Join(r.opts.Dir, skillsFolder, entry)
		// The package that embeds the skills keeps its own Go sources beside them.
		// Asking List whether the entry is a folder is what tells one from a file:
		// a path that is not a directory answers an error, and asking Exists about
		// <file>/SKILL.md would fail on every Unix close (0410).
		if _, err := r.files.List(folder); err != nil {
			continue
		}
		loaded, err := r.files.Exists(filepath.Join(folder, "SKILL.md"))
		if err != nil {
			return nil, err
		}
		if loaded {
			names = append(names, entry)
		}
	}
	return names, nil
}

// examNames lists the skills this tree carries an exam for: the key is the
// criterion, and an exam without one measures nothing (0401, 0410).
func (r *runner) examNames() ([]string, error) {
	root := filepath.Join(r.opts.Dir, filepath.FromSlash(examsFolder))
	entries, err := r.files.List(root)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		folder := filepath.Join(root, entry)
		// An entry that is not a folder carries no exam, and asking about its
		// key.json would be an error on a real filesystem (0410).
		if _, err := r.files.List(folder); err != nil {
			continue
		}
		key, err := r.files.Exists(filepath.Join(folder, "key.json"))
		if err != nil {
			return nil, err
		}
		if key {
			names = append(names, entry)
		}
	}
	return names, nil
}

// skillIdentity names the bytes this tree would measure: the skill's files, the
// task, the key, the exam's world and its answer, hashed the way `skills eval`
// hashes them. Reading them from the tree -and not from the binary that runs
// the check- is what makes the close judge the candidate (0410, 0418).
func (r *runner) skillIdentity(skill string) (string, error) {
	files, err := r.skillFiles(skill)
	if err != nil {
		return "", err
	}
	exam := filepath.Join(r.opts.Dir, filepath.FromSlash(examsFolder), skill)
	task, err := r.files.Read(filepath.Join(exam, "task.md"))
	if err != nil {
		return "", fmt.Errorf("the task: %w", err)
	}
	raw, err := r.files.Read(filepath.Join(exam, "key.json"))
	if err != nil {
		return "", fmt.Errorf("the key: %w", err)
	}
	var key domaineval.Key
	if err := json.Unmarshal(raw, &key); err != nil {
		return "", fmt.Errorf("the key is not JSON: %w", err)
	}
	// The task is normalised the way the corpus normalises it when it loads an
	// exam: a trailing blank line in the file is not a different question, and an
	// identity that counted it would demand a record no eval run can ever write
	// (0410).
	world, err := r.examFolder(exam, "project")
	if err != nil {
		return "", err
	}
	answer, err := r.examFolder(exam, "answer")
	if err != nil {
		return "", err
	}
	respond := ""
	if exists, err := r.files.Exists(filepath.Join(exam, "respond.txt")); err != nil {
		return "", err
	} else if exists {
		data, err := r.files.Read(filepath.Join(exam, "respond.txt"))
		if err != nil {
			return "", fmt.Errorf("the response: %w", err)
		}
		respond = strings.TrimSpace(string(data))
	}
	return domaineval.Identity(skill, files, examTask(task), key, world, answer, respond), nil
}

// examFolder reads one folder of an exam whole, keyed by the path inside it with
// forward slashes and the corpus's hidden suffix trimmed, so the close hashes
// the same names `skills eval` hashes from the shipped corpus: go.mod ships as
// go.mod.exam and loads as go.mod. A folder that is not there lists empty
// through the port; any other listing failure is returned, the way the corpus
// propagates it (0418).
func (r *runner) examFolder(exam, name string) (map[string][]byte, error) {
	files := map[string][]byte{}
	root := filepath.Join(exam, name)
	if _, err := r.files.List(root); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var walk func(dir, rel string) error
	walk = func(dir, rel string) error {
		entries, err := r.files.List(dir)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		for _, entry := range entries {
			childRel := entry
			if rel != "" {
				childRel = path.Join(rel, entry)
			}
			child := filepath.Join(dir, entry)
			if _, err := r.files.List(child); err == nil {
				if err := walk(child, childRel); err != nil {
					return err
				}
				continue
			}
			data, err := r.files.Read(child)
			if err != nil {
				return fmt.Errorf("%s: %w", childRel, err)
			}
			files[strings.TrimSuffix(childRel, ".exam")] = data
		}
		return nil
	}
	if err := walk(root, ""); err != nil {
		return nil, err
	}
	return files, nil
}

// examTask is the task as the corpus reads it: the file's text without the
// whitespace around it, and one newline. The identity hashes this form, so the
// close and `skills eval` must normalise it the same way (0410).
func examTask(task []byte) string {
	return strings.TrimSpace(string(task)) + "\n"
}

// skillFiles reads one skill's text the way the corpus reads it: the SKILL.md
// every skill carries, its references/*.md, and its assets/*. The shape is not a
// convenience -it is the glob `skills --check` enforces and the one `skills eval`
// hashes- so a backup file or a .DS_Store beside the skill cannot change the
// identity the close demands and pay a record eval would never write (0410).
func (r *runner) skillFiles(skill string) (map[string][]byte, error) {
	root := filepath.Join(r.opts.Dir, skillsFolder, skill)
	files := map[string][]byte{}

	read := func(rel string) error {
		data, err := r.files.Read(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		files[rel] = data
		return nil
	}
	if err := read("SKILL.md"); err != nil {
		return nil, err
	}

	for _, group := range []struct {
		folder string
		only   string
	}{
		{folder: "references", only: ".md"},
		{folder: "assets"},
	} {
		entries, err := r.files.List(filepath.Join(root, group.folder))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", group.folder, err)
		}
		for _, entry := range entries {
			if group.only != "" && !strings.HasSuffix(entry, group.only) {
				continue
			}
			if err := read(path.Join(group.folder, entry)); err != nil {
				return nil, err
			}
		}
	}
	return files, nil
}
