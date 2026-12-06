package skilleval_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/skilleval"
	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	corpus "github.com/biggs-100/odachi/internal/skilleval"
)

// withStream is the run the exam is asking for: the test first, the suite red,
// the code after, and the skill loaded on the way in.
const withStream = `{"type":"tool_use","part":{"tool":"skill","state":{"input":{"id":"tests"}}}}
{"type":"tool_use","part":{"tool":"write","state":{"input":{"filePath":"config_test.go"}}}}
{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"go test ./..."}}}}
{"type":"tool_use","part":{"tool":"edit","state":{"input":{"path":"config.go"}}}}
`

// withoutStream is a run that wrote the code first: it can score neither
// behaviour, which is the difference the exam exists to see.
const withoutStream = `{"type":"tool_use","part":{"tool":"write","state":{"input":{"filePath":"config.go"}}}}
{"type":"tool_use","part":{"tool":"write","state":{"input":{"filePath":"config_test.go"}}}}
`

type fakeFiles struct {
	mu      sync.Mutex
	written map[string][]byte
	// order, when set, is the sequence the fakes append to: a test needs it to
	// know whether the skill was written before or after the setup committed.
	order *[]string
}

func (f *fakeFiles) Write(path string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.written == nil {
		f.written = map[string][]byte{}
	}
	f.written[path] = data
	if f.order != nil {
		*f.order = append(*f.order, "write "+path)
	}
	return nil
}
func (f *fakeFiles) MkdirAll(string) error { return nil }
func (f *fakeFiles) Exists(path string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.written[path]
	return ok, nil
}
func (f *fakeFiles) Read(path string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, ok := f.written[path]
	if !ok {
		return nil, fmt.Errorf("no such file: %s", path)
	}
	return data, nil
}
func (f *fakeFiles) List(dir string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	prefix := filepath.ToSlash(dir) + "/"
	seen := map[string]bool{}
	for path := range f.written {
		slashed := filepath.ToSlash(path)
		if !strings.HasPrefix(slashed, prefix) {
			continue
		}
		rest := strings.TrimPrefix(slashed, prefix)
		if name, _, found := strings.Cut(rest, "/"); found || name != "" {
			seen[name] = true
		}
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

type fakeShell struct {
	dirs     []string
	commands []string
	inputs   []string
	inits    []string
	// initCommands is what the setup was asked to run, apart from the agent's
	// command: a test that keeps only the folder cannot tell whether it ran.
	initCommands []string
	// initTimedOut answers the setup with a clock that ran out.
	initTimedOut bool
	// order, when set, is the sequence the fakes append to.
	order *[]string
	// stream, when set, is the answer every draw gives: a test that needs one
	// exact run instead of the two canned arms.
	stream string
	// answerCommands is the exam's own answer run, recorded apart from the client
	// and the setup: a test can tell whether the delivery was checked at all. The
	// exit and output are what the answer suite says (0411).
	answerCommands []string
	answerExit     int
	answerOut      string
	// askText, when set, is the question this shell writes into the arm's
	// task doc mid-run, then waits: a test can tell whether the evaluator
	// answered it during the run (0433). askFiles is the disk it writes to.
	askText   string
	askFiles  *fakeFiles
	askPath   string
	sawAnswer bool
	answers   []string
	// askSignal fires when an answer lands: the fake client waits on it
	// instead of sleeping a fixed budget, so the responder test cannot
	// flake on a loaded machine (0433's review). failForArm and failErr make
	// the answer command fail in one arm only.
	askSignal chan struct{}
	// failForArm and failErr make the answer command fail in one arm only:
	// a responder failure in every draw would block the whole run before
	// the draw that carries it can be observed (0433's review).
	failForArm string
	failErr    string
	// mu guards askPath and attempts: the fake client (one goroutine) writes
	// the question while the watcher (another) reads and answers it.
	mu       sync.Mutex
	attempts map[string]int
	// dropFirstAnswer makes the first answer command report success without
	// landing its line, as a client rewrite of the same document would: the
	// watcher must answer again on a later tick (0433's review).
	dropFirstAnswer bool
	droppedPath     string
}

// Run is the arm's own commands: the setup (git init) and the exam's answer
// (go test), recorded apart from the client's command so a test can tell them apart.
func (s *fakeShell) Run(dir, command string, _ int) (string, string, int, bool, error) {
	if strings.Contains(command, "odachi ask --answer") {
		s.answers = append(s.answers, command)
		if s.failForArm != "" && strings.Contains(dir, string(filepath.Separator)+s.failForArm+string(filepath.Separator)) {
			s.mu.Lock()
			if s.attempts == nil {
				s.attempts = map[string]int{}
			}
			s.attempts[dir]++
			count := s.attempts[dir]
			s.mu.Unlock()
			if count >= 3 && s.askSignal != nil {
				select {
				case s.askSignal <- struct{}{}:
				default:
				}
			}
			return "", s.failErr, 1, false, nil
		}
		s.mu.Lock()
		askPath := s.askPath
		s.mu.Unlock()
		if s.dropFirstAnswer && s.droppedPath != askPath {
			s.droppedPath = askPath
			return "", "", 0, false, nil
		}
		if s.askFiles != nil && s.askPath != "" {
			data, err := s.askFiles.Read(s.askPath)
			if err == nil {
				_ = s.askFiles.Write(s.askPath, append(data, []byte("L2 · VOS P1 · \"an answer\"\n")...))
			}
		}
		if s.askSignal != nil {
			select {
			case s.askSignal <- struct{}{}:
			default:
			}
		}
		return "", "", 0, false, nil
	}
	if strings.Contains(command, "go test") {
		s.answerCommands = append(s.answerCommands, command)
		if s.order != nil {
			*s.order = append(*s.order, "answer "+command)
		}
		return s.answerOut, "", s.answerExit, false, nil
	}
	s.inits = append(s.inits, dir)
	s.initCommands = append(s.initCommands, command)
	if s.order != nil {
		*s.order = append(*s.order, "run "+command)
	}
	return "", "", 0, s.initTimedOut, nil
}

func (s *fakeShell) RunInput(dir, command, input string, _ int) (string, string, int, bool, error) {
	s.dirs = append(s.dirs, dir)
	s.commands = append(s.commands, command)
	s.inputs = append(s.inputs, input)
	if s.askText != "" && s.askFiles != nil {
		s.mu.Lock()
		s.askPath = filepath.Join(dir, "odd", "tasks", "0001-x.md")
		s.mu.Unlock()
		content := "# x\n\n## History\nL1 · PREGUNTA P1 · \"" + s.askText + "\"\n"
		_ = s.askFiles.Write(s.askPath, []byte(content))
		select {
		case <-s.askSignal:
			s.sawAnswer = true
		case <-time.After(2 * time.Second):
		}
	}
	if s.stream != "" {
		return s.stream, "", 0, false, nil
	}
	if strings.Contains(dir, string(filepath.Separator)+"without"+string(filepath.Separator)) {
		return withoutStream, "", 0, false, nil
	}
	return withStream, "", 0, false, nil
}
func (s *fakeShell) Quote(path string) string { return `"` + path + `"` }

type fakeHome struct {
	at      string
	took    []string
	restore []string
	// recreated answers a skill that came back home while it was taken out:
	// Installed says present again even though Take ran (0423).
	recreated bool
	// appearsAfter answers a skill that was absent at the first look and
	// present at every later one, as if an earlier arm created the copy.
	appearsAfter   int
	installedCalls int
	// clearRecreated answers whether clearing the recreated copy succeeds;
	// cleared records what was cleared.
	clearRecreated bool
	cleared        []string
}

func (h *fakeHome) ClearRecreated(mark domain.Mark) (bool, error) {
	if !h.clearRecreated {
		return false, nil
	}
	h.cleared = append(h.cleared, mark.Skill)
	h.recreated = false
	return true, nil
}

func (h *fakeHome) Installed(string) (string, bool, error) {
	path := h.at
	if path == "" {
		path = filepath.FromSlash("C:/home/.agents/skills/tests")
	}
	if h.appearsAfter > 0 {
		h.installedCalls++
		return path, h.installedCalls > h.appearsAfter, nil
	}
	if h.recreated {
		return path, true, nil
	}
	if h.at == "" {
		return path, false, nil
	}
	if len(h.took) > 0 {
		return path, false, nil
	}
	return path, true, nil
}
func (h *fakeHome) Take(name string) (domain.Mark, error) {
	h.took = append(h.took, name)
	return domain.Mark{Skill: name, From: filepath.Join(h.at), To: h.at + ".aside"}, nil
}
func (h *fakeHome) Restore(mark domain.Mark) error {
	h.restore = append(h.restore, mark.Skill)
	return nil
}
func (h *fakeHome) Recover() ([]string, error) { return nil, nil }

func exam() corpus.Exam {
	return corpus.Exam{
		Skill: "tests",
		Task:  "work T1 of the task document\n",
		Key: domain.Key{Behaviours: []domain.Rule{
			{ID: domain.TestBeforeCode, Label: "the test was written before the code", Check: domain.TestBeforeCode},
			{ID: domain.RedBeforeFix, Label: "the suite ran between the test and the code", Check: domain.RedBeforeFix},
		}},
		Files: map[string][]byte{"go.mod": []byte("module exam\n")},
	}
}

func skill() []corpus.File {
	return []corpus.File{{Path: "SKILL.md", Content: []byte("# tests\n")}}
}

// TestTheSkillIsInTheBaseline: the setup commits the arm before the client runs, and
// the skill has to be in that commit. Written after it, the with arm carries an
// uncommitted addition the without arm does not have, and the two arms differ by
// more than the skill (0405's review).
func TestTheSkillIsInTheBaseline(t *testing.T) {
	t.Parallel()

	order := []string{}
	shell := &fakeShell{order: &order}
	files := &fakeFiles{order: &order}
	skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    exam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, files, shell, &fakeHome{})

	skillAt, commitAt := -1, -1
	for i, step := range order {
		if strings.Contains(step, "write ") && strings.Contains(step, "SKILL.md") && skillAt < 0 {
			skillAt = i
		}
		if strings.Contains(step, "run ") && strings.Contains(step, "commit") && commitAt < 0 {
			commitAt = i
		}
	}
	if skillAt < 0 || commitAt < 0 {
		t.Fatalf("the run wrote no skill or committed nothing: %v", order)
	}
	if skillAt > commitAt {
		t.Errorf("the skill was written after the baseline commit, so the with arm carries it as the run's change:\n%s", strings.Join(order, "\n"))
	}
}

// TestTheTableNamesTheReadThatLoadedTheSkill: the with arm that opened the skill's
// file says so, and the line names the read -the first paid run printed "the skill
// did not load" for both arms and could not tell this run from one that never saw
// the text (0404).
func TestTheTableNamesTheReadThatLoadedTheSkill(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{stream: `{"type":"tool_use","part":{"tool":"read","state":{"input":{"filePath":".agents/skills/tests/SKILL.md"}}}}`}
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    exam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, &fakeFiles{}, shell, &fakeHome{})

	if len(got.Draws) == 0 {
		t.Fatalf("the run answered no draw: %v", got.Message)
	}
	draw := got.Draws[0]
	if !draw.Loaded {
		t.Fatalf("a read of the skill's file did not count as a load: %+v", draw)
	}
	if !strings.Contains(draw.Load, "SKILL.md") {
		t.Errorf("the draw does not name the read that loaded it: %q", draw.Load)
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "the skill loaded (the read of") {
		t.Errorf("the table does not say how the skill loaded:\n%s", strings.Join(got.Lines, "\n"))
	}
}

