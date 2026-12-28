// Package review implements `odachi review`: one design verdict per tree,
// content-addressed and immutable.
//
// The verb answers the question the gate does not: not "is it proven" but "is it
// well designed". It does that without inheriting a lifecycle: no corrections, no
// budget, no state machine. A verdict is a file named after the tree it judged,
// so an approval cannot float to a tree nobody looked at — the sentence is the
// file name.
//
// The package is pure orchestration over three ports: Files (the store), Git (the
// candidate) and Shell (the reviewer command). Every rule lives in
// internal/domain/review; every English line lives here.
package review

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	stdpath "path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/fsx"
	"github.com/biggs-100/odachi/internal/app/check/changecontext"
	"github.com/biggs-100/odachi/internal/app/lock"
	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/canary"
	"github.com/biggs-100/odachi/internal/domain/change"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/quote"
	domain "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/scope"
	"github.com/biggs-100/odachi/internal/domain/sensitive"
)

// Exit codes, the same shape as the other verbs.
const (
	// CodeOK means the prompt was printed, the verdict was stored, or a verdict
	// was shown.
	CodeOK = 0
	// CodeBlocked means there is nothing to review, the verdict could not be
	// read, the reviewer command failed, or this tree already has a verdict.
	CodeBlocked = 1
)

// DefaultBase is the spelling the flag carries when --base is not given.
// The precedence every lane resolves through it (invocationBase): an
// explicit --base wins byte-for-byte; otherwise this tree's stored verdict
// base; otherwise the newest feature document's recorded base; otherwise
// this spelling, HEAD (0488).
const DefaultBase = "HEAD"

// EmptyTree is git's hash of the empty tree: a project with no commit yet is
// compared against nothing, and every file counts as new. `check` uses the same
// fallback, so the two verbs never disagree about what changed.
const EmptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// ExecTimeoutSeconds is the budget one reviewer answer gets when the caller names
// none. A reviewer that never answers would hang the verb, and an LLM review is
// slower than a test suite; ten minutes is enough for a real one and short enough
// to give up. A project whose diff is larger than that names its own budget with
// --timeout, and the run says which number it used.
const ExecTimeoutSeconds = 600

// A default budget grows with a large prompt: a four-lens question of 50-70 KB
// asks a slow model for more than ten silent minutes, so every KB past 32 adds
// ten seconds, capped at the lens ceiling. An explicit --timeout or a project's
// lens_timeout_s never scales.
const (
	execTimeoutBaseKB = 32
	execTimeoutPerKB  = 10
)

// defaultExecTimeout is the budget one answer gets when nobody named one, for
// the prompt it actually asks about. Small prompts keep the shipped 600s; a
// larger prompt earns ten seconds per KB past 32.
func defaultExecTimeout(prompt string) int {
	sizeKB := (len(prompt) + 1023) / 1024
	if sizeKB <= execTimeoutBaseKB {
		return ExecTimeoutSeconds
	}
	budget := ExecTimeoutSeconds + (sizeKB-execTimeoutBaseKB)*execTimeoutPerKB
	if budget > domain.MaxLensTimeout {
		return domain.MaxLensTimeout
	}
	return budget
}

// MaxRuns is how many draws one verdict may hold. Past ten it is an experiment,
// and an experiment is designed somewhere else: a measurement names the same
// ceiling in `review probe`, and a verdict names it here.
const MaxRuns = 10

// maxParallel is how many paid reviewers one round keeps in flight. Four is one
// per lens: the win this feature asks for is the four lenses answering at once,
// and a part of a split candidate -of which domain.Split has no maximum- is not a
// reason to start another dozen agents.
const maxParallel = 4

// DefaultAllLimit is how many newest verdicts `odachi review --all` prints when
// the caller did not name --limit. The store grows without bound; 692 rows cost
// 289 KB in this repo, so the index shows a window and the full list stays one
// flag away.
const DefaultAllLimit = 20

// ackAttempts is how many times an acknowledgement re-reads a verdict that
// moved under it before it gives up and names the moving store. Three is one
// honest attempt, one to fold in a concurrent writer, and one to prove the
// store is still moving.
const ackAttempts = 3

// briefFile is the vision the review is judged against.
const briefFile = "brief.md"

// noBrief is what the prompt says when there is no brief yet. A review without
// one is still possible — the design defects are still there — and pretending
// otherwise would turn a missing brief into a second gate this verb does not own.
const noBrief = "(there is no brief.md yet: run odachi start)"

// modelToken is what a reviewer command writes where the session's model goes.
// It is a placeholder, not a flag: odachi has no business knowing how each CLI
// spells its model, and the human keeps writing the command they know.
const modelToken = "{model}"

// answerToken is where a command that cannot keep its answer out of stdout
// writes it: odachi substitutes the path of a file in the clone's store and reads
// that file instead of the command's own output.
const answerToken = "{verdict}"

// Options is one `odachi review` invocation.
type Options struct {
	Dir string

	// Store is the absolute root of the clone's state, resolved by the caller
	// from the repository's git common directory. Verdicts live there, outside
	// the worktree: storing one cannot move the tree that names it.
	Store string

	// Base is what the candidate is compared against. Empty means the empty
	// tree: everything counts as new.
	Base string
	// BaseExplicit says the caller typed --base this run, in any spelling
	// (a bare ref, a short sha, HEAD itself, or empty against nothing). The
	// CLI knows from its flags what the app cannot see in the value: the
	// spelling "HEAD" arrived either as the flag's default or as the
	// human's word, and only the word outranks the feature document's
	// recorded base (0488). A direct caller that names any other base has
	// named it, marker or not; the marker only decides the HEAD spelling.
	BaseExplicit bool
	// ChangeBase is the ref whose commits name a document-less change. The CLI
	// selects the same remote default or explicit --base that check uses; empty
	// keeps the trailer lane closed.
	ChangeBase string
	// Exec is the reviewer command: it is run with the review prompt as its
	// input, and its answer is the verdict. {model} in it is replaced by the
	// model the session is using, so the reviewer judges with the same one the
	// human is talking to.
	Exec string
	// Model is the raw --model value: the identity that replaces {model} in an
	// --exec command, or the stamp an --attach answer that omits its model is
	// saved with. Empty means the host's answer.
	Model string
	// Runs is how many draws each lens answers, from one to MaxRuns. Zero is the
	// caller that chose no count and means one: the zero value of an int cannot
	// tell "one" from "not said", and a run that did not ask pays once.
	Runs int
	// LensModels is the project's model per lens, from `odd/review.toml`.
	// A lens with no entry is left to the reviewer command, which is what the
	// file meant before the table existed.
	LensModels map[string]string
	// LensModelSources is the layer each LensModels entry came from, resolved
	// by the CLI from the global file and the project fallback. Empty means the
	// project file, which is what a direct caller's table used to mean.
	LensModelSources map[string]domain.Source
	// Reviewer is the one model that fills every lens without its own line,
	// from `odd/review.toml` or the global file. A lens entry still wins over
	// it, and empty means neither file wrote the key.
	Reviewer string
	// ReviewerSource is the layer that declared Reviewer, resolved like
	// LensModelSources. Empty means the project file for a direct caller.
	ReviewerSource domain.Source
	// MaxPromptKB is the largest prompt this project pays a reviewer for, read
	// from `odd/review.toml`. Zero means no limit: a project that never wrote the
	// key reviews as it always did.
	MaxPromptKB int
	// KeepPrompts is how many trees keep the question their reviewer was asked,
	// read from `odd/review.toml`. Zero keeps none: a prompt is the biggest file
	// in the store and nothing in the gate reads it, so a stored verdict disposes
	// of the ones the project stopped keeping. A negative number keeps none too.
	KeepPrompts int
	// Checks are the deterministic tools the project declared, in the order the
	// file lists them. Empty means it declared none and this run executes nothing.
	Checks []domain.Check
	// CheckTimeout is how long one check may run, in seconds, from the same file.
	// Zero means the default: a tool that hangs must not hang the review.
	CheckTimeout int
	// Timeout is how long one reviewer answer may take, in seconds. Zero means
	// ExecTimeoutSeconds: the budget is the caller's number when it gives one,
	// because the model and the diff are not the tool's to guess.
	Timeout int
	// TimeoutExplicit says the caller named this run's budget -the --timeout
	// flag or lens_timeout_s in odd/review.toml, as the CLI copies them
	// (0440). A budget nobody named is the shipped default, and an answer that
	// times out at the default is retried once at double inside its unit
	// (0489): naming a number is the human's measurement, and doubling it
	// behind their back would spend time they refused to spend. A direct
	// caller that sets Timeout has named it too, bit or not; the bit is how
	// the CLI, which copies the file's number into Timeout, says so the same
	// way the flag does.
	TimeoutExplicit bool
	// Dismiss is the row the human retires, as `path:line`, and Because is the
	// evidence. Both or neither: a dismissal without a reason is the silent edit
	// the file beside the verdict exists to replace.
	Dismiss string
	Because string
	// By is who judged, when the caller knows it. It is the human at the
	// keyboard, and the file records it so a reader knows whose word this is.
	By string
	// Attach is a verdict someone already wrote.
	Attach string
	// Fill completes the kept answer this tree's coverage refusal stored:
	// with Exec it re-asks only the missing (path, lens) rows and merges
	// the partial answer into the kept one; without Exec it prints the
	// fill prompt and stores nothing. The kept answer is the record a
	// refused answer already paid for, so a fill never starts from zero.
	Fill bool
	// Show reads this tree's verdict instead of producing one.
	Show bool
	// Ack is the token that seals this tree's pending approval. It is its own
	// form: the token is read from the stored verdict, compared exactly, and
	// sealing it is a write - a replay answers the same line and writes
	// nothing, because the file already carries the seal.
	Ack string
	// All lists the verdicts the clone's store holds, newest first. The store is
	// keyed by tree and a person needs a tree to correct or to compare, so the verb
	// that prints one is the door to the others. Limit bounds the listing to that
	// many newest rows; zero means every verdict (the CLI defaults to 20).
	All   bool
	Limit int
	// Lens is the raw --lens value: one name, a comma list, or `all`. Empty means
	// the lenses the evidence of the diff asks for, and nothing else.
	Lens string
	// Refute is a verdict file, and this run prints the refuter's prompt for it.
	Refute string
	// Since is the tree of a verdict this run corrects: the prompt is built from
	// the delta between that tree and the worktree, and the stored verdict
	// carries the predecessor's rows, so every path stays answered while only
	// what moved is paid for. Empty means a review of the whole candidate.
	Since string
	// Now is the instant a stored verdict records. Zero means the wall clock;
	// tests fix it so a stored verdict is byte-stable.
	Now time.Time
}

// Files is the disk port: enough to read the brief, read an attached verdict,
// check whether this tree has one, write it, and list veredicto names the store
// already holds.
type Files interface {
	Exists(path string) (bool, error)
	Read(path string) ([]byte, error)
	Write(path string, data []byte) error
	// List answers the file names one directory holds. An absent directory is
	// an empty answer, not an error: a project with no store carries nothing.
	List(dir string) ([]string, error)
	// Remove deletes one file: the refused answers a sealed verdict supersedes.
	Remove(path string) error
	// ModTime answers when one store file was written. The retention counts the
	// store's trees by the newest file of each, so a store whose dates cannot be
	// read is never pruned on a guess.
	ModTime(path string) (time.Time, error)
}

// Publisher is the no-replace half of the store: a Files adapter that can
// create an artifact atomically and refuse a name that is taken. The store is
// immutable by name - a verdict, a refutation and a prompt are named by what
// they judge - so a creation is a publication, and an exists-check before a
// write is a race two writers can both win.
type Publisher interface {
	Publish(path string, data []byte) error
}

// ErrAlreadyPublished reports that the name a run tried to create was already
// taken: the first artifact is intact, and the run names it instead of
// replacing it.
var ErrAlreadyPublished = errors.New("review: the artifact is already published")

// publish creates path with data and never replaces what is there. An adapter
// that owns no-replace publication does it; the fsx record edge is the default,
// because that is where the primitive is proven on every platform: the no-replace
// step is a hard link, which the kernel refuses when the destination exists, so
// two writers cannot both publish. A taken name is ErrAlreadyPublished.
func (r *runner) publish(path string, data []byte) error {
	if publisher, ok := r.files.(Publisher); ok {
		return publisher.Publish(path, data)
	}
	if err := fsx.PublishOnce(path, data, 0o644); err != nil {
		if errors.Is(err, fsx.ErrRecordExists) {
			return fmt.Errorf("%w: %s", ErrAlreadyPublished, path)
		}
		return err
	}
	return nil
}

// Git is the repository port: which tree is here, what changed since the base,
// the diff itself, and whether the repository already ignores a path. The diff is
// what the prompt is built from, so a repository port without it could not
// describe a candidate.
type Git interface {
	TreeHash(root string) (string, error)
	// Candidate is the one read of the worktree the verb shares: the content
	// tree, the paths that differ from base, and the diff, from one throwaway
	// index. The three answers describe the same bytes.
	Candidate(root, base string) (tree string, paths []string, diff string, err error)
	// Correction is the worktree compared against one exact tree, without asking
	// git for a fork point: the candidate tree, changed paths and diff between the
	// bytes a verdict judged and the bytes that stand, from one snapshot.
	Correction(root, tree string) (candidateTree string, paths []string, diff string, err error)
	// BlobHash is the content hash of one worktree file - the blob id git
	// already owns. It is how a finding earns its content receipt without
	// anybody declaring it: a hash is measured, not word of mouth.
	// BlobHash(root, path) answers "" for a file that is not in the worktree
	// (the candidate deleted it, or the reviewer invented the path); a real git
	// failure is an err, not an empty receipt.
	BlobHash(root, path string) (string, error)
	// Messages answers the commit messages of the range: every commit reachable
	// from HEAD and not from base. A change with no document names itself there,
	// and that line is the vision the prompt carries.
	Messages(root, base string) ([]string, error)
	// MergeBase and OnDefaultBranch resolve a trailer's fork point and refuse
	// a document-less change committed on the default branch. They are asked
	// before Candidate, so review cannot snapshot a different range than check.
	MergeBase(root, ref string) (string, error)
	OnDefaultBranch(root, base string) (branch string, on bool, err error)
	// ArchiveRun exports one tree into an immutable directory the reviewer may
	// read, and answers the root of the run with the candidate inside it: the
	// root is where the rule that confines the reviewer is written, and
	// Discard removes it. ArchiveScratch is the verifier/declared-check variant
	// with linked dependencies and a receipt.
	ArchiveRun(root, tree string) (run, candidate string, err error)
	ArchiveScratch(root, tree string) (run, candidate string, err error)
	Discard(dir string) error
	// SweepStaleCandidates removes the frozen-candidate directories earlier
	// runs left in the temp folder and answers the paths it removed, so the
	// run names what it cleaned. A candidate too young to judge stays: the
	// run that made it may still be reading it.
	SweepStaleCandidates() []string
	// SnapshotDigest answers the deterministic content identity of a frozen
	// candidate directory: the same measurement the managed verifier takes
	// before and after a run, so a legacy review proves the bytes it judged
	// did not move while it judged them.
	SnapshotDigest(dir string) (string, error)
	// Resolve names the commit a spelling points at, in full: the seal
	// stores what git resolves, never the spelling the human typed (0488).
	Resolve(root, ref string) (string, error)
	// IsEmptyTree reports whether a base is the repository's empty-tree
	// placeholder, which seals as the resolved content sha it already is.
	IsEmptyTree(root, base string) bool
	// RepairedBase answers the commit a stored verdict base judged from,
	// in its own epoch (0488): a symbolic spelling anchors to the parent
	// of the commit that landed the verdict's tree, a hex spelling
	// resolves as a sha. The correction lane seals through it and check
	// reads covering through the same answer, so a pre-fix literal is
	// repaired one way in both verbs; false names no commit.
	RepairedBase(root, tree, base string) (string, bool)
}

// Shell is the command port for --exec. A non-zero exit is the command's result,
// not an adapter error: err means it could not be run at all.
//
// RunInput is the form this verb uses: the reviewer is a reviewer because it
// receives the prompt, and how a prompt reaches a command is the shell adapter's
// business (stdin, and a file path for a command that takes one), not a decision
// this layer should know how to make.
type Shell interface {
	Run(dir, command string, timeoutSeconds int) (stdout, stderr string, exitCode int, timedOut bool, err error)
	RunInput(dir, command, input string, timeoutSeconds int) (stdout, stderr string, exitCode int, timedOut bool, err error)
	// Quote spells one path the way this platform's shell needs it. The app
	// substitutes {verdict} itself, so it asks the shell instead of guessing:
	// {prompt} is quoted inside the adapter for the same reason.
	Quote(path string) string
}

// Lenses is the port for the four specialist prompts. It returns the file
// verbatim; the domain strips the frontmatter when it builds the prompt, so the
// content stays complete on disk and readable by a human.
type Lenses interface {
	Lens(name string) (string, error)
}

// Host is the agent odachi runs under. The one thing only it can answer is
// which model the session is using: that identity lives in the host, not in the
// project, and inventing one would put a name in the receipt that never ran.
// "" means the host cannot say, and the verb decides what that costs. Models is
// the catalog the host serves; false means it cannot say, which is not the same
// as a host that serves nothing.
type Host interface {
	Model(dir string) string
	Models(dir string) ([]string, bool)
}

// Result is what the CLI prints and exits with. It has the same shape as the
// other verbs, plus the two things only this one produces: the prompt, and the
// verdict it read or stored.
type Result struct {
	Code    int
	Message string
	Lines   []string
	// Prompt is the review prompt, printed verbatim. It is the deliverable of
	// the bare form.
	Prompt string
	// Output is what the --exec command printed. A failed review is shown, never
	// summarised away: the agent's own words are the diagnosis.
	Output string
	// Verdict is the verdict that was stored or shown.
	Verdict *domain.Verdict
	// Ack is the acknowledgement token the verdict carries, when it carries
	// one: the machine field beside the command the lines print.
	Ack string
	// Lenses are the lenses this run asked for, in the fixed order. The prompt
	// carries their rules; the stored verdict records them.
	Lenses []string
	// Refutation is the refutation this run stored or found beside the verdict.
	Refutation *domain.Refutation
	// Files are the files this run wrote, relative to the project.
	Files []string
	// inspectionKind is the declaration refusal this result carries, when it
	// carries one (see inspectionRefusal): callers recognize the refusal by
	// this identity, never by matching its message prose.
	inspectionKind inspectionKind
}

// Run performs one `odachi review`.
func Run(opts Options, files Files, git Git, shell Shell, lenses Lenses, host Host, guard lock.Lock) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	// A count of zero is the caller that never chose one, and means one. It is
	// resolved before the runner exists so every lane reads the same number.
	if opts.Runs == 0 {
		opts.Runs = 1
	}

	r := &runner{opts: opts, files: files, git: git, shell: shell, lenses: lenses, host: host}

	// The verdict lives in the clone's store, and a store that was not resolved
	// is not an empty one: joining an empty root would write relative to the
	// process directory, which is the one place the evidence must never land.
	if strings.TrimSpace(opts.Store) == "" {
		return blocked("odachi review saves its verdict in the clone's store, and this folder has none: run it inside a git repository")
	}

	// --model exists for --exec, where it replaces {model} in the reviewer
	// command, and for --attach, where it stamps an answer that omits its
	// model. In any other form it would be accepted and silently ignored,
	// which is the same lie as a missing answer.
	if strings.TrimSpace(opts.Model) != "" && opts.Exec == "" && opts.Attach == "" {
		if opts.Fill {
			return blocked("--model only means something with --fill --exec: it replaces " + modelToken + " in the reviewer command or stamps a fill answer that omits its model; plain --fill prints the prompt and stamps nothing")
		}
		return blocked("--model only means something with --exec or --attach: it replaces " + modelToken + " in the reviewer command or stamps an attached answer that omits its model")
	}

	// A draw is one answer, and a run may not buy more than the ceiling: past ten
	// it is an experiment, and an experiment is designed somewhere else. The
	// refusal comes before anything is read, so a count nobody can pay costs no
	// store question and no reviewer.
	if opts.Runs < 1 || opts.Runs > MaxRuns {
		return blocked("--runs " + strconv.Itoa(opts.Runs) + ": a verdict holds between 1 and " +
			strconv.Itoa(MaxRuns) + " draws, and each one is an answer per lens")
	}

	// The count counts answers, and only --exec produces one. In the bare form the
	// flag would be accepted and ignored, which is the lie --model already refuses.
	if opts.Runs > 1 && strings.TrimSpace(opts.Exec) == "" {
		return blocked("--runs " + strconv.Itoa(opts.Runs) + " has nothing to count without --exec: each draw is an answer, and this form asks nobody")
	}

	// A fill answers the kept answer's missing rows exactly once per lens:
	// a draw count would be accepted and silently unpaid, which is the lie
	// the --runs guard above refuses. With --since the fill completes the kept
	// answer of the correction's delta and storeIn applies the correction merge,
	// so the two forms compose.
	if opts.Fill && opts.Runs > 1 {
		return blocked("--runs " + strconv.Itoa(opts.Runs) + " has nothing to count with --fill: a fill re-asks each missing lens once")
	}
	if opts.Fill && (opts.Show || opts.All || opts.Refute != "" || opts.Dismiss != "" || opts.Ack != "") {
		return blocked("--fill completes the kept answer with --exec or --attach, or prints what to ask without it; it does not go with --show, --all, --refute, --dismiss or --ack")
	}

	// The lanes that write into the clone's store take the lock; --show and --all
	// only read, so they never create or wait on one. The lock comes after every
	// option refusal and before the lane dispatches, so a run that cannot take it
	// writes nothing - no verdict, prompt, refused answer, scope file or frozen
	// snapshot. A nil guard is a test that is not about the lock; every real run
	// wires one.
	held := lock.Held{}
	if guard != nil && !opts.Show && !opts.All {
		held = lock.Take(guard, opts.Store, "review")
		if held.Refusal != "" {
			return blocked(held.Refusal)
		}
	}
	defer func() { _ = held.Release() }()

	var result Result
	switch {
	case opts.Ack != "":
		result = r.acknowledge()
	case opts.Show:
		result = r.show()
	case opts.All:
		result = r.list()
	case opts.Dismiss != "":
		result = r.retire()
	case opts.Refute != "":
		result = r.refute()
	case opts.Fill:
		result = r.fill()
	case opts.Attach != "":
		result = r.attach()
	case opts.Exec != "":
		result = r.exec()
	default:
		result = r.prompt()
	}
	if r.checksStayed != "" {
		result.Lines = append(result.Lines, r.checksStayed)
	}
	return withNotice(result, held.Notice)
}

// withNotice puts the lock's announcement in front of the run's own answer: a
// run that took over an abandoned lock says so, on its own line when it
// succeeded and at the front of the message when it did not.
func withNotice(result Result, notice string) Result {
	if notice == "" {
		return result
	}

	if result.Code == CodeOK {
		result.Lines = append([]string{notice}, result.Lines...)
	}
	if result.Message == "" {
		result.Message = notice
		return result
	}
	result.Message = notice + " " + result.Message
	return result
}

// runner holds one invocation.
type runner struct {
	opts   Options
	files  Files
	git    Git
	shell  Shell
	lenses Lenses
	host   Host
	// work is the candidate read once: tree, changed paths and diff. A refuter
	// may move the worktree, so afterReviewer drops it and the file is read
	// again; a review's own groups keep the value the prompt named.
	work *worktree
	// invBase is the invocation's resolved base, read once: every lane of
	// this run (candidate, attach, fill) judges the same question, and the
	// store lookup it may cost is paid once, not per lane (0488).
	invBase    string
	invBaseSet bool
	// invBaseProblem is the memoized failure to resolve that base -a task
	// folder that could not be read is not "no document"-: lanes that would
	// otherwise proceed on the HEAD fallback refuse with it instead
	// (0488 correction F3).
	invBaseProblem *Result
	// roots is the paths this feature introduced from its root base: the range a
	// carried row's causality is measured against. It is read once per candidate,
	// beside work, because every inherited row asks the same question.
	roots      []string
	rootsReady bool
	rootsErr   *Result
	// change is the range resolved before work: its trailer line and fork point
	// are shared by the snapshot and the vision, never rediscovered from raw HEAD.
	change *changecontext.Context
	// hostModel is the session's model, asked once: grouping lenses by model must
	// not pay a probe per lens, and two lenses that resolve to the same model must
	// run as one group.
	hostModel string
	hostAsked bool
	// hostModels is the catalog the host serves, asked once for the same reason.
	// known is false when the host cannot answer, and a run that cannot name the
	// options still names the model, the lens and the source.
	hostModels      []string
	hostModelsKnown bool
	modelsAsked     bool
	// correction is the verdict --since names, read once: it is both the tree the
	// delta is measured from and the answer the stored verdict completes.
	correction *domain.Verdict
	// ran is what the declared checks answered, computed once: every model group
	// and every part of a split candidate reads this same value, because a tool
	// that ran twice could answer twice.
	ran *[]domain.CheckResult
	// off is why the declared checks did not run, when they did not: this clone
	// never approved them, or approved a list the project has changed since. It
	// travels into the prompt, so a review never claims to have measured what it
	// skipped.
	off string
	// frozen is the snapshot this run materialized for the reviewer. The bare
	// form prepares none, so its prompt stays the question it always was.
	frozen string
	// access is the canary this run asks the reviewer to answer: one real line
	// of the frozen candidate and one path that is not there. The zero value
	// asks nothing, which is what a run with no frozen copy has.
	access canary.Canary
	// snapshotDigest is the content identity of that frozen candidate, measured
	// by this run before any reviewer was paid. It is sealed into the verdict
	// and re-measured after the rounds: a candidate that answers a different
	// digest at the end is not the candidate the answers judged. Empty outside
	// --exec, which is what an attached answer carries: no measurement, no
	// sealed digest.
	snapshotDigest string
	// checksStayed is the leftover line the checks' own freeze left when its
	// Discard failed. Run names it beside the result, like the exec lanes name
	// their own leftovers, so a checks-only freeze never stays unnamed.
	checksStayed string
	// dismissalRecords and its indexes are the suppression state inherit
	// weighed for this run (0500 correction 31): the correction lane's
	// carried rows are gated by the same records, so a dismissal judged
	// anywhere in the store applies store-globally, not only on the
	// successor lane.
	dismissalRecords       []dismissedRecord
	dismissedEvidenceByKey map[string]domain.CitationEvidence
	dismissedFingerprints  map[string]bool
	dismissedKeysSet       map[string]bool
}

// worktree is one read of the candidate: its content tree, the paths that
// differ from the base it was compared against, and the diff. The three answers
// describe the same bytes and come from the same throwaway index.
type worktree struct {
	tree  string
	base  string
	paths []string
	diff  string
}

// candidate is what is being reviewed: the brief it is judged against, the base
// it is compared to, the paths that changed and the diff itself.
type candidate struct {
	brief string
	base  string
	tree  string
	paths []string
	diff  string
}

// prompt prints the review prompt for the current candidate. The store lives
// outside the worktree, so nothing has to be prepared before the tree is hashed:
// storing the verdict later cannot change the tree that names it.
func (r *runner) prompt() Result {
	cand, problem := r.candidateForReview()
	if problem != nil {
		return *problem
	}

	// A correction over a documents-only delta asks for no lens, so there is
	// no prompt to print: the predecessor's verdict is carried to this tree
	// instead (0488 T3).
	if strings.TrimSpace(r.opts.Since) != "" {
		selected, problem := r.selectLenses(cand)
		if problem != nil {
			return *problem
		}
		// selectLenses is the evidence selection plus what the flags added,
		// so an empty selection already proves the evidence asked for no
		// lens -re-asking evidenceLenses here would re-walk the commits'
		// messages for an answer this run already computed (0488 correction F9).
		if len(selected) == 0 {
			return r.carrySince(cand)
		}
	}

	text, tree, selected, problem := r.promptText(cand)
	if problem != nil {
		return *problem
	}

	// The question gets the same home as the answer: the store, under the tree it
	// names. An agent that needs the prompt on disk asks this verb where it is
	// instead of picking a folder - proof/ is not a prompt's home.
	rel, err := domain.PromptPath(tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; the prompt was not written")
	}
	path := r.storePath(rel)
	lines := r.sizeNote(text)
	if since := r.sinceNextTree(); since != "" {
		lines = append(lines, "attach the answer with odachi review --since "+since+" --attach <file>")
	}
	if err := r.publish(path, []byte(text)); err != nil {
		if !errors.Is(err, ErrAlreadyPublished) {
			problem := blocked("could not write the prompt into the clone's store (" + r.storeLabel(rel) + "): " +
				oneLine(err.Error()) + "; check the permissions and run odachi review again")
			return problem
		}
		// The question is filed once under the tree it judged: the copy that
		// stands is kept, and the run names it instead of replacing it.
		lines = append(lines, "the prompt was already filed in "+r.storeLabel(rel)+": it was kept, not replaced")
	}

	return Result{
		Code:    CodeOK,
		Message: promptMessage(tree, selected),
		Prompt:  text,
		Lenses:  selected,
		Files:   []string{r.storeLabel(rel)},
		Lines:   lines,
	}
}

// sizeNote is the one thing the printed form owes a project with a limit: the
// size, so the human learns it here and not from a reviewer that stalls. Printing
// spends nothing, so this never refuses.
func (r *runner) sizeNote(text string) []string {
	limit := r.opts.MaxPromptKB
	size := (len(text) + 1023) / 1024
	if limit <= 0 || size <= limit {
		return nil
	}
	return []string{fmt.Sprintf("the prompt is %d KB and odd/review.toml allows %d KB: a reviewer that stalls at this size does not answer", size, limit)}
}

// promptPreviewLine is what --show owes before the human pays: the prompt size
// and how many changed paths it carries. It reads the store without running the
// declared checks, so its size is at least what the paid prompt will be.
func (r *runner) promptPreviewLine(work *worktree, selected []string) string {
	if len(selected) == 0 || len(work.paths) == 0 {
		return ""
	}
	brief, problem := r.vision(work.base)
	if problem != nil {
		return ""
	}
	bodies, problem := r.lensBodies(selected)
	if problem != nil {
		return ""
	}
	cand := candidate{brief: brief, base: work.base, tree: work.tree, paths: work.paths, diff: work.diff}
	required, problem := r.basisLenses(cand)
	if problem != nil {
		return ""
	}
	var scope *domain.Scope
	if added := domain.Raised(required, selected); len(added) > 0 {
		scope = &domain.Scope{Required: required, Added: added, Asked: strings.TrimSpace(r.opts.Lens), Because: strings.TrimSpace(r.opts.Because)}
	}
	shownDiff, _ := sensitive.RedactDiff(cand.diff)
	input := domain.PromptInput{
		Brief: cand.brief, Tree: cand.tree, Base: cand.base, Paths: cand.paths, Diff: shownDiff,
		Lenses: bodies, Floor: domain.FloorFor(cand.paths, cand.diff), Scope: scope, FrozenTree: r.frozen,
	}
	size := (len(domain.Prompt(input)) + 1023) / 1024
	line := fmt.Sprintf("prompt: %d KB across %d changed path(s) for %s", size, len(cand.paths), strings.Join(selected, ", "))
	if r.opts.MaxPromptKB > 0 && size > r.opts.MaxPromptKB {
		line += fmt.Sprintf("; over the %d KB limit: split the review with --since <tree> or --lens <lens>, or raise max_prompt_kb", r.opts.MaxPromptKB)
	}
	return line
}

// promptText is the prompt for one candidate, plus the tree it names and the
// lenses it asks for.
//
// It is one function because --exec and the printed form must hand the reviewer
// the SAME text: two builders would drift, and a reviewer answering a different
// question than the one the gate asked is worse than no review. The store is
// prepared first, exactly as for the printed form: the verdict lives inside the
// candidate, so the directory has to be ignored before the tree is hashed.
func (r *runner) promptText(cand candidate) (text, tree string, selected []string, problem *Result) {
	selected, problem = r.selectLenses(cand)
	if problem != nil {
		return "", "", nil, problem
	}

	text, problem = r.promptFor(cand, selected)
	if problem != nil {
		return "", "", nil, problem
	}
	return text, cand.tree, selected, nil
}

// promptFor builds the prompt for one group of lenses: the same text the printed
// form uses, for the lenses this reviewer owns.
func (r *runner) promptFor(cand candidate, selected []string) (string, *Result) {
	input, problem := r.promptInput(cand, selected)
	if problem != nil {
		return "", problem
	}
	return domain.Prompt(input), nil
}

// promptInput is the candidate one prompt is asked about: the shape Split hands
// out in parts when the whole prompt does not fit the project's limit.
func (r *runner) promptInput(cand candidate, selected []string) (domain.PromptInput, *Result) {
	bodies, problem := r.lensBodies(selected)
	if problem != nil {
		return domain.PromptInput{}, problem
	}

	// The store's potent rows are part of the question: a reviewer that knows
	// which findings are already carried files no duplicates, and a review fresh
	// from scratch would re-litigate bytes nobody changed.
	// The memory the prompt needs is the part this review can act on: the rows of
	// the paths this candidate changed. potentRows bounds them there for the prompt
	// and for the verdict alike, so the store is read once and the cut is one rule
	// in one place.
	known, cleanRows, _, _, _, problem := r.potentRows(cand.tree, cand.paths)
	if problem != nil {
		return domain.PromptInput{}, problem
	}
	// Deterministic checks are re-measured for this candidate before the prompt
	// is built; carrying their historical transcripts here only repeated old
	// tool output in every lens. Keep the prompt's known findings to code rows.
	if len(known) > 0 {
		kept := make([]domain.Finding, 0, len(known))
		for _, finding := range known {
			if strings.TrimSpace(finding.Check) == "" {
				kept = append(kept, finding)
			}
		}
		if len(kept) == 0 {
			kept = nil
		}
		known = kept
	}

	// The prompt must not claim the evidence chose lenses somebody added: the
	// lenses section states what the evidence asked for and what --lens added on
	// top, in the caller's words when they gave any.
	required, problem := r.basisLenses(cand)
	if problem != nil {
		return domain.PromptInput{}, problem
	}

	var scope *domain.Scope
	if added := domain.Raised(required, selected); len(added) > 0 {
		scope = &domain.Scope{
			Required: required,
			Added:    added,
			Asked:    strings.TrimSpace(r.opts.Lens),
			Because:  strings.TrimSpace(r.opts.Because),
		}
	}

	// The tools the project declared run here, before the prompt is written: the
	// reviewer reads what is already known instead of paying to find it again.
	checks, off, problem := r.ranChecks()
	if problem != nil {
		return domain.PromptInput{}, problem
	}

	shownDiff, _ := sensitive.RedactDiff(cand.diff)
	activeFindings, preservedLenses, problem := r.correctionContext(selected)
	if problem != nil {
		return domain.PromptInput{}, problem
	}
	return domain.PromptInput{
		Brief:              cand.brief,
		Tree:               cand.tree,
		Base:               cand.base,
		Paths:              cand.paths,
		Diff:               shownDiff,
		Lenses:             bodies,
		Known:              known,
		KnownPasses:        cleanRows,
		Floor:              domain.FloorFor(cand.paths, cand.diff),
		Scope:              scope,
		Correction:         strings.TrimSpace(r.opts.Since),
		CorrectionFindings: activeFindings,
		PreservedLenses:    preservedLenses,
		Checks:             checks,
		ChecksOff:          off,
		FrozenTree:         r.frozen,
	}, nil
}

