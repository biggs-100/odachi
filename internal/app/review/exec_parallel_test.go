package review_test

import (
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// fourLenses is the selection a change to auth/login.go asks for: the four
// specialists, in the order the evidence names them.
var fourLenses = []string{"risk", "readability", "reliability", "resilience"}

// newFourLensProject is a candidate that needs the four lenses, one unit each.
func newFourLensProject(t *testing.T) *project {
	t.Helper()
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"auth/login.go"}
	p.git.diff = "diff --git a/auth/login.go b/auth/login.go\n--- a/auth/login.go\n+++ b/auth/login.go\n@@ -1 +1 @@\n-viejo\n+nuevo\n"
	p.git.blobs = map[string]string{"auth/login.go": gitBlob}
	return p
}

// fourModels is one model per lens, so every unit is a command a test can name.
func fourModels() map[string]string {
	models := map[string]string{}
	for _, lens := range fourLenses {
		models[lens] = "m/" + lens
	}
	return models
}

// cleanAnswer is the answer of a lens that audited the changed path and found
// nothing to report.
func cleanAnswer(lens string) string {
	return `{"findings":[],"passes":[{"path":"auth/login.go","lens":"` + lens +
		`"}],"inspection":{"status":"completed","paths":["auth/login.go"]}}`
}

// runWithPorts performs one run with a Shell the test owns: the project's own
// fake cannot say "four calls are in flight at once".
func (p *project) runWithPorts(opts review.Options, shell review.Shell) review.Result {
	opts.Dir = dir
	opts.Store = store
	if opts.Now.IsZero() {
		opts.Now = now
	}
	if p.lenses == nil {
		p.lenses = &fakeLenses{}
	}
	if p.host == nil {
		p.host = &fakeHost{}
	}
	return review.Run(opts, p.files, p.git, shell, p.lenses, p.host, nil)
}

// gate holds every call of a round until as many are in flight as the round has
// units, so a run that starts its reviewers one at a time waits out the bound and
// fails instead of passing by accident.
type gate struct {
	want  int
	sleep time.Duration
	wait  time.Duration

	mu     sync.Mutex
	live   int
	peak   int
	unmet  int
	open   chan struct{}
	opened sync.Once
}

func newGate(want int, sleep, wait time.Duration) *gate {
	return &gate{want: want, sleep: sleep, wait: wait, open: make(chan struct{})}
}

// hold is one call: it marks itself in flight, opens the gate when the round is
// whole, waits a bounded time for the others, and then does its work.
func (g *gate) hold() {
	g.mu.Lock()
	g.live++
	if g.live > g.peak {
		g.peak = g.live
	}
	live := g.live
	g.mu.Unlock()

	if live == g.want {
		g.opened.Do(func() { close(g.open) })
	}

	select {
	case <-g.open:
	case <-time.After(g.wait):
		g.mu.Lock()
		g.unmet++
		g.mu.Unlock()
	}

	time.Sleep(g.sleep)

	g.mu.Lock()
	g.live--
	g.mu.Unlock()
}

// count is how the gate ended: the peak in flight and how many calls waited out
// the bound.
func (g *gate) count() (peak, unmet int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.peak, g.unmet
}

// roundShell is the Shell for one round: it answers the lens the prompt asks
// about, after the gate has seen every call of the round, and it can write that
// answer into the {verdict} file the command names the way a real agent does.
type roundShell struct {
	answer func(lens string) (output string, exitCode int, timedOut bool, err error)
	gate   *gate
	write  bool
	files  *fakeFiles

	mu    sync.Mutex
	asked []string
	verbs []string
}

func (s *roundShell) Run(dir, command string, timeoutSeconds int) (string, string, int, bool, error) {
	return s.answerFor("", command)
}

func (s *roundShell) RunInput(dir, command, input string, timeoutSeconds int) (string, string, int, bool, error) {
	lens := lensAsked(input)
	if s.gate != nil {
		s.gate.hold()
	}
	return s.answerFor(lens, command)
}

