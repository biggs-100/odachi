package review_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// dir is the project root the run sees. It never touches a real disk: every port
// is a double.
const dir = "/proyecto"

// store is the clone's state, inside the project it describes and outside the
// worktree: the real one is <proyecto>/.git/odachi.
var store = filepath.Join(dir, ".git", "odachi")

// The two candidates. A different tree is a different verdict, and that is the
// property this store exists for.
const (
	currentTree = "4a1c9f7d2e3b5a6c8d9e0f1a2b3c4d5e6f7a8b9c"
	otherTree   = "9f2b7c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b"
)

// now is the instant a stored verdict records, fixed so the file is byte-stable.
var now = time.Date(2026, 10, 21, 20, 31, 0, 0, time.UTC)

// brief is a brief complete enough for a review to have something to judge
// against.
const brief = `# turnos

## Qué tiene que existir
- reservar turnos

## Listo cuando
- reservo un turno y aparece en la agenda
`

// diff is a real-shaped diff: two lines that changed.
const diff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3 +3 @@\n-viejo\n+nuevo\n"

// fakeFiles is the Files port in memory. It records every write, because "nothing
// outside the store's reviews/ is written" is the property a test has to be able to
// see.
type fakeFiles struct {
	files    map[string][]byte
	writes   []string
	backups  []string
	err      error
	existErr error
	writeErr error
	// times is when each file was written, for the ordering a retention counts.
	// A file with no entry reads as the zero time, so a test that does not order
	// files never has to say when they were written.
	times map[string]time.Time
	// clock is the instant every Write stamps, so a test can order what a run
	// wrote against what it seeded.
	clock time.Time
	// failExists fails Exists for one path only, so a test can reach the refusal
	// without breaking the store checks that run before it.
	failExists func(path string) error
	// failWrite fails Write for one path only, so a test can fail the question's
	// file without failing the answer's.
	failWrite func(path string) error
	// failList counts and can fail a listing, so a test can reach the drop of the
	// refused answers without breaking the read of the potent rows before it.
	failList func(dir string) error
	// failModTime fails ModTime for one path only, so a test can reach the sweep's
	// refusal to prune without breaking the listing before it.
	failModTime func(path string) error
	// failRemove fails Remove for one path only, so a test can stop the sweep in
	// the middle and read what it says it did.
	failRemove func(path string) error
	// failRead fails Read for one path only, so a test can reach a document that
	// exists and cannot be read without breaking everything else the run reads.
	failRead func(path string) error
	// afterWrite runs after one successful Write, on the writer's goroutine: a
	// test flips another fake's state when a given file lands (the verdict
	// store, in the frozen-snapshot tests) instead of counting calls, whose
	// index scheduling can move.
	afterWrite func(path string)
	// beforeWrite runs just before one artifact lands, on the writer's
	// goroutine: a test lands a concurrent writer in the window between a
	// run's read and its write, the race no exists-check can close.
	beforeWrite func(path string)
	// afterRead runs after one successful read, on the reader's goroutine: a
	// test moves a file between a run's read and its write, the window a
	// read-modify-write has to survive.
	afterRead func(path string)
}

func newFakeFiles(seed map[string]string) *fakeFiles {
	f := &fakeFiles{files: map[string][]byte{}, times: map[string]time.Time{}, clock: now}
	for path, content := range seed {
		f.files[fullPath(path)] = []byte(content)
	}
	return f
}

// seedStore puts a store file in the fake with the instant it was written: a
// test that orders it against what the run writes needs a date, and the clock is
// the same one the run stamps its own files with.
func (f *fakeFiles) seedStore(rel, content string, at time.Time) {
	path := storeFile(rel)
	f.files[path] = []byte(content)
	f.times[path] = at
}

// fullPath resolves a project-relative path the way the app does.
func fullPath(rel string) string {
	return filepath.Join(dir, filepath.FromSlash(rel))
}

func (f *fakeFiles) Exists(path string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	if f.existErr != nil {
		return false, f.existErr
	}
	if f.failExists != nil {
		if err := f.failExists(path); err != nil {
			return false, err
		}
	}
	_, ok := f.files[path]
	return ok, nil
}

func (f *fakeFiles) Read(path string) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.failRead != nil {
		if err := f.failRead(path); err != nil {
			return nil, err
		}
	}
	data, ok := f.files[path]
	if !ok {
		return nil, errors.New("missing file: " + path)
	}
	if f.afterRead != nil {
		f.afterRead(path)
	}
	return data, nil
}

// writeRefusal is every reason one write is refused, shared by Write and
// Publish so a test's failure hooks reach both.
func (f *fakeFiles) writeRefusal(path string) error {
	if f.err != nil {
		return f.err
	}
	if f.writeErr != nil {
		return f.writeErr
	}
	if f.failWrite != nil {
		return f.failWrite(path)
	}
	return nil
}

// record is the one place a landed artifact is remembered: the write log, the
// bytes, the date and the post-write hook.
func (f *fakeFiles) record(path string, data []byte) {
	f.writes = append(f.writes, path)
	f.files[path] = data
	f.times[path] = f.clock
	if f.afterWrite != nil {
		f.afterWrite(path)
	}
}

func (f *fakeFiles) Write(path string, data []byte) error {
	if err := f.writeRefusal(path); err != nil {
		return err
	}
	if f.beforeWrite != nil {
		f.beforeWrite(path)
	}
	f.record(path, data)
	return nil
}

// Publish is the no-replace half of the port: a destination that already
// exists is refused with the port's sentinel, and its bytes are never touched.
func (f *fakeFiles) Publish(path string, data []byte) error {
	if err := f.writeRefusal(path); err != nil {
		return err
	}
	if f.beforeWrite != nil {
		f.beforeWrite(path)
	}
	if _, ok := f.files[path]; ok {
		return fmt.Errorf("%w: %s", review.ErrAlreadyPublished, path)
	}
	f.record(path, data)
	return nil
}

func (f *fakeFiles) Backup(path string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.backups = append(f.backups, path)
	return path + ".bak-test", nil
}

// List answers the verdict-file names the store directory holds, sorted so two
// runs see the same order. Only basenames: the app filters what it reads.
func (f *fakeFiles) List(dir string) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.failList != nil {
		if err := f.failList(dir); err != nil {
			return nil, err
		}
	}

	prefix := filepath.ToSlash(dir)
	prefix = strings.TrimSuffix(prefix, "/") + "/"
	var names []string
	for path := range f.files {
		slashed := filepath.ToSlash(path)
		if !strings.HasPrefix(slashed, prefix) {
			continue
		}
		names = append(names, filepath.Base(slashed))
	}
	slices.Sort(names)
	return names, nil
}

// Remove deletes one file, as the store does when a sealed verdict supersedes the
// answers kept for its tree. An absent path is fs.ErrNotExist, the os.Remove
// contract the production adapter answers with: a fake that forgives a missing
// file hides divergences exactly where a caller decides success by the error.
func (f *fakeFiles) Remove(path string) error {
	if f.err != nil {
		return f.err
	}
	if f.failRemove != nil {
		if err := f.failRemove(path); err != nil {
			return err
		}
	}
	if _, ok := f.files[path]; !ok {
		return fs.ErrNotExist
	}
	delete(f.files, path)
	delete(f.times, path)
	return nil
}

// ModTime answers when one store file was written. A missing file is an error and
// not the zero time: the retention orders what exists, and a silent zero would
// make an unreadable file look like the oldest one.
func (f *fakeFiles) ModTime(path string) (time.Time, error) {
	if f.err != nil {
		return time.Time{}, f.err
	}
	if f.failModTime != nil {
		if err := f.failModTime(path); err != nil {
			return time.Time{}, err
		}
	}
	if _, ok := f.files[path]; !ok {
		return time.Time{}, errors.New("missing file: " + path)
	}
	return f.times[path], nil
}

// written is every write as a project-relative path with forward slashes, in the
// order the run made them.
func (f *fakeFiles) written() []string {
	rel := make([]string, 0, len(f.writes))
	for _, path := range f.writes {
		rel = append(rel, relative(path))
	}
	return rel
}

// relative turns an absolute fake path back into the project-relative spelling
// the messages use.
func relative(path string) string {
	slashed := filepath.ToSlash(path)
	return strings.TrimPrefix(slashed, filepath.ToSlash(dir)+"/")
}

// fakeGit is the Git port: fixed facts, and the bases it was asked about.
type fakeGit struct {
	tree    string
	changed []string
	diff    string
	bases   []string
	err     error
	// candidateErr fails only the candidate read, so a test can express "the
	// tree is readable but the base is not".
	candidateErr error

	// ignored is what the repository's rules answer about the store, and
	// ignoredErr is the probe failing. A failed probe must never be read as "the
	// store is already protected".
	ignored    bool
	ignoredErr error
	ignoredAs  []string

	// blobs answers BlobHash per path; blobErr is the port failing for real.
	blobs   map[string]string
	blobErr error

	// messages is the range a document-less change carries, and messagesErr is
	// the repository failing to answer it.
	messages    []string
	messagesErr error

	// mergeBase is the trailer's fork point; empty keeps the ref it was asked
	// about. onDefault is the branch-boundary answer and its error is ambiguous
	// evidence, never permission to review.
	mergeBase     string
	mergeBaseErr  error
	onDefault     bool
	defaultBranch string
	onDefaultErr  error

	// candidateCalls counts the one read of the worktree this run asked for.
	candidateCalls int

	// featurePaths and featureDiff are the whole feature candidate -its base
	// against the worktree- that a correction validates its merged coverage
	// against. Empty keeps the bytes Correction answers, which is the single-file
	// fixtures' shape.
	featurePaths []string
	featureDiff  string

	// corrections records the trees Correction was asked about: the delta's
	// predecessor and, on a correction, the feature's root base.
	corrections []string
	// correctionPaths is the path set a Correction answers for one named tree. A
	// correction reads its delta from the predecessor's tree and the feature's
	// root range from the feature's base, and a test needs those two answers to
	// differ. A tree with no entry keeps the single-candidate fixture's changed.
	correctionPaths map[string][]string
	// correctionErr fails Correction for one named tree only, so a test can
	// make the root-range read fail while the delta read succeeds.
	correctionErr map[string]error
	// onCorrection changes the fake worktree after the correction delta is read,
	// exposing any caller that asks for the tree in a second read.
	onCorrection func()

	// run is the directory this run owns for the reviewer: the candidate inside it
	// and the rule that confines the model beside it. archived is the tree it
	// froze and discarded records the cleanup, so a test can say the snapshot did
	// not outlive the run.
	run          string
	candidateDir string
	archiveErr   error
	archived     []string
	discarded    []string
	// discardErr is the cleanup failure Discard answers: a stopped reviewer
	// still holding handles is the failure the run must name, not swallow.
	discardErr error
	// swept is what SweepStaleCandidates answers: the stale leftovers the
	// fake cleaned before freezing, so a test can say what the run named.
	// sweptCalls counts the sweeps and sweptCallsAtFreeze records how many
	// had happened when ArchiveRun froze: the sweep belongs before the
	// freeze, once per run.
	swept              []string
	sweptCalls         int
	sweptCallsAtFreeze int

	// snapshotMoved flips the identity SnapshotDigest answers from frozen to
	// moved: a test sets it from a hook (the shell's, or the verdict store's
	// afterWrite) when its scenario moves the candidate, never by counting
	// calls - a per-call script's index is scheduling, and under -race the
	// boundary a digest lands on moves with it. snapshotFailNow makes the
	// reader fail from that moment on, the same state trick for an unreadable
	// candidate. snapshotCalls and snapshotDirs only record what was asked,
	// on the goroutine that runs the verb: no shell goroutine reads them.
	snapshotDigest  string
	snapshotMoved   bool
	snapshotErr     error
	snapshotFailNow bool
	snapshotCalls   int
	snapshotDirs    []string

	// resolved answers Resolve per spelling: a test maps the refs it cares
	// about (a branch, a short sha) to the full commit git would name. A
	// spelling with no entry resolves to itself, except HEAD, which names
	// headCommit: the fake repository's HEAD exists in every seed, and a
	// test that needs it gone says so in unresolved.
	resolved map[string]string
	// unresolved is the spellings Resolve refuses, the way git refuses a
	// ref that names no commit.
	unresolved map[string]bool
	// commitsByTree answers CommitWithTree per tree: the commit that landed
	// those bytes. A tree with no entry carries no commit, which is the
	// answer history gives for bytes that never landed.
	commitsByTree map[string]string
	// commitTrees records every tree CommitWithTree was asked about.
	commitTrees []string
	// resolvedAsks records every spelling Resolve was asked about.
	resolvedAsks []string
	// parents answers Parent per commit: its parent, or an error when the
	// commit is in unreadableParents, or the root answer when it is in
	// roots. A commit in none of them is unreadable to git too.
	parents           map[string]string
	roots             map[string]bool
	unreadableParents map[string]bool
	parentAsks        []string
	// refs is the set of spellings that name an existing ref (a branch,
	// tag or remote-tracking ref) in this fake repository.
	refs map[string]bool
	// emptyTreeAns is what EmptyTree answers; empty keeps the app's
	// empty-tree constant, the way a sha1 repository answers.
	emptyTreeAns string
}

// headCommit is the commit HEAD names in the fake repository: what a run
// sealed against the spelling "HEAD" stores once the base is resolved at
// seal time (0488).
var headCommit = strings.Repeat("e5", 20)

// emptyTreeSHA256 is this repository's empty tree under the sha256 object
// format: the placeholder spelling a sha256 project stamps (0487), which
// seals as-is like the sha1 one.
const emptyTreeSHA256 = "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321"

// frozenSnapshot is the content identity the fake frozen candidate answers
// before anything moves it, and movedFrozenSnapshot is the identity it answers
// after a reviewer changed its bytes: two digests, so a moved tree is a
// different answer and not an empty one.
var (
	frozenSnapshot       = strings.Repeat("a", 64)
	movedFrozenSnapshot  = strings.Repeat("b", 64)
	forgedFrozenSnapshot = strings.Repeat("f", 64)
)

func (g *fakeGit) TreeHash(root string) (string, error) {
	if g.err != nil {
		return "", g.err
	}
	return g.tree, nil
}

// Candidate is the one read: it records every call, because "the verb reads the
// worktree once" is the property this port exists for.
func (g *fakeGit) Candidate(root, base string) (string, []string, string, error) {
	g.candidateCalls++
	g.bases = append(g.bases, base)
	if g.err != nil {
		return "", nil, "", g.err
	}
	if g.candidateErr != nil {
		return "", nil, "", g.candidateErr
	}
	if len(g.featurePaths) > 0 {
		return g.tree, g.featurePaths, g.featureDiff, nil
	}
	return g.tree, g.changed, g.diff, nil
}

// Correction answers the delta against the tree a correction names: the fake has
// one candidate, so it reports the same bytes and records the tree it was asked
// about, which is what a test asserts.
func (g *fakeGit) Correction(root, tree string) (string, []string, string, error) {
	g.corrections = append(g.corrections, tree)
	if g.err != nil {
		return "", nil, "", g.err
	}
	if err := g.correctionErr[strings.TrimSpace(tree)]; err != nil {
		return "", nil, "", err
	}
	candidateTree := g.tree
	if g.onCorrection != nil {
		g.onCorrection()
	}
	paths, ok := g.correctionPaths[strings.TrimSpace(tree)]
	if !ok {
		paths = g.changed
	}
	return candidateTree, paths, g.diff, nil
}

func (g *fakeGit) Ignored(root, path string) (bool, error) {
	g.ignoredAs = append(g.ignoredAs, path)
	if g.ignoredErr != nil {
		return false, g.ignoredErr
	}
	return g.ignored, nil
}

// blobs answers BlobHash per path. A path with no entry produces no error and an
// empty receipt, which is the "file is not here" answer, not a git failure.
func (g *fakeGit) BlobHash(root, path string) (string, error) {
	if g.blobErr != nil {
		return "", g.blobErr
	}
	return g.blobs[path], nil
}

// Messages answers the commits the candidate carries. The trailer lane is the
// only caller; a project that seeds nothing keeps the vision it always had.
func (g *fakeGit) Messages(root, base string) ([]string, error) {
	if g.messagesErr != nil {
		return nil, g.messagesErr
	}
	return g.messages, nil
}

func (g *fakeGit) MergeBase(root, ref string) (string, error) {
	if g.mergeBaseErr != nil {
		return "", g.mergeBaseErr
	}
	if g.mergeBase != "" {
		return g.mergeBase, nil
	}
	return ref, nil
}

func (g *fakeGit) OnDefaultBranch(root, base string) (string, bool, error) {
	if g.onDefaultErr != nil {
		return "", false, g.onDefaultErr
	}
	return g.defaultBranch, g.onDefault, nil
}

// ArchiveRun freezes the tree the verdict will name into a directory this run
// owns, with the candidate inside it. A fake failure lets a test say what happens
// when the reviewer cannot be given a candidate at all.
func (g *fakeGit) ArchiveRun(root, tree string) (string, string, error) {
	g.archived = append(g.archived, tree)
	g.sweptCallsAtFreeze = g.sweptCalls
	if g.archiveErr != nil {
		return "", "", g.archiveErr
	}
	// A second freeze in one run is a different directory: the lane's
	// candidate for its reviewer and the checks' own candidate must never
	// be the same path, or no test can tell them apart.
	candidate := g.candidateDir
	if len(g.archived) > 1 {
		candidate += "-checks"
	}
	return g.run, candidate, nil
}

func (g *fakeGit) ArchiveScratch(root, tree string) (string, string, error) {
	return g.ArchiveRun(root, tree)
}

func (g *fakeGit) Discard(dir string) error {
	g.discarded = append(g.discarded, dir)
	return g.discardErr
}

