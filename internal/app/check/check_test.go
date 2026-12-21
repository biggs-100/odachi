package check_test

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
	"github.com/biggs-100/odachi/internal/domain/layout"
	"github.com/biggs-100/odachi/internal/domain/proof"
	"github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
	"github.com/biggs-100/odachi/internal/domain/undone"
)

// dir is the project root the run sees. It is absolute-looking and never
// touched: every port is a double.
const dir = "/proyecto"

// store is the clone's state, inside the project it describes and outside the
// worktree: the real one is <proyecto>/.git/odachi.
var store = filepath.Join(dir, ".git", "odachi")

// The tree hash the fake git always reports, and the one the seeded proof
// files carry when they are supposed to be current.
const (
	currentTree = "4a1c9f7d2e3b5a6c8d9e0f1a2b3c4d5e6f7a8b9c"
	otherTree   = "9f2b7c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b"
)

// fakeFiles is the Files port in memory. It records every write and backup so a
// test can assert that check writes nothing except the proof --run creates.
type fakeFiles struct {
	files   map[string][]byte
	writes  []string
	removes []string
	backups []string
	err     error

	// modTimes is when the fake store wrote each file, keyed like files. A file
	// the test did not stamp reads as the zero time: the oldest answer there is.
	modTimes map[string]time.Time

	// denyWrite refuses the writes its predicate names, leaving the rest of the
	// port healthy: a test can pin one write failing without a broken filesystem
	// standing in for a permission problem.
	denyWrite func(path string) error
	// denyRead does the same for a read, so a witness that cannot be read is a
	// permission problem and not a file that is simply not there.
	denyRead func(path string) error
	// denyExists does the same for the existence question, so a store nobody can
	// look at is a permission problem and not an empty store: the two answers a
	// close must never confuse (0332).
	denyExists func(path string) error
}

func newFakeFiles(seed map[string]string) *fakeFiles {
	f := &fakeFiles{files: map[string][]byte{}}
	for path, content := range seed {
		// A path already under the project root (the clone's store lives there)
		// is kept as it is; the rest is project-relative.
		key := filepath.Join(dir, filepath.FromSlash(path))
		if slashed, root := filepath.ToSlash(filepath.FromSlash(path)), filepath.ToSlash(dir)+"/"; strings.HasPrefix(slashed, root) {
			key = filepath.FromSlash(path)
		}
		f.files[key] = []byte(content)
	}
	return f
}

func (f *fakeFiles) Exists(path string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	if f.denyExists != nil {
		if err := f.denyExists(path); err != nil {
			return false, err
		}
	}
	// A file is not a directory: os.Stat under one answers ENOTDIR, and a fake that
	// answered "absent" would hide the question a close asks about <file>/SKILL.md
	// on a real filesystem (0410).
	for parent := filepath.Dir(path); parent != "" && parent != "."; parent = filepath.Dir(parent) {
		if _, ok := f.files[parent]; ok {
			return false, fmt.Errorf("%s is not a directory", parent)
		}
		if parent == filepath.Dir(parent) {
			break
		}
	}
	_, ok := f.files[path]
	return ok, nil
}

func (f *fakeFiles) Read(path string) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.denyRead != nil {
		if err := f.denyRead(path); err != nil {
			return nil, err
		}
	}
	data, ok := f.files[path]
	if !ok {
		// The store is read through a slashed spelling while the seed builds OS paths;
		// a real filesystem accepts both on Windows, so the fake must not answer
		// differently from it.
		data, ok = f.files[filepath.FromSlash(filepath.ToSlash(path))]
	}
	if !ok {
		return nil, fmt.Errorf("archivo inexistente: %s", path)
	}
	return data, nil
}

func (f *fakeFiles) List(path string) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	// A file is not a directory: os.ReadDir answers an error for it, and a fake
	// that answered an empty list would hide the walk that asked about one (0410).
	if _, ok := f.files[path]; ok {
		return nil, fmt.Errorf("%s is not a directory", path)
	}
	if _, ok := f.files[filepath.FromSlash(filepath.ToSlash(path))]; ok {
		return nil, fmt.Errorf("%s is not a directory", path)
	}
	return f.entries(path), nil
}

// entries is what os.ReadDir answers: the files and the folders directly inside
// one directory. A folder the walk needs to descend into is an entry too, and a
// listing that answered only files would make a tree of skills look empty (0410).
func (f *fakeFiles) entries(path string) []string {
	var names []string
	dir := filepath.ToSlash(path)
	for file := range f.files {
		slashed := filepath.ToSlash(file)
		if filepath.ToSlash(filepath.Dir(file)) == dir {
			names = append(names, filepath.Base(file))
			continue
		}
		prefix := strings.TrimSuffix(dir, "/") + "/"
		if !strings.HasPrefix(slashed, prefix) {
			continue
		}
		rest := strings.TrimPrefix(slashed, prefix)
		if i := strings.Index(rest, "/"); i > 0 {
			names = append(names, rest[:i])
		}
	}
	slices.Sort(names)
	return names
}

// ModTime is when the store wrote the file: the order the newest verdict is read
// by. A file the test did not stamp reads as the zero time; a path nobody seeded
// is the missing file a real disk would refuse.
func (f *fakeFiles) ModTime(path string) (time.Time, error) {
	if f.err != nil {
		return time.Time{}, f.err
	}
	if at, ok := f.modTimes[path]; ok {
		return at, nil
	}
	for seeded, at := range f.modTimes {
		if filepath.ToSlash(seeded) == filepath.ToSlash(path) {
			return at, nil
		}
	}
	if _, ok := f.files[path]; ok {
		return time.Time{}, nil
	}
	// The same slashed/OS spelling the read accepts: a real filesystem answers
	// both, and the fake must not refuse the file the read just found.
	if _, ok := f.files[filepath.FromSlash(filepath.ToSlash(path))]; ok {
		return time.Time{}, nil
	}
	return time.Time{}, errors.New("missing file: " + path)
}

func (f *fakeFiles) Remove(path string) error {
	if f.err != nil {
		return f.err
	}
	f.removes = append(f.removes, path)
	delete(f.files, path)
	return nil
}

func (f *fakeFiles) Write(path string, data []byte) error {
	if f.err != nil {
		return f.err
	}
	if f.denyWrite != nil {
		if err := f.denyWrite(path); err != nil {
			return err
		}
	}
	f.writes = append(f.writes, path)
	f.files[path] = data
	return nil
}

func (f *fakeFiles) Backup(path string) (string, error) {
	f.backups = append(f.backups, path)
	return path + ".bak-prueba", nil
}

// fakeCandidate is one candidate answer for a named base. An empty tree keeps
// the fake's default tree, so a test only declares the paths and diff that differ.
type fakeCandidate struct {
	tree  string
	paths []string
	diff  string
	err   error
}

// fakeGit is the Git port: it reports fixed facts and records which base the
// fence asked about.
type fakeGit struct {
	tree       string
	changed    []string
	deps       []string
	changedErr error
	bases      []string

	// ignored is what the repository's rules answer about the evidence, and
	// ignoredErr is the probe failing. A failed probe must never be read as
	// "the tree is already protected".
	ignored    bool
	ignoredErr error
	ignoredAs  []string

	// blobs answers BlobHash per path, and blobErr is git failing for real.
	blobs   map[string]string
	blobErr error
	// stagedBlobs answers StagedBlobHash. Nil defaults to the worktree answer;
	// an explicitly empty map means every staged path is a deletion.
	stagedBlobs   map[string]string
	stagedBlobErr error

	// diff is what the port answers for the candidate, and diffErr is the diff
	// failing for real. diffErrByBase fails one base only: the worktree and the
	// feature's own diff are two reads, and a test of the second failing must not
	// take the first one down with it.
	diff          string
	diffErr       error
	diffErrByBase map[string]error

	// stagedDeps is the dependency fence answer for the index. Nil defaults to
	// the worktree answer; an empty non-nil slice means no staged dependency.
	stagedDeps    []string
	stagedDepsErr error

	// candidateCalls counts the one read of the worktree this run asked for.
	candidateCalls int
	// candidateByBase lets a clean close answer different paths and diff for the
	// feature's base than for HEAD: the closing document is not the feature.
	candidateByBase map[string]fakeCandidate

	// stagedCandidate is the index snapshot a commit-msg hook must judge. Nil
	// keeps the fake's default staged behavior identical to its worktree behavior.
	stagedCandidate      *fakeCandidate
	stagedCandidateCalls int
	stagedBases          []string
	// stagedFiles is the project tree behind that candidate. The run helper
	// defaults it to the same fake files unless a test supplies another set.
	stagedFiles *fakeFiles

	// filesAt answers FileAt, keyed by "rev:path"; fileAtErr is the ref failing.
	filesAt   map[string]string
	fileAtErr error

	// between answers Between: the paths that moved between the proof's tree and
	// this one, and betweenErr is git failing for real. betweenCalls counts the
	// question, because a proof that is not stale must not ask it.
	between      []string
	betweenErr   error
	betweenCalls int
	// commitTrees is the range's commit trees, and commitTreesErr is git failing: the
	// verifier's paperwork reads them to find a record a documents-only tree may reuse
	// (0382).
	commitTrees    []string
	commitTreesErr error
	// betweenByFrom answers Between per starting tree. The review gate asks twice
	// about different ranges - the feature's own diff, and what arrived after the
	// verdict that judged the close - and one answer for both would make the test
	// pass for the wrong reason.
	betweenByFrom map[string][]string

	// commits says which spellings name the same commit. A spelling that is not
	// here resolves to itself, so a test declares only the pair it cares about.
	commits map[string]string

	// resolveCalls and ancestorCalls count the questions a run asked git, so a
	// lookup that walks a whole store can be told from one that reads the answer.
	resolveCalls  int
	ancestorCalls int

	// stagedFileCalls and stagedBatchCalls count how a run read the staged tree:
	// one batched question per listing is the promise, one process per document
	// was the cost (0377).
	stagedFileCalls  int
	stagedBatchCalls int

	// messages is the range a document-less change carries, and messagesErr is
	// the repository failing to answer it.
	messages    []string
	messagesErr error
	// mergeBase is the fork point the lane measures from; empty answers the
	// current tree, so a test that does not care gets a stable base.
	mergeBase    string
	mergeBaseErr error

	// ancestor is the answer to "is older an ancestor of newer". Nil is "no": a
	// test that does not care about ancestry declares nothing (0268).
	ancestor func(older, newer string) (bool, error)

	// onDefault is the answer to "is HEAD on the default branch", defaultBranch
	// is the name the refusal prints, and onDefaultErr is git failing to answer.
	onDefault     bool
	defaultBranch string
	onDefaultErr  error

	// branch is the name `git rev-parse --abbrev-ref HEAD` answers, and
	// branchErr is git failing to name it. The empty string is a detached HEAD:
	// the message lane reads it as "the branch names no feature".
	branch    string
	branchErr error

	// archived is the tree the undo row exported, patched is the set of paths it
	// reverted, and their errors are the copy failing for real.
	archived   string
	archiveErr error
	patched    []string
	patchErr   error
}