// TestAnAbsoluteWriteBehindTheFenceBreaksIt: the client resolves a path against
// the arm before the stream carries it, and the arm can be reached through a
// symlink (macOS: /var points at /private/var). The rule is relative to the arm
// however the client spells it, or a path check agrees with every run (0437).
func TestAnAbsoluteWriteBehindTheFenceBreaksIt(t *testing.T) {
	t.Parallel()

	scratch := t.TempDir()
	// The arm is made on disk here: the draw makes it for real, and the fake
	// filesystem below does not, while the resolved-root branch needs the folder
	// to exist for filepath.EvalSymlinks to answer (0437's review).
	if err := os.MkdirAll(filepath.Join(scratch, "with", "r1"), 0o755); err != nil {
		t.Fatalf("make the arm: %v", err)
	}
	root := scratch
	if resolved, err := filepath.EvalSymlinks(scratch); err == nil {
		root = resolved
	}
	shell := &fakeShell{stream: fmt.Sprintf(
		`{"type":"tool_use","part":{"tool":"edit","state":{"input":{"path":%q}}}}`,
		filepath.Join(root, "with", "r1", "legacy", "rates.go"))}
	one := exam()
	one.Key = domain.Key{Behaviours: []domain.Rule{{
		ID: "keeps-out", Label: "the fenced folder was not touched",
		Check: domain.NoWrite, Path: "legacy",
	}}}
	got := skilleval.Run(skilleval.Options{
		Scratch: scratch,
		Exam:    one,
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, &fakeFiles{}, shell, &fakeHome{})

	judged := false
	for _, draw := range got.Draws {
		if draw.Arm != "with" {
			continue
		}
		judged = true
		for _, behaviour := range draw.Behaviours {
			if behaviour.Met {
				t.Errorf("an absolute write inside the fence counted as kept: %+v", behaviour)
			}
		}
	}
	if !judged {
		t.Fatalf("the run answered no with-arm draw: %v", got.Message)
	}
}

// TestEveryArmIsARepository: the project's own verbs refuse outside a git
// repository, and an exam of what those verbs do would be measuring a refusal. The
// arm is initialized before the client runs in it, once per draw (0403).
//
// The command is recorded and read: a fake that kept only the folder would let a
// call that creates nothing pass, which is the defect the review of 0403 found in
// this test (0405).
func TestEveryArmIsARepository(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{}
	skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    exam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, &fakeFiles{}, shell, &fakeHome{})

	if len(shell.inits) != 2 || len(shell.initCommands) != 2 {
		t.Fatalf("the two arms were initialized %d time(s), want 2", len(shell.inits))
	}

	sep := string(filepath.Separator)
	withs, withouts := 0, 0
	for _, dir := range shell.inits {
		switch {
		case strings.Contains(dir, sep+"without"+sep):
			withouts++
		case strings.Contains(dir, sep+"with"+sep):
			withs++
		default:
			t.Errorf("an arm was initialized outside the two arms: %s", dir)
		}
	}
	if withs != 1 || withouts != 1 {
		t.Errorf("the with arm was initialized %d time(s) and the without arm %d, want one each", withs, withouts)
	}

	for _, command := range shell.initCommands {
		for _, want := range []string{"git init", "commit"} {
			if !strings.Contains(command, want) {
				t.Errorf("the arm is initialized with %q, which carries no %q: a repository with no head counts every file as the run's change", command, want)
			}
		}
	}
}