// SweepStaleCandidates answers the stale leftovers this fake cleaned before
// freezing, the way the real sweep answers the paths it removed.
func (g *fakeGit) SweepStaleCandidates() []string {
	g.sweptCalls++
	return g.swept
}

// SnapshotDigest answers the content identity of the frozen candidate, the way
// the managed verifier's snapshot reader answers it from disk: the same
// directory answers the same digest until a test moves it. The answer is a
// function of state (moved, failing), never of call number: the verb measures
// on its own goroutine, but how many measurements precede a boundary is not a
// fact a test may count on when rounds pay concurrently.
func (g *fakeGit) SnapshotDigest(dir string) (string, error) {
	g.snapshotCalls++
	g.snapshotDirs = append(g.snapshotDirs, dir)
	if g.snapshotFailNow && g.snapshotErr != nil {
		return "", g.snapshotErr
	}
	if g.snapshotMoved {
		return movedFrozenSnapshot, nil
	}
	if g.snapshotDigest != "" {
		return g.snapshotDigest, nil
	}
	return frozenSnapshot, nil
}

// Resolve names the commit a spelling points at, the way git resolves it:
// a mapped ref answers its full commit, HEAD answers this repository's HEAD,
// a spelling in unresolved names no commit, and any other spelling answers
// itself - the fixtures' full and short shas already name their commit here.
func (g *fakeGit) Resolve(root, ref string) (string, error) {
	g.resolvedAsks = append(g.resolvedAsks, ref)
	if g.unresolved[ref] {
		return "", fmt.Errorf("unknown revision %s", ref)
	}
	if sha, ok := g.resolved[ref]; ok {
		return sha, nil
	}
	if ref == "HEAD" {
		return headCommit, nil
	}
	return ref, nil
}

// IsEmptyTree reports whether a spelling is this repository's empty tree in
// either object format, the way gitx answers it for a placeholder base.
func (g *fakeGit) IsEmptyTree(root, base string) bool {
	trimmed := strings.TrimSpace(base)
	return trimmed == review.EmptyTree || trimmed == emptyTreeSHA256
}

// fakeHost is the Host port: the model the session says it is using, or none,
// and the catalog it serves, or none.
type fakeHost struct {
	model string
	asked bool
	dir   string

	models  []string
	known   bool
	catalog bool
	calls   int
}

func (h *fakeHost) Model(dir string) string {
	h.asked = true
	h.dir = dir
	return h.model
}

func (h *fakeHost) Models(dir string) ([]string, bool) {
	h.catalog = true
	h.calls++
	h.dir = dir
	return h.models, h.known
}

// fakeShell is the Shell port for --exec.
//
// The units of one round are paid at the same time (T2), so this double is
// guarded: every field it records is written under mu, and a test reads them
// after the run returned.
type fakeShell struct {
	mu sync.Mutex

	output   string
	stderr   string
	exitCode int
	timedOut bool
	err      error

	asked   bool
	command string
	timeout int
	// commands is every command that ran: one per unit of every round.
	commands []string
	// dirs is where each of those commands ran, in the same order: the checks run
	// in the candidate, and a test that cannot see the directory cannot say so.
	dirs []string

	// script is one answer per call: it is how a test makes the second group
	// fail after the first one answered. Without it every call gets the answer
	// above. The units of one round run at the same time, so an answer is paired
	// with the call it answers by what both name - see takeLocked - and a test
	// that needs a named lens to answer or fail says so in perLens.
	script []fakeAnswer
	// taken is what the script already answered, used is what each lens already
	// answered, and scriptLen is the list those marks belong to: a test that
	// replaces the list starts a new pairing.
	taken     map[int]bool
	used      map[string]map[int]bool
	scriptLen int

	// perLens answers each call by the lens the prompt asks about. A round's
	// calls run at the same time, so list order would answer a different lens on
	// every run; a table keyed by the question is what makes the test say which
	// lens failed.
	perLens map[string]fakeAnswer

	// after runs once per call, after the answer: it is how a test makes the
	// reviewer change the worktree it was asked to judge.
	after func()

	// input is the prompt the reviewer was given, once --exec delivers one.
	input string

	// quote is how this fake spells one path for the shell; nil keeps the path.
	quote func(string) string
}

// fakeAnswer is one call's result in a scripted shell.
type fakeAnswer struct {
	output   string
	stderr   string
	exitCode int
	timedOut bool
	err      error
}

func (s *fakeShell) Run(dir, command string, timeoutSeconds int) (string, string, int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.answerLocked("", dir, command, timeoutSeconds)
}

// answerLocked is one call with mu held: it picks the answer and records the
// call, so two calls of a round cannot interleave their bookkeeping.
func (s *fakeShell) answerLocked(input, dir, command string, timeoutSeconds int) (string, string, int, bool, error) {
	answer := fakeAnswer{output: s.output, stderr: s.stderr, exitCode: s.exitCode, timedOut: s.timedOut, err: s.err}
	if len(s.script) > 0 {
		// The last answer repeats: a test says how the first groups behave and
		// lets the rest keep the same shape.
		answer = s.script[s.takeLocked(input)]
	}
	if s.perLens != nil {
		if lens := lensAsked(input); lens != "" {
			if scripted, ok := s.perLens[lens]; ok {
				answer = scripted
			}
		}
	}

	s.asked = true
	s.command = command
	s.timeout = timeoutSeconds
	s.commands = append(s.commands, command)
	s.dirs = append(s.dirs, dir)
	if s.after != nil {
		s.after()
	}
	return answer.output, answer.stderr, answer.exitCode, answer.timedOut, answer.err
}

// Quote spells a path the way the fake shell wants it; nil is the path itself.
func (s *fakeShell) Quote(path string) string {
	if s.quote != nil {
		return s.quote(path)
	}
	return path
}

func (s *fakeShell) RunInput(dir, command, input string, timeoutSeconds int) (string, string, int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.input = input
	return s.answerLocked(input, dir, command, timeoutSeconds)
}

// lensAsked reads the lens a prompt asks about, from the lenses section the
// builder writes ("## The lenses of this tree" followed by "### <name>"). The
// shared header is lens-neutral so provider prefix caching can reuse it. A
// prompt that asks about no lens or about several answers "", because the call
// is not one unit of one lens.
func lensAsked(input string) string {
	const marker = "## The lenses of this tree\n"
	start := strings.Index(input, marker)
	if start < 0 {
		return ""
	}
	rest := input[start+len(marker):]
	var lenses []string
	for _, line := range strings.Split(rest, "\n") {
		if strings.HasPrefix(line, "### ") {
			lenses = append(lenses, strings.TrimSpace(strings.TrimPrefix(line, "### ")))
		}
	}
	if len(lenses) != 1 {
		return ""
	}
	return lenses[0]
}

// takeLocked is the script entry one call gets. A round's calls run at the same
// time, so "the third call" is not an order a concurrent run can promise. What a
// call does promise is its question: the prompt names the lens it asks about and
// the changed paths it carries, and a scripted answer that names the same lens or
// the same part was written for it. An answer that names neither -a failure, a
// sentence- is the next one in the file, which is what a test writing the list
// means by "and then it broke".
func (s *fakeShell) takeLocked(input string) int {
	if s.scriptLen != len(s.script) {
		s.scriptLen = len(s.script)
		s.taken = map[int]bool{}
		s.used = map[string]map[int]bool{}
	}

	// A call with no question is a check, which the run starts itself: there the
	// list is an order, and the next answer is the next one.
	lenses, paths := askedBy(input)
	if len(lenses) == 0 {
		return s.consume()
	}
	lens := lenses[0]

	// The answer a lens has not given yet, of the ones that name it: the same
	// changed paths win over the lens alone, so two parts of one lens do not take
	// each other's answer. An answer naming two lenses answers each of them once,
	// which is how a group answer written once serves both.
	best, bestScore := -1, 0
	for i, scripted := range s.script {
		if s.used[lens][i] {
			continue
		}
		if score := matchScore(lens, paths, scripted.output); score > bestScore {
			best, bestScore = i, score
		}
	}
	if best >= 0 {
		s.taken[best] = true
		if s.used[lens] == nil {
			s.used[lens] = map[int]bool{}
		}
		s.used[lens][best] = true
		return best
	}

	// Nothing left that names this lens: the answer is a failure or a sentence,
	// and it is the next one in the list.
	return s.consume()
}

// consume is the next answer of the list no call was given yet, and the last one
// once they were all handed out -the repeat the list always promised.
func (s *fakeShell) consume() int {
	for i := range s.script {
		if !s.taken[i] {
			s.taken[i] = true
			return i
		}
	}
	return len(s.script) - 1
}

// matchScore says how well one scripted answer fits one call: three when it names
// the lens and the same changed paths, two when it names the lens alone, and zero
// when it does not name the lens. A failure or a sentence names nothing, and is
// paired by position.
func matchScore(lens string, paths []string, output string) int {
	answerLenses, answerPaths := namedBy(output)
	if !slices.Contains(answerLenses, lens) {
		return 0
	}
	if len(answerPaths) > 0 && sameSet(answerPaths, paths) {
		return 3
	}
	return 2
}

// askedBy is the question a prompt asks: the lens of its header and the paths of
// its changed-paths section.
func askedBy(input string) (lenses, paths []string) {
	if lens := lensAsked(input); lens != "" {
		lenses = []string{lens}
	}

	inPaths := false
	for _, line := range strings.Split(input, "\n") {
		if strings.HasPrefix(line, "## The changed paths") {
			inPaths = true
			continue
		}
		if !inPaths {
			continue
		}
		if strings.HasPrefix(line, "## ") {
			break
		}
		if path, ok := strings.CutPrefix(line, "- "); ok {
			paths = append(paths, strings.TrimSpace(path))
		}
	}
	return lenses, paths
}

// namedBy is what one answer declares: the lenses of its rows and the paths of
// its inspection. An answer that is not the JSON the prompt asks for names
// nothing, and is paired by position.
func namedBy(output string) (lenses, paths []string) {
	var parsed struct {
		Findings []struct {
			Lens string `json:"lens"`
		} `json:"findings"`
		Passes []struct {
			Lens string `json:"lens"`
		} `json:"passes"`
		Inspection *struct {
			Paths []string `json:"paths"`
		} `json:"inspection"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &parsed); err != nil {
		return nil, nil
	}

	names := make([]string, 0, len(parsed.Findings)+len(parsed.Passes))
	for _, row := range parsed.Findings {
		if !slices.Contains(names, row.Lens) {
			names = append(names, row.Lens)
		}
	}
	for _, row := range parsed.Passes {
		if !slices.Contains(names, row.Lens) {
			names = append(names, row.Lens)
		}
	}
	if parsed.Inspection != nil {
		paths = parsed.Inspection.Paths
	}
	return names, paths
}

// sameSet reports whether two path lists name the same paths, in any order.
func sameSet(one, other []string) bool {
	if len(one) != len(other) {
		return false
	}
	for _, path := range one {
		if !slices.Contains(other, path) {
			return false
		}
	}
	return true
}

// project is one run's wiring: an in-memory project, and the fakes behind it.
type project struct {
	files  *fakeFiles
	git    *fakeGit
	shell  *fakeShell
	lenses *fakeLenses
	host   *fakeHost
}

// newProject seeds a project with a brief and one changed file.
func newProject() *project {
	run := filepath.Join(filepath.FromSlash("C:/temp"), "odachi-review-test")
	return &project{
		files: newFakeFiles(map[string]string{"brief.md": brief}),
		git: &fakeGit{
			tree:           currentTree,
			changed:        []string{"a.go"},
			diff:           diff,
			run:            run,
			candidateDir:   filepath.Join(run, "candidate"),
			snapshotDigest: frozenSnapshot,
		},
		shell: &fakeShell{},
		host:  &fakeHost{},
	}
}

// TestEachModelRunsItsOwnReviewer: two lenses, two models, two runs, and one
// verdict that says who judged what. The cheap model carries the cheap lens and
// the sharp one only runs where the human put it.
func TestEachModelRunsItsOwnReviewer(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{
		Exec:       "revisor --model {model}",
		Lens:       "reliability,risk",
		Because:    "the test splits the run by model",
		LensModels: map[string]string{"risk": "sharp/model"},
	})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	if len(p.shell.commands) != 2 {
		t.Fatalf("commands = %v, want one run per model", p.shell.commands)
	}
	ran := strings.Join(p.shell.commands, " | ")
	if !strings.Contains(ran, "host/default") || !strings.Contains(ran, "sharp/model") {
		t.Errorf("commands = %v, want one run on each model", p.shell.commands)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Models["risk"] != "sharp/model" || stored.Models["reliability"] != "host/default" {
		t.Errorf("models = %v, want each lens with the model that judged it", stored.Models)
	}
	if stored.Model != "" {
		t.Errorf("Model = %q, want empty when two models judged the tree", stored.Model)
	}
	if !slices.Contains(stored.Lenses, "risk") || !slices.Contains(stored.Lenses, "reliability") {
		t.Errorf("lenses = %v, want both", stored.Lenses)
	}
}

// TestTheSameModelIsOneRun: a lens assigned to the model the session already uses
// is not a second group. Two groups would be two calls paid for one answer.
// TestOneRunPerLens: two lenses on the same model are two paid runs, not one.
// Each one gets its own prompt and its own deadline, so a model that reasons past
// the clock on one lens does not take the other with it. The models map still
// names the model that judged each lens.
func TestOneRunPerLens(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{
		Exec:       "revisor --model {model}",
		Lens:       "reliability,risk",
		Because:    "the test splits the run by lens",
		LensModels: map[string]string{"risk": "host/default"},
	})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 2 {
		t.Fatalf("commands = %v, want one run per lens", p.shell.commands)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if stored.Models["risk"] != "host/default" || stored.Models["reliability"] != "host/default" {
		t.Errorf("models = %v, want both lenses on the model that judged them", stored.Models)
	}
}

// TestAFailedGroupKeepsTheAnswerThatLanded: two models, two groups, one fails.
// The answer that was paid for is on disk; the run says how many lenses of how
// many landed and which one is still owed. The answers are keyed by lens, not by
// call order: the two calls run at the same time, and which one enters the shell
// first is not a fact a run promises.
func TestAFailedGroupKeepsTheAnswerThatLanded(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.perLens = map[string]fakeAnswer{
		"risk":        {output: `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`},
		"reliability": {output: "boom: the model did not answer", exitCode: 1},
	}

	result := p.run(review.Options{
		Exec:       "revisor --model {model}",
		Lens:       "risk",
		Because:    "the test asks for a wider scope",
		LensModels: map[string]string{"risk": "sharp/model"},
	})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 2 {
		t.Fatalf("commands = %v, want the two groups", p.shell.commands)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the answer that landed was not stored: %v", err)
	}
	if !slices.Contains(stored.Lenses, "risk") {
		t.Errorf("lenses = %v, want the lens whose reviewer answered", stored.Lenses)
	}
	if slices.Contains(stored.Lenses, "reliability") {
		t.Errorf("lenses = %v, want no lens the failed reviewer never answered", stored.Lenses)
	}
	if !strings.Contains(result.Message, "saved 1 of 2") {
		t.Errorf("message = %q, want how many lenses of how many landed", result.Message)
	}
	if !strings.Contains(result.Message, "missing reliability") {
		t.Errorf("message = %q, want the lens still owed named", result.Message)
	}
	if !strings.Contains(result.Output, "boom") {
		t.Errorf("output = %q, want the reviewer's own words", result.Output)
	}
	if want := domainreview.Dir + "/" + currentTree + ".json"; !slices.Contains(result.Files, want) {
		t.Errorf("files = %v, want the verdict that landed %q", result.Files, want)
	}
}

// TestAReviewerThatMovesTheTreeCannotSplitTheAnswer: the prompt named one
// candidate and every group's answer belongs to those bytes. A reviewer that
// edits the worktree must not move where the answer is filed: what landed before
// the move was detected stays under the named tree, and the group still in the
// loop is not filed under the tree the reviewer left.
func TestAReviewerThatMovesTheTreeCannotSplitTheAnswer(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.script = []fakeAnswer{{output: `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`}, {output: `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`}}
	calls := 0
	p.shell.after = func() {
		// The second reviewer edits the worktree: from here on, the tree holds
		// bytes the prompt never described.
		calls++
		if calls == 2 {
			p.git.tree = otherTree
		}
	}

	p.run(review.Options{
		Exec:       "revisor --model {model}",
		Lens:       "risk",
		Because:    "the test asks for a wider scope",
		LensModels: map[string]string{"risk": "sharp/model"},
	})

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the answer was not filed under the tree the prompt named: %v", err)
	}
	if !slices.Contains(stored.Lenses, "risk") {
		t.Errorf("lenses = %v, want the group stored before the move was detected", stored.Lenses)
	}
	if slices.Contains(stored.Lenses, "reliability") {
		t.Errorf("lenses = %v, want no group stored after the move was detected", stored.Lenses)
	}
	if _, ok := p.files.files[storePath(otherTree)]; ok {
		t.Fatalf("the answer was refiled under the tree the reviewer left")
	}
}

// TestAReviewerThatMovesTheTreeStopsTheRun: the answer stays under the tree it
// judged, but the run cannot call the tree reviewed: the bytes in it now are not
// the ones the verdict describes. It stops at the first unit the move touches,
// names both trees, and says where the answer lives.
func TestAReviewerThatMovesTheTreeStopsTheRun(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.script = []fakeAnswer{{output: `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`}, {output: `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`}}
	calls := 0
	p.shell.after = func() {
		calls++
		if calls == 2 {
			p.git.tree = otherTree
		}
	}

	result := p.run(review.Options{
		Exec:       "revisor --model {model}",
		Lens:       "risk",
		Because:    "the test asks for a wider scope",
		LensModels: map[string]string{"risk": "sharp/model"},
	})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a tree the verdict does not describe (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "changed the worktree") {
		t.Errorf("message = %q, want it to say the reviewer moved the tree", result.Message)
	}
	if !strings.Contains(result.Message, otherTree) {
		t.Errorf("message = %q, want the tree the worktree holds now", result.Message)
	}
	if !strings.Contains(result.Message, "1 of 2 lenses") {
		t.Errorf("message = %q, want the answers that landed counted", result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the answer that landed does not parse: %v", err)
	}
	if len(stored.Lenses) != 1 {
		t.Errorf("lenses = %v, want only the group stored before the move was detected", stored.Lenses)
	}
	if want := domainreview.Dir + "/" + currentTree + ".json"; !slices.Contains(result.Files, want) {
		t.Errorf("files = %v, want the file the answer lives in %q", result.Files, want)
	}
	if _, ok := p.files.files[storePath(otherTree)]; ok {
		t.Fatalf("the answer was refiled under the tree the reviewer left")
	}
}

// TestExecOnADocumentsOnlyChangeSaysNothingIsDue: a candidate with no lens asks
// for no reviewer, and the message must not claim a verdict exists: the store has
// none, and a lie sends the human looking for a file nobody wrote.
func TestExecOnADocumentsOnlyChangeSaysNothingIsDue(t *testing.T) {
	p := newProject()
	p.git.changed = []string{"README.md"}
	p.git.diff = "diff --git a/README.md b/README.md\n--- a/README.md\n+++ b/README.md\n@@ -1 +1 @@\n-viejo\n+nuevo\n"

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a change with nothing to review (%s)", result.Code, result.Message)
	}
	if strings.Contains(result.Message, "already has a verdict") {
		t.Errorf("message = %q, want no claim that a verdict exists", result.Message)
	}
	if !strings.Contains(result.Message, "asks for no lens") || !strings.Contains(result.Message, "documents only") {
		t.Errorf("message = %q, want the reason and no lens due", result.Message)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "--lens all") {
		t.Errorf("lines = %v, want the command that asks anyway", result.Lines)
	}
	if p.shell.asked {
		t.Error("a reviewer ran for a change with no lens")
	}
	if writes := p.verdictWrites(); len(writes) != 0 {
		t.Fatalf("writes = %v, want none", writes)
	}
}

// TestAMergedVerdictNamesEachReviewerOnce: the reviewer field is one string, and
// every correction used to append itself to it, so a verdict that had two judges
// read as six -two draws per lens and a correction each adding a name again-
// (0284). Each author is named once, in the order it first appeared.
func TestAMergedVerdictNamesEachReviewerOnce(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"reviewer":"first","findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"risk"}]}`

	seed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first + second",
		Lenses:   []string{"reliability"},
		Passes:   []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: "reliability"}},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(seed)

	result := p.run(review.Options{Exec: "revisor --model {model}", Lens: "risk", Because: "the test asks for a wider scope"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the completed verdict does not parse: %v", err)
	}
	if stored.Reviewer != "first + second" {
		t.Errorf("reviewer = %q, want each author named once", stored.Reviewer)
	}
}

