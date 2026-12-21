// Package verify runs the independent verifier of one tree and stores the record
// it answers.
//
// The verb is the producer of the record the gate asks for. It composes the
// question -the requirement in the human's words, what the feature promised, and
// the risk the commits declared- hands it to one command, and seals what came back
// under the tree the tool read. It never decides whether the tree is good: the
// verifier answers, and the tool only refuses an answer nobody signed.
//
// Like `review`, the runner underneath is one command with the prompt on stdin and
// `{prompt}` as a path, so a caller with an agent CLI and a caller with a script
// use the same door. Without a command the verb prints the prompt and runs nobody:
// the question a human pays a model to answer is worth reading first.
package verify

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/domain/oneline"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/scope"
	"github.com/biggs-100/odachi/internal/domain/sensitive"
	"github.com/biggs-100/odachi/internal/domain/verify"
)

// The codes a caller returns. They match the rest of the verbs.
const (
	CodeOK      = 0
	CodeBlocked = 1
)

// DefaultTimeout is what one verifier may take. It matches `review --exec`: a
// verifier that runs a suite is slow on purpose, and a timeout shorter than the
// work would report a slow machine as a failure of the tree.
const DefaultTimeout = 1800

// ModelToken is what a verifier command writes where the model goes. It is a
// placeholder, not a flag: odachi has no business knowing how each CLI spells its
// model, and the human keeps writing the command they know. The caller resolves
// which identity replaces it, so the verb never asks where the answer came from.
const ModelToken = "{model}"

// Files is the disk this verb needs: the store is written, never listed.
type Files interface {
	Exists(path string) (bool, error)
	Read(path string) ([]byte, error)
	Write(path string, data []byte) error
}

// Git answers the facts the verb takes from the repository: the tree this
// worktree is, and the frozen copy of it the verifier reads. TreeHash is the
// same read `check` and `review` make, so the record names the bytes the gate
// will name. ArchiveRun exports one tree into a directory the verifier may
// read, and answers the root of the run with the candidate inside it: the root
// is where the rule that confines the verifier is written, and Discard removes
// it. SnapshotDigest answers the deterministic content identity of a frozen
// candidate directory: the same measurement `review` takes before paying its
// reviewers and again after, so a legacy verification proves the bytes it
// judged did not move while it judged them.
type Git interface {
	TreeHash(root string) (string, error)
	ArchiveRun(root, tree string) (run, candidate string, err error)
	ArchiveScratch(root, tree string) (run, candidate string, err error)
	Discard(dir string) error
	// SweepStaleCandidates removes the frozen-candidate directories earlier
	// runs left in the temp folder and answers the paths it removed, so the
	// run names what it cleaned. A candidate too young to judge stays: the
	// run that made it may still be reading it.
	SweepStaleCandidates() []string
	SnapshotDigest(dir string) (string, error)
}

// Stop names the clock that ended a run. The verb needs its own word for it:
// this package decides what a human reads and does not import the shell. Silence
// and the total deadline are different facts, and telling them apart is what
// keeps the next step honest.
type Stop int

const (
	// StopNone is a run that ended on its own: its exit code is the result.
	StopNone Stop = iota
	// StopDeadline is the total deadline expiring.
	StopDeadline
	// StopSilence is the silence clock firing before the total deadline.
	StopSilence
)

// Shell runs the verifier: one command, the prompt on stdin, and `{prompt}`
// replaced by a path to the same bytes. It names the clock that stopped the run,
// because the two budgets ask the human for different things.
type Shell interface {
	RunInputStopped(dir, command, input string, timeoutSeconds int, firstOutput, idle time.Duration) (stdout, stderr string, exitCode int, stop Stop, err error)
}

// ProbeShell is the probe-runner form: clean environment, CPU/output watchdog,
// bounded retry and a receipt. Tests that fake only Shell fall back to it.
type ProbeShell interface {
	RunVerifyProbe(dir, command, input string, timeoutSeconds int, firstOutput, idle time.Duration, receiptPath string) (stdout, stderr string, exitCode int, stop Stop, err error)
}