// Archive answers with a path that is not a directory: the fake shell never looks
// inside it, and creating one would make the test depend on the disk.
func (g *fakeGit) Archive(root, tree string) (string, error) {
	if g.archiveErr != nil {
		return "", g.archiveErr
	}
	g.archived = tree
	return filepath.Join(root, ".undo-copy"), nil
}

func (g *fakeGit) Discard(dir string) error { return nil }

// PatchReverse records what the row asked to revert: the paths are the whole
// boundary between the code and its witnesses.
func (g *fakeGit) PatchReverse(dir, diff string, paths []string) error {
	g.patched = append([]string(nil), paths...)
	return g.patchErr
}

func (g *fakeGit) TreeHash(root string) (string, error) { return g.tree, nil }

// Resolve names the commit a spelling points at. The fake has no repository, so a
// spelling resolves to itself unless the test declared that two spellings are one
// commit: the pair a gate that compares commits must tell apart from two commits.
func (g *fakeGit) Resolve(root, ref string) (string, error) {
	g.resolveCalls++
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return "", errors.New("no ref to resolve")
	}
	if resolved, ok := g.commits[trimmed]; ok {
		return resolved, nil
	}
	return trimmed, nil
}

// Candidate is the one read: it records every call, because "the fence, the
// lens class and the proof tree describe the same bytes" is the property.
func (g *fakeGit) Candidate(root, base string) (string, []string, string, error) {
	g.candidateCalls++
	g.bases = append(g.bases, base)
	if candidate, ok := g.candidateByBase[base]; ok {
		tree := candidate.tree
		if tree == "" {
			tree = g.tree
		}
		return tree, candidate.paths, candidate.diff, candidate.err
	}
	if g.changedErr != nil && base != check.EmptyTree {
		return "", nil, "", g.changedErr
	}
	if err, ok := g.diffErrByBase[base]; ok {
		return "", nil, "", err
	}
	if g.diffErr != nil {
		return "", nil, "", g.diffErr
	}
	return g.tree, g.changed, g.diff, nil
}

// StagedCandidate defaults to the worktree answer until a test declares a
// different index snapshot.
func (g *fakeGit) StagedCandidate(root, base string) (string, []string, string, error) {
	g.stagedCandidateCalls++
	g.stagedBases = append(g.stagedBases, base)
	if g.stagedCandidate != nil {
		tree := g.stagedCandidate.tree
		if tree == "" {
			tree = g.tree
		}
		return tree, g.stagedCandidate.paths, g.stagedCandidate.diff, g.stagedCandidate.err
	}
	return g.Candidate(root, base)
}

func (g *fakeGit) StagedFile(root, path string) ([]byte, bool, error) {
	g.stagedFileCalls++
	if g.stagedFiles == nil {
		return nil, false, nil
	}
	key := filepath.Join(root, filepath.FromSlash(path))
	exists, err := g.stagedFiles.Exists(key)
	if err != nil || !exists {
		return nil, false, err
	}
	data, err := g.stagedFiles.Read(key)
	return data, true, err
}

// StagedFiles answers the batched question the artifact decode asks, and counts
// it: every artifact of one commit is one question (0377).
func (g *fakeGit) StagedFiles(root string, paths []string) (map[string][]byte, error) {
	g.stagedBatchCalls++
	got := make(map[string][]byte, len(paths))
	if g.stagedFiles == nil {
		return got, nil
	}
	for _, path := range paths {
		key := filepath.Join(root, filepath.FromSlash(path))
		exists, err := g.stagedFiles.Exists(key)
		if err != nil {
			return nil, err
		}
		if !exists {
			continue
		}
		data, err := g.stagedFiles.Read(key)
		if err != nil {
			return nil, err
		}
		got[path] = data
	}
	return got, nil
}

func (g *fakeGit) StagedList(root, dir string) ([]string, error) {
	if g.stagedFiles == nil {
		return nil, nil
	}
	return g.stagedFiles.List(filepath.Join(root, filepath.FromSlash(dir)))
}

func (g *fakeGit) Between(root, from, to string) ([]string, error) {
	g.betweenCalls++
	if g.betweenErr != nil {
		return nil, g.betweenErr
	}
	if paths, ok := g.betweenByFrom[from]; ok {
		return paths, nil
	}
	return g.between, nil
}

// CommitTrees answers the range's commit trees: the trees a documents-only close may
// reuse a verification from (0382).
func (g *fakeGit) CommitTrees(root, base string) ([]string, error) {
	if g.commitTreesErr != nil {
		return nil, g.commitTreesErr
	}
	return g.commitTrees, nil
}

func (g *fakeGit) BlobHash(root, path string) (string, error) {
	if g.blobErr != nil {
		return "", g.blobErr
	}
	return g.blobs[path], nil
}

func (g *fakeGit) StagedBlobHash(root, path string) (string, error) {
	if g.stagedBlobs != nil || g.stagedBlobErr != nil {
		if g.stagedBlobErr != nil {
			return "", g.stagedBlobErr
		}
		return g.stagedBlobs[path], nil
	}
	return g.BlobHash(root, path)
}

func (g *fakeGit) AddedDeps(root, base string) ([]string, error) { return g.deps, nil }

func (g *fakeGit) StagedAddedDeps(root, base string) ([]string, error) {
	if g.stagedDeps != nil || g.stagedDepsErr != nil {
		return g.stagedDeps, g.stagedDepsErr
	}
	return g.AddedDeps(root, base)
}

// Messages answers the commits the range carries. An unset fixture carries a
// valid reasoned none so strict tests start from a valid declaration; a test
// about missing or malformed lines seeds those messages explicitly.
func (g *fakeGit) Messages(root, base string) ([]string, error) {
	if g.messagesErr != nil {
		return nil, g.messagesErr
	}
	if g.messages == nil {
		return []string{"fixture commit\n\nRisk: none - the fixture declares no named risk\n"}, nil
	}
	return g.messages, nil
}

// MergeBase answers the fork point a document-less change is measured from.
func (g *fakeGit) MergeBase(root, ref string) (string, error) {
	if g.mergeBaseErr != nil {
		return "", g.mergeBaseErr
	}
	if g.mergeBase != "" {
		return g.mergeBase, nil
	}
	return g.tree, nil
}

// Ancestor answers the ancestry question the review gate asks about a verdict's
// base, or "no" when the test declared nothing.
func (g *fakeGit) Ancestor(root, older, newer string) (bool, error) {
	g.ancestorCalls++
	if g.ancestor == nil {
		return false, nil
	}
	return g.ancestor(older, newer)
}

// OnDefaultBranch answers whether HEAD belongs to the branch that follows the
// base. The fake is a branch unless a test says otherwise: the door is meant to
// be the ordinary case, and a refusal is the case a test has to name.
func (g *fakeGit) OnDefaultBranch(root, base string) (string, bool, error) {
	if g.onDefaultErr != nil {
		return "", false, g.onDefaultErr
	}
	return g.defaultBranch, g.onDefault, nil
}

// Branch names the branch HEAD is on. The fake starts with no name -a detached
// HEAD- because only a test that is about the branch has to declare one.
func (g *fakeGit) Branch(root string) (string, error) {
	return g.branch, g.branchErr
}

// FileAt answers the fence of a ref, or the reason the ref could not be read.
func (g *fakeGit) FileAt(root, rev, path string) ([]byte, bool, error) {
	if g.fileAtErr != nil {
		return nil, false, g.fileAtErr
	}
	data, ok := g.filesAt[rev+":"+path]
	if !ok {
		return nil, false, nil
	}
	return []byte(data), true, nil
}

func (g *fakeGit) Ignored(root, path string) (bool, error) {
	g.ignoredAs = append(g.ignoredAs, path)
	if g.ignoredErr != nil {
		return false, g.ignoredErr
	}
	return g.ignored, nil
}

// fakeShell is the Shell port: it reports the run it was asked for.
type fakeShell struct {
	output   string
	stderr   string
	exitCode int
	timedOut bool
	err      error
	delay    time.Duration

	// runs, when set, answers the calls in order and then falls back to the
	// fields above. The undo row and the proof are two runs of one command, and a
	// fake with one answer would make the second prove the first.
	runs []fakeRun

	command  string
	dir      string
	timeout  int
	wasAsked bool
	// streamed records whether the run was given a writer, and it writes the
	// same bytes it reports: the contract of RunStream is that what the command
	// prints reaches the writer while it is captured.
	streamed bool
}

// fakeRun is one scripted answer of the shell.
type fakeRun struct {
	output   string
	stderr   string
	exitCode int
	timedOut bool
	err      error
}

func (s *fakeShell) Run(dir, command string, timeoutSeconds int) (string, string, int, bool, error) {
	return s.RunStream(dir, command, timeoutSeconds, nil)
}

func (s *fakeShell) RunStream(dir, command string, timeoutSeconds int, w io.Writer) (string, string, int, bool, error) {
	s.wasAsked = true
	s.dir = dir
	s.command = command
	s.timeout = timeoutSeconds
	s.streamed = w != nil
	if s.delay > 0 {
		time.Sleep(s.delay)
	}

	output, stderr, code, timedOut, err := s.output, s.stderr, s.exitCode, s.timedOut, s.err
	if len(s.runs) > 0 {
		next := s.runs[0]
		s.runs = s.runs[1:]
		output, stderr, code, timedOut, err = next.output, next.stderr, next.exitCode, next.timedOut, next.err
	}
	if w != nil {
		if _, err := io.WriteString(w, output+stderr); err != nil {
			return "", "", 0, false, err
		}
	}
	return output, stderr, code, timedOut, err
}

// completeBrief is the smallest brief that passes brief.Parse and Missing.
const completeBrief = `# turnos

## Qué tiene que existir
- reservar turnos

## Listo cuando
- reservo un turno y aparece en la agenda

## NO incluye (primera versión)
- pagos
`

// featureDoc is a task document with the given history lines.
func featureDoc(history ...string) string {
	return taskdoc.TaskDoc{
		Title:        "turnos",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
		History:      history,
	}.Render()
}

// proofFile is a proof produced from tree with output.
func proofFile(tree, command, output string) string {
	return proof.Render(proof.Proof{Tree: tree, Command: command, Output: output})
}

// proofOfFeature is the proof a green run writes for the fixture feature: the
// command and its output, plus the requirements the run claims to cover -the one
// R1 the fixture declares.
func proofOfFeature(tree, command, output string) string {
	return proof.Render(proof.Proof{Tree: tree, Command: command, Toolchain: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH, Covers: []string{"R1"}, Output: output})
}