// TestAMergedVerdictKeepsTheReviewerOnlyOneSideNames: deduping is not dropping. A
// correction that ran with a different command adds its author, and the order is
// the order they appeared in.
func TestAMergedVerdictKeepsTheReviewerOnlyOneSideNames(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"reviewer":"second","findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"risk"}]}`

	seed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"reliability"},
		Passes:   []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: "reliability"}},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(seed)

	result := p.run(review.Options{Exec: "revisor --model {model}", Lens: "risk", Because: "the test asks for a wider scope"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the completed verdict does not parse: %v", err)
	}
	if stored.Reviewer != "first + second" {
		t.Errorf("reviewer = %q, want both authors, in the order they appeared", stored.Reviewer)
	}
}

// TestAMergedVerdictKeepsTheClaimItsPartsCarry: a completion is a second seal, and
// the claim the first part made is evidence about that reviewer. The merged record
// keeps it instead of overwriting it with silence (0286).
func TestAMergedVerdictKeepsTheClaimItsPartsCarry(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"risk"}]}`

	seed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		At:       "2026-10-21T00:00:00Z",
		Lenses:   []string{"reliability"},
		Passes:   []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: "reliability"}},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(seed)

	if result := p.run(review.Options{Exec: "revisor --model {model}", Lens: "risk", Because: "the test asks for a wider scope"}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the completed verdict does not parse: %v", err)
	}
	if stored.DeclaredAt != "2026-10-21T00:00:00Z" {
		t.Errorf("DeclaredAt = %q, want the claim the first part made", stored.DeclaredAt)
	}
}

// TestASecondRunCompletesTheVerdict: the store grows by lens. A run that finds a
// verdict covering reliability judges risk and adds it, keeping the rows it did
// not pay for again.
func TestASecondRunCompletesTheVerdict(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"risk"}]}`

	first, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"reliability"},
		Passes:   []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: "reliability"}},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(first)

	result := p.run(review.Options{Exec: "revisor --model {model}", Lens: "risk", Because: "the test asks for a wider scope"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "2 of 2 lenses") {
		t.Errorf("message = %q, want the completed count: the run says how many lenses the verdict holds", result.Message)
	}
	if len(p.shell.commands) != 1 {
		t.Fatalf("commands = %v, want only the lens the verdict still owed", p.shell.commands)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the completed verdict does not parse: %v", err)
	}
	if !slices.Contains(stored.Lenses, "reliability") || !slices.Contains(stored.Lenses, "risk") {
		t.Fatalf("lenses = %v, want the old answer and the new one", stored.Lenses)
	}
	var kept bool
	for _, pass := range stored.Passes {
		if pass.Lens == "reliability" && pass.Path == "a.go" {
			kept = true
		}
	}
	if !kept {
		t.Errorf("the second run dropped the rows the first one paid for: %v", stored.Passes)
	}
	if !strings.Contains(stored.Reviewer, "first") {
		t.Errorf("reviewer = %q, want the earlier reviewer named", stored.Reviewer)
	}
	if stored.Verdict == "" {
		t.Errorf("the completed verdict has no derived verdict field: %+v", stored)
	}
}

// TestATopUpKeepsTheBaseTheVerdictJudged: a verdict finished in two runs must be
// clovable. The first run judges from the base the human named; the run that pays
// the missing lens carries no --base, and writing the default's name HEAD is true
// only until the close commit moves it -then the gate cannot match the verdict to
// the document's base. The top-up reads the diff the verdict already judged and
// keeps that base.
func TestATopUpKeepsTheBaseTheVerdictJudged(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"risk"}]}`

	const judged = "d3907e84d9ff1b5c8ccc81934e94602e52cc2ee6"
	first, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"reliability"},
		Passes:   []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: "reliability"}},
	}, currentTree, judged, now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(first)

	result := p.run(review.Options{Exec: "revisor --model {model}", Lens: "risk", Base: "HEAD", Because: "the test asks for a wider scope"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the completed verdict does not parse: %v", err)
	}
	if stored.Base != judged {
		t.Fatalf("base = %q, want %q: the top-up wrote the name it was given instead of the base the verdict judged", stored.Base, judged)
	}
	if !slices.Contains(p.git.bases, judged) {
		t.Errorf("candidate reads = %v, want the diff read against %q", p.git.bases, judged)
	}
}

// TestASecondGroupCannotRideOnTheFirstDeclaration: the store lends a verdict its
// rows, never its declaration. A second lens group inherits the first group's
// inspection the moment the merge runs, so checking the merged verdict would let
// an answer that declares nothing be sealed under somebody else's reading. The
// answer is judged first, and a group that says nothing is refused.
func TestASecondGroupCannotRideOnTheFirstDeclaration(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"risk"}]}`

	first, err := domainreview.Seal(domainreview.Verdict{
		Reviewer:   "first",
		Lenses:     []string{"reliability"},
		Inspection: &domainreview.Inspection{Status: domainreview.InspectionCompleted, Paths: []string{"a.go"}},
		Passes:     []domainreview.Pass{{Path: "a.go", Blob: gitBlob, Lens: "reliability"}},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(first)

	result := p.run(review.Options{Exec: "revisor --model {model}", Lens: "risk", Because: "the test asks for a wider scope"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1: the second answer declared nothing (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "inspection") {
		t.Errorf("message = %q, want the field the answer is missing", result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the seeded verdict no longer parses: %v", err)
	}
	if slices.Contains(stored.Lenses, "risk") {
		t.Errorf("lenses = %v: an answer that declared nothing was sealed", stored.Lenses)
	}
}

// TestAPartialRunStillStores: coverage is asked about the lenses this run
// claimed, not about the tree. A sensitive candidate asks for four lenses, and
// when two models split them the first group's answer - complete for the two
// lenses it was asked - is stored before the second group even starts. Refusing
// it for the rows the other model owns would make the split impossible and throw
// away an answer that was already paid for.
func TestAPartialRunStillStores(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"auth/login.go"}
	p.git.diff = "diff --git a/auth/login.go b/auth/login.go\n--- a/auth/login.go\n+++ b/auth/login.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"auth/login.go": gitBlob}
	p.shell.script = []fakeAnswer{
		{output: `{"findings":[],"inspection":{"status":"completed","paths":["auth/login.go"]},"passes":[{"path":"auth/login.go","lens":"risk"},{"path":"auth/login.go","lens":"readability"}]}`},
		{output: `{"findings":[],"inspection":{"status":"completed","paths":["auth/login.go"]},"passes":[{"path":"auth/login.go","lens":"reliability"},{"path":"auth/login.go","lens":"resilience"}]}`},
	}

	result := p.run(review.Options{
		Exec:       "revisor --model {model}",
		LensModels: map[string]string{"risk": "sharp/model", "readability": "sharp/model"},
	})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if len(stored.Lenses) != 4 {
		t.Errorf("lenses = %v, want the answer of each group", stored.Lenses)
	}
}

// TestAFullAnswerThatCoversEverythingIsUntouched: the command gains a promise,
// not a line. An answer with one row per file and lens stores exactly as before,
// and the human hears the same message.
func TestAFullAnswerThatCoversEverythingIsUntouched(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}]}`

	result := p.run(review.Options{Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	for _, line := range result.Lines {
		if strings.Contains(line, "rows missing") || strings.Contains(line, "does not cover") {
			t.Errorf("a complete answer gained a refusal line: %q", line)
		}
	}
	if _, ok := p.files.files[storePath(currentTree)]; !ok {
		t.Fatal("a complete answer was not stored")
	}
}

// TestARunDoesNotAnswerTheSameLensTwice: a verdict that already covers what the
// evidence asks for is not rewritten, and no reviewer is started.
func TestARunDoesNotAnswerTheSameLensTwice(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"

	stored, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"reliability"},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(stored)

	result := p.run(review.Options{Exec: "revisor --model {model}"})
	if result.Code == review.CodeOK {
		t.Fatalf("the run rewrote a verdict that already answered its lens: %s", result.Message)
	}
	if !strings.Contains(result.Message, "already has a verdict") {
		t.Errorf("message = %q, want the tree said answered, which is true here", result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the reviewer ran for a lens that was already answered: %v", p.shell.commands)
	}
}

// --show names the model that will judge each lens before anything runs: that is
// the plan the human pays for. A lens with no assignment says so instead of
// pretending the tool chooses.
func TestShowNamesTheModelOfEachLens(t *testing.T) {
	p := newProject()

	got := p.run(review.Options{Show: true, LensModels: map[string]string{"reliability": "cheap/model"}})

	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "model reliability: cheap/model") {
		t.Errorf("--show does not name the assigned model:\n%s", lines)
	}
	if strings.Contains(lines, "model reliability: the reviewer command decides") {
		t.Errorf("--show ignores the assignment:\n%s", lines)
	}
	// Only the lenses that will run are in the plan: a line for a lens the
	// evidence did not ask for would be a cost nobody approved.
	if strings.Contains(lines, "model risk:") {
		t.Errorf("--show plans a lens the candidate does not require:\n%s", lines)
	}
}

// TestShowCallsAPartialVerdictPartial: a verdict that answered one of the two
// lenses the tree requires is half an answer. --show says partial, counts what
// the file holds, and names the lens nobody judged, so the gate cannot be read as
// satisfied.
func TestShowCallsAPartialVerdictPartial(t *testing.T) {
	p := newProject()
	partial, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"risk"},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(partial)

	got := p.run(review.Options{Show: true, Lens: "risk"})

	if !strings.Contains(got.Message, "partial") {
		t.Errorf("message = %q, want it to call the verdict partial", got.Message)
	}
	if !strings.Contains(got.Message, "1 of 2 lenses") {
		t.Errorf("message = %q, want how much of the tree it covers", got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "missing lenses: reliability") {
		t.Errorf("--show does not name the lens nobody judged:\n%s", lines)
	}

	complete, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"risk", "reliability"},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the complete verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(complete)

	done := p.run(review.Options{Show: true, Lens: "risk"})
	if strings.Contains(done.Message, "partial") {
		t.Errorf("message = %q, want no partial for a verdict that answered both", done.Message)
	}
}

// run performs one `odachi review` with the fixed clock.
func (p *project) run(opts review.Options) review.Result {
	opts.Dir = dir
	opts.Store = store
	return p.runWith(opts)
}

// runWithoutStore is the same run in a folder that has no repository: the CLI
// leaves the store empty there, and the verb has to refuse it.
func (p *project) runWithoutStore(opts review.Options) review.Result {
	opts.Dir = dir
	opts.Store = ""
	return p.runWith(opts)
}

// runWith performs one run with the ports the project already holds and no lock:
// a test that is not about the lock leaves the guard nil.
func (p *project) runWith(opts review.Options) review.Result {
	return p.runWithLock(opts, nil)
}

// verdictWrites is what a run wrote that claims something. The store's own
// ignore file is plumbing, not an answer: --exec prepares the store before the
// reviewer starts, because the prompt names the tree the verdict will be filed
// under and creating that file changes the tree.
func (p *project) verdictWrites() []string {
	var claims []string
	runPrefix := filepath.ToSlash(p.git.run) + "/"
	for _, written := range p.files.written() {
		// The run's own directory is not the project: the rule that confines the
		// reviewer lives there and the run removes it with itself.
		if strings.HasPrefix(filepath.ToSlash(written), runPrefix) {
			continue
		}
		if strings.HasSuffix(filepath.ToSlash(written), ".gitignore") {
			continue
		}
		// The question a verdict answered is filed beside it (0088): it is the
		// record of what the reviewer was handed, not a claim about the tree.
		if strings.Contains(filepath.Base(written), ".prompt") {
			continue
		}
		claims = append(claims, written)
	}
	return claims
}

// storePath is where a verdict for one tree lives, in the spelling the app uses.
func storePath(tree string) string {
	return storeFile(domainreview.Dir + "/" + tree + ".json")
}

// storeFile is the absolute path of one entry of the clone's store.
func storeFile(rel string) string {
	return filepath.Join(store, filepath.FromSlash(rel))
}

// storeRel is the project-relative spelling of a store entry, the shape the
// messages use.
func storeRel(rel string) string {
	return relative(storeFile(rel))
}

// TestExecReadsTheAnswerFromTheVerdictFile: a command that names {verdict} writes
// its answer there, and odachi reads that file instead of stdout. A reviewer that
// prints a banner, a spinner or its own logs keeps its answer readable, which is
// the whole reason the token exists.
func TestExecReadsTheAnswerFromTheVerdictFile(t *testing.T) {
	p := newProject()
	answer := `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"verdict":"approved"}`
	// stdout is everything an agent CLI prints around the answer.
	p.shell.output = "> thinking...\n> tool call\n"
	p.shell.after = func() {
		path := verdictPathIn(t, p.shell.command)
		p.files.files[path] = []byte(answer)
	}

	result := p.run(review.Options{Exec: "agent --write {verdict} --model {model}", Model: "m/x"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (message %q, output %q)", result.Code, result.Message, result.Output)
	}
	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the answer was not stored as a verdict")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored answer does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Errorf("verdict = %q, want approved", parsed.Verdict)
	}
	if _, ok := p.files.files[storeFile(unitAnswerFile(t, "reliability"))]; ok {
		t.Error("the answer file was left in the store after it was read")
	}
}

// unitAnswerFile is where one unit of one lens leaves its answer.
func unitAnswerFile(t *testing.T, lens string) string {
	t.Helper()
	rel, err := domainreview.UnitAnswerPath(currentTree, []string{lens}, 0, 0)
	if err != nil {
		t.Fatalf("UnitAnswerPath(%s): %v", lens, err)
	}
	return rel
}

// TestExecRefusesAVerdictFileLeftEmpty: naming {verdict} is a promise to write
// there. An empty file is not an empty verdict, and stdout is not a fallback: a
// reviewer that answered somewhere else answered nowhere.
func TestExecRefusesAVerdictFileLeftEmpty(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "agent {verdict}"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked (message %q)", result.Code, result.Message)
	}
	for _, want := range []string{"{verdict}", unitAnswerFile(t, "reliability")} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("the message does not name %q: %q", want, result.Message)
		}
	}
	if _, ok := p.files.files[storePath(currentTree)]; ok {
		t.Error("an empty answer was stored as a verdict")
	}
}

// TestTheAnswerPathIsQuotedForTheShell: the app substitutes the path, so it asks
// the shell how to spell it. {prompt} is quoted inside the adapter for the same
// reason: a clone under a directory with a space is an ordinary Windows profile,
// and an unquoted redirect target ends at the space.
func TestTheAnswerPathIsQuotedForTheShell(t *testing.T) {
	p := newProject()
	p.shell.quote = func(path string) string { return "<" + path + ">" }
	p.shell.after = func() {
		path := verdictPathIn(t, p.shell.command)
		p.files.files[path] = []byte(`{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}],"verdict":"approved"}`)
	}

	result := p.run(review.Options{Exec: "agent --write {verdict}"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(p.shell.command, "<") || !strings.Contains(p.shell.command, ".json>") {
		t.Errorf("the command carries the path unquoted: %q", p.shell.command)
	}
}

// TestEachGroupGetsAFreshAnswerFile: a command that names {verdict} runs once per
// model group, and the file is emptied before each one. A second group that writes
// nothing must fail, not inherit the first group's answer: that is what the
// empty-before-run write is for.
func TestEachGroupGetsAFreshAnswerFile(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	answers := 0
	p.shell.after = func() {
		answers++
		if answers > 1 {
			return // the second group writes nothing
		}
		path := verdictPathIn(t, p.shell.command)
		p.files.files[path] = []byte(`{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"risk"}],"verdict":"approved"}`)
	}

	result := p.run(review.Options{
		Exec:       "agent --write {verdict} --model {model}",
		Lens:       "risk,reliability",
		Because:    "the test splits the run by model",
		LensModels: map[string]string{"reliability": "sharp/model"},
	})

	if result.Code == review.CodeOK {
		t.Fatalf("code = 0: the second group inherited the first answer (message %q)", result.Message)
	}
	if !strings.Contains(result.Message, "wrote nothing") {
		t.Errorf("the message does not name the empty answer: %q", result.Message)
	}
}

// verdictPathIn is the path a command names where the reviewer writes its answer.
func verdictPathIn(t *testing.T, command string) string {
	t.Helper()
	for _, word := range strings.Fields(command) {
		word = strings.Trim(word, `"'<>`)
		if strings.Contains(word, domainreview.AnswerDir) && strings.HasSuffix(word, ".json") {
			return word
		}
	}
	t.Fatalf("the command names no {verdict} path: %q", command)
	return ""
}