// correctionContext names the predecessor's open findings and the lenses whose
// prior passes stay untouched by this correction.
func (r *runner) correctionContext(selected []string) ([]string, []string, *Result) {
	if strings.TrimSpace(r.opts.Since) == "" {
		return nil, nil, nil
	}
	predecessor, problem := r.sinceVerdict()
	if problem != nil {
		return nil, nil, problem
	}
	var active []string
	for _, finding := range predecessor.Findings {
		if domain.IsDismissed(finding) || strings.TrimSpace(finding.Check) != "" {
			continue
		}
		row := ""
		switch {
		case strings.TrimSpace(finding.Path) != "":
			row = finding.Path
			if finding.Line > 0 {
				row += ":" + fmt.Sprint(finding.Line)
			}
		}
		if sev := strings.TrimSpace(string(finding.Severity)); sev != "" {
			if row != "" {
				row += " · "
			}
			row += sev
		}
		if lens := strings.TrimSpace(finding.Lens); lens != "" {
			if row != "" {
				row += " · "
			}
			row += lens
		}
		if why := strings.TrimSpace(finding.Why); why != "" {
			if row != "" {
				row += " · "
			}
			row += domain.ClipWhy(why)
		}
		if row != "" {
			active = append(active, row)
		}
	}
	chosen := make(map[string]bool, len(selected))
	for _, lens := range selected {
		chosen[strings.ToLower(strings.TrimSpace(lens))] = true
	}
	var preserved []string
	for _, lens := range predecessor.Lenses {
		if !chosen[strings.ToLower(strings.TrimSpace(lens))] {
			preserved = append(preserved, lens)
		}
	}
	return active, preserved, nil
}

// storedVerdict is the verdict this tree already holds, or nil when it holds none.
// A verdict that cannot be read blocks, because guessing would either pay twice or
// skip a lens nobody judged.
func (r *runner) storedVerdict(tree string) (*domain.Verdict, *Result) {
	rel, err := domain.Path(tree)
	if err != nil {
		return nil, nil
	}
	path := r.storePath(rel)
	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not check the review of this tree (%s): %s; fix the permissions and run odachi review again",
			rel, oneLine(err.Error())))
		return nil, &problem
	}
	if !exists {
		return nil, nil
	}

	data, err := r.files.Read(path)
	if err != nil {
		// A verdict that exists but cannot be read is not "no verdict": starting
		// paid reviewers and failing at the write would charge for nothing.
		problem := blocked(fmt.Sprintf("could not read the review of this tree (%s): %s; fix the permissions and run odachi review%s again",
			rel, oneLine(err.Error()), r.contextNext()))
		return nil, &problem
	}
	verdict, err := domain.Parse(data)
	if err != nil {
		problem := blocked(fmt.Sprintf("the review of this tree cannot be read (%s): %s; write it again with odachi review%s --attach <file>",
			rel, oneLine(err.Error()), r.contextNext()))
		return nil, &problem
	}
	verdict, _, note := r.effectiveStoredVerdict(tree, verdict)
	if note != "" {
		problem := blocked(note + "; no check dismissal was applied; fix or remove the sidecar and run odachi review again")
		return nil, &problem
	}
	return &verdict, nil
}

// storedLenses is what this tree's verdict already answered; a tree with no verdict
// answered nothing.
func storedLenses(stored *domain.Verdict) []string {
	if stored == nil {
		return nil
	}
	return stored.Lenses
}

// owedDraws is how many answers each selected lens still owes this run: the draws
// asked for minus the ones the tree's verdict already counted. A lens the verdict
// never answered owes every draw, and a lens that already holds enough owes none.
func owedDraws(selected []string, stored *domain.Verdict, runs int) map[string]int {
	owed := make(map[string]int, len(selected))
	for _, lens := range selected {
		name := strings.ToLower(strings.TrimSpace(lens))
		paid := 0
		if stored != nil {
			paid = stored.PaidFor(name)
		}
		if paid < runs {
			owed[name] = runs - paid
			continue
		}
		owed[name] = 0
	}
	return owed
}

// owing is the selected lenses that still owe an answer, in the order the evidence
// asked for them.
func owing(selected []string, owed map[string]int) []string {
	var todo []string
	for _, lens := range selected {
		if owed[strings.ToLower(strings.TrimSpace(lens))] > 0 {
			todo = append(todo, lens)
		}
	}
	return todo
}

// baseDiffersFromStored reports whether an invocation's base names a different
// judging question than the one a stored verdict answered (0488 T4): the
// invocation's resolved base against the stored verdict's repaired base -
// never spellings, so "HEAD" and its sha, a short sha and its full commit,
// or the empty tree in either object format are one base. An identical
// spelling is the same base (the default HEAD run already kept the stored
// base in spellings); a side that cannot be resolved or repaired answers
// false, which keeps today's behaviour instead of guessing a new question
// nobody can name.
func (r *runner) baseDiffersFromStored(stored *domain.Verdict, invocationBase string) bool {
	if stored == nil {
		return false
	}
	storedBase := strings.TrimSpace(stored.Base)
	invoked := strings.TrimSpace(invocationBase)
	if storedBase == "" || invoked == "" || invoked == storedBase {
		return false
	}
	repaired, ok := r.git.RepairedBase(r.opts.Dir, stored.Tree, storedBase)
	if !ok || strings.TrimSpace(repaired) == "" {
		return false
	}
	resolved, ok := r.resolvedBase(invoked)
	if !ok {
		return false
	}
	invokedEmpty := r.git.IsEmptyTree(r.opts.Dir, resolved)
	storedEmpty := r.git.IsEmptyTree(r.opts.Dir, repaired)
	if invokedEmpty || storedEmpty {
		return invokedEmpty != storedEmpty
	}
	return !strings.EqualFold(resolved, strings.TrimSpace(repaired))
}

// resolvedBase answers the commit a fresh invocation base names today: the
// empty-tree placeholder as-is -there is no commit to resolve it to- and
// any other spelling through git, the same resolution sealedBase seals
// with. false names no commit.
func (r *runner) resolvedBase(base string) (string, bool) {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		return "", false
	}
	if r.git.IsEmptyTree(r.opts.Dir, trimmed) {
		return trimmed, true
	}
	resolved, err := r.git.Resolve(r.opts.Dir, trimmed)
	if err != nil || strings.TrimSpace(resolved) == "" {
		return "", false
	}
	return strings.TrimSpace(resolved), true
}

// unanswered is the lenses a run still has to judge: the ones the evidence asks
// for minus the ones this tree's verdict already answered.
func unanswered(required, covered []string) []string {
	done := make(map[string]bool, len(covered))
	for _, lens := range covered {
		done[strings.ToLower(strings.TrimSpace(lens))] = true
	}
	var todo []string
	for _, lens := range required {
		if !done[strings.ToLower(strings.TrimSpace(lens))] {
			todo = append(todo, lens)
		}
	}
	return todo
}

// containsLens reports whether the lens is already answered.
func containsLens(lenses []string, lens string) bool {
	for _, seen := range lenses {
		if strings.EqualFold(strings.TrimSpace(seen), strings.TrimSpace(lens)) {
			return true
		}
	}
	return false
}

// joinReviewers names every reviewer once, in the order it first appeared.
//
// The field is one sealed string and the record's shape does not change: the names
// are separated by the " + " this app has always written, and a part already there
// is not written again. A correction used to append itself whole, so two judges
// and a few draws read as a paragraph of six (0284).
func joinReviewers(existing, incoming string) string {
	parts := make([]string, 0, 4)
	seen := make(map[string]bool, 4)
	for _, side := range []string{existing, incoming} {
		for _, name := range strings.Split(side, " + ") {
			name = strings.TrimSpace(name)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			parts = append(parts, name)
		}
	}
	return strings.Join(parts, " + ")
}

// mergeVerdicts adds the lenses a run just judged to the verdict this tree
// already had. The old rows are copied, never recomputed: the file grows by lens,
// and an answer that was already paid for is not replaced by a second opinion.
func mergeVerdicts(existing, incoming domain.Verdict) domain.Verdict {
	merged := existing
	merged.Findings = appendUnseenFindings(existing.Findings, incoming.Findings)
	merged.Passes = appendUnseenPasses(existing.Passes, incoming.Passes)
	merged.Lenses = append(append([]string{}, existing.Lenses...), incoming.Lenses...)
	merged.Draws = sumDraws(existing.Draws, incoming.Draws)
	// The same command asked again is the same reviewer: repeating its name would
	// read as a second judge, and a second draw is one judge reading twice. A
	// correction adds its own, and each one is named once: a paragraph of the same
	// two names is not a second opinion (0284).
	merged.Reviewer = joinReviewers(existing.Reviewer, incoming.Reviewer)
	// The digest sealed is the incoming half's, outright: a half that
	// measured the frozen candidate replaces an older measurement with its
	// own, and a half that measured none -an attached answer, a correction
	// for a new tree- seals none. Keeping the existing digest would describe
	// a different candidate than the one this half judged. A same-tree
	// top-up loses nothing: both halves measured the same frozen bytes.
	merged.Snapshot = incoming.Snapshot
	merged.At = incoming.At
	merged.Verdict = ""
	merged.Inspection = domain.MergeInspection(existing.Inspection, incoming.Inspection)

	models := make(map[string]string, len(existing.Models)+len(incoming.Models))
	for lens, model := range existing.Models {
		models[lens] = model
	}
	for lens, model := range incoming.Models {
		models[lens] = model
	}

	sources := make(map[string]domain.Source, len(existing.ModelSources)+len(incoming.ModelSources))
	for lens, source := range existing.ModelSources {
		sources[lens] = source
	}
	for lens, source := range incoming.ModelSources {
		sources[lens] = source
	}

	// A verdict written before the per-lens map carries one model for every lens
	// it covers. When the halves disagree, that attribution has to survive for
	// their lenses or the identity gate loses what it is asked to check: each
	// half speaks for the lenses it answered, and neither is the only one.
	for _, half := range []domain.Verdict{existing, incoming} {
		if half.Model == "" {
			continue
		}
		for _, lens := range half.Lenses {
			name := strings.ToLower(strings.TrimSpace(lens))
			if _, ok := models[name]; !ok {
				models[name] = half.Model
			}
		}
	}
	if len(models) == 0 {
		models = nil
	}
	merged.Models = models
	if len(sources) == 0 {
		sources = nil
	}
	merged.ModelSources = sources

	// The single-model field only survives when both halves agree on it.
	if existing.Model == "" || incoming.Model == "" || existing.Model != incoming.Model {
		merged.Model = ""
	}
	return merged
}

// appendUnique adds value when it is not there yet, keeping the first-seen order.
func appendUnique(values []string, value string) []string {
	for _, seen := range values {
		if seen == value {
			return values
		}
	}
	return append(values, value)
}

// appendUnseenFindings keeps every row the verdict already had and adds only the
// defects it did not name. A defect is identified by its file, bytes, lens, place
// and severity -never by the sentence that describes it-, so a second draw of the
// same judge repeats a defect or says something new, and repeating it pays one row.
// The words of the row that already stood survive: they are what the first payment
// bought, and the second draw's sentence is a rewording, not a new fact. One
// exception (0500 correction 27): a standing incoming row replaces a dismissed
// existing row at the same key — the fresh row already survived inherit's
// novelty test, and first-wins dedup must not bury it behind its twin.
func appendUnseenFindings(existing, incoming []domain.Finding) []domain.Finding {
	merged := append([]domain.Finding{}, existing...)
	seen := make(map[string]bool, len(existing))
	for _, finding := range existing {
		seen[findingKey(finding)] = true
	}
	for _, finding := range incoming {
		key := findingKey(finding)
		if seen[key] {
			if !domain.IsDismissed(finding) {
				for i := range merged {
					if findingKey(merged[i]) == key && domain.IsDismissed(merged[i]) {
						merged[i] = finding
						break
					}
				}
			}
			continue
		}
		seen[key] = true
		merged = append(merged, finding)
	}
	return merged
}

// appendUnseenPasses is the same rule for a clean row: one file audited under one
// lens is one row, however many draws audited it.
func appendUnseenPasses(existing, incoming []domain.Pass) []domain.Pass {
	merged := append([]domain.Pass{}, existing...)
	seen := make(map[string]bool, len(existing))
	for _, pass := range existing {
		seen[passKey(pass)] = true
	}
	for _, pass := range incoming {
		key := passKey(pass)
		if seen[key] {
			continue
		}
		seen[key] = true
		merged = append(merged, pass)
	}
	return merged
}

// sumDraws adds the answers each half paid for: a lens drawn three times across two
// runs is three draws, never one and one that a reader has to add up.
func sumDraws(existing, incoming map[string]int) map[string]int {
	if len(existing) == 0 && len(incoming) == 0 {
		return nil
	}
	sum := make(map[string]int, len(existing)+len(incoming))
	for lens, count := range existing {
		sum[lens] = count
	}
	for lens, count := range incoming {
		sum[lens] += count
	}
	return sum
}

// refute prints the refuter's prompt for a verdict someone already filed. It is
// the other half of the review: the reviewer argues that something is wrong, and
// the refuter has to be able to show, with a line of the diff, that it is not.
func (r *runner) refute() Result {
	// The evidence is the diff in front of you. Without one there is nothing to
	// cite, and a refutation without a citation is a vote, not a review.
	cand, problem := r.candidate()
	if problem != nil {
		return *problem
	}

	tree := cand.tree

	verdict, problem := r.namedVerdict(r.opts.Refute, tree)
	if problem != nil {
		return *problem
	}

	evidence := domain.CitationEvidence{Tree: tree, Diff: cand.diff}
	existing, _ := r.storedRefutations(tree, verdict.Findings, evidence)
	if _, blocking := domain.BlockingAfter(verdict.Findings, existing, evidence); !blocking {
		return nothingToRefute(tree)
	}
	witness, refusal := r.nextRefutationRound(tree)
	if refusal != "" {
		return blocked(refusal + "; the reviewer was not started")
	}
	if witness == 0 {
		return blocked(fmt.Sprintf("this tree already has %d refutations and %d is the ceiling: the finding they did not lift needs a fix, not another witness",
			domain.MaxWitnesses, domain.MaxWitnesses))
	}

	text := domain.RefutePrompt(domain.RefuteInput{
		Tree:     tree,
		Base:     cand.base,
		Reviewer: verdict.Reviewer,
		Findings: verdict.Findings,
		Diff:     cand.diff,
		Witness:  witness,
	})

	return Result{
		Code:    CodeOK,
		Message: "refuter prompt for tree " + tree,
		Prompt:  text,
		Lenses:  verdict.Lenses,
	}
}

// attach stores a document someone already wrote — an agent, or a human. The file
// is validated before anything is written: a verdict the tool half-understands
// stored under a tree's name would claim more than it can back.
//
// Two documents can be attached: a verdict, and a refutation. They share no key
// and both are decoded strictly, so `Sniff` says which one this is instead of the
// tool guessing from the file name.
func (r *runner) attach() Result {
	if sensitive.Path(filepath.ToSlash(r.opts.Attach)) {
		return blocked(fmt.Sprintf("the attach path %s is sensitive; choose another file and run odachi review%s --attach <path> again", r.opts.Attach, r.contextNext()))
	}
	data, err := r.files.Read(explicitPath(r.opts.Dir, r.opts.Attach))
	if err != nil {
		return blocked(fmt.Sprintf("could not read the verdict %s: %s; check the path", r.opts.Attach, oneLine(err.Error())))
	}

	if domain.Sniff(data) == domain.KindRefutation {
		refutation, err := domain.ParseRefutation(data)
		if err != nil {
			return r.refused(r.opts.Attach, err.Error())
		}
		return r.storeRefutation(refutation, "")
	}

	parsed, err := domain.Parse(data)
	if err != nil {
		return r.refused(r.opts.Attach, err.Error())
	}
	if err := parsed.Validate(); err != nil {
		return r.refused(r.opts.Attach, err.Error())
	}
	// A model is an identifier: it replaces {model} inside a reviewer command, and
	// a correction merges it into the lens table, which refuses a display name
	// later -when the verdict is stored and nothing can be done about it-. The
	// attach refuses it here, before the write (0184).
	if _, err := domain.NormalizeModel(parsed.Model); err != nil {
		return r.refused(r.opts.Attach, err.Error())
	}
	// The --model flag beside --attach is checked the same way, before the
	// write: it is stamped into the verdict, so a display name with spaces
	// would be stored as an identity nobody can compare.
	if _, err := domain.NormalizeModel(r.opts.Model); err != nil {
		return r.refused(r.opts.Attach, err.Error())
	}

	invokedBase, problem := r.invocationBase()
	if problem != nil {
		return *problem
	}
	change, problem := r.resolveChange(invokedBase, r.opts.ChangeBase)
	if problem != nil {
		return *problem
	}
	return r.store(parsed, change.Base, nil)
}

// reviewerCommand is the command that actually runs for one model group: --exec
// with {model} replaced by the identity this group is judged with. A command that
// asks for a model odachi cannot name is refused instead of started, because a
// verdict from another model is a review nobody asked for. A model the host
// serves a provider for but no longer lists is refused here too: the call is
// paid for the moment it starts, and the catalog is a question the host answers
// before the money.
func (r *runner) reviewerCommand(model string, lenses []string) (string, string, *Result) {
	asks := strings.Contains(r.opts.Exec, modelToken)

	model = strings.TrimSpace(model)
	if model == "" && asks {
		model = r.hostModelFor()
	}
	// The model replaces {model} inside a command line: an identifier that looks
	// like shell code is refused instead of run.
	checked, err := domain.NormalizeModel(model)
	if err != nil {
		res := blocked(oneLine(err.Error()) + "; the reviewer was not started")
		return "", "", &res
	}
	model = checked

	switch {
	case asks && model == "":
		res := blocked("--exec asks for " + modelToken + " and no model is known: pass --model <provider/model#variant>, name one in " + domain.ModePath + " or set ODACHI_MODEL; the reviewer was not started")
		return "", "", &res
	case !asks && model != "":
		res := blocked("a model was given (" + model + ") but --exec has no " + modelToken + " placeholder, so it would change nothing: add it to the command or drop the assignment; the reviewer was not started")
		return "", "", &res
	}

	if asks && r.modelFromProject(lenses, model) {
		if problem := r.modelNotServed(model, lenses); problem != nil {
			return "", "", problem
		}
	}

	return strings.ReplaceAll(r.opts.Exec, modelToken, model), model, nil
}

// modelFromProject answers whether this model is the one the project's lens table
// chose. The preflight protects that automatic choice: --model is the human's
// explicit override for one run and the session's model is the host's own, so
// neither is refused because a catalog OpenCode wrote does not know it.
func (r *runner) modelFromProject(lenses []string, model string) bool {
	identity := domain.ModelIdentity(model)
	// The reviewer is the project's default for every lens without a line, so
	// it is the project's choice exactly as a lens line is (0519).
	if domain.ModelIdentity(r.opts.Reviewer) == identity {
		return true
	}
	for _, lens := range lenses {
		if domain.ModelIdentity(r.opts.LensModels[strings.ToLower(strings.TrimSpace(lens))]) == identity {
			return true
		}
	}
	return false
}

// modelNotServed refuses a model the host serves a provider for but does not
// list. A provider the host does not know is left to the command: the catalog is
// OpenCode's, and another CLI may serve a model OpenCode never heard of. A host
// that cannot list its models refuses nothing, because a failed probe is not a
// retired model.
func (r *runner) modelNotServed(model string, lenses []string) *Result {
	catalog, known := r.hostModelsFor()
	if !known {
		return nil
	}

	identity := domain.ModelIdentity(model)
	provider, _, found := strings.Cut(identity, "/")
	if !found {
		return nil
	}

	served, listed := false, false
	for _, entry := range catalog {
		other, _, ok := strings.Cut(domain.ModelIdentity(entry), "/")
		if !ok || other != provider {
			continue
		}
		served = true
		if domain.ModelIdentity(entry) == identity {
			listed = true
			break
		}
	}
	if !served || listed {
		return nil
	}

	res := blocked(r.notServedLine(lenses, model))
	return &res
}

// notServedLine names what a human needs to fix the line: the lens, the model,
// the line that chose it, and the same options a failed reviewer names. It never
// switches by itself.
func (r *runner) notServedLine(lenses []string, model string) string {
	var out strings.Builder

	out.WriteString("the review asks " + strings.Join(lenses, ", ") + " for " + model)
	if source := r.modelSource(lenses); source != "" {
		out.WriteString(" (from " + source + ")")
	}
	out.WriteString(", and the host does not list it")
	out.WriteString(r.optionsLine(model))
	out.WriteString("; the reviewer was not started")

	return out.String()
}

// optionsLine names what a human can do when a reviewer does not answer: the
// session's model, the models the host serves, and the three ways to switch.
// It names them and chooses none. The ways to switch are known even when the
// host says nothing - they are a flag, the project's file and a variable, not a
// catalog entry -, so a failure with no host still has a way out.
func (r *runner) optionsLine(model string) string {
	var out strings.Builder

	if session := r.hostModelFor(); session != "" && domain.ModelIdentity(session) != domain.ModelIdentity(model) {
		out.WriteString("; the session's model is " + session)
	}
	catalog, known := r.hostModelsFor()
	if known {
		if len(catalog) > 0 {
			const shownModels = 8
			shown := catalog
			if len(shown) > shownModels {
				shown = shown[:shownModels]
			}
			out.WriteString("; the host serves: " + strings.Join(shown, ", "))
			if extra := len(catalog) - len(shown); extra > 0 {
				out.WriteString(" and " + strconv.Itoa(extra) + " more")
			}
		}
	}

	out.WriteString("; switch with --model, " + domain.ModePath + " or ODACHI_MODEL - the tool does not switch by itself")
	return out.String()
}

// validateCommand refuses a command that cannot run, before the store exists. The
// per-group command does it again with the model it resolved; this one exists so a
// refusal writes nothing, which is the promise the store's preparation depends on.
func (r *runner) validateCommand() *Result {
	asks := strings.Contains(r.opts.Exec, modelToken)
	// The reviewer is a model this project declared, like a lens line: a
	// command that asks for {model} is satisfied by it, and one that does not
	// is refused before the store exists instead of after the candidate is
	// frozen (0519).
	assigned := strings.TrimSpace(r.opts.Model) != "" || strings.TrimSpace(r.opts.Reviewer) != ""
	for _, model := range r.opts.LensModels {
		if strings.TrimSpace(model) != "" {
			assigned = true
			break
		}
	}

	switch {
	case asks && !assigned:
		host := ""
		if r.host != nil {
			host = strings.TrimSpace(r.host.Model(r.opts.Dir))
		}
		if host == "" {
			res := blocked("--exec asks for " + modelToken + " and no model is known: pass --model <provider/model#variant>, name one in " + domain.ModePath + " or set ODACHI_MODEL; the reviewer was not started")
			return &res
		}
	case !asks && assigned:
		res := blocked("a model is assigned (--model or " + domain.ModePath + ") but --exec has no " + modelToken + " placeholder, so it would change nothing: add it to the command or drop the assignment; the reviewer was not started")
		return &res
	}
	return nil
}

// modelFor is the model that judges one lens: --model wins for one run, then the
// project's table, and otherwise the host's answer when the command asks for it.
// It resolves the host here, not later, because two lenses that end up on the same
// model must be one group: two groups would be two calls paid for one answer.
func (r *runner) modelFor(lens string) string {
	if model := strings.TrimSpace(r.opts.Model); model != "" {
		return model
	}
	if model := strings.TrimSpace(r.opts.LensModels[strings.ToLower(strings.TrimSpace(lens))]); model != "" {
		return model
	}
	if model := strings.TrimSpace(r.opts.Reviewer); model != "" {
		return model
	}
	if strings.Contains(r.opts.Exec, modelToken) {
		return r.hostModelFor()
	}
	return ""
}

// hostModelFor is the session's model, asked once.
func (r *runner) hostModelFor() string {
	if r.hostAsked {
		return r.hostModel
	}
	r.hostAsked = true
	if r.host != nil {
		r.hostModel = strings.TrimSpace(r.host.Model(r.opts.Dir))
	}
	return r.hostModel
}

// hostModelsFor is the host's catalog, asked once: a message that names the
// options must not pay a probe per lens, and two lenses on one model must see
// the same list.
func (r *runner) hostModelsFor() ([]string, bool) {
	if r.modelsAsked {
		return r.hostModels, r.hostModelsKnown
	}
	r.modelsAsked = true
	if r.host != nil {
		r.hostModels, r.hostModelsKnown = r.host.Models(r.opts.Dir)
	}
	return r.hostModels, r.hostModelsKnown
}

// lensGroup is the lenses one reviewer run covers: they share a model, so they
// share a command. One group is one call to the model the human pays for.
type lensGroup struct {
	model  string
	lenses []string
}

// lensGroups groups the lenses by the model that judges them, in the order their
// first lens appears, so a run is deterministic.
// lensGroups splits the lenses the candidate requires into the calls a review
// pays for: one per lens. A group of four lenses is one long answer that shares a
// single deadline and a single prompt, and a model that reasons past the deadline
// costs the whole run; a lens alone gets the whole budget, its own prompt and its
// own answer, and the store already merges one run's lenses into the verdict this
// tree holds. The model is resolved per lens, so a project that names another
// model for one lens pays that model only for it.
func (r *runner) lensGroups(lenses []string) []lensGroup {
	groups := make([]lensGroup, 0, len(lenses))
	for _, lens := range lenses {
		name := strings.ToLower(strings.TrimSpace(lens))
		if name == "" {
			continue
		}
		groups = append(groups, lensGroup{model: r.modelFor(name), lenses: []string{name}})
	}
	return groups
}

// execTimeout is the budget one answer gets: the caller's number when it named
// one, the default otherwise. Both the call and the message that reports a
// timeout read this one answer, so a run never says 600 while it waited 1800.
func (r *runner) execTimeout() int {
	if r.opts.Timeout > 0 {
		return r.opts.Timeout
	}
	return ExecTimeoutSeconds
}

// execTimeoutFor is execTimeout for one prompt: an explicit budget wins, and a
// default scales with the prompt size so a large question earns more than the
// shipped 600s.
func (r *runner) execTimeoutFor(prompt string) int {
	if r.opts.Timeout > 0 {
		return r.opts.Timeout
	}
	return defaultExecTimeout(prompt)
}

// timeoutIsDefault reports whether nobody named this run's budget: neither the
// --timeout flag nor lens_timeout_s supplied it, and a direct caller set no
// Timeout either. Only a default budget earns the timeout retry, because the
// default is odachi's guess -a named number is the human's measurement, and a
// retry at double would override it (0489).
func (r *runner) timeoutIsDefault() bool {
	return !r.opts.TimeoutExplicit && r.opts.Timeout == 0
}

// retryBudget is the budget a timed-out default attempt is retried at: double
// the effective budget, capped at the most one lens answer may take. The
// default doubles to 1200 and never meets the cap today; the cap is what a
// future, larger default would meet, and it is pinned at this seam rather
// than by a run no caller can name yet.
func retryBudget(effective int) int {
	doubled := effective * 2
	if doubled > domain.MaxLensTimeout {
		return domain.MaxLensTimeout
	}
	return doubled
}