// readyFiles is the base every blocked case breaks in exactly one place.
func readyFiles() map[string]string {
	return map[string]string{
		"brief.md":                 completeBrief,
		"odd/tasks/0007-turnos.md": featureDoc(`L1 · "reservar turnos"`),
		"odd/fence.toml":           "",
		"proof/0007-turnos.txt":    proofFile(currentTree, "go test ./...", "ok\n"),
		"proof/0007-turnos.undone.txt": undone.Render(undone.Evidence{
			Tree:    currentTree,
			Command: "go test ./...",
			Verdict: undone.Noticed,
			Output:  "--- FAIL: TestTurno\n",
		}),
		"odd/profile.toml": `name = "novato"`,
	}
}

// closedFiles is readyFiles with the feature's only step done: the tree that closes
// a feature is the one that owes the proof, so a test about the proof gate closes it.
func closedFiles() map[string]string {
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc("", true)
	return files
}

// run evaluates the current state: no --run, no --proof.
func run(t *testing.T, files *fakeFiles, git *fakeGit, opts check.Options) check.Result {
	t.Helper()
	opts.Dir = dir
	opts.Store = store
	if opts.Base == "" {
		opts.Base = "HEAD"
	}
	if opts.TimeoutSeconds == 0 {
		opts.TimeoutSeconds = 120
	}
	if opts.Message != "" && git.stagedFiles == nil {
		git.stagedFiles = files
	}
	result := check.Run(opts, files, git, &fakeShell{})
	// A refusal never names the invocation that just ran: `odachi check` asks the
	// same question and changes nothing, and naming it was the dead end ADR 0060
	// records. Every refusal this package builds passes through here, so the suite
	// fails the day one names the verb back (0384).
	if result.Code != 0 && strings.TrimSpace(result.Next) == "odachi check" {
		t.Errorf("Next = %q for a blocked result: it names the invocation that just refused, and running it changes nothing", result.Next)
	}
	return result
}

// twoRequirementDoc is a feature that declares two requirements, with the given
// steps: the shape of a plan that promises more than it lists.
func twoRequirementDoc(steps ...taskdoc.Step) string {
	return taskdoc.TaskDoc{
		Title: "turnos",
		Requirements: []taskdoc.Requirement{
			{ID: "R1", Text: "reservar turnos"},
			{ID: "R2", Text: "cancelar turnos"},
		},
		DoneWhen: []string{"reservo un turno", "cancelo un turno"},
		Steps:    steps,
		History:  []string{`L1 · "reservar turnos y cancelar turnos"`},
	}.Render()
}

// TestARequirementNoStepNamesBlocksTheClose: the feature closes when every step is
// done, and a close ships the vision. A requirement the plan never named would ship
// unbuilt, and nothing else in the gate reads the requirements.
func TestARequirementNoStepNamesBlocksTheClose(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(twoRequirementDoc(
		taskdoc.Step{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: "abc1234"},
	))

	got := run(t, files, &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.NeedsWork) {
		t.Fatalf("Code = %d, want %d (message %q)", got.Code, gate.NeedsWork, got.Message)
	}
	if got.Reason != gate.ReasonUnplanned {
		t.Fatalf("reason %q, want %q", got.Reason, gate.ReasonUnplanned)
	}
	for _, want := range []string{"R2", "no step names it"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("the message does not say %q: %s", want, got.Message)
		}
	}
	if !strings.Contains(got.Next, "--req R2") {
		t.Errorf("next must name the plan command for R2, got %q", got.Next)
	}
}

// TestEveryRequirementPlannedCloses: the same feature, with a step per
// requirement, closes with the proof it has.
func TestEveryRequirementPlannedCloses(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(twoRequirementDoc(
		taskdoc.Step{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: "abc1234"},
		taskdoc.Step{ID: "T2", Text: "cancelar un turno", Requirement: "R2", Done: true, Commit: "def5678"},
	))

	got := run(t, files, &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want %d (message %q, next %q)", got.Code, gate.Ready, got.Message, got.Next)
	}
}

// TestACloseThatJustRanTheCommandReadsTheProofItWrote: the note describes the proof
// that stands, not the one this run replaced. A first close whose run writes covers
// for every requirement says nothing, and a note computed from the empty proof it
// replaced would contradict the file it just wrote.
func TestACloseThatJustRanTheCommandReadsTheProofItWrote(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(twoRequirementDoc(
		taskdoc.Step{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: "abc1234"},
		taskdoc.Step{ID: "T2", Text: "cancelar un turno", Requirement: "R2", Done: true, Commit: "def5678"},
	))
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 45},
		files, &fakeGit{tree: currentTree}, &fakeShell{output: "ok\n"})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a green run on the closing tree is ready, got %d: %s", got.Code, got.Message)
	}
	for _, line := range got.Lines {
		if strings.Contains(line, "does not declare") {
			t.Fatalf("the note contradicts the proof this run wrote: %v", got.Lines)
		}
	}
}

// TestACloseNamesTheRequirementItsProofDoesNotDeclare: the proof claims R1 and the
// feature declares R1 and R2. The close says so and stays ready: the line is the
// agent's claim, and giving a claim the weight of a test is the illusion this gate
// refuses.
func TestACloseNamesTheRequirementItsProofDoesNotDeclare(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(twoRequirementDoc(
		taskdoc.Step{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: "abc1234"},
		taskdoc.Step{ID: "T2", Text: "cancelar un turno", Requirement: "R2", Done: true, Commit: "def5678"},
	))
	files.files[filepath.Join(dir, "proof", "0007-turnos.txt")] = []byte(
		proof.Render(proof.Proof{Tree: currentTree, Command: "go test ./...", Covers: []string{"R1"}, Output: "ok\n"}))

	got := run(t, files, &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("a claim the proof omits does not block, got %d: %s", got.Code, got.Message)
	}
	found := ""
	for _, line := range got.Lines {
		if strings.Contains(line, "does not declare covering R2") {
			found = line
		}
	}
	if found == "" {
		t.Fatalf("the close must name R2 as undeclared, got %v", got.Lines)
	}
	if !strings.Contains(found, "agent's claim") {
		t.Errorf("the note must say the line is a claim, not evidence: %q", found)
	}
}

// TestACloseWhoseProofDeclaresEveryRequirementIsQuiet: the same feature, with a
// proof that claims both. No note, because there is nothing missing to say.
func TestACloseWhoseProofDeclaresEveryRequirementIsQuiet(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(twoRequirementDoc(
		taskdoc.Step{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: "abc1234"},
		taskdoc.Step{ID: "T2", Text: "cancelar un turno", Requirement: "R2", Done: true, Commit: "def5678"},
	))
	files.files[filepath.Join(dir, "proof", "0007-turnos.txt")] = []byte(
		proof.Render(proof.Proof{Tree: currentTree, Command: "go test ./...", Covers: []string{"R1", "R2"}, Output: "ok\n"}))

	got := run(t, files, &fakeGit{tree: currentTree}, check.Options{})

	for _, line := range got.Lines {
		if strings.Contains(line, "does not declare") {
			t.Fatalf("a proof that declares both must say nothing: %v", got.Lines)
		}
	}
}

// TestAnOpenFeatureOwesNoStepForEveryRequirement: mid-feature the list is empty on
// purpose. The fixture is the one that can tell: the feature declares R2 and no step
// names it at all, and it is still open because T2 is not done. A gate that computed
// the list for every feature would block here and stay green in a fixture that planned
// every requirement anyway.
func TestAnOpenFeatureOwesNoStepForEveryRequirement(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(twoRequirementDoc(
		taskdoc.Step{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: "abc1234"},
		taskdoc.Step{ID: "T2", Text: "reservar dos turnos", Requirement: "R1"},
	))

	got := run(t, files, &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("an open feature is ready for a step, got %d (message %q)", got.Code, got.Message)
	}
}

// TestTheBlockNamesTheOpenQuestions: the gate counts them; the task doc knows the
// words. A block that says "1 unanswered question" and hands a bare `ask` sends the
// human to read the file to discover the question and to guess the command that
// answers it.
func TestTheBlockNamesTheOpenQuestions(t *testing.T) {
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = featureDoc(
		`L1 · PREGUNTA P1 · "¿Los turnos se pueden cancelar?"`,
		`L2 · PREGUNTA P2 · "¿Quién puede cancelar?"`,
	)

	got := run(t, newFakeFiles(files), &fakeGit{tree: currentTree}, check.Options{})

	lines := strings.Join(got.Lines, "\n")
	for _, want := range []string{
		"2 unanswered questions",
		`P1 · "¿Los turnos se pueden cancelar?"`,
		`P2 · "¿Quién puede cancelar?"`,
		`next: odachi ask --answer "<answer>" --for P1`,
	} {
		if !strings.Contains(lines, want) {
			t.Errorf("the block does not say %q:\n%s", want, lines)
		}
	}
	if got.Next != `odachi ask --answer "<answer>" --for P1` {
		t.Errorf("Next = %q, want the form that answers the first question", got.Next)
	}
}