// Options is what the caller knows: who to run, what the feature promised, and the
// risks the commits declared.
type Options struct {
	// Dir is the worktree whose tree is frozen for the verifier to read.
	Dir string
	// Store is the clone's state, where the record lives.
	Store string
	// Exec is the command that answers. Empty prints the prompt and runs nobody.
	// {model} in it is replaced by Model.
	Exec string
	// Model is the identity that replaces {model}. The caller resolves the
	// sources -the flag, the project's file and the session- in that order; this
	// verb only refuses a command it cannot fill.
	Model string
	// Document is the task document the words below came from, relative to the
	// project root. The prompt names it, so a close that reads an older feature's
	// document says so instead of leaving the reader to guess whose words these are.
	Document string
	// Requirement is R1 in the human's words, quoted and not rewritten.
	Requirement string
	// DoneWhen is what the feature promised, in the order the task document keeps.
	DoneWhen []string
	// StepID, when non-empty, scopes the question to one step of the document:
	// the prompt names that step and its tied requirement and judges its
	// acceptance only - Requirement and DoneWhen are not read, so work a later
	// step or the unfinished feature still owes cannot be cited as this step's
	// defect. Empty is the whole-feature question, exactly as it always was.
	StepID string
	// StepText is the scoped step's own words, in the document's spelling.
	StepText string
	// StepRequirementID is the requirement the scoped step cites, when it cites
	// one, and StepRequirement is that requirement in the human's words.
	StepRequirementID string
	StepRequirement   string
	// Risks are the names the commits declared. Empty means the commits said
	// `none`, and the prompt says so.
	Risks []string
	// Base is the documented feature base, and Changed/Diff are the candidate's
	// change against it. They let the verifier compare contract sentences with
	// the baseline and reproduce a reported failure without reading live state.
	Base    string
	Changed []string
	Diff    string
	// TimeoutSeconds bounds the command.
	TimeoutSeconds int
	// FirstOutput is how long the command may stay silent before its first byte.
	FirstOutput time.Duration
	// Idle is how long it may go quiet between bytes.
	Idle time.Duration
	// Now is the clock the record is sealed with.
	Now time.Time
}

// Result is what the human reads, and the code the shell returns.
type Result struct {
	Code    int
	Message string
	Lines   []string
}

