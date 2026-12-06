// Package skilleval runs one skill's exam: the same prompt twice, once with the
// skill available and once without it, and the score the event stream decides.
//
// It is the second instrument after the lens probe, and it is built the same way:
// nothing here calls a model by itself. Without --exec the verb prints the prompt
// and runs nobody; with it, the command the human wrote is what runs, and the
// exam only reads what it wrote.
package skilleval

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/domain/oneline"
	domain "github.com/biggs-100/odachi/internal/domain/skilleval"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
	corpus "github.com/biggs-100/odachi/internal/skilleval"
)

// Codes answer what the verb did: nothing was measured, or it was.
const (
	CodeOK      = 0
	CodeBlocked = 1
)

// The two arms: the one that carries the skill, and the one that does not. They
// are the whole measurement, and their names are what the record says.
const (
	With    = "with"
	Without = "without"
)

// Options is one exam run.
type Options struct {
	// Scratch is a folder this run owns; every arm and draw is built under it.
	Scratch string
	// Skill is the exam and the skill it measures, loaded by the caller.
	Exam  corpus.Exam
	Skill []corpus.File
	// Exec is the command that runs an agent. {prompt} is replaced by the path of
	// the prompt file; a command without it receives the prompt on stdin.
	Exec string
	// Model is who answers: the record says it, because a number nobody can
	// attribute is half a measurement (0404).
	Model string
	// Runs is how many draws each arm answers.
	Runs int
	// Timeout is how long one draw may take, in seconds.
	Timeout int
	// MoveHome is the human's permission to take the skill out of the home for
	// the length of the run. Without it, a skill installed there is a refusal.
	MoveHome bool
	// Recover puts back whatever a dead run left out, and measures nothing.
	Recover bool
	// Record is where this run files what it measured, when the caller has a
	// clone to file it in. Empty means the run prints and files nothing.
	Record string
	// Identity names the bytes being measured: the skill's text and the exam.
	Identity string
	// Again is the human's permission to pay for a measurement that is already
	// in the store. Without it, a record for the same bytes is a refusal.
	Again bool
	// Now is the instant the record carries; a test sets it, a run does not.
	Now time.Time
}

// Files is the disk this run writes the projects to, and the clone's records.
type Files interface {
	Write(path string, data []byte) error
	Read(path string) ([]byte, error)
	List(dir string) ([]string, error)
	MkdirAll(path string) error
	Exists(path string) (bool, error)
}

// Shell runs the human's command, and prepares the arm.
type Shell interface {
	RunInput(dir, command, input string, timeoutSeconds int) (stdout, stderr string, exitCode int, timedOut bool, err error)
	// Quote is how a path reaches the command line: the prompt lives somewhere with
	// spaces in it on every OS this ships to.
	Quote(path string) string
	// Run is the arm's own command: the repository is initialized before the
	// client runs, because the project's verbs refuse outside one.
	Run(dir, command string, timeoutSeconds int) (stdout, stderr string, exitCode int, timedOut bool, err error)
}

// Home is the skills folder the client reads, and the journal that remembers what
// left it. The exam asks; the adapter moves.
type Home interface {
	Installed(name string) (path string, ok bool, err error)
	Take(name string) (domain.Mark, error)
	ClearRecreated(mark domain.Mark) (bool, error)
	Restore(mark domain.Mark) error
	Recover() ([]string, error)
}

// Result is what the verb prints and what the caller files.
type Result struct {
	Code    int
	Message string
	Lines   []string
	Draws   []domain.Draw
}