// exec runs one reviewer per model group. The units of one round are paid at the
// same time and their answers are stored in unit order; a unit that fails does
// not throw away the ones that answered: what a reviewer answered is already paid
// for, and the store grows by lens.
func (r *runner) exec() (result Result) {
	// The candidate comes first: without a diff there is nothing to review, and a
	// reviewer must not be started to review nothing. It is read once, so every
	// group judges the same bytes.
	// The command is judged before the store exists: a placeholder nobody can fill
	// is a reviewer that must not be started, and a refused run writes nothing.
	if problem := r.validateCommand(); problem != nil {
		return *problem
	}

	cand, problem := r.candidateForReview()
	if problem != nil {
		return *problem
	}

	// The candidate the prompt names is the one every answer belongs to: the groups
	// are filed under it whatever the reviewer leaves behind. rel is computed once,
	// from the same tree, so a failure names the file that holds what landed.
	rel, err := domain.Path(cand.tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing")
	}

	// required is what the evidence asks for, before any flag adds to it: the
	// scope record is the difference between this and what the run was told to
	// judge, so the two are measured from the same reading of the candidate.
	required, problem := r.basisLenses(cand)
	if problem != nil {
		return *problem
	}
	selected, problem := r.selectLenses(cand)
	if problem != nil {
		return *problem
	}
	// The refusal comes before the money: a reviewer that already ran cannot be
	// un-paid, so the words are asked for where the selection is made.
	if problem := r.widenedRefusal(cand.tree, required, selected); problem != nil {
		return *problem
	}

	// A verdict for this tree may be incomplete, and a run never answers twice the
	// lenses already answered: the store grows by lens, it is not rewritten. With
	// --runs the answer is a count, so a lens paid by one draw still owes the two a
	// run of three asks for, and the run pays only those.
	stored, problem := r.storedVerdict(cand.tree)
	if problem != nil {
		return *problem
	}
	// The verdict file this run found, byte for byte. A run that merges its
	// answers into that file and then sees the frozen candidate move owes
	// the store its pre-run state: the refusal claims no verdict was stored
	// by this run, and that sentence is only true once the file is restored
	// -the exact bytes written back, or removed when none existed-.
	var preRunVerdict []byte
	preRunVerdictFound := false
	if stored != nil {
		data, err := r.files.Read(r.storePath(rel))
		if err != nil {
			return blocked("could not read the verdict this tree already holds (" + r.storeLabel(rel) + "): " +
				oneLine(err.Error()) + "; the reviewer was not started: run odachi review again")
		}
		preRunVerdict, preRunVerdictFound = data, true
	}
	covered := storedLenses(stored)
	owed := owedDraws(selected, stored, r.opts.Runs)
	// A different base is a new judging question (0488 T4): the selected lenses
	// owe the draws this invocation asks, whatever the old base paid, and the
	// answers union into the stored verdict under the new base. MaxRuns caps
	// one invocation's --runs, not the count accumulated across bases, so a
	// lens at the ceiling still pays its new-base draws and the count grows.
	if r.baseDiffersFromStored(stored, cand.base) {
		for _, lens := range selected {
			owed[strings.ToLower(strings.TrimSpace(lens))] = r.opts.Runs
		}
	}
	todo := owing(selected, owed)
	if len(todo) == 0 {
		rel, err := domain.Path(cand.tree)
		if err != nil {
			return blocked(oneLine(err.Error()) + "; I wrote nothing")
		}
		// Nothing to answer is not "already answered": a documents-only candidate
		// has no lens at all, and claiming a verdict exists would send the human
		// looking for a file nobody wrote.
		if len(selected) == 0 {
			// A correction over a documents-only delta carries the
			// predecessor's verdict to this tree instead of refusing for
			// a lens nobody owes (0488 T3).
			if strings.TrimSpace(r.opts.Since) != "" && len(required) == 0 {
				return r.carrySince(cand)
			}
			return nothingDue(domain.Reason(cand.paths, cand.diff))
		}
		return r.nothingOwed(r.storeLabel(rel), selected, stored, r.opts.Runs)
	}
	// The lenses the tree already answered that this run is not paying again: what
	// a failure counts as saved before the first answer lands.
	settled := unanswered(covered, todo)

	// The reviewer reads a frozen copy of these exact bytes, not the worktree: a
	// worktree that moves while the model answers would make the verdict name one
	// tree and the reviewer have read another. The copy lives inside a directory
	// this run owns and is not the only thing there: the rule that confines the
	// model to it is written beside it, because a boundary in a prompt is a
	// sentence and the client is what enforces one. It is made here, after every
	// reason not to run a reviewer: a candidate nobody judges has no run.
	// The sweep comes first, before this run makes its candidate: a cleanup
	// an earlier run could not finish left its frozen copy in the temp
	// folder, and this run is the one that can take it. What it removed is
	// named in the result's Lines on every exit from here — report-only,
	// like a failed cleanup — and nothing is named when nothing was stale.
	swept := r.git.SweepStaleCandidates()
	defer func() {
		if line := sweptCandidatesLine(swept); line != "" {
			result.Lines = append(result.Lines, line)
		}
	}()
	run, frozen, err := r.git.ArchiveRun(r.opts.Dir, cand.tree)
	if err != nil {
		return blocked("could not freeze the candidate for the reviewer: " + oneLine(err.Error()) +
			"; check the permissions and run odachi review again")
	}
	// A cleanup that fails leaves the frozen copy under %TEMP% — on Windows a
	// stopped reviewer still holding handles does exactly that — so the
	// failure is named in the result's Lines, never swallowed. It is
	// report-only: the stored verdict, the message and the code are the ones
	// this run already produced, success or refusal alike, and the named
	// result is what lets this defer add the line on every exit from here.
	defer func() {
		if line := discardLeftover(run, r.git.Discard(run)); line != "" {
			result.Lines = append(result.Lines, line)
		}
	}()
	if carried, carriedErr := scope.CarriesOwnRule(frozen, r.files.Exists); carriedErr != nil {
		return blocked("could not check the frozen candidate for its own client configuration: " + oneLine(carriedErr.Error()) +
			"; the reviewer was not started: run odachi review again")
	} else if carried != "" {
		return blocked("the candidate carries its own " + scope.FileName + " at " + carried +
			": the client reads the nearest configuration, so the candidate's is discovered after the rule written beside it and wins" +
			"; the reviewer was not started: remove it from the candidate and run odachi review again")
	}
	if err := r.files.Write(filepath.Join(run, scope.FileName), scope.Render()); err != nil {
		return blocked("could not write the rule that confines the reviewer: " + oneLine(err.Error()) +
			"; the reviewer was not started: run odachi review again")
	}
	r.frozen = frozen
	r.access = canary.Read(r.files, frozen, cand.paths)

	// The frozen candidate is measured before any reviewer is paid: the digest
	// taken here is the identity every answer will be sealed under, and a
	// candidate nobody can measure is refused before the money, exactly like
	// a candidate nobody could freeze.
	if problem := r.measureFrozen(); problem != nil {
		return *problem
	}

	// Every group is resolved before any of them runs: a group that cannot name
	// its model must not be discovered after another one was paid for.
	commands := map[string]string{}
	resolved := map[string]string{}
	for _, group := range r.lensGroups(todo) {
		command, model, problem := r.reviewerCommand(group.model, group.lenses)
		if problem != nil {
			return *problem
		}
		commands[group.model] = command
		resolved[group.model] = model
	}

	// A draw is one answer per lens, and the draw that pays the second answer carries
	// only the lenses that still owe one: a lens already paid to N is never asked
	// again just because it shares a call with a lens that owes another. The rounds
	// are built before anything runs, so a prompt that does not fit is refused before
	// the first command is paid for.
	depth := 0
	for _, lens := range todo {
		if owed[strings.ToLower(strings.TrimSpace(lens))] > depth {
			depth = owed[strings.ToLower(strings.TrimSpace(lens))]
		}
	}
	var drawn []drawing
	var prompts []string
	for n := 1; n <= depth; n++ {
		due := dueDraws(todo, owed, n)
		if len(due) == 0 {
			break
		}
		groups := r.lensGroups(due)
		groupCommands := make([]string, len(groups))
		groupModels := make([]string, len(groups))
		for i, group := range groups {
			groupCommands[i] = commands[group.model]
			groupModels[i] = resolved[group.model]
		}
		// The prompt is what the reviewer is paid for, and its size is the one thing
		// odachi knows before spending anything: a model that stalls at a size does
		// not answer late, it does not answer at all. A candidate whose prompt does
		// not fit the project's limit is reviewed in parts -each one a reviewer of
		// its own, with the group's lenses and model- and the store merges their
		// answers into the tree's one verdict.
		units, problem := r.units(cand, groups, groupCommands, groupModels)
		if problem != nil {
			return *problem
		}
		for _, unit := range units {
			prompts = append(prompts, unit.prompt)
		}
		drawn = append(drawn, drawing{n: n, of: depth, units: units})
	}
	if problem := r.promptTooBig(prompts); problem != nil {
		return *problem
	}

	// landed is what this run answered; notes is what each store reported about
	// the file it wrote. A failure counts both to say what the tree holds.
	var landed []string
	var notes []string
	var last Result
	// Every unit is asked as many times as --runs asked for: a draw is one answer,
	// and one answer is one sample of a judge, not a verdict about the tree.
	for _, round := range drawn {
		// The paid calls of this round are prepared first, in unit order, and then
		// they run at the same time: the four lenses are four reviewers, and the wall
		// clock is the slowest of them, not their sum. Only the call is concurrent -
		// everything it leaves in the store is processed below, in unit order, where
		// this run already kept it single-threaded.
		units, problem := r.prepareRound(cand.tree, round)
		if problem != nil {
			return *problem
		}
		answers := r.payRound(units)

		// The frozen candidate is re-measured as soon as the round has answered
		// and before anything it paid for is stored: a candidate that moved
		// under the reviewers voids every answer of this round. An earlier
		// round may already have merged into the stored verdict, so the
		// refusal first restores the file to its pre-run bytes: what the
		// store holds afterwards is the verdict this run found.
		if problem := r.frozenMovedResult(rel, preRunVerdict, preRunVerdictFound); problem != nil {
			return *problem
		}

		// One answer to one lens is one draw, however many parts it was asked in: the
		// parts of a round are one response, and the count is per response.
		stamped := make(map[string]bool, len(round.units))
		// fail is the first unit of this round the run could not use. The rest of the
		// round is still processed: an answer that was paid for lands even after
		// another unit failed, and the result is built once the round is done, with
		// the count of what it holds.
		var fail func(landed []string) Result
		// refuted is the refutation this round stored, if any: it is the answer the
		// round reports once every other unit's paid answer has landed beside it.
		var refuted *Result

		for ui, unit := range round.units {
			// The merged coverage of a correction is the last unit's question: a round
			// lands every lens it was asked for before its last unit stores, so that is
			// where the whole feature is validated. An earlier unit answers only the
			// rows it was asked for, and a row a later unit will answer must not refuse
			// it. A later round re-answers the same rows, never new ones.
			final := ui == len(round.units)-1
			paid := draw{unit: unit, n: round.n, of: round.of}
			command := units[ui].command
			group := lensGroup{lenses: unit.lenses, model: unit.model}
			answerRel, answerPath := units[ui].answerRel, units[ui].answerPath

			// The command is a reviewer, so it gets the prompt the verb prints, for the
			// lenses this group owns. The text was built and measured before any group
			// ran: a reviewer started without one reviews whatever it decides to look
			// at, and that is not the candidate this verdict is filed under.
			text := units[ui].prompt
			answer := answers[ui]

			// A retry that happened is named however this unit ends: here, where
			// a landed answer keeps it as a note beside the verdict, and in the
			// timeout refusal below, where the retry is the last thing the run
			// tried. The lens is the group's, the budgets are the two attempts'.
			if answer.retryBudget > 0 {
				notes = appendUnique(notes, fmt.Sprintf("%s did not finish in %ds; retried once at %ds", strings.Join(group.lenses, ", "), answer.firstBudget, answer.retryBudget))
			}

			// The question is filed once it has been sent, whatever came back: the bytes
			// that produced a verdict - or a failure - are the only way to read the run
			// again without regenerating them, and a command that never started was
			// handed nothing to file.
			if answer.err == nil {
				// A store that cannot hold the question says so and keeps going: the
				// answer is the paid thing, and throwing it away to report a missing
				// file would be the same loss this feature exists to prevent. A
				// question already filed for this tree is kept, not replaced: the
				// record of what was asked stays the first one.
				if writeErr := r.publish(r.storePath(units[ui].promptRel), []byte(text)); writeErr != nil && !errors.Is(writeErr, ErrAlreadyPublished) {
					notes = appendUnique(notes, "the prompt could not be filed in "+r.storeLabel(units[ui].promptRel)+": "+oneLine(writeErr.Error()))
				}
			}
			// The answer is stdout, unless the command was given a file to write it
			// in. Then the file is the answer and stdout is only diagnosis: a reviewer
			// that prints a banner, a spinner or its own logs keeps its answer readable.
			diagnosis := answer.stdout
			if answer.stderr != "" {
				diagnosis += answer.stderr
			}
			// A draw that does not answer leaves what the round landed: the sentence
			// names the draw that was lost and how many the lens holds, and the run
			// stops blocked, because the verb did not do what it was asked even though
			// the store kept what it paid for.
			lost := func(reason string, saved []string) string {
				return reason + r.lostDraw(len(saved), paid, group)
			}
			remember := func(build func(saved []string) Result) {
				if fail == nil {
					fail = build
				}
			}
			switch {
			case answer.err != nil:
				remember(func(saved []string) Result {
					return r.stoppedWithAnswer(lost(command+" did not give a verdict for "+r.judgeLine(group.lenses, unit.model)+": could not run the reviewer: "+oneLine(answer.err.Error())+r.optionsLine(unit.model), saved), diagnosis, rel, answerPath, answerRel, len(settled), selected, todo, saved)
				})
				continue
			case answer.timedOut:
				remember(func(saved []string) Result {
					// The budget named is the one the last attempt waited: the
					// named one, or the retry's when a default timeout was
					// retried -and then both budgets are said, so the refusal
					// never reads as if 1200 were the number nobody chose.
					budget := r.execTimeout()
					if answer.budget > 0 {
						budget = answer.budget
					}
					retryClause := ""
					if answer.retryBudget > 0 {
						budget = answer.retryBudget
						retryClause = fmt.Sprintf("; retried once at %ds after %ds at the default budget", answer.retryBudget, answer.firstBudget)
					}
					reason := fmt.Sprintf("%s did not give a verdict for %s: the review did not finish in %ds%s", command, r.judgeLine(group.lenses, unit.model), budget, retryClause)
					return r.stoppedWithAnswer(lost(reason+r.optionsLine(unit.model), saved), diagnosis, rel, answerPath, answerRel, len(settled), selected, todo, saved)
				})
				continue
			case answer.exitCode != 0:
				remember(func(saved []string) Result {
					return r.stoppedWithAnswer(lost(fmt.Sprintf("%s did not give a verdict for %s: the reviewer exited with code %d", command, r.judgeLine(group.lenses, unit.model), answer.exitCode)+r.optionsLine(unit.model), saved), diagnosis, rel, answerPath, answerRel, len(settled), selected, todo, saved)
				})
				continue
			}

			answerText := answer.stdout
			if answerPath != "" {
				data, problem := r.answerFrom(answerRel, answerPath, command)
				if problem != nil {
					remember(func(saved []string) Result {
						return r.stopped(lost(problem.Message, saved), diagnosis, rel, len(settled), selected, todo, saved)
					})
					continue
				}
				answerText = data
			}

			// A refutation is an answer too, and it is stored beside the verdict it judges.
			if domain.Sniff([]byte(answerText)) == domain.KindRefutation {
				refutation, err := domain.ParseRefutation([]byte(answerText))
				if err != nil {
					remember(func(saved []string) Result {
						return r.unreadable(lost(command+" did not give a verdict: "+err.Error(), saved), diagnosis, []byte(answerText), rel, len(settled), selected, todo, saved)
					})
					continue
				}
				// The refuter may have moved the worktree too; what it cites is the diff
				// it was given, and the file is filed under the tree that exists now.
				r.afterReviewer()
				// A refutation is the answer this round asked for, and the other units
				// were already paid for: store it, let their answers land, and report
				// the refutation once the round is done. A refutation that did not
				// store is a failure like the others and keeps the round going.
				storedRefutation := r.storeRefutation(refutation, command)
				if storedRefutation.Code != CodeOK {
					remember(func([]string) Result { return storedRefutation })
					continue
				}
				if answerPath != "" {
					// The refutation is the verdict file now; this one was scaffolding.
					if err := r.files.Remove(answerPath); err != nil {
						storedRefutation.Lines = append(storedRefutation.Lines, "the answer file stayed in "+r.storeLabel(answerRel)+": "+oneLine(err.Error()))
					}
				}
				if refuted == nil {
					refuted = &storedRefutation
				}
				continue
			}

			parsed, err := domain.Parse([]byte(answerText))
			if err != nil {
				remember(func(saved []string) Result {
					return r.unreadable(lost(command+" did not give a verdict: "+err.Error()+"; expected the verdict JSON on stdout or in the "+answerToken+" file; the command receives {prompt} and "+modelToken, saved), diagnosis, []byte(answerText), rel, len(settled), selected, todo, saved)
				})
				continue
			}
			// The command is the reviewer: it is the one fact the tool knows about an
			// answer that came out of a shell.
			if strings.TrimSpace(parsed.Reviewer) == "" {
				parsed.Reviewer = command
			}
			// The identity that judged, when the command named one. It is the reviewer's
			// own declaration, and the gate compares it with the proof's. It comes from
			// the resolution of THIS group, not from a field the last one wrote.
			parsed.Model = unit.model
			// The snapshot digest is the tool's measurement of the frozen
			// candidate, taken before this answer was paid for: stamped here,
			// the way the model is, because a digest the reviewer claims for
			// itself is a claim about bytes nobody measured.
			parsed.Snapshot = r.snapshotDigest
			// Check rows belong to the deterministic tools, never to reviewer JSON.
			// A claim about a command is judged against what this run measured before
			// the row is dropped: one that names a passing check, or a check nobody
			// ran, is a claim no measurement stands behind.
			results, _, problem := r.ranChecks()
			if problem != nil {
				refusal := *problem
				remember(func([]string) Result { return refusal })
				continue
			}
			if err := reviewerCheckClaims(parsed.Findings, r.opts.Checks, results); err != nil {
				remember(func(saved []string) Result {
					return r.unreadable(lost(command+" did not give a verdict: "+err.Error(), saved), diagnosis, []byte(answerText), rel, len(settled), selected, todo, saved)
				})
				continue
			}
			// The proof is judged in storeIn, after Earned: the same answer has to
			// reach one verdict through either door, and only the store knows which
			// findings still request changes.
			parsed.Findings = withoutReviewerCheckRows(parsed.Findings)
			if err := parsed.Validate(); err != nil {
				remember(func(saved []string) Result {
					return r.unreadable(lost(command+" did not give a verdict: "+err.Error(), saved), diagnosis, []byte(answerText), rel, len(settled), selected, todo, saved)
				})
				continue
			}
			// The per-lens map is what lets the identity gate judge each lens on its
			// own: this group's lenses were judged by this group's model.
			if parsed.Model != "" {
				if parsed.Models == nil {
					parsed.Models = map[string]string{}
				}
				if parsed.ModelSources == nil {
					parsed.ModelSources = map[string]domain.Source{}
				}
				for _, lens := range group.lenses {
					parsed.Models[lens] = parsed.Model
					if source := r.modelSourceFor(lens, parsed.Model); source != "" {
						parsed.ModelSources[lens] = source
					}
				}
			}

			// One landing is one answer: the count a lens carries grows by one per
			// draw, and a later run's top-up adds to what the file already counted. A
			// part of the same round is not a second answer, so it does not count
			// twice.
			if parsed.Draws == nil {
				parsed.Draws = map[string]int{}
			}
			for _, lens := range group.lenses {
				if stamped[lens] {
					continue
				}
				parsed.Draws[lens] = 1
				stamped[lens] = true
			}

			// The lenses are the ones this reviewer was asked to answer, not the ones
			// it claims: the tool stamps them. The answer is written before the next
			// group starts, under the candidate the prompt named, so a later failure
			// cannot lose it and a reviewer's edits cannot move it. The collision that
			// stops paying twice for a lens allows the ones this run was told to top up.
			permitted := append(append([]string{}, todo...), landed...)
			last = r.storeIn(parsed, unit.work, cand.base, unit.lenses, permitted, cand.paths, final)
			if last.Code != CodeOK {
				refused := last
				remember(func(saved []string) Result {
					if len(saved) == 0 {
						return refused
					}
					return r.stopped(oneLine(refused.Message), diagnosis, rel, len(settled), selected, todo, saved)
				})
				continue
			}
			if answerPath != "" {
				// The answer is the verdict file now; this one was scaffolding. If it
				// stays, the human is told where: a leftover nobody names is read as a
				// verdict by the next person who looks.
				if err := r.files.Remove(answerPath); err != nil {
					notes = appendUnique(notes, "the answer file stayed in "+r.storeLabel(answerRel)+": "+oneLine(err.Error()))
				}
			}
			for _, lens := range group.lenses {
				landed = appendUnique(landed, lens)
			}

			// The verdict for this tree exists now, so the decision that asked for its
			// lenses is written beside it: a reader of the verdict cannot otherwise tell
			// whether a change asked for four lenses or a person did. It is filed after
			// the answer landed and never instead of it - a record that costs the run its
			// paid answer would be the loss 0038 exists to prevent - and a file that
			// cannot be written says so rather than hiding behind the verdict.
			if problem := r.fileScope(cand.tree, required, selected); problem != nil {
				landedNote := fmt.Sprintf("%s; the verdict landed in %s", problem.Message, r.storeLabel(rel))
				code := problem.Code
				remember(func([]string) Result {
					return Result{Code: code, Message: landedNote, Lines: []string{landedNote}}
				})
				continue
			}
			if len(last.Lines) > 2 {
				for _, note := range last.Lines[2:] {
					notes = appendUnique(notes, note)
				}
			}

			// The prompt named one candidate and every answer belongs to it. A reviewer
			// that edited the worktree moved the bytes under the answer, so the run
			// stops: what the tree holds now is not what the verdict describes, and
			// reviewing those bytes is a different run.
			// A tree that cannot be read or no longer matches the candidate ends
			// the round here, whatever units are still in the loop: their answers
			// would be stamped with blob hashes measured from bytes the verdict
			// does not describe. The answers that already landed are reported.
			live, problem := r.treeHash()
			if problem != nil {
				return r.stopped(oneLine(problem.Message), diagnosis, rel, len(settled), selected, todo, landed)
			}
			if live != cand.tree {
				return r.moved(command, rel, live, diagnosis, len(settled)+len(landed), len(selected))
			}
		}
		// The round is over: a refutation is the answer this round asked for, and it
		// is reported once the other units' answers landed beside it. Otherwise a
		// unit that did not answer did not cost the run what the others paid for,
		// and the failure says how many lenses landed.
		if refuted != nil {
			return *refuted
		}
		if fail != nil {
			return fail(landed)
		}
	}

	// The last measurement, after every round: the digest sealed in the
	// verdict is only true if the candidate still answers it now. A candidate
	// that moved after the final round's answers landed voids what this run
	// stored, so the refusal restores the verdict file to its exact pre-run
	// state -bytes written back, or removed when the tree held none- before
	// answering.
	if problem := r.frozenMovedResult(rel, preRunVerdict, preRunVerdictFound); problem != nil {
		return *problem
	}

	// The stored file is the answer: the message counts the lenses the tree
	// holds, not the ones this run happened to run.
	message := fmt.Sprintf("%s · %d of %d lenses", last.Message, len(settled)+len(landed), len(selected))
	lines := []string{message}
	if len(last.Lines) > 1 {
		lines = append(lines, last.Lines[1])
	}
	return Result{
		Code:    CodeOK,
		Message: message,
		Lines:   append(lines, notes...),
		Verdict: last.Verdict,
		Lenses:  last.Lenses,
		Files:   last.Files,
	}
}

// measureFrozen takes the content identity of the frozen candidate before any
// reviewer is paid. An unreadable candidate, or one that answers no identity,
// refuses the run here: paying for answers over bytes nobody measured would
// seal a verdict the tool cannot prove anything about.
func (r *runner) measureFrozen() *Result {
	digest, err := r.git.SnapshotDigest(r.frozen)
	if err != nil {
		problem := blocked("could not read the frozen candidate: " + oneLine(err.Error()) +
			"; the reviewer was not started: run odachi review again")
		return &problem
	}
	if strings.TrimSpace(digest) == "" {
		problem := blocked("the frozen candidate has no snapshot identity" +
			"; the reviewer was not started: run odachi review again")
		return &problem
	}
	r.snapshotDigest = strings.TrimSpace(digest)
	return nil
}

// frozenMoved re-reads the frozen candidate and refuses when it no longer
// answers the digest measured before the run was paid for. A moved candidate
// means the answers in hand judged bytes the verdict cannot name, and an
// unreadable one proves nothing at all: both fail closed and store nothing.
func (r *runner) frozenMoved() *Result {
	after, err := r.git.SnapshotDigest(r.frozen)
	if err != nil {
		problem := blocked("could not re-read the frozen candidate: " + oneLine(err.Error()) +
			"; no verdict was stored: run odachi review again")
		return &problem
	}
	if strings.TrimSpace(after) == "" || strings.TrimSpace(after) != r.snapshotDigest {
		problem := blocked("the frozen candidate changed under the reviewer" +
			": the bytes judged are not the bytes that stood when the run started, and no verdict was stored: run odachi review again")
		return &problem
	}
	return nil
}

// restoreVerdictFile puts the verdict file back to the exact state the run
// found it in: the captured bytes written back when the tree held a verdict,
// the file removed when it held none. A frozen-moved refusal says no verdict
// was stored by this run, and per-round merges may already have rewritten
// the file under the pre-move digest: restoring is what makes the sentence
// true in every branch, including a top-up over a verdict that stood before.
func (r *runner) restoreVerdictFile(rel string, data []byte, existed bool) error {
	path := r.storePath(rel)
	if !existed {
		// A missing file is the desired end state, reached: os.Remove answers
		// ENOENT for it, and treating that as a failed restore would cry
		// suspect-store over a clean store on the first review of a tree,
		// where nothing was ever written.
		if err := r.files.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	if current, err := r.files.Read(path); err == nil && bytes.Equal(current, data) {
		return nil
	}
	return r.files.Write(path, data)
}

// frozenMovedResult is the frozen-moved refusal with its restore already
// done: when the candidate moved, the verdict file goes back to its pre-run
// state and the refusal answers as frozenMoved wrote it. When the restore
// itself fails, the store still holds this run's merged verdict under the
// pre-move digest, and the refusal must say so -naming the failure and
// marking any stored verdict for this tree suspect- instead of claiming a
// clean store over answers the next run would count as covered.
func (r *runner) frozenMovedResult(rel string, preRun []byte, existed bool) *Result {
	problem := r.frozenMoved()
	if problem == nil {
		return nil
	}
	if err := r.restoreVerdictFile(rel, preRun, existed); err != nil {
		refusal := blocked("the frozen candidate changed under the reviewer, and the verdict store could not be restored to its pre-run state (" +
			r.storeLabel(rel) + "): " + oneLine(err.Error()) +
			"; treat any verdict stored for this tree as suspect: run odachi review --show before trusting it")
		return &refusal
	}
	return problem
}

// unit is one reviewer's run: a lens group over one part of the candidate. A
// candidate that fits is one unit per group, which is what this loop ran before
// splitting existed.
type unit struct {
	lenses  []string
	command string
	model   string
	prompt  string
	// work is the slice of the candidate this reviewer judges: the whole thing,
	// or one part of it. The tree and base are the candidate's either way, so
	// every answer is filed under the tree the prompt named.
	work *worktree
	part int
	of   int
}

// units builds every reviewer this run starts: one per lens group, and one per
// part when the group's prompt does not fit the project's limit. The parts are
// built before anything runs, so a candidate that cannot be split is refused
// before the first command is paid for.
func (r *runner) units(cand candidate, groups []lensGroup, commands, resolved []string) ([]unit, *Result) {
	var units []unit
	for i, group := range groups {
		input, problem := r.promptInput(cand, group.lenses)
		if problem != nil {
			return nil, problem
		}
		parts, err := domain.Split(input, r.opts.MaxPromptKB)
		if err != nil {
			problem := splitRefusal(err)
			return nil, &problem
		}
		for _, part := range parts {
			units = append(units, unit{
				lenses:  group.lenses,
				command: commands[i],
				model:   resolved[i],
				prompt:  domain.Prompt(part) + r.access.Section(),
				work:    &worktree{tree: cand.tree, base: cand.base, paths: part.Paths, diff: part.Diff},
				part:    part.Part,
				of:      part.Of,
			})
		}
	}
	return units, nil
}

// draw is one paid answer: a unit asked one more time. `n` of `of` is which answer
// this is for that unit, so a run that loses one can say which one it lost.
type draw struct {
	unit  unit
	n, of int
}

// drawing is one round of answers: the units of the lenses that still owe that draw,
// run once each. The rounds are nested -draw two carries only the lenses that owe a
// second answer-, which is what keeps a lens from being paid more than it was asked.
type drawing struct {
	n, of int
	units []unit
}

// prepared is one unit ready to be paid for: the command with its own answer file
// substituted, the question's home in the store, and the files a failure names.
// It is what the run builds in unit order before a single call is started.
type prepared struct {
	command    string
	prompt     string
	promptRel  string
	answerRel  string
	answerPath string
}

// reply is what one paid call answered: the five results of Shell.RunInput, kept
// in the unit's own slot so no two units write over each other.
type reply struct {
	stdout   string
	stderr   string
	exitCode int
	timedOut bool
	err      error
	// firstBudget and retryBudget name the timeout retry this call took, when
	// it took one -zero when it ran once. They travel with the reply because
	// the round pays concurrent calls and only the processing that stores the
	// answer can say, in its own lines, that the retry happened and at what
	// budgets.
	firstBudget int
	retryBudget int
	// budget is the budget the last attempt waited, so a timeout refusal names
	// the number that was really waited even when a default scaled with the
	// prompt size.
	budget int
}

// prepareRound builds what every unit of one round needs before any of them is
// paid for: the question's home, its own answer file, and the command that names
// it. It runs in unit order, before the calls, so a store that cannot hold a file
// refuses the round before a single reviewer is started.
//
// Each unit is given its own answer file: the calls of a round run at the same
// time, and two answers written to one name would overwrite each other.
func (r *runner) prepareRound(tree string, round drawing) ([]prepared, *Result) {
	ready := make([]prepared, 0, len(round.units))
	for _, unit := range round.units {
		command := unit.command

		// A command that names {verdict} is given a file before it runs, emptied
		// first: an answer a previous run left there is not this unit's, and a
		// reviewer that writes nothing must not inherit it.
		answerRel, answerPath := "", ""
		if strings.Contains(command, answerToken) {
			rel, err := domain.UnitAnswerPath(tree, unit.lenses, unit.part, unit.of)
			if err != nil {
				problem := blocked(oneLine(err.Error()) + "; the reviewer was not started")
				return nil, &problem
			}
			answerRel = rel
			answerPath = r.storePath(rel)
			if err := r.files.Write(answerPath, nil); err != nil {
				problem := blocked("could not prepare " + r.storeLabel(rel) + " for the reviewer's answer: " +
					oneLine(err.Error()) + "; the reviewer was not started")
				return nil, &problem
			}
			command = strings.ReplaceAll(command, answerToken, r.shell.Quote(answerPath))
		}

		// The question's home is decided here, before the call: a path the run
		// cannot name must not cost a paid answer, and the bytes that produced a
		// verdict - or a failure - are the only way to read the run again.
		promptRel, err := domain.GroupPromptPath(tree, unit.lenses)
		if err != nil {
			problem := blocked(oneLine(err.Error()) + "; the reviewer was not started")
			return nil, &problem
		}
		if unit.of > 1 {
			promptRel, err = domain.PartPromptPath(tree, unit.lenses, unit.part, unit.of)
			if err != nil {
				problem := blocked(oneLine(err.Error()) + "; the reviewer was not started")
				return nil, &problem
			}
		} else if round.n == 1 && len(round.units) == 1 {
			if canonical, err := domain.PromptPath(tree); err == nil {
				promptRel = canonical
			}
		}

		ready = append(ready, prepared{
			command:    command,
			prompt:     unit.prompt,
			promptRel:  promptRel,
			answerRel:  answerRel,
			answerPath: answerPath,
		})
	}
	return ready, nil
}

// payRound runs the paid calls of one round at the same time and returns each
// answer in its unit's own slot. A round is therefore as slow as its slowest
// reviewer, not as slow as their sum, and its fan-out is bounded: at most
// maxParallel calls are in flight, because a split candidate's parts are not
// lenses of their own. The attempt one unit makes is payUnit, with its
// timeout retry inside it.
func (r *runner) payRound(units []prepared) []reply {
	shell, dir := r.shell, r.frozen
	return r.payBounded(len(units), func(i int) reply {
		return r.payUnit(shell, dir, units[i], r.execTimeoutFor(units[i].prompt))
	})
}

// payBounded is the one bounded pool both paid lanes share: it runs attempt(i)
// for every i at the same time, at most maxParallel in flight, and returns
// each answer in its own slot. The goroutine does one thing - the call - and
// touches nothing else: the store, the caches and the notes belong to the
// processing that runs after every call answered, and stay single-threaded in
// call order, so the stored verdict cannot depend on which call finished
// first. What one attempt is — one try, or payUnit's retry a default-budget
// timeout earns — is the caller's choice, and the pool does not care: fill
// pays a single attempt per group, because its timeout refusal names the one
// budget it waited and a granted retry would change that sentence (0497).
func (r *runner) payBounded(n int, attempt func(i int) reply) []reply {
	answers := make([]reply, n)

	limit := maxParallel
	if n < limit {
		limit = n
	}
	slots := make(chan struct{}, limit)

	var wait sync.WaitGroup
	wait.Add(n)
	for i := range n {
		// The slot is taken before the goroutine starts, so the run never has more
		// paid processes in flight than the cap, however many calls were prepared.
		slots <- struct{}{}
		go func(i int) {
			defer wait.Done()
			defer func() { <-slots }()
			answers[i] = attempt(i)
		}(i)
	}
	wait.Wait()
	return answers
}

// payUnit is one unit's paid attempt, with its one timeout retry inside it:
// an answer that times out at a budget nobody named is asked again once, at
// double that budget, before the round's answers are processed -so a retried
// answer lands as the unit's one draw, and a second timeout lands partial
// exactly where a single one used to. Only a timeout retries, and only a
// default budget is retried: the timedOut the shell port reports is the same
// classification the exec switch makes, so a non-zero exit, an
// unreadable answer and a command that could not run are faced once, and a
// budget the caller named is never doubled behind their back (0489). The
// goroutine still touches nothing but the call, as payRound promises.
func (r *runner) payUnit(shell Shell, dir string, unit prepared, timeout int) reply {
	first := replyOf(shell.RunInput(dir, unit.command, unit.prompt, timeout))
	first.budget = timeout
	if first.err != nil || !first.timedOut || !r.timeoutIsDefault() {
		return first
	}
	retried := retryBudget(timeout)
	second := replyOf(shell.RunInput(dir, unit.command, unit.prompt, retried))
	second.firstBudget = timeout
	second.retryBudget = retried
	second.budget = retried
	return second
}

// replyOf is the five results of one paid call in one value.
func replyOf(stdout, stderr string, exitCode int, timedOut bool, err error) reply {
	return reply{stdout: stdout, stderr: stderr, exitCode: exitCode, timedOut: timedOut, err: err}
}

// dueDraws is the lenses that still owe the nth answer, in the order the evidence
// asked for them.
func dueDraws(todo []string, owed map[string]int, n int) []string {
	var due []string
	for _, lens := range todo {
		if owed[strings.ToLower(strings.TrimSpace(lens))] >= n {
			due = append(due, lens)
		}
	}
	return due
}

// splitRefusal is the refusal a split cannot answer: the size, the limit, the file
// that cannot fit, and the two ways out.
func splitRefusal(err error) Result {
	message := oneLine(err.Error()) + "; split it: review a smaller candidate with --since <tree> or a tighter --base, review one lens at a time with --lens <lens>, or raise max_prompt_kb"
	return Result{Code: CodeBlocked, Message: message, Lines: []string{
		message,
		"next: raise max_prompt_kb in odd/review.toml, review one lens at a time with --lens, or review a smaller candidate with --since <tree>",
		"why: a reviewer that stalls at a size does not answer late, it does not answer at all",
	}}
}

// stopped is a run that did not finish every group. The answers that landed stay
// on disk under the tree the prompt named, so the message counts them of the
// lenses the tree requires, names the ones still owed, and gives the command that
// asks for exactly those.
func (r *runner) stopped(reason, output, rel string, savedBefore int, selected, todo, landed []string) Result {
	return r.stoppedWith(reason, output, rel, savedBefore, selected, todo, landed, "")
}

// stoppedWithAnswer is stopped for a run that left bytes in the {verdict} file it
// handed the reviewer. Those bytes were paid for, and the file is scaffolding: the
// next run on this tree empties it. So the run copies them under a name their
// content decides, removes the scaffolding, and names the copy in the refusal.
func (r *runner) stoppedWithAnswer(reason, output, rel, answerPath, answerRel string, savedBefore int, selected, todo, landed []string) Result {
	if answerPath == "" {
		return r.stopped(reason, output, rel, savedBefore, selected, todo, landed)
	}

	data, err := r.files.Read(answerPath)
	if err != nil || strings.TrimSpace(string(data)) == "" {
		return r.stopped(reason, output, rel, savedBefore, selected, todo, landed)
	}

	kept, problem := r.keepAnswer(data, rel)
	if problem != nil {
		return r.stopped(oneLine(reason)+"; the answer in "+r.storeLabel(answerRel)+" could be read but not kept: "+problem.Message,
			output, rel, savedBefore, selected, todo, landed)
	}
	// The scaffolding goes once its bytes have a name of their own. Best effort on
	// purpose: the copy is the evidence, and failing the run for the leftover would
	// throw away what the copy was made to protect.
	_ = r.files.Remove(answerPath)

	return r.stoppedWith(reason, output, rel, savedBefore, selected, todo, landed, kept)
}

// answerFrom reads the file a {verdict} command was told to write. An empty file
// is not an empty verdict: a reviewer that answered somewhere else answered
// nowhere, and a fallback to stdout would turn a broken contract into a quiet one.
func (r *runner) answerFrom(rel, path, command string) (string, *Result) {
	data, err := r.files.Read(path)
	if err != nil {
		problem := blocked(command + " did not give a verdict: it names " + answerToken +
			" and the answer in " + r.storeLabel(rel) + " could not be read: " + oneLine(err.Error()))
		return "", &problem
	}
	if strings.TrimSpace(string(data)) == "" {
		problem := blocked(command + " did not give a verdict: it names " + answerToken +
			" and wrote nothing in " + r.storeLabel(rel) + "; write the JSON there and run odachi review again")
		return "", &problem
	}
	// The canary is the tool's read of the answer, not the reviewer's claim: an
	// answer that does not quote the frozen candidate cannot be told from one
	// that never opened it, and storing it would make a blind guess a verdict.
	if r.access.Asked() && !r.access.Answered(string(data)) {
		problem := blocked(command + " did not show it read the frozen candidate: the access canary is missing from its answer in " +
			r.storeLabel(rel) + "; quote the line it was asked for and state the absent path, then run odachi review again")
		return "", &problem
	}
	return string(data), nil
}

// stoppedWith is stopped for a run that also kept an answer the tool could not
// use. The kept file is named with the command that attaches it again, because an
// answer in the ignored store is only worth keeping if the human knows where it is.
func (r *runner) stoppedWith(reason, output, rel string, savedBefore int, selected, todo, landed []string, kept string) Result {
	saved := savedBefore + len(landed)
	missing := unanswered(todo, landed)

	message := oneLine(reason)
	if kept != "" {
		message += "; the answer is kept in " + kept
	}
	if saved > 0 {
		message += fmt.Sprintf("; saved %d of %d lenses", saved, len(selected))
		files := []string{}
		if rel != "" {
			message += " in " + rel
			files = append(files, rel)
		}
		if len(missing) > 0 {
			message += " (missing " + strings.Join(missing, ", ") + ")"
		}
		if saved < len(selected) || len(missing) > 0 {
			message += "; the verdict is partial, not final"
		}
		lines := []string{message}
		if kept != "" {
			lines = append(lines, "the answer is kept in "+kept+": repair it and attach it again")
		}
		// A hint a person cannot run is not a hint: the command carries the count,
		// the lenses the caller asked for, and the placeholder for the reviewer, which
		// odachi never remembers. A lens may be answered and still owe a draw, so the
		// line does not need a missing lens to be right.
		if r.opts.Runs > 1 || len(missing) > 0 {
			lines = append(lines, "next: "+r.nextReview(missing))
		}
		return Result{
			Code:    CodeBlocked,
			Message: message,
			Lines:   lines,
			Output:  output,
			Files:   files,
		}
	}

	if kept != "" {
		lines := []string{
			message,
			"the answer is kept in " + kept + ": repair it and attach it again",
			"next: " + r.attachNext(kept),
		}
		return Result{
			Code:    CodeBlocked,
			Message: message,
			Lines:   lines,
			Output:  output,
		}
	}

	// Nothing landed and nothing was kept: the run is the failure it always was,
	// and saying so is the truthful answer.
	message += "; I wrote nothing"
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines:   []string{message},
		Output:  output,
	}
}

// unreadable keeps the answer the tool cannot parse or accept and reports the run
// the way stopped does. The reviewer was paid for those bytes: keeping them turns
// a refusal into a repair instead of a second call. An answer with no bytes keeps
// nothing - there is no text to repair - and the run says it wrote nothing.
func (r *runner) unreadable(reason, output string, answer []byte, rel string, savedBefore int, selected, todo, landed []string) Result {
	kept, problem := r.keepAnswer(answer, rel)
	if problem != nil {
		return r.stopped(oneLine(reason)+"; I could not keep it: "+problem.Message, output, rel, savedBefore, selected, todo, landed)
	}
	if kept == "" {
		return r.stopped(reason, output, rel, savedBefore, selected, todo, landed)
	}
	return r.stoppedWith(reason, output, rel, savedBefore, selected, todo, landed, kept)
}