// Run composes the question, runs it when there is a command, and stores the
// answer sealed under the tree.
func Run(opts Options, files Files, git Git, shell Shell) (result Result) {
	if strings.TrimSpace(opts.Dir) == "" {
		opts.Dir = "."
	}
	if opts.TimeoutSeconds <= 0 {
		opts.TimeoutSeconds = DefaultTimeout
	}
	if opts.Now.IsZero() {
		opts.Now = time.Now()
	}
	// The record lives in the clone's store, and a folder with no repository has
	// nowhere to put it: writing beside the worktree would put evidence inside the
	// tree it certifies.
	if strings.TrimSpace(opts.Store) == "" {
		return blocked("this folder is not a git repository, and a verification lives in the clone's store; run odachi verify inside the clone")
	}

	tree, err := git.TreeHash(opts.Dir)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; check the git tree and run odachi verify again")
	}
	rel, err := verify.Path(tree)
	if err != nil {
		return blocked(oneLine(err.Error()) + "; check the git tree and run odachi verify again")
	}

	// --model only exists for {model} in --exec. In any other form it would be
	// accepted and silently ignored, which is the same lie as a missing answer.
	if strings.TrimSpace(opts.Model) != "" && strings.TrimSpace(opts.Exec) == "" {
		return blocked("--model only means something with --exec: it replaces " + ModelToken + " in the verifier command")
	}
	if strings.TrimSpace(opts.Exec) == "" {
		prompt := Prompt(opts, tree)
		lines := append([]string{"the prompt the verifier will read:"}, strings.Split(prompt, "\n")...)
		lines = append(lines, `next: odachi verify --exec "<command>"`)
		return Result{Code: CodeOK, Message: "printed the prompt and ran nobody: add --exec to verify", Lines: lines}
	}

	command, model, refusal := verifierCommand(opts.Exec, opts.Model)
	if refusal != nil {
		return *refusal
	}

	// The verifier reads a frozen copy of these exact bytes, not the worktree:
	// a worktree that moves while the model answers would make the record name
	// one tree and the verifier have read another. The copy lives inside a
	// directory this run owns and is not the only thing there: the rule that
	// confines the model to it is written beside it, because a boundary in a
	// prompt is a sentence and the client is what enforces one. It is made
	// here, after every reason not to run a verifier: a candidate nobody
	// judges has no run.
	// The sweep comes first, before this run makes its candidate: a cleanup
	// an earlier run could not finish left its frozen copy in the temp
	// folder, and this run is the one that can take it. What it removed is
	// named in the result's Lines on every exit from here — report-only,
	// like a failed cleanup — and nothing is named when nothing was stale.
	swept := git.SweepStaleCandidates()
	defer func() {
		if line := sweptCandidatesLine(swept); line != "" {
			result.Lines = append(result.Lines, line)
		}
	}()
	run, frozen, err := git.ArchiveScratch(opts.Dir, tree)
	if err != nil {
		return blocked("could not freeze the candidate for the verifier: " + oneLine(err.Error()) +
			"; the verifier was not started: run odachi verify again")
	}
	if strings.TrimSpace(run) == "" || strings.TrimSpace(frozen) == "" {
		return blocked("the freeze named no candidate directory; the verifier was not started: run odachi verify again")
	}
	// A cleanup that fails leaves the frozen copy under %TEMP% — on Windows a
	// stopped verifier still holding handles does exactly that — so the
	// failure is named in the result's Lines, never swallowed. It is
	// report-only: the stored record, the message and the code are the ones
	// this run already produced, success or refusal alike, and the named
	// result is what lets this defer add the line on every exit from here.
	defer func() {
		if err := git.Discard(run); err != nil && !transientCleanupError(err) {
			result.Lines = append(result.Lines, "the frozen candidate stayed in "+run+": "+oneLine(err.Error()))
		}
	}()
	if carried, carriedErr := scope.CarriesOwnRule(frozen, files.Exists); carriedErr != nil {
		return blocked("could not check the frozen candidate for its own client configuration: " + oneLine(carriedErr.Error()) +
			"; the verifier was not started: run odachi verify again")
	} else if carried != "" {
		return blocked("the candidate carries its own " + scope.FileName + " at " + carried +
			": the client reads the nearest configuration, so the candidate's is discovered after the rule written beside it and wins" +
			"; the verifier was not started: remove it from the candidate and run odachi verify again")
	}
	if err := files.Write(filepath.Join(run, scope.FileName), scope.Render()); err != nil {
		return blocked("could not write the rule that confines the verifier: " + oneLine(err.Error()) +
			"; the verifier was not started: run odachi verify again")
	}

	// The frozen candidate is measured before the verifier is paid: the digest
	// taken here is the identity the answer will be sealed under, and a
	// candidate nobody can measure is refused before the money, exactly like a
	// candidate nobody could freeze.
	before, err := git.SnapshotDigest(frozen)
	if err != nil {
		return blocked("could not read the frozen candidate: " + oneLine(err.Error()) +
			"; the verifier was not started: run odachi verify again")
	}
	if strings.TrimSpace(before) == "" {
		return blocked("the frozen candidate has no snapshot identity; the verifier was not started: run odachi verify again")
	}
	before = strings.TrimSpace(before)

	// The access canary is built from the candidate the verifier was given: one
	// real line it must quote and one path that is not there. It is what tells
	// a verification that read the tree from one that answered the prompt
	// alone, and it is empty when there is no readable changed file to quote.
	c := readCanary(files, frozen, opts.Changed)
	prompt := frozenPrompt(opts, tree, frozen, c)
	probeReceipt := ""
	if opts.Store != "" {
		probeReceipt = filepath.Join(opts.Store, "probes", tree+".json")
	}
	var stdout, stderr string
	var exit int
	var stop Stop
	if probe, ok := shell.(ProbeShell); ok {
		stdout, stderr, exit, stop, err = probe.RunVerifyProbe(frozen, command, prompt, opts.TimeoutSeconds, opts.FirstOutput, opts.Idle, probeReceipt)
	} else {
		stdout, stderr, exit, stop, err = shell.RunInputStopped(frozen, command, prompt, opts.TimeoutSeconds, opts.FirstOutput, opts.Idle)
	}

	// The frozen candidate is re-measured as soon as the verifier has answered
	// and before anything it paid for is read or stored: a candidate that
	// moved under the verifier voids the answer. An unreadable candidate
	// proves nothing at all: both fail closed and store no record.
	after, afterErr := git.SnapshotDigest(frozen)
	if afterErr != nil {
		return blocked("could not re-read the frozen candidate: " + oneLine(afterErr.Error()) +
			"; no verification was stored: run odachi verify again")
	}
	if strings.TrimSpace(after) == "" || strings.TrimSpace(after) != before {
		return blocked("the frozen candidate changed under the verifier" +
			": the bytes judged are not the bytes that stood when the run started, and no verification was stored: run odachi verify again")
	}
	if err != nil {
		return blocked("the verifier could not run: " + oneLine(err.Error()))
	}
	if stop == StopSilence {
		// The silence clock fires long before the total deadline, so a run it
		// stopped is not a run that needed more time: sending the human to
		// --timeout would name a flag that was not the cause.
		message := fmt.Sprintf("the verifier went silent and the silence clock stopped it; it was allowed %s, and the %d-second total deadline was not the reason",
			silenceBudget(opts), opts.TimeoutSeconds)
		return stopped(message, "next: run the verifier by hand with the prompt on stdin and keep what it says")
	}
	if stop != StopNone {
		message := fmt.Sprintf("the verifier did not answer in %d seconds, the total deadline; the run was stopped and nothing was verified", opts.TimeoutSeconds)
		return stopped(message, fmt.Sprintf(`next: odachi verify --exec "<command>" --timeout %d`, opts.TimeoutSeconds*2))
	}
	if exit != 0 {
		detail := firstLine(stderr)
		if detail == "" {
			detail = firstLine(stdout)
		}
		message := fmt.Sprintf("the verifier exited %d", exit)
		if detail != "" {
			message += ": " + detail
		}
		return blocked(message + "; a verifier that did not run verified nothing")
	}

	// The canary is the tool's read of the answer, not the verifier's claim: an
	// answer that does not quote the candidate cannot be told from one that
	// never opened it, and storing it would make a blind guess a verification.
	if c.asked() && !canaryAnswered(stdout, c) {
		return refused("the verifier did not show it read the frozen candidate: the access canary is missing from its answer, and no verification was stored")
	}
	record, err := verify.Parse([]byte(stdout))
	if err != nil {
		return refused("the verifier's answer cannot be read: " + oneLine(err.Error()))
	}
	// The tree is the tool's fact, not the verifier's: an answer that names another
	// tree speaks for bytes nobody read, and one that names none is stamped here.
	if named := strings.TrimSpace(record.Tree); named != "" && !record.Covers(tree) {
		return refused(fmt.Sprintf("the answer names the tree %s, and this worktree is %s: a record for another tree covers nothing", named, tree))
	}
	record.Tree = tree
	record = record.Seal(opts.Now)
	if probeReceipt != "" {
		record.Notes = append(record.Notes, "probe receipt: "+filepath.ToSlash(probeReceipt))
	}
	for i := range record.Notes {
		record.Notes[i] = sensitive.Redact(record.Notes[i])
	}
	// The snapshot is the tool's measurement, stamped here like the tree and
	// the hour: whatever digest the answer claimed for itself is replaced by
	// the identity measured over the frozen candidate before the run.
	record.Snapshot = before
	if err := record.Validate(); err != nil {
		return refused("the verifier's answer is not a verification: " + oneLine(err.Error()))
	}

	path := filepath.Join(opts.Store, filepath.FromSlash(rel))
	if err := files.Write(path, verify.Render(record)); err != nil {
		return blocked("the verification could not be stored: " + oneLine(err.Error()))
	}

	message := fmt.Sprintf("the verifier answered %s: %s", record.Verdict, rel)
	lines := []string{message, "by: " + record.By, "at: " + record.At, "snapshot: " + record.Snapshot}
	if stepID := strings.TrimSpace(opts.StepID); stepID != "" {
		lines = append(lines, "step: "+stepID)
	}
	if model != "" {
		lines = append(lines, "model: "+model)
	}
	for _, note := range record.Notes {
		lines = append(lines, "note: "+note)
	}
	lines = append(lines, `next: odachi check --run "<command>"`)
	for i := range lines {
		lines[i] = sensitive.Redact(lines[i])
	}
	return Result{Code: CodeOK, Message: sensitive.Redact(message), Lines: lines}
}