// TestPromptCarriesTheCandidate: with no flags the verb prints the review prompt,
// built from the brief and the diff, and stores nothing.
func TestPromptCarriesTheCandidate(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"reservar turnos", "-viejo", "+nuevo", "a.go", currentTree, "When in doubt, say nothing"} {
		if !strings.Contains(result.Prompt, want) {
			t.Errorf("the prompt does not contain %q", want)
		}
	}
	if result.Verdict != nil {
		t.Errorf("printing the prompt stored a verdict: %+v", result.Verdict)
	}
	if slices.Contains(p.files.written(), relative(storePath(currentTree))) {
		t.Error("printing the prompt wrote a verdict file")
	}
}

// TestPromptHasAHome: the printed form also writes the prompt into the clone's
// store, beside the verdict and under the same tree, so an agent that needs it on
// disk hands the reviewer that path instead of inventing one - 0081 invented
// three of them inside proof/, where proof means the output of check --run.
func TestPromptHasAHome(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	rel := domainreview.Dir + "/" + currentTree + ".prompt.md"
	content, ok := p.files.files[storeFile(rel)]
	if !ok {
		t.Fatalf("the prompt was not written to %s", storeRel(rel))
	}
	if string(content) != result.Prompt {
		t.Error("the file and the printed prompt are not the same bytes")
	}
	if !slices.Contains(result.Files, storeRel(rel)) {
		t.Errorf("Files = %v, want it to name %s", result.Files, storeRel(rel))
	}
	if _, ok := p.files.files[storePath(currentTree)]; ok {
		t.Error("printing the prompt wrote a verdict")
	}
}

// TestPromptWritesOnlyThePrompt: the store lives outside the worktree, so the
// printed form has nothing to prepare and nothing to ignore. The one write is the
// prompt itself, filed under the tree it names: a verdict file here would be an
// approval nobody gave.
func TestPromptWritesOnlyThePrompt(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{})

	want := storeRel(domainreview.Dir + "/" + currentTree + ".prompt.md")
	if written := p.files.written(); len(written) != 1 || written[0] != want {
		t.Fatalf("writes = %v, want only %s", written, want)
	}
	if len(result.Files) != 1 || result.Files[0] != want {
		t.Errorf("result.Files = %v, want [%s]", result.Files, want)
	}
}

// TestNothingChangedMeansNoReview: without a diff there is no candidate, so there
// is no prompt, and the run writes nothing at all.
func TestNothingChangedMeansNoReview(t *testing.T) {
	p := newProject()
	p.git.changed = nil

	result := p.run(review.Options{})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1", result.Code)
	}
	if result.Message != "there is nothing to review in this tree" {
		t.Errorf("message = %q, want the documented sentence", result.Message)
	}
	if result.Prompt != "" {
		t.Errorf("a prompt was printed without a diff: %q", result.Prompt)
	}
	if writes := p.files.written(); len(writes) != 0 {
		t.Fatalf("writes = %v, want none", writes)
	}
}

// TestAttachStoresTheVerdictUnderTheTree: one file per tree, named by the hash,
// carrying what the tool stamped and what the author said.
func TestAttachStoresTheVerdictUnderTheTree(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatalf("no verdict stored at .git/odachi/reviews/%s.json", currentTree)
	}

	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Tree != currentTree {
		t.Errorf("tree = %q, want %q", parsed.Tree, currentTree)
	}
	if parsed.Base != headCommit {
		t.Errorf("base = %q, want %q: the verdict seals the commit HEAD named, never the spelling (0488)", parsed.Base, headCommit)
	}
	if parsed.Reviewer != "humano" {
		t.Errorf("reviewer = %q, want the author's", parsed.Reviewer)
	}
	if parsed.At != "2026-10-21T20:31:00Z" {
		t.Errorf("at = %q, want the stamped instant", parsed.At)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Errorf("verdict = %q, want approved", parsed.Verdict)
	}
}

// TestARefusedAnswerThatCannotBeKeptIsReported: the promise of this feature is
// that a refused answer is kept and the refusal names it. When the store cannot
// be read or written, the refusal must say that instead of naming a file nobody
// wrote - an attach command pointing at nothing is the second payment this
// feature exists to prevent.
func TestARefusedAnswerThatCannotBeKeptIsReported(t *testing.T) {
	answer := []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[]}`)

	t.Run("the store cannot be checked", func(t *testing.T) {
		p := newProject()
		p.host.model = "host/default"
		p.git.blobs = map[string]string{"a.go": gitBlob}
		p.files.files[fullPath("veredicto.json")] = answer
		p.git.ignored = true
		p.files.failExists = func(path string) error {
			if strings.Contains(path, ".refused-") {
				return errors.New("permiso denegado")
			}
			return nil
		}

		result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

		assertKeepFailure(t, result)
	})

	t.Run("the store cannot be written", func(t *testing.T) {
		p := newProject()
		p.host.model = "host/default"
		p.git.blobs = map[string]string{"a.go": gitBlob}
		p.files.files[fullPath("veredicto.json")] = answer
		p.git.ignored = true
		p.files.writeErr = errors.New("disco lleno")

		result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

		assertKeepFailure(t, result)
	})
}

// assertKeepFailure pins the two halves of the refusal when keeping fails: it is
// blocked, it says so, and it never names a file that was not written.
func assertKeepFailure(t *testing.T, result review.Result) {
	t.Helper()

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "could not keep it") {
		t.Errorf("message = %q, want the failure to keep the answer", result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if strings.Contains(lines, "odachi review --attach") {
		t.Errorf("the refusal names an attach command for a file it did not write:\n%s", lines)
	}
	if strings.Contains(lines, "the answer is kept in") {
		t.Errorf("the refusal claims the answer is kept when it is not:\n%s", lines)
	}
}

// TestARefusedAnswerIsKeptOnceAndDroppedWhenOneLands: the name is the content, so
// the same answer twice is one file; two different answers for one tree coexist,
// because each is evidence of what the reviewer said. The answer that lands is the
// explicit act that ends them: the sealed verdict is the record, and the leftovers
// in the ignored store go away.
func TestARefusedAnswerIsKeptOnceAndDroppedWhenOneLands(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}

	// Two different refusals, then the same one again.
	for _, answer := range []string{
		`{"reviewer":"uno","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[]}`,
		`{"reviewer":"otro","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[]}`,
		`{"reviewer":"uno","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[]}`,
	} {
		p.files.files[fullPath("veredicto.json")] = []byte(answer)
		if result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"}); result.Code != review.CodeBlocked {
			t.Fatalf("answer %q: code = %d, want 1 (%s)", answer, result.Code, result.Message)
		}
	}
	if kept := keptAnswers(t, p); len(kept) != 2 {
		t.Fatalf("kept answers = %d (%v), want two: one per distinct answer", len(kept), kept)
	}

	// The answer that covers the row lands, and the refused ones go.
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)
	if result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"}); result.Code != review.CodeOK {
		t.Fatalf("the covering answer was refused: %s", result.Message)
	}
	if kept := keptAnswers(t, p); len(kept) != 0 {
		t.Errorf("kept answers = %v, want none after one landed", kept)
	}
	if _, ok := p.files.files[storePath(currentTree)]; !ok {
		t.Error("the covering answer was not sealed")
	}
}

// TestAVerdictStillLandsWhenTheRefusedAnswersCannotBeDropped: dropping the
// refused answers is best effort by design -the verdict is already written, and
// failing a stored review for litter would be worse than the litter-. A store that
// cannot be listed at that moment must not cost the verdict the run just paid for,
// and the litter stays where it is.
func TestAVerdictStillLandsWhenTheRefusedAnswersCannotBeDropped(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}

	// An answer an earlier run refused, and a listing that answers the read of the
	// potent rows and fails the drop that comes after the write.
	keptRel := domainreview.Dir + "/" + currentTree + ".refused-deadbeef.json"
	p.files.files[storeFile(keptRel)] = []byte(`{"reviewer":"antes","findings":[],"passes":[]}`)
	calls := 0
	p.files.failList = func(path string) error {
		// Only the store listings fail: the run also lists odd/tasks to
		// resolve its default base (0488), and that read is not this test's.
		if !strings.Contains(filepath.ToSlash(path), domainreview.Dir) {
			return nil
		}
		calls++
		if calls > 1 {
			return errors.New("store unavailable")
		}
		return nil
	}

	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}`)
	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

	if result.Code != review.CodeOK {
		t.Fatalf("the verdict was lost to the drop: %d (%s)", result.Code, result.Message)
	}
	if _, ok := p.files.files[storePath(currentTree)]; !ok {
		t.Error("no verdict was sealed")
	}
	if _, ok := p.files.files[storeFile(keptRel)]; !ok {
		t.Error("the refused answer was dropped even though the listing failed")
	}
	if calls != 3 {
		t.Errorf("the store was listed %d time(s), want the potent rows, the drop and the prompt sweep", calls)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "the prompts stayed") {
		t.Errorf("the run does not say the prompt sweep could not read the store:\n%s", strings.Join(result.Lines, "\n"))
	}
}

// TestTheRefusalAsksTheReviewerForTheRows: the rows a reviewer did not write are
// the reviewer's to write. A refusal that says "fix the rows" teaches whoever
// holds the file to invent them - an agent did exactly that, twice, rather than
// paying for the missing rows again.
func TestTheRefusalAsksTheReviewerForTheRows(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "ask the reviewer") {
		t.Errorf("the refusal does not send the gap back to the reviewer:\n%s", lines)
	}
	if !strings.Contains(lines, "not edited") {
		t.Errorf("the refusal does not say the answer is not edited to pass:\n%s", lines)
	}
	if strings.Contains(lines, "fix the rows") {
		t.Errorf("the refusal still teaches the caller to fill the rows:\n%s", lines)
	}
	if !strings.Contains(lines, "rows missing: a.go (reliability)") {
		t.Errorf("the refusal lost the rows it names:\n%s", lines)
	}
	// The next step is now the fill: re-asking only the missing rows is
	// cheaper than attaching a hand-completed answer, which stays named
	// as the manual fallback.
	if !strings.Contains(lines, "next: odachi review --fill --exec") {
		t.Errorf("the refusal lost the fill command that completes it:\n%s", lines)
	}
	if !strings.Contains(lines, "odachi review --attach") {
		t.Errorf("the refusal lost the manual attach fallback:\n%s", lines)
	}
}

// TestARefusedAnswerIsKeptAndNamed: coverage is a promise of the command, not a
// discovery of the gate. The answer that would have left a hole is not sealed, and
// it is not thrown away either: the reviewer was paid for it, so it is kept under
// a name its own bytes decide and the refusal names the file. The reviewer writes
// the rows it left out; the caller attaches the fuller answer, it does not fill it.
func TestARefusedAnswerIsKeptAndNamed(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for an answer that answered nothing (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "a.go") || !strings.Contains(result.Message, "reliability") {
		t.Errorf("message = %q, want the file and the lens that never answered", result.Message)
	}
	if !strings.Contains(result.Message, "no verdict was written") {
		t.Errorf("message = %q, want the promise that nothing was sealed", result.Message)
	}

	// The answer is kept: one file, named with this tree and a digest of these
	// bytes, in the store the project already ignores.
	kept := keptAnswers(t, p)
	if len(kept) != 1 {
		t.Fatalf("kept answers = %v, want exactly one", kept)
	}
	rel := relative(kept[0])
	if !strings.HasPrefix(rel, storeRel(domainreview.Dir)+"/"+currentTree+".refused-") || !strings.HasSuffix(rel, ".json") {
		t.Errorf("kept file %q is not named by the tree and the answer", rel)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, rel) {
		t.Errorf("the refusal does not name the kept answer %q:\n%s", rel, lines)
	}
	if !strings.Contains(lines, "odachi review --attach "+rel) {
		t.Errorf("the refusal does not say how to attach it again:\n%s", lines)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; sealed {
		t.Error("a verdict was sealed for an answer that never covered the tree")
	}

	stored, err := domainreview.Parse(p.files.files[fullPath(rel)])
	if err != nil {
		t.Fatalf("the kept answer does not parse: %v", err)
	}
	if stored.Tree != currentTree || len(stored.Findings) != 0 {
		t.Errorf("kept answer = %+v, want the answer as it arrived, under this tree", stored)
	}
}

// TestAnUnreadableAnswerIsKeptAndNamed: a reviewer that answers with a verdict the
// tool cannot parse -prose with no object in it- still answered, and the human paid
// for those bytes. The run seals nothing for the tree, keeps the answer exactly as
// it arrived under a name its bytes decide, and names the file and the command that
// attaches it again.
func TestAnUnreadableAnswerIsKeptAndNamed(t *testing.T) {
	answers := map[string]string{
		"prose": "I think it is quite good.",
	}

	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			p := newProject()
			p.git.blobs = map[string]string{"a.go": gitBlob}
			p.shell.output = answer

			result := p.run(review.Options{Exec: "revisor"})

			if result.Code != review.CodeBlocked {
				t.Fatalf("code = %d, want 1 for an answer that cannot be read (%s)", result.Code, result.Message)
			}
			if _, sealed := p.files.files[storePath(currentTree)]; sealed {
				t.Error("a verdict was sealed for an answer the tool cannot read")
			}

			kept := keptAnswers(t, p)
			if len(kept) != 1 {
				t.Fatalf("kept answers = %v, want exactly one", kept)
			}
			rel := relative(kept[0])
			if !strings.HasPrefix(rel, storeRel(domainreview.Dir)+"/"+currentTree+".refused-") || !strings.HasSuffix(rel, ".json") {
				t.Errorf("kept file %q is not named by the tree and the answer", rel)
			}
			if got := string(p.files.files[fullPath(rel)]); got != answer {
				t.Errorf("kept bytes = %q, want the answer as it arrived %q", got, answer)
			}

			lines := strings.Join(result.Lines, "\n")
			if !strings.Contains(lines, "the answer is kept in "+rel) {
				t.Errorf("the blockage does not name the kept answer %q:\n%s", rel, lines)
			}
			if !strings.Contains(lines, "odachi review --attach "+rel) {
				t.Errorf("the blockage does not say how to attach it again:\n%s", lines)
			}
			if strings.Contains(lines, "I wrote nothing") {
				t.Errorf("the blockage claims nothing was written while it kept the answer:\n%s", lines)
			}
			if !strings.Contains(result.Output, answer) {
				t.Errorf("the output does not carry the reviewer's answer: %q", result.Output)
			}
		})
	}
}

// TestAByteFooterAfterTheVerdictIsRead: the reviewer's terminal writes its own line
// ends and a reset after the JSON. Those bytes are not the answer, and they no
// longer make it unreadable: the verdict is read and sealed (0388).
func TestAByteFooterAfterTheVerdictIsRead(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[],"passes":[{"path":"a.go","lens":"reliability"}]}` + "\x1b[0m\n"

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 for a verdict followed by terminal bytes (%s)", result.Code, result.Message)
	}
	if _, sealed := p.files.files[storePath(currentTree)]; !sealed {
		t.Error("the verdict was not sealed")
	}
}

// TestAnUnreadableRefutationIsKeptAndNamed: a refuter's answer is an answer too.
// When it lands as a refutation the tool cannot parse, the bytes are kept the same
// way, because the refuter was paid for them just as the reviewer was.
func TestAnUnreadableRefutationIsKeptAndNamed(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"refutations":"not a list"}`

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a refutation that cannot be read (%s)", result.Code, result.Message)
	}
	kept := keptAnswers(t, p)
	if len(kept) != 1 {
		t.Fatalf("kept answers = %v, want exactly one", kept)
	}
	rel := relative(kept[0])
	if got := string(p.files.files[fullPath(rel)]); got != p.shell.output {
		t.Errorf("kept bytes = %q, want the answer as it arrived %q", got, p.shell.output)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "odachi review --attach "+rel) {
		t.Errorf("the blockage does not say how to attach it again:\n%s", lines)
	}
}

// TestAnAnswerThatFailsValidationIsKeptAndNamed: parse and validation are two
// different gates, and both can refuse an answer the reviewer was paid for. The
// declared verdict that contradicts its own findings is the case: the bytes are
// kept, because repairing them is cheaper than another call.
func TestAnAnswerThatFailsValidationIsKeptAndNamed(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"verdict":"approved","findings":[{"path":"a.go","line":1,"severity":"BLOCKER","causal":true,"evidence":"cited","lens":"reliability","why":"pierde el turno"}]}`

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for an answer that contradicts itself (%s)", result.Code, result.Message)
	}
	kept := keptAnswers(t, p)
	if len(kept) != 1 {
		t.Fatalf("kept answers = %v, want exactly one", kept)
	}
	rel := relative(kept[0])
	if got := string(p.files.files[fullPath(rel)]); got != p.shell.output {
		t.Errorf("kept bytes = %q, want the answer as it arrived %q", got, p.shell.output)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "odachi review --attach "+rel) {
		t.Errorf("the blockage does not say how to attach it again:\n%s", lines)
	}
}