// retire is the human's act: it writes the judgment beside this tree's verdict and
// never touches the verdict itself. Only a row that is in this tree's verdict can be
// retired - a judgment about a row nobody can see is a judgment about nothing - and a
// causal blocking row is not dismissable: a block is refuted with a citation or
// answered by a fix, and letting a person retire it would be the gate opening by
// omission.
func (r *runner) retire() Result {
	if strings.TrimSpace(r.opts.Because) == "" {
		return blocked("--dismiss says which row and --because says why: a dismissal without evidence is silence, and this file exists to replace that")
	}

	path, line, check, problem := r.dismissTarget()
	if problem != nil {
		return *problem
	}

	tree, problem := r.treeHash()
	if problem != nil {
		return *problem
	}
	verdict, problem := r.storedVerdictFor(tree)
	if problem != nil {
		return *problem
	}
	rel, err := domain.Path(tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing")
	}

	var matched *domain.Finding
	open := make([]string, 0, len(verdict.Findings))
	for i, finding := range verdict.Findings {
		if domain.IsDismissed(finding) {
			continue
		}
		open = append(open, rowLabel(finding))
		if sameRow(finding, path, line, check) {
			matched = &verdict.Findings[i]
		}
	}
	if matched == nil {
		if len(open) == 0 {
			return blocked("the review of this tree holds no open row: there is nothing to dismiss in " + r.storeLabel(rel))
		}
		return blocked(fmt.Sprintf("the review of %s holds no open row named %s: the rows it holds are %s",
			r.storeLabel(rel), labelOf(path, line, check), strings.Join(open, ", ")))
	}
	// A causal block a person wrote is refuted with a citation or answered by a
	// fix: a gate that opens by omission is not a gate. A tool's row is the
	// exception, because there is no reasoning to refute -the analyzer measured
	// the bytes- and the human's recorded reason is the whole of the judgment.
	if matched.Causal && matched.Severity.Blocks() && strings.TrimSpace(matched.Check) == "" {
		message := fmt.Sprintf("%s:%d is a causal %s: a blocking row is refuted with a citation or answered by a fix, not dismissed",
			matched.Path, matched.Line, matched.Severity)
		return Result{
			Code:    CodeBlocked,
			Message: message,
			Lines: []string{
				message,
				"next: odachi review --refute " + r.storeLabel(rel) + " (the refuter answers with a line of the diff)",
				"why: a gate that a person can open by omission is not a gate",
			},
		}
	}

	existing, note := r.dismissedRows(tree)
	if note != "" {
		return blocked(note + "; fix or remove the file and run odachi review --dismiss again")
	}
	at := r.opts.Now
	if at.IsZero() {
		at = time.Now()
	}
	// The anchor is captured here, from the evidence of the tree being
	// judged, while the judged bytes still stand: a dismissal that
	// remembers only its fingerprint cannot recognize its own defect
	// after a rename or a shift (0500 correction 13). No evidence
	// surviving leaves the anchor empty, the legacy shape.
	anchor := ""
	if names, listErr := r.files.List(r.storePath(domain.Dir)); listErr == nil {
		if evidence, _ := r.predecessorEvidence(tree, names); true {
			anchor = domain.CitationAnchor(*matched, evidence)
		}
	}
	if anchor == "" && strings.TrimSpace(matched.Path) != "" {
		// The default lifecycle prunes the prompt the moment the verdict
		// lands, so store evidence usually does not survive to retire
		// time (0500 correction 14). The tree being judged still stands
		// in the worktree: read the cited line from its live bytes,
		// normalized exactly as CitationAnchor normalizes. A file or
		// line that no longer resolves leaves the legacy empty anchor.
		if data, readErr := r.files.Read(filepath.Join(r.opts.Dir, filepath.FromSlash(matched.Path))); readErr == nil {
			anchor = domain.CitationAnchor(*matched, domain.CitationEvidence{Tree: tree, Source: string(data)})
		}
	}
	judgment := domain.Dismissal{
		Fingerprint: domain.Fingerprint(*matched),
		Path:        matched.Path,
		Line:        matched.Line,
		Check:       matched.Check,
		Anchor:      anchor,
		Reason:      strings.TrimSpace(r.opts.Because),
		By:          strings.TrimSpace(r.opts.By),
		At:          at.UTC().Format(time.RFC3339),
	}
	updated := existing.With(judgment)

	sidecar, err := domain.DismissedPath(tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing")
	}
	if err := r.files.Write(r.storePath(sidecar), domain.RenderDismissals(updated)); err != nil {
		return blocked("could not write " + r.storeLabel(sidecar) + ": " + oneLine(err.Error()) + "; run odachi review --dismiss again")
	}

	message := fmt.Sprintf("dismissed %s in %s: the row travels with your reason", rowLabel(*matched), r.storeLabel(rel))
	return Result{
		Code:    CodeOK,
		Message: message,
		Lines: []string{
			message,
			"kept in " + r.storeLabel(sidecar) + " beside the verdict: the verdict itself is not rewritten",
			"next: odachi review (the next question tells the reviewer the row was judged)",
		},
		Files: []string{r.storeLabel(sidecar)},
	}
}

// dismissTarget reads `path:line` from the flag, or `check:<name>` for a row a tool
// filed. The line is required for a place: a row is a place and a claim, and a path
// alone would dismiss every row a file carries.
func (r *runner) dismissTarget() (string, int, string, *Result) {
	target := strings.TrimSpace(r.opts.Dismiss)
	if name, ok := checkTarget(target); ok {
		if name == "" {
			problem := blocked("--dismiss says check: with no name: use check:<the tool the row names>, for example check:lint")
			return "", 0, "", &problem
		}
		return "", 0, name, nil
	}

	at := strings.LastIndex(target, ":")
	if at <= 0 || at == len(target)-1 {
		problem := blocked("--dismiss takes <path>:<line>, the place the row names, or check:<name> for a row a tool filed")
		return "", 0, "", &problem
	}
	path := strings.TrimSpace(target[:at])
	number := strings.TrimSpace(target[at+1:])
	line, err := strconv.Atoi(number)
	if err != nil || line < 0 {
		problem := blocked("--dismiss says " + number + " for a line: use the line number the row names, exactly as the verdict printed it")
		return "", 0, "", &problem
	}
	return path, line, "", nil
}

// checkTarget reads the `check:<name>` spelling: a tool's row names a tool, not a
// place, so the human copies what the verdict printed.
func checkTarget(target string) (string, bool) {
	const prefix = "check:"
	if len(target) < len(prefix) || !strings.EqualFold(target[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(target[len(prefix):]), true
}

// rowLabel is how one row is named to a person: its place, or the tool that filed
// it.
func rowLabel(finding domain.Finding) string {
	if check := strings.TrimSpace(finding.Check); check != "" {
		return "check:" + check
	}
	return fmt.Sprintf("%s:%d", finding.Path, finding.Line)
}

// labelOf names the row a dismissal asked for, in the same words.
func labelOf(path string, line int, check string) string {
	if check != "" {
		return "check:" + check
	}
	return fmt.Sprintf("%s:%d", path, line)
}

// sameRow compares one finding with the row the human named, the way paths are
// compared everywhere in the store: forward slashes and no case. A row a tool filed
// is matched by the tool's name and never by a place, because it has none.
func sameRow(finding domain.Finding, path string, line int, check string) bool {
	if check != "" {
		return strings.EqualFold(strings.TrimSpace(finding.Check), check)
	}
	if strings.TrimSpace(finding.Check) != "" {
		return false
	}
	canonical := func(value string) string {
		return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "\\", "/"))
	}
	return canonical(finding.Path) == canonical(path) && finding.Line == line
}

// show reads this tree's verdict, or says there is none. It writes nothing: a
// question is not a reason to touch the project.
//
// It also answers the two questions the gate will ask: which lenses this tree
// requires, which ones the verdict already covers, and whether a refutation was
// filed beside it.
func (r *runner) show() Result {
	work, problem := r.worktree()
	assessed := problem == nil
	if problem != nil {
		// --show answers even when the base cannot be compared: the verdict is
		// named by the tree, and a tree the tool can still read is enough to
		// find it. Hiding a verdict because a flag is wrong would be worse.
		tree, fallback := r.treeHash()
		if fallback != nil {
			return *fallback
		}
		work = &worktree{tree: tree}
	}
	tree := work.tree

	rel, err := domain.Path(tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; check the git tree and run odachi review --show again")
	}

	data, err := r.files.Read(r.storePath(rel))
	if err != nil {
		if !assessed {
			// The candidate could not be read: the lenses it asks for are
			// unknown, and guessing them would answer a question the tool did
			// not measure.
			return r.withDoor(tree, r.missing(tree, nil, ""))
		}
		required := r.requiredLenses(work)
		result := r.missing(tree, required, domain.Reason(work.paths, work.diff))
		result.Lines = append(result.Lines, r.modelPlan(required)...)
		if line := r.promptPreviewLine(work, required); line != "" {
			result.Lines = append(result.Lines, line)
		}
		result.Lines = append(result.Lines, r.keptRefusedLines(tree)...)
		return r.withDoor(tree, result)
	}

	parsed, err := domain.Parse(data)
	if err != nil {
		return blocked(fmt.Sprintf("the review of this tree cannot be read (%s): %s; write it again with odachi review --attach <file>",
			rel, oneLine(err.Error())))
	}
	parsed, retired, authorityNote := r.effectiveStoredVerdict(tree, parsed)

	// What this tree requires decides whether the stored file is a review or half
	// of one: a verdict that answered some lenses is not a review, and saying it
	// is would be the gate's silence bought with a word.
	var required []string
	if assessed {
		if strings.TrimSpace(r.opts.Since) != "" {
			required = r.requiredLenses(work)
		} else {
			required = r.showRequiredLenses(work, &parsed)
		}
	}

	summary := summaryLine(tree, parsed, required)
	missing := parsed.Missing(required)
	lines := shown(summary, r.storeLabel(rel), parsed)
	if parsed.Pending() && len(missing) == 0 {
		// A pending verdict is stored and not authority: --show is where the
		// human reads the token, so it prints the exact command that seals it.
		lines = append(lines, "ack: pending - seal it with "+parsed.AckCommand())
	}
	lines = append(lines, r.lensCoverage(required, parsed)...)
	lines = append(lines, r.keptRefusedLines(tree)...)
	if assessed {
		lines = append(lines, r.judgedModelLines(parsed)...)
		if len(missing) > 0 {
			lines = append(lines, r.modelPlan(missing)...)
			if line := r.promptPreviewLine(work, missing); line != "" {
				lines = append(lines, line)
			}
		} else if line := r.promptPreviewLine(work, required); line != "" {
			lines = append(lines, line)
		}
	}
	// A complete verdict also names the command that pays another draw, next
	// to the lens and model lines: --show is where a human decides whether
	// to pay again, and the amount is one more than the smallest count held.
	// It is an optional extra, never the required next command: the verdict
	// already answers this tree (0547).
	if assessed && len(required) > 0 && len(missing) == 0 {
		held := leastPaid(parsed, required)
		switch {
		case held >= 0 && held < MaxRuns:
			lines = append(lines, "optional: one more draw: "+r.payingNext(nil, held))
		case held >= MaxRuns && r.baseDiffersFromStored(&parsed, work.base):
			// At the ceiling the --runs form pays nothing at this base, but a
			// different base is a new question the lens form pays (0488 T4).
			lines = append(lines, "optional: judge this base: "+r.payingNext([]string{required[0]}, 0))
		}
	}
	// The human's judgments are part of what this tree's review says: a row they
	// retired is not a row to act on, and a reader of --show must see why. An
	// unreadable sidecar supplies no authority, so the effective check rows above
	// stay open and the failure is named here.
	if authorityNote != "" {
		lines = append(lines, authorityNote)
	} else {
		for _, row := range retired.Rows {
			where := row.Path
			if check := strings.TrimSpace(row.Check); check != "" {
				where = "check:" + check
			} else if row.Line > 0 {
				where = fmt.Sprintf("%s:%d", row.Path, row.Line)
			}
			lines = append(lines, "dismissed by a person: "+where+" - "+row.Reason)
		}
	}
	// So is the decision that widened the scope: a reader who sees more lenses than
	// the evidence asked for is told who asked, with which flag and in whose words.
	if line, ok := r.scopeLine(tree); ok {
		lines = append(lines, line)
	}

	ackToken := parsed.AckToken()
	if len(missing) > 0 {
		ackToken = ""
	}
	result := Result{
		Code:    CodeOK,
		Message: summary,
		Lines:   lines,
		Verdict: &parsed,
		Ack:     ackToken,
		Lenses:  parsed.Lenses,
		Files:   []string{rel},
	}

	evidence := domain.CitationEvidence{Tree: tree, Diff: work.diff}
	if answers, refFiles := r.storedRefutations(tree, parsed.Findings, evidence); len(refFiles) > 0 {
		result.Files = append(result.Files, refFiles...)
		result.Lines = append(result.Lines, refutationLines(answers, refFiles, parsed.Findings, evidence)...)
	}
	return result
}

// acknowledge seals this tree's pending approval with the token the human
// typed. It is its own verb because burning authority is an act, not a side
// effect of reading a file: the token is compared against the stored bytes, and
// a replay of the same command answers the same line without writing.
//
// It reads the verdict of the worktree's tree - the same name the gate reads -
// and never rewrites another tree's file: a token from elsewhere simply does
// not match, and the refusal names where the valid one is read.
//
// The seal is the ONE mutation a store artifact allows. Every other store write
// is a publication that never replaces a name (see publish); the ack cannot be
// one, because the gate reads the verdict by the tree's name and a sealed copy
// under a new name would be authority nobody reads. What keeps it safe is the
// store lock the CLI holds for the whole run plus the re-read below: a writer
// that changed the file between the parse and the write is folded into the
// seal instead of being silently lost.
func (r *runner) acknowledge() Result {
	tree, problem := r.treeHash()
	if problem != nil {
		return *problem
	}

	rel, err := domain.Path(tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; check the git tree and run odachi review --ack again")
	}
	path := r.storePath(rel)

	// The seal is a read-modify-write, and another writer may land between the
	// halves. Each attempt re-reads, re-seals the bytes it found and writes only
	// when the file still holds them: a file that moved is folded into the next
	// attempt, and a store that keeps moving is named, never guessed at. Two
	// acks of the same token are safe by construction - both seal the same
	// token, and the replay reads the seal the first one wrote.
	var sealed domain.Verdict
	replayed := false
	for attempt := 1; ; attempt++ {
		data, err := r.files.Read(path)
		if err != nil {
			return blocked("there is no review for this tree, so there is nothing to acknowledge; run odachi review")
		}

		stored, err := domain.Parse(data)
		if err != nil {
			return blocked(fmt.Sprintf("the review of this tree cannot be read (%s): %s; write it again with odachi review --attach <file>",
				rel, oneLine(err.Error())))
		}
		if stored.Ack != nil || (stored.Verdict == domain.Approved && stored.Schema >= domain.AckSchema) {
			work, problem := r.worktree()
			if problem != nil {
				return *problem
			}
			if missing := stored.Missing(r.requiredLenses(work)); len(missing) > 0 {
				return blocked("the review of this tree is partial (missing lenses: " + strings.Join(missing, ", ") +
					"): a partial review has nothing to acknowledge; run odachi review --lens " + strings.Join(missing, ",") + " first")
			}
		}

		sealed, replayed, err = domain.Acknowledge(stored, r.opts.Ack, r.opts.Now)
		if err != nil {
			switch {
			case stored.Ack == nil && stored.Verdict == domain.Approved:
				return blocked(oneLine(err.Error()) + "; a verdict that is already final needs no acknowledgement; --ack only seals a pending approval")
			case stored.Ack == nil:
				return blocked(oneLine(err.Error()) + "; a verdict that asks for changes is answered by a fix; --ack only seals a pending approval")
			case stored.AckToken() == "":
				return blocked(oneLine(err.Error()) + "; run odachi review again to mint a fresh acknowledgement token")
			default:
				return blocked(oneLine(err.Error()) + "; read the valid token with odachi review --show")
			}
		}
		if replayed {
			break
		}

		if err := sealed.Validate(); err != nil {
			return blocked(oneLine(err.Error()) + "; read the verdict with odachi review --show")
		}
		// Compare before writing: the store lock closes this window against
		// every writer that takes it, and the compare closes it against the
		// one that does not.
		current, err := r.files.Read(path)
		if err != nil || !bytes.Equal(current, data) {
			if attempt < ackAttempts {
				continue
			}
			return blocked("the verdict kept changing while it was acknowledged: run odachi review --ack again")
		}
		// The seal is the only change, and it is written whole: a file half
		// written would be a verdict nobody can read.
		if err := r.files.Write(path, domain.Render(sealed)); err != nil {
			return blocked(fmt.Sprintf("could not write the acknowledgement in %s: %s; check the permissions and run odachi review --ack again",
				r.storeLabel(rel), oneLine(err.Error())))
		}
		break
	}

	message := "review of " + tree + " acknowledged"
	result := Result{
		Code:    CodeOK,
		Message: message,
		Lines:   []string{message, "ack: " + sealed.AckToken(), "next: odachi check"},
		Verdict: &sealed,
		Ack:     sealed.AckToken(),
	}
	if !replayed {
		result.Files = []string{r.storeLabel(rel)}
	}
	return result
}

// judgeLine names who was asked and where that identity came from. A retired
// model is a fact about the provider, and an offline tool cannot know it: what it
// can do is say the model it used and the line that chose it, so the fix is one
// edit instead of an investigation.
func (r *runner) judgeLine(lenses []string, model string) string {
	name := strings.Join(lenses, ", ")
	model = strings.TrimSpace(model)
	if model == "" {
		return name
	}
	if source := r.modelSource(lenses); source != "" {
		return name + " (" + model + ", from " + source + ")"
	}
	return name + " (" + model + ")"
}

// modelSource is where modelFor found the model, in the same order modelFor asks:
// the flag for one run, the resolved lens table, then the session. Empty means
// the reviewer command was left to decide, and the tool never names it.
func (r *runner) modelSource(lenses []string) string {
	if strings.TrimSpace(r.opts.Model) != "" {
		return "--model"
	}
	for _, lens := range lenses {
		name := strings.ToLower(strings.TrimSpace(lens))
		if strings.TrimSpace(r.opts.LensModels[name]) == "" {
			continue
		}
		switch r.opts.LensModelSources[name] {
		case domain.SourceGlobal:
			return "the global file"
		case domain.SourceClone:
			return "this clone"
		case domain.SourceDefault:
			return "the default"
		default:
			return domain.ModePath
		}
	}
	if strings.TrimSpace(r.opts.Reviewer) != "" {
		return domain.ModelSourceLabel(r.reviewerSource())
	}
	if strings.Contains(r.opts.Exec, modelToken) {
		return "the session"
	}
	return ""
}

// reviewerSource is the layer that declared the reviewer, with the project
// file as the fallback a direct caller's unset source means.
func (r *runner) reviewerSource() domain.Source {
	if source := r.opts.ReviewerSource; source != "" && source != domain.SourceDefault {
		return source
	}
	return domain.SourceProject
}

// modelSourceFor resolves the layer that decided one lens's model, for the
// verdict's provenance: the flag wins, then the lens table with the layer the
// CLI resolved, then the session the command asked for. Empty means no model
// was named, so there is nothing to attribute.
func (r *runner) modelSourceFor(lens, model string) domain.Source {
	if strings.TrimSpace(r.opts.Model) != "" {
		return domain.SourceFlag
	}
	name := strings.ToLower(strings.TrimSpace(lens))
	if strings.TrimSpace(r.opts.LensModels[name]) != "" {
		if source := r.opts.LensModelSources[name]; source != "" {
			return source
		}
		return domain.SourceProject
	}
	if strings.TrimSpace(r.opts.Reviewer) != "" {
		return r.reviewerSource()
	}
	if strings.TrimSpace(model) != "" && strings.Contains(r.opts.Exec, modelToken) {
		return domain.SourceSession
	}
	return ""
}

// judgedModelLines names, for each lens the verdict covers, the model that
// actually judged it and the layer that supplied that model. A stored verdict
// written before the provenance field names the model alone.
func (r *runner) judgedModelLines(verdict domain.Verdict) []string {
	if len(verdict.Models) == 0 {
		return nil
	}
	order := make([]string, 0, len(verdict.Models))
	seen := make(map[string]bool, len(verdict.Models))
	for _, lens := range verdict.Lenses {
		name := strings.ToLower(strings.TrimSpace(lens))
		if _, ok := verdict.Models[name]; ok && !seen[name] {
			seen[name] = true
			order = append(order, name)
		}
	}
	remaining := make([]string, 0, len(verdict.Models))
	for lens := range verdict.Models {
		if !seen[strings.ToLower(strings.TrimSpace(lens))] {
			remaining = append(remaining, lens)
		}
	}
	sort.Strings(remaining)
	for _, lens := range remaining {
		name := strings.ToLower(strings.TrimSpace(lens))
		if !seen[name] {
			seen[name] = true
			order = append(order, name)
		}
	}
	lines := make([]string, 0, len(order))
	for _, lens := range order {
		model := strings.TrimSpace(verdict.Models[lens])
		if model == "" {
			continue
		}
		line := "judged " + lens + ": " + model
		if source := verdict.ModelSources[lens]; source != "" {
			line += " (from " + domain.ModelSourceLabel(source) + ")"
		}
		lines = append(lines, line)
	}
	return lines
}

// modelPlan is one line per required lens: which model will judge it. It is the
// plan the human pays for, so --show names it before any reviewer runs. Without
// an assignment the command decides, and saying "the session's" would be a promise
// the tool does not keep when the command has no placeholder.
func (r *runner) modelPlan(required []string) []string {
	if len(required) == 0 {
		return nil
	}
	lines := make([]string, 0, len(required)+2)
	models := make([]string, 0, len(required))
	for _, lens := range required {
		name := strings.ToLower(strings.TrimSpace(lens))
		// The same resolution the run uses, so --show never quotes a different
		// judge than the one that will be paid for.
		model := r.modelFor(name)
		if model == "" {
			model = "the reviewer command decides"
		} else {
			models = append(models, model)
		}
		lines = append(lines, "model "+name+": "+model)
	}
	if line := r.reviewerLine(); line != "" {
		lines = append(lines, line)
	}
	// One model across the lenses is a valid setup, and an honest line says
	// what it buys: N readings of one judge, not N independent opinions. It
	// is a statement, never an error, and only when there is more than one
	// lens to be fooled about.
	if len(required) > 1 && sameIdentity(models, len(required)) {
		lines = append(lines, fmt.Sprintf("one model for %d lenses: %d readings, not %d opinions", len(required), len(required), len(required)))
	}
	return lines
}

// reviewerLine is the reviewer this run resolves and the layer that declared
// it. Empty when neither file wrote the key: the session fills the lenses
// exactly as it did before, and --show gains no line.
func (r *runner) reviewerLine() string {
	model := strings.TrimSpace(r.opts.Reviewer)
	if model == "" {
		return ""
	}
	return "reviewer: " + model + " (from " + domain.ModelSourceLabel(r.reviewerSource()) + ")"
}

// sameIdentity reports whether every required lens resolved to one model
// identity: the same judge answering N times, not N judges. A lens nobody
// resolved leaves the list short and the answer false.
func sameIdentity(models []string, required int) bool {
	if required == 0 || len(models) != required {
		return false
	}
	first := domain.ModelIdentity(models[0])
	if first == "" {
		return false
	}
	for _, model := range models[1:] {
		if domain.ModelIdentity(model) != first {
			return false
		}
	}
	return true
}

// lensCoverage is the two lines that make the optional gate predictable: what
// this tree requires and what the verdict covers.
func (r *runner) lensCoverage(required []string, verdict domain.Verdict) []string {
	lines := []string{lensLine(required, verdict)}
	missing := verdict.Missing(required)
	if len(missing) == 0 {
		return lines
	}
	return append(lines, "missing lenses: "+strings.Join(missing, ", ")+" ("+r.payingNext(missing, 0)+")")
}

// store seals a verdict for the current tree and writes it, unless this tree
// already has one: the store is immutable, and a second verdict is reported
// instead of applied.
//
// The lenses are stamped here, like the tree and the instant: the reviewer never
// declares which lenses it used, and the candidate is what says which ones were
// required. A stored verdict that does not cover them would leave the optional
// gate with no way out, because the store cannot be rewritten.
func (r *runner) store(parsed domain.Verdict, base string, judged []string) Result {
	work, problem := r.worktree()
	if problem != nil {
		return *problem
	}
	return r.storeIn(parsed, work, base, judged, nil, nil, true)
}

// collision is the first lens an answer shares with the verdict already stored
// that THIS run did not land itself, or "" when the answer may merge. A split run
// answers a group's lenses once per part, so the store has to ask what this run
// stored, never what shape the candidate has: the shape of a diff says nothing
// about the lenses a run has paid for.
func collision(sealed, existing, landed []string) string {
	for _, lens := range sealed {
		if !containsLens(existing, lens) {
			continue
		}
		if containsLens(landed, lens) {
			continue
		}
		return lens
	}
	return ""
}

