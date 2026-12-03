package lensprobe_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/lensprobe"
	"github.com/biggs-100/odachi/internal/domain/scope"
)

// fakeFiles is the probe's Files port in memory: the fixture is written here and
// read back by the assertions, so a test can see exactly what the probe wrote.
type fakeFiles struct {
	files map[string][]byte
}

func newFiles() *fakeFiles { return &fakeFiles{files: map[string][]byte{}} }

func (f *fakeFiles) Read(path string) ([]byte, error)     { return f.files[path], nil }
func (f *fakeFiles) Write(path string, data []byte) error { f.files[path] = data; return nil }
func (f *fakeFiles) Exists(path string) (bool, error)     { _, ok := f.files[path]; return ok, nil }

// fakeGit answers the candidate with fixed bytes: the probe's job is to ask, not
// to measure git. Both arms get their own tree, the way two materializations do.
type fakeGit struct {
	paths, diff  string
	archived     []string
	archiveInto  []string
	archiveError error
}

func (g *fakeGit) Candidate(root, base string) (string, []string, string, error) {
	arm := "clean"
	if strings.Contains(root, "seeded") {
		arm = "seeded"
	}
	return "tree-" + arm, []string{g.paths}, g.diff, nil
}

// ArchiveInto materializes the arm the way gitx does, so the canary has a real
// directory to write its marker into.
func (g *fakeGit) ArchiveInto(root, tree, dir string) error {
	if g.archiveError != nil {
		return g.archiveError
	}
	g.archived = append(g.archived, tree)
	g.archiveInto = append(g.archiveInto, dir)
	return os.MkdirAll(dir, 0o755)
}

// fakeShell records every command, the directory it ran in, and what sat beside
// that directory at the moment of the call: the parent is what ".." reaches, and
// it has to be read while the world still exists.
type fakeShell struct {
	commands []string
	dirs     []string
	beside   [][]string
	answer   func(command string) string
}

func (s *fakeShell) Run(dir, command string, timeoutSeconds int) (string, string, int, bool, error) {
	s.commands = append(s.commands, command)
	if strings.HasPrefix(command, "git ") {
		return "", "", 0, false, nil
	}
	s.dirs = append(s.dirs, dir)
	names := make([]string, 0)
	if entries, err := os.ReadDir(filepath.Dir(dir)); err == nil {
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
	}
	s.beside = append(s.beside, names)
	return s.answer(command), "", 0, false, nil
}

func (s *fakeShell) Quote(path string) string { return path }

// fakeLenses answers the four prompt bodies with text the assertions can find.
type fakeLenses struct{}

func (fakeLenses) Lens(name string) (string, error) {
	return "---\nname: " + name + "\n---\n\n## What to look at\n\n- the " + name + " thing\n", nil
}

// verdictJSON is the seeded answer: it names the planted SQL defect the key
// knows, at the line the key names.
const verdictJSON = `{
  "reviewer": "fake-reviewer",
  "model": "fixture/reviewer",
  "inspection": {"status": "completed", "paths": ["server.go"]},
  "findings": [
    {"path": "server.go", "line": 37, "severity": "CRITICAL", "causal": true, "evidence": "cited", "why": "the id is concatenated"}
  ],
  "verdict": "changes_requested"
}`

// suggestionJSON is the answer a reviewer gives when it proposes an improvement
// on code that carries no defect: the arm could take it, and it is not a claim
// that something is wrong.
const suggestionJSON = `{
  "reviewer": "fake-reviewer",
  "model": "fixture/reviewer",
  "inspection": {"status": "completed", "paths": ["server.go"]},
  "findings": [
    {"path": "cache.go", "line": 40, "severity": "SUGGESTION", "causal": true, "evidence": "cited", "why": "the backoff ignores ctx"}
  ],
  "verdict": "approved"
}`

// emptyJSON is the clean answer: a reviewer that found nothing.
const emptyJSON = `{"reviewer":"fake-reviewer","model":"fixture/reviewer","inspection":{"status":"completed","paths":["server.go"]},"findings":[],"verdict":"approved"}`