// TestTheEightResults is the whole gate table through the app: ready, no brief,
// brief incomplete, out of scope, open question, missing proof, stale proof and
// failed proof.
func TestTheEightResults(t *testing.T) {
	outOfScope := readyFiles()
	outOfScope["odd/fence.toml"] = `[[rule]]
not   = "pagos"
paths = ["payment*", "**/payments/**"]
deps  = ["stripe"]
`

	openQuestion := readyFiles()
	openQuestion["odd/tasks/0007-turnos.md"] = featureDoc(`L1 · PREGUNTA P1 · "¿Los turnos se pueden cancelar?"`)

	staleProof := closedFiles()
	staleProof["proof/0007-turnos.txt"] = proofFile(otherTree, "go test ./...", "ok\n")

	missingProof := closedFiles()
	delete(missingProof, "proof/0007-turnos.txt")

	noBrief := readyFiles()
	delete(noBrief, "brief.md")

	incompleteBrief := readyFiles()
	incompleteBrief["brief.md"] = "# turnos\n\n## Qué tiene que existir\n- reservar turnos\n"

	tests := []struct {
		name    string
		files   map[string]string
		git     *fakeGit
		opts    check.Options
		shell   *fakeShell
		code    int
		reason  string
		message string
		next    string
	}{
		{
			name:    "ready",
			files:   readyFiles(),
			git:     &fakeGit{tree: currentTree},
			code:    int(gate.Ready),
			reason:  gate.ReasonReady,
			message: "ready: there is proof for this tree",
		},
		{
			name:    "no brief",
			files:   noBrief,
			git:     &fakeGit{tree: currentTree},
			code:    int(gate.NeedsDecision),
			reason:  gate.ReasonNoBrief,
			message: "there is no brief: we do not know yet what must exist",
			next:    "odachi start",
		},
		{
			name:    "brief incomplete",
			files:   incompleteBrief,
			git:     &fakeGit{tree: currentTree},
			code:    int(gate.NeedsDecision),
			reason:  gate.ReasonBriefIncomplete,
			message: "the brief is incomplete: missing done when",
			next:    "odachi start",
		},
		{
			name:    "out of scope",
			files:   outOfScope,
			git:     &fakeGit{tree: currentTree, changed: []string{"internal/payments/stripe.go"}},
			code:    int(gate.NeedsDecision),
			reason:  gate.ReasonOutOfScope,
			message: "out of scope: pagos: internal/payments/stripe.go",
			next:    "odachi ask \"<your decision>\"",
		},
		{
			name:    "open question",
			files:   openQuestion,
			git:     &fakeGit{tree: currentTree},
			code:    int(gate.NeedsDecision),
			reason:  gate.ReasonOpenQuestion,
			message: "1 unanswered question",
			next:    `odachi ask --answer "<answer>" --for P1`,
		},
		{
			name:    "missing proof",
			files:   missingProof,
			git:     &fakeGit{tree: currentTree},
			code:    int(gate.NeedsWork),
			reason:  gate.ReasonProofMissing,
			message: "the proof for this change is missing",
			next:    `odachi check --run "<command>"`,
		},
		{
			name:    "stale proof",
			files:   staleProof,
			git:     &fakeGit{tree: currentTree},
			code:    int(gate.NeedsWork),
			reason:  gate.ReasonProofStale,
			message: "the proof is from another state of the code",
			next:    `odachi check --run "go test ./..."`,
		},
		{
			name:    "failed proof",
			files:   readyFiles(),
			git:     &fakeGit{tree: currentTree},
			opts:    check.Options{Run: "go test ./..."},
			shell:   &fakeShell{output: "ok\nFAIL github.com/biggs-100/odachi 0.02s\n", exitCode: 1},
			code:    int(gate.NeedsWork),
			reason:  gate.ReasonProofFailed,
			message: "the proof failed: FAIL github.com/biggs-100/odachi 0.02s",
			next:    `odachi check --run "go test ./..."`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := newFakeFiles(tc.files)
			shell := tc.shell
			if shell == nil {
				shell = &fakeShell{}
			}
			opts := tc.opts
			opts.Dir = dir
			if opts.Base == "" {
				opts.Base = "HEAD"
			}
			if opts.TimeoutSeconds == 0 {
				opts.TimeoutSeconds = 120
			}

			got := check.Run(opts, files, tc.git, shell)

			if got.Code != tc.code {
				t.Errorf("Code = %d, want %d (reason %q, message %q)", got.Code, tc.code, got.Reason, got.Message)
			}
			if got.Reason != tc.reason {
				t.Errorf("Reason = %q, want %q", got.Reason, tc.reason)
			}
			if got.Message != tc.message {
				t.Errorf("Message = %q, want %q", got.Message, tc.message)
			}
			if got.Next != tc.next {
				t.Errorf("Next = %q, want %q", got.Next, tc.next)
			}
			if strings.Contains(got.Message, "\n") {
				t.Errorf("Message must be one line, got %q", got.Message)
			}
			if got.Code != int(gate.Ready) && got.Next == "" {
				t.Errorf("blocked result %q has no Next", tc.name)
			}
		})
	}
}

// check writes nothing: not the brief, not the fence, not the profile. The only
// write in the whole command is the proof --run creates.
func TestCheckWritesNothingWithoutRun(t *testing.T) {
	files := newFakeFiles(readyFiles())

	check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120}, files, &fakeGit{tree: currentTree}, &fakeShell{})

	if len(files.writes) != 0 {
		t.Errorf("check wrote %v, want no writes", files.writes)
	}
	if len(files.backups) != 0 {
		t.Errorf("check backed up %v, want no backups", files.backups)
	}
}

// --run captures the command and writes the proof of the current feature, with
// the tree and the command in the header and the output verbatim.
func TestRunWritesTheProofOfTheCurrentFeature(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	git := &fakeGit{tree: currentTree}
	shell := &fakeShell{output: "ok  github.com/biggs-100/odachi 0.02s\n"}

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 45}, files, git, shell)

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want 0 (reason %q, message %q)", got.Code, got.Reason, got.Message)
	}
	if !shell.wasAsked {
		t.Fatal("the shell was never asked to run the command")
	}
	if shell.command != "go test ./..." {
		t.Errorf("ran %q, want the --run command", shell.command)
	}
	if shell.timeout != 45 {
		t.Errorf("timeout = %d seconds, want 45", shell.timeout)
	}

	wantPath := filepath.Join(dir, "proof", "0007-turnos.txt")
	if !slices.Contains(files.writes, wantPath) {
		t.Fatalf("writes = %v, want %s", files.writes, wantPath)
	}
	for _, write := range files.writes {
		if !strings.HasPrefix(write, filepath.Join(dir, "proof")+string(filepath.Separator)) {
			t.Errorf("check wrote %s, want nothing outside proof/", write)
		}
	}

	want := proofOfFeature(currentTree, "go test ./...", "ok  github.com/biggs-100/odachi 0.02s\n")
	if string(files.files[wantPath]) != want {
		t.Errorf("proof =\n%q\nwant\n%q", files.files[wantPath], want)
	}
	if !strings.Contains(got.Message, "ready") {
		t.Errorf("Message = %q, want the ready sentence", got.Message)
	}
}

// TestAnEmptyProofIsReadyWithAWarning: a command that exits 0 and prints nothing
// is the tree's proof, and the gate stays ready; the report says the evidence is
// empty instead of hiding it behind a green line.
func TestAnEmptyProofIsReadyWithAWarning(t *testing.T) {
	proofPath := filepath.Join(dir, "proof", "0007-turnos.txt")

	warned := func(t *testing.T, lines []string) {
		t.Helper()
		for _, line := range lines {
			if strings.Contains(line, "warning: the proof produced no output") {
				return
			}
		}
		t.Fatalf("Lines = %q, want the empty-proof warning", lines)
	}

	t.Run("check --run", func(t *testing.T) {
		files := newFakeFiles(readyFiles())
		delete(files.files, proofPath)

		got := check.Run(check.Options{Dir: dir, Store: store, Run: "exit 0", Base: "HEAD", TimeoutSeconds: 45},
			files, &fakeGit{tree: currentTree}, &fakeShell{output: ""})
		if got.Code != int(gate.Ready) {
			t.Fatalf("Code = %d, want 0 (reason %q, message %q)", got.Code, got.Reason, got.Message)
		}
		warned(t, got.Lines)
	})

	t.Run("recorded proof", func(t *testing.T) {
		files := newFakeFiles(readyFiles())
		files.files[proofPath] = []byte(proofOfFeature(currentTree, "exit 0", ""))

		got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 45},
			files, &fakeGit{tree: currentTree}, &fakeShell{})
		if got.Code != int(gate.Ready) {
			t.Fatalf("Code = %d, want 0 (reason %q, message %q)", got.Code, got.Reason, got.Message)
		}
		warned(t, got.Lines)
	})
}

// TestTheProofKeepsBothStreams: a proof is what the command said. The test
// verdict goes to stdout and build errors to stderr; hiding either would
// make the proof a partial quotation.
func TestTheProofKeepsBothStreams(t *testing.T) {
	files := newFakeFiles(readyFiles())
	git := &fakeGit{tree: currentTree}
	shell := &fakeShell{output: "ok  github.com/biggs-100/odachi 0.02s\n", stderr: "warning: one test was skipped\n"}

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 45}, files, git, shell)
	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}

	wantPath := filepath.Join(dir, "proof", "0007-turnos.txt")
	want := proofOfFeature(currentTree, "go test ./...", "ok  github.com/biggs-100/odachi 0.02s\nwarning: one test was skipped\n")
	if string(files.files[wantPath]) != want {
		t.Errorf("proof =\n%q\nwant\n%q", files.files[wantPath], want)
	}
}

// TestTheProofStreamsWhileItRunsAndKeepsOneCopy: the proof is written when the
// command ends, so a human watching a lock sees nothing until it is too late. The
// run writes what the command prints to the writer it was given, and the proof
// carries the same bytes once - a stream is a window, not a second copy.
func TestTheProofStreamsWhileItRunsAndKeepsOneCopy(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	git := &fakeGit{tree: currentTree}
	shell := &fakeShell{output: "ok  github.com/biggs-100/odachi 0.02s\n"}
	var streamed strings.Builder

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "go test ./...", Base: "HEAD", TimeoutSeconds: 45, Out: &streamed}, files, git, shell)
	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if !shell.streamed {
		t.Fatal("the run was given no writer: a proof run must be watchable")
	}
	if streamed.String() != shell.output {
		t.Errorf("stream = %q, want the command's own output %q", streamed.String(), shell.output)
	}

	wantPath := filepath.Join(dir, "proof", "0007-turnos.txt")
	want := proofOfFeature(currentTree, "go test ./...", shell.output)
	if string(files.files[wantPath]) != want {
		t.Errorf("proof =\n%q\nwant one copy of the output\n%q", files.files[wantPath], want)
	}
}

// The proof says which session produced it. It is the only way a later gate can
// tell a verdict by another model from one the same model wrote about itself.
func TestTheProofNamesTheSessionThatRanIt(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))

	check.Run(check.Options{Dir: dir, Store: store, Run: "echo ok", Base: "HEAD", TimeoutSeconds: 120,
		Model: "provider/model#variant"}, files, &fakeGit{tree: currentTree}, &fakeShell{output: "ok\n"})

	body := string(files.files[filepath.Join(dir, "proof", "0007-turnos.txt")])
	parsed, err := proof.Parse(body)
	if err != nil {
		t.Fatalf("the written proof does not parse: %v", err)
	}
	if parsed.Model != "provider/model#variant" {
		t.Errorf("Model = %q, want the session that ran it", parsed.Model)
	}
	if parsed.Output != "ok\n" {
		t.Errorf("Output = %q, want the verbatim output", parsed.Output)
	}
}