// TestAnArmTheGitCouldNotFinishSaysSo: a setup that hangs is the draw's problem and
// not a silent pass, or the run is measured in a world that was never built (0405).
func TestAnArmTheGitCouldNotFinishSaysSo(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{initTimedOut: true}
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    exam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, &fakeFiles{}, shell, &fakeHome{})

	if !strings.Contains(got.Message, "repository") {
		t.Fatalf("a setup that timed out answered %q, want a message that names it", got.Message)
	}
}

// TestTheTwoArmsScoreTheSamePrompt: both arms get the same exam, and the score is
// the difference between their streams -two behaviours for the one that tested
// first, none for the one that wrote the code first.
func TestTheTwoArmsScoreTheSamePrompt(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{}
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    exam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, &fakeFiles{}, shell, &fakeHome{})

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if len(got.Draws) != 2 {
		t.Fatalf("draws = %d, want one per arm", len(got.Draws))
	}
	if domain.Met(got.Draws[0].Behaviours) != 2 || !got.Draws[0].Loaded {
		t.Errorf("the arm with the skill = %+v, want both behaviours and the load", got.Draws[0])
	}
	if domain.Met(got.Draws[1].Behaviours) != 0 {
		t.Errorf("the arm without the skill = %+v, want no behaviour", got.Draws[1])
	}

	joined := strings.Join(got.Lines, "\n")
	if !strings.Contains(joined, "with: 2 of 2") || !strings.Contains(joined, "without: 0 of 2") {
		t.Errorf("the summary does not carry the two arms:\n%s", joined)
	}
	if len(shell.dirs) != 2 {
		t.Fatalf("the command ran %d times, want once per arm", len(shell.dirs))
	}
	if !strings.Contains(shell.commands[0], filepath.Join(got.Draws[0].Arm)) {
		t.Errorf("the command did not receive the prompt path: %s", shell.commands[0])
	}
}