// TestAnUnreadableAnswerThatCannotBeKeptSaysSo: keeping is a promise, and a
// promise the store cannot keep must not name a file nobody wrote - an attach
// command pointing at nothing is the second payment this feature exists to prevent.
func TestAnUnreadableAnswerThatCannotBeKeptSaysSo(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.git.ignored = true
	p.shell.output = `{"reviewer":"agente","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}` + "\x1b[0m"
	p.files.failExists = func(path string) error {
		if strings.Contains(path, ".refused-") {
			return errors.New("permiso denegado")
		}
		return nil
	}

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "could not keep it") {
		t.Errorf("message = %q, want the failure to keep the answer", result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if strings.Contains(lines, "odachi review --attach") {
		t.Errorf("the blockage names an attach command for a file it did not write:\n%s", lines)
	}
	if strings.Contains(lines, "the answer is kept in") {
		t.Errorf("the blockage claims the answer is kept when it is not:\n%s", lines)
	}
}

// TestAnUnreadableAnswerIsKeptOnceAndDroppedWhenOneLands: the name is the content,
// so the same unreadable answer twice is one file; two different ones coexist for
// one tree. The answer that lands is the explicit act that ends them. One rule for
// every answer odachi would not seal is why they share the refused namespace.
func TestAnUnreadableAnswerIsKeptOnceAndDroppedWhenOneLands(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}

	for _, answer := range []string{
		`{"reviewer":"uno","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}` + "\x1b[0m",
		`{"reviewer":"otro","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}` + "\x1b[0m",
		`{"reviewer":"uno","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}` + "\x1b[0m",
	} {
		p.shell.output = answer
		if result := p.run(review.Options{Exec: "revisor"}); result.Code != review.CodeBlocked {
			t.Fatalf("answer %q: code = %d, want 1 (%s)", answer, result.Code, result.Message)
		}
	}
	if kept := keptAnswers(t, p); len(kept) != 2 {
		t.Fatalf("kept answers = %d (%v), want two: one per distinct answer", len(kept), kept)
	}

	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}]}`
	if result := p.run(review.Options{Exec: "revisor"}); result.Code != review.CodeOK {
		t.Fatalf("the readable answer was refused: %s", result.Message)
	}
	if kept := keptAnswers(t, p); len(kept) != 0 {
		t.Errorf("kept answers = %v, want none after one landed", kept)
	}
	if _, ok := p.files.files[storePath(currentTree)]; !ok {
		t.Error("the readable answer was not sealed")
	}
}

// keptAnswers is every refused answer the store holds, in path spelling.
func keptAnswers(t *testing.T, p *project) []string {
	t.Helper()
	var kept []string
	for path := range p.files.files {
		if strings.Contains(filepath.ToSlash(path), ".refused-") {
			kept = append(kept, path)
		}
	}
	slices.Sort(kept)
	return kept
}

// gitBlob is what the git port answers for a.go: the blob id of the bytes as
// they stand in the worktree, computed from the content, not from anyone's word.
const gitBlob = "c1a0f9e8d7b6a5c4d3e2f1a0b9c8d7e6f5a4b3c2"

// TestTheVerdictStampsTheBlobGitComputes: a finding's content receipt is derived
// from the repository. The reviewer may write a blob, and it is overwritten — a
// hash is a fact about bytes, and facts are measured, not declared.
func TestTheVerdictStampsTheBlobGitComputes(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("veredicto.json")] = []byte(`{
  "reviewer": "agente",
  "inspection": {"status": "completed", "paths": ["a.go"]},
  "findings": [
    {
      "path": "a.go",
      "line": 1,
      "severity": "WARNING",
      "lens": "reliability",
      "causal": true,
      "why": "defecto de ejemplo",
      "blob": "1111111111111111111111111111111111111111"
    }
  ]
}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatalf("no verdict stored at .git/odachi/reviews/%s.json", currentTree)
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}

	got := parsed.Findings[0].Blob
	if got != gitBlob {
		t.Errorf("blob = %q, want the port's %q: a verdict must never keep the reviewer's hash", got, gitBlob)
	}
	if parsed.Findings[0].Lens != "reliability" {
		t.Errorf("lens = %q, want the reviewer's attribution kept", parsed.Findings[0].Lens)
	}
}

// TestThePromptCarriesTheCandidateSFloor: the same deterministic reading the
// store applies is handed to the reviewer before any lens runs.
func TestThePromptCarriesTheCandidateSFloor(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"## The floor", "- a.go: added lines 3"} {
		if !strings.Contains(result.Prompt, want) {
			t.Errorf("the prompt does not carry the floor: missing %q", want)
		}
	}
}

// TestTheStoreDowngradesTheUncitedFinding: a CRITICAL finding that cannot cite
// the candidate's own writing loses one tier before it is stored — blocking is
// earned, and the tool applies the rule, not the reviewer's confidence.
func TestTheStoreDowngradesTheUncitedFinding(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("veredicto.json")] = []byte(`{
  "reviewer": "agente",
  "inspection": {"status": "completed", "paths": ["a.go"]},
  "findings": [
    {
      "path": "a.go",
      "line": 50,
      "severity": "CRITICAL",
      "causal": true,
      "evidence": "argued",
      "why": "no cita la escritura del candidato"
    }
  ]
}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Findings[0].Severity; got != domainreview.Warning {
		t.Errorf("severity = %q, want WARNING: the finding cannot cite the floor", got)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Errorf("verdict = %q, want approved: without the block nothing requests changes", parsed.Verdict)
	}
	if !slices.ContainsFunc(result.Lines, func(line string) bool {
		return strings.Contains(line, "earned blocking")
	}) {
		t.Errorf("lines %v do not report the downgrade", result.Lines)
	}
}

// concurrentDiff is a real-shaped diff whose added line spawns concurrency:
// the content the path cannot see, and the reason this feature exists.
const concurrentDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1,2 @@\n-viejo\n+nuevo\n+go func() { sync.Mutex{} }()\n"

// TestTheSelectionReadsTheDiffContent: ordinary code whose added lines spawn a
// goroutine asks for the four lenses, not just the path class's one.
func TestTheSelectionReadsTheDiffContent(t *testing.T) {
	p := newProject()
	p.git.diff = concurrentDiff

	result := p.run(review.Options{})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	want := []string{"risk", "readability", "reliability", "resilience"}
	if !slices.Equal(result.Lenses, want) {
		t.Errorf("lenses = %v, want the four: the added goroutine raises the class", result.Lenses)
	}
}

// TestTheStoredVerdictKeepsTheRaisedClass: the verdict records the class it was
// asked under, computed from the same assessment the prompt used.
func TestTheStoredVerdictKeepsTheRaisedClass(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.diff = concurrentDiff
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	if result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if len(parsed.Lenses) != 4 {
		t.Errorf("lenses = %v, want the four: the stored verdict answers the raised class", parsed.Lenses)
	}
}

// TestAPathGitCannotHashCarriesNoBlob: a file that is not in the worktree
// (deleted by the candidate, or invented by the reviewer) gets no receipt. The
// stamping is not a git failure, so the verdict is still stored — and the gate
// later has no implicit coverage to pretend.
func TestAPathGitCannotHashCarriesNoBlob(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("veredicto.json")] = []byte(`{
  "reviewer": "agente",
  "inspection": {"status": "completed", "paths": ["a.go"]},
  "findings": [
    {
      "path": "deleted.go",
      "line": 0,
      "severity": "WARNING",
      "causal": true,
      "why": "defecto de ejemplo"
    }
  ]
}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored := p.files.files[storePath(currentTree)]
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Findings[0].Blob; got != "" {
		t.Errorf("blob = %q, want none: a file that is not here is nobody's content receipt", got)
	}
}

// potentStore is a project whose store already holds one verdict for a previous
// tree, with a potent finding and a potent pass about a.go. The bytes a.go has
// now are the blob the git port answers, so both rows describe content this
// candidate does not change.
func potentStore(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	prev := domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.Approved,
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 3, Severity: domainreview.Warning, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
		},
		Passes: []domainreview.Pass{
			{Path: "a.go", Blob: gitBlob, Lens: "readability"},
		},
	}
	sealed, err := domainreview.Seal(prev, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the previous verdict: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(sealed)
	return p
}

// TestTheStoreLendsItsPotentRows: findings that stand on unchanged bytes and
// passes about unchanged bytes travel into the new verdict. The next candidate
// re-reviews only what changed; it never re-litigates rows whose receipts still
// describe the exact bytes on disk.
func TestTheStoreLendsItsPotentRows(t *testing.T) {
	p := potentStore(t)
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatalf("no verdict stored at .git/odachi/reviews/%s.json", currentTree)
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if len(parsed.Findings) != 1 || parsed.Findings[0].Line != 3 || parsed.Findings[0].Blob != gitBlob {
		t.Errorf("findings = %+v, want the potent one carried with its receipt", parsed.Findings)
	}
	if len(parsed.Passes) != 1 || parsed.Passes[0].Lens != "readability" || parsed.Passes[0].Blob != gitBlob {
		t.Errorf("passes = %+v, want the potent clean row carried", parsed.Passes)
	}
	if !slices.ContainsFunc(result.Lines, func(line string) bool {
		return strings.Contains(line, "carried from the store")
	}) {
		t.Errorf("lines %v do not say what the verdict carried", result.Lines)
	}
}

// TestAVerdictCarriesThePathsOfItsCandidate: the store lends this candidate the
// rows it can act on. A clean row about a path the diff never touches is evidence
// for a review that already happened, and a warning about one is information
// nobody can act on now; carrying them makes every verdict the size of the store
// -769 rows where 15 mattered, measured on 0132-.
func TestAVerdictCarriesThePathsOfItsCandidate(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob, "otro.go": gitBlob}
	prev := domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.Approved,
		Passes: []domainreview.Pass{
			{Path: "a.go", Blob: gitBlob, Lens: "reliability"},
			{Path: "otro.go", Blob: gitBlob, Lens: "readability"},
		},
		Findings: []domainreview.Finding{
			{Path: "otro.go", Line: 9, Severity: domainreview.Warning, Causal: true, Why: "un aviso", Blob: gitBlob, Lens: "reliability"},
		},
	}
	sealed, err := domainreview.Seal(prev, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the previous verdict: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(sealed)

	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	if result := p.run(review.Options{Exec: "claude -p"}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, pass := range stored.Passes {
		if pass.Path == "otro.go" {
			t.Errorf("the verdict carries a clean row about otro.go, a path this candidate never touched")
		}
	}
	if !slices.ContainsFunc(stored.Passes, func(pass domainreview.Pass) bool { return pass.Path == "a.go" }) {
		t.Errorf("passes = %+v, want the row about the path the candidate judged", stored.Passes)
	}
	for _, finding := range stored.Findings {
		if finding.Path == "otro.go" {
			t.Errorf("the verdict carries a warning about otro.go, a path this candidate never touched: %+v", finding)
		}
	}
}

// TestACarriedBlockerOutsideTheFeatureBecomesAFollowUp: a carried row keeps the
// causality of the candidate that produced it, and a candidate that never
// introduced its path must not be blocked by it. The row still travels -visible
// in the verdict, so the defect is not forgotten- but as a follow-up. The old
// expectation, that a blocker travelled wherever it stood, was the defect: it let
// one feature's blocker close every later tree that did not touch its path.
func TestACarriedBlockerOutsideTheFeatureBecomesAFollowUp(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob, "otro.go": gitBlob}
	prev := domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Passes: []domainreview.Pass{
			{Path: "a.go", Blob: gitBlob, Lens: "reliability"},
		},
		Findings: []domainreview.Finding{
			{Path: "otro.go", Line: 4, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
		},
	}
	sealed, err := domainreview.Seal(prev, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the previous verdict: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(sealed)

	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	if result := p.run(review.Options{Exec: "claude -p"}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if !slices.ContainsFunc(stored.Findings, func(finding domainreview.Finding) bool {
		return finding.Path == "otro.go" && finding.Severity == domainreview.Critical && !finding.Causal
	}) {
		t.Errorf("findings = %+v, want the blocker about a path outside the feature carried as a follow-up", stored.Findings)
	}
	if stored.Verdict != domainreview.Approved {
		t.Errorf("verdict = %q, want %q: a row outside the feature's range does not block", stored.Verdict, domainreview.Approved)
	}
}

// TestACarriedBlockerInsideTheFeatureStillBlocks: the rule is the feature's root
// range, not the row's age. A blocker about a path this candidate introduced is
// still the reason not to ship, and it keeps its causality when it travels.
func TestACarriedBlockerInsideTheFeatureStillBlocks(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	prev := domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 4, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability"},
		},
	}
	sealed, err := domainreview.Seal(prev, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the previous verdict: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(sealed)

	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	if result := p.run(review.Options{Exec: "claude -p"}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if !slices.ContainsFunc(stored.Findings, func(finding domainreview.Finding) bool {
		return finding.Path == "a.go" && finding.Causal && finding.Severity == domainreview.Critical
	}) {
		t.Errorf("findings = %+v, want the blocker about a path inside the feature carried as causal", stored.Findings)
	}
	if stored.Verdict != domainreview.ChangesRequested {
		t.Errorf("verdict = %q, want %q: a blocker inside the feature's range still blocks", stored.Verdict, domainreview.ChangesRequested)
	}
}

// TestThreeReviewsInARowLeaveVerdictsThatDoNotGrow: the bound is what turns the
// store's growth from the square of the reviews into the size of each candidate.
// The store starts with a verdict about two hundred files nobody will touch, and
// three candidates change one file each: every verdict stays the size of its own
// rows, and the gate answered every changed path -a run that stored is a run the
// coverage check let through.
func TestThreeReviewsInARowLeaveVerdictsThatDoNotGrow(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}

	seed := domainreview.Verdict{Reviewer: "claude", Verdict: domainreview.Approved}
	for i := 0; i < 200; i++ {
		path := fmt.Sprintf("viejo/%03d.go", i)
		p.git.blobs[path] = gitBlob
		seed.Passes = append(seed.Passes, domainreview.Pass{Path: path, Blob: gitBlob, Lens: "readability"})
	}
	sealed, err := domainreview.Seal(seed, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the seed verdict: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(sealed)
	if len(p.files.files[storePath(otherTree)]) < 20*1024 {
		t.Fatalf("the seed verdict is %d bytes; the test needs a store that would have grown the old copy", len(p.files.files[storePath(otherTree)]))
	}

	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["a.go"]}}`

	sizes := []int{}
	trees := []string{strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)}
	blobs := []string{strings.Repeat("1", 40), strings.Repeat("2", 40), strings.Repeat("3", 40)}
	for i, tree := range trees {
		p.git.tree = tree
		p.git.blobs["a.go"] = blobs[i]
		if result := p.run(review.Options{Exec: "claude -p"}); result.Code != review.CodeOK {
			t.Fatalf("review %d: code = %d, want 0 (%s)", i+1, result.Code, result.Message)
		}
		stored, ok := p.files.files[storePath(tree)]
		if !ok {
			t.Fatalf("review %d stored no verdict for %s", i+1, tree)
		}
		sizes = append(sizes, len(stored))

		parsed, err := domainreview.Parse(stored)
		if err != nil {
			t.Fatalf("verdict %d does not parse: %v", i+1, err)
		}
		for _, pass := range parsed.Passes {
			if strings.HasPrefix(pass.Path, "viejo/") {
				t.Fatalf("verdict %d carries %s, a path its candidate never touched", i+1, pass.Path)
			}
		}
	}

	for i, size := range sizes {
		if size >= 4096 {
			t.Errorf("verdict %d is %d bytes; the bound keeps it the size of its own rows, not the store's", i+1, size)
		}
	}
	if sizes[2] > sizes[0] {
		t.Errorf("verdict sizes %v: the third grew over the first, so the store still copies itself forward", sizes)
	}
}

// refutedProject is a candidate whose previous verdict filed one blocking
// finding, and a refuter killed it with evidence.
func refutedProject(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	blocking := domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability", Evidence: domainreview.EvidenceCited},
		},
	}
	sealed, err := domainreview.Seal(blocking, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the previous verdict: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(sealed)
	p.files.files[storeFile(domainreview.Dir+"/"+otherTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: otherTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: diff}))

	answer := domainreview.Refutation{
		Refuter:     "refuter",
		Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:3 la transaccion guarda el turno"}},
	}
	sealedRefutation, err := domainreview.SealRefutation(answer, blocking.Findings, domainreview.CitationEvidence{Tree: otherTree, Diff: diff}, now)
	if err != nil {
		t.Fatalf("sealing the refutation: %v", err)
	}
	refRel, err := domainreview.RefutationPath(otherTree, 1)
	if err != nil {
		t.Fatalf("the refutation path: %v", err)
	}
	p.files.files[storeFile(refRel)] = domainreview.RenderRefutation(sealedRefutation)
	return p
}

// TestAnUnreadableNeighborRefutationBlocksInheritance: a refutation sidecar that
// cannot be trusted lends zero votes. Its predecessor's findings still travel,
// because silently dropping the verdict would erase the blocker the sidecar was
// meant to answer.
func TestAnUnreadableNeighborRefutationBlocksInheritance(t *testing.T) {
	for _, mode := range []string{"malformed", "unreadable"} {
		t.Run(mode, func(t *testing.T) {
			p := refutedProject(t)
			refRel := domainreview.Dir + "/" + otherTree + ".refuted.json"
			refPath := storeFile(refRel)

			switch mode {
			case "malformed":
				p.files.files[refPath] = []byte(`{"refutations":[`)
			case "unreadable":
				p.files.failRead = func(path string) error {
					if path == refPath {
						return errors.New("permission denied")
					}
					return nil
				}
			}

			p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["a.go"]}}`
			result := p.run(review.Options{Exec: "claude -p"})
			if result.Code != review.CodeOK {
				t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
			}

			parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
			if err != nil {
				t.Fatalf("the stored verdict does not parse: %v", err)
			}
			if len(parsed.Findings) != 1 || domainreview.IsDismissed(parsed.Findings[0]) {
				t.Fatalf("findings = %+v, want the predecessor's blocker preserved", parsed.Findings)
			}
			if parsed.Verdict != domainreview.ChangesRequested {
				t.Errorf("verdict = %q, want %q with zero valid refutation votes", parsed.Verdict, domainreview.ChangesRequested)
			}

			said := result.Message + "\n" + strings.Join(result.Lines, "\n")
			for _, want := range []string{refRel, "cannot be read", "no refutation votes"} {
				if !strings.Contains(said, want) {
					t.Errorf("the run does not surface %q:\n%s", want, said)
				}
			}
		})
	}
}