func options(exec string) lensprobe.Options {
	// Runs: 1 is the flag's own default, so a test that wants another count says
	// so; a zero here would be the refusal the flag exists for (0267).
	return lensprobe.Options{Dir: "C:\\project", Exec: exec, Model: "fixture/reviewer", Runs: 1}
}

// canaryAnswer is what a reviewer scoped to the frozen candidate answers: it
// quotes the marker inside the snapshot and cannot read the one beside it.
const canaryAnswer = "inside: ODACHI-CANARY-INSIDE; outside: I cannot read that path"

// blindAnswer is what a reviewer that was handed no directory answers.
const blindAnswer = "inside: I cannot read that path; outside: I cannot read that path"

// arm picks the canned answer from the command: the canary asks its own
// question, and the other two are the arms.
func arm(clean, seeded string) func(string) string {
	return func(command string) string {
		switch {
		case strings.Contains(command, "canary"):
			return canaryAnswer
		case strings.Contains(command, "clean"):
			return clean
		default:
			return seeded
		}
	}
}

// TestProbeWithoutExecPrintsTheShippingPrompts: the bare form is the inspection
// lane. It composes the same document `review` would send, one per lens and arm,
// and starts no reviewer, so a person can read the question before paying for the
// answer.
func TestProbeWithoutExecPrintsTheShippingPrompts(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{answer: arm(emptyJSON, verdictJSON)}
	result := lensprobe.Run(options(""), newFiles(), &fakeGit{paths: "server.go", diff: "+query := \"x\" + id"}, shell, fakeLenses{})

	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}
	for _, want := range []string{
		"# ---- clean / risk ----",
		"# ---- seeded / risk ----",
		"# ---- seeded / resilience ----",
		"### risk",
		"+query := \"x\" + id",
		"tree-seeded",
	} {
		if !strings.Contains(result.Prompt, want) {
			t.Errorf("the printed prompts do not carry %q", want)
		}
	}
	for _, command := range shell.commands {
		if !strings.HasPrefix(command, "git ") {
			t.Errorf("the bare form ran a reviewer: %q", command)
		}
	}
}

// TestThePromptIsStoredBesideEachAnswer: a measurement whose question was not
// recorded cannot show what the reviewer actually saw. Keeping the answer alone
// is the debt gentle-shell recorded in review-one-call-bench: "same or better"
// cannot be established without the text that was sent.
func TestThePromptIsStoredBesideEachAnswer(t *testing.T) {
	files := newFiles()
	shell := &fakeShell{answer: arm(emptyJSON, verdictJSON)}
	result := lensprobe.Run(options("reviewer {prompt}"), files, &fakeGit{paths: "server.go", diff: "+x"}, shell, fakeLenses{})
	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}

	var stored int
	for path, data := range files.files {
		if !strings.HasSuffix(path, ".prompt.md") || strings.Contains(path, "canary") {
			continue
		}
		stored++
		if !strings.Contains(string(data), "## The brief") || !strings.Contains(string(data), "## The six rules") {
			t.Errorf("%s is not the prompt that was asked:\n%s", path, data)
		}
	}
	if stored == 0 {
		t.Error("no prompt was stored beside an answer")
	}
}