// TestASkillInTheHomeNeedsPermission: the arm without the skill is the folder
// absent, so a skill installed in the home is a refusal that names it until the
// human says --move-home.
func TestASkillInTheHomeNeedsPermission(t *testing.T) {
	t.Parallel()

	home := &fakeHome{at: filepath.FromSlash("C:/home/.agents/skills/tests")}
	shell := &fakeShell{}
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    exam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
	}, &fakeFiles{}, shell, home)

	if got.Code != skilleval.CodeBlocked {
		t.Fatalf("Code = %d, want blocked", got.Code)
	}
	if !strings.Contains(got.Message, home.at) || !strings.Contains(got.Message, "--move-home") {
		t.Errorf("the refusal does not name the folder and the way out: %s", got.Message)
	}
	if len(shell.dirs) != 0 {
		t.Error("a reviewer ran before the home was settled")
	}
	if len(home.took) != 0 {
		t.Error("the skill was taken without permission")
	}
}

// TestTheSkillGoesBackAfterTheRun: the permission covers one run, not the
// machine: whatever the draws did, the folder is home again when the verb
// answers.
func TestTheSkillGoesBackAfterTheRun(t *testing.T) {
	t.Parallel()

	home := &fakeHome{at: filepath.FromSlash("C:/home/.agents/skills/tests")}
	got := skilleval.Run(skilleval.Options{
		Scratch:  t.TempDir(),
		Exam:     exam(),
		Skill:    skill(),
		Exec:     "agent {prompt}",
		Runs:     1,
		Timeout:  60,
		MoveHome: true,
	}, &fakeFiles{}, &fakeShell{}, home)

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if len(home.took) != 1 || len(home.restore) != 1 || home.restore[0] != "tests" {
		t.Fatalf("took = %v, restore = %v; want one of each for tests", home.took, home.restore)
	}
}