// --run keeps the evidence out of the tree it describes, so two runs on the
// same source tree hash the same worktree.
func TestRunWritesTheProofIgnoreFile(t *testing.T) {
	files := newFakeFiles(readyFiles())

	check.Run(check.Options{Dir: dir, Store: store, Run: "echo ok", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{output: "ok\n"})

	ignore := filepath.Join(dir, "proof", ".gitignore")
	content, ok := files.files[ignore]
	if !ok {
		t.Fatalf("proof/.gitignore was not written; writes: %v", files.writes)
	}
	if !strings.Contains(string(content), "*") {
		t.Errorf("proof/.gitignore = %q, want the proof files ignored", content)
	}

	// A second run finds it and does not write it again.
	files.writes = nil
	check.Run(check.Options{Dir: dir, Store: store, Run: "echo ok", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{output: "ok\n"})
	if slices.Contains(files.writes, ignore) {
		t.Errorf("a rerun rewrote %s, want it written once", ignore)
	}
}

// Two runs on the same source tree produce the same proof bytes: no timestamp,
// no absolute path, nothing that changes between runs.
func TestTwoRunsOnTheSameTreeProduceTheSameProof(t *testing.T) {
	first := newFakeFiles(readyFiles())
	delete(first.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	second := newFakeFiles(readyFiles())
	delete(second.files, filepath.Join(dir, "proof", "0007-turnos.txt"))

	shell := &fakeShell{output: "ok\n"}
	opts := check.Options{Dir: dir, Store: store, Run: "echo ok", Base: "HEAD", TimeoutSeconds: 120}

	check.Run(opts, first, &fakeGit{tree: currentTree}, shell)
	check.Run(opts, second, &fakeGit{tree: currentTree}, shell)

	path := filepath.Join(dir, "proof", "0007-turnos.txt")
	if string(first.files[path]) != string(second.files[path]) {
		t.Errorf("two runs produced different proofs:\n%q\nvs\n%q", first.files[path], second.files[path])
	}
}

// A failing command is a failed proof: exit 1, the last line the command said,
// and the same command as the continuation. Nothing is written as a proof.
func TestFailingRunDoesNotWriteAProof(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "exit 1", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{output: "boom\nla que importa\n\n", exitCode: 1})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonProofFailed {
		t.Fatalf("Code/Reason = %d/%q, want 1/%q", got.Code, got.Reason, gate.ReasonProofFailed)
	}
	if got.Message != "the proof failed: la que importa" {
		t.Errorf("Message = %q, want the last non-empty output line", got.Message)
	}
	if got.Next != `odachi check --run "exit 1"` {
		t.Errorf("Next = %q, want the same command", got.Next)
	}
	for _, write := range files.writes {
		if strings.HasSuffix(write, "0007-turnos.txt") {
			t.Errorf("a failed run wrote the proof %s: a failed command is not evidence", write)
		}
	}
}

func TestTimedOutRunSaysHowLongItWaited(t *testing.T) {
	files := newFakeFiles(readyFiles())

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "sleep 60", Base: "HEAD", TimeoutSeconds: 7},
		files, &fakeGit{tree: currentTree}, &fakeShell{timedOut: true, exitCode: -1})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonProofFailed {
		t.Fatalf("Code/Reason = %d/%q, want 1/%q", got.Code, got.Reason, gate.ReasonProofFailed)
	}
	if got.Message != "the proof did not finish in 7s" {
		t.Errorf("Message = %q, want %q", got.Message, "the proof did not finish in 7s")
	}
	if got.Next != `odachi check --run "sleep 60" --timeout 14` {
		t.Errorf("Next = %q, want the same command with twice the wait", got.Next)
	}
	for _, write := range files.writes {
		if strings.HasSuffix(write, "0007-turnos.txt") {
			t.Errorf("a timed-out run wrote the proof %s", write)
		}
	}
}

// TestFailingRunKeepsTheWholeOutput: the message is one line because a terminal
// is one line; the output goes to proof/<feature>.failed.txt so the failing
// test, the assertion and the build error are still there when the line is not
// enough.
func TestFailingRunKeepsTheWholeOutput(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "exit 1", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree},
		&fakeShell{output: "--- FAIL: TestX\nboom\nla que importa\n", stderr: "detalle del build\n", exitCode: 1})

	rel := "proof/0007-turnos.failed.txt"
	body, ok := files.files[filepath.Join(dir, "proof", "0007-turnos.failed.txt")]
	if !ok {
		t.Fatalf("the failed run kept no output; writes: %v", files.writes)
	}
	text := string(body)
	for _, want := range []string{"# failed " + currentTree, "# command exit 1", "# exit 1", "--- FAIL: TestX", "boom", "la que importa", "detalle del build"} {
		if !strings.Contains(text, want) {
			t.Errorf("the failed output does not carry %q:\n%s", want, text)
		}
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "output: "+rel) {
		t.Errorf("the gate does not name the failed output:\n%s", lines)
	}
	if strings.Contains(lines, "proof/0007-turnos.txt") {
		t.Errorf("the gate names a green proof that does not exist:\n%s", lines)
	}
}

// TestFailedRunWithoutItsEvidenceNamesNoPath: keeping the output is best effort.
// When the file cannot be written the gate still fails with its one line and its
// next command, and it names no path: an "output:" line would send the human to
// a file that is not there.
func TestFailedRunWithoutItsEvidenceNamesNoPath(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	files.denyWrite = func(path string) error {
		if strings.HasSuffix(path, ".failed.txt") {
			return errors.New("disco lleno")
		}
		return nil
	}

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "exit 1", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree},
		&fakeShell{output: "--- FAIL: TestX\nla que importa\n", exitCode: 1})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonProofFailed {
		t.Fatalf("Code/Reason = %d/%q, want %d/%q (the run failed either way)",
			got.Code, got.Reason, int(gate.NeedsWork), gate.ReasonProofFailed)
	}
	if !strings.Contains(got.Message, "la que importa") {
		t.Errorf("Message = %q, want the last line of the output: it is the only evidence left", got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	if strings.Contains(lines, "output:") {
		t.Errorf("the gate names evidence it could not write:\n%s", lines)
	}
	if !strings.Contains(lines, "next: ") {
		t.Errorf("the gate lost the command that resolves it:\n%s", lines)
	}
	for _, write := range files.writes {
		if strings.HasSuffix(write, ".failed.txt") {
			t.Errorf("a refused write was recorded as written: %s", write)
		}
	}
}

func TestTimedOutRunKeepsTheOutputToo(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "sleep 60", Base: "HEAD", TimeoutSeconds: 7},
		files, &fakeGit{tree: currentTree}, &fakeShell{output: "starting\n", timedOut: true, exitCode: -1})

	body := string(files.files[filepath.Join(dir, "proof", "0007-turnos.failed.txt")])
	if !strings.Contains(body, "# timed out") || !strings.Contains(body, "starting") {
		t.Errorf("the timed-out output does not say it timed out or lost the output:\n%s", body)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "proof/0007-turnos.failed.txt") {
		t.Errorf("the gate does not name the timed-out output:\n%s", strings.Join(got.Lines, "\n"))
	}
}

func TestGreenRunRemovesTheStaleFailedFile(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	stale := filepath.Join(dir, "proof", "0007-turnos.failed.txt")
	files.files[stale] = []byte("# failed una-otra\n")

	check.Run(check.Options{Dir: dir, Store: store, Run: "echo ok", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{output: "ok\n"})

	if _, still := files.files[stale]; still {
		t.Errorf("a green run left the stale failed file %s: proof/ must not show a failure beside the proof of the tree that passed", stale)
	}
	for _, write := range files.writes {
		if strings.HasSuffix(write, ".failed.txt") {
			t.Errorf("a green run wrote a failed file: %s", write)
		}
	}
}

// TestProofFlagRefusesTheFailedEvidence: --proof takes evidence already written,
// and the failed file is evidence of the opposite. The refusal names it instead
// of saying "no tree header", because the difference is the whole point.
func TestProofFlagRefusesTheFailedEvidence(t *testing.T) {
	files := newFakeFiles(readyFiles())
	failed := filepath.Join(dir, "manual.failed.txt")
	files.files[failed] = []byte(proof.RenderFailed(proof.Proof{
		Tree:    currentTree,
		Command: "go test ./...",
		Output:  "--- FAIL: TestX\nFAIL\n",
	}, 1, false))

	got := check.Run(check.Options{Dir: dir, Store: store, Proof: "manual.failed.txt", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{})

	if got.Code != int(gate.NeedsWork) {
		t.Fatalf("Code = %d, want %d (a refusal the agent can act on)", got.Code, gate.NeedsWork)
	}
	if !strings.Contains(got.Message, "failed output") {
		t.Errorf("Message = %q, want it to say the file is the failed output of a run", got.Message)
	}
}

// --proof takes a proof an agent or CI already wrote, and refuses one that does
// not say which tree produced it.
func TestProofFlagRefusesAFileWithoutTheHeader(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "manual.txt")] = []byte("ok\n")

	got := check.Run(check.Options{Dir: dir, Store: store, Proof: "manual.txt", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{})

	if got.Code != int(gate.NeedsWork) {
		t.Fatalf("Code = %d, want %d (a refusal the agent can act on)", got.Code, gate.NeedsWork)
	}
	if !strings.Contains(got.Message, "--run") {
		t.Errorf("Message = %q, want it to name --run", got.Message)
	}
	if got.Next == "" || !strings.HasPrefix(got.Next, "odachi ") {
		t.Errorf("Next = %q, want a command that resolves it", got.Next)
	}
}

func TestProofFlagUsesTheGivenProof(t *testing.T) {
	files := newFakeFiles(readyFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	files.files[filepath.Join(dir, "otra.txt")] = []byte(proofFile(currentTree, "go test ./...", "ok\n"))

	got := check.Run(check.Options{Dir: dir, Store: store, Proof: "otra.txt", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want 0 (reason %q, message %q)", got.Code, got.Reason, got.Message)
	}
	if len(files.writes) != 0 {
		t.Errorf("check wrote %v with --proof, want no writes", files.writes)
	}
}

// No task document is not an error: a project can be verified before it has a
// feature. Open questions are zero and the proof lives at a stable path.
func TestNoTaskDocumentMeansZeroOpenQuestions(t *testing.T) {
	files := newFakeFiles(map[string]string{
		"brief.md": completeBrief,
	})

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{})

	if got.Reason != gate.ReasonProofMissing {
		t.Fatalf("Reason = %q, want %q: with no feature there is nothing to have asked", got.Reason, gate.ReasonProofMissing)
	}
}

func TestRunWithoutATaskDocumentStillWritesAProof(t *testing.T) {
	files := newFakeFiles(map[string]string{"brief.md": completeBrief})

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "echo ok", Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{output: "ok\n"})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want 0 (reason %q, message %q)", got.Code, got.Reason, got.Message)
	}
	want := filepath.Join(dir, "proof", "0000-check.txt")
	if !slices.Contains(files.writes, want) {
		t.Errorf("writes = %v, want %s", files.writes, want)
	}
}