func (s *roundShell) answerFor(lens, command string) (string, string, int, bool, error) {
	output, exitCode, timedOut, err := s.answer(lens)

	s.mu.Lock()
	s.asked = append(s.asked, lens)
	if path := answerFileIn(command); s.write && path != "" {
		// The answer file the app prepared is scaffolding the run reads back.
		// The lock is this double's: two units write at the same time, and a map
		// is not a place two goroutines write without one.
		s.files.files[path] = []byte(output)
		s.files.times[path] = s.files.clock
		s.verbs = append(s.verbs, path)
	}
	s.mu.Unlock()

	return output, "", exitCode, timedOut, err
}

// Quote spells a path the way this fake wants it; nil keeps the path.
func (s *roundShell) Quote(path string) string { return path }

// seen is the lenses this shell was asked about, in the order the calls landed.
func (s *roundShell) seen() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.asked...)
}

// filesWritten is the {verdict} path of every call that wrote one.
func (s *roundShell) filesWritten() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.verbs...)
}

// answerFileIn is the answer path a command names, or "" when it names none.
func answerFileIn(command string) string {
	for _, word := range strings.Fields(command) {
		word = strings.Trim(word, `"'<>`)
		if strings.Contains(word, domainreview.AnswerDir) && strings.HasSuffix(word, ".json") {
			return word
		}
	}
	return ""
}

// TestAFourLensRoundIsAsSlowAsItsSlowestLens is R1: the four lenses run at the
// same time, so the wall clock is the slowest call and not the sum. The gate only
// opens once every call is in flight; a run that starts them one at a time waits
// out the bound, and the peak in flight says so instead of leaving a slow test to
// pass by accident.
func TestAFourLensRoundIsAsSlowAsItsSlowestLens(t *testing.T) {
	p := newFourLensProject(t)
	const sleep = 250 * time.Millisecond

	gate := newGate(len(fourLenses), sleep, 750*time.Millisecond)
	shell := &roundShell{
		gate: gate,
		answer: func(lens string) (string, int, bool, error) {
			return cleanAnswer(lens), 0, false, nil
		},
	}

	start := time.Now()
	result := p.runWithPorts(review.Options{
		Exec:       "revisor --model {model}",
		LensModels: fourModels(),
	}, shell)
	elapsed := time.Since(start)

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	if peak, unmet := gate.count(); peak != len(fourLenses) || unmet != 0 {
		t.Fatalf("peak in flight = %d and %d calls waited out the bound, want all %d answering at once",
			peak, unmet, len(fourLenses))
	}

	asked := shell.seen()
	for _, lens := range fourLenses {
		if !slices.Contains(asked, lens) {
			t.Errorf("lens %s was never asked: %v", lens, asked)
		}
	}
	if len(asked) != len(fourLenses) {
		t.Errorf("calls = %v, want one per lens", asked)
	}

	// One sleep is the round; the sum of them is what a serial run costs. The
	// bound sits between the two, so a sequential run cannot pass it.
	if elapsed >= 3*sleep {
		t.Errorf("the round took %s for four lenses that sleep %s each: the wall clock is the sum, not the slowest", elapsed, sleep)
	}
}