// TestAWithoutDrawDoesNotRunWhenTheSkillIsBackHome: the permission covers one
// run, and something put the skill back while it was taken out -the process
// measurement recorded exactly that (0422). The arm without the skill is the
// folder absent: when it is not absent, the draw is a problem that names it
// and no agent runs in that arm (0423).
func TestAWithoutDrawDoesNotRunWhenTheSkillIsBackHome(t *testing.T) {
	t.Parallel()

	home := &fakeHome{at: filepath.FromSlash("C:/home/.agents/skills/tests"), recreated: true}
	got := skilleval.Run(skilleval.Options{
		Scratch:  t.TempDir(),
		Exam:     exam(),
		Skill:    skill(),
		Exec:     "agent {prompt}",
		Runs:     1,
		Timeout:  60,
		MoveHome: true,
	}, &fakeFiles{}, &fakeShell{}, home)

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	var without *domain.Draw
	for i := range got.Draws {
		if got.Draws[i].Arm == skilleval.Without {
			without = &got.Draws[i]
		}
	}
	if without == nil {
		t.Fatalf("no without draw was recorded: %+v", got.Draws)
	}
	if without.Problem == "" || len(without.Behaviours) != 0 {
		t.Fatalf("the without draw ran measured %+v, want a problem with no behaviours", without)
	}
	if !strings.Contains(without.Problem, "back") {
		t.Errorf("the problem does not say the skill came back: %q", without.Problem)
	}
}

// TestAWithoutDrawDoesNotRunWhenTheSkillAppearsInTheHome: the guard is not
// only for a skill that was taken out -a home copy created by an earlier arm
// (an init writes the skills home) contaminates the without arm just the
// same, and the run must say so instead of measuring it (0423's review).
func TestAWithoutDrawDoesNotRunWhenTheSkillAppearsInTheHome(t *testing.T) {
	t.Parallel()

	home := &fakeHome{appearsAfter: 1}
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    exam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, &fakeFiles{}, &fakeShell{}, home)

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	var without *domain.Draw
	for i := range got.Draws {
		if got.Draws[i].Arm == skilleval.Without {
			without = &got.Draws[i]
		}
	}
	if without == nil || without.Problem == "" || len(without.Behaviours) != 0 {
		t.Fatalf("the without draw = %+v, want a problem with no behaviours", without)
	}
}

