package init_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	initapp "github.com/biggs-100/odachi/internal/app/init"
)

const dir = "/proyecto"

// fakeFiles is the Files port in memory. Every call is recorded in order so a
// test can assert backup-before-write, file modes and, above all, no write at
// all on a rerun.
type fakeFiles struct {
	files    map[string][]byte
	modes    map[string]string
	events   []string
	writeErr error
	modeErr  error
	// existsErr makes one path unreadable, the way a home with a permission
	// problem answers: the call fails and the truth is unknown.
	existsErr map[string]error
	// profileState overrides what ProfileState answers for one path: a symlink
	// or a read-only profile is a state the double has to be able to produce.
	profileState map[string]string
}

func newFakeFiles(seed map[string]string) *fakeFiles {
	f := &fakeFiles{files: map[string][]byte{}, modes: map[string]string{}}
	for path, content := range seed {
		f.put(path, content)
	}
	return f
}

func (f *fakeFiles) put(path, content string) {
	f.files[filepath.Join(dir, filepath.FromSlash(path))] = []byte(content)
}

func (f *fakeFiles) get(path string) (string, bool) {
	data, ok := f.files[filepath.Join(dir, filepath.FromSlash(path))]
	return string(data), ok
}

func (f *fakeFiles) Exists(path string) (bool, error) {
	if err, ok := f.existsErr[path]; ok {
		return false, err
	}
	if _, ok := f.files[path]; ok {
		return true, nil
	}
	// The real adapter sees directories; the double only stores files, so a
	// directory exists when something lives under it.
	prefix := path + string(filepath.Separator)
	for file := range f.files {
		if strings.HasPrefix(file, prefix) {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeFiles) Read(path string) ([]byte, error) {
	data, ok := f.files[path]
	if !ok {
		return nil, fmt.Errorf("missing file: %s", path)
	}
	return data, nil
}

func (f *fakeFiles) Write(path string, data []byte) error {
	if f.writeErr != nil {
		return f.writeErr
	}
	f.events = append(f.events, "write "+slashed(dir, path))
	f.files[path] = data
	return nil
}

func (f *fakeFiles) Backup(path string) (string, error) {
	f.events = append(f.events, "backup "+slashed(dir, path))
	return path + ".bak-test", nil
}

func (f *fakeFiles) Remove(path string) error {
	f.events = append(f.events, "remove "+slashed(dir, path))
	delete(f.files, path)
	delete(f.modes, path)
	return nil
}

func (f *fakeFiles) MakeExecutable(path string) error {
	if f.modeErr != nil {
		return f.modeErr
	}
	f.events = append(f.events, "chmod "+slashed(dir, path))
	f.modes[path] = "0755"
	return nil
}

func (f *fakeFiles) ProfileState(path string) (string, error) {
	if state, ok := f.profileState[path]; ok {
		return state, nil
	}
	if _, ok := f.files[path]; ok {
		return "file", nil
	}
	return "absent", nil
}

func (f *fakeFiles) WriteProfile(path string, data []byte) error {
	return f.Write(path, data)
}

func slashed(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

// fakeSkills is the Skills port in memory: the half of the job `odachi pack`
// owns. init decides that two destinations get skills and phrases the report;
// this double is what a test hands back instead of touching a home.
type fakeSkills struct {
	report initapp.SkillReport
	calls  int
	// scope is what init asked for: the stored choice, the flag, or the default.
	scope string
	// dry is the rehearsal the run asked for.
	dry bool
}

func (f *fakeSkills) Install(scope string, dryRun bool) initapp.SkillReport {
	f.calls++
	f.scope = scope
	f.dry = dryRun
	return f.report
}

// run performs one `odachi init` with a skills half that has nothing to say.
func run(files *fakeFiles) initapp.Result {
	return runWith(files, &fakeSkills{})
}

// runWith performs one `odachi init` with the skills half the test supplies.
func runWith(files *fakeFiles, skills *fakeSkills) initapp.Result {
	return initapp.Run(initapp.Options{Dir: dir}, files, skills)
}

// A project that has never been initialised gets both artifacts, and the block
// carries the four hard rules and the six verbs verbatim.
func TestCreatesAgentsMDWithTheBlock(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (message %q)", got.Code, got.Message)
	}

	content, ok := files.get("AGENTS.md")
	if !ok {
		t.Fatalf("AGENTS.md was not written; events: %v", files.events)
	}
	if !strings.HasPrefix(content, "<!-- odachi:begin -->") {
		t.Errorf("AGENTS.md starts with %q, want the begin marker", firstLine(content))
	}
	if !strings.HasSuffix(strings.TrimSpace(content), "<!-- odachi:end -->") {
		t.Errorf("AGENTS.md ends with %q, want the end marker", lastLine(content))
	}
	if strings.Count(content, "<!-- odachi:begin -->") != 1 || strings.Count(content, "<!-- odachi:end -->") != 1 {
		t.Errorf("the block appears more than once:\n%s", content)
	}
	if line := "Skills: the ones in `~/.agents/skills/`, the copy this machine keeps; inside this project, load `drive` before acting: it is the manual."; strings.Count(content, line) != 1 {
		t.Errorf("the line %q appears %d times, want exactly one:\n%s", line, strings.Count(content, line), content)
	}

	for _, want := range []string{
		"Brief before code",
		"Nothing outside the fence",
		"odachi ask",
		`odachi check --run`,
		"one commit",
		"Skills: the ones in `~/.agents/skills/`, the copy this machine keeps; inside this project, load `drive` before acting: it is the manual.",
		"odachi start",
		"odachi level",
		"odachi summary",
		"odachi check",
		"odachi init",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("AGENTS.md does not contain %q:\n%s", want, content)
		}
	}

	if !slices.Contains(got.Files, "AGENTS.md") {
		t.Errorf("Files = %v, want it to list AGENTS.md", got.Files)
	}
	if !slices.Contains(files.events, "write AGENTS.md") {
		t.Errorf("events = %v, want a write of AGENTS.md", files.events)
	}
}

// Rerunning changes nothing: same bytes, no backup, no write, no chmod.
func TestRerunIsIdempotent(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	if code := run(files).Code; code != 0 {
		t.Fatalf("first run code = %d", code)
	}
	first, _ := files.get("AGENTS.md")
	hookFirst, _ := files.get(".git/hooks/commit-msg")

	files.events = nil
	got := run(files)

	if got.Code != 0 {
		t.Fatalf("second run code = %d (message %q)", got.Code, got.Message)
	}
	if len(files.events) != 0 {
		t.Errorf("second run touched %v, want no writes, backups or chmods", files.events)
	}
	if second, _ := files.get("AGENTS.md"); second != first {
		t.Errorf("AGENTS.md changed on a rerun:\n%q\nvs\n%q", second, first)
	}
	if second, _ := files.get(".git/hooks/commit-msg"); second != hookFirst {
		t.Errorf("the hook changed on a rerun:\n%q\nvs\n%q", second, hookFirst)
	}
	if !strings.Contains(got.Message, "unchanged") {
		t.Errorf("Message = %q, want it to say nothing changed", got.Message)
	}
}

// The block is replaced in place: everything the human wrote around it stays.
func TestReplacesTheBlockInPlaceAndPreservesTheRest(t *testing.T) {
	files := newFakeFiles(map[string]string{
		".git/HEAD": "ref: refs/heads/main\n",
		"AGENTS.md": "# Mis reglas\n\nno toques production\n\n<!-- odachi:begin -->\nregla vieja\n<!-- odachi:end -->\n\ny esto va después\n",
	})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d (message %q)", got.Code, got.Message)
	}
	content, _ := files.get("AGENTS.md")

	if strings.Contains(content, "regla vieja") {
		t.Errorf("the old block survived:\n%s", content)
	}
	for _, want := range []string{"# Mis reglas", "no toques production", "y esto va después", "Brief before code"} {
		if !strings.Contains(content, want) {
			t.Errorf("AGENTS.md lost %q:\n%s", want, content)
		}
	}
	if !strings.HasPrefix(content, "# Mis reglas") {
		t.Errorf("the block moved to the top:\n%s", content)
	}
	if !slices.Contains(files.events, "backup AGENTS.md") {
		t.Errorf("events = %v, want a backup before the rewrite", files.events)
	}
	if indexOf(files.events, "backup AGENTS.md") > indexOf(files.events, "write AGENTS.md") {
		t.Errorf("events = %v, want the backup before the write", files.events)
	}
}