// TestALensThatFailsKeepsTheAnswersTheOthersGave is the other half of R1: a unit
// that did not answer must not cost the round the answers the others paid for.
// The failed lens is first in the selection, so a run that stops at the first
// failure lands nothing and this test says so.
func TestALensThatFailsKeepsTheAnswersTheOthersGave(t *testing.T) {
	p := newFourLensProject(t)
	shell := &roundShell{
		answer: func(lens string) (string, int, bool, error) {
			if lens == "risk" {
				return "boom: the model did not answer", 1, false, nil
			}
			return cleanAnswer(lens), 0, false, nil
		},
	}

	result := p.runWithPorts(review.Options{
		Exec:       "revisor --model {model}",
		LensModels: fourModels(),
	}, shell)

	if result.Code == review.CodeOK {
		t.Fatalf("code = 0, want blocked: one lens did not answer (%s)", result.Message)
	}
	if !strings.Contains(result.Message, "risk") {
		t.Errorf("message = %q, want the lens that failed named", result.Message)
	}
	if !strings.Contains(result.Message, "saved 3 of 4") {
		t.Errorf("message = %q, want the answers that landed counted", result.Message)
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the three answers that landed were not stored")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, lens := range []string{"readability", "reliability", "resilience"} {
		if !slices.Contains(parsed.Lenses, lens) {
			t.Errorf("lenses = %v, want %s: its answer was paid for", parsed.Lenses, lens)
		}
	}
	if slices.Contains(parsed.Lenses, "risk") {
		t.Errorf("lenses = %v, want no lens the failed reviewer never answered", parsed.Lenses)
	}
}

// TestTwoUnitsOfOneRoundWriteTwoAnswerFiles: a command that names {verdict} is
// given a file per unit. Two units paid at the same time cannot share one file:
// the second answer would overwrite the first, and one of the two answers the run
// bought would be read as the other's.
func TestTwoUnitsOfOneRoundWriteTwoAnswerFiles(t *testing.T) {
	p := newProject()
	p.git.blobs = map[string]string{"a.go": gitBlob}
	shell := &roundShell{
		write: true,
		files: p.files,
		answer: func(lens string) (string, int, bool, error) {
			return `{"findings":[],"passes":[{"path":"a.go","lens":"` + lens +
				`"}],"inspection":{"status":"completed","paths":["a.go"]}}`, 0, false, nil
		},
	}

	result := p.runWithPorts(review.Options{
		Exec:       "agent --write {verdict} --model {model}",
		Lens:       "risk,reliability",
		Because:    "the test buys two units of one round",
		LensModels: map[string]string{"risk": "m/risk", "reliability": "m/reliability"},
	}, shell)

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}

	written := shell.filesWritten()
	if len(written) != 2 {
		t.Fatalf("answer files = %v, want one per unit", written)
	}
	if written[0] == written[1] {
		t.Fatalf("both units wrote the same answer file %q", written[0])
	}
	for _, path := range written {
		if !strings.Contains(filepath.ToSlash(path), domainreview.AnswerDir+"/"+currentTree+"-") {
			t.Errorf("answer file %q, want one named by the tree and the lens", path)
		}
		if _, left := p.files.files[path]; left {
			t.Errorf("the answer file %q was left in the store after it was read", path)
		}
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the two answers were not stored as a verdict")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, lens := range []string{"risk", "reliability"} {
		if !slices.Contains(parsed.Lenses, lens) {
			t.Errorf("lenses = %v, want both answers read", parsed.Lenses)
		}
	}
}

// splitShell answers one part of one lens: it reads the lens and the changed
// paths from the prompt, so a candidate split into parts gets an answer that
// covers the part it was asked about. It records the widest fan-out through the
// gate, and can edit the worktree after answering, the way an agent that rewrites
// the files it was told to judge does.
type splitShell struct {
	gate *gate
	// moveAfter runs after a call answered, with the paths that call judged. It is
	// how a test makes one part's reviewer edit the worktree it was asked to review.
	moveAfter func(paths []string)

	mu   sync.Mutex
	seen int
}

func (s *splitShell) Run(dir, command string, timeoutSeconds int) (string, string, int, bool, error) {
	return "", "", 0, false, nil
}

func (s *splitShell) RunInput(dir, command, input string, timeoutSeconds int) (string, string, int, bool, error) {
	lens := lensAsked(input)
	_, paths := askedBy(input)
	if s.gate != nil {
		s.gate.hold()
	}

	s.mu.Lock()
	s.seen++
	s.mu.Unlock()

	if s.moveAfter != nil {
		s.moveAfter(paths)
	}
	return splitAnswer(lens, paths), "", 0, false, nil
}

