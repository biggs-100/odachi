package cli

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"github.com/biggs-100/odachi/internal/domain/authorship"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// baseGit runs one git command in root and returns its trimmed stdout: the
// fixtures below build the repositories a real run starts from.
func baseGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command(gitx.Binary(), append([]string{"-C", root}, args...)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=echo")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out))
}

// newBaseRepo builds a temporary repository. With a commit it carries one
// seeded file; without, HEAD is unborn -the first day of a project.
func newBaseRepo(t *testing.T, withCommit bool) string {
	t.Helper()
	root := t.TempDir()
	baseGit(t, root, "init")
	baseGit(t, root, "config", "user.name", "odachi test")
	baseGit(t, root, "config", "user.email", "test@odachi.local")
	if withCommit {
		if err := os.WriteFile(filepath.Join(root, "seed.txt"), []byte("semilla\n"), 0o644); err != nil {
			t.Fatalf("write seed: %v", err)
		}
		baseGit(t, root, "add", "-A")
		baseGit(t, root, "commit", "-m", "seed")
	}
	return root
}

// newSha256Repo builds a commit-less repository hashing with sha256: its
// empty tree is a 64-hex sha no sha1 constant names.
func newSha256Repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	baseGit(t, root, "init", "--object-format=sha256")
	baseGit(t, root, "config", "user.name", "odachi test")
	baseGit(t, root, "config", "user.email", "test@odachi.local")
	return root
}

// startBaseArgs are the flags a machine start needs: every answer, so no
// human has to be asked.
func startBaseArgs() []string {
	return []string{
		"--outcome", "book appointments",
		"--audience", "both",
		"--done", "bookings appear on the agenda",
		"--sensitive", "none",
		"--deadline", "week",
		"--json",
	}
}

func runStartForBase(t *testing.T, root string, args []string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = RunStart(root, args, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

// onlyTaskDoc reads the one task document start wrote in root.
func onlyTaskDoc(t *testing.T, root string) taskdoc.TaskDoc {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(root, "odd", "tasks", "*.md"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("task documents = %v (err %v), want exactly one", paths, err)
	}
	data, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatalf("read task document: %v", err)
	}
	return taskdoc.Parse(string(data))
}

// TestStartInACommitlessRepositoryRecordsTheEmptyTreeBase: before the first
// commit there is no HEAD to start from, so the task document records the
// empty tree -and that tree is in the object database, ready to diff
// against when the close counts.
func TestStartInACommitlessRepositoryRecordsTheEmptyTreeBase(t *testing.T) {
	root := newBaseRepo(t, false)

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}

	doc := onlyTaskDoc(t, root)
	if doc.Base != gitx.EmptyTree {
		t.Fatalf("Base = %q, want the empty tree %q", doc.Base, gitx.EmptyTree)
	}
	baseGit(t, root, "cat-file", "-e", doc.Base)
	if kind := baseGit(t, root, "cat-file", "-t", doc.Base); kind != "tree" {
		t.Errorf("cat-file -t Base = %q, want tree", kind)
	}
}

// TestStartLightInACommitlessRepositoryRecordsTheEmptyTreeBase: the light
// lane writes its task document through the same base the flags lane reads,
// so a one-line feature opened on day one counts the same way.
func TestStartLightInACommitlessRepositoryRecordsTheEmptyTreeBase(t *testing.T) {
	root := newBaseRepo(t, false)

	code, stdout, stderr := runStartForBase(t, root, []string{"--light", "--json", "saludar a la manana"})
	if code != 0 {
		t.Fatalf("start --light code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}

	doc := onlyTaskDoc(t, root)
	if doc.Base != gitx.EmptyTree {
		t.Fatalf("Base = %q, want the empty tree %q", doc.Base, gitx.EmptyTree)
	}
	baseGit(t, root, "cat-file", "-e", doc.Base)
}

// TestStartWithACommitRecordsHeadAsItAlwaysDid: the empty tree is only the
// base of a repository with no commit. With one, start records HEAD exactly
// as it did before.
func TestStartWithACommitRecordsHeadAsItAlwaysDid(t *testing.T) {
	root := newBaseRepo(t, true)
	head := baseGit(t, root, "rev-parse", "HEAD")

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}

	doc := onlyTaskDoc(t, root)
	if doc.Base != head {
		t.Errorf("Base = %q, want HEAD %q", doc.Base, head)
	}
}

// scaffoldLines renders a bootstrap file of n authored lines: the shape
// `odachi init --skills` leaves behind before the first commit.
func scaffoldLines(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "scaffold line %d\n", i)
	}
	return b.String()
}