// A file with no markers keeps every line and gets the block at the end.
func TestAppendsTheBlockWhenThereAreNoMarkers(t *testing.T) {
	files := newFakeFiles(map[string]string{
		".git/HEAD": "ref: refs/heads/main\n",
		"AGENTS.md": "# Mis reglas\n\nusá tabs\n",
	})

	if code := run(files).Code; code != 0 {
		t.Fatalf("code = %d", code)
	}
	content, _ := files.get("AGENTS.md")

	if !strings.HasPrefix(content, "# Mis reglas\n\nusá tabs\n") {
		t.Errorf("the existing content changed:\n%q", content)
	}
	if strings.Count(content, "<!-- odachi:begin -->") != 1 {
		t.Errorf("the block was appended more than once:\n%s", content)
	}
	if !strings.Contains(content, "Brief before code") {
		t.Errorf("the block was not appended:\n%s", content)
	}
}

// The hook is installed with the shell it needs and the command the gate
// provides, and it is made executable.
func TestInstallsTheHook(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d (message %q)", got.Code, got.Message)
	}
	hook, ok := files.get(".git/hooks/commit-msg")
	if !ok {
		t.Fatalf("the hook was not written; events: %v", files.events)
	}
	if !strings.HasPrefix(hook, "#!/bin/sh\n") {
		t.Errorf("hook starts with %q, want the shebang", firstLine(hook))
	}
	if !strings.Contains(hook, "# odachi") {
		t.Errorf("hook has no marker comment:\n%s", hook)
	}
	if !strings.Contains(hook, `check --message "$1" --quiet || exit 1`) {
		t.Errorf("hook does not run the gate on the message it was given:\n%s", hook)
	}
	if !slices.Contains(files.events, "chmod .git/hooks/commit-msg") {
		t.Errorf("events = %v, want the hook made executable", files.events)
	}
	if !slices.Contains(got.Files, ".git/hooks/commit-msg") {
		t.Errorf("Files = %v, want it to list the hook", got.Files)
	}
}