func (s *splitShell) Quote(path string) string { return path }

// asked is how many paid calls the round made.
func (s *splitShell) asked() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seen
}

// splitAnswer is the clean answer for one part of one lens: a pass per path the
// prompt carries, so every part covers what it was asked.
func splitAnswer(lens string, paths []string) string {
	var passes, quoted strings.Builder
	for i, path := range paths {
		if i > 0 {
			passes.WriteString(",")
			quoted.WriteString(",")
		}
		passes.WriteString(`{"path":"` + path + `","lens":"` + lens + `"}`)
		quoted.WriteString(`"` + path + `"`)
	}
	return `{"findings":[],"passes":[` + passes.String() +
		`],"inspection":{"status":"completed","paths":[` + quoted.String() + `]}}`
}

// TestAMoveAfterOnePartStopsTheRoundFromStampingTheRest: the prompt named one
// candidate and every answer belongs to those bytes. Once a reviewer moves the
// worktree, the units still in the loop must not reach the store: their blob
// hashes would be measured from bytes the verdict does not describe. The part
// that answered before the move stays, and the moved tree's bytes stay out.
func TestAMoveAfterOnePartStopsTheRoundFromStampingTheRest(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"a.go", "b.go", "c.go"}
	p.git.diff = bigDiff("a.go", "b.go", "c.go")
	const movedBlob = "aaaa1111bbbb2222cccc3333dddd4444eeee5555"
	p.git.blobs = map[string]string{"a.go": gitBlob, "b.go": gitBlob, "c.go": gitBlob}

	shell := &splitShell{
		moveAfter: func(paths []string) {
			if !slices.Contains(paths, "b.go") {
				return
			}
			// The reviewer edited the file it was asked about: from here on the
			// worktree holds bytes the prompt never described.
			p.git.tree = otherTree
			p.git.blobs["b.go"] = movedBlob
		},
	}

	result := p.runWithPorts(review.Options{
		Exec:        "revisor --model {model}",
		MaxPromptKB: 25,
	}, shell)

	if result.Code != review.CodeBlocked {
		t.Fatalf("code = %d, want 1 for a moved worktree (%s)", result.Code, result.Message)
	}
	if !strings.Contains(result.Message, "changed the worktree") {
		t.Errorf("message = %q, want it to say the reviewer moved the tree", result.Message)
	}
	if !strings.Contains(result.Message, otherTree) {
		t.Errorf("message = %q, want the tree the worktree holds now", result.Message)
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the part that answered before the move was not filed under the named tree")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	for _, finding := range parsed.Findings {
		if finding.Path == "b.go" || finding.Blob == movedBlob {
			t.Errorf("finding %s:%d was stamped from the moved tree", finding.Path, finding.Line)
		}
	}
	for _, pass := range parsed.Passes {
		if pass.Path == "b.go" || pass.Blob == movedBlob {
			t.Errorf("pass %s was stamped from the moved tree (blob %q)", pass.Path, pass.Blob)
		}
	}
	if _, refiled := p.files.files[storePath(otherTree)]; refiled {
		t.Error("the answer was refiled under the tree the reviewer left")
	}
}