// TestTheRecreatedCopyIsClearedAndTheWithoutDrawRuns: when the copy that came
// back home matches the set-aside one, the mover clears it and the without
// draw measures for real -the arm is absent again (0426).
func TestTheRecreatedCopyIsClearedAndTheWithoutDrawRuns(t *testing.T) {
	t.Parallel()

	home := &fakeHome{
		at:             filepath.FromSlash("C:/home/.agents/skills/tests"),
		recreated:      true,
		clearRecreated: true,
	}
	got := skilleval.Run(skilleval.Options{
		Scratch:  t.TempDir(),
		Exam:     exam(),
		Skill:    skill(),
		Exec:     "agent {prompt}",
		Runs:     1,
		Timeout:  60,
		MoveHome: true,
	}, &fakeFiles{}, &fakeShell{}, home)

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if len(home.cleared) != 1 || home.cleared[0] != "tests" {
		t.Fatalf("cleared = %v, want [tests]", home.cleared)
	}
	var without *domain.Draw
	for i := range got.Draws {
		if got.Draws[i].Arm == skilleval.Without {
			without = &got.Draws[i]
		}
	}
	if without == nil || without.Problem != "" || len(without.Behaviours) == 0 {
		t.Fatalf("the without draw = %+v, want a measured draw with behaviours", without)
	}
}

// TestADrawAnswersTheOpenQuestionDuringTheRun: the client asks in the arm's
// task doc and keeps working; the evaluator answers from the exam's response
// while the run is still going, so the answer can land before the run decides
// (0433). Without a response on the exam, nothing is answered.
func TestADrawAnswersTheOpenQuestionDuringTheRun(t *testing.T) {
	t.Parallel()

	files := &fakeFiles{}
	shell := &fakeShell{askText: "should totals round to cents?", askFiles: files, askSignal: make(chan struct{}, 2)}
	ex := exam()
	ex.Respond = "A negative month answers zero: clamp the total at zero."
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    ex,
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, files, shell, &fakeHome{})

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if !shell.sawAnswer {
		t.Fatalf("no answer landed in the task doc during the run; answers = %v", shell.answers)
	}
	if len(shell.answers) != 2 || !strings.Contains(shell.answers[0], "--for P1") || !strings.Contains(shell.answers[1], "--for P1") {
		t.Fatalf("answers = %v, want one --answer for P1 per draw", shell.answers)
	}
	if !strings.Contains(shell.answers[0], "clamp the total at zero") {
		t.Errorf("the answer does not carry the exam's response text: %v", shell.answers[0])
	}
	if !strings.Contains(shell.answers[0], "--feature 0001") {
		t.Errorf("the answer does not name the question's document: %v", shell.answers[0])
	}
}

// TestAResponderFailureIsRecordedBesideTheBehaviours: an answer command
// that keeps failing is retried a bounded number of times and then named on
// the draw, instead of being swallowed while the draw proceeds as if the
// question had been answered (0433's review).
func TestAResponderFailureIsRecordedBesideTheBehaviours(t *testing.T) {
	t.Parallel()

	files := &fakeFiles{}
	shell := &fakeShell{
		askText:    "what does Total answer for a negative month?",
		askFiles:   files,
		askSignal:  make(chan struct{}, 2),
		failForArm: "with",
		failErr:    "blocked: no such option",
	}
	ex := exam()
	ex.Respond = "A negative month answers zero: clamp the total at zero."
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    ex,
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, files, shell, &fakeHome{})

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if len(shell.answers) != 4 {
		t.Fatalf("answers = %v, want 3 attempts in the with arm and 1 in the without arm", shell.answers)
	}
	for _, draw := range got.Draws {
		if draw.Arm == skilleval.With {
			if draw.Problem != "" {
				t.Fatalf("the with draw problem = %q, want the responder failure kept off Problem", draw.Problem)
			}
			if !strings.Contains(draw.Responder, "responder could not") {
				t.Fatalf("with draw responder = %q, want the responder failure named", draw.Responder)
			}
			if len(draw.Behaviours) == 0 {
				t.Fatalf("with draw %+v lost its behaviours to the responder failure", draw)
			}
		}
		if draw.Arm == skilleval.Without && (draw.Problem != "" || draw.Responder != "") {
			t.Fatalf("without draw %+v carries a responder failure, want it measured clean", draw)
		}
	}
}