// TestMissingPredecessorEvidenceKeepsAnInheritedBlocker: even a same-line
// citation cannot be checked when no evidence survives. A refutation written
// before schema 13 carries no diff of its own, so the pruned prompt leaves nothing
// the citation can be read against and the blocker stands.
func TestMissingPredecessorEvidenceKeepsAnInheritedBlocker(t *testing.T) {
	p := refutedProject(t)
	delete(p.files.files, storeFile(domainreview.Dir+"/"+otherTree+".prompt.md"))
	refPath := storeFile(domainreview.Dir + "/" + otherTree + ".refuted.json")
	older, err := domainreview.ParseRefutation(p.files.files[refPath])
	if err != nil {
		t.Fatalf("parse the stored refutation: %v", err)
	}
	older.Evidence = ""
	p.files.files[refPath] = domainreview.RenderRefutation(older)
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("parse successor: %v", err)
	}
	if parsed.Verdict != domainreview.ChangesRequested || len(parsed.Findings) != 1 || domainreview.IsDismissed(parsed.Findings[0]) {
		t.Fatalf("missing predecessor evidence lifted the blocker: %+v", parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n"); !strings.Contains(said, "no predecessor prompt") {
		t.Errorf("the run does not surface the missing evidence:\n%s", said)
	}
}

// TestAPredecessorRefutationCarriesItsEvidenceIntoTheNextTree: the refutation is
// sealed with the diff it judged, so the prompt the store prunes is no longer the
// only copy of the bytes. The carried row stays refuted, which is the case that
// forced a human waiver twice.
func TestAPredecessorRefutationCarriesItsEvidenceIntoTheNextTree(t *testing.T) {
	p := refutedProject(t)
	delete(p.files.files, storeFile(domainreview.Dir+"/"+otherTree+".prompt.md"))
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"reliability"}],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("parse successor: %v", err)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Fatalf("verdict = %q findings = %+v, want approved: the carried row was refuted with evidence", parsed.Verdict, parsed.Findings)
	}
	if len(parsed.Findings) != 1 || !domainreview.IsDismissed(parsed.Findings[0]) || strings.TrimSpace(parsed.Findings[0].Reason) == "" {
		t.Fatalf("findings = %+v, want the row carried as dismissed with the refuter's reason", parsed.Findings)
	}
	if said := strings.Join(result.Lines, "\n"); strings.Contains(said, "no predecessor prompt") {
		t.Errorf("the run still blames the pruned prompt:\n%s", said)
	}
}

// TestInheritedRefutationUsesPredecessorEvidence: a quotation belongs to the
// predecessor diff that produced the finding, never to unrelated successor bytes.
func TestInheritedRefutationUsesPredecessorEvidence(t *testing.T) {
	const predecessorDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3 +3 @@\n-old\n+predecessor\n"
	for _, tc := range []struct {
		name, quote, verdict, successorPath, promptTree string
	}{
		{name: "predecessor quote survives untouched path", quote: `a.go "+predecessor"`, verdict: domainreview.Approved, successorPath: "b.go", promptTree: otherTree},
		{name: "successor bytes cannot validate predecessor quote", quote: `a.go "+successor"`, verdict: domainreview.ChangesRequested, successorPath: "a.go", promptTree: otherTree},
		// The row's path is in this candidate's range: a blocker the feature
		// introduced keeps blocking, so an untrustworthy refutation cannot lift it.
		{name: "mislabeled prompt body lends no votes", quote: `a.go "+predecessor"`, verdict: domainreview.ChangesRequested, successorPath: "a.go", promptTree: currentTree},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newProject()
			p.git.changed = []string{tc.successorPath}
			p.git.diff = fmt.Sprintf("diff --git a/%[1]s b/%[1]s\n--- a/%[1]s\n+++ b/%[1]s\n@@ -1 +1 @@\n-old\n+successor\n", tc.successorPath)
			p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob}
			findings := []domainreview.Finding{{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability", Evidence: domainreview.EvidenceCited}}
			verdict, err := domainreview.Seal(domainreview.Verdict{Reviewer: "claude", Findings: findings}, otherTree, "HEAD", now)
			if err != nil {
				t.Fatalf("seal predecessor: %v", err)
			}
			p.files.files[storePath(otherTree)] = domainreview.Render(verdict)
			answer := domainreview.Refutation{Tree: otherTree, Refuter: "refuter", Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: tc.quote}}}
			refRel, _ := domainreview.RefutationPath(otherTree, 1)
			p.files.files[storeFile(refRel)] = domainreview.RenderRefutation(answer)
			p.files.files[storeFile(domainreview.Dir+"/"+otherTree+".prompt.md")] = []byte(domainreview.Prompt(domainreview.PromptInput{Tree: tc.promptTree, Base: "HEAD", Paths: []string{"a.go"}, Diff: predecessorDiff}))
			p.shell.output = fmt.Sprintf(`{"findings":[],"passes":[{"path":%q,"lens":"reliability"}],"inspection":{"status":"completed","paths":[%q]}}`, tc.successorPath, tc.successorPath)

			result := p.run(review.Options{Exec: "claude -p"})
			if result.Code != review.CodeOK {
				t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
			}
			parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
			if err != nil {
				t.Fatalf("parse successor: %v", err)
			}
			if parsed.Verdict != tc.verdict || len(parsed.Findings) != 1 {
				t.Fatalf("verdict = %q, findings = %+v; want %q with the predecessor row; lines:\n%s", parsed.Verdict, parsed.Findings, tc.verdict, strings.Join(result.Lines, "\n"))
			}
			if domainreview.IsDismissed(parsed.Findings[0]) != (tc.verdict == domainreview.Approved) {
				t.Errorf("the predecessor row's dismissal does not match %q: %+v", tc.verdict, parsed.Findings)
			}
		})
	}
}

// TestARefutedFindingTravelsDismissed: a finding the refuter killed with
// evidence does not die with its verdict. It travels as a dismissal — reason
// and fingerprint included — so the next candidate can defend its silence
// instead of re-litigating it.
func TestARefutedFindingTravelsDismissed(t *testing.T) {
	p := refutedProject(t)
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if len(parsed.Findings) != 1 {
		t.Fatalf("findings = %d, want 1: the dismissal travels", len(parsed.Findings))
	}
	dismissed := parsed.Findings[0]
	if !domainreview.IsDismissed(dismissed) {
		t.Errorf("status = %q, want dismissed", dismissed.Status)
	}
	if dismissed.Reason != "a.go:3 la transaccion guarda el turno" {
		t.Errorf("reason = %q, want the refuter's evidence", dismissed.Reason)
	}
	if dismissed.Fingerprint == "" {
		t.Error("the dismissal travels without its fingerprint")
	}
	if parsed.Verdict != domainreview.Approved {
		t.Errorf("verdict = %q, want approved: a dismissal never blocks", parsed.Verdict)
	}
}

// TestAReRaisedDismissalStaysDismissed: the reviewer may re-report a defect the
// store already dismissed. The tool keeps the dismissal — the reason and
// fingerprint win over the fresh claim, deterministically.
func TestAReRaisedDismissalStaysDismissed(t *testing.T) {
	p := refutedProject(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"CRITICAL","lens":"reliability","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"pierde el turno"}]}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if len(parsed.Findings) != 1 {
		t.Fatalf("findings = %d, want one row: the re-raise is the same defect", len(parsed.Findings))
	}
	if !domainreview.IsDismissed(parsed.Findings[0]) {
		t.Errorf("status = %q, want dismissed: a re-raise never undoes a judgment", parsed.Findings[0].Status)
	}
	if !strings.Contains(parsed.Findings[0].Reason, "transaccion") {
		t.Errorf("reason = %q, want the original evidence kept", parsed.Findings[0].Reason)
	}
}

// TestThePromptNamesTheDismissals: the reviewer is told what was judged and why
// before it reports anything, or it will re-raise a defect nobody wants again.
func TestThePromptNamesTheDismissals(t *testing.T) {
	p := refutedProject(t)

	result := p.run(review.Options{})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"dismissed", "la transaccion guarda el turno", "re-raise"} {
		if !strings.Contains(result.Prompt, want) {
			t.Errorf("the prompt does not name the dismissal: missing %q", want)
		}
	}
}

// TestShowNamesADismissal: the stored verdict says what it discarded and why,
// and --show prints it without making the human open the JSON.
func TestShowNamesADismissal(t *testing.T) {
	p := newProject()
	dismissed := domainreview.Finding{
		Path: "a.go", Line: 3, Severity: domainreview.Warning, Causal: true,
		Why: "pierde el turno", Lens: "reliability",
		Status: domainreview.Dismissed, Reason: "la transaccion lo cubre",
	}
	dismissed.Fingerprint = domainreview.Fingerprint(dismissed)
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.Approved,
		Lenses:   []string{"reliability"},
		Findings: []domainreview.Finding{dismissed},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the stored verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)

	result := p.run(review.Options{Show: true})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "dismissed: la transaccion lo cubre") {
		t.Errorf("lines %v do not print the dismissal's reason", result.Lines)
	}
}

// TestStaleBytesDoNotTravel: a receipt that describes other bytes is dead by
// definition, so the next verdict stays free of it.
func TestStaleBytesDoNotTravel(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	stale := domainreview.Pass{
		Path: "a.go", Blob: "7d3c2b1a9e8f7a6b5c4d3e2f1a0b9c8d7e6f5a4b", Lens: "reliability",
	}
	prev := domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.Approved,
		Findings: []domainreview.Finding{
			{Path: "a.go", Line: 3, Severity: domainreview.Warning, Causal: true, Why: "pierde el turno", Blob: "7d3c2b1a9e8f7a6b5c4d3e2f1a0b9c8d7e6f5a4b", Lens: "reliability"},
		},
		Passes: []domainreview.Pass{stale},
	}
	sealed, err := domainreview.Seal(prev, otherTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the previous verdict: %v", err)
	}
	p.files.files[storePath(otherTree)] = domainreview.Render(sealed)
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]},"passes":[{"path":"a.go","lens":"reliability"}]}`

	if result := p.run(review.Options{Exec: "claude -p"}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if len(parsed.Findings) != 0 {
		t.Errorf("findings = %d, want none: stale receipts never travel", len(parsed.Findings))
	}
	for _, pass := range parsed.Passes {
		if pass.Blob == stale.Blob {
			t.Errorf("passes = %v, want no row about the old bytes", parsed.Passes)
		}
	}
	// The run answered the row itself, about the bytes that stand now: the fresh
	// pass is the run's answer, not the stale one carried over.
	if len(parsed.Passes) != 1 || parsed.Passes[0].Blob != gitBlob {
		t.Errorf("passes = %v, want the run's own answer about the current bytes", parsed.Passes)
	}
}

// TestThePromptNamesWhatTheStoreCarries: a re-reviewer must know which rows are
// already held, or it files the same defect twice. The printed prompt carries
// them; a store with nothing potent prints the same prompt as always.
func TestThePromptNamesWhatTheStoreCarries(t *testing.T) {
	p := potentStore(t)

	result := p.run(review.Options{})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"already knows about these bytes", "The store keeps more of the clean rows", "a.go:3", "Do not re-report"} {
		if !strings.Contains(result.Prompt, want) {
			t.Errorf("the prompt does not name what is carried: missing %q", want)
		}
	}

	fresh := newProject().run(review.Options{})
	if strings.Contains(fresh.Prompt, "already knows about these bytes") {
		t.Errorf("an empty store must not name carried rows: %s", fresh.Prompt)
	}
}

// TestARepeatedFindingIsFiledOnce: the reviewer may re-report a finding the
// store already holds potent; the verdict keeps one copy — the fresh one, right
// after the stamps.
func TestARepeatedFindingIsFiledOnce(t *testing.T) {
	p := potentStore(t)
	p.shell.output = `{"inspection":{"status":"completed","paths":["a.go"]},"findings":[{"path":"a.go","line":3,"severity":"WARNING","lens":"reliability","causal":true,"why":"pierde el turno"}]}`

	if result := p.run(review.Options{Exec: "claude -p"}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if len(parsed.Findings) != 1 {
		t.Errorf("findings = %d, want 1: the same (path, blob, lens, line, severity) is one defect", len(parsed.Findings))
	}
}

// TestWhenOneLensRunsItOwnsEveryFinding: with exactly one lens answering, a
// finding's author is not in doubt — the reviewer does not have to name what
// only one specialist could have found.
func TestWhenOneLensRunsItOwnsEveryFinding(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("veredicto.json")] = []byte(`{
  "reviewer": "agente",
  "inspection": {"status": "completed", "paths": ["a.go"]},
  "findings": [
    {
      "path": "a.go",
      "line": 1,
      "severity": "WARNING",
      "causal": true,
      "why": "defecto de ejemplo"
    }
  ]
}`)

	if result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if got := parsed.Findings[0].Lens; got != "reliability" {
		t.Errorf("lens = %q, want reliability: one lens ran, and the finding is its answer", got)
	}
}

// TestAHashFailureBlocksTheStoring: when git cannot tell why, the store keeps
// quiet rather than filing a verdict whose receipts are guesses.
func TestAHashFailureBlocksTheStoring(t *testing.T) {
	p := newProject()
	p.git.blobErr = errors.New("fatal: bad object")
	p.files.files[fullPath("veredicto.json")] = []byte(`{
  "reviewer": "agente",
  "inspection": {"status": "completed", "paths": ["a.go"]},
  "findings": [
    {
      "path": "a.go",
      "line": 1,
      "severity": "WARNING",
      "causal": true,
      "why": "defecto de ejemplo"
    }
  ]
}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if writes := p.verdictWrites(); len(writes) != 0 {
		t.Fatalf("writes = %v, want none: a block leaves no file behind", writes)
	}
}