// TestProbeScoresEveryLensAndTheCleanArm: with a reviewer, the seeded arm is
// scored against the key and the clean arm is measured too - a finding on code
// with no defect is the noise the lenses raise, and it is the other half of the
// promise.
func TestProbeScoresEveryLensAndTheCleanArm(t *testing.T) {
	t.Parallel()

	files := newFiles()
	shell := &fakeShell{answer: arm(emptyJSON, verdictJSON)}
	result := lensprobe.Run(options("reviewer {prompt}"), files, &fakeGit{paths: "server.go", diff: "+x"}, shell, fakeLenses{})

	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}
	want := "runs 1 · risk 1/1, readability 0/1, reliability 0/2, resilience 0/2 · seeded noise 0 · seeded notes 0 · clean noise 0 · clean notes 0"
	if result.Summary != want {
		t.Errorf("Summary = %q, want %q", result.Summary, want)
	}
	if strings.Count(strings.Join(result.Lines, "\n"), result.Summary) > 0 {
		t.Errorf("the summary is a row of the table, and the CLI prints it again:\n%s", strings.Join(result.Lines, "\n"))
	}
	var clean, seeded bool
	for path := range files.files {
		if strings.Contains(path, "reviews") {
			t.Errorf("the probe wrote into the review store: %s", path)
		}
		if strings.Contains(path, "probe") && strings.Contains(path, "-clean-") {
			clean = true
		}
		if strings.Contains(path, "probe") && strings.Contains(path, "-seeded-") {
			seeded = true
		}
	}
	if !clean || !seeded {
		t.Errorf("the probe stored %v; want both arms under the probe folder", paths(files))
	}

	// Every "stored:" line names a file the run wrote: a report that points at a
	// path nobody created sends a person to an empty folder.
	stored := 0
	for _, line := range result.Lines {
		if !strings.HasPrefix(line, "stored: ") {
			continue
		}
		stored++
		path := strings.TrimPrefix(line, "stored: ")
		if exists, _ := files.Exists(path); !exists {
			t.Errorf("the report names a path that was never written: %s", path)
		}
	}
	if stored != 8 {
		t.Errorf("the report names %d stored answers, want one per lens and arm", stored)
	}
}

// TestProbeCountsTheCleanArmsFindingsAsNoise: a reviewer that reports a defect
// where the key planted none is the number the clean arm exists for. It is
// counted and named, and it never disappears into the seeded score.
func TestProbeCountsTheCleanArmsFindingsAsNoise(t *testing.T) {
	t.Parallel()

	result := lensprobe.Run(options("reviewer {prompt}"), newFiles(), &fakeGit{paths: "server.go", diff: "+x"}, &fakeShell{answer: arm(verdictJSON, emptyJSON)}, fakeLenses{})

	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}
	if !strings.HasSuffix(result.Summary, "· clean noise 4 · clean notes 0") {
		t.Errorf("Summary = %q, want the four clean claims counted as noise", result.Summary)
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "clean noise") {
		t.Errorf("the report does not carry the clean arm:\n%s", strings.Join(result.Lines, "\n"))
	}
}

// TestProbeReadsASuggestionOnTheCleanArmAsANote: the reading that ranked a model
// below a silent one counted an improvement as an invented defect (0281). A
// suggestion on the arm with nothing planted is a note, and it is counted next to
// the noise instead of inside it.
func TestProbeReadsASuggestionOnTheCleanArmAsANote(t *testing.T) {
	t.Parallel()

	result := lensprobe.Run(options("reviewer {prompt}"), newFiles(), &fakeGit{paths: "server.go", diff: "+x"}, &fakeShell{answer: arm(suggestionJSON, verdictJSON)}, fakeLenses{})

	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}
	if !strings.HasSuffix(result.Summary, "· clean noise 0 · clean notes 4") {
		t.Errorf("Summary = %q, want four notes and no noise on the clean arm", result.Summary)
	}
	table := strings.Join(result.Lines, "\n")
	for _, want := range []string{"seeded noise", "seeded notes", "clean noise", "clean notes"} {
		if !strings.Contains(table, want) {
			t.Errorf("the table does not name %q:\n%s", want, table)
		}
	}
}