// storeIn is store for one candidate the caller already holds. A run files every
// answer under the tree its prompt named, even when the reviewer moved the
// worktree: the floor is measured from that same value, so what a finding may
// cite and what the file is named after describe the same bytes.
//
// landed is what THIS run already stored: a part of a split candidate answers the
// lenses its earlier parts landed, and that is the only reason an existing verdict
// may be merged instead of refused. A caller that passed nothing is a second run
// over bytes somebody already judged, whatever shape the candidate has.
func (r *runner) storeIn(parsed domain.Verdict, work *worktree, base string, judged, landed, allowed []string, final bool) Result {
	tree := work.tree

	// The floor is one reading of the candidate: it fixes the class this verdict
	// is asked under, the audit set earned blocking judges, and the rows the
	// reviewer's own findings may cite. Measuring it once keeps all three
	// answers from drifting apart.
	floor := domain.FloorFor(work.paths, work.diff)

	// problem carries the first refusal; a store either writes the whole file or
	// nothing at all.
	var problem *Result

	// A run that judged a subset says exactly which lenses it answered: the class
	// lenses the candidate requires may include ones another run already paid for,
	// and claiming them here would both lie and collide with the stored verdict.
	var stamped domain.Verdict
	if judged != nil {
		stamped = parsed
		stamped.Lenses = domain.Add(nil, judged)
		if len(stamped.Lenses) == 1 {
			for i, finding := range stamped.Findings {
				if strings.TrimSpace(finding.Check) != "" {
					continue
				}
				if strings.TrimSpace(finding.Lens) == "" {
					stamped.Findings[i].Lens = stamped.Lenses[0]
				}
			}
		}
	} else {
		stamped, problem = r.stampLenses(parsed, base, floor.Class)
		if problem != nil {
			return *problem
		}
	}

	// The verdict names who answered, lens by lens: an answer attached by hand
	// said who judged once and the per-lens map stayed empty -and a reader fell
	// back to the project's lens table, naming a model that never read these
	// bytes.
	stamped = stampModels(stamped)

	// An attached answer that omits its model gets the one this run names — the
	// --model flag, then the session's — stamped in here, at save time. The
	// attach lane is the one that judged nothing (`judged == nil`, the store
	// entry `attach` alone takes): --exec already stamped its group's model
	// before this point, and what it stored is never re-attributed. With no
	// model to name, the save is refused and nothing is written, instead of
	// storing a verdict check would refuse for saying nobody judged it.
	if judged == nil {
		var problem *Result
		stamped, problem = r.stampAttachModel(stamped)
		if problem != nil {
			return *problem
		}
	}

	// The snapshot digest is stamped here, like the tree and the instant: the
	// reviewer's answer never carries it, because the measurement is the
	// tool's. An --exec run measured the frozen candidate before paying and
	// seals that digest; an attached answer measured nothing and seals none,
	// however confidently it declares one.
	stamped.Snapshot = strings.TrimSpace(r.snapshotDigest)

	stamped, problem = r.stampBlobs(stamped)
	if problem != nil {
		return *problem
	}

	rel, err := domain.Path(tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing")
	}

	// The declaration is the answer's own claim, and it is judged on the answer,
	// never on the merged verdict: a second lens group inherits the first group's
	// declaration the moment the merge runs, and checking the union would seal an
	// answer that declared nothing under somebody else's reading.
	asked := stamped.Lenses

	var downgraded int
	stamped.Findings, downgraded = domain.Earned(stamped.Findings, floor)

	// The tools the project declared ran before the prompt, and what they said is
	// the verdict's own row: reconciled after Earned, because a tool cites its
	// output and not a line of the diff, and the floor has nothing to judge there.
	checkResults, _, problem := r.ranChecks()
	if problem != nil {
		return *problem
	}
	checkRows, problem := r.checkFindings()
	if problem != nil {
		return *problem
	}
	// Check rows in this answer are never tool evidence. Predecessor rows are
	// inherited after this filtering, then reconciled with the current measurement.
	if err := reviewerCheckClaims(stamped.Findings, r.opts.Checks, checkResults); err != nil {
		return r.refuseProof(stamped, oneLine(err.Error()), rel)
	}
	if err := reviewerProof(stamped.Findings, work.paths, func(ref string) (bool, error) {
		// The reference is a path of this candidate, so it is resolved against the
		// project and must stay inside it: "../x", "././../x" and "docs/../../x"
		// all leave the tree, and a file that exists outside is not this candidate.
		root := filepath.Clean(r.opts.Dir)
		full := filepath.Join(root, filepath.FromSlash(ref))
		inside, err := filepath.Rel(root, full)
		if err != nil || inside == "." || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) || filepath.IsAbs(inside) {
			return false, nil
		}
		// A stat that failed is not a missing file: the reference may be right, and
		// telling the human to fix it would send them to edit a path that works.
		ok, err := r.files.Exists(full)
		if err != nil {
			return false, fmt.Errorf("%w at %s: %s; check the path and its permissions, then run odachi review again", errCandidateUnreadable, ref, oneLine(err.Error()))
		}
		return ok, nil
	}, r.opts.Checks, checkResults); err != nil {
		if errors.Is(err, errCandidateUnreadable) {
			return blocked(oneLine(err.Error()) + "; I wrote nothing: check the path and its permissions, then run odachi review again")
		}
		return r.refuseProof(stamped, oneLine(err.Error()), rel)
	}
	// The semantic half of the strict admission, after the proof rule: a row
	// that can block declares the evidence class the quorum reads, before the
	// merge can hide which group said what. Nothing is written yet, so a
	// refusal costs no slot.
	if err := reviewerAdmission(stamped.Findings); err != nil {
		return r.refuseProof(stamped, oneLine(err.Error()), rel)
	}
	// The lens rule reads the store only when a row claims a lens this answer
	// was not asked to judge: a successor re-raising a stored row may switch
	// lens in carry (0500), and the stored rows are what tells the two apart.
	// The current tree's own verdict is read beside the potent others, because
	// a top-up re-raises exactly the rows this tree already holds.
	if lensNeedsAdmission(stamped.Findings, asked) {
		stored, _, _, _, _, problem := r.potentRows(tree, work.paths)
		if problem != nil {
			return *problem
		}
		stored = append(stored, r.ownStoredFindings(tree)...)
		if err := lensAdmission(stamped.Findings, asked, stored); err != nil {
			return r.refuseProof(stamped, oneLine(err.Error()), rel)
		}
	}
	stamped.Findings = withoutReviewerCheckRows(stamped.Findings)

	stamped, carried, notes, problem := r.inherit(stamped, tree, work.paths, work.diff)
	if problem != nil {
		return *problem
	}
	// A measured pass or failure replaces inherited tool evidence. A blocked,
	// broken, timed-out or unknown result preserves it and adds its own row.
	var authorityNote string
	stamped.Findings, checkRows, authorityNote = r.reconcileCheckFindings(tree, stamped.Findings, checkRows, r.opts.Checks, checkResults)
	if authorityNote != "" {
		return blocked(authorityNote + "; no check dismissal was applied; fix or remove the sidecar and run odachi review again; I wrote nothing")
	}

	// The declared verdict is the one Seal refuses for contradicting the findings,
	// and that refusal keeps the answer: the reviewer is one word away from a good
	// answer. Every other Seal refusal is about the document itself and gets the
	// plain answer, because attaching it again would reproduce the same error.
	if declared := strings.TrimSpace(stamped.Verdict); declared != "" && declared != domain.Derive(stamped.Findings) {
		return r.refuseKept(stamped, oneLine(fmt.Sprintf("the verdict says %q but the rule derives %q: a causal BLOCKER or CRITICAL finding requests changes; without one there is no block",
			declared, domain.Derive(stamped.Findings))), "ask the reviewer for an answer whose findings and verdict agree, and attach it again", rel)
	}

	// The base is a tool fact like the tree and the instant before it: the
	// seal stores the resolved commit this run judged against, never the
	// spelling - "HEAD" resolved by a later reader names a later commit,
	// and the verdict stopped answering the feature it judged (0488).
	sealBase, problem := r.sealedBase(base)
	if problem != nil {
		return *problem
	}

	sealed, err := domain.Seal(stamped, tree, sealBase, r.opts.Now)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing")
	}

	target := r.storePath(rel)

	exists, err := r.files.Exists(target)
	if err != nil {
		return blocked(fmt.Sprintf("could not check whether %s already exists: %s; check the permissions", rel, oneLine(err.Error())))
	}
	// A verdict that already answered these lenses is not rewritten: the run
	// answers only what the tree still owes. A shared lens is either a lens
	// this run landed a moment ago or another run's answer, and the store says
	// which instead of replacing what it holds.
	if exists {
		existing, problem := r.storedVerdictFor(tree)
		if problem != nil {
			return *problem
		}
		if lens := collision(sealed.Lenses, existing.Lenses, landed); lens != "" {
			if r.baseDiffersFromStored(&existing, sealBase) {
				// A different sealed base is a new judging question (0488 T4),
				// not a double payment: this answer merges into the stored
				// verdict -old rows stand- and counts as a draw for the
				// lenses it answers, instead of the collision refusal.
				if sealed.Draws == nil {
					sealed.Draws = map[string]int{}
				}
				for _, name := range sealed.Lenses {
					key := strings.ToLower(strings.TrimSpace(name))
					if sealed.Draws[key] < 1 {
						sealed.Draws[key] = 1
					}
				}
			} else {
				// A part of the same run answers a lens the run itself already
				// landed: it adds the rows of the paths it carries, it does not pay
				// for the lens twice. Any other run landed nothing here, and a run
				// that re-answers a lens is the double payment this refusal exists to
				// prevent - the candidate being split says nothing about what this run
				// has stored.
				required := r.requiredLenses(work)
				held := leastPaid(existing, required)
				if held < 0 {
					held = existing.PaidFor(lens)
				}
				refusal := r.alreadyStored(r.storeLabel(rel), existing.Missing(required), held)
				refusal.Lines = append(refusal.Lines, "the lens already paid for: "+lens)
				return refusal
			}
		}
		// The stored rows carry this tree's own dismissals before they
		// merge (0500 correction 27): refutations and human retirements
		// filed for this tree judge its stored rows exactly as potentRows
		// judges a predecessor's, so a top-up cannot resurrect them open
		// beside a suppressed parrot.
		names, err := r.files.List(r.storePath(domain.Dir))
		if err != nil {
			return blocked(oneLine(err.Error()) + "; run odachi review again; I wrote nothing")
		}
		appliedExisting, mergeNotes := r.dismissedCopies(tree, existing.Findings, names)
		existing.Findings = appliedExisting
		notes = append(notes, mergeNotes...)
		// Store-global gate (0500 correction 33): this tree's own sidecar is
		// not the only judgment in the store. The existing rows are weighed
		// against the records potentRows collects from EVERY stored tree -
		// the same gateDismissed the successor, correction and docs-only
		// lanes share - so a stored open copy of a row refuted or retired
		// elsewhere travels dismissed under the matched reason instead of
		// riding the merge open beside its twin.
		potentFindings, _, dismissedEvidence, records, potentNotes, potentProblem := r.potentRows(tree, work.paths)
		if potentProblem != nil {
			return *potentProblem
		}
		notes = append(notes, potentNotes...)
		dismissedFP := make(map[string]bool)
		dismissedKeySet := make(map[string]bool)
		for _, finding := range potentFindings {
			if domain.IsDismissed(finding) {
				dismissedFP[domain.Fingerprint(finding)] = true
				if strings.TrimSpace(finding.Check) == "" {
					dismissedKeySet[dismissedKey(finding)] = true
				}
			}
		}
		existingIDs := domain.FindingIDs(existing.Findings)
		// A record read from this tree's own bytes cannot judge novelty
		// about them: its anchor may be the very content it would compare,
		// so matching it is circular and would suppress every cited row at
		// that line (0500 correction 33, found by the round-10 guard). This
		// tree's own judgments are applied above by dismissedCopies; the
		// records that carry a judgment these bytes have not already seen
		// come from other trees.
		mergeRecords := make([]dismissedRecord, 0, len(records))
		for _, rec := range records {
			if rec.tree == tree {
				continue
			}
			mergeRecords = append(mergeRecords, rec)
		}
		regated := make([]domain.Finding, 0, len(existing.Findings))
		for i, finding := range existing.Findings {
			if domain.IsDismissed(finding) || strings.TrimSpace(finding.Check) != "" {
				regated = append(regated, finding)
				continue
			}
			record, suppressed := r.gateDismissed(finding, existingIDs[i], tree, work.diff, mergeRecords, dismissedEvidence, dismissedFP, dismissedKeySet)
			if !suppressed {
				regated = append(regated, finding)
				continue
			}
			// Not counted again: inherit already counted this copy's
			// discard when it weighed the same row moments ago, and the
			// kept-dismissed line stays truthful at one (0500 corr. 33).
			if record != nil && strings.TrimSpace(record.reason) != "" {
				regated = append(regated, domain.Dismiss(finding, record.reason))
			}
		}
		existing.Findings = regated
		sealed = r.mergeForStore(existing, sealed)
		// A measured pass or failure owns the current tool state. An unmeasured
		// result keeps the existing evidence and may add its own blocking row.
		sealed.Findings, checkRows, authorityNote = r.reconcileCheckFindings(tree, sealed.Findings, checkRows, r.opts.Checks, checkResults)
		if authorityNote != "" {
			return blocked(authorityNote + "; no check dismissal was applied; fix or remove the sidecar and run odachi review again; I wrote nothing")
		}
		// The union has to be sealed again: the merge derives nothing, and a verdict
		// without its derived field is a file that says nothing about itself.
		resealed, err := domain.Seal(sealed, tree, sealBase, r.opts.Now)
		if err != nil {
			return blocked(oneLine(err.Error()) + "; I wrote nothing")
		}
		sealed = resealed
	}

	// A correction completes the verdict it names: the rows of the paths that did
	// not move are the predecessor's, and they keep the whole candidate answered
	// while this run paid only for the delta. The union is sealed again because a
	// merge derives nothing, and the predecessor's base is the one that makes the
	// stored verdict answer the feature's diff instead of the correction's.
	if strings.TrimSpace(r.opts.Since) != "" {
		predecessor, problem := r.sinceVerdict()
		if problem != nil {
			return *problem
		}
		// Two corrections are the method's budget: one batch that answers every
		// blocker, then one re-verification of what is left. A third round is a loop
		// somebody has to own, and the human's reason is the only exit (0296).
		if rounds := r.correctionRounds(predecessor); rounds >= 2 && strings.TrimSpace(r.opts.Because) == "" {
			return blocked(fmt.Sprintf(
				"this would be the third correction of %s and the chain already holds %d: a correction costs a paid review, and a third one needs a reason - run it again with --because \"<why>\"",
				predecessor.Tree, rounds))
		}
		// The predecessor answers the paths that did not move. A row about bytes the
		// fix changed is a receipt for bytes nobody judged, so it travels only when
		// its blob still matches -the rule 0133 wrote for inheritance-, and a
		// finding still travels when it blocks over a path the feature's root range
		// introduced.
		findings, passes, carriedNotes, problem := r.carriedRows(predecessor, tree, work.diff)
		if problem != nil {
			return *problem
		}
		// No suppressed increment here: inherit already counted this
		// copy's discard when it weighed the same row as a potent carry
		// moments ago — the count stays truthful at one (0500 corr. 31).
		notes = append(notes, carriedNotes...)
		// A fresh row that already survived inherit's novelty test
		// supersedes its dismissed carried twin: without this, the merge's
		// first-wins dedup would keep the dismissed predecessor row and
		// drop the standing fresh one (0500 correction 5).
		standing := make(map[string]bool, len(sealed.Findings))
		for _, finding := range sealed.Findings {
			if !domain.IsDismissed(finding) && strings.TrimSpace(finding.Check) == "" {
				standing[findingKey(finding)] = true
			}
		}
		if len(standing) > 0 {
			kept := make([]domain.Finding, 0, len(findings))
			for _, finding := range findings {
				if domain.IsDismissed(finding) && standing[findingKey(finding)] {
					continue
				}
				kept = append(kept, finding)
			}
			findings = kept
		}
		predecessor.Findings = findings
		predecessor.Passes = passes
		sealed = mergeVerdicts(predecessor, sealed)
		// A correction's measured pass or failure replaces predecessor tool
		// evidence. An unmeasured result preserves that evidence and adds its own
		// row, so approval drift cannot launder a measured blocker.
		sealed.Findings, _, authorityNote = r.reconcileCheckFindings(tree, sealed.Findings, checkRows, r.opts.Checks, checkResults)
		if authorityNote != "" {
			return blocked(authorityNote + "; no check dismissal was applied; fix or remove the sidecar and run odachi review again; I wrote nothing")
		}
		sealed.Tree = tree
		// The chain is the direct link: this verdict completes the predecessor,
		// not the verdict the predecessor itself completed, so a reader can walk
		// the rounds one file at a time (0296).
		sealed.Corrects = predecessor.Tree
		base := strings.TrimSpace(sealed.Base)
		if base == "" {
			base = r.correctionBase(predecessor)
		}
		// The correction seals a resolved commit too: the predecessor's
		// spelling resolves through its own epoch, never through today's
		// repository state (0488).
		resolvedBase, problem := r.sealedCorrectionBase(predecessor, base)
		if problem != nil {
			return *problem
		}
		resealed, err := domain.Seal(sealed, tree, resolvedBase, r.opts.Now)
		if err != nil {
			return blocked(oneLine(err.Error()) + "; I wrote nothing")
		}
		sealed = resealed
	}

	// The declaration comes before the rows, and it is the answer's: a changed
	// path it leaves out is a hole, and a path nobody changed is an invention.
	// The caller cannot complete it, because the caller is not the reader.
	if len(asked) > 0 {
		if len(allowed) == 0 {
			allowed = work.paths
		}
		// A correction judges a delta but the verdict speaks for the whole
		// candidate: the paths the feature changed at its root base, the
		// moved ones, and the predecessor's declared paths are all legitimate
		// paths to declare.
		if r.sinceNextTree() != "" {
			moved := work.paths
			if r.work != nil {
				moved = r.work.paths
			}
			paths, problem := r.correctionInspectionPaths(moved)
			if problem != nil {
				return *problem
			}
			if len(paths) > 0 {
				allowed = paths
			}
		}
		if outcome, ok := inspectionRefusal(stamped, work.paths, allowed); !ok {
			return r.refuseInspection(stamped, rel, outcome)
		}
	}

	// Coverage is a promise of this command, not a surprise of the gate: a store
	// cannot be rewritten, so a verdict written with a hole would leave the tree
	// with no way out. The answer is refused before it is filed, and the refusal
	// names the rows while the reviewer's answer is still in hand.
	gaps, problem := r.uncoveredBy(sealed, work, asked, final)
	if problem != nil {
		return *problem
	}
	if len(gaps) > 0 {
		return r.refuse(sealed, gaps, rel)
	}

	// The record of a raised scope is written here, after every refusal this store
	// can answer and immediately before the verdict it explains: an attached verdict
	// is filed the same way a run's is, and a refusal must leave nothing behind -
	// gentle-ai creates no authority for a refusal, and in odachi the verdict is that
	// authority. A run's own groups pass judged, and exec files the record once for
	// the whole selection instead of once per group.
	if judged == nil {
		// The scope is measured against the same rule the stamp used: the class of
		// the candidate plus the lens each declared risk names is what the evidence
		// asks for, so an attached answer that covers it raised nothing. A correction
		// also inherits the predecessor verdict's lenses: those are carried, not
		// added by a person, and demanding --because for them was the false refusal.
		required, reqProblem := r.basisLenses(candidate{base: base, tree: tree, paths: work.paths, diff: work.diff})
		if reqProblem != nil {
			return *reqProblem
		}
		if strings.TrimSpace(r.opts.Since) != "" {
			if predecessor, problem := r.sinceVerdict(); problem == nil {
				required = domain.Add(required, predecessor.Lenses)
			}
		}
		if problem := r.widenedRefusal(tree, required, sealed.Lenses); problem != nil {
			return *problem
		}
		if problem := r.fileScope(tree, required, sealed.Lenses); problem != nil {
			return *problem
		}
	}

	// An approval is born pending: the token is minted over the file that is
	// written, and only the exact ack makes it final. The rule is one function
	// (domain.SealAck) because this is not the only writer: a rewrite re-asks
	// for the ack, since the token hashes the rendered verdict - seal instant
	// included - and a merge can never prove a stored seal describes the bytes
	// it writes. A changes_requested carries none. A legacy file still READS as
	// final (absence is final); rewriting it is what asks for a token.
	// A partial verdict is not an approval yet: only the verdict that covers every
	// lens this tree requires is born pending with a token to acknowledge.
	partial := false
	if sealed.Verdict == domain.Approved {
		full := r.work
		if full == nil {
			full = work
		}
		partial = len(sealed.Missing(r.requiredLenses(full))) > 0
	}
	if partial {
		sealed.Ack = nil
	} else {
		sealed = domain.SealAck(sealed)
	}

	// A verdict that already stood is merged and rewritten under the store lock;
	// a verdict that did not exist is published, never replaced. The second
	// writer of one tree loses the race instead of clobbering the first: the
	// exists-check above read before this run judged, and only the no-replace
	// publication is atomic against a writer that landed in between.
	rendered := domain.Render(sealed)
	if exists {
		if err := r.files.Write(target, rendered); err != nil {
			return blocked(fmt.Sprintf("could not write the verdict %s: %s; check the permissions and run odachi review%s --attach <file> again",
				rel, oneLine(err.Error()), r.contextNext()))
		}
	} else if err := r.publish(target, rendered); err != nil {
		if errors.Is(err, ErrAlreadyPublished) {
			return r.alreadyStored(r.storeLabel(rel), nil, -1)
		}
		return blocked(fmt.Sprintf("could not write the verdict %s: %s; check the permissions and run odachi review%s --attach <file> again",
			rel, oneLine(err.Error()), r.contextNext()))
	}
	r.dropRefused(tree)
	// The verdict is the evidence and the question is not: the moment it lands,
	// the prompts the project stopped keeping go. The note, when there is one,
	// says the store kept them -a failed read is never an empty store- and the
	// verdict stays whatever the sweep could not do.
	pruneNote := r.prunePrompts()

	message := "verdict saved in " + r.storeLabel(rel) + ": " + sealed.Verdict
	lines := []string{message, "reviewer: " + whoAndWhen(sealed), lenses(sealed.Lenses)}
	if sealed.Pending() {
		// The token is printed here and nowhere else: the file is the only
		// source afterwards, and a command assembled from a field name is one
		// the human would get wrong once.
		lines = append(lines, "ack: pending - seal it with "+sealed.AckCommand())
	}
	if downgraded > 0 {
		lines = append(lines, fmt.Sprintf("earned blocking: %d finding(s) downgraded for citing outside the candidate", downgraded))
	}
	if corrected, problem := r.sinceVerdict(); problem == nil && strings.TrimSpace(corrected.Tree) != "" {
		lines = append(lines, "completed the verdict of "+corrected.Tree)
		// The reason a third correction was allowed is part of the record a human
		// reads: a waiver nobody can see is silence with paperwork (0296).
		if because := strings.TrimSpace(r.opts.Because); because != "" && r.correctionRounds(corrected) >= 2 {
			lines = append(lines, "correction allowed by a reason: "+because)
		}
	}
	if carried.findings+carried.passes > 0 {
		lines = append(lines, fmt.Sprintf("carried from the store: %d potent finding(s) and %d potent pass(es) about unchanged bytes", carried.findings, carried.passes))
	}
	if carried.suppressed > 0 {
		lines = append(lines, fmt.Sprintf("kept dismissed: %d re-raised finding(s) discarded by fingerprint", carried.suppressed))
	}
	lines = append(lines, notes...)
	if pruneNote != "" {
		lines = append(lines, pruneNote)
	}
	return Result{
		Code:    CodeOK,
		Message: message,
		Lines:   lines,
		Verdict: &sealed,
		Ack:     sealed.AckToken(),
		Lenses:  sealed.Lenses,
		Files:   []string{r.storeLabel(rel)},
	}
}

// storeRefutation seals a refuter's answer and writes it beside the verdict,
// once. Everything that can be wrong with it is refused before the write, so a
// refusal leaves no file and nothing to clean up.
func (r *runner) storeRefutation(answer domain.Refutation, refuter string) Result {
	// The order matters: the checks that decide whether this document may exist
	// run before the store is prepared, so a refusal writes nothing at all.
	work, problem := r.worktree()
	if problem != nil {
		return *problem
	}
	tree := work.tree

	verdict, problem := r.storedVerdictFor(tree)
	if problem != nil {
		return *problem
	}

	if strings.TrimSpace(answer.Refuter) == "" {
		answer.Refuter = refuter
	}

	evidence := domain.CitationEvidence{Tree: tree, Diff: work.diff}
	sealed, err := domain.SealRefutation(answer, verdict.Findings, evidence, r.opts.Now)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing")
	}

	// The name is the only identity a refuter has, and the quorum counts accounts:
	// a second answer from one that already answered is one opinion written twice.
	if filed, _ := r.storedRefutations(tree, verdict.Findings, evidence); sameRefuter(filed, sealed.Refuter) {
		return blocked(fmt.Sprintf("the refuter %q already answered this tree: a second answer from the same account is not a second witness",
			sealed.Refuter))
	}

	round, refusal := r.nextRefutationRound(tree)
	if refusal != "" {
		return blocked(refusal + "; I wrote nothing")
	}
	if round == 0 {
		return blocked(fmt.Sprintf("this tree already has %d refutations and %d is the ceiling: a finding they did not lift needs a fix, not another witness",
			domain.MaxWitnesses, domain.MaxWitnesses))
	}

	rel, err := domain.RefutationPath(tree, round)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; I wrote nothing")
	}
	target := r.storePath(rel)

	exists, err := r.files.Exists(target)
	if err != nil {
		return blocked(fmt.Sprintf("could not check whether %s already exists: %s; check the permissions", rel, oneLine(err.Error())))
	}
	if exists {
		return alreadyRefuted(rel)
	}

	// The check above is the fast path; the publication is the rule. A writer
	// that landed the same name in between is refused here, and the first
	// refutation stands.
	if err := r.publish(target, domain.RenderRefutation(sealed)); err != nil {
		if errors.Is(err, ErrAlreadyPublished) {
			return alreadyRefuted(rel)
		}
		return blocked(fmt.Sprintf("could not write the refutation %s: %s; check the permissions", rel, oneLine(err.Error())))
	}

	stands, refuted := counts(sealed)
	message := "refutation saved in " + r.storeLabel(rel) + " (" + witnessWhen(sealed) + ") · " +
		domain.Stands + ": " + fmt.Sprint(stands) + " · " + domain.Refuted + ": " + fmt.Sprint(refuted)
	if still := r.stillBlockingLine(tree, verdict.Findings, evidence); still != "" {
		message += "\n" + still
	}
	return Result{
		Code:       CodeOK,
		Message:    "refutation saved in " + r.storeLabel(rel),
		Lines:      []string{message},
		Refutation: &sealed,
		Lenses:     verdict.Lenses,
		Files:      []string{rel},
	}
}

// sameRefuter reports whether one of the filed answers carries this name. The name
// is the only identity a refuter has, so it is compared trimmed and
// case-insensitively, and an empty name is one anonymous account like any other.
func sameRefuter(answers domain.Answers, name string) bool {
	trimmed := strings.ToLower(strings.TrimSpace(name))
	for _, answer := range answers {
		if strings.ToLower(strings.TrimSpace(answer.Refuter)) == trimmed {
			return true
		}
	}
	return false
}

// stillBlockingLine says what the witnesses have not settled yet, so the human
// knows whether the block is decided or how many answers it still needs. An empty
// line means nothing blocks.
func (r *runner) stillBlockingLine(tree string, findings []domain.Finding, evidence domain.CitationEvidence) string {
	answers, _ := r.storedRefutations(tree, findings, evidence)
	finding, blocking := domain.BlockingAfter(findings, answers, evidence)
	if !blocking {
		return ""
	}
	id := ""
	if index := domain.IndexOf(findings, finding); index >= 0 {
		id = domain.FindingIDs(findings)[index]
	}
	return fmt.Sprintf("%s still blocks: %d of %d cited refutations (%s finding)",
		id, answers.RefutedBy(id, finding, evidence), domain.RequiredWitnesses(finding), finding.EvidenceClass())
}

// stampLenses records the lenses this candidate's class asks for, the lens each
// risk the commits declared names, the ones the human asked for, and whatever an
// attached verdict declared on its own. The class comes from the floor, the same
// reading the prompt used; the declared risks come from the range's base, because
// an attached answer is not asked to declare what the gate will demand. A declared
// lens joins only where the class already asks for one: a document asks for
// nothing, and stamping a risk's lens on it would make the answer look wider than
// its evidence and demand a --because for a scope no reading could fill (0301,
// 0373). When exactly one lens answers this tree, every finding without a lens is
// its answer: with one specialist running, the attribution is not in doubt.
func (r *runner) stampLenses(verdict domain.Verdict, base string, class domain.Tier) (domain.Verdict, *Result) {
	extra, err := domain.ParseLenses(r.opts.Lens)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; I wrote nothing")
		return domain.Verdict{}, &problem
	}

	required := domain.Lenses(class)
	if len(required) > 0 {
		required = domain.Add(required, domain.LensesForRisk(r.declaredRisks(base)))
	}

	stamped := verdict
	stamped.Lenses = domain.Add(required, domain.Add(extra, verdict.Lenses))

	if len(stamped.Lenses) == 1 {
		for i, finding := range stamped.Findings {
			if strings.TrimSpace(finding.Check) != "" {
				// A tool's row names the tool, not a specialist: giving it the
				// tree's only lens would say a model found what a linter did.
				continue
			}
			if strings.TrimSpace(finding.Lens) == "" {
				stamped.Findings[i].Lens = stamped.Lenses[0]
			}
		}
	}
	return stamped, nil
}

// placeholderModel reports whether a declared model is a placeholder instead of
// an identity a human could compare: "unknown" and its kin say nobody knows who
// judged, and storing them as attribution is worse than storing silence.
func placeholderModel(model string) bool {
	switch strings.ToLower(strings.TrimSpace(domain.ModelIdentity(model))) {
	case "", "unknown", "n/a", "na", "none", "null", "?":
		return true
	}
	return false
}

// stampAttachModel attributes an attached or fill answer. With --model the flag
// is the human's statement of who judged it and overrides the answer's model and
// per-lens attribution; without it a usable declared model stands and the
// session fills only silence. Placeholders such as "unknown" are silence, never a
// judge, and a run with no model to name refuses the save.
func (r *runner) stampAttachModel(verdict domain.Verdict) (domain.Verdict, *Result) {
	flagModel := strings.TrimSpace(r.opts.Model)
	if flagModel != "" {
		checked, err := domain.NormalizeModel(flagModel)
		if err != nil {
			problem := r.refused(r.opts.Attach, err.Error())
			return domain.Verdict{}, &problem
		}
		if placeholderModel(checked) {
			problem := r.refused(r.opts.Attach, "model "+strconv.Quote(checked)+" is not a model identity; name the model that judged it with --model <provider/model>")
			return domain.Verdict{}, &problem
		}
		stamped := verdict
		if len(stamped.Lenses) == 0 {
			stamped.Model = checked
			return stamped, nil
		}
		stamped.Model = checked
		if stamped.Models == nil {
			stamped.Models = make(map[string]string, len(stamped.Lenses))
		}
		if stamped.ModelSources == nil {
			stamped.ModelSources = make(map[string]domain.Source, len(stamped.Lenses))
		}
		for _, lens := range stamped.Lenses {
			name := strings.ToLower(strings.TrimSpace(lens))
			if name == "" {
				continue
			}
			stamped.Models[name] = checked
			stamped.ModelSources[name] = domain.SourceFlag
		}
		return stamped, nil
	}

	cleaned := verdict
	if placeholderModel(cleaned.Model) {
		cleaned.Model = ""
	}
	for key, model := range cleaned.Models {
		if placeholderModel(model) {
			delete(cleaned.Models, key)
			delete(cleaned.ModelSources, key)
		}
	}

	declared := make(map[string]bool, len(cleaned.Models))
	for key, model := range cleaned.Models {
		if strings.TrimSpace(model) != "" {
			declared[strings.ToLower(strings.TrimSpace(key))] = true
		}
	}
	var omitted []string
	for _, lens := range cleaned.Lenses {
		name := strings.ToLower(strings.TrimSpace(lens))
		if name == "" {
			continue
		}
		if declared[name] || strings.TrimSpace(cleaned.Model) != "" {
			continue
		}
		omitted = append(omitted, name)
	}
	if len(omitted) == 0 {
		return cleaned, nil
	}

	stamp := r.hostModelFor()
	checked, err := domain.NormalizeModel(stamp)
	if err != nil {
		problem := r.refused(r.opts.Attach, err.Error())
		return domain.Verdict{}, &problem
	}
	if placeholderModel(checked) {
		checked = ""
	}
	if checked == "" {
		remedy := fmt.Sprintf("run %s --model <id> to stamp the model that judged it", r.attachNext(r.opts.Attach))
		if r.opts.Fill {
			remedy = fmt.Sprintf("run %s --model <id> to stamp the model that judged it", r.fillNext())
		}
		problem := r.refused(r.opts.Attach, fmt.Sprintf("the answer for %s does not say who judged it, and no model can be named to stamp: pass --model <provider/model> or let the session name one (ODACHI_MODEL or the session would also fill it): %s",
			strings.Join(omitted, ", "), remedy))
		return domain.Verdict{}, &problem
	}

	stamped := cleaned
	if stamped.Models == nil {
		stamped.Models = make(map[string]string, len(omitted))
	}
	if stamped.ModelSources == nil {
		stamped.ModelSources = make(map[string]domain.Source, len(omitted))
	}
	for _, lens := range omitted {
		stamped.Models[lens] = checked
		stamped.ModelSources[lens] = domain.SourceSession
	}
	return stamped, nil
}

// stampModels gives every lens this answer claims the model the answer names, and
// leaves a lens that already has one alone. An attached answer said who judged once
// and its per-lens map stayed empty; a reader then fell back to the project's table
// and named a model that never read the candidate. What the answer says is the
// only first-hand account of who answered.
func stampModels(verdict domain.Verdict) domain.Verdict {
	model := strings.TrimSpace(verdict.Model)
	if model == "" {
		return verdict
	}

	stamped := verdict
	if stamped.Models == nil {
		stamped.Models = make(map[string]string, len(stamped.Lenses))
	}
	if stamped.ModelSources == nil {
		stamped.ModelSources = make(map[string]domain.Source, len(stamped.Lenses))
	}
	for _, lens := range stamped.Lenses {
		if strings.TrimSpace(stamped.Models[lens]) == "" {
			stamped.Models[lens] = model
			stamped.ModelSources[lens] = domain.SourceAnswer
		}
	}
	return stamped
}

// stampBlobs gives every finding its content receipt: the blob id of the file as
// it stands in this worktree, measured by the git port and never read from the
// verdict. Whatever the reviewer declared is overwritten — a hash is a fact
// about bytes, and facts of this kind are computed, not declared.
//
// A path the port cannot hash answers "" with no error: the candidate deleted
// that file, or the reviewer invented the path. That finding is stored without a
// receipt, and the gate later has no implicit coverage to pretend: it is the
// blob-less finding the coverage arithmetic refuses to extend.
func (r *runner) stampBlobs(verdict domain.Verdict) (domain.Verdict, *Result) {
	stamped := verdict
	for i, finding := range stamped.Findings {
		if strings.TrimSpace(finding.Check) != "" {
			// A tool's row is about the candidate, not about a file: there are no
			// bytes to hash and a receipt here would name a path nobody read.
			continue
		}
		blob, problem := r.stampBlob("the finding's content receipt", finding.Path)
		if problem != nil {
			return domain.Verdict{}, problem
		}
		stamped.Findings[i].Blob = blob
	}

	// A pass is stamped with the same rule as a finding: a row that is clean
	// must name the bytes that were measured clean. Only the reviewer's fresh
	// rows reach this function, so a stamping here can only strengthen the
	// answer, never make it older than it is.
	for i, clean := range stamped.Passes {
		blob, problem := r.stampBlob("the pass's content receipt", clean.Path)
		if problem != nil {
			return domain.Verdict{}, problem
		}
		stamped.Passes[i].Blob = blob
	}
	return stamped, nil
}

// stampBlob is one content receipt measured. A path the port cannot hash gets
// no receipt and no error: a file that is not in the worktree (the candidate
// deleted it, or the reviewer invented the path) has no bytes to stamp. A real
// git failure blocks the storing — receipts of that kind are guesses.
func (r *runner) stampBlob(what, path string) (string, *Result) {
	blob, err := r.git.BlobHash(r.opts.Dir, path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not hash %s to stamp %s: %s; I wrote nothing", path, what, oneLine(err.Error())))
		return "", &problem
	}
	return blob, nil
}

// uncoveredBy is what one answer still owes the tree: the (file, lens) rows of
// the lenses it claimed, for every file whose bytes git can measure now. The
// arithmetic is the gate's (domain.Uncovered), asked here so the human hears it
// while the answer is still in hand instead of at `odachi check`, after the call
// was paid for and the file can no longer be rewritten.
//
// A lens this run did not claim is not a gap: it is a lens another run was
// asked for. A correction is the exception, but only its final unit: the verdict
// that unit completes answers every path of the feature for the lenses its commits
// declared, so that is where the merged coverage is validated. An earlier unit of a
// split correction answers only the rows it was asked for; a row a later unit will
// answer is not its gap, and refusing it there would throw away a paid answer. A
// file git cannot measure is not one either - a deleted path owes no answer about
// bytes that are not here.
func (r *runner) uncoveredBy(verdict domain.Verdict, work *worktree, asked []string, final bool) ([]domain.Gap, *Result) {
	claimed := make(map[string]bool, len(asked))
	for _, lens := range asked {
		claimed[strings.ToLower(strings.TrimSpace(lens))] = true
	}

	paths, diff := work.paths, work.diff
	correction := strings.TrimSpace(r.opts.Since) != "" && work.base != "" && work.base != EmptyTree
	wholeFeature := correction && final
	if wholeFeature {
		// A correction owes the whole feature, not its delta: the verdict it
		// completes answers the merged candidate -the feature's base against the
		// tree that stands- and check reads exactly that. Validating the merged
		// coverage names an unchanged path whose declared lens has no row before
		// anything a gate would refuse is stored. A base that names no range keeps
		// the delta: there is nothing to merge with.
		_, featurePaths, featureDiff, err := r.git.Candidate(r.opts.Dir, work.base)
		if err != nil {
			problem := blocked(fmt.Sprintf("could not read the feature the correction completes (base %s): %s; fix the repository and run odachi review --since %s again",
				work.base, oneLine(err.Error()), strings.TrimSpace(r.opts.Since)))
			return nil, &problem
		}
		paths, diff = featurePaths, featureDiff
	}

	need := domain.NeedWith(paths, diff, r.declaredRisks(work.base))
	blobs := make(map[string]string, len(need))
	for path, lenses := range need {
		kept := make([]string, 0, len(lenses))
		for _, lens := range lenses {
			if wholeFeature || claimed[strings.ToLower(lens)] {
				kept = append(kept, lens)
			}
		}
		if len(kept) == 0 {
			delete(need, path)
			continue
		}
		need[path] = kept

		blob, problem := r.stampBlob("the coverage row's content receipt", path)
		if problem != nil {
			return nil, problem
		}
		if blob == "" {
			delete(need, path)
			continue
		}
		blobs[path] = blob
	}
	return verdict.Uncovered(need, blobs), nil
}

// uncovered is the refusal for an answer that answered less than it claimed.
// It names the rows, because "a row is missing" without the row is a riddle the
// human pays for twice.
func uncovered(gaps []domain.Gap) string {
	first := gaps[0]
	return fmt.Sprintf("the answer does not cover %s under the %s lens (%d row(s) missing); no verdict was written",
		first.Path, first.Lens, len(gaps))
}

// refuseKept keeps the answer the run would not seal and says where it is. The
// bytes were paid for, and the correction is one row away: a fresh review is the
// wrong price for an answer that only needs the reference or the verdict it got
// wrong. hint says what to change; the tool never edits the answer to pass.
func (r *runner) refuseKept(sealed domain.Verdict, reason, hint, rel string) Result {
	kept, problem := r.keepRefused(sealed, rel)
	if problem != nil {
		return blocked(reason + "; I could not keep it: " + problem.Message + "; check the store's permissions and run odachi review again")
	}
	return Result{
		Code:    CodeBlocked,
		Message: reason,
		Lines: []string{
			reason,
			"the answer is kept in " + kept + ": " + hint + " - a verdict is not edited to pass the gate",
			"next: " + r.attachNext(kept),
		},
	}
}

// refuseProof is the proof rule's refusal: the same kept answer, with the hint the
// missing reference deserves.
func (r *runner) refuseProof(sealed domain.Verdict, reason, rel string) Result {
	return r.refuseKept(sealed, reason, "add the reference the sentence asks for, or name the check this run measured, and attach the answer again", rel)
}

// refuse keeps the answer the run would not seal and says where it is. The
// reviewer was paid for those bytes: throwing them away means paying again for
// the same rejection. The file lives in the store the project already ignores,
// and its name is the tree plus a digest of the answer, so two different answers
// coexist and the same one is written once - an occupied slot is never
// overwritten.
func (r *runner) refuse(sealed domain.Verdict, gaps []domain.Gap, rel string) Result {
	message := uncovered(gaps)

	kept, problem := r.keepRefused(sealed, rel)
	if problem != nil {
		message += "; I could not keep it: " + problem.Message
		return blocked(message)
	}

	rows := make([]string, 0, len(gaps))
	for _, gap := range gaps {
		rows = append(rows, gap.Path+" ("+gap.Lens+")")
	}
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines: []string{
			message,
			"rows missing: " + strings.Join(rows, ", "),
			"the answer is kept in " + kept + ": ask the reviewer for these rows with " + r.fillNext() + " - a verdict is not edited to pass the gate",
			"next: " + r.fillNext(),
			"or attach a completed answer by hand: " + r.attachNext(kept),
		},
	}
}

// promptTooBig refuses a run whose prompt is larger than the project pays for.
// The size is the one fact odachi knows before spending, and a reviewer that
// stalls at a size does not answer late: it does not answer at all.
func (r *runner) promptTooBig(prompts []string) *Result {
	limit := r.opts.MaxPromptKB
	if limit <= 0 {
		return nil
	}

	for _, text := range prompts {
		size := (len(text) + 1023) / 1024
		if size <= limit {
			continue
		}
		message := fmt.Sprintf("the review prompt is %d KB and odd/review.toml allows %d KB: no reviewer was started", size, limit)
		problem := Result{
			Code:    CodeBlocked,
			Message: message,
			Lines: []string{
				message,
				"next: raise max_prompt_kb in odd/review.toml to the size your reviewer really takes",
				"or give the review a smaller candidate: the limit is the reviewer's, not odachi's",
				"why: a reviewer that stalls at a size does not answer late, it does not answer at all",
			},
		}
		return &problem
	}
	return nil
}

// inspectionKind is the stable identity of a declaration refusal. Callers
// that must recognize the refusal -the fill lane deciding its next line-
// match this kind, never the message's prose: a reworded sentence in
// inspectionRefusal must not silently change what a caller decides.
type inspectionKind int

const (
	inspectionOK inspectionKind = iota
	inspectionMissingDeclaration
	inspectionUnavailable
	inspectionIncomplete
	inspectionForeign
)

// inspectionOutcome is a declaration refusal with its identity attached:
// kind is what a caller matches on, message is the full sentence a human
// reads (byte-identical to what this verb has always printed), core is that
// same sentence without the refusal tail a prompt must not echo, and detail
// is the lines under it.
type inspectionOutcome struct {
	kind    inspectionKind
	message string
	core    string
	detail  []string
}

// inspectionRefusal says why an answer's declaration does not describe the
// candidate it judges, or ok when it does. It is the half of coverage a row
// cannot carry: the rows say what was answered, and this says who read the tree
// and whether it read all of it.
//
// mustCover is the slice the prompt carried, and a path it leaves out is a hole.
// allowed is the whole candidate, and a path outside it is an invention. A split
// run is where the two differ: the reviewer of a part reads the frozen candidate,
// which holds every changed file, so judging the invention against the slice
// refused an answer --attach accepted for the very same bytes.
func inspectionRefusal(verdict domain.Verdict, mustCover, allowed []string) (inspectionOutcome, bool) {
	declared := verdict.Inspection
	if declared == nil {
		core := "the answer does not say what its reviewer inspected: it carries no \"inspection\""
		return inspectionOutcome{
			kind:    inspectionMissingDeclaration,
			message: core + "; no verdict was written",
			core:    core,
			detail:  []string{"the candidate changed: " + strings.Join(allowed, ", ")},
		}, false
	}

	if declared.Status == domain.InspectionUnavailable {
		core := "the reviewer could not inspect the candidate: " + oneLine(declared.Reason)
		return inspectionOutcome{
			kind:    inspectionUnavailable,
			message: core + "; no verdict was written",
			core:    core,
			detail:  []string{"ask the reviewer to read the candidate and answer again when it can"},
		}, false
	}

	missing, _ := verdict.InspectionCoverage(mustCover)
	if len(missing) > 0 {
		core := fmt.Sprintf("the declaration leaves %d changed path(s) out: %s", len(missing), strings.Join(missing, ", "))
		return inspectionOutcome{
			kind:    inspectionIncomplete,
			message: core + "; no verdict was written",
			core:    core,
			detail:  []string{"ask the reviewer to declare the paths it read - a verdict is not edited to pass the gate"},
		}, false
	}
	_, foreign := verdict.InspectionCoverage(allowed)
	if len(foreign) > 0 {
		core := fmt.Sprintf("the declaration names %d path(s) the candidate does not change: %s", len(foreign), strings.Join(foreign, ", "))
		return inspectionOutcome{
			kind:    inspectionForeign,
			message: core + "; no verdict was written",
			core:    core,
			detail:  []string{"the declaration is the reviewer's account of this candidate: list the changed paths, nothing else"},
		}, false
	}
	return inspectionOutcome{}, true
}