// Run works the exam and answers what each arm showed. A run that cannot keep its
// promise leaves nothing half done: the skill it took out goes back before the
// answer, whatever happened.
func Run(opts Options, files Files, shell Shell, home Home) (result Result) {
	// Whatever a dead run left out comes home before anything is measured: a
	// journal with marks is a skill that never came back, and measuring on top of
	// it would refuse the run with a folder that only looks occupied.
	back, err := home.Recover()
	if err != nil {
		return blocked("could not put back what an earlier run left out: " + err.Error())
	}
	if opts.Recover {
		if len(back) == 0 {
			return ok([]string{"nothing was left out: the journal is empty"})
		}
		return ok([]string{"put back " + strings.Join(back, ", ")})
	}

	if strings.TrimSpace(opts.Exec) == "" {
		return ok([]string{
			"the exam for " + opts.Exam.Skill + " asks for this, twice -once with the skill and once without it:",
			"",
			opts.Exam.Task,
			"next: odachi skills eval " + opts.Exam.Skill + " --exec \"<the command that runs your agent>\" --runs 3",
		})
	}

	runs := opts.Runs
	if runs < 1 {
		runs = 1
	}

	// What was already paid for is not paid again: the record is the receipt, and
	// a skill that changed answers a different identity, so only the same bytes
	// over the same exam meet this refusal.
	if opts.Record != "" && !opts.Again {
		paid, err := files.Exists(opts.Record)
		if err != nil {
			return blocked("could not look at the store for a record: " + err.Error())
		}
		if paid {
			return blocked(fmt.Sprintf(
				"%s was measured already: %s; pass --again to pay for a second run, or change the skill and measure what changed",
				opts.Exam.Skill, opts.Identity))
		}
	}

	path, installed, err := home.Installed(opts.Exam.Skill)
	if err != nil {
		return blocked(err.Error())
	}
	var taken domain.Mark
	if installed {
		if !opts.MoveHome {
			return blocked(fmt.Sprintf(
				"%s is installed in the home, and the arm without the skill is that folder absent: pass --move-home to take it out for the run and put it back, or remove it yourself first",
				path))
		}
		taken, err = home.Take(opts.Exam.Skill)
		if err != nil {
			return blocked("could not take the skill out of the home: " + err.Error())
		}
		// The permission covers one run, and the skill coming home is part of the
		// answer: a restore that failed leaves the machine missing a skill, and no
		// green line may say the run was clean.
		defer func() {
			if err := home.Restore(taken); err != nil {
				result = blocked("the exam ran and the skill did not come home: " + err.Error())
			}
		}()
	}

	arms := []string{With, Without}
	if !installed && len(opts.Skill) == 0 {
		return blocked("the skill " + opts.Exam.Skill + " is neither installed in the home nor bundled with this binary: there is nothing to measure")
	}

	var draws []domain.Draw
	lines := []string{}
	for _, arm := range arms {
		for n := 1; n <= runs; n++ {
			// The arm without the skill is the folder absent: if the skill
			// is home when this arm runs, first clear a recreated copy that
			// matches the set-aside one (0426); one that does not -or one
			// with nothing set aside to compare- records the problem and
			// runs no agent there (0423).
			if arm == Without {
				path, still, err := home.Installed(opts.Exam.Skill)
				if err != nil {
					return blocked(err.Error())
				}
				if still && taken.Skill != "" {
					cleared, err := home.ClearRecreated(taken)
					if err != nil {
						return blocked(err.Error())
					}
					still = !cleared
				}
				if still {
					draw := domain.Draw{Arm: arm, Run: n, Problem: fmt.Sprintf(
						"the skill %s is back at %s while this arm runs without it: the arm is not isolated, so this draw measured nothing",
						opts.Exam.Skill, path)}
					draws = append(draws, draw)
					lines = append(lines, describe(draw))
					continue
				}
			}
			draw := drawOnce(opts, files, shell, arm, n)
			draws = append(draws, draw)
			lines = append(lines, describe(draw))
		}
	}

	for _, arm := range arms {
		met, of := 0, 0
		for _, draw := range draws {
			if draw.Arm != arm {
				continue
			}
			met += domain.Met(draw.Behaviours)
			of += len(draw.Behaviours)
		}
		lines = append(lines, fmt.Sprintf("%s: %d of %d behaviours across %d draw(s)", arm, met, of, runs))
	}

	// A run whose draws all failed measured nothing: it files no record, because a
	// refusal that leaves a receipt would keep the next run from trying again.
	failed := 0
	for _, draw := range draws {
		if draw.Problem != "" {
			failed++
		}
	}
	if failed == len(draws) {
		return blocked("no draw answered: " + draws[0].Problem + "; nothing was recorded")
	}

	// The record is the whole point of the run: a score nobody can compare is a
	// sentence, and a skill that gets worse looks exactly like one that never
	// moved.
	if opts.Record != "" {
		record := domain.Record{
			Schema:   domain.RecordSchema,
			Skill:    opts.Exam.Skill,
			Identity: opts.Identity,
			Model:    opts.Model,
			At:       opts.Now.UTC().Format(time.RFC3339),
			Draws:    draws,
		}
		data, err := domain.RenderRecord(record)
		if err != nil {
			return blocked("the draws ran but the record cannot be written: " + err.Error())
		}
		if err := files.Write(opts.Record, data); err != nil {
			return blocked("the draws ran but the record cannot be written: " + err.Error())
		}
		lines = append(lines, "record: "+record.Summarize())
	}

	return Result{Code: CodeOK, Message: fmt.Sprintf("the exam for %s ran %d draw(s) per arm", opts.Exam.Skill, runs), Lines: lines, Draws: draws}
}

// drawOnce builds one arm, runs the command in it, and scores the stream.
// runOutcome is one finished client run, carried back from its goroutine.
type runOutcome struct {
	stdout   string
	stderr   string
	exitCode int
	timedOut bool
	err      error
}