// TestTheHookSelectsTheBranchFeature: the hook reads the feature number from
// feat/NNNN-slug (feat/0373-slug -> 0373) and passes it as --feature only when
// odd/tasks/0373-*.md exists, so the message lane judges the document
// interactive check selects instead of always the newest. It never passes
// --base: a raw fork-point SHA would become the change base and disarm the
// Odachi-Change refusal on the default branch. A branch that names no feature,
// or a number with no document, keeps the command the hook always ran.
func TestTheHookSelectsTheBranchFeature(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d (message %q)", got.Code, got.Message)
	}
	hook, ok := files.get(".git/hooks/commit-msg")
	if !ok {
		t.Fatalf("the hook was not written; events: %v", files.events)
	}
	if !strings.Contains(hook, "git rev-parse --abbrev-ref HEAD") {
		t.Errorf("hook does not read the branch name:\n%s", hook)
	}
	if !strings.Contains(hook, `sed -n 's#^feat/\([0-9][0-9][0-9][0-9]\)[-_].*#\1#p'`) {
		t.Errorf("hook does not extract the four-digit feature from feat/ only:\n%s", hook)
	}
	if strings.Contains(hook, `^.*/`) {
		t.Errorf("hook still turns any slash-prefixed number into a feature:\n%s", hook)
	}
	if !strings.Contains(hook, `sed 's#^0*##'`) {
		t.Errorf("hook does not turn the zero-padded number into a decimal flag:\n%s", hook)
	}
	if !strings.Contains(hook, `git ls-files --cached "odd/tasks/$FEATURE-*.md" | grep -q .`) {
		t.Errorf("hook does not prove the feature document in the staged index:\n%s", hook)
	}
	if strings.Contains(hook, `ls odd/tasks/`) {
		t.Errorf("hook still proves the feature document in the worktree instead of the index:\n%s", hook)
	}
	if !strings.Contains(hook, `--feature "$FEATURE_ARG"`) {
		t.Errorf("hook does not pass the branch feature as --feature:\n%s", hook)
	}
	if !strings.Contains(hook, `check --message "$1" --quiet || exit 1`) {
		t.Errorf("hook lost the command a branch with no feature needs:\n%s", hook)
	}
	if strings.Contains(hook, "--base") || strings.Contains(hook, "merge-base") {
		t.Errorf("hook passes a base, which would disarm the default-branch refusal:\n%s", hook)
	}
	if strings.Count(hook, "|| exit 1") != 2 {
		t.Errorf("hook does not keep the exit contract on both branches:\n%s", hook)
	}
}