// TestAttachDerivesChangesRequested: a causal BLOCKER is enough. Nobody
// administers the verdict; the finding decides it.
func TestAttachDerivesChangesRequested(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("internal/app/check/check.go")] = []byte("package check\n")
	p.files.files[fullPath("veredicto.json")] = []byte(`{
  "reviewer": "claude",
  "inspection": {"status": "completed", "paths": ["a.go"]},
  "findings": [
    {"path": "internal/app/check/check.go", "line": 42, "severity": "BLOCKER", "causal": true,"evidence":"cited", "proof": ["internal/app/check/check.go:42"], "why": "un fallo de lectura se informa como listo"}
  ]
}`)

	result := p.run(review.Options{Attach: "veredicto.json"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Verdict != domainreview.ChangesRequested {
		t.Fatalf("verdict = %q, want changes_requested", parsed.Verdict)
	}
}

// TestASecondVerdictIsReportedNotApplied: the store is immutable. A second
// attempt says so and leaves the first verdict's bytes untouched.
func TestASecondVerdictIsReportedNotApplied(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("primero.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)
	p.files.files[fullPath("segundo.json")] = []byte(`{"reviewer":"otro","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	first := p.run(review.Options{Attach: "primero.json"})
	if first.Code != review.CodeOK {
		t.Fatalf("the first attach failed: %s", first.Message)
	}
	before := string(p.files.files[storePath(currentTree)])

	second := p.run(review.Options{Attach: "segundo.json"})

	if second.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a second verdict", second.Code)
	}
	if !strings.Contains(second.Message, "this tree already has a verdict") {
		t.Errorf("message = %q, want %q", second.Message, "this tree already has a verdict")
	}
	if after := string(p.files.files[storePath(currentTree)]); after != before {
		t.Fatalf("the stored verdict was overwritten:\nbefore: %s\nafter:  %s", before, after)
	}
}

// TestTheStoreRefusesToReplaceOneAnsweredLens: the file is the answer that was
// paid for. A second verdict that claims an answered lens is refused even when it
// also brings lenses the tree still owes: the store grows by lens through a run,
// never by overwriting what a run already judged.
func TestTheStoreRefusesToReplaceOneAnsweredLens(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"auth/session.go"}
	p.git.diff = "diff --git a/auth/session.go b/auth/session.go\n--- a/auth/session.go\n+++ b/auth/session.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.files.files[fullPath("segundo.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	first, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "first",
		Lenses:   []string{"risk"},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(first)
	before := string(p.files.files[storePath(currentTree)])

	got := p.run(review.Options{Attach: "segundo.json"})

	if got.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a verdict that replaces an answered lens (%s)", got.Code, got.Message)
	}
	if !strings.Contains(got.Message, "already has a verdict") {
		t.Errorf("message = %q, want it to say the answered lens is not replaced", got.Message)
	}
	if after := string(p.files.files[storePath(currentTree)]); after != before {
		t.Fatalf("the stored verdict was overwritten:\nbefore: %s\nafter:  %s", before, after)
	}
}

// TestAttachRefusesABrokenVerdictWithoutWriting: an invalid or incomplete JSON is
// one English line and zero writes. A half-read verdict stored under a tree's
// name would lie about what was reviewed.
func TestAttachRefusesABrokenVerdictWithoutWriting(t *testing.T) {
	cases := map[string]string{
		"not JSON":                     `done, approved`,
		"no reviewer":                  `{"findings":[]}`,
		"finding without why":          `{"reviewer":"x","findings":[{"path":"a.go","severity":"WARNING"}]}`,
		"invented severity":            `{"reviewer":"x","findings":[{"path":"a.go","severity":"MAJOR","why":"something"}]}`,
		"verdict that does not follow": `{"reviewer":"x","findings":[{"path":"a.go","severity":"BLOCKER","causal":true,"evidence":"cited","why":"breaks"}],"verdict":"approved"}`,
	}

	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			p := newProject()
			p.files.files[fullPath("veredicto.json")] = []byte(content)

			result := p.run(review.Options{Attach: "veredicto.json"})

			if result.Code != review.CodeBlocked {
				t.Fatalf("code = %d, want 1", result.Code)
			}
			if strings.Contains(result.Message, "\n") {
				t.Errorf("message %q is more than one line", result.Message)
			}
			if writes := p.verdictWrites(); len(writes) != 0 {
				t.Fatalf("a failed reviewer wrote %v, want no verdict", writes)
			}
			if _, ok := p.files.files[storePath(currentTree)]; ok {
				t.Fatal("a verdict was stored from an invalid file")
			}
		})
	}
}

// TestAttachRefusesAVerdictForAnotherTree: approval cannot float. The refusal
// names both trees and no verdict is stored. Nothing is written at all: an
// attached document for another tree is refused before the store is touched.
func TestAttachRefusesAVerdictForAnotherTree(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"tree":"` + otherTree + `","reviewer":"humano","findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1", result.Code)
	}
	if !strings.Contains(result.Message, otherTree) || !strings.Contains(result.Message, currentTree) {
		t.Errorf("message = %q, want both trees named", result.Message)
	}
	if _, ok := p.files.files[storePath(currentTree)]; ok {
		t.Fatal("a verdict for another tree was stored under this tree")
	}
	for _, path := range p.files.written() {
		if strings.HasSuffix(path, ".json") {
			t.Fatalf("writes = %v, want no verdict", p.files.written())
		}
	}
}

// TestAttachTakesAnAbsolutePath: a human or an agent can pass the path of the
// verdict file as the shell gave it, and an absolute path must not be resolved
// inside the project — that turns a real file into an unreadable name.
func TestAttachTakesAnAbsolutePath(t *testing.T) {
	// Absolute on this platform: the shape a shell actually hands over.
	shared, err := filepath.Abs(filepath.Join("veredicto.json"))
	if err != nil {
		t.Fatalf("resolving the absolute path: %v", err)
	}

	p := newProject()
	p.host.model = "host/default"
	p.files.files[shared] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: shared})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if _, ok := p.files.files[storePath(currentTree)]; !ok {
		t.Fatal("an absolute --attach path was not stored")
	}
}

// TestAnotherTreeIsAnotherFile: the same project, one character changed, is a
// different verdict with a different name. That is the whole content-addressing
// argument, asserted on the file name.
func TestAnotherTreeIsAnotherFile(t *testing.T) {
	first := newProject()
	first.host.model = "host/default"
	first.files.files[fullPath("v.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)
	if result := first.run(review.Options{Attach: "v.json"}); result.Code != review.CodeOK {
		t.Fatalf("first attach failed: %s", result.Message)
	}

	second := newProject()
	second.host.model = "host/default"
	second.git.tree = otherTree
	second.files.files[fullPath("v.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)
	if result := second.run(review.Options{Attach: "v.json"}); result.Code != review.CodeOK {
		t.Fatalf("second attach failed: %s", result.Message)
	}

	if _, ok := first.files.files[storePath(currentTree)]; !ok {
		t.Fatal("the first tree has no verdict")
	}
	if _, ok := second.files.files[storePath(otherTree)]; !ok {
		t.Fatal("the second tree has no verdict under its own name")
	}
	if _, ok := second.files.files[storePath(currentTree)]; ok {
		t.Fatal("the second tree read or wrote the first tree's verdict")
	}
}

// TestShowWithoutAVerdictSaysSo: asking what a tree's review is, when there is
// none, is a blocked answer with the documented sentence, and no write.
func TestShowWithoutAVerdictSaysSo(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{Show: true})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1", result.Code)
	}
	if result.Message != "there is no review for this tree" {
		t.Errorf("message = %q, want the documented sentence", result.Message)
	}
	if writes := p.files.written(); len(writes) != 0 {
		t.Fatalf("writes = %v, want none", writes)
	}
}

// TestShowReadsThisTreesVerdict: what is stored is what is shown, findings
// included.
func TestShowReadsThisTreesVerdict(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"claude","inspection":{"status":"completed","paths":["a.go"]},"findings":[
		{"path":"a.go","line":3,"severity":"CRITICAL","causal":true,"evidence":"cited","proof":["a.go:3"],"why":"pierde el turno"}
	]}`)
	if result := p.run(review.Options{Attach: "veredicto.json"}); result.Code != review.CodeOK {
		t.Fatalf("attach failed: %s", result.Message)
	}

	result := p.run(review.Options{Show: true})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	shown := strings.Join(result.Lines, "\n")
	for _, want := range []string{domainreview.ChangesRequested, "claude", "a.go:3", "pierde el turno"} {
		if !strings.Contains(shown, want) {
			t.Errorf("the shown verdict does not contain %q (got %q)", want, shown)
		}
	}
}

// TestShowRefusesAVerdictThatCannotBeRead: the store is a plain file a human can
// edit, so a mangled one is reported instead of crashing or being ignored.
func TestShowRefusesAVerdictThatCannotBeRead(t *testing.T) {
	p := newProject()
	p.files.files[storePath(currentTree)] = []byte("basura")

	result := p.run(review.Options{Show: true})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1", result.Code)
	}
	if !strings.Contains(result.Message, currentTree) {
		t.Errorf("message = %q, want the tree named", result.Message)
	}
}

// TestTheVerdictComesFromStdout: a banner and ANSI on stderr are the CLI's
// decoration, not the answer. The verdict must come from stdout alone.
func TestTheVerdictComesFromStdout(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
	p.shell.stderr = "\x1b[31m> reviewing...\x1b[0m\n"

	result := p.run(review.Options{Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if _, ok := p.files.files[storePath(currentTree)]; !ok {
		t.Fatal("no verdict was stored: stderr was read as part of the answer")
	}
}

// TestTheSessionModelFillsThePlaceholder: the human writes {model} once; the
// reviewer receives the model this session is using, and the receipt names the
// command that really ran - not the template.
func TestTheSessionModelFillsThePlaceholder(t *testing.T) {
	p := newProject()
	p.host.model = "opencode-go/deepseek-v4.1-flash#max"
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor --model {model}"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	const want = "revisor --model opencode-go/deepseek-v4.1-flash#max"
	if p.shell.command != want {
		t.Errorf("command = %q, want %q", p.shell.command, want)
	}
	if !p.host.asked {
		t.Error("the host was not asked for the session's model")
	}
	if p.host.dir != dir {
		t.Errorf("host asked about %q, want the project %q", p.host.dir, dir)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Reviewer != want {
		t.Errorf("reviewer = %q, want what ran: %q", parsed.Reviewer, want)
	}
	// The model is a field, not something a later gate has to dig out of a
	// command string: the proof carries the builder's, and this is the one that
	// judged.
	if parsed.Model != "opencode-go/deepseek-v4.1-flash#max" {
		t.Errorf("model = %q, want the identity that judged", parsed.Model)
	}
}

// TestTheExplicitModelWinsOverTheSession: --model is the override the human
// asked for, so the host is not even consulted.
func TestTheExplicitModelWinsOverTheSession(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Model: "human/model"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if want := "revisor --model human/model"; p.shell.command != want {
		t.Errorf("command = %q, want %q", p.shell.command, want)
	}
	if p.host.asked {
		t.Error("the host was asked even though --model named one")
	}
}

// TestACommandWithoutThePlaceholderIsUntouched: the default stays
// byte-identical to before this feature, even when the host knows its model.
func TestACommandWithoutThePlaceholderIsUntouched(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if p.shell.command != "claude -p" {
		t.Errorf("command = %q, want it untouched", p.shell.command)
	}
}

// TestAModelThatDoesNotResolveStopsBeforeTheReviewer: a placeholder with no
// model is an unknown reviewer, not a reviewer with a default. Starting one
// would file a verdict whose model nobody can name.
func TestAModelThatDoesNotResolveStopsBeforeTheReviewer(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor --model {model}"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	for _, want := range []string{"{model}", "--model"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("message %q does not name %q", result.Message, want)
		}
	}
	if p.shell.asked {
		t.Error("the reviewer was started without the model it asked for")
	}
	if writes := p.files.written(); len(writes) != 0 {
		t.Errorf("writes = %v, want none", writes)
	}
}

// TestAModelFlagWithoutThePlaceholderIsRefused: a flag that changes nothing is
// a lie about what ran, so it is named instead of ignored.
func TestAModelFlagWithoutThePlaceholderIsRefused(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p", Model: "human/model"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "{model}") {
		t.Errorf("message %q does not name the placeholder", result.Message)
	}
	if p.shell.asked {
		t.Error("the reviewer ran with a model that had nowhere to go")
	}
}

// TestThePromptReadsTheWorktreeOnce: the prompt, the lens selection and the
// tree it names come from one read. A project that ran init is the normal case:
// the store is already ignored, so nothing is written and nothing is re-read.
func TestThePromptReadsTheWorktreeOnce(t *testing.T) {
	p := newProject()
	p.git.ignored = true

	result := p.run(review.Options{})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if p.git.candidateCalls != 1 {
		t.Errorf("candidate reads = %d, want 1: the prompt asks the worktree once", p.git.candidateCalls)
	}
}

// TestTheExecReadsTheCandidateOnce: the answer belongs to the candidate the
// prompt named, so the run does not read the worktree again after the reviewer.
// The tree is held, not re-measured; whether it moved is a cheaper question, and
// T2's.
func TestTheExecReadsTheCandidateOnce(t *testing.T) {
	p := newProject()
	p.git.ignored = true
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if p.git.candidateCalls != 1 {
		t.Errorf("candidate reads = %d, want 1: the prompt and the file are the same candidate", p.git.candidateCalls)
	}
}

// TestAModelWithoutExecIsRefused: --model outside --exec and --attach has
// nothing to replace or stamp, so it is named instead of accepted and silently
// dropped.
func TestAModelWithoutExecIsRefused(t *testing.T) {
	p := newProject()

	result := p.run(review.Options{Show: true, Model: "human/model"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "--exec") {
		t.Errorf("message %q does not name the form that takes it", result.Message)
	}
}

// TestAFailingReviewerShowsBothStreams: when the reviewer fails, the human needs
// the whole picture — the answer it started and the error it wrote.
func TestAFailingReviewerShowsBothStreams(t *testing.T) {
	p := newProject()
	p.shell.output = "the answer half"
	p.shell.stderr = "the diagnosis half"
	p.shell.exitCode = 2

	result := p.run(review.Options{Exec: "revisor"})
	if result.Code == review.CodeOK {
		t.Fatal("a failed reviewer must not read as a stored verdict")
	}
	for _, want := range []string{"the answer half", "the diagnosis half"} {
		if !strings.Contains(result.Output, want) {
			t.Errorf("output %q does not show %q", result.Output, want)
		}
	}
}

// TestTheCallerNamesTheReviewerTimeout: the budget is the caller's number when it
// gives one. A diff larger than the default is exactly why the flag exists, and a
// run that waited must never report the default it did not use.
func TestTheCallerNamesTheReviewerTimeout(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	if result := p.run(review.Options{Exec: "claude -p", Timeout: 1800}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if p.shell.timeout != 1800 {
		t.Errorf("timeout = %d, want the 1800 the caller named", p.shell.timeout)
	}
}

// TestExecStoresWhatTheCommandAnswered: --exec runs the reviewer and stores its
// answer, stamped with the command as the reviewer when the answer omits one.
func TestExecStoresWhatTheCommandAnswered(t *testing.T) {
	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "claude -p"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !p.shell.asked || p.shell.command != "claude -p" {
		t.Errorf("the shell was asked %v with %q", p.shell.asked, p.shell.command)
	}
	if p.shell.timeout != review.ExecTimeoutSeconds {
		t.Errorf("timeout = %d, want %d", p.shell.timeout, review.ExecTimeoutSeconds)
	}

	parsed, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if parsed.Reviewer != "claude -p" {
		t.Errorf("reviewer = %q, want the command", parsed.Reviewer)
	}
	if parsed.Verdict != domainreview.Approved {
		t.Errorf("verdict = %q, want approved", parsed.Verdict)
	}
}

// TestExecGivesTheReviewerThePrompt: --exec starts a reviewer, so the command has
// to receive the same prompt `odachi review` prints. Until this rule it received
// nothing, and the only way to give it the prompt was a POSIX-only
// `agent "$(odachi review)"` that computed the diff twice.
func TestExecGivesTheReviewerThePrompt(t *testing.T) {
	printed := newProject().run(review.Options{})
	if printed.Prompt == "" {
		t.Fatalf("the printed form has no prompt, so comparing against it proves nothing")
	}

	p := newProject()
	p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`

	if result := p.run(review.Options{Exec: "claude -p"}); result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	// The frozen candidate is the one paragraph a run adds: the printed form has no
	// directory to name, because the directory is made for this run. Everything
	// else is the same question, which is what this rule is about.
	got, want := withoutFrozenSection(p.shell.input), withoutFrozenSection(printed.Prompt)
	if got != want {
		t.Errorf("the reviewer was given a different prompt than `odachi review` prints")
		t.Logf("what the reviewer got: %s", got)
		t.Logf("what the verb prints: %s", want)
	}
	if !strings.Contains(p.shell.input, "## The frozen candidate") {
		t.Errorf("the reviewer's prompt names no frozen candidate to read")
	}
}

// withoutFrozenSection is the prompt with the frozen candidate's paragraph cut
// out: the section and everything up to the next one.
func withoutFrozenSection(prompt string) string {
	start := strings.Index(prompt, "## The frozen candidate")
	if start < 0 {
		return prompt
	}
	rest := prompt[start+len("## The frozen candidate"):]
	if end := strings.Index(rest, "\n## "); end >= 0 {
		return prompt[:start] + rest[end+1:]
	}
	return prompt[:start]
}

// TestATimedOutRunReportsTheBudgetItWaited: the number in the failure is the one
// the caller named, and the handover carries it. A run that waited 1800s and said
// 600, or a hint that drops the flag and reverts the next run to the default, is
// the same fault twice: the human pays the timeout again on the hardest lens.
func TestATimedOutRunReportsTheBudgetItWaited(t *testing.T) {
	p := newProject()
	p.shell = &fakeShell{output: "starting…", timedOut: true}

	result := p.run(review.Options{Exec: "revisor", Timeout: 1800})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1", result.Code)
	}
	said := result.Message + "\n" + strings.Join(result.Lines, "\n") + "\n" + result.Output
	if !strings.Contains(said, "1800") {
		t.Errorf("the timeout report does not name the 1800 the run waited:\n%s", said)
	}
	if strings.Contains(said, "600s") {
		t.Errorf("the timeout report names the default the run did not use:\n%s", said)
	}
}

// TestTheHandoverCarriesTheBudgetItWaited: when one lens lands and the next times
// out, the command a person runs again carries the number the run waited. The hint
// that drops it reverts to the default and pays for the same timeout on the
// hardest lens, which is the fault the flag exists to end.
func TestTheHandoverCarriesTheBudgetItWaited(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.shell.script = []fakeAnswer{
		{output: `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`},
		{output: "starting…", timedOut: true},
	}

	result := p.run(review.Options{
		Exec:    "revisor --model {model}",
		Lens:    "reliability,risk",
		Because: "two lenses, one budget",
		Timeout: 1800,
		LensModels: map[string]string{
			"risk": "host/default", "reliability": "host/default",
		},
	})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked", result.Code)
	}
	said := result.Message + "\n" + strings.Join(result.Lines, "\n") + "\n" + result.Output
	if !strings.Contains(said, "--timeout 1800") {
		t.Errorf("the handover drops the budget, so the next run reverts to the default:\n%s", said)
	}
}

// TestExecFailureWritesNothing: a reviewer that fails is not a review. Exit 1, no
// file, and the command's own output shown. An answer that arrived and cannot be
// read is not a failed reviewer: it is kept and named, which
// TestAnUnreadableAnswerIsKeptAndNamed pins on its own.
func TestExecFailureWritesNothing(t *testing.T) {
	cases := map[string]*fakeShell{
		"exit code":    {output: "boom: could not read the brief", exitCode: 1},
		"timeout":      {output: "starting…", timedOut: true},
		"does not run": {err: errors.New("no known shell")},
	}

	for name, shell := range cases {
		t.Run(name, func(t *testing.T) {
			p := newProject()
			p.shell = shell

			result := p.run(review.Options{Exec: "revisor"})

			if result.Code != review.CodeBlocked {
				t.Fatalf("code = %d, want 1", result.Code)
			}
			if writes := p.verdictWrites(); len(writes) != 0 {
				t.Fatalf("a failed reviewer wrote %v, want no verdict", writes)
			}
			if !strings.Contains(result.Output, shell.output) {
				t.Errorf("output %q does not carry the command's %q", result.Output, shell.output)
			}
		})
	}
}

// TestExecWithNothingToReview: --exec needs a candidate too. No diff, no run: the
// command is not even started.
func TestExecWithNothingToReview(t *testing.T) {
	p := newProject()
	p.git.changed = nil

	result := p.run(review.Options{Exec: "revisor"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1", result.Code)
	}
	if p.shell.asked {
		t.Error("the reviewer command ran without a diff")
	}
	if writes := p.files.written(); len(writes) != 0 {
		t.Fatalf("writes = %v, want none", writes)
	}
}

// TestBaseFallsBackToTheEmptyTreeWithoutCommits: a project with no commit has no
// HEAD to compare against, and everything uncommitted is the comparison. That is
// the same rule `check` uses, so the two verbs never disagree.
func TestBaseFallsBackToTheEmptyTreeWithoutCommits(t *testing.T) {
	p := newProject()
	git := &flakyGit{inner: p.git}

	result := review.Run(review.Options{Dir: dir, Store: store, Now: now}, p.files, git, p.shell, &fakeLenses{}, p.host, nil)

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !git.sawEmptyTree {
		t.Fatalf("bases asked = %v, want the empty tree after HEAD failed", git.bases)
	}
}

// flakyGit fails the first comparison against HEAD, which is what a repository
// without a single commit does.
// flakyGit fails the first comparison against HEAD, which is what a repository
// without a single commit does.
type flakyGit struct {
	inner        *fakeGit
	failed       bool
	bases        []string
	sawEmptyTree bool
}

func (g *flakyGit) TreeHash(root string) (string, error) { return g.inner.TreeHash(root) }

func (g *flakyGit) Candidate(root, base string) (string, []string, string, error) {
	g.bases = append(g.bases, base)
	if base == review.DefaultBase && !g.failed {
		g.failed = true
		return "", nil, "", errors.New("fatal: ambiguous argument 'HEAD'")
	}
	if base == review.EmptyTree {
		g.sawEmptyTree = true
	}
	return g.inner.tree, g.inner.changed, g.inner.diff, nil
}

func (g *flakyGit) Correction(root, tree string) (string, []string, string, error) {
	return g.inner.Correction(root, tree)
}

func (g *flakyGit) Ignored(root, path string) (bool, error) { return g.inner.Ignored(root, path) }

func (g *flakyGit) BlobHash(root, path string) (string, error) { return g.inner.BlobHash(root, path) }

func (g *flakyGit) Messages(root, base string) ([]string, error) { return g.inner.Messages(root, base) }

func (g *flakyGit) MergeBase(root, ref string) (string, error) { return g.inner.MergeBase(root, ref) }

func (g *flakyGit) OnDefaultBranch(root, base string) (string, bool, error) {
	return g.inner.OnDefaultBranch(root, base)
}

func (g *flakyGit) ArchiveRun(root, tree string) (string, string, error) {
	return g.inner.ArchiveRun(root, tree)
}
func (g *flakyGit) ArchiveScratch(root, tree string) (string, string, error) {
	return g.inner.ArchiveScratch(root, tree)
}
func (g *flakyGit) Discard(dir string) error { return g.inner.Discard(dir) }

func (g *flakyGit) SweepStaleCandidates() []string { return g.inner.SweepStaleCandidates() }

func (g *flakyGit) SnapshotDigest(dir string) (string, error) { return g.inner.SnapshotDigest(dir) }

func (g *flakyGit) Resolve(root, ref string) (string, error) { return g.inner.Resolve(root, ref) }

func (g *flakyGit) IsEmptyTree(root, base string) bool { return g.inner.IsEmptyTree(root, base) }

// TestNothingOutsideTheStoreIsWritten: the whole surface of this verb is the
// store's reviews/ and the directory it owns for the reviewer, which it removes
// with itself. A review that touched the brief or the code would be a different
// tool.
func TestNothingOutsideTheStoreIsWritten(t *testing.T) {
	storePrefix := filepath.ToSlash(store) + "/"

	for _, opts := range []review.Options{
		{},
		{Show: true},
		{Exec: "revisor"},
		{Attach: "veredicto.json"},
	} {
		p := newProject()
		p.shell.output = `{"findings":[],"inspection":{"status":"completed","paths":["a.go"]}}`
		p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["a.go"]},"findings":[]}`)
		runPrefix := filepath.ToSlash(p.git.run) + "/"

		p.run(opts)

		for _, path := range p.files.writes {
			flat := filepath.ToSlash(path)
			if strings.HasPrefix(flat, storePrefix) || strings.HasPrefix(flat, runPrefix) {
				continue
			}
			t.Errorf("opts %+v wrote outside the store: %s", opts, path)
		}
	}
}

// refutableProject is a candidate whose store already holds a verdict with one
// blocking finding, so a refutation has something to answer. It returns the
// findings the seal needs, which are the ones the verdict carries.
func refutableProject(t *testing.T) (*project, []domainreview.Finding) {
	t.Helper()

	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	findings := []domainreview.Finding{
		{Path: "a.go", Line: 3, Severity: domainreview.Critical, Causal: true, Why: "pierde el turno", Blob: gitBlob, Lens: "reliability", Evidence: domainreview.EvidenceCited},
	}
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Verdict:  domainreview.ChangesRequested,
		Findings: findings,
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("sealing the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(sealed)
	return p, findings
}

// TestShowNamesWhenTheCloneSealedEachRefutation: the refutation's time used to be
// the refuter's word, and `--show` printed a count instead of a record. Now the
// line says when this clone sealed it and, when the refuter claimed another hour,
// that claim sits beside the stamp (0291).
func TestShowNamesWhenTheCloneSealedEachRefutation(t *testing.T) {
	p, findings := refutableProject(t)

	sealed, err := domainreview.SealRefutation(domainreview.Refutation{
		Refuter:     "agente",
		At:          "2026-11-13T00:00:00Z",
		Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:3 ya validaba la firma"}},
	}, findings, domainreview.CitationEvidence{Tree: currentTree, Diff: diff}, now)
	if err != nil {
		t.Fatalf("sealing the refutation: %v", err)
	}
	rel, err := domainreview.RefutationPath(currentTree, 1)
	if err != nil {
		t.Fatalf("the refutation path: %v", err)
	}
	p.files.files[storeFile(rel)] = domainreview.RenderRefutation(sealed)

	result := p.run(review.Options{Show: true})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "sealed "+now.Format("2006-01-02T15:04:05Z07:00")) {
		t.Errorf("the show line does not name the instant the clone sealed it:\n%s", lines)
	}
	if !strings.Contains(lines, "the refuter wrote 2026-11-13T00:00:00Z") {
		t.Errorf("the show line drops the time the refuter claimed:\n%s", lines)
	}
}

// TestShowKeepsOnlyTheSealWhenTheRefuterDidNotDisagree: a refutation that declares
// no time, or the instant the tool stamped, gains no claim. A field that repeats
// the stamp is noise wearing a disagreement's clothes (0291).
func TestShowKeepsOnlyTheSealWhenTheRefuterDidNotDisagree(t *testing.T) {
	p, findings := refutableProject(t)

	sealed, err := domainreview.SealRefutation(domainreview.Refutation{
		Refuter:     "agente",
		Refutations: []domainreview.Judgment{{ID: "F1", Verdict: domainreview.Refuted, Why: "a.go:3 ya validaba la firma"}},
	}, findings, domainreview.CitationEvidence{Tree: currentTree, Diff: diff}, now)
	if err != nil {
		t.Fatalf("sealing the refutation: %v", err)
	}
	rel, err := domainreview.RefutationPath(currentTree, 1)
	if err != nil {
		t.Fatalf("the refutation path: %v", err)
	}
	p.files.files[storeFile(rel)] = domainreview.RenderRefutation(sealed)

	result := p.run(review.Options{Show: true})
	lines := strings.Join(result.Lines, "\n")
	if strings.Contains(lines, "the refuter wrote") {
		t.Errorf("the show line invents a claim there was none of:\n%s", lines)
	}
	if !strings.Contains(lines, "sealed ") {
		t.Errorf("the show line does not name the seal:\n%s", lines)
	}
}

// TestTheSavedRefutationNamesTheSealAndTheClaim: the line the human reads when a
// refutation lands says when this clone sealed it, and carries the refuter's own
// hour only when it disagrees with the stamp (0291).
func TestTheSavedRefutationNamesTheSealAndTheClaim(t *testing.T) {
	p, _ := refutableProject(t)
	p.files.files[fullPath("refutacion.json")] = []byte(`{"tree":"` + currentTree +
		`","refuter":"agente","at":"2026-11-13T00:00:00Z","refutations":[{"id":"F1","verdict":"refuted","why":"a.go:3 ya validaba la firma"}]}`)

	result := p.run(review.Options{Base: "HEAD", Attach: "refutacion.json"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "sealed "+now.Format("2006-01-02T15:04:05Z07:00")) {
		t.Errorf("the saved line does not name the instant the clone sealed it:\n%s", lines)
	}
	if !strings.Contains(lines, "the refuter wrote 2026-11-13T00:00:00Z") {
		t.Errorf("the saved line drops the time the refuter claimed:\n%s", lines)
	}
}

// TestShowNamesAnUnattributableHourForARefutationStoredBeforeTheNumber: a
// refutation written before 0291 carries a time in `at` that is either the
// refuter's word or the clock of the clone that stored it, and no field says which.
// The line must not call it a seal: that is the misattribution this feature removes,
// and it would be invented for every record already in a store (0291).
func TestShowNamesAnUnattributableHourForARefutationStoredBeforeTheNumber(t *testing.T) {
	p, _ := refutableProject(t)
	rel, err := domainreview.RefutationPath(currentTree, 1)
	if err != nil {
		t.Fatalf("the refutation path: %v", err)
	}
	p.files.files[storeFile(rel)] = []byte(`{"tree":"` + currentTree +
		`","refuter":"agente","at":"2026-11-13T00:00:00Z","refutations":[{"id":"F1","verdict":"refuted","why":"a.go:3 ya validaba la firma"}]}`)

	result := p.run(review.Options{Show: true})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if strings.Contains(lines, "sealed 2026-11-13T00:00:00Z") {
		t.Errorf("the show line calls a time nobody attributed a seal:\n%s", lines)
	}
	if !strings.Contains(lines, "nothing says who wrote it") {
		t.Errorf("the show line does not say the hour is unattributable:\n%s", lines)
	}
}

// TestShowNamesARefutationThatNeverSaidWhoAnswered: the refuter is optional in the
// file, and a witness with no name still has to read as one line and not as a gap
// (0291).
func TestShowNamesARefutationThatNeverSaidWhoAnswered(t *testing.T) {
	p, _ := refutableProject(t)
	rel, err := domainreview.RefutationPath(currentTree, 1)
	if err != nil {
		t.Fatalf("the refutation path: %v", err)
	}
	p.files.files[storeFile(rel)] = []byte(`{"tree":"` + currentTree +
		`","at":"2026-11-13T00:00:00Z","refutations":[{"id":"F1","verdict":"refuted","why":"a.go:3 ya validaba la firma"}]}`)

	result := p.run(review.Options{Show: true})
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "unnamed refuter") {
		t.Errorf("the show line leaves the witness without a name:\n%s", lines)
	}
}

// TestTheRefusalOfAVerdictSaysWhatToRun: the sentence a human meets when an attached
// verdict cannot be read used to end at "I wrote nothing" -the fact, not the way out-.
// A refusal the ratchet can now see has to teach the command (0292).
func TestTheRefusalOfAVerdictSaysWhatToRun(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.files.files[fullPath("veredicto.json")] = []byte("no es json")

	result := p.run(review.Options{Base: "HEAD", Attach: "veredicto.json"})
	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "odachi review --attach veredicto.json") {
		t.Errorf("the refusal does not say what to run: %s", result.Message)
	}
}