// refuseInspection keeps the answer and says where it is, like refuse does for a
// missing row. The reviewer was paid for those bytes, and the next reader is the
// reviewer: the caller attaching the file is not the one who read the candidate.
func (r *runner) refuseInspection(sealed domain.Verdict, rel string, outcome inspectionOutcome) Result {
	message := outcome.message
	kept, problem := r.keepRefused(sealed, rel)
	if problem != nil {
		message += "; I could not keep it: " + problem.Message
		return blocked(message)
	}

	lines := append([]string{message}, outcome.detail...)
	lines = append(lines,
		"the answer is kept in "+kept+": ask the reviewer for the declaration with "+r.fillNext()+" - a verdict is not edited to pass the gate",
		"next: "+r.fillNext())
	return Result{
		Code:           CodeBlocked,
		Message:        message,
		Lines:          lines,
		inspectionKind: outcome.kind,
	}
}

// prunePrompts applies the project's keep_prompts the moment a verdict lands: a
// prompt is the question, not the evidence, and the store keeps the ones the
// project still wants. The rule is the one `odachi clean` reports, asked of the
// same domain answer, so the verb and the write cannot disagree.
//
// A store this run cannot read or remove prunes nothing and says so. A prompt
// left behind costs a file; a question removed on a guess costs a paid answer.
func (r *runner) prunePrompts() string {
	root := r.storePath(domain.Dir)
	names, err := r.files.List(root)
	if err != nil {
		return "the prompts stayed: could not read " + r.storeLabel(domain.Dir) + ": " + oneLine(err.Error())
	}

	files := make([]domain.StoreFile, 0, len(names))
	for _, name := range names {
		at, err := r.files.ModTime(filepath.Join(root, name))
		if err != nil {
			return "the prompts stayed: could not read " + r.storeLabel(domain.Dir+"/"+name) + ": " + oneLine(err.Error())
		}
		files = append(files, domain.StoreFile{Name: name, At: at})
	}

	forget := domain.PromptsToForget(files, r.opts.KeepPrompts)
	if len(forget) == 0 {
		return ""
	}
	doomed := make([]string, 0, len(forget))
	for name := range forget {
		doomed = append(doomed, name)
	}
	sort.Strings(doomed)

	removed := 0
	for _, name := range doomed {
		if err := r.files.Remove(filepath.Join(root, name)); err != nil {
			return fmt.Sprintf("disposed of %d %s and kept %d: %s could not be removed: %s",
				removed, pluralFiles(removed), len(doomed)-removed,
				r.storeLabel(domain.Dir+"/"+name), oneLine(err.Error()))
		}
		removed++
	}
	return ""
}

// pluralFiles keeps the note's arithmetic readable: a count and its noun.
func pluralFiles(n int) string {
	if n == 1 {
		return "prompt"
	}
	return "prompts"
}

// keptRefusedLines names the refused answers a tree still holds for --fill. A
// tree with no verdict and a kept answer used to answer "there is no review" and
// stop there; the refused file is the paid work and the fill command is the way
// to finish it. No listing error is reported here: --show is a read, and a store
// that cannot be listed simply has no kept answers to name.
func (r *runner) keptRefusedLines(tree string) []string {
	rel, err := domain.Path(tree)
	if err != nil {
		return nil
	}
	dir := filepath.Dir(r.storePath(rel))
	names, err := r.files.List(dir)
	if err != nil {
		return nil
	}
	prefix := tree + ".refused-"
	var kept []string
	for _, name := range names {
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".json") {
			continue
		}
		kept = append(kept, r.storeLabel(domain.Dir+"/"+name))
	}
	if len(kept) == 0 {
		return nil
	}
	sort.Strings(kept)
	return []string{
		"kept answer: " + strings.Join(kept, ", ") + " (a refused answer kept for --fill)",
		"next: " + r.fillNext() + " completes it, or " + r.fillAttachNext("<file>") + " merges a finished answer",
	}
}

// dropRefused removes the answers kept for this tree: the sealed verdict is the
// record now, and a refused answer it supersedes is litter. Best effort on
// purpose: the verdict is already written, the folder is ignored, and failing a
// stored review for a leftover would be worse than the leftover.
func (r *runner) dropRefused(tree string) {
	rel, err := domain.Path(tree)
	if err != nil {
		return
	}
	dir := filepath.Dir(r.storePath(rel))
	names, err := r.files.List(dir)
	if err != nil {
		return
	}
	prefix := tree + ".refused-"
	for _, name := range names {
		if strings.HasPrefix(name, prefix) {
			_ = r.files.Remove(filepath.Join(dir, name))
		}
	}
}

// keepRefused writes the answer under a name its own bytes decide and returns the
// project-relative path. Writing twice the same bytes writes nothing the second
// time: the name is the content.
func (r *runner) keepRefused(sealed domain.Verdict, rel string) (string, *Result) {
	return r.keepAnswer(domain.Render(sealed), rel)
}

// keepAnswer writes an answer odachi would not seal under a name its own bytes
// decide. Refused and unreadable answers share one namespace on purpose: both are
// evidence the human paid for, and one rule -the answer that lands ends them- is
// cheaper to keep honest than two.
func (r *runner) keepAnswer(answer []byte, rel string) (string, *Result) {
	if strings.TrimSpace(string(answer)) == "" {
		return "", nil
	}

	sum := sha256.Sum256(answer)
	kept := strings.TrimSuffix(rel, ".json") + ".refused-" + hex.EncodeToString(sum[:])[:8] + ".json"

	path := r.storePath(kept)
	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not check whether %s exists: %s", r.storeLabel(kept), oneLine(err.Error())))
		return "", &problem
	}
	if exists {
		return r.storeLabel(kept), nil
	}
	if err := r.files.Write(path, answer); err != nil {
		problem := blocked(fmt.Sprintf("could not write %s: %s", r.storeLabel(kept), oneLine(err.Error())))
		return "", &problem
	}
	return r.storeLabel(kept), nil
}

// carriedRows is how much the store lent to one verdict, and how many fresh
// claims it refused because a dismissal already judged them.
type carriedRows struct {
	findings   int
	passes     int
	suppressed int
}

// inherit adds the rows the store already holds potent about these exact
// bytes: findings that still describe what git measures, passes about unchanged
// bytes, and pathless tool rows for reconciliation. Only a current measurement
// may clear or replace tool evidence. The reviewer's own answer goes first.
//
// Potency is per blob: a receipt for other bytes is a file that changed since
// that verdict, and the answer is dead. A finding refuted with evidence
// travels dismissed (potentRows applies the sealed refutations), so its
// judgment outlives the verdict that first carried it (0500).
func (r *runner) inherit(verdict domain.Verdict, tree string, paths []string, diff string) (domain.Verdict, carriedRows, []string, *Result) {
	knowFindings, knowPasses, dismissedEvidence, records, notes, problem := r.potentRows(tree, paths)
	if problem != nil {
		return domain.Verdict{}, carriedRows{}, nil, problem
	}

	carried := carriedRows{}

	// A reused dismissal wins over a fresh claim, deterministically: the same
	// defect was judged with evidence, and a re-report does not undo a
	// judgment. The row still travels, dismissed, so the next candidate keeps
	// the reason. Identity is semantic (0500 correction 10): canonical
	// path plus the cited content anchor where a citation exists, path+
	// line where only a locator is cited, and the fingerprint/dismissed
	// key besides — lens, severity, blob and exact line are never part of
	// it, so a parrot that rewords, re-lenses, re-volumes, shifts or
	// re-anchors to changed bytes escapes none of them. The one
	// exception is new evidence: a fresh claim stands only when its own
	// citation validates against this candidate's diff AND cites content
	// absent from the predecessor evidence that dismissed the row — presence
	// in the cumulative diff is not novelty (0500 correction).
	dismissed := make(map[string]bool)
	dismissedKeys := make(map[string]bool)
	for _, finding := range knowFindings {
		if domain.IsDismissed(finding) {
			dismissed[domain.Fingerprint(finding)] = true
			if strings.TrimSpace(finding.Check) == "" {
				dismissedKeys[dismissedKey(finding)] = true
			}
		}
	}

	merged := verdict
	kept := make([]domain.Finding, 0, len(verdict.Findings))
	ids := domain.FindingIDs(verdict.Findings)
	// The correction lane reuses this run's weighed dismissals through
	// the stash (0500 correction 31): its carried rows are gated below
	// by the same gateDismissed the fresh and potent-carry loops use.
	r.dismissalRecords = records
	r.dismissedEvidenceByKey = dismissedEvidence
	r.dismissedFingerprints = dismissed
	r.dismissedKeysSet = dismissedKeys
	suppressedByDismissal := func(finding domain.Finding, id string) bool {
		_, suppressed := r.gateDismissed(finding, id, tree, diff, records, dismissedEvidence, dismissed, dismissedKeys)
		return suppressed
	}
	for i, finding := range verdict.Findings {
		if domain.IsDismissed(finding) || strings.TrimSpace(finding.Check) != "" {
			kept = append(kept, finding)
			continue
		}
		if suppressedByDismissal(finding, ids[i]) {
			carried.suppressed++
			continue
		}
		kept = append(kept, finding)
	}
	merged.Findings = kept

	seen := make(map[string]bool, len(merged.Findings)+len(knowFindings))
	for _, finding := range merged.Findings {
		seen[inheritanceKey(finding)] = true
	}
	knowIDs := domain.FindingIDs(knowFindings)
	for i, finding := range knowFindings {
		if !domain.IsDismissed(finding) && strings.TrimSpace(finding.Check) == "" && suppressedByDismissal(finding, knowIDs[i]) {
			carried.suppressed++
			continue
		}
		key := inheritanceKey(finding)
		if seen[key] {
			continue
		}
		seen[key] = true
		merged.Findings = append(merged.Findings, finding)
		carried.findings++
	}

	clean := make(map[string]bool, len(verdict.Passes)+len(knowPasses))
	for _, pass := range merged.Passes {
		clean[passKey(pass)] = true
	}
	for _, pass := range knowPasses {
		if clean[passKey(pass)] {
			continue
		}
		clean[passKey(pass)] = true
		merged.Passes = append(merged.Passes, pass)
		carried.passes++
	}
	return merged, carried, notes, nil
}

// gateDismissed is the one suppression decision fresh rows, potent-carry
// rows and correction-carried rows share (0500 corrections 30-31): a row
// matching a dismissed record is suppressed unless its own citation is
// novel tied evidence against that record's predecessor evidence. It
// returns the matched record (when the anchor/identity tiers matched
// one) so callers that convert instead of discard can travel the row
// dismissed under the record's reason.
func (r *runner) gateDismissed(finding domain.Finding, id, tree, diff string, records []dismissedRecord, dismissedEvidence map[string]domain.CitationEvidence, dismissedFP, dismissedKeys map[string]bool) (*dismissedRecord, bool) {
	current := domain.CitationEvidence{Tree: tree, Diff: diff}
	anchor := domain.CitationAnchor(finding, current)
	if anchor == "" {
		anchor = r.candidateAnchor(finding, tree)
	}
	record := matchDismissedRecord(records, finding, anchor)
	if record == nil && !dismissedFP[domain.Fingerprint(finding)] && !dismissedKeys[dismissedKey(finding)] {
		return nil, false
	}
	evidence := predecessorFor(dismissedEvidence, finding)
	if record != nil && !citationEvidenceEmpty(record.evidence) {
		evidence = record.evidence
	}
	recordAnchor := ""
	if record != nil {
		recordAnchor = record.anchor
	}
	return record, !novelCitation(finding, id, tree, diff, evidence, recordAnchor)
}

// dismissedRecord is one predecessor row already judged dismissed,
// recorded for suppression apart from carry-over (0500 correction 10):
// the blob gate decides whether the row travels into a successor, never
// whether its judgment is remembered. path is canonical, anchor is the
// normalized cited content (empty when the row cited nothing readable),
// and evidence is the diff its witnesses judged.
type dismissedRecord struct {
	tree     string
	path     string
	line     int
	blob     string
	anchor   string
	reason   string
	evidence domain.CitationEvidence
}

// matchDismissedRecord finds the dismissed record a fresh claim rejudges.
// Identity is semantic (0500 correction 10), and a rename does not escape
// it (correction 11): first by content anchor — the same cited content,
// at any path, blob or line (correction 12: rename+shift resurrects
// nothing, because the anchor follows the content) — then by blob+line
// under any path, then by path+line locator identity where no anchor
// compares. Anchor equality is exact, never fuzzy; the residual risk is
// a genuinely distinct finding whose cited content is byte-identical to
// a dismissed record's — by construction that content is predecessor
// evidence, so the novelty gate below already treats it as not new.
// Either match only ever suppresses without novel evidence; the yield
// test that follows decides, so a genuinely new citation still stands.
func matchDismissedRecord(records []dismissedRecord, finding domain.Finding, anchor string) *dismissedRecord {
	path := canonicalRowPath(finding.Path)
	blob := strings.TrimSpace(finding.Blob)
	// pick returns the first record satisfying match, preferring one whose
	// evidence is non-empty: several records can anchor-match the same
	// fresh row (the refuted predecessor and an evidence-less dismissed
	// successor of it), and the novelty decision must read the retained
	// evidence for the identity, never an empty record's (0500
	// correction 15).
	pick := func(match func(*dismissedRecord) bool) *dismissedRecord {
		var first *dismissedRecord
		for i := range records {
			if !match(&records[i]) {
				continue
			}
			if first == nil {
				first = &records[i]
			}
			if !citationEvidenceEmpty(records[i].evidence) {
				return &records[i]
			}
		}
		return first
	}
	if anchor != "" {
		// Containment, not equality (0500 correction 18): a parrot quoting
		// only a fragment of the predecessor line anchors to that fragment
		// — a substring of the record's anchor — and a successor line
		// carrying the record's whole anchor absorbs it. Exact substring
		// either way, never fuzzy; matching only nominates the record.
		if record := pick(func(record *dismissedRecord) bool {
			return record.anchor != "" && domain.AnchorsMatch(record.anchor, anchor)
		}); record != nil {
			return record
		}
	}
	if blob != "" {
		if record := pick(func(record *dismissedRecord) bool {
			return record.blob == blob && record.line == finding.Line
		}); record != nil {
			return record
		}
	}
	if record := pick(func(record *dismissedRecord) bool {
		return record.path == path && record.line == finding.Line
	}); record != nil {
		return record
	}
	// Proximity tier (0500 correction 16): a locator-only row at the same
	// canonical path within a small bounded line window of the record —
	// diff hunk context is the natural scale, three lines — is the same
	// defect shifted by inserted or removed lines above it. This is the
	// tier legacy sidecars (no stored anchor, no evidence to derive one)
	// match on; beyond the window the row stands, pinned by test.
	return pick(func(record *dismissedRecord) bool {
		return record.path == path && lineDistance(record.line, finding.Line) <= dismissedLineWindow
	})
}

// dismissedLineWindow bounds the proximity tier: a unified diff carries
// three context lines around a change, so a defect can drift a few lines
// inside one hunk neighborhood without being a different finding — and
// no further (0500 correction 16).
const dismissedLineWindow = 3

func lineDistance(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

// candidateAnchor derives a fresh row's content anchor from the
// candidate's own bytes when the current diff cannot: a cited line
// outside every hunk has no diff content to anchor on, but the frozen
// candidate the reviewer judged (or the live worktree behind it) still
// carries that line. The same CitationAnchor normalization applies, so
// both sides of the comparison anchor alike (0500 correction 16). A
// file or line that cannot be read leaves the anchor empty, as before.
func (r *runner) candidateAnchor(finding domain.Finding, tree string) string {
	if strings.TrimSpace(finding.Path) == "" {
		return ""
	}
	roots := make([]string, 0, 2)
	if r.frozen != "" {
		roots = append(roots, r.frozen)
	}
	roots = append(roots, r.opts.Dir)
	for _, root := range roots {
		data, err := r.files.Read(filepath.Join(root, filepath.FromSlash(finding.Path)))
		if err != nil {
			continue
		}
		if anchor := domain.CitationAnchor(finding, domain.CitationEvidence{Tree: tree, Source: string(data)}); anchor != "" {
			return anchor
		}
	}
	return ""
}

// novelCitation reports whether the finding's own claim cites evidence
// this candidate has that the predecessor evidence never showed: the
// domain's single citation rule against the current diff, plus absence
// from the predecessor's (0500 correction). A locator repeated from the
// predecessor row, or a fragment quoted from its hunk, validates against
// the cumulative diff yet proves nothing new, so it does not yield.
func novelCitation(finding domain.Finding, id, tree, diff string, predecessor domain.CitationEvidence, recordAnchor string) bool {
	return domain.NovelCitationFor(domain.CitationInput{
		FindingID:    id,
		Finding:      finding,
		Locator:      finding.Why,
		DeclaredTree: tree,
		Evidence:     domain.CitationEvidence{Tree: tree, Diff: diff},
	}, predecessor, recordAnchor)
}

// recordDismissedEvidence keeps the first non-empty evidence recorded for
// a dismissal identity (0500 correction 4): potent rows are processed in
// sorted store order, and a later neighbor whose dismissal carries no
// evidence — no prompt, no refutation of its own — must never erase the
// real predecessor evidence an earlier neighbor provided. Empty evidence
// is recorded only while nothing better is held.
func recordDismissedEvidence(recorded map[string]domain.CitationEvidence, key string, evidence domain.CitationEvidence) {
	if existing, ok := recorded[key]; ok && !citationEvidenceEmpty(existing) {
		return
	}
	recorded[key] = evidence
}

// citationEvidenceEmpty reports whether an evidence carries neither a diff
// nor source text to compare a citation against.
func citationEvidenceEmpty(evidence domain.CitationEvidence) bool {
	return strings.TrimSpace(evidence.Diff) == "" && strings.TrimSpace(evidence.Source) == ""
}

// predecessorFor resolves the evidence of the dismissed row a fresh claim
// rejudges, by dismissed key first and fingerprint second — the two
// identities inherit suppresses by. No recorded evidence reads as the
// zero evidence, which contradicts no citation.
func predecessorFor(dismissedEvidence map[string]domain.CitationEvidence, finding domain.Finding) domain.CitationEvidence {
	if evidence, ok := dismissedEvidence[dismissedKey(finding)]; ok {
		return evidence
	}
	return dismissedEvidence[domain.Fingerprint(finding)]
}

// dismissedRows reads the human's judgments stored beside one verdict. A missing
// file is no judgment at all; a file that cannot be read is a note, because the
// verdict it sits beside is still evidence and a broken sidecar must not hide it.
func (r *runner) dismissedRows(tree string) (domain.Dismissals, string) {
	rel, err := domain.DismissedPath(tree)
	if err != nil {
		return domain.Dismissals{}, ""
	}
	path := r.storePath(rel)
	exists, err := r.files.Exists(path)
	if err != nil {
		return domain.Dismissals{}, "could not ask whether the dismissals beside " + r.storeLabel(rel) + " exist: " + oneLine(err.Error())
	}
	if !exists {
		return domain.Dismissals{}, ""
	}
	data, err := r.files.Read(path)
	if err != nil {
		return domain.Dismissals{}, "the dismissals beside " + r.storeLabel(rel) + " could not be read: " + oneLine(err.Error())
	}
	parsed, err := domain.ParseDismissals(data)
	if err != nil {
		return domain.Dismissals{}, "the dismissals beside " + r.storeLabel(rel) + " cannot be read: " + oneLine(err.Error())
	}
	return parsed, ""
}

// potentRows is what the store holds potent right now, bounded by what this
// candidate can act on: the paths its diff changes. `notes` reports neighbor
// files that could not be read so neither — a broken neighbor never blocks a
// verdict, but nobody is told it said nothing.
//
// The bound is the whole reason a verdict's size follows the candidate and not
// the store. The gate only asks about the changed paths, so a clean row about a
// path the diff never touches is evidence for a review that already happened;
// carrying it would make every verdict the size of the store -769 rows where 15
// mattered, measured on 0132-. A finding is not that kind of row: a blocker about
// a path the feature introduced still travels even when this candidate did not
// touch it, and a blocker the feature's root range never named travels as a
// follow-up, not as a verdict.
func (r *runner) potentRows(verdictTree string, paths []string) (findings []domain.Finding, passes []domain.Pass, dismissedEvidence map[string]domain.CitationEvidence, records []dismissedRecord, notes []string, problem *Result) {
	touched := make(map[string]bool, len(paths))
	for _, path := range paths {
		touched[domain.RowPath(path)] = true
	}
	acts := func(path string) bool { return touched[domain.RowPath(path)] }

	roots, problem := r.rootPaths()
	if problem != nil {
		return nil, nil, nil, nil, nil, problem
	}
	// A carried row's causality is measured against the feature's root range, not
	// against this run's delta: a tree that never introduced the row's path cannot
	// be the reason not to ship. A pathless row keeps what it has.
	rooted := rootedIn(roots)

	names, err := r.files.List(r.storePath(domain.Dir))
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read the review store to weigh the potent rows: %s; I wrote nothing", oneLine(err.Error())))
		return nil, nil, nil, nil, nil, &problem
	}

	own, err := domain.Path(verdictTree)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; I wrote nothing")
		return nil, nil, nil, nil, nil, &problem
	}

	// dismissedEvidence carries each dismissed row's predecessor evidence —
	// the diff its witnesses judged — keyed by fingerprint and finding key,
	// so inherit can tell a citation that is new from one the predecessor
	// already showed (0500 correction).
	dismissedEvidence = make(map[string]domain.CitationEvidence)

	blobs := make(map[string]string)
	measure := func(path string) (string, error) {
		if blob, ok := blobs[path]; ok {
			return blob, nil
		}
		blob, err := r.git.BlobHash(r.opts.Dir, path)
		if err != nil {
			return "", err
		}
		blobs[path] = blob
		return blob, nil
	}

	for _, name := range names {
		tree, isVerdict := verdictName(name)
		if !isVerdict {
			continue
		}
		// The verdict's own tree is weighed for its dismissals (0500
		// correction 27): its rows are recorded for suppression below,
		// but never carried as potent — the stored verdict already holds
		// them, and a top-up merge owns their travel.
		ownTree := name == filepath.Base(own)

		origin, note := r.storedNeighbor(tree)
		if note != "" {
			notes = append(notes, note)
		}

		killed, predecessor, note := r.refutedFindings(tree, origin.Findings, names)
		if note != "" {
			// Ambiguous evidence lends no votes, but it cannot erase the
			// predecessor's findings: doubt keeps the blocker standing.
			notes = append(notes, note)
		}

		retired, note := r.dismissedRows(tree)
		if note != "" {
			notes = append(notes, note)
		}

		for i, finding := range origin.Findings {
			id := domain.FindingIDs(origin.Findings)[i]
			reason, wasKilled := killed[id]
			checkRow := strings.TrimSpace(finding.Check) != ""
			if checkRow {
				finding = sanitizeCheckFinding(finding)
			}
			if wasKilled && !checkRow {
				finding = domain.Dismiss(finding, reason)
			}
			// The human's judgment outranks a re-report and the reviewer's own
			// dismissal for path findings. Check authority is applied later using
			// only the current tree's sidecar, never this predecessor's.
			retiredAnchor := ""
			if row, wasRetired := retired.Retires(finding); wasRetired && !checkRow {
				finding = domain.Dismiss(finding, row.Reason)
				retiredAnchor = strings.TrimSpace(row.Anchor)
			}
			if domain.IsDismissed(finding) {
				if strings.TrimSpace(finding.Reason) == "" {
					continue
				}
				if strings.TrimSpace(finding.Fingerprint) == "" {
					finding.Fingerprint = domain.Fingerprint(finding)
				}
				if !checkRow {
					recordDismissedEvidence(dismissedEvidence, domain.Fingerprint(finding), predecessor)
					recordDismissedEvidence(dismissedEvidence, dismissedKey(finding), predecessor)
					// Recorded for suppression apart from carry-over: the
					// blob gate below decides whether the row travels,
					// never whether its judgment is remembered (0500
					// correction 10). A human dismissal's stored anchor
					// wins over re-deriving one from evidence that may
					// no longer resolve (correction 13).
					anchor := domain.CitationAnchor(finding, predecessor)
					if retiredAnchor != "" {
						anchor = retiredAnchor
					}
					records = append(records, dismissedRecord{
						tree:     tree,
						path:     canonicalRowPath(finding.Path),
						line:     finding.Line,
						blob:     strings.TrimSpace(finding.Blob),
						anchor:   anchor,
						reason:   finding.Reason,
						evidence: predecessor,
					})
				}
			}
			if ownTree {
				continue
			}
			// A tool judged the candidate, not a path: no blob can stale-check its
			// row, so it always reaches reconciliation with predecessor evidence.
			if checkRow {
				findings = append(findings, finding)
				continue
			}
			if !domain.IsLens(finding.Lens) || strings.TrimSpace(finding.Blob) == "" {
				continue
			}
			// A finding travels when this candidate judged its path, when it
			// still blocks, or when a refutation dismissed it: the evidence has
			// to outlive the verdict that first carried the row.
			if !acts(finding.Path) && !finding.Blocks() && !wasKilled {
				continue
			}
			blob, err := measure(finding.Path)
			if err != nil {
				problem := blocked(fmt.Sprintf("could not hash %s to weigh the store's potent rows: %s; I wrote nothing", finding.Path, oneLine(err.Error())))
				return nil, nil, nil, nil, nil, &problem
			}
			if blob != "" && blob == strings.TrimSpace(finding.Blob) {
				if finding.Blocks() && !rooted(finding) {
					finding.Causal = false
				}
				findings = append(findings, finding)
			}
		}

		if ownTree {
			continue
		}
		for _, pass := range origin.Passes {
			if !domain.IsLens(pass.Lens) || strings.TrimSpace(pass.Blob) == "" {
				continue
			}
			if !acts(pass.Path) {
				continue
			}
			blob, err := measure(pass.Path)
			if err != nil {
				problem := blocked(fmt.Sprintf("could not hash %s to weigh the store's potent rows: %s; I wrote nothing", pass.Path, oneLine(err.Error())))
				return nil, nil, nil, nil, nil, &problem
			}
			if blob != "" && blob == strings.TrimSpace(pass.Blob) {
				passes = append(passes, pass)
			}
		}
	}
	return findings, passes, dismissedEvidence, records, notes, nil
}

// verdictName is the tree a store file names, when the name has the verdict's
// shape: one hash and the .json suffix. Refutations end differently and are
// read through their own path; anything else is not ours.
// verdictName reports whether a store file name is a verdict and answers the tree
// it is named after. A refutation, a scope record, a dismissal or a refused answer
// lives beside the verdicts and is not one.
func verdictName(name string) (string, bool) {
	if !strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".refuted.json") {
		return "", false
	}
	tree := strings.TrimSuffix(name, ".json")
	if !hexName(tree) {
		return "", false
	}
	return tree, true
}

// hexName reports whether every letter of the name is a hex digit, which is
// what makes a store name a tree and keeps a path from hiding inside one.
func hexName(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'f':
		case r >= 'A' && r <= 'F':
		default:
			return false
		}
	}
	return true
}

// storedNeighbor reads one store verdict. A file this tool cannot read is
// reported, not skipped in silence: silence would be a lie about what the
// store said.
func (r *runner) storedNeighbor(tree string) (domain.Verdict, string) {
	data, err := r.files.Read(r.storePath(domain.Dir + "/" + tree + ".json"))
	if err != nil {
		return domain.Verdict{}, fmt.Sprintf("the stored verdict %s could not be read; its potent rows are not carried", tree+".json")
	}
	parsed, err := domain.Parse(data)
	if err != nil {
		return domain.Verdict{}, fmt.Sprintf("the stored verdict %s cannot be parsed; its potent rows are not carried", tree+".json")
	}
	parsed, _, authorityNote := r.effectiveStoredVerdict(tree, parsed)
	if authorityNote != "" {
		return parsed, authorityNote + "; its check rows remain blocking"
	}
	return parsed, ""
}

// dismissedCopies applies one tree's dismissals to copies of its findings:
// rows killed by sealed refutations at quorum, or retired by the human on
// that tree, travel dismissed with the evidence as their reason (0500
// correction 27). Check rows are untouched here — only the current tree's
// sidecar retires them, applied by the check lanes. A dismissed row with
// no reason is dropped, exactly as potentRows drops it. This is the one
// dismissal application the correction, docs-only carry and top-up merge
// lanes share; potentRows keeps its inline form only because it also
// records evidence and anchors per row.
func (r *runner) dismissedCopies(tree string, findings []domain.Finding, names []string) ([]domain.Finding, []string) {
	killed, _, note := r.refutedFindings(tree, findings, names)
	var notes []string
	if note != "" {
		notes = append(notes, note)
	}
	retired, note := r.dismissedRows(tree)
	if note != "" {
		notes = append(notes, note)
	}
	ids := domain.FindingIDs(findings)
	out := make([]domain.Finding, 0, len(findings))
	for i, finding := range findings {
		if strings.TrimSpace(finding.Check) == "" {
			if reason, wasKilled := killed[ids[i]]; wasKilled {
				finding = domain.Dismiss(finding, reason)
			}
			if row, wasRetired := retired.Retires(finding); wasRetired {
				finding = domain.Dismiss(finding, row.Reason)
			}
			if domain.IsDismissed(finding) {
				if strings.TrimSpace(finding.Reason) == "" {
					continue
				}
				if strings.TrimSpace(finding.Fingerprint) == "" {
					finding.Fingerprint = domain.Fingerprint(finding)
				}
			}
		}
		out = append(out, finding)
	}
	return out, notes
}

// refutedFindings is the ids the witnesses killed with evidence, and the reason
// they cited. A finding with no answer has nothing killed, which is the normal
// case, not an error. A finding whose class needs two witnesses and got one is not
// killed: the default is always that the finding stands.
func (r *runner) refutedFindings(tree string, findings []domain.Finding, names []string) (map[string]string, domain.CitationEvidence, string) {
	answers, evidence, note := r.answersOf(tree, findings, names)
	if note != "" || len(answers) == 0 {
		return nil, evidence, note
	}

	killed := make(map[string]string, len(findings))
	ids := domain.FindingIDs(findings)
	for i, finding := range findings {
		id := ids[i]
		if !answers.Lifts(id, finding, evidence) {
			continue
		}
		for _, answer := range answers {
			for _, judgment := range answer.Refutations {
				if judgment.ID == id && answer.Refutes(id, finding, evidence) {
					killed[id] = strings.TrimSpace(judgment.Why)
				}
			}
		}
	}
	return killed, evidence, ""
}

// predecessorEvidence reads the diff from every prompt filed for one tree. A
// successor diff cannot validate a predecessor's quotation, and missing evidence
// lends no quoted votes.
func (r *runner) predecessorEvidence(tree string, names []string) (domain.CitationEvidence, string) {
	const header = "## The diff (the whole candidate, against the base)\n"
	const treePrefix = "# odachi review · tree "
	evidence := domain.CitationEvidence{Tree: tree}
	// A sealed refutation outranks the stored prompt: the prompt shows long
	// lines clipped (0493), so a quotation of a cut line's tail can only be
	// checked against the diff the refutation itself carries -the raw diff
	// for one sealed before clipping, the shown text for one sealed since.
	// The prompt remains the fallback for a refutation sealed before it
	// carried evidence of its own.
	if stored := r.storedRefutationEvidence(tree); stored != "" {
		evidence.Diff = stored
		return evidence, ""
	}
	var diffs []string
	for _, name := range names {
		if !domain.IsPrompt(name) || domain.TreeOf(name) != tree {
			continue
		}
		data, err := r.files.Read(r.storePath(domain.Dir + "/" + name))
		if err != nil {
			return evidence, fmt.Sprintf("the predecessor prompt %s could not be read: %s", name, oneLine(err.Error()))
		}
		line, _, _ := strings.Cut(string(data), "\n")
		rest, ok := strings.CutPrefix(line, treePrefix)
		if !ok {
			return evidence, fmt.Sprintf("the predecessor prompt %s declares no tree", name)
		}
		declared, _, _ := strings.Cut(rest, " ·")
		if declared != tree {
			return evidence, fmt.Sprintf("the predecessor prompt %s declares tree %s, not %s", name, declared, tree)
		}
		_, body, ok := strings.Cut(string(data), header)
		if !ok {
			return evidence, fmt.Sprintf("the predecessor prompt %s cannot be read", name)
		}
		diff, _, ok := strings.Cut(body, "\n## The six rules")
		if !ok || strings.TrimSpace(diff) == "" {
			return evidence, fmt.Sprintf("the predecessor prompt %s has no readable diff evidence", name)
		}
		diffs = append(diffs, diff)
	}
	if len(diffs) == 0 {
		return evidence, fmt.Sprintf("no predecessor prompt for tree %s can be read", tree)
	}
	evidence.Diff = strings.Join(diffs, "\n")
	return evidence, ""
}

// storedRefutationEvidence answers the diff one tree's refutation carried. It
// outranks the stored prompt (see predecessorEvidence), and it never invents
// evidence: a refutation without one answers "".
func (r *runner) storedRefutationEvidence(tree string) string {
	for _, round := range domain.Rounds() {
		rel, err := domain.RefutationPath(tree, round)
		if err != nil {
			return ""
		}
		data, err := r.files.Read(r.storePath(rel))
		if err != nil {
			continue
		}
		parsed, err := domain.ParseRefutation(data)
		if err != nil || strings.TrimSpace(parsed.Tree) != tree {
			continue
		}
		if diff := strings.TrimSpace(parsed.Evidence); diff != "" {
			return parsed.Evidence
		}
	}
	return ""
}

// answersOf reads every witness of one tree and names the file it could not read,
// the way storedRefutations does not: a correction that inherits rows must not
// treat a broken artifact as an empty one, and a read failure names the file the
// human has to look at.
func (r *runner) answersOf(tree string, findings []domain.Finding, names []string) (domain.Answers, domain.CitationEvidence, string) {
	evidence, evidenceNote := r.predecessorEvidence(tree, names)
	var answers domain.Answers
	for _, round := range domain.Rounds() {
		rel, err := domain.RefutationPath(tree, round)
		if err != nil {
			return nil, evidence, fmt.Sprintf("the refutation path of %s cannot be built: %s", tree, oneLine(err.Error()))
		}
		exists, err := r.files.Exists(r.storePath(rel))
		if err != nil {
			return nil, evidence, fmt.Sprintf("could not ask whether %s exists: %s; no refutation votes are counted for tree %s", rel, oneLine(err.Error()), tree)
		}
		if !exists {
			continue
		}
		data, err := r.files.Read(r.storePath(rel))
		if err != nil {
			return nil, evidence, fmt.Sprintf("the refutation %s cannot be read: %s; no refutation votes are counted for tree %s", rel, oneLine(err.Error()), tree)
		}
		parsed, err := domain.ParseRefutation(data)
		if err != nil {
			return nil, evidence, fmt.Sprintf("the refutation %s cannot be read: %s; no refutation votes are counted for tree %s", rel, oneLine(err.Error()), tree)
		}
		if strings.TrimSpace(parsed.Tree) != tree {
			return nil, evidence, fmt.Sprintf("the refutation %s names tree %s, not %s; no refutation votes are counted", rel, parsed.Tree, tree)
		}
		if evidenceNote != "" {
			return nil, evidence, fmt.Sprintf("the refutation %s cannot be read: %s; no refutation votes are counted for tree %s", rel, evidenceNote, tree)
		}
		for _, result := range parsed.CitationResults(findings, evidence) {
			if result.Status != domain.CitationValid {
				return nil, evidence, fmt.Sprintf("the refutation %s cannot be read: %s; no refutation votes are counted for tree %s", rel, oneLine(result.Reason), tree)
			}
		}
		answers = append(answers, parsed)
	}
	return answers, evidence, ""
}