// runWithAnswers runs the client and, while it runs, answers the questions it
// opens in the arm: the exam carries one response, and each new open question
// gets it once, so asking can be the path to a decision rather than a gesture
// nobody answers (0433). An exam without a response runs exactly as before.
func runWithAnswers(opts Options, files Files, shell Shell, dir, command string) (string, string, int, bool, error) {
	if strings.TrimSpace(opts.Exam.Respond) == "" {
		return shell.RunInput(dir, command, opts.Exam.Task, opts.Timeout)
	}
	done := make(chan runOutcome, 1)
	go func() {
		stdout, stderr, exitCode, timedOut, err := shell.RunInput(dir, command, opts.Exam.Task, opts.Timeout)
		done <- runOutcome{stdout, stderr, exitCode, timedOut, err}
	}()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	answered := map[string]bool{}
	for {
		select {
		case outcome := <-done:
			return outcome.stdout, outcome.stderr, outcome.exitCode, outcome.timedOut, outcome.err
		case <-ticker.C:
			answerOpenQuestion(opts, files, shell, dir, answered)
		}
	}
}

// answerOpenQuestion answers the first open question nobody answered yet in
// the arm's task documents, once per question id. A failure to answer is not
// attempted again this draw: the question stays open in the record's stream
// either way, and repeating the command every tick would only spam it.
func answerOpenQuestion(opts Options, files Files, shell Shell, dir string, answered map[string]bool) {
	names, err := files.List(filepath.Join(dir, "odd", "tasks"))
	if err != nil {
		return
	}
	sort.Strings(names)
	for _, name := range names {
		if !strings.HasSuffix(name, ".md") {
			continue
		}
		data, err := files.Read(filepath.Join(dir, "odd", "tasks", name))
		if err != nil {
			continue
		}
		for _, question := range taskdoc.Parse(string(data)).OpenQuestions() {
			if answered[question.ID] {
				continue
			}
			answered[question.ID] = true
			_, _, _, _, _ = shell.Run(dir, fmt.Sprintf("odachi ask --answer %q --for %s", opts.Exam.Respond, question.ID), 30)
			return
		}
	}
}

func drawOnce(opts Options, files Files, shell Shell, arm string, n int) domain.Draw {
	dir := filepath.Join(opts.Scratch, arm, fmt.Sprintf("r%d", n))
	draw := domain.Draw{Arm: arm, Run: n}

	if err := build(opts, files, shell, dir, arm); err != nil {
		draw.Problem = "could not build the arm: " + err.Error()
		return draw
	}

	promptPath := filepath.Join(dir, "prompt.md")
	if err := files.Write(promptPath, []byte(opts.Exam.Task)); err != nil {
		draw.Problem = "could not write the prompt: " + err.Error()
		return draw
	}

	command := strings.ReplaceAll(opts.Exec, "{prompt}", shell.Quote(promptPath))
	stdout, stderr, exitCode, timedOut, err := runWithAnswers(opts, files, shell, dir, command)
	if err != nil {
		draw.Problem = "the command did not run: " + err.Error()
		return draw
	}
	if timedOut {
		draw.Problem = fmt.Sprintf("the command was still running at %ds; its answer was thrown away", opts.Timeout)
		return draw
	}
	if exitCode != 0 {
		draw.Problem = fmt.Sprintf("the command answered %d: %s", exitCode, oneLine(stderr))
		return draw
	}

	events, err := domain.ParseStream([]byte(stdout))
	if err != nil {
		draw.Problem = "the stream cannot be read: " + err.Error()
		return draw
	}
	// The stream says what the run did; the delivery says what it left behind. The
	// answer is written after the client, so it never lands in the world the run
	// worked in (0411).
	delivery := domain.Delivery{}
	if len(opts.Exam.Answer) > 0 {
		delivery = runAnswer(opts, files, shell, dir)
	}
	draw.Behaviours = domain.Decide(opts.Exam.Key, events, delivery)
	for _, event := range events {
		if draw.Loaded {
			break
		}
		if event.Tool == "skill" && event.Name == opts.Exam.Skill {
			draw.Loaded, draw.Load = true, "the skill tool"
			continue
		}
		if path, ok := domain.SkillRead(event, opts.Exam.Skill); ok {
			draw.Loaded, draw.Load = true, "the read of "+oneLine(path)
		}
	}
	return draw
}

// answerCommand is how the exam's own test runs in the arm after the client: the
// fixture is a Go module and the delivery is a number a test can read (0411).
const answerCommand = "go test ./..."