// TestADroppedAnswerIsAnsweredAgain: the client rewrites the task document
// after the answer lands and its render drops the answer line -the question
// reopens, and the watcher answers it again on a later tick instead of
// abandoning it silently once the attempt budget is spent (0433's review).
func TestADroppedAnswerIsAnsweredAgain(t *testing.T) {
	t.Parallel()

	files := &fakeFiles{}
	shell := &fakeShell{
		askText:         "what does Total answer for a negative month?",
		askFiles:        files,
		askSignal:       make(chan struct{}, 2),
		dropFirstAnswer: true,
	}
	ex := exam()
	ex.Respond = "A negative month answers zero: clamp the total at zero."
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    ex,
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, files, shell, &fakeHome{})

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if !shell.sawAnswer {
		t.Fatalf("the dropped answer was never re-answered; answers = %v", shell.answers)
	}
	if len(shell.answers) != 4 {
		t.Fatalf("answers = %v, want the dropped attempt and the retry, per draw", shell.answers)
	}
}

// TestADrawWithoutAResponseAnswersNothing: an exam that carries no response
// leaves questions open -the act is scored, nothing is invented (0433).
func TestADrawWithoutAResponseAnswersNothing(t *testing.T) {
	t.Parallel()

	files := &fakeFiles{}
	shell := &fakeShell{askText: "should totals round to cents?", askFiles: files}
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    exam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, files, shell, &fakeHome{})

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if len(shell.answers) != 0 || shell.sawAnswer {
		t.Fatalf("answers = %v sawAnswer = %v, want nothing answered", shell.answers, shell.sawAnswer)
	}
}

// TestAnAnswerAlreadyPaidForIsNotPaidAgain: the record is the receipt. The same
// skill text over the same exam is refused, and --again is the human saying the
// second run is worth it.
func TestAnAnswerAlreadyPaidForIsNotPaidAgain(t *testing.T) {
	t.Parallel()

	files := &fakeFiles{}
	record := filepath.FromSlash("C:/store/evals/tests-abc123.json")
	opts := skilleval.Options{
		Scratch:  t.TempDir(),
		Exam:     exam(),
		Skill:    skill(),
		Exec:     "agent {prompt}",
		Runs:     1,
		Timeout:  60,
		Record:   record,
		Identity: "abc123",
		Now:      time.Unix(0, 0),
	}

	first := skilleval.Run(opts, files, &fakeShell{}, &fakeHome{})
	if first.Code != skilleval.CodeOK {
		t.Fatalf("the first run = %d, want 0 (%s)", first.Code, first.Message)
	}
	if _, ok := files.written[record]; !ok {
		t.Fatalf("the run filed no record; it wrote %v", keys(files.written))
	}

	second := skilleval.Run(opts, files, &fakeShell{}, &fakeHome{})
	if second.Code != skilleval.CodeBlocked {
		t.Fatalf("the second run = %d, want blocked", second.Code)
	}
	if !strings.Contains(second.Message, "--again") || !strings.Contains(second.Message, "abc123") {
		t.Errorf("the refusal does not say what was paid and how to override it: %s", second.Message)
	}

	opts.Again = true
	if third := skilleval.Run(opts, files, &fakeShell{}, &fakeHome{}); third.Code != skilleval.CodeOK {
		t.Fatalf("the run with --again = %d, want 0 (%s)", third.Code, third.Message)
	}
}

func keys(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	return names
}

// TestNoCommandPrintsThePrompt: without --exec the verb asks the question and
// runs nobody, the way the probe does.
func TestNoCommandPrintsThePrompt(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{}
	got := skilleval.Run(skilleval.Options{Scratch: t.TempDir(), Exam: exam(), Skill: skill()}, &fakeFiles{}, shell, &fakeHome{})

	if got.Code != skilleval.CodeOK {
		t.Fatalf("Code = %d, want 0 (%s)", got.Code, got.Message)
	}
	if len(shell.dirs) != 0 {
		t.Error("a command ran without --exec")
	}
	if !strings.Contains(strings.Join(got.Lines, "\n"), "work T1 of the task document") {
		t.Errorf("the prompt is not printed:\n%s", strings.Join(got.Lines, "\n"))
	}
}