// findingKey is the identity a finding is filed under: the same file, bytes,
// lens, place and severity is one defect, however many verdicts saw it. A row a
// tool filed adds the tool's name and nothing else changes, so every row already
// stored keeps the identity it was filed under.
//
// The key is canonical, not raw: the path goes through RowPath (trimmed,
// forward slashes, lower case) and a path.Clean, and lens, severity and
// tool name are case-folded — the same canonicalization Fingerprint uses,
// plus spelling cleaning, so a successor answer that writes "Reliability"
// or "./a.go" names the same defect the store already judged (0500 corr. 2).
func findingKey(finding domain.Finding) string {
	key := canonicalRowPath(finding.Path) + "|" + finding.Blob + "|" +
		strings.ToLower(strings.TrimSpace(finding.Lens)) + "|" +
		strconv.Itoa(finding.Line) + "|" + strings.ToLower(string(finding.Severity))
	if check := strings.TrimSpace(finding.Check); check != "" {
		key += "|" + strings.ToLower(check)
	}
	return key
}

// dismissedKey is the suppression identity: canonical path, bytes, lens
// and line — and deliberately no severity (0500 correction 3). A defect
// already judged dismissed is the same defect re-raised louder; severity
// is the reviewer's volume, not a new fact, so an escalated parrot must
// not escape suppression by changing it. Draw merging keeps findingKey,
// severity included, exactly as it always has.
func dismissedKey(finding domain.Finding) string {
	return canonicalRowPath(finding.Path) + "|" + finding.Blob + "|" +
		strings.ToLower(strings.TrimSpace(finding.Lens)) + "|" +
		strconv.Itoa(finding.Line)
}

// canonicalRowPath is the one spelling a finding key matches paths by:
// RowPath's lowercase slash form, cleaned, so "./a.go", "a//go.go" and
// "a\go.go" are the same row. An empty path stays empty.
func canonicalRowPath(p string) string {
	p = domain.RowPath(p)
	if p == "" {
		return ""
	}
	if cleaned := stdpath.Clean(p); cleaned != "." {
		return cleaned
	}
	return p
}

// inheritanceKey keeps distinct tool evidence distinct until reconciliation.
func inheritanceKey(finding domain.Finding) string {
	if strings.TrimSpace(finding.Check) == "" {
		return findingKey(finding)
	}
	return findingKey(finding) + "|" + strconv.Quote(finding.Why) + "|" + strconv.FormatBool(finding.Causal) +
		"|" + finding.Evidence + "|" + finding.Status + "|" + strconv.Quote(finding.Reason)
}

// passKey is the identity of one clean row: the same file, bytes and lens.
func passKey(pass domain.Pass) string {
	return pass.Path + "|" + pass.Blob + "|" + pass.Lens
}

// selectLenses is the selection for one candidate: what the evidence asks for,
// the path class raised by the diff's content and by the risks the commits
// declared, plus what the flags asked for. Extra lenses add, never remove.
// requiredLenses is the evidence basis for this candidate. A plain review reads
// the path/diff assessment and declared risks; a --since correction reads the
// moved paths' assessment plus the lenses of the predecessor's open findings,
// so untouched lenses are preserved instead of paid again.
func (r *runner) basisLenses(cand candidate) ([]string, *Result) {
	if strings.TrimSpace(r.opts.Since) == "" {
		return r.evidenceLenses(cand.base, cand.paths, cand.diff), nil
	}
	predecessor, problem := r.sinceVerdict()
	if problem != nil {
		return nil, problem
	}
	required := r.evidenceLenses(cand.base, cand.paths, cand.diff)
	for _, finding := range predecessor.Findings {
		if domain.IsDismissed(finding) {
			continue
		}
		lens := strings.ToLower(strings.TrimSpace(finding.Lens))
		if lens == "" {
			continue
		}
		required = domain.Add(required, []string{lens})
	}
	return required, nil
}

func (r *runner) selectLenses(cand candidate) ([]string, *Result) {
	extra, problem := r.lensFlag()
	if problem != nil {
		return nil, problem
	}
	required, problem := r.basisLenses(cand)
	if problem != nil {
		return nil, problem
	}
	return domain.Add(required, extra), nil
}

// evidenceLenses is the one rule both verbs select from: the lenses the candidate's
// paths and diff ask for, plus the lens each risk the commits declared names. It is
// the flat twin of `NeedWith`, which check applies per path, and the shared
// `NamedRisks` read is what makes the two agree about the same commits. The declared
// lens is added only where the path evidence already asks for one: a document asks
// for no lens, and a risk declared beside it does not turn prose into a code review
// (0301). A base that names no range -empty, or the empty tree- declares nothing:
// reading the whole history there would attribute some other feature's risk to this
// candidate.
func (r *runner) evidenceLenses(base string, paths []string, diff string) []string {
	required := domain.Lenses(domain.Assess(paths, diff))
	if len(required) == 0 {
		return required
	}
	return domain.Add(required, domain.LensesForRisk(r.declaredRisks(base)))
}

// declaredRisks is what the commits of the candidate's range declared about what
// the change can hurt. It reads the same helper check reads, so the lens a review
// asks for is the lens the gate demands.
func (r *runner) declaredRisks(base string) []string {
	base = strings.TrimSpace(base)
	if base == "" || base == EmptyTree {
		return nil
	}
	messages, err := r.git.Messages(r.opts.Dir, base)
	if err != nil {
		// A range git cannot read declares nothing here: the run keeps the
		// selection the paths alone ask for, and the gate's own refusal names the
		// unreadable range.
		return nil
	}
	return change.NamedRisks(messages)
}

// lensFlag is the --lens vocabulary, parsed once. A flag that names no lens is
// refused before anything is read or written.
func (r *runner) lensFlag() ([]string, *Result) {
	extra, err := domain.ParseLenses(r.opts.Lens)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; run odachi review -h to see the flags")
		return nil, &problem
	}
	return extra, nil
}

// showRequiredLenses is requiredLenses for --show. A stored correction keeps the
// lens its delta asks for plus the predecessor's open-finding lenses, the same
// rule the prompt and the store use; without --since, the stored verdict's
// Corrects link is what makes the correction context known.
func (r *runner) showRequiredLenses(work *worktree, stored *domain.Verdict) []string {
	if strings.TrimSpace(r.opts.Since) == "" && stored != nil && strings.TrimSpace(stored.Corrects) != "" {
		predecessor, problem := r.storedVerdict(stored.Corrects)
		if problem == nil && predecessor != nil {
			tree, paths, diff, err := r.git.Correction(r.opts.Dir, stored.Corrects)
			if err == nil && tree == work.tree {
				required := r.evidenceLenses(r.correctionBase(*predecessor), paths, diff)
				for _, finding := range predecessor.Findings {
					if domain.IsDismissed(finding) {
						continue
					}
					if lens := strings.ToLower(strings.TrimSpace(finding.Lens)); lens != "" {
						required = domain.Add(required, []string{lens})
					}
				}
				if extra, problem := r.lensFlag(); problem == nil {
					required = domain.Add(required, extra)
				}
				return required
			}
		}
	}
	return r.requiredLenses(work)
}

// requiredLenses is the selection for a worktree read without a candidate:
// `--show` must still answer when git cannot compare, so it uses whatever the
// one read produced and the path class answers alone when the diff is missing.
func (r *runner) requiredLenses(work *worktree) []string {
	extra, problem := r.lensFlag()
	if problem != nil {
		extra = nil
	}
	cand := candidate{base: work.base, tree: work.tree, paths: work.paths, diff: work.diff}
	required, problem := r.basisLenses(cand)
	if problem != nil {
		required = r.evidenceLenses(work.base, work.paths, work.diff)
	}
	return domain.Add(required, extra)
}

// widenedRefusal refuses a run that would raise this tree's scope without saying
// why. The record exists to answer "who asked, for what and in whose words", and a
// width nobody explains is a width a replay cannot justify; so the run stops before
// it spends anything. The words already on file count: a tree whose record exists has
// explained itself, and a later run that asks for the same width has nothing to add.
func (r *runner) widenedRefusal(tree string, required, selected []string) *Result {
	added := domain.Raised(required, selected)
	if len(added) == 0 || strings.TrimSpace(r.opts.Because) != "" {
		return nil
	}

	if rel, err := domain.ScopePath(tree); err == nil {
		if exists, err := r.files.Exists(r.storePath(rel)); err == nil && exists {
			return nil
		}
	}

	asked := "the evidence asks for no lens"
	if len(required) > 0 {
		asked = "the evidence asks for " + strings.Join(required, ", ")
	}
	who := "the answer"
	if strings.TrimSpace(r.opts.Lens) != "" {
		who = "--lens " + oneLine(strings.TrimSpace(r.opts.Lens))
	}
	problem := blocked(who + " adds " + strings.Join(added, ", ") +
		" to a tree where " + asked + "; say why with --because \"<why>\", because the scope record is the only place" +
		" a later reader learns who asked and in whose words")
	return &problem
}

// fileScope writes the record of a raised scope beside this tree's verdict, and
// writes it once: the first run that asked is the evidence, and a later run that
// asks the same thing has nothing to add. required is what the evidence asked for
// and selected is what the run was told to judge; when they are the same, nothing
// was raised and no file is written, because a record of a decision nobody made is
// noise. The words and the person are the caller's, kept only when they gave them:
// the tool never puts a reason in somebody else's mouth.
func (r *runner) fileScope(tree string, required, selected []string) *Result {
	added := domain.Raised(required, selected)
	if len(added) == 0 {
		return nil
	}

	rel, err := domain.ScopePath(tree)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; I wrote nothing")
		return &problem
	}
	path := r.storePath(rel)
	if exists, err := r.files.Exists(path); err == nil && exists {
		return nil
	}

	at := r.opts.Now
	if at.IsZero() {
		at = time.Now()
	}
	scope := domain.Scope{
		Required: inOrderLenses(required),
		Added:    added,
		Asked:    strings.TrimSpace(r.opts.Lens),
		Because:  strings.TrimSpace(r.opts.Because),
		By:       strings.TrimSpace(r.opts.By),
		At:       at.UTC().Format(time.RFC3339),
	}
	if err := r.files.Write(path, domain.RenderScope(scope)); err != nil {
		problem := blocked("could not write the scope record in " + r.storeLabel(rel) + ": " + oneLine(err.Error()))
		return &problem
	}
	return nil
}

// scopeLine is what --show says about a scope somebody raised. It is evidence, so
// a missing record says nothing and an unreadable one is named instead of ignored:
// a reader who sees more lenses than the evidence asked for deserves to know why.
func (r *runner) scopeLine(tree string) (string, bool) {
	rel, err := domain.ScopePath(tree)
	if err != nil {
		return "", false
	}
	data, err := r.files.Read(r.storePath(rel))
	if err != nil {
		return "", false
	}
	scope, err := domain.ParseScope(data)
	if err != nil {
		return "the scope record " + r.storeLabel(rel) + " cannot be read: " + oneLine(err.Error()), true
	}

	line := "scope raised: " + strings.Join(scope.Added, ", ") + " was added with --lens"
	if asked := strings.TrimSpace(scope.Asked); asked != "" {
		line += " " + asked
	}
	if len(scope.Required) == 0 {
		line += " (the evidence asked for no lens)"
	} else {
		line += " (the evidence asked for " + strings.Join(scope.Required, ", ") + ")"
	}
	if because := strings.TrimSpace(scope.Because); because != "" {
		line += ": " + because
	}
	return line, true
}

// inOrderLenses keeps the fixed lens order in the record, so two runs that asked
// for the same scope write the same bytes.
func inOrderLenses(lenses []string) []string {
	return domain.Add(lenses, nil)
}

// lensBodies loads the prompts of the selected lenses through the port.
func (r *runner) lensBodies(names []string) ([]domain.Lens, *Result) {
	bodies := make([]domain.Lens, 0, len(names))
	for _, name := range names {
		if r.lenses == nil {
			problem := blocked("this binary has no lenses: install it again from a release and run odachi review")
			return nil, &problem
		}

		body, err := r.lenses.Lens(name)
		if err != nil {
			problem := blocked("could not load the lens " + name + ": " + oneLine(err.Error()) + "; run odachi review without --lens to use the ones the evidence asks for")
			return nil, &problem
		}
		bodies = append(bodies, domain.Lens{Name: name, Body: body})
	}
	return bodies, nil
}

// storedVerdictFor reads the verdict stored for one tree. A refutation needs the
// findings it judges, so it cannot exist without a verdict.
func (r *runner) storedVerdictFor(tree string) (domain.Verdict, *Result) {
	rel, err := domain.Path(tree)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; check the git tree and run odachi review again")
		return domain.Verdict{}, &problem
	}

	data, err := r.files.Read(r.storePath(rel))
	if err != nil {
		problem := noVerdictToRefute(tree)
		return domain.Verdict{}, &problem
	}

	parsed, err := domain.Parse(data)
	if err != nil {
		problem := blocked(fmt.Sprintf("the review of this tree cannot be read (%s): %s; write it again with odachi review%s --attach <file>",
			rel, oneLine(err.Error()), r.contextNext()))
		return domain.Verdict{}, &problem
	}
	parsed, _, note := r.effectiveStoredVerdict(tree, parsed)
	if note != "" {
		problem := blocked(note + "; no check dismissal was applied; fix or remove the sidecar and run odachi review --show")
		return domain.Verdict{}, &problem
	}
	return parsed, nil
}

// ownStoredFindings is the rows this tree's verdict already holds, or none when
// it holds no verdict. It never refuses: it only feeds the lens rule's
// exemption, and the store's own reads refuse a broken file later with the
// command that repairs it.
func (r *runner) ownStoredFindings(tree string) []domain.Finding {
	rel, err := domain.Path(tree)
	if err != nil {
		return nil
	}
	data, err := r.files.Read(r.storePath(rel))
	if err != nil {
		return nil
	}
	parsed, err := domain.Parse(data)
	if err != nil {
		return nil
	}
	parsed, _, _ = r.effectiveStoredVerdict(tree, parsed)
	return parsed.Findings
}

// noVerdictToRefute says a refutation needs a verdict to judge, and names the
// command that produces one. Without it, the refuter would be arguing with
// findings nobody filed.
func noVerdictToRefute(tree string) Result {
	message := "there is no review for this tree: a refutation judges the findings of a verdict; run odachi review"
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines:   []string{"there is no review for this tree (" + tree + ")", "next: odachi review"},
	}
}

// namedVerdict reads a verdict file the human named and refuses one from another
// tree: the evidence a refuter cites is the diff in front of it.
func (r *runner) namedVerdict(path, tree string) (domain.Verdict, *Result) {
	data, err := r.files.Read(explicitPath(r.opts.Dir, path))
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read the verdict %s: %s; check the path", path, oneLine(err.Error())))
		return domain.Verdict{}, &problem
	}

	parsed, err := domain.Parse(data)
	if err != nil {
		problem := r.refused(path, err.Error())
		return domain.Verdict{}, &problem
	}
	if err := parsed.Validate(); err != nil {
		problem := r.refused(path, err.Error())
		return domain.Verdict{}, &problem
	}

	if parsed.Tree != "" && parsed.Tree != tree {
		problem := blocked(fmt.Sprintf("the verdict %s is from tree %s and this tree is %s: a verdict is refuted with the diff that saw it born",
			path, parsed.Tree, tree))
		return domain.Verdict{}, &problem
	}
	parsed, _, note := r.effectiveStoredVerdict(tree, parsed)
	if note != "" {
		problem := blocked(note + "; no check dismissal was applied; fix or remove the sidecar and run odachi review --show")
		return domain.Verdict{}, &problem
	}
	return parsed, nil
}

// storedRefutations reads every refuter's answer filed beside this tree's verdict
// and names the files it found. An absent answer is not an error: it is the normal
// state of a reviewed tree. A file that cannot be parsed keeps its name and lends
// no answer, so a broken artifact never turns into a lifted block here.
func (r *runner) storedRefutations(tree string, findings []domain.Finding, evidence domain.CitationEvidence) (domain.Answers, []string) {
	var answers domain.Answers
	var files []string
	for _, round := range domain.Rounds() {
		rel, err := domain.RefutationPath(tree, round)
		if err != nil {
			break
		}
		data, err := r.files.Read(r.storePath(rel))
		if err != nil {
			continue
		}
		files = append(files, rel)
		parsed, err := domain.ParseRefutation(data)
		if err != nil {
			continue
		}
		if strings.TrimSpace(parsed.Tree) != tree {
			continue
		}
		valid := true
		for _, result := range parsed.CitationResults(findings, evidence) {
			if result.Status != domain.CitationValid {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		answers = append(answers, parsed)
	}
	return answers, files
}

// nextRefutationRound is the first round this tree has not used: zero when the
// ceiling is reached, and a refusal when the question could not be answered. An
// unreadable store is not a full one, and reporting it as the ceiling would bury a
// broken folder behind a sentence about witnesses.
func (r *runner) nextRefutationRound(tree string) (int, string) {
	for _, round := range domain.Rounds() {
		rel, err := domain.RefutationPath(tree, round)
		if err != nil {
			return 0, oneLine(err.Error())
		}
		exists, err := r.files.Exists(r.storePath(rel))
		if err != nil {
			return 0, "could not ask whether " + rel + " exists: " + oneLine(err.Error()) + "; check the permissions and run the command again"
		}
		if !exists {
			return round, ""
		}
	}
	return 0, ""
}

// base is the ref the candidate is compared against. An empty --base means the
// empty tree, exactly as in `check`: compare against nothing.
func (r *runner) base() string {
	if trimmed := strings.TrimSpace(r.opts.Base); trimmed != "" {
		return trimmed
	}
	return EmptyTree
}

// baseExplicit reports whether this invocation named its base. The CLI
// marker decides the HEAD spelling -typed HEAD is the human's word, the
// flag's default HEAD is not-; a direct caller naming any other spelling,
// empty included, has named it (0488).
func (r *runner) baseExplicit() bool {
	return r.opts.BaseExplicit || strings.TrimSpace(r.opts.Base) != DefaultBase
}

// invocationBase is the one resolution of the base every lane judges from
// (0488): an explicit --base wins byte-for-byte, in every spelling. A
// default invocation first keeps the base this tree's stored verdict
// judged -a fill completes that verdict and a top-up finishes it, and
// neither may re-derive a different question- and otherwise judges from
// the newest feature document's recorded base, so declarations and
// coverage match the diff check covers at the close. No document and no
// recorded base leaves HEAD exactly as it was. A task folder that cannot
// be read is a different fact -the base is unknown, not absent-, so the
// resolution carries that failure as its problem and lanes refuse on it
// instead of silently judging from HEAD (0488 correction F3).
func (r *runner) invocationBase() (string, *Result) {
	if r.invBaseSet {
		return r.invBase, r.invBaseProblem
	}
	resolved := r.base()
	var problem *Result
	if !r.baseExplicit() && strings.TrimSpace(r.opts.Since) == "" {
		if stored := r.storedBaseForTree(); stored != "" {
			resolved = stored
		} else if docBase, docProblem := r.defaultFeatureBase(); docProblem != nil {
			problem = docProblem
		} else if docBase != "" {
			resolved = docBase
		}
	}
	r.invBase, r.invBaseSet, r.invBaseProblem = resolved, true, problem
	return resolved, problem
}

// storedBaseForTree is the base the verdict stored for this tree sealed,
// or "" when this tree holds none the run can read. An unreadable verdict
// answers nothing here: the lanes that report it still refuse in their
// own reads, and guessing a base would judge a different candidate.
func (r *runner) storedBaseForTree() string {
	tree, err := r.git.TreeHash(r.opts.Dir)
	if err != nil {
		return ""
	}
	stored, problem := r.storedVerdict(tree)
	if problem != nil || stored == nil {
		return ""
	}
	return strings.TrimSpace(stored.Base)
}

// defaultFeatureBase is the recorded Base of the newest feature document:
// the same document gateDocument picks for a default run, open or closed -
// the closing verdict judges the feature diff either way. An empty-tree
// placeholder is a recorded base like any other: judging from it is the
// commit-less project's semantics (0487). No document or a baseless one
// answers "" and the default stays HEAD; a folder that cannot be read
// answers the refusal gateDocument would give for the same failure, so no
// lane reads the failure as an absent base (0488 correction F3).
func (r *runner) defaultFeatureBase() (string, *Result) {
	docs, err := tasks.All(r.files, r.opts.Dir)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; check the permissions and run odachi review again")
		return "", &problem
	}
	if len(docs) == 0 {
		return "", nil
	}
	return strings.TrimSpace(docs[len(docs)-1].Doc.Base), nil
}

// resolveChange reads the trailer range before any candidate snapshot. Review
// asks the same open-document question as check; an open document keeps the raw
// base, while a document-less trailer moves the candidate to its merge-base.
func (r *runner) resolveChange(base, changeBase string) (*changecontext.Context, *Result) {
	if r.change != nil {
		return r.change, nil
	}

	base = strings.TrimSpace(base)
	changeBase = strings.TrimSpace(changeBase)
	// Direct app callers historically supplied the range through --base alone.
	// The CLI now supplies ChangeBase explicitly; this fallback preserves that
	// contract without giving bare HEAD a second remote-base path. It promotes
	// only a base the human typed: a derived base -the stored verdict's, the
	// newest document's- is nobody's word for a trailer range, and promoting
	// it would reopen trailer handling check never runs, so review and check
	// could disagree about the candidate (0488 correction F4).
	if changeBase == "" && r.baseExplicit() && base != "" && base != DefaultBase && base != EmptyTree {
		changeBase = base
	}
	context := changecontext.Context{Base: base, ChangeBase: changeBase}
	if changeBase != "" && base != "" && base != EmptyTree {
		open, problem := r.openDocumentAt(base)
		if problem != nil {
			return nil, problem
		}
		if !open {
			resolved, err := changecontext.Resolve(r.git, r.opts.Dir, base, changeBase)
			if err != nil {
				problem := blocked(oneLine(err.Error()))
				return nil, &problem
			}
			context = resolved
		}
	}

	r.change = &context
	return &context, nil
}

// sinceTree resolves the spelling --since takes into the tree the store names: the
// full hash, or the prefix of one verdict this clone holds. The listing is the one
// `--all` prints, so a correction costs a copy-paste from what the command showed
// instead of forty characters read out of a directory (0272).
func (r *runner) sinceTree(spelling string) (string, *Result) {
	tree := strings.TrimSpace(spelling)
	if tree == "" {
		return "", nil
	}

	names, err := r.files.List(r.storePath(domain.Dir))
	if err != nil {
		problem := blocked("could not read the review store: " + oneLine(err.Error()) + "; check the permissions and run odachi review --all")
		return "", &problem
	}

	lower := strings.ToLower(tree)
	matches := make([]string, 0, 1)
	for _, name := range names {
		stem, ok := verdictName(name)
		if !ok {
			continue
		}
		if strings.HasPrefix(strings.ToLower(stem), lower) {
			matches = append(matches, stem)
		}
	}
	sort.Strings(matches)

	switch len(matches) {
	case 0:
		problem := Result{
			Code:    CodeBlocked,
			Message: "no verdict in this clone starts with " + tree,
			Lines: []string{
				"no verdict in this clone starts with " + tree + ": a correction completes an answer this clone holds",
				"next: odachi review --all",
			},
		}
		return "", &problem
	case 1:
		return matches[0], nil
	default:
		shown := matches
		if len(shown) > 3 {
			shown = shown[:3]
		}
		problem := Result{
			Code:    CodeBlocked,
			Message: tree + " names " + strconv.Itoa(len(matches)) + " verdicts: write more characters",
			Lines: []string{
				tree + " names " + strconv.Itoa(len(matches)) + " verdicts; more characters pick one: " + strings.Join(shown, ", "),
				"next: odachi review --all",
			},
		}
		return "", &problem
	}
}

// sinceVerdict reads the verdict --since names, once. A correction completes an
// answer this clone holds: without the file there is nothing to complete, and
// reviewing the whole candidate is the way out.
func (r *runner) sinceVerdict() (domain.Verdict, *Result) {
	if r.correction != nil {
		return *r.correction, nil
	}
	tree, problem := r.sinceTree(r.opts.Since)
	if problem != nil {
		return domain.Verdict{}, problem
	}
	if tree == "" {
		return domain.Verdict{}, nil
	}
	rel, err := domain.Path(tree)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; --since takes the tree hash a stored verdict is named by, and odachi review --show names it")
		return domain.Verdict{}, &problem
	}
	data, err := r.files.Read(r.storePath(rel))
	if err != nil {
		// The way out is the listing: the tree a correction needs is one verb away,
		// and a refusal that names no command leaves the human reading a directory.
		problem := Result{
			Code:    CodeBlocked,
			Message: "there is no verdict for the tree --since names (" + tree + ")",
			Lines: []string{
				"there is no verdict for the tree --since names (" + tree + "): a correction completes an answer this clone holds",
				"next: odachi review --all",
			},
		}
		return domain.Verdict{}, &problem
	}
	parsed, err := domain.Parse(data)
	if err != nil {
		problem := blocked("the verdict for " + tree + " cannot be read: " + oneLine(err.Error()) + "; review the whole candidate with odachi review --base <ref>")
		return domain.Verdict{}, &problem
	}
	parsed, _, note := r.effectiveStoredVerdict(tree, parsed)
	if note != "" {
		problem := blocked(note + "; no check dismissal was applied; fix or remove the sidecar and run odachi review --show")
		return domain.Verdict{}, &problem
	}
	r.correction = &parsed
	return parsed, nil
}

// carriedRows is the predecessor's answer about the paths a correction did not
// move: a row travels when its blob still matches the worktree, which is the rule
// inheritance already uses. A row about bytes the fix changed is a receipt for
// bytes nobody judged, and a finding still travels when it blocks -a standing
// blocker is the reason not to ship, not a row about a path- but only when the
// feature's root range introduced that path; outside it, the blocker travels as
// a follow-up.
//
// Dismissal application is the same potentRows applies on the successor
// lane (0500 correction 5): a row killed by sealed refutations at quorum,
// or retired by the human on the predecessor, travels dismissed here too —
// never as the open row it was when the predecessor sealed.
func (r *runner) carriedRows(predecessor domain.Verdict, tree, diff string) ([]domain.Finding, []domain.Pass, []string, *Result) {
	blobs := make(map[string]string)
	measure := func(path string) (string, *Result) {
		if blob, ok := blobs[path]; ok {
			return blob, nil
		}
		blob, err := r.git.BlobHash(r.opts.Dir, path)
		if err != nil {
			problem := blocked(fmt.Sprintf("could not hash %s to carry the verdict this correction completes: %s; I wrote nothing",
				path, oneLine(err.Error())))
			return "", &problem
		}
		blobs[path] = blob
		return blob, nil
	}

	names, err := r.files.List(r.storePath(domain.Dir))
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read the review store to weigh the carried rows: %s; I wrote nothing; run odachi review again", oneLine(err.Error())))
		return nil, nil, nil, &problem
	}
	// The shared dismissal application (0500 correction 27): rows the
	// predecessor's witnesses killed or the human retired travel
	// dismissed, exactly as on the successor lane.
	applied, notes := r.dismissedCopies(predecessor.Tree, predecessor.Findings, names)

	// Store-global gate (0500 correction 31): an open copy of a row
	// dismissed ANYWHERE in the store — matched by the same records
	// inherit weighed — travels dismissed under that record's reason
	// (or drops when no reason rides the match), counted by the caller.
	// The named predecessor's own dismissals above are not the only
	// judgments in the store.
	ids := domain.FindingIDs(applied)
	gated := make([]domain.Finding, 0, len(applied))
	for i, finding := range applied {
		if domain.IsDismissed(finding) || strings.TrimSpace(finding.Check) != "" {
			gated = append(gated, finding)
			continue
		}
		record, suppressed := r.gateDismissed(finding, ids[i], tree, diff, r.dismissalRecords, r.dismissedEvidenceByKey, r.dismissedFingerprints, r.dismissedKeysSet)
		if !suppressed {
			gated = append(gated, finding)
			continue
		}
		if record != nil && strings.TrimSpace(record.reason) != "" {
			gated = append(gated, domain.Dismiss(finding, record.reason))
		}
	}
	applied = gated

	var findings []domain.Finding
	roots, problem := r.rootPaths()
	if problem != nil {
		return nil, nil, nil, problem
	}
	// A correction measures a carried row against the feature's root range, not
	// against its delta: a path the feature introduced still blocks even when this
	// fix did not touch it. A pathless row keeps what it has.
	rooted := rootedIn(roots)
	for _, finding := range applied {
		// A deterministic check judged the candidate, not a file's bytes. Its
		// predecessor waiver does not travel; only the current tree may waive it.
		if strings.TrimSpace(finding.Check) != "" {
			findings = append(findings, sanitizeCheckFinding(finding))
			continue
		}
		blob, problem := measure(finding.Path)
		if problem != nil {
			return nil, nil, nil, problem
		}
		switch {
		case blob != "" && blob == strings.TrimSpace(finding.Blob):
			if finding.Blocks() && !rooted(finding) {
				finding.Causal = false
			}
			findings = append(findings, finding)
		case finding.Blocks():
			// The fix moved the bytes this finding cited. A blocker about bytes
			// nobody can read any more cannot keep blocking -the correction exists
			// to clear it- and dropping it would let a fix launder what a reviewer
			// called a reason not to ship. It travels as a follow-up: visible in the
			// verdict, and not a verdict of its own.
			finding.Causal = false
			findings = append(findings, finding)
		}
	}

	var passes []domain.Pass
	for _, pass := range predecessor.Passes {
		blob, problem := measure(pass.Path)
		if problem != nil {
			return nil, nil, nil, problem
		}
		if blob != "" && blob == strings.TrimSpace(pass.Blob) {
			passes = append(passes, pass)
		}
	}
	return findings, passes, notes, nil
}

// sealedBase is the one resolution every seal routes through (0488): the
// commit a base spelling named when the run sealed. This is the FRESH
// lane -exec groups, attach, fill-: a --base typed this run is resolved
// with git's own precedence, because git's resolution is what Candidate
// judged against moments ago, so a ref and a short sha are decided the
// same way here as they were for the diff. The empty tree is already a
// resolved content sha and seals as-is -there is no commit to resolve it
// to- while any other spelling git cannot resolve to a commit refuses
// the save: storing the literal would plant the loop this feature ends,
// one feature later.
func (r *runner) sealedBase(base string) (string, *Result) {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		trimmed = DefaultBase
	}
	if r.git.IsEmptyTree(r.opts.Dir, trimmed) {
		return trimmed, nil
	}
	resolved, err := r.git.Resolve(r.opts.Dir, trimmed)
	if err != nil || strings.TrimSpace(resolved) == "" {
		problem := blocked(fmt.Sprintf(
			"the base %q does not name a commit I can seal: a verdict stores the resolved commit its base named, never the spelling; fix --base to name a commit and run odachi review again; I wrote nothing",
			trimmed))
		return "", &problem
	}
	return strings.TrimSpace(resolved), nil
}

// sealedCorrectionBase resolves the base a correction seals (0488). This
// is the CORRECTION lane, where epoch decides: a spelling naming an
// existing ref is symbolic however hex it looks -a branch called deadbeef
// resolves to today's tip, the wrong epoch, silently- so the repair
// anchors symbolic spellings to the epoch their tree judged (the parent
// of the commit that landed it; the empty tree for a root) and resolves
// a sha as the one commit it names in every epoch. That classification
// and persist decision live in the port's RepairedBase alone -the same
// repair check reads covering through (0488 T2)-: this lane's whole job
// is to call it and wrap its refusal. A predecessor no commit anchors
// refuses the save rather than sealing a literal or a guess. (The fresh
// lane in sealedBase keeps git's precedence instead: there, git's
// resolution is what this run judged.)
func (r *runner) sealedCorrectionBase(predecessor domain.Verdict, base string) (string, *Result) {
	base = strings.TrimSpace(base)
	if base == "" {
		base = r.correctionBase(predecessor)
	}
	repaired, ok := r.git.RepairedBase(r.opts.Dir, predecessor.Tree, base)
	if !ok {
		problem := blocked(fmt.Sprintf(
			"the base %q of the verdict this correction completes (%s) could not be resolved to a commit in the epoch it judged: sealing the spelling would name today's commit instead of the epoch it judged; review the whole candidate instead with odachi review --base <ref>; I wrote nothing",
			base, predecessor.Tree))
		return "", &problem
	}
	return repaired, nil
}

// correctionBase is the base a correction keeps: the one its predecessor judged,
// so the stored verdict still answers the feature the correction belongs to.
func (r *runner) correctionBase(predecessor domain.Verdict) string {
	if base := strings.TrimSpace(predecessor.Base); base != "" {
		return base
	}
	return r.base()
}

// rootPaths is the paths this feature introduced, measured from its root base:
// the range a carried row's causality is judged against. A plain run's candidate
// is already compared against that base, so its own paths are the answer and no
// bytes are read twice. A correction is compared against its delta, so the
// worktree is compared against the feature's root base -the predecessor's base,
// never the tree it completed- once, and the answer is kept for every row.
//
// One read per candidate: the decision is a property of the run, not of a row.
func (r *runner) rootPaths() ([]string, *Result) {
	if r.rootsReady {
		return r.roots, r.rootsErr
	}
	r.rootsReady = true

	work, problem := r.worktree()
	if problem != nil {
		r.rootsErr = problem
		return nil, problem
	}
	if strings.TrimSpace(r.opts.Since) == "" {
		r.roots = work.paths
		return r.roots, nil
	}

	predecessor, problem := r.sinceVerdict()
	if problem != nil {
		r.rootsErr = problem
		return nil, problem
	}
	base := r.correctionBase(predecessor)
	_, paths, _, err := r.git.Correction(r.opts.Dir, base)
	if err != nil {
		p := blocked(fmt.Sprintf("could not read the feature the correction completes (base %s): %s; fix the repository and run odachi review --since %s again",
			base, oneLine(err.Error()), strings.TrimSpace(r.opts.Since)))
		r.rootsErr = &p
		return nil, &p
	}
	r.roots = paths
	return r.roots, nil
}