// TestPlanDoneCountsFromTheRestampedBaseAfterTheFirstCommit: the empty
// tree start stamped is a placeholder. Once the scaffolding is committed,
// the first plan add restamps it to that HEAD, and the close counts the
// step from there -the small seeded step, not the scaffolding total- and
// never reports a count that was not taken over a readable base.
func TestPlanDoneCountsFromTheRestampedBaseAfterTheFirstCommit(t *testing.T) {
	root := newBaseRepo(t, false)

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}
	baseGit(t, root, "add", "-A")
	baseGit(t, root, "commit", "-m", "start artifacts")
	scaffoldCommit := baseGit(t, root, "rev-parse", "HEAD")

	var planOut, planErr bytes.Buffer
	if code = RunPlan(root, []string{"add the agenda file"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan add code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	if doc := onlyTaskDoc(t, root); doc.Base != scaffoldCommit {
		t.Fatalf("Base after add = %q, want the scaffolding commit restamped", doc.Base)
	}

	if err := os.WriteFile(filepath.Join(root, "agenda.txt"), []byte("uno\ndos\ntres\n"), 0o644); err != nil {
		t.Fatalf("write agenda: %v", err)
	}
	baseGit(t, root, "add", "-A")
	baseGit(t, root, "commit", "-m", "agenda")

	wantLines := authorship.Lines(baseGit(t, root, "diff", scaffoldCommit, "HEAD"))
	scaffoldTotal := authorship.Lines(baseGit(t, root, "diff", gitx.EmptyTree, "HEAD"))
	if wantLines < 3 || wantLines >= scaffoldTotal {
		t.Fatalf("step counts %d authored lines from the scaffolding commit (whole tree %d), want the small step only", wantLines, scaffoldTotal)
	}

	planOut.Reset()
	planErr.Reset()
	if code = RunPlan(root, []string{"--done", "T1"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan --done code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}

	want := fmt.Sprintf("%d authored lines since base %s", wantLines, scaffoldCommit[:7])
	if !strings.Contains(planOut.String(), want) {
		t.Errorf("plan --done output %q does not name %q", planOut.String(), want)
	}
	if strings.Contains(planOut.String(), "the count was not taken") {
		t.Errorf("plan --done output %q says the count was not taken over a readable base", planOut.String())
	}
	if doc := onlyTaskDoc(t, root); doc.Base != scaffoldCommit {
		t.Errorf("Base after done = %q, want the restamped scaffolding commit", doc.Base)
	}
}

// TestPlanAddOpensOverBootstrapScaffoldingWithNoCommit: the diff against
// the empty-tree placeholder is every line odachi's own bootstrap wrote.
// Weighing it would refuse the project's first step -with --skills
// scaffolding, by thousands of lines- and keep refusing it for the life
// of the placeholder, so a commit-less add opens unweighed and the
// placeholder stays recorded until a commit exists.
func TestPlanAddOpensOverBootstrapScaffoldingWithNoCommit(t *testing.T) {
	root := newBaseRepo(t, false)
	if err := os.WriteFile(filepath.Join(root, "scaffold.txt"), []byte(scaffoldLines(500)), 0o644); err != nil {
		t.Fatalf("write scaffold: %v", err)
	}

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}
	if doc := onlyTaskDoc(t, root); doc.Base != gitx.EmptyTree {
		t.Fatalf("Base = %q, want the empty-tree placeholder", doc.Base)
	}

	var planOut, planErr bytes.Buffer
	code = RunPlan(root, []string{"add the agenda file"}, &planOut, &planErr)
	if code != 0 {
		t.Fatalf("plan add code = %d, want 0 over 500 lines of scaffolding (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	if !strings.Contains(planOut.String(), "step T1 added") {
		t.Errorf("plan add output %q does not name the opened step", planOut.String())
	}
	doc := onlyTaskDoc(t, root)
	if doc.Base != gitx.EmptyTree {
		t.Errorf("Base = %q, want the placeholder kept while no commit exists", doc.Base)
	}
	if len(doc.Steps) != 1 {
		t.Errorf("steps = %+v, want the one opened step", doc.Steps)
	}
}

// TestPlanAddRestampsTheEmptyTreeAfterTheFirstCommit: committing the
// scaffolding gives the placeholder its successor. The first plan add
// then restamps Base to that HEAD and weighs from there -and the gate
// still refuses a later step that authors past the slice from it.
func TestPlanAddRestampsTheEmptyTreeAfterTheFirstCommit(t *testing.T) {
	root := newBaseRepo(t, false)
	if err := os.WriteFile(filepath.Join(root, "scaffold.txt"), []byte(scaffoldLines(500)), 0o644); err != nil {
		t.Fatalf("write scaffold: %v", err)
	}

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}
	baseGit(t, root, "add", "-A")
	baseGit(t, root, "commit", "-m", "scaffolding")
	scaffoldCommit := baseGit(t, root, "rev-parse", "HEAD")

	var planOut, planErr bytes.Buffer
	if code = RunPlan(root, []string{"add the agenda file"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan add code = %d, want 0 after the scaffolding commit (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	doc := onlyTaskDoc(t, root)
	if doc.Base != scaffoldCommit {
		t.Fatalf("Base = %q, want HEAD %q restamped", doc.Base, scaffoldCommit)
	}

	if err := os.WriteFile(filepath.Join(root, "big.txt"), []byte(scaffoldLines(401)), 0o644); err != nil {
		t.Fatalf("write big step file: %v", err)
	}
	planOut.Reset()
	planErr.Reset()
	code = RunPlan(root, []string{"add another step"}, &planOut, &planErr)
	if code == 0 {
		t.Fatalf("plan add code = 0, want the slice refusal from the restamped base (stdout: %s)", planOut.String())
	}
	combined := planOut.String() + planErr.String()
	// The count is the 401-line file plus the task-doc change the first
	// add left uncommitted since C0, so the refusal names the slice
	// sentence rather than one exact total.
	for _, want := range []string{"authored lines and one feature authors at most 400", "odachi start"} {
		if !strings.Contains(combined, want) {
			t.Errorf("refusal %q does not name %q", combined, want)
		}
	}
	doc = onlyTaskDoc(t, root)
	if doc.Base != scaffoldCommit || len(doc.Steps) != 1 {
		t.Errorf("doc = %+v, want the refusal to write nothing (base %q, one step)", doc, scaffoldCommit)
	}
}

// TestPlanDoneOnTheFirstCommitCountsAgainstTheEmptyTree: when the step's
// own commit is the repository's first, there is no parent to restamp to -
// the empty tree is that parent. The close counts the whole tree, which
// is the step's work, and only the next add restamps the placeholder.
func TestPlanDoneOnTheFirstCommitCountsAgainstTheEmptyTree(t *testing.T) {
	root := newBaseRepo(t, false)

	code, stdout, stderr := runStartForBase(t, root, []string{"--light", "--json", "saludar a la manana"})
	if code != 0 {
		t.Fatalf("start --light code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}
	if err := os.WriteFile(filepath.Join(root, "agenda.txt"), []byte("uno\ndos\ntres\n"), 0o644); err != nil {
		t.Fatalf("write agenda: %v", err)
	}
	baseGit(t, root, "add", "-A")
	baseGit(t, root, "commit", "-m", "first commit")

	wantLines := authorship.Lines(baseGit(t, root, "diff", gitx.EmptyTree, "HEAD"))
	if wantLines < 3 {
		t.Fatalf("first tree counts %d authored lines, want at least the agenda file", wantLines)
	}

	var planOut, planErr bytes.Buffer
	if code = RunPlan(root, []string{"--done", "T1"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan --done code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	want := fmt.Sprintf("%d authored lines since base %s", wantLines, gitx.EmptyTree[:7])
	if !strings.Contains(planOut.String(), want) {
		t.Errorf("plan --done output %q does not name %q", planOut.String(), want)
	}
	if strings.Contains(planOut.String(), "the count was not taken") {
		t.Errorf("plan --done output %q says the count was not taken over a readable base", planOut.String())
	}
	if doc := onlyTaskDoc(t, root); doc.Base != gitx.EmptyTree {
		t.Errorf("Base = %q, want the placeholder kept until the next add restamps it", doc.Base)
	}
}

// TestPlanDoneOnTheFirstCommitCountsAgainstTheSha256EmptyTree: the
// verifier's sha256 probe end to end, sibling of the sha1 test above. A
// sha256 repository stamps its own 64-hex empty tree at start; the close
// of the first commit counts against it instead of forking from an
// unborn HEAD by merge-base and reporting the count was not taken.
func TestPlanDoneOnTheFirstCommitCountsAgainstTheSha256EmptyTree(t *testing.T) {
	root := newSha256Repo(t)

	code, stdout, stderr := runStartForBase(t, root, []string{"--light", "--json", "saludar a la manana"})
	if code != 0 {
		t.Fatalf("start --light code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}
	doc := onlyTaskDoc(t, root)
	if len(doc.Base) != 64 || doc.Base == gitx.EmptyTree {
		t.Fatalf("Base = %q, want this repo's 64-hex empty tree", doc.Base)
	}
	if kind := baseGit(t, root, "cat-file", "-t", doc.Base); kind != "tree" {
		t.Fatalf("cat-file -t Base = %q, want tree", kind)
	}
	base := doc.Base

	if err := os.WriteFile(filepath.Join(root, "agenda.txt"), []byte("uno\ndos\ntres\n"), 0o644); err != nil {
		t.Fatalf("write agenda: %v", err)
	}
	baseGit(t, root, "add", "-A")
	baseGit(t, root, "commit", "-m", "first commit")

	wantLines := authorship.Lines(baseGit(t, root, "diff", base, "HEAD"))
	if wantLines < 3 {
		t.Fatalf("first tree counts %d authored lines, want at least the agenda file", wantLines)
	}

	var planOut, planErr bytes.Buffer
	if code = RunPlan(root, []string{"--done", "T1"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan --done code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	want := fmt.Sprintf("%d authored lines since base %s", wantLines, base[:7])
	if !strings.Contains(planOut.String(), want) {
		t.Errorf("plan --done output %q does not name %q", planOut.String(), want)
	}
	if strings.Contains(planOut.String(), "the count was not taken") {
		t.Errorf("plan --done output %q says the count was not taken over the sha256 empty tree", planOut.String())
	}
	if got := onlyTaskDoc(t, root); got.Base != base {
		t.Errorf("Base after done = %q, want the sha256 placeholder kept", got.Base)
	}
}

// TestPlanAddAfterADoneRootStepDoesNotRestampPastTheStepCommit: the
// reviewer's killing scenario end to end. Start with no commit, add the
// first step, land scaffolding and step together as the root commit,
// close the step there -its parent is the empty tree, so the placeholder
// stays recorded. The next add must not restamp Base to that root
// commit: every later reader starts from the recorded base, and starting
// after the root commit would put the closed first step outside the
// judged diff forever. The add opens and the placeholder stays.
func TestPlanAddAfterADoneRootStepDoesNotRestampPastTheStepCommit(t *testing.T) {
	root := newBaseRepo(t, false)

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}

	var planOut, planErr bytes.Buffer
	if code = RunPlan(root, []string{"add the agenda file"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan add code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	if doc := onlyTaskDoc(t, root); doc.Base != gitx.EmptyTree {
		t.Fatalf("Base after first add = %q, want the placeholder kept", doc.Base)
	}

	if err := os.WriteFile(filepath.Join(root, "agenda.txt"), []byte("uno\ndos\ntres\n"), 0o644); err != nil {
		t.Fatalf("write agenda: %v", err)
	}
	baseGit(t, root, "add", "-A")
	baseGit(t, root, "commit", "-m", "first commit")
	rootCommit := baseGit(t, root, "rev-parse", "HEAD")

	planOut.Reset()
	planErr.Reset()
	if code = RunPlan(root, []string{"--done", "T1"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan --done code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	if strings.Contains(planOut.String(), "the count was not taken") {
		t.Fatalf("plan --done output %q says the count was not taken on the root commit", planOut.String())
	}
	if doc := onlyTaskDoc(t, root); doc.Base != gitx.EmptyTree {
		t.Fatalf("Base after done = %q, want the placeholder kept on the root commit", doc.Base)
	}

	planOut.Reset()
	planErr.Reset()
	if code = RunPlan(root, []string{"add the notes file"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan add after done code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	if !strings.Contains(planOut.String(), "step T2 added") {
		t.Errorf("plan add output %q does not name the opened step", planOut.String())
	}
	doc := onlyTaskDoc(t, root)
	if doc.Base != gitx.EmptyTree {
		t.Errorf("Base = %q, want the placeholder -restamping to %q would jump past the done step", doc.Base, rootCommit)
	}
	if len(doc.Steps) != 2 || !doc.Steps[0].Done {
		t.Errorf("steps = %+v, want the closed first step and the new one", doc.Steps)
	}
}

// TestFirstPlanStampsTheEmptyTreeOnALegacyDocumentWithoutBase: a document
// an older binary wrote before the first commit records no base. The first
// plan in that still-commitless project stamps the empty tree -written
// into the object database- instead of leaving the close with nothing to
// count against.
func TestFirstPlanStampsTheEmptyTreeOnALegacyDocumentWithoutBase(t *testing.T) {
	root := newBaseRepo(t, false)

	legacy := taskdoc.TaskDoc{
		Title:        "legacy",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "horario libre", Requirement: "R1"}},
		History:      []string{`L1 · "reservar turnos"`},
	}
	docPath := filepath.Join(root, "odd", "tasks", "0001-legacy.md")
	if err := os.MkdirAll(filepath.Dir(docPath), 0o755); err != nil {
		t.Fatalf("mkdir task dir: %v", err)
	}
	if err := os.WriteFile(docPath, []byte(legacy.Render()), 0o644); err != nil {
		t.Fatalf("write legacy document: %v", err)
	}

	var out, errOut bytes.Buffer
	code := RunPlan(root, []string{"agenda del dia"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("plan code = %d, want 0 (stdout: %s, stderr: %s)", code, out.String(), errOut.String())
	}

	doc := onlyTaskDoc(t, root)
	if doc.Base != gitx.EmptyTree {
		t.Fatalf("Base = %q, want the empty tree stamped at the first plan", doc.Base)
	}
	baseGit(t, root, "cat-file", "-e", doc.Base)
}

// TestPlanCloseOfTheSecondStepPersistsNoBasePastTheFirst: two-step
// bootstrap. T1 lands as the root commit and closes there (placeholder
// stays), T2 is added and lands as C2. T2's close counts against C1 -
// the parent of its commit -in memory, which is the right count for T2,
// but C1 carries the closed T1, so persisting C1 as the feature base
// would start every later reader after T1. The recorded base stays the
// empty tree while the count line still names the small T2 total.
func TestPlanCloseOfTheSecondStepPersistsNoBasePastTheFirst(t *testing.T) {
	root := newBaseRepo(t, false)

	code, stdout, stderr := runStartForBase(t, root, startBaseArgs())
	if code != 0 {
		t.Fatalf("start code = %d, want 0 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}

	var planOut, planErr bytes.Buffer
	if code = RunPlan(root, []string{"add the agenda file"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan add T1 code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	if err := os.WriteFile(filepath.Join(root, "agenda.txt"), []byte("uno\ndos\ntres\n"), 0o644); err != nil {
		t.Fatalf("write agenda: %v", err)
	}
	baseGit(t, root, "add", "-A")
	baseGit(t, root, "commit", "-m", "first commit")
	firstCommit := baseGit(t, root, "rev-parse", "HEAD")

	planOut.Reset()
	planErr.Reset()
	if code = RunPlan(root, []string{"--done", "T1"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan --done T1 code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	if doc := onlyTaskDoc(t, root); doc.Base != gitx.EmptyTree {
		t.Fatalf("Base after T1 done = %q, want the placeholder kept", doc.Base)
	}

	planOut.Reset()
	planErr.Reset()
	if code = RunPlan(root, []string{"add the notes file"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan add T2 code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("uno\ndos\n"), 0o644); err != nil {
		t.Fatalf("write notes: %v", err)
	}
	baseGit(t, root, "add", "-A")
	baseGit(t, root, "commit", "-m", "second commit")

	wantLines := authorship.Lines(baseGit(t, root, "diff", firstCommit, "HEAD"))
	if wantLines < 2 {
		t.Fatalf("second commit counts %d authored lines from the first, want at least the notes file", wantLines)
	}

	planOut.Reset()
	planErr.Reset()
	if code = RunPlan(root, []string{"--done", "T2"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan --done T2 code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	want := fmt.Sprintf("%d authored lines since base %s", wantLines, firstCommit[:7])
	if !strings.Contains(planOut.String(), want) {
		t.Errorf("plan --done T2 output %q does not name %q", planOut.String(), want)
	}
	if strings.Contains(planOut.String(), "the count was not taken") {
		t.Errorf("plan --done T2 output %q says the count was not taken", planOut.String())
	}
	doc := onlyTaskDoc(t, root)
	if doc.Base != gitx.EmptyTree {
		t.Errorf("Base = %q, want the placeholder -persisting %q would jump past the done T1", doc.Base, firstCommit)
	}
	if len(doc.Steps) != 2 || !doc.Steps[0].Done || !doc.Steps[1].Done {
		t.Errorf("steps = %+v, want both steps done", doc.Steps)
	}
}

// TestPlanCloseInAShallowCloneKeepsTheReadablePlaceholderBase: the step
// commit sits at a shallow boundary -its parent object is absent, its
// header is not. Persisting that parent would leave the document naming
// a base git can never diff against: the close counts not-taken, later
// adds print measurement failures, and check reads a range that does
// not exist. The close keeps the readable empty tree, counts against
// it like a root close, and the next add opens unweighed in silence.
func TestPlanCloseInAShallowCloneKeepsTheReadablePlaceholderBase(t *testing.T) {
	origin := newBaseRepo(t, false)

	doc := taskdoc.TaskDoc{
		Title:        "legacy",
		Base:         gitx.EmptyTree,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "horario libre", Requirement: "R1"}},
		History:      []string{`L1 · "reservar turnos"`},
	}
	docPath := filepath.Join(origin, "odd", "tasks", "0001-legacy.md")
	if err := os.MkdirAll(filepath.Dir(docPath), 0o755); err != nil {
		t.Fatalf("mkdir task dir: %v", err)
	}
	if err := os.WriteFile(docPath, []byte(doc.Render()), 0o644); err != nil {
		t.Fatalf("write document: %v", err)
	}
	if err := os.WriteFile(filepath.Join(origin, "agenda.txt"), []byte("uno\ndos\ntres\n"), 0o644); err != nil {
		t.Fatalf("write agenda: %v", err)
	}
	baseGit(t, origin, "add", "-A")
	baseGit(t, origin, "commit", "-m", "scaffolding and document")
	if err := os.WriteFile(filepath.Join(origin, "notes.txt"), []byte("uno\ndos\n"), 0o644); err != nil {
		t.Fatalf("write notes: %v", err)
	}
	baseGit(t, origin, "add", "-A")
	baseGit(t, origin, "commit", "-m", "step work")

	dest := filepath.Join(t.TempDir(), "clone")
	baseGit(t, origin, "-c", "protocol.file.allow=always", "clone", "--depth", "1", "file:///"+filepath.ToSlash(origin), dest)
	if shallow := baseGit(t, dest, "rev-parse", "--is-shallow-repository"); shallow != "true" {
		t.Fatalf("fixture clone is-shallow-repository = %q, want true", shallow)
	}

	var planOut, planErr bytes.Buffer
	code := RunPlan(dest, []string{"--done", "T1"}, &planOut, &planErr)
	if code != 0 {
		t.Fatalf("plan --done code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	if !strings.Contains(planOut.String(), "authored lines since base "+gitx.EmptyTree[:7]) {
		t.Errorf("plan --done output %q does not count against the readable empty tree", planOut.String())
	}
	if strings.Contains(planOut.String(), "the count was not taken") {
		t.Errorf("plan --done output %q says the count was not taken over an unreadable base", planOut.String())
	}
	if got := onlyTaskDoc(t, dest); got.Base != gitx.EmptyTree {
		t.Fatalf("Base after done = %q, want the readable empty tree kept", got.Base)
	}

	planOut.Reset()
	planErr.Reset()
	if code = RunPlan(dest, []string{"add the notes step"}, &planOut, &planErr); code != 0 {
		t.Fatalf("plan add code = %d, want 0 (stdout: %s, stderr: %s)", code, planOut.String(), planErr.String())
	}
	combined := planOut.String() + planErr.String()
	if !strings.Contains(combined, "step T2 added") {
		t.Errorf("plan add output %q does not name the opened step", combined)
	}
	for _, unwanted := range []string{"not measured", "the count was not taken"} {
		if strings.Contains(combined, unwanted) {
			t.Errorf("plan add output %q names %q -the unreadable parent leaked into weighing", combined, unwanted)
		}
	}
	if got := onlyTaskDoc(t, dest); got.Base != gitx.EmptyTree {
		t.Errorf("Base after add = %q, want the empty tree still recorded", got.Base)
	}
}