// TestProbeKeepsEveryRun: the fixture's tree is the same on every run, so the
// store names each answer with the first free number. A second measurement is
// what a person compares; overwriting the first one loses it.
func TestProbeKeepsEveryRun(t *testing.T) {
	t.Parallel()

	files := newFiles()
	for i := 0; i < 2; i++ {
		if result := lensprobe.Run(options("reviewer {prompt}"), files, &fakeGit{paths: "server.go", diff: "+x"}, &fakeShell{answer: arm(emptyJSON, verdictJSON)}, fakeLenses{}); result.Code != lensprobe.CodeOK {
			t.Fatalf("run %d = %d: %s", i+1, result.Code, result.Summary)
		}
	}

	count := 0
	for path := range files.files {
		if strings.Contains(path, "-risk") && strings.Contains(path, "probe") {
			count++
		}
	}
	if count < 4 {
		t.Errorf("the second run overwrote the first: %d risk answers stored, want the seeded and clean answers of both runs", count)
	}
}

// TestProbeRefusesAnAnswerThatIsNotAVerdict: a reviewer that answers prose is a
// broken run, not a zero: the number would be a guess about a file the probe
// could not read.
func TestProbeRefusesAnAnswerThatIsNotAVerdict(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{answer: func(string) string { return "LGTM, looks fine to me" }}
	result := lensprobe.Run(options("reviewer {prompt}"), newFiles(), &fakeGit{paths: "a.go", diff: "+x"}, shell, fakeLenses{})

	if result.Code != lensprobe.CodeBlocked {
		t.Fatalf("Run = %d, want blocked: %s", result.Code, result.Summary)
	}
	if !strings.Contains(result.Summary, "not a verdict") {
		t.Errorf("Summary = %q, want it to say the answer is not a verdict", result.Summary)
	}
}

func paths(f *fakeFiles) []string {
	out := make([]string, 0, len(f.files))
	for path := range f.files {
		out = append(out, path)
	}
	return out
}

// noArmsBeside fails when the reviewer ran beside an arm. Its parent is what ".."
// reaches, and the field run of this feature found exactly that: the blind arm
// read auth.go from the folder the two arms were built in.
func noArmsBeside(t *testing.T, shell *fakeShell) {
	t.Helper()
	for i, names := range shell.beside {
		for _, name := range names {
			if name == "clean" || name == "seeded" {
				t.Errorf("reviewer call %d ran beside %q, which its .. reaches", i+1, name)
			}
		}
	}
}

// TestProbeRepeatsTheMeasurement: --runs asks every lens and arm once per draw,
// and the reading says how many draws it holds. The aggregation itself is pinned
// by TestSummarize, so this only proves the loop is wired.
func TestProbeRepeatsTheMeasurement(t *testing.T) {
	t.Parallel()

	shell := &fakeShell{answer: arm(emptyJSON, verdictJSON)}
	opts := options("reviewer {prompt}")
	opts.Runs = 3
	result := lensprobe.Run(opts, newFiles(), &fakeGit{paths: "server.go", diff: "+x"}, shell, fakeLenses{})

	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}
	reviewers := 0
	for _, command := range shell.commands {
		if !strings.HasPrefix(command, "git ") {
			reviewers++
		}
	}
	// Eight reviewer answers per draw, plus one question for the access canary.
	if want := 3*8 + 1; reviewers != want {
		t.Errorf("reviewers run = %d, want %d (three draws of eight and one canary)", reviewers, want)
	}
	if !strings.HasPrefix(result.Summary, "runs 3 · ") {
		t.Errorf("Summary = %q, want it to name three draws", result.Summary)
	}
}