// correctionInspectionPaths is the set of paths a correction declaration may
// name: every path in the feature's root range, every path this correction
// moved (a reverted path is no longer in the root range but was still judged),
// and every path the predecessor's own declaration covered (its union is
// carried into the stored correction verdict).
func (r *runner) correctionInspectionPaths(moved []string) ([]string, *Result) {
	roots, problem := r.rootPaths()
	if problem != nil {
		return nil, problem
	}
	predecessor, problem := r.sinceVerdict()
	if problem != nil {
		return nil, problem
	}

	seen := make(map[string]bool, len(roots)+len(moved))
	out := make([]string, 0, len(roots)+len(moved))
	add := func(paths []string) {
		for _, path := range paths {
			key := domain.RowPath(path)
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, path)
		}
	}
	add(roots)
	add(moved)
	if predecessor.Inspection != nil {
		add(predecessor.Inspection.Paths)
	}
	return out, nil
}

// rootedIn answers whether a finding's path is one the feature's root range
// introduced. A pathless row keeps what it has, so it is never rooted: nothing
// measured it, and a row nobody can place cannot be said to be outside.
func rootedIn(roots []string) func(domain.Finding) bool {
	introduced := make(map[string]bool, len(roots))
	for _, path := range roots {
		introduced[domain.RowPath(path)] = true
	}
	return func(finding domain.Finding) bool {
		return strings.TrimSpace(finding.Path) != "" && introduced[domain.RowPath(finding.Path)]
	}
}

// worktree reads the current candidate once. Every later question about the
// candidate - the prompt, the floor, the blobs, the store - reads this value;
// a second read of the same bytes was the cost this verb used to pay.
func (r *runner) worktree() (*worktree, *Result) {
	if r.work != nil {
		return r.work, nil
	}

	// A correction measures the delta from the bytes the predecessor judged, not
	// from the branch: the base of the feature is a different question, and the
	// verdict keeps it.
	if strings.TrimSpace(r.opts.Since) != "" {
		predecessor, problem := r.sinceVerdict()
		if problem != nil {
			return nil, problem
		}
		base := r.correctionBase(predecessor)
		// A correction keeps the predecessor's feature base, but its trailer and
		// branch boundary are still validated before the delta is read.
		if _, problem := r.resolveChange(base, base); problem != nil {
			return nil, problem
		}
		tree, paths, diff, err := r.git.Correction(r.opts.Dir, predecessor.Tree)
		if err != nil {
			p := blocked(fmt.Sprintf("could not read what changed since the verdict for %s: %s; run odachi review --show or drop --since",
				predecessor.Tree, oneLine(err.Error())))
			return nil, &p
		}
		r.work = &worktree{tree: tree, base: base, paths: paths, diff: diff}
		return r.work, nil
	}

	// The invocation's base is resolved once, in invocationBase: an explicit
	// --base wins byte-for-byte, a run completing this tree's stored verdict
	// keeps the base that verdict judged, and a plain default run judges
	// from the newest feature document's recorded base -so paths committed
	// mid-feature stay in the candidate check will cover at the close
	// (0488). HEAD remains only when no document records a base.
	base, problem := r.invocationBase()
	if problem != nil {
		return nil, problem
	}
	change, problem := r.resolveChange(base, r.opts.ChangeBase)
	if problem != nil {
		return nil, problem
	}
	base = change.Base
	tree, paths, diff, err := r.git.Candidate(r.opts.Dir, base)
	if err != nil && base == DefaultBase {
		// A project with no commit yet has no HEAD: everything uncommitted is
		// the candidate, and the empty tree says exactly that. A base the human
		// named is never silently replaced.
		if retryTree, retryPaths, retryDiff, retryErr := r.git.Candidate(r.opts.Dir, EmptyTree); retryErr == nil {
			tree, paths, diff, err = retryTree, retryPaths, retryDiff, nil
			base = EmptyTree
		}
	}
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read what changed against %q: %s; fix --base %q or drop the flag to compare against HEAD",
			base, oneLine(err.Error()), base))
		return nil, &problem
	}

	r.work = &worktree{tree: tree, base: base, paths: paths, diff: diff}
	return r.work, nil
}

// afterReviewer drops the candidate after a refuter ran: the command is
// arbitrary, and a refutation is filed beside the verdict of the tree that exists
// now. A review's groups do not use it: their answer belongs to the candidate the
// prompt named, and the run stops if the worktree moved.
func (r *runner) afterReviewer() {
	r.work = nil
	r.invBase, r.invBaseSet, r.invBaseProblem = "", false, nil
	r.roots = nil
	r.rootsReady = false
	r.rootsErr = nil
}

// candidate gathers the vision and the worktree. Without a diff there is nothing
// to review, and the run stops there - before any write.
func (r *runner) candidate() (candidate, *Result) {
	work, problem := r.worktree()
	if problem != nil {
		return candidate{}, problem
	}
	if len(work.paths) == 0 || strings.TrimSpace(work.diff) == "" {
		if since := strings.TrimSpace(r.opts.Since); since != "" {
			problem := nothingToCorrect(since)
			return candidate{}, &problem
		}
		problem := nothingToReview()
		return candidate{}, &problem
	}

	visionText, problem := r.vision(work.base)
	if problem != nil {
		return candidate{}, problem
	}

	return candidate{brief: visionText, base: work.base, tree: work.tree, paths: work.paths, diff: work.diff}, nil
}

// candidateForReview is candidate() plus the lens flag: a verdict is named by
// the tree, and the flag is validated before anything is written, so an invented
// lens leaves no file behind while refusing.
func (r *runner) candidateForReview() (candidate, *Result) {
	cand, problem := r.candidate()
	if problem != nil {
		return candidate{}, problem
	}

	if _, problem := r.lensFlag(); problem != nil {
		return candidate{}, problem
	}

	return cand, nil
}

// vision is what the prompt carries as what the human asked for. A light feature
// writes no brief -the line is the vision- so the review reads the document the
// gate would take and carries the requirement it quotes, naming the file it came
// from. Everything else reads the block brief.md keeps for that feature, and a
// brief with no block for it still reads whole, as it always has.
func (r *runner) vision(base string) (string, *Result) {
	claimed, problem := r.trailerVision()
	if problem != nil {
		return "", problem
	}
	if claimed != "" {
		return claimed, nil
	}

	// The document is resolved once: it names the feature whose block the brief
	// keeps, and asking twice could read two different documents between the two
	// questions.
	doc, problem := r.gateDocument(base)
	if problem != nil {
		return "", problem
	}

	text, rel, problem := lightVision(doc)
	if problem != nil {
		return "", problem
	}
	if text == "" {
		return r.brief(doc)
	}
	return "(this feature is one line: no brief was written, and the vision below is the " +
		"requirement " + rel + " carries)\n\n" + text, nil
}

// trailerVision carries the line resolved before the candidate snapshot. It
// never rereads commits from a raw base: the range, branch boundary and fork
// point were decided together by resolveChange.
func (r *runner) trailerVision() (string, *Result) {
	if r.change == nil || r.change.Line == "" {
		return "", nil
	}
	return "(this change has no document: its line is the requirement below, and the diff is the record)\n\n" + r.change.Line, nil
}

// openDocumentAt reports whether the document this run asks about still has steps
// to do. check opens the trailer lane only when no document is open, so the
// review asks the same question and the two verbs cannot answer differently.
func (r *runner) openDocumentAt(base string) (bool, *Result) {
	doc, problem := r.gateDocument(base)
	if problem != nil {
		return false, problem
	}
	if doc == nil {
		return false, nil
	}
	done, total := doc.Doc.Progress()
	return total == 0 || done < total, nil
}

// lightVision answers the requirement of the light feature this run belongs to:
// the document the gate would take, whether its steps are done or not -closing a
// feature is what the gate judges, and a closed light document still names its
// line. A folder or a document that cannot be read is refused, never read as "no
// document" (ADR 0038).
func lightVision(doc *tasks.Document) (text, rel string, problem *Result) {
	if doc == nil || !doc.Doc.Light {
		return "", "", nil
	}
	if len(doc.Doc.Requirements) == 0 || strings.TrimSpace(doc.Doc.Requirements[0].Text) == "" {
		p := blocked("the light feature at " + doc.Rel + " carries no requirement the review can read; open it with odachi start --light")
		return "", "", &p
	}
	return doc.Doc.Requirements[0].Text, doc.Rel, nil
}

// gateDocument is the task document this run asks about: the one `check` takes,
// so the two verbs cannot judge one tree against different visions. A new run
// asks the newest document, whatever base it started from -a document records a
// commit and the review is asked about a ref, and comparing the two found no
// document at all on the default base (0182)-, unless the human named a feature
// base a document records: that document's feature is the one being reviewed,
// and the newest may belong to a later feature whose requirement was never
// written for these bytes. A correction asks the document its predecessor judged
// against, because the newest one may belong to a later feature the correction
// has nothing to say about.
func (r *runner) gateDocument(base string) (*tasks.Document, *Result) {
	docs, err := tasks.All(r.files, r.opts.Dir)
	if err != nil {
		p := blocked(oneLine(err.Error()) + "; check the permissions and run odachi review again")
		return nil, &p
	}
	if len(docs) == 0 {
		return nil, nil
	}

	if strings.TrimSpace(r.opts.Since) == "" {
		if want := r.explicitFeatureBase(); want != "" {
			if doc := tasks.AtBase(docs, want); doc != nil {
				return doc, nil
			}
		}
		return &docs[len(docs)-1], nil
	}
	return tasks.AtBase(docs, base), nil
}

// explicitFeatureBase is the base the human named when it can belong to a
// feature. HEAD counts only when it was typed (BaseExplicit): the flag's
// default HEAD and the empty tree -"nothing here yet"- are not commits a
// task document records, so neither may move the vision away from the
// newest document; a typed HEAD is the human's word and names the command
// that re-pays at HEAD (0488).
func (r *runner) explicitFeatureBase() string {
	base := strings.TrimSpace(r.opts.Base)
	if base == "" || base == EmptyTree {
		return ""
	}
	if base == DefaultBase && !r.opts.BaseExplicit {
		return ""
	}
	return base
}

// brief reads brief.md. A brief that keeps one numbered block per feature is cut
// to the block of the feature this run judges: carrying every feature's words is
// the size this prompt used to pay forever. A brief with no block for it -one
// written before the blocks existed- is carried whole, so an old project stays
// reviewable. A missing brief is a state, not an error: the review is still
// possible, and the prompt says the brief is missing instead of the verb holding a
// second gate it does not own.
func (r *runner) brief(doc *tasks.Document) (string, *Result) {
	path := fullPath(r.opts.Dir, briefFile)
	exists, err := r.files.Exists(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not check %s: %s; check the permissions and run odachi review again", briefFile, oneLine(err.Error())))
		return "", &problem
	}
	if !exists {
		return noBrief, nil
	}

	data, err := r.files.Read(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read %s: %s; check the permissions and run odachi review again", briefFile, oneLine(err.Error())))
		return "", &problem
	}
	if trimmed := strings.TrimSpace(string(data)); trimmed != "" {
		if doc != nil {
			if block := strings.TrimSpace(quote.Block(trimmed, fmt.Sprintf("%04d", doc.Number))); block != "" {
				return block, nil
			}
		}
		return trimmed, nil
	}
	return noBrief, nil
}

// storePath is the absolute path of one entry inside the clone's store.
func (r *runner) storePath(rel string) string {
	return filepath.Join(r.opts.Store, filepath.FromSlash(rel))
}

// storeLabel names a store entry the way the human and the CLI read it: relative
// to the project when it can be, so `.git/odachi/reviews/<tree>.json` is a path
// `--attach` can take from the project root, and absolute when the store lives
// outside the worktree.
func (r *runner) storeLabel(rel string) string {
	full := r.storePath(rel)
	if out, err := filepath.Rel(r.opts.Dir, full); err == nil && out != ".." && !strings.HasPrefix(out, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(out)
	}
	return filepath.ToSlash(full)
}

// treeHash is the current worktree, which is what the verdict is named after.
func (r *runner) treeHash() (string, *Result) {
	tree, err := r.git.TreeHash(r.opts.Dir)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read the git tree: %s; run odachi review inside a git repository and check that git is installed",
			oneLine(err.Error())))
		return "", &problem
	}
	return tree, nil
}

// summaryLine names the verdict, and calls it partial when it covers only some
// of the lenses this tree requires: a half answer is not a review, and with the
// gate on it blocks exactly like no verdict at all.
func summaryLine(tree string, verdict domain.Verdict, required []string) string {
	line := "review of " + tree + ": " + verdict.Verdict
	missing := verdict.Missing(required)
	if len(required) == 0 || len(missing) == 0 {
		return line
	}
	return fmt.Sprintf("%s (partial: %d of %d lenses)", line, len(required)-len(missing), len(required))
}

// shown is the block `--show` prints: what the verdict is, who wrote it, and the
// findings in the order they were filed.
// whoAndWhen is the half of a line a person reads first: who judged and when the
// clone sealed it. A reviewer that claimed another time gets it named beside the
// stamp -the record says both, and one of them is a fact (0286).
func whoAndWhen(verdict domain.Verdict) string {
	line := verdict.Reviewer + " · " + verdict.At
	if claim := strings.TrimSpace(verdict.DeclaredAt); claim != "" {
		line += " · the reviewer wrote " + claim
	}
	return line
}

func shown(summary, rel string, verdict domain.Verdict) []string {
	lines := []string{
		summary,
		"reviewer: " + whoAndWhen(verdict) + " · base " + verdict.Base,
		"file: " + rel,
	}
	if snapshot := strings.TrimSpace(verdict.Snapshot); snapshot != "" {
		lines = append(lines, "snapshot: "+snapshot)
	}

	if len(verdict.Findings) == 0 {
		return append(lines, "no findings: "+domain.NoFindings)
	}

	// The summary keeps the rows that still stand and still belong to this
	// candidate. Dismissed, refuted and prior rows remain inspectable beside it,
	// under a heading of their own, so an approval does not read as if the old
	// history were a current blocker.
	active := make([]domain.Finding, 0, len(verdict.Findings))
	inactive := make([]domain.Finding, 0, len(verdict.Findings))
	for _, finding := range verdict.Findings {
		if finding.Causal && !domain.IsDismissed(finding) {
			active = append(active, finding)
		} else {
			inactive = append(inactive, finding)
		}
	}
	for _, finding := range active {
		lines = append(lines, "- "+findingLine(finding))
	}
	if len(inactive) > 0 {
		lines = append(lines, "inactive findings (dismissed, refuted or prior):")
		for _, finding := range inactive {
			lines = append(lines, "- "+findingLine(finding))
		}
	}
	return lines
}

// findingLine is one finding, in the same shape the prompt asked for it: the
// file, the severity, whether the candidate caused it, and the evidence. A
// dismissal also prints the reason that judged it: a verdict says what it
// discarded, not only what it kept.
//
// A row a tool filed takes the place of the file: `check:lint` is what the human
// copies to dismiss it, and a name is the whole of what it judged.
func findingLine(finding domain.Finding) string {
	where := finding.Path
	if check := strings.TrimSpace(finding.Check); check != "" {
		where = "check:" + check
	} else if finding.Line > 0 {
		where = fmt.Sprintf("%s:%d", finding.Path, finding.Line)
	}

	causal := "prior"
	if finding.Causal {
		causal = "causal"
	}
	line := where + " · " + string(finding.Severity) + " · " + causal + " · " + finding.Why
	if domain.IsDismissed(finding) {
		line += " · dismissed: " + finding.Reason
	} else if finding.Blocks() {
		// A row that stops the close prints the identity a waiver answers, so the
		// human copies it instead of provoking the gate to learn it.
		line += " · row " + domain.Fingerprint(finding)
	}
	return line
}

// fullPath resolves a project-relative path, accepted with forward slashes on
// every platform.
func fullPath(dir, rel string) string {
	return filepath.Join(dir, filepath.FromSlash(rel))
}

// explicitPath resolves a path the human typed. A relative one lives inside the
// project, so the command works the same from any directory; an absolute one is
// used exactly as given, because resolving it inside the project would turn a
// real file into an unreadable name.
func explicitPath(dir, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return fullPath(dir, path)
}

// nothingToReview is the answer when the worktree is identical to the base: no
// candidate, no review. It is the one message the spec fixes verbatim.
func nothingToReview() Result {
	return Result{
		Code:    CodeBlocked,
		Message: "there is nothing to review in this tree",
		Lines:   []string{"there is nothing to review in this tree"},
	}
}

// nothingToCorrect is the answer for a correction with nothing to judge: the tree
// that stands is the tree the predecessor already answered, and paying a reviewer
// for the same bytes twice is the cost this flag exists to remove.
func nothingToCorrect(predecessor string) Result {
	message := "nothing changed since the verdict for " + predecessor + ": the bytes it judged are the bytes that stand"
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines: []string{
			message,
			"next: odachi review --show",
		},
	}
}

// nothingToRefute is the answer for a verdict with nothing blocking: an approval
// has no blocker to argue with, and inventing work is worse than saying so.
func nothingToRefute(tree string) Result {
	message := "the verdict of " + tree + " has no causal BLOCKER or CRITICAL: there is nothing to refute"
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines:   []string{message, "next: odachi review --show"},
	}
}

// alreadyRefuted says this tree already has a refutation. It is written once, so
// the second answer is reported and dropped instead of overwriting the first.
func alreadyRefuted(rel string) Result {
	return Result{
		Code:    CodeBlocked,
		Message: "this tree already has a refutation",
		Lines: []string{
			"this tree already has a refutation: " + rel,
			"next: odachi review --show",
		},
	}
}

// promptMessage names the tree, and the lenses when the evidence asked for any.
func promptMessage(tree string, lenses []string) string {
	message := "review prompt for tree " + tree
	if len(lenses) > 0 {
		message += " · lenses " + strings.Join(lenses, ", ")
	}
	return message
}

// lenses is the one line a stored verdict adds about its coverage.
func lenses(covered []string) string {
	if len(covered) == 0 {
		return "lenses: none (the evidence asked for none)"
	}
	return "lenses: " + strings.Join(covered, ", ")
}

// lensLine is the coverage `--show` prints: what the verdict covers and what this
// tree requires.
func lensLine(required []string, verdict domain.Verdict) string {
	covered := "none"
	if len(verdict.Lenses) > 0 {
		paid := make([]string, 0, len(verdict.Lenses))
		for _, lens := range verdict.Lenses {
			paid = append(paid, lens+" ("+drawCount(verdict.DrawsFor(lens))+")")
		}
		covered = strings.Join(paid, ", ")
	}

	needed := "none"
	if len(required) > 0 {
		needed = strings.Join(required, ", ")
	}
	return "lenses: " + covered + " · required: " + needed
}

// nextReview is the command a run hands over: a hint a person cannot run is not a
// hint, so it carries every flag the verb needs to accept it -the count, the lenses
// the caller asked for, and the placeholder for the reviewer, because which model
// judges is the human's decision at the keyboard and odachi never remembers it.
func (r *runner) nextReview(missing []string) string {
	line := "odachi review" + r.contextNext()
	if r.opts.Runs > 1 {
		line += " --runs " + strconv.Itoa(r.opts.Runs)
	}
	lenses := strings.TrimSpace(r.opts.Lens)
	if lenses == "" && len(missing) > 0 {
		lenses = strings.Join(missing, ",")
	}
	if lenses != "" {
		line += " --lens " + lenses
	}
	if r.opts.Timeout > 0 {
		// The budget the caller named travels with the hint: a resumed run that
		// forgot it would wait the default and pay for the same timeout again.
		line += " --timeout " + strconv.Itoa(r.opts.Timeout)
	}
	return line + ` --exec "<your reviewer command>"`
}

// lostDraw is the sentence a failed draw adds to the run's refusal. Nothing landed
// yet means the run failed like any other and there is no count to report; once an
// answer exists, the run names the draw it lost and what the lens holds now, because
// those two numbers are what makes the loss recoverable by a top-up.
func (r *runner) lostDraw(landed int, paid draw, group lensGroup) string {
	if landed == 0 {
		return ""
	}
	held := 0
	if stored, problem := r.storedVerdict(paid.unit.work.tree); problem == nil && stored != nil {
		for _, lens := range group.lenses {
			if n := stored.PaidFor(lens); n > held {
				held = n
			}
		}
	}
	return fmt.Sprintf("; draw %d of %d did not answer; the file holds %s for %s",
		paid.n, paid.of, drawCount(held), strings.Join(group.lenses, ", "))
}

// drawCount is how many answers paid for one lens, in the words a person reads. One
// is written too: an approval with no number beside it is the silence the field
// exists to remove.
func drawCount(n int) string {
	if n == 1 {
		return "1 draw"
	}
	return strconv.Itoa(n) + " draws"
}

// refutationLines is the witnesses as `--show` reports them: which files answered,
// how many stood and how many refuted, whether the block survived them, and one
// line per answer that says when this clone sealed it -with the refuter's own hour
// beside the stamp when it disagrees (0291)-. The count alone was a record of what
// the refutation said and never of who wrote it or when.
func refutationLines(answers domain.Answers, files []string, findings []domain.Finding, evidence domain.CitationEvidence) []string {
	stands := 0
	refuted := 0
	for _, answer := range answers {
		for _, judgment := range answer.Refutations {
			if judgment.Verdict == domain.Refuted {
				refuted++
				continue
			}
			stands++
		}
	}

	line := fmt.Sprintf("refutation: %s · stands: %d · refuted: %d", strings.Join(files, ", "), stands, refuted)
	if _, blocking := domain.BlockingAfter(findings, answers, evidence); !blocking {
		line += " · no longer blocks anything"
	} else {
		line += " · still blocking"
	}

	lines := make([]string, 0, len(answers)+1)
	lines = append(lines, line)
	for _, answer := range answers {
		lines = append(lines, "witness: "+witnessWhen(answer))
	}
	return lines
}

// witnessWhen is the half of a line a person reads first about one answer: who
// answered and when the clone sealed it. A refuter that claimed another time gets
// it named beside the stamp, because one of the two is a fact (0291, the sentence
// 0286 gave the verdict).
//
// A file stored before SealedFrom carries a time that is either the refuter's word
// or the clock of the clone that stored it, and no field says which. Calling it a
// seal would invent an attribution for every record already in a store, which is
// the confusion this feature exists to remove.
func witnessWhen(answer domain.Refutation) string {
	who := strings.TrimSpace(answer.Refuter)
	if who == "" {
		who = "unnamed refuter"
	}
	if answer.Schema < domain.SealedFrom {
		return who + " · the file says " + answer.At + ", and nothing says who wrote it"
	}
	line := who + " · sealed " + answer.At
	if claim := strings.TrimSpace(answer.DeclaredAt); claim != "" {
		line += " · the refuter wrote " + claim
	}
	return line
}

// counts is the same arithmetic for the message a refutation prints when stored.
func counts(refutation domain.Refutation) (stands, refuted int) {
	for _, judgment := range refutation.Refutations {
		if judgment.Verdict == domain.Refuted {
			refuted++
			continue
		}
		stands++
	}
	return stands, refuted
}

// list prints every verdict the clone's store holds, newest first. The store is
// keyed by tree and nothing else lists it: a person who needs the tree a verdict is
// named after -to correct it, or to read what it judged- would otherwise have to
// read the store's directory by hand, which is not a door.
func (r *runner) list() Result {
	names, err := r.files.List(r.storePath(domain.Dir))
	if err != nil {
		return blocked("could not read the store's verdicts: " + oneLine(err.Error()) + "; check the permissions and run odachi review --all again")
	}

	type row struct {
		tree string
		v    domain.Verdict
	}
	var rows []row
	var notes []string
	for _, name := range names {
		tree, isVerdict := verdictName(name)
		if !isVerdict {
			continue
		}
		data, err := r.files.Read(r.storePath(domain.Dir + "/" + name))
		if err != nil {
			notes = append(notes, "could not read "+name+": "+oneLine(err.Error()))
			continue
		}
		parsed, err := domain.Parse(data)
		if err != nil {
			notes = append(notes, name+" is not a verdict: "+oneLine(err.Error()))
			continue
		}
		parsed, _, authorityNote := r.effectiveStoredVerdict(tree, parsed)
		if authorityNote != "" {
			notes = append(notes, authorityNote+"; its check rows remain blocking")
		}
		rows = append(rows, row{tree: tree, v: parsed})
	}

	if len(rows) == 0 {
		return Result{
			Code:    CodeOK,
			Message: "the store holds no verdict",
			Lines:   append([]string{"the store holds no verdict"}, notes...),
		}
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i].v.At > rows[j].v.At })

	here := ""
	if tree, problem := r.treeHash(); problem == nil {
		here = tree
	}

	shown := rows
	truncated := false
	if r.opts.Limit > 0 && len(rows) > r.opts.Limit {
		shown = rows[:r.opts.Limit]
		truncated = true
	}
	lines := []string{fmt.Sprintf("%d verdict(s) in %s", len(rows), r.storeLabel(domain.Dir))}
	for _, row := range shown {
		line := row.tree + " · " + row.v.Verdict + " · " + strings.Join(row.v.Lenses, ", ")
		if findings := len(row.v.Findings); findings > 0 {
			line += fmt.Sprintf(" · %d finding(s)", findings)
		}
		line += " · " + row.v.At
		if base := strings.TrimSpace(row.v.Base); base != "" {
			line += " · base " + base
		}
		if reviewer := strings.TrimSpace(row.v.Reviewer); reviewer != "" {
			line += " · " + reviewer
		}
		if row.tree == here {
			line += " · this tree"
		}
		lines = append(lines, line)
		// A finding's identity is its severity, its path and its lens: the index
		// says enough for a person to decide whether the verdict is worth reading,
		// and the verdict's own file keeps the evidence verbatim.
		for _, finding := range row.v.Findings {
			causal := "follow-up"
			if finding.Causal {
				causal = "causal"
			}
			lines = append(lines, fmt.Sprintf("    %s %s %s:%d · %s", finding.Severity, causal, finding.Path, finding.Line, finding.Lens))
		}
	}
	if truncated {
		lines = append(lines, fmt.Sprintf("showing the newest %d of %d; pass --limit N for another window or --limit 0 for every verdict", len(shown), len(rows)))
	}
	lines = append(lines, notes...)

	return Result{
		Code:    CodeOK,
		Message: fmt.Sprintf("%d verdict(s) in the store", len(rows)),
		Lines:   lines,
	}
}

// withDoor appends the listing's pointer to a result about one tree: the verb that
// needs a tree hash is only useful if the human can find one.
func (r *runner) withDoor(tree string, result Result) Result {
	if line := r.doorLine(tree); line != "" {
		result.Lines = append(result.Lines, line)
	}
	return result
}

// doorLine names the other verdicts the store holds, or nothing when this tree's is
// the only one.
func (r *runner) doorLine(except string) string {
	names, err := r.files.List(r.storePath(domain.Dir))
	if err != nil {
		return ""
	}
	others := 0
	for _, name := range names {
		if tree, ok := verdictName(name); ok && tree != except {
			others++
		}
	}
	if others == 0 {
		return ""
	}
	return fmt.Sprintf("the store holds %d other verdict(s): odachi review --all", others)
}

// missing is the answer for a tree without a verdict. When the candidate could
// be read it also says which lenses this tree requires and why: the gate is
// invisible until it runs, and --show is where a human decides whether the
// review pays before paying for it. The line says "required", not "asks for":
// --lens adds lenses the tree did not ask for, and the sentence must stay true.
func (r *runner) missing(tree string, required []string, reason string) Result {
	lines := []string{"there is no review for this tree (" + tree + ")"}
	switch {
	case reason == "":
		lines = append(lines, "next: "+r.nextReview(required))
	case len(required) == 0:
		lines = append(lines, "none is due: "+reason, "next: odachi review --lens all (ask anyway)")
	default:
		lines = append(lines, "required: "+strings.Join(required, ", ")+": "+reason, "next: "+r.nextReview(required))
	}
	return Result{
		Code:    CodeBlocked,
		Message: "there is no review for this tree",
		Lines:   lines,
	}
}

// nothingDue is a candidate with no lens to answer: documents only, or a change
// the evidence asks nothing of. It is not a stored verdict, and the message must
// not claim one: the human would go looking for a file that does not exist.
func nothingDue(reason string) Result {
	message := "this change asks for no lens: " + reason
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines: []string{
			message,
			"next: odachi review --lens all (ask anyway)",
		},
	}
}

// leastPaid is the smallest count the verdict holds across a lens set, or -1
// for an empty set: the one rule show, the store collision and nothingOwed
// each wrote out by hand. The next payable draw is one more than this count
// (payingNext), because that is the smallest run that pays exactly one draw.
func leastPaid(paid interface{ PaidFor(string) int }, lenses []string) int {
	least := -1
	for _, name := range lenses {
		if n := paid.PaidFor(name); least < 0 || n < least {
			least = n
		}
	}
	return least
}

// payingNext is the exact command that pays the next owed answer: the first
// missing lens when one is owed, otherwise one draw more than the smallest
// count the file holds —the cheapest run that pays exactly one draw. A bare
// --show only reads what is already paid for, so it is never the next line a
// refusal hands over while a payment still exists. The command carries the
// flags this run was invoked with, in the order the other next-line builders
// use (check's --base first, then nextReview's --runs/--lens/--timeout): a
// non-default --base (explicitFeatureBase's test -never a base the run did
// not name), --runs in the lens branch when the run asked for more than one
// draw, and the named --timeout, or the copied command judges another diff,
// pays one draw instead of the asked count, or waits the default and pays
// for the same timeout again.
func (r *runner) payingNext(missing []string, held int) string {
	line := "odachi review"
	if base := r.explicitFeatureBase(); base != "" {
		line += " --base " + base
	} else if r.opts.BaseExplicit && strings.TrimSpace(r.opts.Base) == "" {
		// An explicit empty base is a judging question a bare rerun would
		// not reproduce: the default now derives the document's base (0488).
		line += ` --base ""`
	}
	switch {
	case len(missing) > 0:
		if r.opts.Runs > 1 {
			line += " --runs " + strconv.Itoa(r.opts.Runs)
		}
		line += " --lens " + strings.Join(missing, ",")
	case held >= 0 && held < MaxRuns:
		line += " --runs " + strconv.Itoa(held+1)
	default:
		return "odachi review --show"
	}
	if r.opts.Timeout > 0 {
		line += " --timeout " + strconv.Itoa(r.opts.Timeout)
	}
	return line + ` --exec "<your reviewer command>"`
}

// sinceNextTree is the predecessor tree a correction is bound to: the resolved
// tree once the verdict was read, the typed spelling otherwise.
func (r *runner) sinceNextTree() string {
	if r.correction != nil && strings.TrimSpace(r.correction.Tree) != "" {
		return strings.TrimSpace(r.correction.Tree)
	}
	return strings.TrimSpace(r.opts.Since)
}

// contextNext keeps the invocation context a follow-up review must carry: a
// correction keeps --since (--base is refused beside it), and any other run keeps
// an explicitly typed base.
func (r *runner) contextNext() string {
	if since := r.sinceNextTree(); since != "" {
		return " --since " + since
	}
	if base := r.explicitFeatureBase(); base != "" {
		return " --base " + base
	}
	if r.opts.BaseExplicit && strings.TrimSpace(r.opts.Base) == "" {
		return ` --base ""`
	}
	return ""
}

// attachNext is the command that re-attaches an answer for this run's context.
func (r *runner) attachNext(path string) string {
	return "odachi review" + r.contextNext() + " --attach " + path
}

// fillNext is the command that asks the kept answer's missing rows or declaration
// again; a correction keeps --since so the fill completes that correction's record.
func (r *runner) fillNext() string {
	return "odachi review" + r.contextNext() + ` --fill --exec "<command>"`
}

// fillAttachNext is the command that merges an answer already written without
// running a reviewer.
func (r *runner) fillAttachNext(path string) string {
	return "odachi review" + r.contextNext() + " --fill --attach " + path
}

// fillAgain is the retry form for a fill that could not reach the store yet; it
// keeps the same invocation context as fillNext.
func (r *runner) fillAgain() string {
	return "odachi review" + r.contextNext() + " --fill again"
}

// alreadyStored says the tree is already judged. The store is immutable, so the
// second verdict is reported and dropped; the next line names the command
// that pays the next lens or draw instead of a bare --show.
func (r *runner) alreadyStored(rel string, missing []string, held int) Result {
	return Result{
		Code:    CodeBlocked,
		Message: "this tree already has a verdict",
		Lines: []string{
			"this tree already has a verdict: " + rel,
			"next: " + r.payingNext(missing, held),
		},
	}
}

// nothingOwed is a run that asked for no answer it does not already have. The
// sentence names the count the tree holds: "already paid" without a number is the
// refusal this feature exists to make answerable.
func (r *runner) nothingOwed(rel string, selected []string, stored *domain.Verdict, runs int) Result {
	if stored == nil {
		return r.alreadyStored(rel, selected, 0)
	}
	counted := make([]string, 0, len(selected))
	for _, lens := range selected {
		counted = append(counted, lens+" ("+drawCount(stored.PaidFor(lens))+")")
	}
	least := leastPaid(stored, selected)
	message := "this tree already has a verdict: " + rel + " holds " + strings.Join(counted, ", ") +
		", and --runs " + strconv.Itoa(runs) + " pays nothing"
	lines := []string{message}
	// The number to name is one more than the smallest count, because that is the
	// smallest run that pays exactly one draw -for the lenses that hold the least. One
	// more than the largest would spend several while promising one.
	if least >= 0 && least < MaxRuns {
		lines = append(lines, "next: "+r.payingNext(nil, least))
	} else {
		lines = append(lines, "next: odachi review --show ("+strconv.Itoa(MaxRuns)+" is the most draws a lens may hold)")
	}
	return Result{Code: CodeBlocked, Message: message, Lines: lines}
}

// refused is an attached verdict the tool will not store: one line, and nothing
// written.
func (r *runner) refused(path, reason string) Result {
	message := fmt.Sprintf("the verdict %s is no good: %s; fix the file and run %s again",
		path, oneLine(reason), r.attachNext(path))
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines:   []string{message},
	}
}

// moved is a run whose reviewer edited the worktree. The answer stays under the
// tree it judged - it is evidence about those bytes - and the run stops, because
// what the tree holds now is not what the verdict describes: a verdict for those
// bytes would have to judge something nobody was asked.
func (r *runner) moved(command, rel, live, output string, saved, total int) Result {
	message := fmt.Sprintf("%s changed the worktree: the answer is filed under %s (%d of %d lenses), and the tree now holds %s",
		command, rel, saved, total, live)
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines: []string{
			message,
			"next: odachi review (the tree now holds bytes no verdict describes)",
		},
		Output: output,
		Files:  []string{rel},
	}
}

// blocked is a result the agent can act on, in one line.
func blocked(message string) Result {
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines:   []string{message},
	}
}

// oneLine keeps every message to a single line, whatever an adapter said.
func oneLine(message string) string {
	return oneline.Line(message)
}

// correctionRounds counts the corrections the chain already holds, from the verdict
// this run completes. A link the store no longer holds ends the walk: a pruned store
// forgets old trees, and counting past a hole would invent rounds (0296).
func (r *runner) correctionRounds(predecessor domain.Verdict) int {
	rounds := 0
	current := predecessor
	for strings.TrimSpace(current.Corrects) != "" {
		rounds++
		next, problem := r.storedVerdict(current.Corrects)
		if problem != nil || next == nil {
			return rounds
		}
		current = *next
	}
	return rounds
}