// TestTheHookOnlyNamesAFeatureItCanProve executes the written hook with sh and
// git: release/2026-11, fix/1234-timeout and chore/2024-upgrade carry four
// digits after a slash but name no feature, and an unknown feat/NNNN must fall
// back to the command without --feature. It also pins the snapshot: only a
// document in the staged index proves the feature, because that is what
// `check --message` reads. Where sh is missing, the string test above pins the
// shape and this one names the condition it needs.
func TestTheHookOnlyNamesAFeatureItCanProve(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not on PATH: the hook runs under /bin/sh, and this test executes it")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not on PATH: the hook resolves the branch with git")
	}

	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	if got := run(files); got.Code != 0 {
		t.Fatalf("Code = %d (message %q)", got.Code, got.Message)
	}
	hook, ok := files.get(".git/hooks/commit-msg")
	if !ok {
		t.Fatalf("the hook was not written; events: %v", files.events)
	}

	root := t.TempDir()
	hookPath := filepath.Join(root, "commit-msg")
	if err := os.WriteFile(hookPath, []byte(hook), 0o755); err != nil {
		t.Fatalf("write hook: %v", err)
	}
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("create stub directory: %v", err)
	}
	stub := "#!/bin/sh\nprintf '%s\\n' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "odachi"), []byte(stub), 0o755); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	tasks := filepath.Join(root, "odd", "tasks")
	if err := os.MkdirAll(tasks, 0o755); err != nil {
		t.Fatalf("create task directory: %v", err)
	}
	doc := filepath.Join(tasks, "0373-slug.md")
	relDoc := filepath.Join("odd", "tasks", "0373-slug.md")
	writeDoc := func(t *testing.T) {
		t.Helper()
		if err := os.WriteFile(doc, []byte("x"), 0o644); err != nil {
			t.Fatalf("write task doc: %v", err)
		}
	}

	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command(git, append([]string{"-C", root}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	runGit("init", "-q")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "test")
	writeDoc(t)
	runGit("add", relDoc)
	runGit("commit", "-q", "-m", "init")
	runGit("checkout", "-q", "-b", "feat/0373-slug")

	env := make([]string, 0, len(os.Environ())+1)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(strings.ToUpper(entry), "PATH=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	// The hook asks the index, the snapshot `check --message` reads, so the
	// document has to be cached for the branch to name a feature: a copy that is
	// only on disk, or one removed from the index, must not pass --feature.
	cases := []struct {
		name   string
		branch string
		setup  func(t *testing.T)
		want   bool
	}{
		{"feature document committed", "feat/0373-slug", nil, true},
		{
			"feature document staged", "feat/0373-slug",
			func(t *testing.T) {
				runGit("rm", "-q", "--cached", "--ignore-unmatch", relDoc)
				writeDoc(t)
				runGit("add", relDoc)
			},
			true,
		},
		{
			"feature document only on disk", "feat/0373-slug",
			func(t *testing.T) {
				runGit("rm", "-q", "--cached", "--ignore-unmatch", relDoc)
				writeDoc(t)
			},
			false,
		},
		{
			"feature document removed from the index", "feat/0373-slug",
			func(t *testing.T) {
				runGit("rm", "-q", "--cached", "--ignore-unmatch", relDoc)
			},
			false,
		},
		{"release with four digits", "release/2026-11", nil, false},
		{"fix with four digits", "fix/1234-timeout", nil, false},
		{"chore with four digits", "chore/2024-upgrade", nil, false},
		{"unknown feature number", "feat/9999-other", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			runGit("reset", "-q", "--hard")
			runGit("checkout", "-q", "-B", c.branch)
			if c.setup != nil {
				c.setup(t)
			}

			cmd := exec.Command(sh, hookPath, "the message")
			cmd.Dir = root
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("hook exit: %v: %s", err, out)
			}
			got := string(out)
			if !strings.Contains(got, "check") {
				t.Fatalf("hook did not call check:\n%s", got)
			}
			if c.want {
				if !strings.Contains(got, "--feature\n373") {
					t.Errorf("hook did not pass the padded number as a decimal --feature:\n%s", got)
				}
				return
			}
			if strings.Contains(got, "--feature") {
				t.Errorf("hook named a feature the branch does not prove:\n%s", got)
			}
		})
	}
}