// TestTheDefaultTimeoutFitsARealSuite: the suite this project calls its proof
// takes minutes on a real machine -cmd/odachi alone took 207 seconds on
// 2026-11-06, and a full `go test ./...` repeatedly outlived the old 900s
// default on this machine- and a default that kills it is a gate that lies
// about a slow host. The shipped default is the one the resolved
// proof_timeout_s names (1800, 0498): no layer writing the key and no
// --timeout flag hands the runner that budget, and --timeout still tightens
// it for one run (0209, 0217).
func TestTheDefaultTimeoutFitsARealSuite(t *testing.T) {
	if check.DefaultTimeout != 1800 {
		t.Fatalf("DefaultTimeout = %d, want the shipped 1800", check.DefaultTimeout)
	}

	files := newFakeFiles(map[string]string{"brief.md": completeBrief})
	shell := &fakeShell{output: "ok\n"}
	got := check.Run(check.Options{Dir: dir, Store: store, Run: "echo ok", Base: "HEAD"},
		files, &fakeGit{tree: currentTree}, shell)

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want 0 (reason %q, message %q)", got.Code, got.Reason, got.Message)
	}
	if !shell.wasAsked || shell.timeout != 1800 {
		t.Fatalf("the command got %d seconds, want the shipped default 1800", shell.timeout)
	}
}

// TestTheReadyOutputNamesWhatTheChangeAdds: the reviewer sees the scaffolding
// without reading the diff, and the verdict does not move.
func TestTheReadyOutputNamesWhatTheChangeAdds(t *testing.T) {
	files := newFakeFiles(map[string]string{"brief.md": completeBrief})
	shell := &fakeShell{output: "ok\n"}
	diff := "diff --git a/internal/new.go b/internal/new.go\n" +
		"new file mode 100644\n" +
		"index 0000000..e69de29\n" +
		"--- /dev/null\n" +
		"+++ b/internal/new.go\n" +
		"@@ -0,0 +1 @@\n" +
		"+package x\n" +
		"diff --git a/odd/tasks/0224-the-gate.md b/odd/tasks/0224-the-gate.md\n" +
		"new file mode 100644\n" +
		"index 0000000..e69de29\n" +
		"--- /dev/null\n" +
		"+++ b/odd/tasks/0224-the-gate.md\n" +
		"@@ -0,0 +1 @@\n" +
		"+# the gate\n"

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "echo ok", Base: "HEAD"},
		files, &fakeGit{tree: currentTree, changed: []string{"internal/new.go", "go.mod", "odd/tasks/0224-the-gate.md"}, diff: diff}, shell)

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want ready (message %q, lines %q)", got.Code, got.Message, got.Lines)
	}
	joined := strings.Join(got.Lines, "\n")
	for _, want := range []string{
		"adds 1 new file",
		"internal/new.go",
		"dependency files changed",
		"go.mod",
		"name the reason in the PR; why: the gate names the scaffolding",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("the ready output does not say %q:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "odd/tasks/0224-the-gate.md") {
		t.Errorf("the ready output names the task doc as scaffolding:\n%s", joined)
	}
}

// TestTheReadyOutputIsSilentWhenTheChangeAddsNothing: a modified file is not a
// new one, and a diff with no addition and no lockfile says nothing.
func TestTheReadyOutputIsSilentWhenTheChangeAddsNothing(t *testing.T) {
	files := newFakeFiles(map[string]string{"brief.md": completeBrief})
	shell := &fakeShell{output: "ok\n"}
	diff := "diff --git a/internal/old.go b/internal/old.go\n" +
		"--- a/internal/old.go\n" +
		"+++ b/internal/old.go\n" +
		"@@ -1 +1 @@\n" +
		"-a\n" +
		"+b\n"

	got := check.Run(check.Options{Dir: dir, Store: store, Run: "echo ok", Base: "HEAD"},
		files, &fakeGit{tree: currentTree, changed: []string{"internal/old.go"}, diff: diff}, shell)

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want ready (message %q)", got.Code, got.Message)
	}
	joined := strings.Join(got.Lines, "\n")
	for _, not := range []string{"adds ", "dependency files changed"} {
		if strings.Contains(joined, not) {
			t.Errorf("the ready output says %q with nothing added:\n%s", not, joined)
		}
	}
}

// --base "" must not fail: it means "compare against nothing", so every path in
// the worktree counts as new and the fence is still checked.
func TestEmptyBaseComparesAgainstTheEmptyTree(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, filepath.FromSlash(layout.Fence))] = []byte(`[[rule]]
not   = "pagos"
paths = ["**/payments/**"]
`)
	git := &fakeGit{tree: currentTree, changed: []string{"internal/payments/stripe.go"}}

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "", TimeoutSeconds: 120}, files, git, &fakeShell{})

	if got.Reason != gate.ReasonOutOfScope {
		t.Fatalf("Reason = %q, want %q (base \"\" must still run the fence)", got.Reason, gate.ReasonOutOfScope)
	}
	if len(git.bases) == 0 || git.bases[0] != check.EmptyTree {
		t.Errorf("bases asked = %v, want %q", git.bases, check.EmptyTree)
	}
}

// A repository with no commit has no HEAD. That is not a failure: everything
// uncommitted is what the fence compares against.
func TestNoCommitFallsBackToTheEmptyTree(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, filepath.FromSlash(layout.Fence))] = []byte(`[[rule]]
not   = "pagos"
paths = ["**/payments/**"]
`)
	git := &fakeGit{tree: currentTree, changedErr: fmt.Errorf("git diff: exit status 128: unknown revision HEAD")}

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120}, files, git, &fakeShell{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, want 0 (reason %q, message %q)", got.Code, got.Reason, got.Message)
	}
	if !slices.Contains(git.bases, check.EmptyTree) {
		t.Errorf("bases asked = %v, want a fallback to %q", git.bases, check.EmptyTree)
	}
}

// A base the human named and git cannot resolve is a block that names --base,
// not a silent fallback.
func TestUnknownBaseBlocksAndNamesTheFlag(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, filepath.FromSlash(layout.Fence))] = []byte(`[[rule]]
not   = "pagos"
paths = ["**/payments/**"]
`)
	git := &fakeGit{tree: currentTree, changedErr: fmt.Errorf("git diff: exit status 128: unknown revision origin/main")}

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "origin/main", TimeoutSeconds: 120}, files, git, &fakeShell{})

	if got.Code != int(gate.NeedsWork) {
		t.Fatalf("Code = %d, want %d", got.Code, gate.NeedsWork)
	}
	if !strings.Contains(got.Message, "--base") {
		t.Errorf("Message = %q, want it to name --base", got.Message)
	}
	if !strings.Contains(got.Message, "origin/main") {
		t.Errorf("Message = %q, want it to name the base that failed", got.Message)
	}
}

// A brief that exists but cannot be parsed still blocks as incomplete, with the
// parts it is missing, instead of crashing.
func TestUnreadableFenceBlocksWithAHumanSentence(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, filepath.FromSlash(layout.Fence))] = []byte("[[rule]\nnot = \n")

	got := check.Run(check.Options{Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120},
		files, &fakeGit{tree: currentTree}, &fakeShell{})

	if got.Code != int(gate.NeedsWork) {
		t.Fatalf("Code = %d, want %d", got.Code, gate.NeedsWork)
	}
	if !strings.Contains(got.Message, "fence.toml") {
		t.Errorf("Message = %q, want it to name the file", got.Message)
	}
}

// TestCommitMessageReadsTheStagedBrief: an unstaged incomplete draft must not
// hide the complete brief the commit will carry.
func TestCommitMessageReadsTheStagedBrief(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "brief.md")] = []byte("# unfinished draft\n")
	files.files[filepath.Join(dir, "commit-msg")] = []byte("docs: explain reservations\n\nRisk: none - the fixture declares no named risk\n")
	staged := newFakeFiles(readyFiles())
	git := &fakeGit{
		tree:        currentTree,
		stagedFiles: staged,
		stagedCandidate: &fakeCandidate{
			tree: currentTree, paths: []string{"README.md"},
		},
	}

	got := run(t, files, git, check.Options{Message: "commit-msg"})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the staged brief was not read: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
}

// TestCommitMessageReadsTheStagedFence: the policy Git will commit is the policy
// the hook must enforce, not a stricter or looser unstaged draft.
func TestCommitMessageReadsTheStagedFence(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "fence.toml")] = []byte("[[rule]]\nnot = \"Go\"\npaths = [\"**/*.go\"]\n")
	files.files[filepath.Join(dir, "commit-msg")] = []byte("feat: reserve a slot\n\nRisk: none - the fixture declares no named risk\n")
	staged := newFakeFiles(readyFiles())
	git := &fakeGit{
		tree:        currentTree,
		stagedFiles: staged,
		stagedCandidate: &fakeCandidate{
			tree: currentTree, paths: []string{"code.go"},
			diff: "diff --git a/code.go b/code.go\n--- /dev/null\n+++ b/code.go\n@@ -0,0 +1 @@\n+package code\n",
		},
	}

	got := run(t, files, git, check.Options{Message: "commit-msg"})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the hook enforced an unstaged fence: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
}