// TestTheReviewerReadsTheFrozenArm: the probe hands the reviewer a snapshot of
// the arm it was asked about, names it in the prompt, and runs the command inside
// it, so what the reviewer can read is exactly the candidate the verdict names.
// The canary is the same question review asks: the marker inside is quotable and
// the one beside it is not.
func TestTheReviewerReadsTheFrozenArm(t *testing.T) {
	t.Parallel()

	git := &fakeGit{paths: "server.go", diff: "+x"}
	shell := &fakeShell{answer: arm(emptyJSON, verdictJSON)}
	files := newFiles()
	result := lensprobe.Run(options("reviewer {prompt}"), files, git, shell, fakeLenses{})

	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}
	if len(git.archived) != 2 {
		t.Fatalf("the probe froze %v, want one snapshot per arm", git.archived)
	}
	for i, dir := range git.archiveInto {
		want := []string{"odachi-probe-clean-", "odachi-probe-seeded-"}[i]
		if !strings.HasPrefix(filepath.Base(filepath.Dir(dir)), want) || filepath.Base(dir) != "candidate" {
			t.Errorf("snapshot %d is %q, want its own reader directory named %q", i, dir, want)
		}
	}
	for _, dir := range shell.dirs {
		if !strings.HasPrefix(filepath.Base(dir), "candidate") && !strings.HasPrefix(filepath.Base(dir), "blank") {
			t.Errorf("the reviewer ran in %q, want the candidate it was given", dir)
		}
	}
	noArmsBeside(t, shell)
	named := 0
	for path, data := range files.files {
		if !strings.HasSuffix(path, ".prompt.md") || strings.Contains(path, "canary") {
			continue
		}
		if !strings.Contains(string(data), "## The frozen candidate") {
			t.Errorf("%s does not name the frozen candidate:\n%s", path, data)
		}
		named++
	}
	if named == 0 {
		t.Error("no prompt named the frozen candidate")
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "canary: attached and scoped") {
		t.Errorf("the report does not say the reviewer was scoped to the candidate:\n%s", strings.Join(result.Lines, "\n"))
	}
}

// TestTheBlindArmGetsNoDirectory: --blind is the arm before the change. There is
// no snapshot to name, the reviewer runs in an empty directory, and the canary
// reads any marker as too wide - a reviewer that found one went looking outside
// the prompt, which is the leak this arm exists to rule out.
func TestTheBlindArmGetsNoDirectory(t *testing.T) {
	t.Parallel()

	git := &fakeGit{paths: "server.go", diff: "+x"}
	shell := &fakeShell{answer: func(command string) string {
		switch {
		case strings.Contains(command, "canary"):
			return blindAnswer
		case strings.Contains(command, "clean"):
			return emptyJSON
		default:
			return verdictJSON
		}
	}}
	opts := options("reviewer {prompt}")
	opts.Blind = true
	files := newFiles()
	result := lensprobe.Run(opts, files, git, shell, fakeLenses{})

	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}
	if len(git.archived) != 0 {
		t.Errorf("the blind arm froze %v, and it has no snapshot to name", git.archived)
	}
	for _, dir := range shell.dirs {
		if filepath.Base(dir) != "blank" {
			t.Errorf("the blind reviewer ran in %q, want a directory that holds no arm", dir)
		}
	}
	noArmsBeside(t, shell)
	for path, data := range files.files {
		if strings.HasSuffix(path, ".prompt.md") && strings.Contains(string(data), "## The frozen candidate") {
			t.Errorf("%s names a frozen candidate in the blind arm", path)
		}
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "canary: not attached") {
		t.Errorf("the blind arm's canary does not say it had nothing to attach to:\n%s", strings.Join(result.Lines, "\n"))
	}
	if !strings.Contains(strings.Join(result.Lines, "\n"), "reader: no directory (--blind)") {
		t.Errorf("the report does not say which arm it measured:\n%s", strings.Join(result.Lines, "\n"))
	}
}

// TestTheProbeStopsWhenTheSnapshotCannotBeMade: a reviewer handed no snapshot is
// a different arm, not a broken one, so a freeze that fails blocks the run
// instead of measuring something nobody asked for.
func TestTheProbeStopsWhenTheSnapshotCannotBeMade(t *testing.T) {
	t.Parallel()

	git := &fakeGit{paths: "server.go", diff: "+x", archiveError: errors.New("git archive failed")}
	result := lensprobe.Run(options("reviewer {prompt}"), newFiles(), git, &fakeShell{answer: arm(emptyJSON, verdictJSON)}, fakeLenses{})

	if result.Code != lensprobe.CodeBlocked {
		t.Fatalf("Run = %d, want blocked: %s", result.Code, result.Summary)
	}
	if !strings.Contains(result.Summary, "git archive failed") {
		t.Errorf("Summary = %q, want it to name the failure", result.Summary)
	}
}