// A hook someone else wrote is never clobbered: the human gets the three lines
// to paste and a non-zero exit naming the file.
func TestForeignHookIsNotClobbered(t *testing.T) {
	foreign := "#!/bin/sh\necho hello\n"
	files := newFakeFiles(map[string]string{
		".git/HEAD":             "ref: refs/heads/main\n",
		".git/hooks/commit-msg": foreign,
	})

	got := run(files)

	if got.Code != 1 {
		t.Fatalf("Code = %d, want 1 (message %q)", got.Code, got.Message)
	}
	if !strings.Contains(got.Message, ".git/hooks/commit-msg") {
		t.Errorf("Message = %q, want it to name the file", got.Message)
	}
	if after, _ := files.get(".git/hooks/commit-msg"); after != foreign {
		t.Errorf("the foreign hook was modified:\n%q", after)
	}
	if slices.Contains(files.events, "chmod .git/hooks/commit-msg") {
		t.Errorf("events = %v, want no chmod of a foreign hook", files.events)
	}

	printed := strings.Join(got.Lines, "\n")
	for _, want := range []string{"#!/bin/sh", "# odachi", `check --message "$1" --quiet || exit 1`} {
		if !strings.Contains(printed, want) {
			t.Errorf("Lines = %q, want the three lines to paste (missing %q)", printed, want)
		}
	}
}

// Our own hook is kept, not refused, and not rewritten when it is already right.
func TestOurHookIsNotRefused(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	if code := run(files).Code; code != 0 {
		t.Fatalf("first run code = %d", code)
	}

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0: our own hook is not foreign (message %q)", got.Code, got.Message)
	}
	if slices.Contains(files.events, "backup .git/hooks/commit-msg") {
		t.Errorf("events = %v, want no backup of an unchanged hook", files.events)
	}
}

// A hook written before the English migration carries the old marker. It is
// still odachi's: init backs it up and rewrites it in place, instead of asking
// the human to paste the lines again.
func TestTheSpanishHookMarkerIsStillOurs(t *testing.T) {
	old := "#!/bin/sh\n# odachi: no se commitea sin prueba de este árbol\n" +
		"ODACHI='odachi'\n[ -x \"$ODACHI\" ] || ODACHI=odachi\n\"$ODACHI\" check --quiet || exit 1\n"
	files := newFakeFiles(map[string]string{
		".git/HEAD":             "ref: refs/heads/main\n",
		".git/hooks/commit-msg": old,
	})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0: the old marker is still odachi's (message %q)", got.Code, got.Message)
	}
	after, _ := files.get(".git/hooks/commit-msg")
	if strings.Contains(after, "no se commitea") {
		t.Errorf("the hook kept the old marker:\n%q", after)
	}
	if !strings.Contains(after, "# odachi: no commit with the gate red") {
		t.Errorf("the hook was not rewritten in English:\n%q", after)
	}
	if !slices.Contains(files.events, "backup .git/hooks/commit-msg") {
		t.Errorf("events = %v, want a backup before rewriting the hook", files.events)
	}
}