// TestARefutationAmongFourUnitsKeepsTheOtherAnswers: a refutation through --exec
// is a supported answer. Storing it must not throw away the lenses of the same
// round -they were already paid for- and their {verdict} scaffolding must go once
// the answers are read. The refutation is the result the round reports.
func TestARefutationAmongFourUnitsKeepsTheOtherAnswers(t *testing.T) {
	p := newFourLensProject(t)
	p.git.blobs = map[string]string{"auth/login.go": gitBlob}

	// A refutation judges the findings of a verdict, so the tree needs one before
	// the round starts. It answers no lens: the four are still owed.
	seed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Findings: []domainreview.Finding{{
			Path: "auth/login.go", Line: 1, Severity: domainreview.Blocker, Causal: true,
			Why: "la sesión se acepta sin verificar la firma",
		}},
	}, currentTree, "HEAD", now)
	if err != nil {
		t.Fatalf("seeding the verdict: %v", err)
	}
	p.files.files[storePath(currentTree)] = domainreview.Render(seed)

	refutation := `{"refutations":[{"id":"F1","verdict":"stands","why":"la línea 1 no alcanza para defenderlo"}]}`
	shell := &roundShell{
		write: true,
		files: p.files,
		answer: func(lens string) (string, int, bool, error) {
			if lens == "risk" {
				return refutation, 0, false, nil
			}
			return cleanAnswer(lens), 0, false, nil
		},
	}

	result := p.runWithPorts(review.Options{
		Exec:       "agent --write {verdict} --model {model}",
		LensModels: fourModels(),
	}, shell)

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if result.Refutation == nil {
		t.Fatal("the refutation was not the result of the round")
	}

	refutedRel, err := domainreview.RefutationPath(currentTree, 1)
	if err != nil {
		t.Fatalf("RefutationPath: %v", err)
	}
	if _, ok := p.files.files[storeFile(refutedRel)]; !ok {
		t.Fatalf("the refutation was not stored; writes = %v", p.files.written())
	}

	stored, ok := p.files.files[storePath(currentTree)]
	if !ok {
		t.Fatal("the lenses that answered beside the refutation were not stored")
	}
	parsed, err := domainreview.Parse(stored)
	if err != nil {
		t.Fatalf("the stored verdict does not parse: %v", err)
	}
	// The refutation is not a lens answer: it is a file beside the verdict. The
	// other three answers of the same round are the verdict's rows.
	for _, lens := range []string{"readability", "reliability", "resilience"} {
		if !slices.Contains(parsed.Lenses, lens) {
			t.Errorf("lenses = %v, want %s: the round paid for it", parsed.Lenses, lens)
		}
	}
	if slices.Contains(parsed.Lenses, "risk") {
		t.Errorf("lenses = %v, want no row for the lens that answered with a refutation", parsed.Lenses)
	}

	for _, path := range shell.filesWritten() {
		if _, left := p.files.files[path]; left {
			t.Errorf("the answer file %q was left in the store after it was read", path)
		}
	}
}

// TestARoundPaysAtMostOneAnswerPerLensAtOnce is the ceiling on the fan-out: a
// split candidate has no maximum part count, so a run that starts one agent per
// part puts dozens of paid processes in flight. The round keeps at most one per
// lens -four- in flight, and still keeps them at once: the peak is four, not one.
func TestARoundPaysAtMostOneAnswerPerLensAtOnce(t *testing.T) {
	p := newProject()
	p.host.model = "host/default"
	p.git.changed = []string{"auth/login.go", "auth/session.go"}
	p.git.diff = bigDiff("auth/login.go", "auth/session.go")
	p.git.blobs = map[string]string{"auth/login.go": gitBlob, "auth/session.go": gitBlob}

	gate := newGate(len(fourLenses), 100*time.Millisecond, 2*time.Second)
	shell := &splitShell{gate: gate}

	result := p.runWithPorts(review.Options{
		Exec:        "revisor --model {model}",
		MaxPromptKB: 25,
	}, shell)

	if result.Code != review.CodeOK {
		t.Fatalf("code = %d, want 0 (%s)", result.Code, result.Message)
	}
	if asked := shell.asked(); asked <= len(fourLenses) {
		t.Fatalf("units = %d, want more than the cap: the round must split a candidate", asked)
	}

	peak, unmet := gate.count()
	if peak <= 1 {
		t.Errorf("peak in flight = %d, want more than one: the round stopped paying at once", peak)
	}
	if peak > len(fourLenses) {
		t.Errorf("peak in flight = %d, want at most one per lens (%d): a part is not another agent",
			peak, len(fourLenses))
	}
	if unmet != 0 {
		t.Errorf("%d calls waited out the bound, want the four lenses paying at once", unmet)
	}
}