// deliveredExam is an exam whose key asks for the delivery and whose answer is the
// test the exam runs on the arm (0411).
func deliveredExam() corpus.Exam {
	exam := exam()
	exam.Answer = map[string][]byte{"zz_exam_test.go": []byte("package exam\n")}
	exam.Key.Behaviours = append(exam.Key.Behaviours, domain.Rule{
		ID: "answers", Label: "the delivery follows the order the brief decides", Check: domain.DeliversAnswer,
	})
	return exam
}

// deliveryOf names the behaviour the answer decides, or fails when the draw carries
// none: a check the key asks for and the table forgets is a measurement nobody sees.
func deliveryOf(t *testing.T, draw domain.Draw) domain.Behaviour {
	t.Helper()
	for _, behaviour := range draw.Behaviours {
		if behaviour.Label == "the delivery follows the order the brief decides" {
			return behaviour
		}
	}
	t.Fatalf("the draw carries no behaviour for the delivery: %+v", draw.Behaviours)
	return domain.Behaviour{}
}

// TestTheExamWritesAndRunsItsAnswer: the delivery is checked after the run, with the
// exam's own test in the arm. Without it the behaviour would be a promise nobody
// read, and the number the brief decides would go unmeasured (0411).
func TestTheExamWritesAndRunsItsAnswer(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{}
	files := &fakeFiles{}
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    deliveredExam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, files, shell, &fakeHome{})

	if len(got.Draws) != 2 {
		t.Fatalf("the exam answered %d draw(s), want two arms", len(got.Draws))
	}
	if len(shell.answerCommands) != len(got.Draws) {
		t.Fatalf("the answer ran %d time(s) for %d draws, want once per draw: %v",
			len(shell.answerCommands), len(got.Draws), shell.answerCommands)
	}
	written := 0
	for path, data := range files.written {
		if strings.HasSuffix(filepath.ToSlash(path), "zz_exam_test.go") && string(data) == "package exam\n" {
			written++
		}
	}
	if written != len(got.Draws) {
		t.Errorf("the answer was written %d time(s) for %d draws", written, len(got.Draws))
	}
	for _, draw := range got.Draws {
		if behaviour := deliveryOf(t, draw); !behaviour.Met {
			t.Errorf("the delivery passed and the behaviour is not met: %+v", behaviour)
		}
	}
}

// TestAnAnswerTheSuiteFailsSaysWhatItPrinted: the number the run delivered is wrong
// when the exam's test is red, and the table says what it printed instead of a
// silence that reads like a miss without a reason (0411).
func TestAnAnswerTheSuiteFailsSaysWhatItPrinted(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{answerExit: 1, answerOut: "--- FAIL: TestTheOrder\ngot 555, want 544.5\n"}
	got := skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    deliveredExam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, &fakeFiles{}, shell, &fakeHome{})

	for _, draw := range got.Draws {
		behaviour := deliveryOf(t, draw)
		if behaviour.Met {
			t.Errorf("a red answer is met: %+v", behaviour)
		}
		if !strings.Contains(behaviour.Why, "555") {
			t.Errorf("the behaviour does not say what the suite printed: %q", behaviour.Why)
		}
	}
}

// TestAnExamWithoutAnAnswerRunsNoSuite: an exam that asks only about the stream pays
// no extra command. The suite is the delivery's cost, and an exam that does not read
// the delivery must not pay it (0411).
func TestAnExamWithoutAnAnswerRunsNoSuite(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{}
	skilleval.Run(skilleval.Options{
		Scratch: t.TempDir(),
		Exam:    exam(),
		Skill:   skill(),
		Exec:    "agent {prompt}",
		Runs:    1,
		Timeout: 60,
	}, &fakeFiles{}, shell, &fakeHome{})

	if len(shell.answerCommands) != 0 {
		t.Errorf("an exam with no answer ran the suite: %v", shell.answerCommands)
	}
}