// verifierCommand is the command that actually runs: --exec with {model}
// replaced by the identity its caller resolved. A command that asks for a model
// odachi cannot name is refused instead of started, because an answer from another
// model is a verification nobody asked for; and a model that would replace nothing
// is refused for the same reason a flag nobody reads is a lie.
func verifierCommand(exec, model string) (string, string, *Result) {
	asks := strings.Contains(exec, ModelToken)

	// The model replaces {model} inside a command line: an identifier that looks
	// like shell code is refused instead of run.
	checked, err := domainreview.NormalizeModel(model)
	if err != nil {
		res := blocked(oneLine(err.Error()) + "; the verifier was not started")
		return "", "", &res
	}

	switch {
	case asks && checked == "":
		res := blocked("--exec asks for " + ModelToken + " and no model is known: pass --model <provider/model#variant>, name one in " + domainreview.ModePath + " or set ODACHI_MODEL; the verifier was not started")
		return "", "", &res
	case !asks && checked != "":
		res := blocked("a model was given (" + checked + ") but --exec has no " + ModelToken + " placeholder, so it would change nothing: add it to the command or drop the assignment; the verifier was not started")
		return "", "", &res
	}

	return strings.ReplaceAll(exec, ModelToken, checked), checked, nil
}

// Prompt is the question the verifier reads: the tree, the requirement in the
// human's words, what the feature promised, the risk that asked for it, and the
// one JSON object it answers with. The bare form runs nobody, so it freezes
// nothing and names no directory: the frozen section is the exec form's, built
// by frozenPrompt once the candidate exists.
func Prompt(opts Options, tree string) string {
	return prompt(opts, tree, "", canary{})
}