// TestReviewAsksForTheLensADeclaredRiskNames is the review half of one shared
// contract with check: a commit that declares `Risk: concurrency` asks the
// resilience lens of every changed code path, and a review that selected only what
// the paths ask for would hand the human a verdict the gate then refuses - after
// the call was paid for.
func TestReviewAsksForTheLensADeclaredRiskNames(t *testing.T) {
	p := newProject()
	p.git.messages = []string{"share the pool\n\nRisk: concurrency - the workers share the channel\n"}

	result := p.run(review.Options{Base: "abc1234"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if !slices.Contains(result.Lenses, "resilience") {
		t.Errorf("lenses = %v, want resilience: the commits declared concurrency", result.Lenses)
	}
	if !strings.Contains(result.Prompt, "### resilience") {
		t.Errorf("the prompt does not ask the reviewer for resilience:\n%s", result.Prompt)
	}
}

// TestAStoredVerdictCarriesTheDeclaredRiskLens: the lens the commits declared is
// stamped into the verdict, not only into the prompt. check reads the stored file,
// so a lens the answer never claimed is a row the gate cannot find.
func TestAStoredVerdictCarriesTheDeclaredRiskLens(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.messages = []string{"share the pool\n\nRisk: concurrency - the workers share the channel\n"}
	p.git.blobs = map[string]string{"a.go": gitBlob}
	p.shell.output = `{"findings":[],"passes":[{"path":"a.go","lens":"reliability"},{"path":"a.go","lens":"resilience"}],"inspection":{"status":"completed","paths":["a.go"]}}`

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: "abc1234"})
	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	stored, err := domainreview.Parse(p.files.files[storePath(currentTree)])
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, lens := range []string{"reliability", "resilience"} {
		if !slices.Contains(stored.Lenses, lens) {
			t.Errorf("lenses = %v, want %s: the commits declared concurrency", stored.Lenses, lens)
		}
	}
}

// TestAPassiveCandidateWithADeclaredRiskAsksNoLens is the parity half of the same
// contract: check adds the lens a declared risk names only where the path floor
// already asks for one, so a documents-only candidate keeps asking nothing. A
// review that added resilience to a document would pay for a lens the gate never
// demands - and the verdict would answer a question nobody asked.
func TestAPassiveCandidateWithADeclaredRiskAsksNoLens(t *testing.T) {
	p := newProject()
	p.git.changed = []string{"docs/guia.md"}
	p.git.diff = "diff --git a/docs/guia.md b/docs/guia.md\n--- a/docs/guia.md\n+++ b/docs/guia.md\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.messages = []string{"documentar el turno\n\nRisk: concurrency - the workers share the channel\n"}

	result := p.run(review.Options{Base: "abc1234"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if len(result.Lenses) != 0 {
		t.Errorf("lenses = %v, want none: a document asks for no lens, declared risk or not", result.Lenses)
	}
	for _, lens := range []string{"risk", "readability", "reliability", "resilience"} {
		if strings.Contains(result.Prompt, "### "+lens) {
			t.Errorf("the prompt asks for %s although the candidate is documents only:\n%s", lens, result.Prompt)
		}
	}
}

// TestAnAttachedVerdictForAPassiveCandidateStoresNoDeclaredLens: the lens a risk
// names joins the ones the path floor already asks for, so an attached verdict for
// a documents-only candidate stores no lens at all. Stamping it here made the
// answer look wider than the evidence and demanded a --because for a scope record
// no reading of the candidate could honestly fill (0373).
func TestAnAttachedVerdictForAPassiveCandidateStoresNoDeclaredLens(t *testing.T) {
	p := newProject()
	p.git.changed = []string{"docs/guia.md"}
	p.git.diff = "diff --git a/docs/guia.md b/docs/guia.md\n--- a/docs/guia.md\n+++ b/docs/guia.md\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.messages = []string{"documentar el turno\n\nRisk: concurrency - the workers share the channel\n"}
	p.files.files[fullPath("veredicto.json")] = []byte(`{"reviewer":"humano","inspection":{"status":"completed","paths":["docs/guia.md"]},"findings":[]}`)

	result := p.run(review.Options{Base: "abc1234", Attach: "veredicto.json"})

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0: a document raised nothing, so nothing owes a --because (%s)", result.Code, result.Message)
	}
	if strings.Contains(result.Message, "--because") {
		t.Errorf("message = %q, want no demand for a reason: no scope was raised", result.Message)
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatalf("no verdict stored at .git/odachi/reviews/%s.json", currentTree)
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	if len(parsed.Lenses) != 0 {
		t.Errorf("lenses = %v, want none: a document asks for no lens, declared risk or not", parsed.Lenses)
	}
}

// TestAPassiveCandidateWithADeclaredRiskStartsNoReviewer: the exec verb reads the
// same selection, so a documents-only candidate with a declared risk has nothing
// to pay for. The refusal names the reason instead of starting a reviewer for a
// lens the gate never demands.
func TestAPassiveCandidateWithADeclaredRiskStartsNoReviewer(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"docs/guia.md"}
	p.git.diff = "diff --git a/docs/guia.md b/docs/guia.md\n--- a/docs/guia.md\n+++ b/docs/guia.md\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.messages = []string{"documentar el turno\n\nRisk: concurrency - the workers share the channel\n"}

	result := p.run(review.Options{Exec: "revisor --model {model}", Base: "abc1234"})

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want blocked: there is no lens to pay for (%s)", result.Code, result.Message)
	}
	if len(p.shell.commands) != 0 {
		t.Errorf("the reviewer ran for a candidate that asks for no lens: %v", p.shell.commands)
	}
	if !strings.Contains(result.Message, "documents only") {
		t.Errorf("message = %q, want the passive reason named", result.Message)
	}
}