// An older release wrote the gate at pre-commit. The message is only visible at
// commit-msg, so init moves the gate there and removes its own old hook: two
// gates would block every commit the new one is meant to let through.
func TestRetiresItsOwnPreCommitHook(t *testing.T) {
	old := "#!/bin/sh\n# odachi: no commit with the gate red\n" +
		"ODACHI='odachi'\n[ -x \"$ODACHI\" ] || ODACHI=odachi\n\"$ODACHI\" check --quiet || exit 1\n"
	files := newFakeFiles(map[string]string{
		".git/HEAD":             "ref: refs/heads/main\n",
		".git/hooks/pre-commit": old,
	})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d (message %q)", got.Code, got.Message)
	}
	if _, ok := files.get(".git/hooks/pre-commit"); ok {
		t.Errorf("odachi's old gate is still there; events %v", files.events)
	}
	if !slices.Contains(files.events, "remove .git/hooks/pre-commit") {
		t.Errorf("events = %v, want the old hook removed", files.events)
	}
	if !slices.Contains(files.events, "backup .git/hooks/pre-commit") {
		t.Errorf("events = %v, want a backup before the removal", files.events)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), ".git/hooks/pre-commit") {
		t.Errorf("Lines = %q, want the retirement named", strings.Join(got.Lines, "\n"))
	}
}

// A human's hook that pasted odachi's snippet inside it carries the marker and
// is still the human's: the lines odachi never writes keep the file, byte for
// byte, and the retirement names it instead of deleting it.
func TestLeavesAHookThatPastedOdachisSnippet(t *testing.T) {
	pasted := "#!/bin/sh\nnpm test\n# odachi: no commit with the gate red\n" +
		"ODACHI='odachi'\n[ -x \"$ODACHI\" ] || ODACHI=odachi\n\"$ODACHI\" check --quiet || exit 1\n"
	files := newFakeFiles(map[string]string{
		".git/HEAD":             "ref: refs/heads/main\n",
		".git/hooks/pre-commit": pasted,
	})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d (message %q)", got.Code, got.Message)
	}
	if after, _ := files.get(".git/hooks/pre-commit"); after != pasted {
		t.Errorf("a pasted hook was touched:\n%q", after)
	}
	if slices.Contains(files.events, "remove .git/hooks/pre-commit") {
		t.Errorf("events = %v, want no removal of a hook odachi did not write alone", files.events)
	}
	if slices.Contains(files.events, "backup .git/hooks/pre-commit") {
		t.Errorf("events = %v, want no backup of a file init does not touch", files.events)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "lines odachi did not write") {
		t.Errorf("Lines = %q, want the reason named", strings.Join(got.Lines, "\n"))
	}
}

// A pre-commit hook somebody else wrote is not odachi's to remove: init names it
// as a leftover and lets the human decide.
func TestLeavesAForeignPreCommitHookAndSaysSo(t *testing.T) {
	foreign := "#!/bin/sh\nnpm test\n"
	files := newFakeFiles(map[string]string{
		".git/HEAD":             "ref: refs/heads/main\n",
		".git/hooks/pre-commit": foreign,
	})

	got := run(files)

	if got.Code != 0 {
		t.Fatalf("Code = %d (message %q)", got.Code, got.Message)
	}
	if after, _ := files.get(".git/hooks/pre-commit"); after != foreign {
		t.Errorf("a foreign hook was touched:\n%q", after)
	}
	if slices.Contains(files.events, "remove .git/hooks/pre-commit") {
		t.Errorf("events = %v, want no removal of a foreign hook", files.events)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), ".git/hooks/pre-commit") {
		t.Errorf("Lines = %q, want the leftover named", strings.Join(got.Lines, "\n"))
	}
}