// frozenPrompt is the exec question: the same words, with the frozen candidate
// named as the only tree the verifier may read, and the access canary it must
// answer to show it read that tree.
func frozenPrompt(opts Options, tree, frozen string, c canary) string {
	return prompt(opts, tree, frozen, c)
}

func prompt(opts Options, tree, frozen string, c canary) string {
	var b strings.Builder
	b.WriteString("You are odachi-verify, the independent verifier of one tree. You did not write it, and you do not fix it: you look for the requirement failing and you say so.\n\n")
	b.WriteString("Tree: " + tree + "\n\n")
	if document := strings.TrimSpace(opts.Document); document != "" {
		b.WriteString("Feature: " + document + "\n\n")
	}
	if stepID := strings.TrimSpace(opts.StepID); stepID != "" {
		// A scoped question replaces the feature's words whole: the step and
		// the requirement it cites are the only promises in the prompt, so a
		// later step's unfinished work has no line here to be judged against.
		b.WriteString("The step being verified:\n")
		step := "- " + stepID
		if text := strings.TrimSpace(opts.StepText); text != "" {
			step += " · " + text
		}
		b.WriteString(step + "\n\n")
		requirementID := strings.TrimSpace(opts.StepRequirementID)
		requirement := strings.TrimSpace(opts.StepRequirement)
		switch {
		case requirement != "" && requirementID != "":
			b.WriteString("Its tied requirement, in the human's words (" + requirementID + "):\n" + requirement + "\n\n")
		case requirement != "":
			b.WriteString("Its tied requirement, in the human's words:\n" + requirement + "\n\n")
		case requirementID != "":
			b.WriteString("Its tied requirement: " + requirementID + "\n\n")
		}
		b.WriteString("Judge this step's acceptance only: work belonging to later steps, and the unfinished feature as a whole, are out of scope and must not be cited as a defect.\n\n")
	} else {
		if requirement := strings.TrimSpace(opts.Requirement); requirement != "" {
			b.WriteString("The requirement, in the human's words:\n" + requirement + "\n\n")
		}
		if len(opts.DoneWhen) > 0 {
			b.WriteString("The feature promised:\n")
			for _, item := range opts.DoneWhen {
				b.WriteString("- " + item + "\n")
			}
			b.WriteString("\n")
		}
	}
	risks := "none: the commits declared no risk, and nothing asks for a verification"
	if len(opts.Risks) > 0 {
		risks = strings.Join(opts.Risks, ", ")
	}
	b.WriteString("The commits declared this risk: " + risks + "\n\n")
	kind := verify.ChangeKind(opts.Changed, opts.Requirement)
	b.WriteString("Change kind: " + kind + "\n\n")
	b.WriteString(changeKindInstructions(kind) + "\n\n")
	shownChanged, shownRawDiff := verify.HideTaskDocs(opts.Changed, opts.Diff)
	if base := strings.TrimSpace(opts.Base); base != "" && (len(shownChanged) > 0 || strings.TrimSpace(shownRawDiff) != "") {
		b.WriteString("## The change against baseline " + base + "\n\n")
		if len(shownChanged) > 0 {
			b.WriteString("Changed paths:\n")
			for _, path := range shownChanged {
				b.WriteString("- " + path + "\n")
			}
			b.WriteString("\n")
		}
		if diff := strings.TrimSpace(shownRawDiff); diff != "" {
			shown, _ := sensitive.RedactDiff(diff)
			shown = clipVerifyDiff(shown)
			b.WriteString("Diff against baseline (sensitive hunks stay named and omitted):\n")
			b.WriteString(shown)
			if !strings.HasSuffix(shown, "\n") {
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
	}
	if dir := strings.TrimSpace(frozen); dir != "" {
		b.WriteString("## The frozen candidate\n\n")
		b.WriteString("Read only this directory: " + dir + "\n")
		b.WriteString("It is a read-only view materialized from Git objects, including files the candidate did not\n")
		b.WriteString("touch: callers, tests and configuration. Read it to check a claim before you\n")
		b.WriteString("make it. Do not read the live worktree, git history, or any other path.\n")
		b.WriteString("Installed dependency directories are linked read-only into this scratch when present;\n")
		b.WriteString("never install into or write to them. A probe that needs a missing compiler, package\n")
		b.WriteString("manager or dependency is unverified: name the exact command and that absence instead of measuring the live tree.\n")
		b.WriteString("Probes run through a clean-environment probe runner with an output and process-tree CPU watchdog, one bounded retry and a receipt; a stall or missing prerequisite is unverified with its exact command.\n\n")
		b.WriteString("Read the frozen candidate and derive the probes that would catch the requirement unmet: the command that exposes it, the file that contradicts it, the edge the code claims to handle. Run the ones you can, read the rest, and do not edit, commit or delegate.\n\n")
		if c.asked() {
			b.WriteString("## Access canary\n\n")
			b.WriteString("Prove you opened the frozen candidate and not only this prompt. In your notes, write these two lines verbatim:\n")
			b.WriteString("- canary: " + c.line + "\n")
			b.WriteString("- canary: " + c.absent + " is absent\n")
			b.WriteString("An answer without both lines is not a verification.\n\n")
		}
	} else {
		b.WriteString("Read the worktree and derive the probes that would catch the requirement unmet: the command that exposes it, the file that contradicts it, the edge the code claims to handle. Run the ones you can, read the rest, and do not edit, commit or delegate.\n\n")
	}
	// The whole suite belongs to the gate, and a verifier that runs it competes
	// with the machine for twelve minutes to answer a question one package would
	// answer (the `tests` skill says the same: focused commands). The first field
	// run spent its whole timeout there and answered nothing.
	b.WriteString("Run focused probes, not the whole suite: the gate runs `go test ./...` and pays for it. One package, one test, one file, one command at a time, and a probe you cannot run is `unverified`, not a guess.\n\n")
	b.WriteString("Notes contract:\n")
	b.WriteString("- list every check you could not run as `unrun: <exact command> - <why>`\n")
	b.WriteString("- report a setup or prerequisite failure as `setup: <detail>`, distinct from a code refutation\n")
	b.WriteString("- list what you ran and what it said\n\n")
	b.WriteString("Answer with one JSON object and nothing else:\n")
	b.WriteString(`{"schema":1,"by":"<the model or the command that verified>","verdict":"verified|refuted","notes":["<what you ran and what it said>"]}` + "\n\n")
	b.WriteString(`"verified" means the requirement holds in these bytes. "refuted" means it does not, and the notes name the probe that showed it. The tool stamps the tree and the hour; do not write them.` + "\n")
	return b.String()
}

func changeKindInstructions(kind string) string {
	switch kind {
	case verify.KindPromptContract:
		return "Compare every removed or rewritten sentence in the baseline diff one by one for a lost qualifier or a rule turned absolute; read each new rule as a literal model would."
	case verify.KindExternalTool:
		return "Reproduce the real tool or environment case with the real tool and the configuration the change will meet; a fixture that does not match that configuration is not proof. Name the exact tool and configuration in the notes."
	case verify.KindUserFix:
		return "Reproduce the reported failure with the exact failing command on the baseline and the candidate; if the baseline cannot be exercised from the frozen candidate, name the exact command and why it was not run as unverified."
	default:
		return "Focus probes on the changed behavior and its edges; a fixture mismatch is setup, not a code refutation."
	}
}

// absentPath is named in the canary and is never in a candidate: a verifier
// that quotes something for it invented what it read.
const absentPath = "odd/.canary-absent"

// canary is the access proof a frozen run asks for: one real line of the
// candidate to quote verbatim and one path that is not there. Empty when the
// run has no frozen candidate or no readable changed file, and then nothing is
// asked and nothing is checked.
type canary struct {
	line   string
	absent string
}

// asked reports whether this run has a canary to answer.
func (c canary) asked() bool { return c.line != "" }

// readCanary takes the first non-empty line of the first changed file the
// frozen candidate carries. A file it cannot read is skipped: a canary built
// from a guess would prove nothing about what the verifier saw.
func readCanary(files Files, frozen string, changed []string) canary {
	for _, path := range changed {
		data, err := files.Read(filepath.Join(frozen, filepath.FromSlash(path)))
		if err != nil {
			continue
		}
		for _, raw := range strings.Split(string(data), "\n") {
			if line := strings.TrimSpace(strings.TrimSuffix(raw, "\r")); line != "" {
				return canary{line: line, absent: absentPath}
			}
		}
	}
	return canary{}
}

// canaryAnswered reports whether the answer carries both canary lines: the
// quoted candidate line and the absence of the path that is not there.
func canaryAnswered(answer string, c canary) bool {
	return strings.Contains(answer, "canary: "+c.line) &&
		strings.Contains(answer, "canary: "+c.absent+" is absent")
}

func clipVerifyDiff(diff string) string {
	const max = 64 << 10
	if len(diff) <= max {
		return diff
	}
	return diff[:max] + "\n# diff clipped at 64 KB for the verifier prompt; the baseline change is still represented above\n"
}

// blocked is a run that did not reach a verification, or could not store one.
func blocked(message string) Result {
	return Result{Code: CodeBlocked, Message: message, Lines: []string{message}}
}

// stopped is a run one of the clocks cut, with the line that says what to do
// next: the message names the clock, and the second line names the step.
func stopped(message, next string) Result {
	return Result{Code: CodeBlocked, Message: message, Lines: []string{message, next}}
}

// silenceBudget says how long the run was allowed to stay quiet, in the numbers
// the clock was given: one when both budgets are the same, both when the run was
// given different ones, so the message never names a number the clock did not use.
func silenceBudget(opts Options) string {
	first := int(opts.FirstOutput / time.Second)
	idle := int(opts.Idle / time.Second)
	if first == idle {
		return fmt.Sprintf("%d seconds without output", first)
	}
	return fmt.Sprintf("%d seconds without its first output and %d seconds between outputs", first, idle)
}

// refused is an answer that arrived and is not a verification.
func refused(message string) Result {
	return Result{
		Code:    CodeBlocked,
		Message: message,
		Lines:   []string{message, `answer the four keys: {"schema":1,"by":"<who>","verdict":"verified|refuted","notes":["<what you ran>"]}`},
	}
}

// transientCleanupError is a candidate an external process still holds open on
// Windows: the next run's sweep removes it, so the verb stays quiet instead of
// printing a sharing warning the human did not cause.
func transientCleanupError(err error) bool {
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "being used by another process") ||
		strings.Contains(text, "cannot access the file because it is being used") ||
		strings.Contains(text, "sharing violation")
}

// oneLine keeps a reason inside the sentence that carries it.
func oneLine(text string) string { return oneline.Line(text) }

// firstLine is the part of a stream a one-line refusal can carry.
func firstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			return oneLine(trimmed)
		}
	}
	return ""
}