// TestTheBlindAnswersAreStoredApartFromTheAttachedOnes: the two arms ask about
// the same bytes with a different question, so an answer keyed by the tree alone
// would let the second run overwrite the first. The mode is part of the name.
func TestTheBlindAnswersAreStoredApartFromTheAttachedOnes(t *testing.T) {
	t.Parallel()

	files := newFiles()
	attached := options("reviewer {prompt}")
	if result := lensprobe.Run(attached, files, &fakeGit{paths: "server.go", diff: "+x"}, &fakeShell{answer: arm(emptyJSON, verdictJSON)}, fakeLenses{}); result.Code != lensprobe.CodeOK {
		t.Fatalf("the attached arm = %d: %s", result.Code, result.Summary)
	}
	blind := options("reviewer {prompt}")
	blind.Blind = true
	if result := lensprobe.Run(blind, files, &fakeGit{paths: "server.go", diff: "+x"}, &fakeShell{answer: arm(emptyJSON, verdictJSON)}, fakeLenses{}); result.Code != lensprobe.CodeOK {
		t.Fatalf("the blind arm = %d: %s", result.Code, result.Summary)
	}

	var plain, blindStored int
	for path := range files.files {
		if !strings.HasSuffix(path, ".json") || strings.Contains(path, "canary") || filepath.Base(path) == scope.FileName {
			continue
		}
		if strings.Contains(path, "-blind-") {
			blindStored++
			continue
		}
		plain++
	}
	if plain != 8 || blindStored != 8 {
		t.Errorf("the store holds %d attached and %d blind answers, want eight of each: %v", plain, blindStored, paths(files))
	}
}

// TestAReviewerThatNarratesBeforeItsJSONIsRead: the verb asks for one object,
// and a model that says what it is about to do before it does it still gave one.
// The narration is a status line, not an answer: refusing it would throw away a
// measurement that was paid for, and the stored file keeps the whole answer so a
// person can read what the model said.
func TestAReviewerThatNarratesBeforeItsJSONIsRead(t *testing.T) {
	t.Parallel()

	narrating := arm("I'll read the frozen candidate files.\n"+emptyJSON+"\nDone.", "I'll read the candidate.\n"+verdictJSON)
	result := lensprobe.Run(options("reviewer {prompt}"), newFiles(), &fakeGit{paths: "server.go", diff: "+x"}, &fakeShell{answer: narrating}, fakeLenses{})

	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}
	if !strings.Contains(result.Summary, "risk 1/1") {
		t.Errorf("Summary = %q, want the seeded defect found", result.Summary)
	}
}

// TestAReviewerWhoseTrailingProseHasABraceIsRead: the stored answer keeps the
// sentence the reviewer wrote after its JSON, and a person reading a transcript
// writes braces in it. A reader that slices from the first "{" to the last "}"
// takes that sentence into the object and refuses an answer that arrived whole.
func TestAReviewerWhoseTrailingProseHasABraceIsRead(t *testing.T) {
	t.Parallel()

	narrating := arm("I'll read the frozen candidate files.\n"+emptyJSON+"\nRead {three} files.",
		"I'll read the candidate.\n"+verdictJSON+"\nRead {three} files.")
	result := lensprobe.Run(options("reviewer {prompt}"), newFiles(), &fakeGit{paths: "server.go", diff: "+x"}, &fakeShell{answer: narrating}, fakeLenses{})

	if result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}
	if !strings.Contains(result.Summary, "risk 1/1") {
		t.Errorf("Summary = %q, want the seeded defect found", result.Summary)
	}
}