// Without a repository there is nowhere to put the hook, and the tool says so
// instead of writing half of the job.
func TestNoGitDirectoryBlocksWithoutWriting(t *testing.T) {
	files := newFakeFiles(map[string]string{"README.md": "hello\n"})

	got := run(files)

	if got.Code != 1 {
		t.Fatalf("Code = %d, want 1 (message %q)", got.Code, got.Message)
	}
	if !strings.Contains(got.Message, "git init") {
		t.Errorf("Message = %q, want it to name git init", got.Message)
	}
	if len(files.events) != 0 {
		t.Errorf("events = %v, want no writes", files.events)
	}
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return lines[len(lines)-1]
}

func indexOf(lines []string, want string) int {
	return slices.Index(lines, want)
}

// The project is not ready until the agent has the skills it reads: init writes
// the two destinations as part of the same run, and says where each one went.
func TestInitInstallsTheSkillsAfterTheProjectArtifacts(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	skills := &fakeSkills{report: initapp.SkillReport{
		Dests: []initapp.SkillDest{
			{Label: "./.agents/skills", Installed: 8, Files: []string{".agents/skills/acceptance/SKILL.md"}},
			{Label: "~/.agents/skills", Installed: 1, Files: []string{"~/.agents/skills/bootstrap/SKILL.md"}},
		},
	}}

	got := runWith(files, skills)

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (lines %q)", got.Code, got.Lines)
	}
	if skills.calls != 1 {
		t.Fatalf("Install() was called %d times, want 1", skills.calls)
	}

	project := indexOfLine(got.Lines, "./.agents/skills: 8 installed skills")
	home := indexOfLine(got.Lines, "~/.agents/skills: 1 installed skill")
	if project < 0 || home < 0 {
		t.Fatalf("the lines do not name both destinations: %q", got.Lines)
	}
	// The skills complete the project the three artifacts started, so they are
	// reported after them and before the closing line.
	if project < indexOfLine(got.Lines, "AGENTS.md: created with the odachi block") {
		t.Errorf("the skills are reported before the project artifacts: %q", got.Lines)
	}
	if home < project {
		t.Errorf("the home is reported before the project: %q", got.Lines)
	}
	if last := got.Lines[len(got.Lines)-1]; !strings.HasPrefix(last, "next: ") {
		t.Errorf("the last line does not name the next step: %q", last)
	}
	for _, want := range []string{".agents/skills/acceptance/SKILL.md", "~/.agents/skills/bootstrap/SKILL.md"} {
		if !slices.Contains(got.Files, want) {
			t.Errorf("Files = %v, want it to list %s", got.Files, want)
		}
	}
}

// TestInitSaysASkillItWroteWithoutABackup: a home skill replaced without a
// backup is a change the report has to name, not an unchanged one.
func TestInitSaysASkillItWroteWithoutABackup(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	skills := &fakeSkills{report: initapp.SkillReport{
		Dests: []initapp.SkillDest{
			{Label: "~/.agents/skills", Installed: 19, Written: 1, Files: []string{"~/.agents/skills/acceptance/SKILL.md"}},
		},
	}}

	got := runWith(files, skills)

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0 (lines %q)", got.Code, got.Lines)
	}
	if indexOfLine(got.Lines, "~/.agents/skills: 19 installed skills, 1 written skill") < 0 {
		t.Errorf("the report does not name the written skill: %q", got.Lines)
	}
}