// TestCommitMessageChecksTheStagedProfileEncoding: a policy file that is valid in
// the worktree but undecodable in the commit must still block the hook.
func TestCommitMessageChecksTheStagedProfileEncoding(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "commit-msg")] = []byte("docs: explain reservations\n\nRisk: none - the fixture declares no named risk\n")
	staged := newFakeFiles(readyFiles())
	staged.files[filepath.Join(dir, "odd", "profile.toml")] = append([]byte{0xEF, 0xBB, 0xBF}, []byte(`name = "novato"`)...)
	git := &fakeGit{
		tree:        currentTree,
		stagedFiles: staged,
		stagedCandidate: &fakeCandidate{
			tree: currentTree, paths: []string{"README.md"},
		},
	}

	got := run(t, files, git, check.Options{Message: "commit-msg"})

	if got.Code != int(gate.NeedsWork) || !strings.Contains(got.Message, "odd/profile.toml") || !strings.Contains(got.Message, "BOM") {
		t.Fatalf("the staged profile encoding was not checked: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
}

// TestCommitMessageRefusesAnUnreadableStagedProject: a staged-tree read failure
// must block the hook, never fall back to the worktree and approve other bytes.
func TestCommitMessageRefusesAnUnreadableStagedProject(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "commit-msg")] = []byte("docs: explain reservations\n\nRisk: none - the fixture declares no named risk\n")
	staged := newFakeFiles(nil)
	staged.err = errors.New("staged index unreadable")
	git := &fakeGit{
		tree:        currentTree,
		stagedFiles: staged,
		stagedCandidate: &fakeCandidate{
			tree: currentTree, paths: []string{"README.md"},
		},
	}

	got := run(t, files, git, check.Options{Message: "commit-msg"})

	if got.Code != int(gate.NeedsWork) || !strings.Contains(got.Message, "staged index unreadable") {
		t.Fatalf("an unreadable staged project did not block: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
}

// TestCommitMessageReadsRealProofOutsideTheStagedTree: proof/ is clone-local
// evidence, not a project file Git will commit. An ignored proof absent from the
// index must still answer the closing hook.
func TestCommitMessageReadsRealProofOutsideTheStagedTree(t *testing.T) {
	files := newFakeFiles(closedFiles())
	files.files[filepath.Join(dir, "commit-msg")] = []byte("docs: close reservations\n\nRisk: none - the fixture declares no named risk\n")
	staged := newFakeFiles(closedFiles())
	delete(staged.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	git := &fakeGit{
		tree:        currentTree,
		stagedFiles: staged,
		stagedCandidate: &fakeCandidate{
			tree: currentTree, paths: []string{"odd/tasks/0007-turnos.md"},
		},
	}

	got := run(t, files, git, check.Options{Message: "commit-msg"})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the hook did not read its real proof: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
}

// TestCommitMessageReadsExplicitRealProofOutsideTheStagedTree: --proof names
// evidence already written on disk. An untracked in-project proof absent from
// the index must stay readable during a commit-message check.
func TestCommitMessageReadsExplicitRealProofOutsideTheStagedTree(t *testing.T) {
	files := newFakeFiles(closedFiles())
	delete(files.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	files.files[filepath.Join(dir, "commit-msg")] = []byte("docs: close reservations\n\nRisk: none - the fixture declares no named risk\n")
	files.files[filepath.Join(dir, "manual.txt")] = []byte(proofFile(currentTree, "go test ./...", "ok\n"))
	staged := newFakeFiles(closedFiles())
	delete(staged.files, filepath.Join(dir, "proof", "0007-turnos.txt"))
	git := &fakeGit{
		tree:        currentTree,
		stagedFiles: staged,
		stagedCandidate: &fakeCandidate{
			tree: currentTree, paths: []string{"odd/tasks/0007-turnos.md"},
		},
	}

	got := run(t, files, git, check.Options{Message: "commit-msg", Proof: "manual.txt"})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the hook did not read its explicit real proof: %d/%q (%s)", got.Code, got.Reason, got.Message)
	}
}

// TestProofNextNamesTheRunWhenTheRunnerRan: a proof gate that would send the
// human to a proof file names the command that regenerates it instead when the
// check was invoked with --run. The recorded file is from a tree that no longer
// stands, so reusing it is the dead end this closes. Without --run -an agent
// carrying a proof- the old hint stays byte for byte, and any other next command
// is never rewritten.
func TestProofNextNamesTheRunWhenTheRunnerRan(t *testing.T) {
	const proofHint = `odachi check --run "<command>"`
	const run = "go test ./..."

	if got, want := check.ProofNext(run, "", proofHint), `odachi check --run "go test ./..."`; got != want {
		t.Errorf("ProofNext with a run = %q, want %q", got, want)
	}
	if got := check.ProofNext(run, "", "odachi start"); got != "odachi start" {
		t.Errorf("ProofNext rewrote an unrelated next: %q", got)
	}
	if got := check.ProofNext("", "", proofHint); got != proofHint {
		t.Errorf("ProofNext without a run = %q, want %q", got, proofHint)
	}
}

// TestProofNextNamesTheRecordedCommandForTheHook: the commit-msg hook calls
// check --message with no --run, so the command this invocation ran is empty.
// The proof on disk still names the command that produced it, and that is what
// regenerates a stale proof. Naming --proof there sends the human back to the
// file that no longer stands (0344).
func TestProofNextNamesTheRecordedCommandForTheHook(t *testing.T) {
	const proofHint = `odachi check --run "<command>"`
	const recorded = "go test ./..."

	if got, want := check.ProofNext("", recorded, proofHint), `odachi check --run "go test ./..."`; got != want {
		t.Errorf("ProofNext with a recorded command = %q, want %q", got, want)
	}
	if got := check.ProofNext("", recorded, "odachi start"); got != "odachi start" {
		t.Errorf("ProofNext rewrote an unrelated next: %q", got)
	}
	if got := check.ProofNext("", "", proofHint); got != proofHint {
		t.Errorf("ProofNext with no command = %q, want %q", got, proofHint)
	}
}

// driveKey is the criterion the fixture exam declares: one behaviour, the one the
// drive exam asks about first (0410).
const driveKey = `{"behaviours":[{"id":"reads-the-brief","label":"the brief was read before the first write","check":"read-before-write","path":"brief.md"}]}`

// driveExam seeds the tree with drive's text and the exam that measures it, which
// is what a close that changes a measured skill has in front of it (0410).
func driveExam(files *fakeFiles) {
	files.files[filepath.Join(dir, "skills", "drive", "SKILL.md")] = []byte("the rules")
	// Files the corpus does not read: an editor's backup and a non-markdown note.
	// The identity ignores them, and so must the close (0410).
	files.files[filepath.Join(dir, "skills", "drive", "notes.txt")] = []byte("a backup")
	files.files[filepath.Join(dir, "skills", "drive", "references", "notes.txt")] = []byte("not a reference")
	exam := filepath.Join(dir, filepath.FromSlash("internal/skilleval/testdata/exams/drive"))
	// A trailing blank line: the corpus trims the task when it loads an exam, and
	// the close has to normalise it the same way or it demands an identity no eval
	// run writes (0410).
	files.files[filepath.Join(exam, "task.md")] = []byte("the task\n\n")
	files.files[filepath.Join(exam, "key.json")] = []byte(driveKey)
	files.files[filepath.Join(exam, "respond.txt")] = []byte("A negative month answers zero: clamp the total at zero.\n")
	// The world and the answer are part of the identity (0418): a nested file
	// and a go.mod.exam pin the recursion and the suffix the corpus trims.
	files.files[filepath.Join(exam, "project", "brief.md")] = []byte("the brief")
	files.files[filepath.Join(exam, "project", "go.mod.exam")] = []byte("module invoice\n")
	files.files[filepath.Join(exam, "project", "odd", "tasks", "0001-x.md")] = []byte("a task")
	files.files[filepath.Join(exam, "project", ".hidden")] = []byte("hidden")
	files.files[filepath.Join(exam, "answer", "zz_exam_test.go")] = []byte("want 555")
}

// driveIdentity is the identity the tree's bytes answer, hashed the way
// `skills eval` hashes them: the test names the record the close must find (0410).
func driveIdentity() string {
	return skilleval.Identity("drive",
		map[string][]byte{"SKILL.md": []byte("the rules")},
		"the task\n",
		skilleval.Key{Behaviours: []skilleval.Rule{{
			ID: "reads-the-brief", Label: "the brief was read before the first write",
			Check: skilleval.ReadBeforeWrite, Path: "brief.md",
		}}},
		map[string][]byte{
			".hidden":             []byte("hidden"),
			"brief.md":            []byte("the brief"),
			"go.mod":              []byte("module invoice\n"),
			"odd/tasks/0001-x.md": []byte("a task"),
		},
		map[string][]byte{"zz_exam_test.go": []byte("want 555")},
		"A negative month answers zero: clamp the total at zero.")
}

// TestAChangedSkillWhoseExamIsUnpaidBlocksTheClose: the close changes a skill that
// has an exam, and no record answers the identity this tree gives it. Paying the
// exam is agent work, so the block is the tree's, not a question for the human
// (0410).
func TestAChangedSkillWhoseExamIsUnpaidBlocksTheClose(t *testing.T) {
	files := newFakeFiles(closedFiles())
	driveExam(files)
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc("abc1234", true))
	git := &fakeGit{tree: currentTree, betweenByFrom: map[string][]string{"abc1234": {"skills/drive/SKILL.md"}}}

	got := run(t, files, git, check.Options{RequireReview: true})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonExamUnpaid {
		t.Fatalf("Code = %d, Reason = %q (message %q), want the unpaid exam", got.Code, got.Reason, got.Message)
	}
	if !strings.Contains(got.Message, "drive") {
		t.Errorf("the block does not name the skill it asks about: %q", got.Message)
	}
	if !strings.Contains(got.Next, "odachi skills eval drive") {
		t.Errorf("the block does not name the command that pays it: %q", got.Next)
	}
}

// TestAChangedSkillWhoseExamIsPaidCloses: the record for these exact bytes is the
// whole answer. A close that changed the skill after paying answers a new identity
// and owes again, which is what the identity is for (0401, 0410).
func TestAChangedSkillWhoseExamIsPaidCloses(t *testing.T) {
	files := newFakeFiles(closedFiles())
	driveExam(files)
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(waivedReviewableDoc("abc1234", true))
	files.files[filepath.Join(store, "evals", "drive-"+driveIdentity()+".json")] = []byte("{}")
	git := &fakeGit{tree: currentTree, betweenByFrom: map[string][]string{"abc1234": {"skills/drive/SKILL.md"}}}

	got := run(t, files, git, check.Options{RequireReview: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, Reason = %q (message %q), want ready: the exam is paid for these bytes",
			got.Code, got.Reason, got.Message)
	}
}

// TestAWorldFolderThatIsAFileIsUnreadableNotEmpty: only a missing folder is an
// empty group -the corpus propagates every other read error (0418). A world
// path that cannot be listed must name the exam unreadable, not silently hash
// an empty world no eval run can produce.
func TestAWorldFolderThatIsAFileIsUnreadableNotEmpty(t *testing.T) {
	files := newFakeFiles(closedFiles())
	driveExam(files)
	exam := filepath.Join(dir, filepath.FromSlash("internal/skilleval/testdata/exams/drive"))
	files.files[filepath.Join(exam, "project")] = []byte("not a folder")
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc("abc1234", true))
	git := &fakeGit{tree: currentTree, betweenByFrom: map[string][]string{"abc1234": {"skills/drive/SKILL.md"}}}

	got := run(t, files, git, check.Options{RequireReview: true})

	if got.Code != int(gate.NeedsWork) {
		t.Fatalf("Code = %d, Reason = %q (message %q), want the unreadable exam", got.Code, got.Reason, got.Message)
	}
	if !strings.Contains(got.Message, "cannot be read") {
		t.Errorf("the block does not name the exam unreadable: %q", got.Message)
	}
}