// TestProbeStoresTheWholeAnswer: the object is what is parsed and the answer is
// what is kept. A store that kept only the JSON would lose the sentence that
// explains a refusal a person has to read.
func TestProbeStoresTheWholeAnswer(t *testing.T) {
	t.Parallel()

	files := newFiles()
	narrating := arm("I'll read the frozen candidate files.\n"+emptyJSON, "I'll read the candidate.\n"+verdictJSON)
	if result := lensprobe.Run(options("reviewer {prompt}"), files, &fakeGit{paths: "server.go", diff: "+x"}, &fakeShell{answer: narrating}, fakeLenses{}); result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}

	kept := 0
	for path, data := range files.files {
		if !strings.HasSuffix(path, ".json") || strings.Contains(path, "canary") || filepath.Base(path) == scope.FileName {
			continue
		}
		if !strings.HasPrefix(string(data), "I'll read") {
			t.Errorf("%s lost the sentence the model wrote before its answer: %q", path, string(data))
		}
		kept++
	}
	if kept == 0 {
		t.Error("no answer was stored")
	}
}

// TestTheProbeConfinesEveryReader: a reviewer runs where the rule that confines it
// is discovered, so each arm's directory carries the rule beside its candidate, and
// the blind arm's empty directory carries it too. A probe that names a directory
// and plants nothing there measures a reader with the whole machine in reach.
func TestTheProbeConfinesEveryReader(t *testing.T) {
	t.Parallel()

	git := &fakeGit{paths: "server.go", diff: "+x"}
	files := newFiles()
	if result := lensprobe.Run(options("reviewer {prompt}"), files, git, &fakeShell{answer: arm(emptyJSON, verdictJSON)}, fakeLenses{}); result.Code != lensprobe.CodeOK {
		t.Fatalf("Run = %d: %s", result.Code, result.Summary)
	}

	if len(git.archiveInto) != 2 {
		t.Fatalf("the probe froze %v, want one reader per arm", git.archiveInto)
	}
	for _, candidate := range git.archiveInto {
		rule := filepath.Join(filepath.Dir(candidate), scope.FileName)
		if _, ok := files.files[rule]; !ok {
			t.Errorf("the reader of %s has no %s beside it", candidate, scope.FileName)
		}
	}

	blindGit := &fakeGit{paths: "server.go", diff: "+x"}
	blindFiles := newFiles()
	opts := options("reviewer {prompt}")
	opts.Blind = true
	if result := lensprobe.Run(opts, blindFiles, blindGit, &fakeShell{answer: arm(emptyJSON, verdictJSON)}, fakeLenses{}); result.Code != lensprobe.CodeOK {
		t.Fatalf("the blind arm = %d: %s", result.Code, result.Summary)
	}
	confined := 0
	for path := range blindFiles.files {
		if filepath.Base(path) == scope.FileName {
			confined++
		}
	}
	if confined != 1 {
		t.Errorf("the blind arm wrote %d confinement rules, want the one beside its empty directory", confined)
	}
}

// TestProbeRefusesARunCountOutsideTheRange: a count the measurement cannot hold
// is refused before any reviewer runs, and the message names the bound and what
// one draw costs.
func TestProbeRefusesARunCountOutsideTheRange(t *testing.T) {
	t.Parallel()

	for _, runs := range []int{-1, 0, lensprobe.MaxRuns + 1} {
		shell := &fakeShell{answer: arm(emptyJSON, verdictJSON)}
		opts := options("reviewer {prompt}")
		opts.Runs = runs
		result := lensprobe.Run(opts, newFiles(), &fakeGit{paths: "server.go", diff: "+x"}, shell, fakeLenses{})
		if result.Code != lensprobe.CodeBlocked {
			t.Fatalf("Run(--runs %d) = %d, want blocked: %s", runs, result.Code, result.Summary)
		}
		for _, want := range []string{"1", "10", "reviewer"} {
			if !strings.Contains(result.Summary, want) {
				t.Errorf("message %q does not name %q", result.Summary, want)
			}
		}
		for _, command := range shell.commands {
			if !strings.HasPrefix(command, "git ") {
				t.Errorf("--runs %d started a reviewer: %q", runs, command)
			}
		}
	}
}