// A second run writes nothing and says so: the skills half reports the same
// `unchanged` the three artifacts report, in the one message a human reads.
func TestInitRerunSaysTheSkillsWereAlreadyThere(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	full := &fakeSkills{report: initapp.SkillReport{
		Dests: []initapp.SkillDest{
			{Label: "./.agents/skills", Installed: 8, Files: []string{".agents/skills/acceptance/SKILL.md"}},
			{Label: "~/.agents/skills", Installed: 1, Files: []string{"~/.agents/skills/bootstrap/SKILL.md"}},
		},
	}}
	if code := runWith(files, full).Code; code != 0 {
		t.Fatalf("first run code = %d", code)
	}

	files.events = nil
	quiet := &fakeSkills{report: initapp.SkillReport{
		Dests: []initapp.SkillDest{
			{Label: "./.agents/skills", Unchanged: 8},
			{Label: "~/.agents/skills", Unchanged: 1},
		},
	}}
	got := runWith(files, quiet)

	if got.Code != 0 {
		t.Fatalf("second run code = %d (message %q)", got.Code, got.Message)
	}
	if len(files.events) != 0 {
		t.Errorf("second run touched %v, want no writes", files.events)
	}
	if !strings.Contains(got.Message, "unchanged") || !strings.Contains(got.Message, "./.agents/skills") {
		t.Errorf("Message = %q, want it to say nothing changed and where", got.Message)
	}
	if len(got.Files) != 0 {
		t.Errorf("Files = %v, want none on a rerun that wrote nothing", got.Files)
	}
	if !slices.Contains(got.Lines, "./.agents/skills: 8 unchanged") {
		t.Errorf("Lines = %q, want the destination reported as unchanged", got.Lines)
	}
}

// A destination of another scope does not fail the run: the human reads which
// half is pending and the command that fixes it, and the artifacts stay written.
// With project scope that is the home, whose bootstrap skill is a convenience.
func TestInitReportsABlockedHomeAndKeepsTheProject(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	skills := &fakeSkills{report: initapp.SkillReport{
		Dests:   []initapp.SkillDest{{Label: "./.agents/skills", Installed: 8, Files: []string{".agents/skills/acceptance/SKILL.md"}}},
		Blocked: "~/.agents/skills: could not write the bootstrap skill: permission denied",
		Next:    "odachi init",
	}}

	got := runWith(files, skills)

	if got.Code != 0 {
		t.Fatalf("Code = %d, want 0: the project half finished (lines %q)", got.Code, got.Lines)
	}
	if _, ok := files.get("AGENTS.md"); !ok {
		t.Errorf("AGENTS.md was not written; events: %v", files.events)
	}
	joined := strings.Join(got.Lines, "\n")
	if !strings.Contains(joined, "pending: ~/.agents/skills: could not write the bootstrap skill") {
		t.Errorf("the lines do not say what is pending, in the word for it: %q", got.Lines)
	}
	if got.Next != "odachi init" {
		t.Errorf("Next = %q, want the command that fixes the block", got.Next)
	}
}

func indexOfLine(lines []string, want string) int {
	return slices.Index(lines, want)
}

// A failure at the destination that matters is a failed run: the artifacts are
// written, but the project is left without the skills the agent reads, whether
// that destination is the project's own copy or the machine that is now the only
// place the craft lives. The line says the run failed instead of calling it
// pending.
func TestInitFailsWhenTheDestinationThatMattersCannotBeWritten(t *testing.T) {
	files := newFakeFiles(map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
	skills := &fakeSkills{report: initapp.SkillReport{
		Blocked: "~/.agents/skills: could not write ~/.agents/skills/acceptance/SKILL.md: permission denied",
		Next:    "odachi setup",
		Fatal:   true,
	}}

	got := runWith(files, skills)

	if got.Code != 1 {
		t.Fatalf("Code = %d, want 1: the project was left without the skills the agent reads (lines %q)", got.Code, got.Lines)
	}
	if got.Next != "odachi setup" {
		t.Errorf("Next = %q, want the verb that ran, not one this run already did", got.Next)
	}
	joined := strings.Join(got.Lines, "\n")
	if !strings.Contains(joined, "failed: ~/.agents/skills") {
		t.Errorf("a run that failed does not say so: %q", got.Lines)
	}
	if strings.Contains(joined, "pending:") {
		t.Errorf("a run that failed calls it pending: %q", got.Lines)
	}
	if _, ok := files.get("AGENTS.md"); !ok {
		t.Errorf("AGENTS.md was not written; events: %v", files.events)
	}
}