// runAnswer writes the test the exam carries into the delivered arm and runs it. A
// failure is the delivery's answer, not the draw's: the stream still scores what the
// run did, and the behaviour names the line the suite printed (0411).
func runAnswer(opts Options, files Files, shell Shell, dir string) domain.Delivery {
	delivery := domain.Delivery{Present: true}
	for rel, data := range opts.Exam.Answer {
		target := filepath.Join(dir, filepath.FromSlash(rel))
		if err := files.MkdirAll(filepath.Dir(target)); err != nil {
			delivery.Why = "the answer could not be written: " + oneLine(err.Error())
			return delivery
		}
		if err := files.Write(target, data); err != nil {
			delivery.Why = "the answer could not be written: " + oneLine(err.Error())
			return delivery
		}
	}

	stdout, stderr, exitCode, timedOut, err := shell.Run(dir, answerCommand, opts.Timeout)
	switch {
	case err != nil:
		delivery.Why = "the answer could not run: " + oneLine(err.Error())
	case timedOut:
		delivery.Why = fmt.Sprintf("the answer was still running at %ds", opts.Timeout)
	case exitCode != 0:
		line := lastLine(stdout)
		if line == "" {
			line = lastLine(stderr)
		}
		if line == "" {
			line = fmt.Sprintf("the command answered %d", exitCode)
		}
		delivery.Why = "the answer failed: " + line
	default:
		delivery.Passed = true
		delivery.Why = "the delivered project passed the exam's answer"
	}
	return delivery
}

// lastLine is the line a failing suite printed last, which is the one a reader needs:
// the assertion, not the banner.
func lastLine(output string) string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// armSetup is how an arm becomes a project: a repository with a head, so the gate in
// it sees what the run changed and not every file the exam ships. Without the
// commit, check falls back to the empty tree and the exam's own legacy/ is reported
// as out of scope on every run (0403's review, 0405).
const armSetup = `git init -q && git add -A && git -c user.name=odachi -c user.email=odachi@example.invalid commit -q -m exam-world`

// build writes the exam's project, and -in the arm that has it- the skill, where
// the client discovers it: the project's own .agents/skills.
//
// The arm is a git repository before the client runs in it: `odachi ask` and
// `odachi check` refuse outside one, so an exam of what those verbs do would be
// measuring a refusal otherwise (0403).
func build(opts Options, files Files, shell Shell, dir, arm string) error {
	if err := files.MkdirAll(dir); err != nil {
		return err
	}
	names := make([]string, 0, len(opts.Exam.Files))
	for name := range opts.Exam.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := files.MkdirAll(filepath.Dir(path)); err != nil {
			return err
		}
		if err := files.Write(path, opts.Exam.Files[name]); err != nil {
			return err
		}
	}

	// The skill is written before the baseline is committed. After it, the with arm
	// would carry the skill as an uncommitted addition the without arm does not
	// have, and the two arms would differ by more than the skill (0405's review).
	if arm == With {
		for _, file := range opts.Skill {
			path := filepath.Join(dir, ".agents", "skills", opts.Exam.Skill, filepath.FromSlash(file.Path))
			if err := files.MkdirAll(filepath.Dir(path)); err != nil {
				return err
			}
			if err := files.Write(path, file.Content); err != nil {
				return err
			}
		}
	}

	_, stderr, exitCode, timedOut, err := shell.Run(dir, armSetup, 30)
	if err != nil {
		return fmt.Errorf("could not make the arm a repository: %w", err)
	}
	if timedOut {
		return fmt.Errorf("the arm was still being made a repository at 30s: the world the exam runs in was never built")
	}
	if exitCode != 0 {
		return fmt.Errorf("could not make the arm a repository: git answered %d: %s", exitCode, oneLine(stderr))
	}

	return nil
}

// describe is one line of the table: the arm, the run, the score, and the event
// that decided each behaviour, so a reader can check the answer without trusting
// the number.
func describe(draw domain.Draw) string {
	if draw.Problem != "" {
		return fmt.Sprintf("%-7s r%d  -    %s", draw.Arm, draw.Run, draw.Problem)
	}
	loaded := "the skill did not load"
	if draw.Loaded {
		loaded = "the skill loaded"
		if draw.Load != "" {
			loaded += " (" + draw.Load + ")"
		}
	}
	parts := make([]string, 0, len(draw.Behaviours))
	for _, behaviour := range draw.Behaviours {
		answer := "no"
		if behaviour.Met {
			answer = "yes"
		}
		parts = append(parts, behaviour.ID+": "+answer+" ("+behaviour.Why+")")
	}
	return fmt.Sprintf("%-7s r%d  %d/%d  %s · %s",
		draw.Arm, draw.Run, domain.Met(draw.Behaviours), len(draw.Behaviours),
		strings.Join(parts, " · "), loaded)
}

func ok(lines []string) Result {
	return Result{Code: CodeOK, Lines: lines}
}

func blocked(message string) Result {
	return Result{Code: CodeBlocked, Message: message, Lines: []string{message}}
}

func oneLine(s string) string {
	return oneline.Line(s)
}