// TestAChangedSkillWithNoExamIsANote: a skill nobody can measure yet is debt the
// close names and lets through. Blocking it would demand writing the exam first,
// and that is another feature (0410).
func TestAChangedSkillWithNoExamIsANote(t *testing.T) {
	files := newFakeFiles(closedFiles())
	files.files[filepath.Join(dir, "skills", "commits", "SKILL.md")] = []byte("the rules")
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(waivedReviewableDoc("abc1234", true))
	git := &fakeGit{tree: currentTree, betweenByFrom: map[string][]string{"abc1234": {"skills/commits/SKILL.md"}}}

	got := run(t, files, git, check.Options{RequireReview: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, Reason = %q (message %q), want ready: a skill with no exam is not a gate", got.Code, got.Reason, got.Message)
	}
	if lines := strings.Join(got.Lines, "\n"); !strings.Contains(lines, "commits") {
		t.Errorf("the close says nothing about the skill nobody measured:\n%s", lines)
	}
}

// TestAnUnpaidExamIsANoteWhenTheCloseIsNotStrict: CI has no store and passes
// --no-review, and the project's switch is the human's. With neither asking for a
// strict close the row is a note, and the run keeps its answer (0410).
func TestAnUnpaidExamIsANoteWhenTheCloseIsNotStrict(t *testing.T) {
	files := newFakeFiles(closedFiles())
	driveExam(files)
	// A skill nobody can measure changes in the same close: its warning has to
	// survive beside the softened exam row, not be overwritten by it (0410).
	files.files[filepath.Join(dir, "skills", "commits", "SKILL.md")] = []byte("the rules")
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc("abc1234", true))
	git := &fakeGit{tree: currentTree, betweenByFrom: map[string][]string{
		"abc1234": {"skills/drive/SKILL.md", "skills/commits/SKILL.md"},
	}}

	got := run(t, files, git, check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, Reason = %q (message %q), want ready: the switch is off", got.Code, got.Reason, got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "odachi skills eval drive") {
		t.Errorf("the close says nothing about the exam it did not pay:\n%s", lines)
	}
	if !strings.Contains(lines, "commits") {
		t.Errorf("the close lost the warning about the skill nobody measured:\n%s", lines)
	}
}

// TestAGoFileBesideTheSkillsIsNotASkill: the package that embeds the skills keeps
// its sources under skills/, so the close meets files that are not folders. Asking
// about <file>/SKILL.md would fail on every Unix close and refuse before the verdict
// (0410).
func TestAGoFileBesideTheSkillsIsNotASkill(t *testing.T) {
	files := newFakeFiles(closedFiles())
	files.files[filepath.Join(dir, "skills", "embed.go")] = []byte("package skills")
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(waivedReviewableDoc("abc1234", true))

	got := run(t, files, &fakeGit{tree: currentTree}, check.Options{RequireReview: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, Reason = %q (message %q), want ready: a Go file is not a skill folder",
			got.Code, got.Reason, got.Message)
	}
}

// TestAChangedExamIsNamedAndDoesNotBlock: editing the key changes the question, and
// the old record stops answering it -but the skill's text did not move, and a feature
// that builds the exam cannot be asked to pay the measurement it is still writing
// (0410's word was "the change of a skill", 0411).
func TestAChangedExamIsNamedAndDoesNotBlock(t *testing.T) {
	files := newFakeFiles(closedFiles())
	driveExam(files)
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(waivedReviewableDoc("abc1234", true))
	git := &fakeGit{tree: currentTree, betweenByFrom: map[string][]string{
		"abc1234": {"internal/skilleval/testdata/exams/drive/key.json"},
	}}

	got := run(t, files, git, check.Options{RequireReview: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, Reason = %q (message %q), want ready: an exam-only change is not the skill's text",
			got.Code, got.Reason, got.Message)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, "drive") || !strings.Contains(lines, "exam changed") {
		t.Errorf("the close does not name the exam it changed:\n%s", lines)
	}
}

// flakyPath is the quarantine file inside the fake project.
var flakyPath = filepath.Join(dir, "odd", "flaky.toml")

// TestABrokenQuarantineFileBlocksWithItsName: a file the tool cannot decode is
// not an empty quarantine. Reading it as one would silently stop protecting the
// suite, so the refusal names the file and what the decoder said (0517).
func TestABrokenQuarantineFileBlocksWithItsName(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[flakyPath] = []byte("[[flaky]]\ntest = TestClock\n")

	got := run(t, files, &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.NeedsWork) {
		t.Fatalf("Code = %d, want %d (message %q)", got.Code, gate.NeedsWork, got.Message)
	}
	for _, want := range []string{"odd/flaky.toml", "quoted string"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("Message = %q, want it to say %q", got.Message, want)
		}
	}
}

// TestAnUnreadableQuarantineFileBlocksWithItsName: a permission problem is not a
// missing file either, and the sentence says which file could not be read.
func TestAnUnreadableQuarantineFileBlocksWithItsName(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[flakyPath] = []byte("")
	files.denyRead = func(path string) error {
		if path == flakyPath {
			return errors.New("permission denied")
		}
		return nil
	}

	got := run(t, files, &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.NeedsWork) {
		t.Fatalf("Code = %d, want %d (message %q)", got.Code, gate.NeedsWork, got.Message)
	}
	if !strings.Contains(got.Message, "odd/flaky.toml") || !strings.Contains(got.Message, "permission denied") {
		t.Errorf("Message = %q, want the file and the permission error", got.Message)
	}
}

// TestABadQuarantineEntryBlocksNamingIt: the shape is the tool's grammar, and an
// entry with no reason or a test declared twice is refused by name (0517).
func TestABadQuarantineEntryBlocksNamingIt(t *testing.T) {
	files := newFakeFiles(readyFiles())
	files.files[flakyPath] = []byte("[[flaky]]\nbecause = \"no name\"\n")

	got := run(t, files, &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonFlakyDeclaration {
		t.Fatalf("Code = %d, Reason = %q, want %d/%q (message %q)",
			got.Code, got.Reason, gate.NeedsWork, gate.ReasonFlakyDeclaration, got.Message)
	}
	if !strings.Contains(got.Message, "entry 1 has no test name") {
		t.Errorf("Message = %q, want it to name the entry", got.Message)
	}
}

// TestAQuarantinedTestThatRanBlocks: the quarantine promises the test is
// skipped, and the proof's PASS line is the evidence it was not. A green suite
// would otherwise hide it, so the block names the test and the next step (0517).
func TestAQuarantinedTestThatRanBlocks(t *testing.T) {
	seed := readyFiles()
	seed["odd/flaky.toml"] = "[[flaky]]\ntest = \"TestClock\"\nbecause = \"machine clock\"\n"
	seed["proof/0007-turnos.txt"] = proofFile(currentTree, "go test ./...", "--- PASS: TestClock (0.02s)\n")

	got := run(t, newFakeFiles(seed), &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonFlakyRan {
		t.Fatalf("Code = %d, Reason = %q, want %d/%q (message %q)",
			got.Code, got.Reason, gate.NeedsWork, gate.ReasonFlakyRan, got.Message)
	}
	for _, want := range []string{"TestClock", "skip each by name", "odd/flaky.toml"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("Message = %q, want it to say %q", got.Message, want)
		}
	}
}

// TestAQuarantinedTestThatWasSkippedDoesNotBlock: SKIP is the state the
// quarantine asks for, so it is the one verdict that must stay quiet (0517).
func TestAQuarantinedTestThatWasSkippedDoesNotBlock(t *testing.T) {
	seed := readyFiles()
	seed["odd/flaky.toml"] = "[[flaky]]\ntest = \"TestClock\"\nbecause = \"machine clock\"\n"
	seed["proof/0007-turnos.txt"] = proofFile(currentTree, "go test ./...", "--- SKIP: TestClock (0.00s)\n")

	got := run(t, newFakeFiles(seed), &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, Reason = %q (message %q), want ready: a skipped test is quarantined",
			got.Code, got.Reason, got.Message)
	}
}

// TestAQuarantinedTestThatDidNotRunDoesNotBlock: a declaration alone is not
// evidence, and with no proof at all there is nothing to read the quarantine
// against (0517).
func TestAQuarantinedTestThatDidNotRunDoesNotBlock(t *testing.T) {
	seed := readyFiles()
	delete(seed, "proof/0007-turnos.txt")
	seed["odd/flaky.toml"] = "[[flaky]]\ntest = \"TestClock\"\nbecause = \"machine clock\"\n"

	got := run(t, newFakeFiles(seed), &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, Reason = %q (message %q), want ready: no proof reads the test",
			got.Code, got.Reason, got.Message)
	}
}

// TestAQuarantinedTestWithNoVerdictLineBlocksAsUnproven: without -v go test
// prints no per-test line at all, so a declared test leaves no evidence of its
// skip. The quarantine would fail open, so the block names the test and the two
// ways out (0517).
func TestAQuarantinedTestWithNoVerdictLineBlocksAsUnproven(t *testing.T) {
	seed := readyFiles()
	seed["odd/flaky.toml"] = "[[flaky]]\ntest = \"TestClock\"\nbecause = \"machine clock\"\n"
	seed["proof/0007-turnos.txt"] = proofFile(currentTree, "go test ./...", "ok  \tgithub.com/biggs-100/odachi\t0.02s\n")

	got := run(t, newFakeFiles(seed), &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.NeedsWork) || got.Reason != gate.ReasonFlakyUnproven {
		t.Fatalf("Code = %d, Reason = %q, want %d/%q (message %q)",
			got.Code, got.Reason, gate.NeedsWork, gate.ReasonFlakyUnproven, got.Message)
	}
	for _, want := range []string{"TestClock", "-v", "odd/flaky.toml"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("Message = %q, want it to say %q", got.Message, want)
		}
	}
}

// TestABriefRetirementThatMatchesNothingBlocks: a retirement is a decision the
// brief records, and one that resolves to no bullet is a typo pretending to be
// one. The brief gate already exists, so the problem rides its reason instead of
// growing a second one -but with its own words: the section is written, so
// "missing" would be the wrong sentence.
func TestABriefRetirementThatMatchesNothingBlocks(t *testing.T) {
	seed := readyFiles()
	seed["brief.md"] = completeBrief + "\n## Retired\n- vuelos\n"

	got := run(t, newFakeFiles(seed), &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.NeedsDecision) || got.Reason != gate.ReasonBriefIncomplete {
		t.Fatalf("Code = %d, Reason = %q, want %d/%q (message %q)",
			got.Code, got.Reason, gate.NeedsDecision, gate.ReasonBriefIncomplete, got.Message)
	}
	want := `the brief retires what it cannot resolve: retired "vuelos" matches no bullet`
	if got.Message != want {
		t.Errorf("Message = %q, want %q", got.Message, want)
	}
}

// TestAValidBriefRetirementCloses: a retirement that resolves is a decision, not
// a problem, and the brief gate stays open.
func TestAValidBriefRetirementCloses(t *testing.T) {
	seed := readyFiles()
	seed["brief.md"] = completeBrief + "\n## Retired\n- pagos\n"

	got := run(t, newFakeFiles(seed), &fakeGit{tree: currentTree}, check.Options{})

	if got.Code != int(gate.Ready) {
		t.Fatalf("Code = %d, Reason = %q (message %q), want ready: the retirement resolved",
			got.Code, got.Reason, got.Message)
	}
}
