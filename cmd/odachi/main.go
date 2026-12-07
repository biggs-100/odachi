// Command odachi is the whole product: one static binary, no daemon, no
// network. `odachi` with no arguments is `odachi start`.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"github.com/biggs-100/odachi/internal/app/ask"
	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/app/clean"
	initapp "github.com/biggs-100/odachi/internal/app/init"
	"github.com/biggs-100/odachi/internal/app/lensprobe"
	"github.com/biggs-100/odachi/internal/app/level"
	"github.com/biggs-100/odachi/internal/app/pack"
	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/app/progress"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	skillsapp "github.com/biggs-100/odachi/internal/app/skills"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/app/storemove"
	"github.com/biggs-100/odachi/internal/app/summary"
	"github.com/biggs-100/odachi/internal/app/undo"
	"github.com/biggs-100/odachi/internal/domain/agent"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/persona"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/store"
	bundledskills "github.com/biggs-100/odachi/skills"
)

// version is the release identifier this binary reports. A plain `go build`
// leaves it as "dev"; goreleaser injects it with -ldflags -X main.version=<tag>,
// so the number a human reads always comes from the release, never from a hand
// edit of a source file.
var version = "dev"

// versionLine is the only shape the two surfaces print. It takes the identifier
// as a parameter instead of reading the global, so a test can pin what ldflags
// injects without writing state another parallel test reads.
func versionLine(v string) string { return "odachi " + v + "\n" }

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run runs the CLI in the current directory. It returns the exit code instead
// of calling os.Exit so the behaviour is testable.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	// The version ask comes before anything that can fail: a deleted working
	// directory must not stop a human from asking what they installed.
	if isVersionAsk(args) {
		_, _ = fmt.Fprint(stdout, versionLine(version))
		return start.CodeOK
	}

	dir, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: could not read the current directory: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	return runIn(dir, args, stdin, stdout, stderr)
}

// runIn dispatches one command. `odachi` and `odachi --flag ...` are both
// `odachi start`; an unknown command lists what exists.
func runIn(dir string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	// The version ask comes before the dispatch: a leading dash is otherwise a
	// `odachi start` flag, and `--version` is the one a human types first.
	if isVersionAsk(args) {
		_, _ = fmt.Fprint(stdout, versionLine(version))
		return start.CodeOK
	}

	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return runStart(dir, args, stdin, stdout, stderr)
	}

	switch args[0] {
	case "start":
		return runStart(dir, args[1:], stdin, stdout, stderr)
	case "ask":
		return runAsk(dir, args[1:], stdout, stderr)
	case "plan":
		return runPlan(dir, args[1:], stdout, stderr)
	case "delegate":
		return runDelegate(dir, args[1:], stdout, stderr)
	case "run":
		return runRun(dir, args[1:], stdout, stderr)
	case "level":
		return runLevel(dir, args[1:], stdin, stdout, stderr)
	case "summary":
		return runSummary(dir, args[1:], stdout, stderr)
	case "design":
		return runDesign(dir, args[1:], stdout, stderr)
	case "progress":
		return runProgress(dir, args[1:], stdout, stderr)
	case "undo":
		return runUndo(dir, args[1:], stdout, stderr)
	case "store":
		return runStore(dir, args[1:], stdout, stderr)
	case "evidence":
		return runEvidence(dir, args[1:], stdout, stderr)
	case "clean":
		return runClean(dir, args[1:], stdout, stderr)
	case "check":
		return runCheck(dir, args[1:], stdout, stderr)
	case "init":
		return runInit(dir, args[1:], stdout, stderr)
	case "setup":
		return runSetup(args[1:], stdout, stderr)
	case "tui":
		return runTUI(dir, args[1:], stdin, stdout, stderr)
	case "skills":
		if isSkillsDigest(args[1:]) {
			return reportSkills(skillsapp.Run(skillsapp.Options{Digest: true}, disk(dir)), false, stdout, stderr)
		}
		return runSkills(dir, args[1:], stdout, stderr)
	case "skill":
		return runSkill(dir, args[1:], stdout, stderr)
	case "role":
		return runRole(dir, args[1:], stdout, stderr)
	case "pack":
		return runPack(dir, args[1:], stdout, stderr)
	case "review":
		return runReview(dir, args[1:], stdout, stderr)
	case "verify":
		return runVerify(dir, args[1:], stdout, stderr)
	case "doctor":
		return runDoctor(dir, args[1:], stdout, stderr)
	case "bench":
		return runBench(dir, args[1:], stdout, stderr)
	case "version":
		// Reached only with arguments: `odachi version` alone was answered above.
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi version takes no arguments\n", args[1])
		return start.CodeBlocked
	default:
		// The list comes from the catalog the help is built from, so a verb the
		// switch answers can never be absent from the error (0360).
		_, _ = fmt.Fprintf(stderr, "odachi: unknown command: %s; available commands: %s\n", args[0], availableCommands())
		return start.CodeBlocked
	}
}

// isVersionAsk reports whether this is exactly the version request. `--version`
// and `version` are the only two surfaces; anything longer is a mistake the
// normal error path explains.
func isVersionAsk(args []string) bool {
	if len(args) != 1 {
		return false
	}
	return args[0] == "--version" || args[0] == "version"
}

// isSkillsDigest catches the one skills ask that must not reach runSkills:
// listing reads skills/ from the current directory, so a binary installed where
// there is no checkout would fail instead of reporting its own payload. Only
// the exact form is caught; every other flag stays with the skills command.
func isSkillsDigest(args []string) bool {
	return len(args) == 1 && args[0] == "--digest"
}

// runStart parses the flags, wires the two adapters and reports the result.
func runStart(dir string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi start", flag.ContinueOnError)
	// Flag errors are translated into one English line below, so the standard
	// library's own usage dump is discarded.
	flags.SetOutput(io.Discard)

	var (
		opts    start.Options
		done    stringList
		exclude stringList
		learn   stringList
		brief   string
		force   bool
		asJSON  bool
	)

	flags.StringVar(&opts.Outcome, "outcome", "", "answer 1: what has to exist when we finish")
	flags.StringVar(&opts.Audience, "audience", "", "answer 2: phone | cpu | both")
	flags.Var(&done, "done", "answer 3: how you will know it worked (repeatable)")
	flags.Var(&exclude, "exclude", "answer 4: no-goal by catalog key or free text (repeatable)")
	flags.StringVar(&opts.Sensitive, "sensitive", "", "answer 5: none | names | health | money")
	flags.StringVar(&opts.Deadline, "deadline", "", "answer 6: today | week | relaxed")
	flags.Var(&learn, "learn", "answer 7: what you want to learn (repeatable)")
	flags.StringVar(&brief, "brief", "", "read the brief this path carries instead of asking, and record it as brief.md")
	flags.BoolVar(&force, "force", false, "rewrite an existing brief.md")
	flags.BoolVar(&opts.WaiveReview, "waive-review", false, "record that this feature lands without a review verdict (the proof and the fence still apply)")
	flags.BoolVar(&opts.WaiveUndo, "waive-undo", false, "record that this feature lands without the row that reverts the change, and why: --because is its reason")
	flags.StringVar(&opts.WaiveUndoReason, "because", "", "the reason a waiver carries; --waive-undo without it is refused")
	flags.BoolVar(&opts.Light, "light", false, "open a feature that fits one line: no brief, one step with the same words")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		message := "odachi: invalid flag: " + oneLine(err.Error()) + "; run odachi start -h to see the flags"
		// A light feature is one line, and that line may name a flag: Go's own
		// separator is the way in, and a human who typed the line without it reads
		// this message first. Naming the form costs a sentence and saves a puzzle
		// (0270).
		if opts.Light {
			message += `; a line that starts with a dash goes after --: odachi start --light -- "<the line>"`
		}
		_, _ = fmt.Fprintln(stderr, message)
		return start.CodeBlocked
	}
	// The lane is the line: with --light the one positional argument is the
	// requirement, the way `plan` takes the text. Every other run takes flags
	// only, because the interview is what asks.
	if opts.Light {
		if rest := flags.Args(); len(rest) > 1 {
			_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi start --light takes one line in quotes\n", rest[1])
			return start.CodeBlocked
		} else if len(rest) == 1 && strings.TrimSpace(opts.Outcome) == "" {
			opts.Outcome = rest[0]
		}
	} else if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi start only takes flags (run odachi start -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	opts.Dir = dir
	// A waiver without its reason is refused before anything is written: the
	// decision is only a decision when a reviewer can read why (0052).
	if opts.WaiveUndo && strings.TrimSpace(opts.WaiveUndoReason) == "" {
		_, _ = fmt.Fprintln(stderr, `odachi: --waive-undo needs --because "<why>": a waiver nobody can read is a silence with a flag`)
		return start.CodeBlocked
	}
	// The lock lives in the clone's store, so the store is resolved before the
	// first write. A folder that is not a git repository has no store and runs
	// without the lock: there is nowhere to put it, and guessing is what this
	// change removes.
	opts.Store = storeRoot(dir)
	// The feature starts from the commit that exists now: the task doc records
	// it, and the closing gate asks for the review of that diff. A repository
	// with no commit records nothing, and the gate keeps asking per tree.
	if head, err := (gitRepo{}).Head(dir); err == nil {
		opts.Base = head
	}
	opts.Done = done
	opts.Exclude = exclude
	opts.Learn = learn
	opts.BriefPath = brief
	opts.Force = force
	// No terminal (or machine output) means no human to ask: the run uses the
	// flags or exits 2 naming them.
	opts.Machine = asJSON || !isTerminal(stdin)

	// The voice is a printing decision: ask the one resolver which profile is in
	// force (including the machine default), without touching the profile the
	// domain runs under (0359).
	voice := voiceProfileName(dir, "odachi start")

	loaded, code, message := loadProfile(dir, "odachi start")
	if code != start.CodeOK {
		return report(start.Result{Code: code, Message: message}, voice, asJSON, stdout, stderr)
	}
	opts.Profile = loaded

	agents, agentsCode, agentsMessage := storedAgents(dir, "odachi start")
	if agentsCode != start.CodeOK {
		return report(start.Result{Code: agentsCode, Message: agentsMessage}, voice, asJSON, stdout, stderr)
	}
	opts.Agents = agents

	var interview start.Interview
	if !opts.Machine {
		interview = &terminalInterview{in: bufio.NewReader(stdin), out: stdout}
	}

	return report(start.Run(opts, interview, disk(dir), &osLock{}), voice, asJSON, stdout, stderr)
}

// runAsk parses the flags, wires the Files adapter and reports the result.
func runAsk(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi ask", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		opts        ask.Options
		featureFlag string
		asJSON      bool
	)

	flags.StringVar(&opts.Answer, "answer", "", "the human's answer to an open question")
	flags.StringVar(&opts.For, "for", "", "P<n> of the question being answered (required when two or more are open)")
	flags.StringVar(&featureFlag, "feature", "", "the feature number to write to, padded or not (default: the highest)")
	flags.StringVar(&opts.Craft, "craft", "", "decision the agent took without asking")
	flags.StringVar(&opts.Because, "because", "", "why the agent took that decision (required with --craft)")
	flags.StringVar(&opts.Change, "change", "", "a requirement the human changed, in their words")
	flags.StringVar(&opts.Requirement, "req", "", "R<n> the change names (required with --change)")
	flags.Var((*stringList)(&opts.Options), "option", "an allowed answer for the question (repeatable)")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	// The documented shape starts with the question, so a leading argument is
	// the question and the flags may come after it.
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		opts.Question = args[0]
		args = args[1:]
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi ask -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi ask takes a single question in quotes\n", flags.Arg(0))
		return start.CodeBlocked
	}

	feature, err := featureNumber(featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Feature = feature
	opts.Dir = dir
	return reportAsk(ask.Run(opts, disk(dir)), asJSON, stdout, stderr)
}

// runPlan parses the flags, wires the Files adapter and reports the result.
func runPlan(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi plan", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		opts        plan.Options
		featureFlag string
		asJSON      bool
	)

	flags.StringVar(&opts.Requirement, "req", "", "R<n> of the requirement the new step is tied to")
	flags.StringVar(&opts.Route, "route", "", "who runs the new step: inline | delegated")
	flags.StringVar(&opts.Agent, "agent", "", "agent that runs a delegated step (goes with --route delegated)")
	flags.Var((*stringList)(&opts.Skills), "skill", "skill a delegated step owes (repeatable)")
	flags.StringVar(&opts.Done, "done", "", "T<n> of the step that is marked done")
	flags.StringVar(&opts.Commit, "commit", "", "commit that closed the step (goes with --done)")
	flags.StringVar(&featureFlag, "feature", "", "the feature number to write to, padded or not (default: the highest)")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	// The documented shape starts with the step text, so a leading argument is
	// the text and the flags may come after it.
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		opts.Text = args[0]
		args = args[1:]
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi plan -h to see the flags")
		return start.CodeBlocked
	}

	// The text may also come after the flags: `plan --req R1 "texto"`.
	rest := flags.Args()
	if opts.Text == "" && len(rest) == 1 {
		opts.Text = rest[0]
		rest = nil
	}
	if len(rest) > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi plan takes a single text in quotes\n", rest[0])
		return start.CodeBlocked
	}

	// A skill the plan records is one the delegation can resolve: refusing the
	// name here is what keeps `odachi delegate` from failing later, when the
	// step is already written and the parent is mid-hand-off.
	if len(opts.Skills) > 0 && strings.TrimSpace(opts.Done) == "" {
		for _, raw := range opts.Skills {
			name := strings.ToLower(strings.TrimSpace(raw))
			if _, ok := craftPath(dir, name); !ok {
				_, _ = fmt.Fprintf(stderr, "odachi: the skill %q is not installed; the ones I know are %s\n", raw, craftList(craftNames(dir)))
				return start.CodeBlocked
			}
		}
	}

	feature, err := featureNumber(featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Feature = feature
	opts.Dir = dir
	opts.Git = gitRepo{}
	return reportPlan(plan.Run(opts, disk(dir)), asJSON, stdout, stderr)
}

// runLevel parses the flags, reads the profile in force and reports the result.
func runLevel(dir string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi level", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		to     string
		asJSON bool
	)

	flags.StringVar(&to, "to", "", "profile to apply: odd/profile.toml is backed up and rewritten")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi level -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi level only takes flags (run odachi level -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	current, code, message := currentProfile(dir, "odachi level", asJSON || !isTerminal(stdin))
	// The profile the resolver already found is the voice of this run: --to may
	// change the profile written, but the sentence the human reads is chosen
	// here, at the printing boundary (0359).
	voice := ""
	if code == start.CodeOK && current != nil {
		voice = current.Name
	}
	if code != start.CodeOK {
		return reportLevel(level.Result{Code: code, Message: message}, voice, asJSON, stdout, stderr)
	}

	agents, agentsCode, agentsMessage := storedAgents(dir, "odachi level")
	if agentsCode != start.CodeOK {
		return reportLevel(level.Result{Code: agentsCode, Message: agentsMessage}, voice, asJSON, stdout, stderr)
	}

	return reportLevel(level.Run(level.Options{Dir: dir, Current: *current, To: to, Agents: agents}, disk(dir)), voice, asJSON, stdout, stderr)
}

// runSummary parses the flags and prints the derived report.
func runSummary(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi summary", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var asJSON bool
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi summary -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi summary takes no arguments (run odachi summary -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	return reportSummary(summary.Run(summary.Options{Dir: dir}, osFiles{}), asJSON, stdout, stderr)
}

// runProgress prints where the open feature stands. It reads the project's
// review switch the same way check does, so the report never claims a gate the
// project turned off, and it writes nothing.
func runProgress(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi progress", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var asJSON bool
	flags.BoolVar(&asJSON, "json", false, "machine output: the same report as one object")
	featureFlag := flags.String("feature", "", "the feature number to report on, padded or not (default: the highest)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi progress -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi progress takes no arguments (run odachi progress -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	feature, err := featureNumber(*featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}

	enabled, err := reviewapp.Enabled(dir, osFiles{}, reviewModeCodec{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}

	result := progress.Run(progress.Options{
		Dir:        dir,
		Store:      storeRoot(dir),
		ReviewMode: enabled,
		Feature:    feature,
		// The gate's own rule, asked instead of re-derived: one owner, one answer.
		Review: func() (bool, string, error) {
			return check.ReviewOwed(check.Options{Dir: dir, Store: storeRoot(dir), ReviewMode: enabled, Feature: feature}, osFiles{}, gitRepo{})
		},
	}, osFiles{}, gitRepo{})

	if asJSON {
		return reportProgressJSON(result, stdout, stderr)
	}
	for _, line := range result.Lines {
		_, _ = fmt.Fprintln(stdout, line)
	}
	return result.Code
}

// reportProgressJSON prints the report as one object: the same facts the lines
// carry, for a renderer that lives in another program. The names are the contract.
func reportProgressJSON(result progress.Result, stdout, stderr io.Writer) int {
	payload := struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		State   *progress.State `json:"state,omitempty"`
	}{Code: result.Code, Message: result.Message, State: result.State}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: could not print the report as JSON: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	_, _ = fmt.Fprintln(stdout, string(data))
	return result.Code
}

// runCheck parses the flags, wires the three adapters and reports the gate.
func runCheck(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		opts        check.Options
		featureFlag string
		asJSON      bool
		noReview    bool
		ci          bool
	)

	flags.StringVar(&opts.Run, "run", "", "run the command, capture the output and write proof/<NNNN>-<slug>.txt")
	// The mutation row proves a guard by breaking it: the string is taken out of a
	// copy of the tree and the failure has to name what the run expected (0297).
	flags.StringVar(&opts.Mutate, "mutate", "", "take a string out of this file in a copy, and run the proof there")
	flags.StringVar(&opts.MutateRemove, "remove", "", "the string --mutate takes out: it has to be in the file")
	flags.StringVar(&opts.MutateExpect, "expect", "", "the text the failure has to name for the guard to count")
	flags.StringVar(&opts.Message, "message", "", "the message file a commit-msg hook was handed: judge the change before it is a commit")
	flags.StringVar(&opts.Proof, "proof", "", "use a proof that is already written (agents and CI)")
	flags.StringVar(&opts.Base, "base", "HEAD", "what to compare the fence against (empty: against nothing, everything counts as new)")
	flags.StringVar(&opts.FenceFrom, "fence-from", "", "read the fence from this git ref instead of the worktree (CI: the base branch)")
	flags.BoolVar(&ci, "ci", false, "judge the tree the way CI does: the fence and the base come from the remote's default branch")
	flags.IntVar(&opts.TimeoutSeconds, "timeout", check.DefaultTimeout, "seconds --run may take")
	flags.BoolVar(&opts.Quiet, "quiet", false, "prints nothing when ready (for the hook)")
	flags.BoolVar(&opts.RequireReview, "require-review", false, "requires a valid review verdict and, for a named Risk, independent verification (default: project mode at a non-passive close)")
	flags.BoolVar(&noReview, "no-review", false, "bypasses this run's review and verification gate (CI: no clone store and no model calls)")
	flags.BoolVar(&asJSON, "json", false, "machine output")
	flags.StringVar(&featureFlag, "feature", "", "the feature number to judge, padded or not (default: the highest)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi check -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi check only takes flags (run odachi check -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	feature, err := featureNumber(featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Feature = feature
	if opts.TimeoutSeconds <= 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: --timeout has to be greater than zero seconds; run odachi check -h to see the flags")
		return start.CodeBlocked
	}
	if opts.Run != "" && opts.Proof != "" {
		_, _ = fmt.Fprintln(stderr, "odachi: --run and --proof do not go together: use one of the two (odachi check --run \"<command>\" or odachi check --proof <file>)")
		return start.CodeBlocked
	}
	if opts.RequireReview && noReview {
		_, _ = fmt.Fprintln(stderr, "odachi: --require-review and --no-review do not go together: choose one; without flags the project mode decides")
		return start.CodeBlocked
	}
	// --ci decides where the policy and the base come from. A --base or a
	// --fence-from beside it would name a second answer, and precedence would
	// pick one without saying so: the flag that exists to fix a green which
	// lied must not be ambiguous itself.
	if ci && (flagSet(flags, "base") || flagSet(flags, "fence-from")) {
		_, _ = fmt.Fprintln(stderr, "odachi: --ci reads the fence and the base from the remote's default branch, so --base and --fence-from beside it say it twice: drop that flag, or drop --ci and name the base yourself")
		return start.CodeBlocked
	}
	// The ref is named, not resolved to a commit: CI reads the base branch as this
	// clone sees it, and the proof records that ref, so a stale base is visible
	// instead of guessed around.
	if ci {
		base, err := gitRepo{}.RemoteBase(dir)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
			return start.CodeBlocked
		}
		opts.Base = base
		opts.FenceFrom = base
	}

	// The trailer lane reads the same default branch --ci reads, or the base the
	// human named. A clone with no remote and no --base keeps the lane closed.
	// An existing remote whose default ref is unresolved blocks: silently judging
	// HEAD would omit committed evidence, so the refusal names fetch or --base.
	changeBase, err := selectedChangeBase(dir, opts.Base, flagSet(flags, "base") || ci)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.ChangeBase = changeBase

	// The project owns the default; the flags are the exception for one run.
	// A malformed switch blocks instead of quietly reading as off: a human who
	// wrote `mode = "on"` must not get a gate that never opened.
	opts.NoReview = noReview
	if !opts.RequireReview && !noReview {
		var modeFiles reviewapp.ModeFiles = osFiles{}
		if opts.Message != "" {
			modeFiles = stagedModeFiles{root: dir}
		}
		enabled, err := reviewapp.Enabled(dir, modeFiles, reviewModeCodec{})
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
			return start.CodeBlocked
		}
		opts.ReviewMode = enabled
	}

	opts.Dir = dir
	opts.Store = storeRoot(dir)
	// A close names the store's growth, and the verb that owns the policy answers
	// it: the retention is read once, and only the closing tree asks.
	opts.Growth = storeGrowth{dir: dir}
	// Only a run records who ran it. Resolving the model costs a process, so a
	// check that judges an existing proof (the hook, CI) pays nothing.
	if opts.Run != "" {
		opts.Model = hostModel{}.Model(dir)
		// The proof's output reaches the human while the command runs: a lock is a
		// silence no report can explain after the fact. Only a terminal can take
		// that stream: a pipe nobody drains blocks the command writing to it, and
		// the proof keeps every byte either way.
		opts.Out = streamTarget(stderr)
	}
	// The profile is read here, at the boundary that prints, and nowhere inside
	// the gate: a voice cannot change a reason, a code or a proof (0355).
	profileName := ""
	if loaded, code, _ := loadProfile(dir, "odachi check"); code == start.CodeOK && loaded != nil {
		profileName = loaded.Name
	}
	return reportCheck(check.Run(opts, osFiles{}, gitRepo{}, osShell{}), profileName, opts.Quiet, asJSON, stdout, stderr)
}

// flagSet says whether the human typed this flag. The zero value cannot answer
// it: --base defaults to HEAD, so "not named" and "named HEAD" would read alike.
func flagSet(flags *flag.FlagSet, name string) bool {
	set := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}

// selectedChangeBase chooses the commit range shared by check and review. An
// explicit --base is authoritative, including an empty base. Otherwise the
// remote's default branch supplies the range; only a genuinely absent origin
// closes the trailer lane. Every other remote failure is ambiguous evidence and
// blocks before either verb reads a candidate. A folder with no repository is
// deferred to each verb's existing no-repository refusal.
func selectedChangeBase(dir, base string, explicit bool) (string, error) {
	if explicit {
		return strings.TrimSpace(base), nil
	}
	remote, err := (gitRepo{}).RemoteBase(dir)
	if errors.Is(err, gitx.ErrNoOrigin) || errors.Is(err, gitx.ErrNoRepository) {
		return "", nil
	}
	return remote, err
}

// runReview parses the flags, wires the four adapters and reports the verdict.
func runReview(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "probe" {
		return runReviewProbe(dir, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "mode" {
		return runReviewMode(dir, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "waive" {
		return runReviewWaive(dir, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "checks" {
		return runReviewChecks(dir, args[1:], stdout, stderr)
	}

	flags := flag.NewFlagSet("odachi review", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		opts   reviewapp.Options
		asJSON bool
	)

	flags.StringVar(&opts.Exec, "exec", "", "run this command with the prompt on stdin (and {prompt} as a path to it) and save the verdict it answers, or the file it writes when it names {verdict}")
	flags.StringVar(&opts.Model, "model", "", "model that replaces {model} in --exec (default: the session's, or ODACHI_MODEL)")
	flags.StringVar(&opts.Attach, "attach", "", "save a verdict or a refutation already written in this file")
	flags.BoolVar(&opts.Show, "show", false, "which verdict exists for this tree, or that there is none")
	flags.BoolVar(&opts.All, "all", false, "list every verdict the clone's store holds, newest first")
	flags.StringVar(&opts.Lens, "lens", "", "explicit lens: risk | readability | reliability | resilience | all (repeatable or comma-separated)")
	flags.IntVar(&opts.Runs, "runs", 1, "how many draws each lens answers: N calls per lens filed as one verdict (1 to 10)")
	flags.IntVar(&opts.Timeout, "timeout", 0, "seconds one reviewer answer may take (default 600): name it for a diff larger than the default")
	flags.StringVar(&opts.Refute, "refute", "", "print the refuter's prompt for this verdict")
	flags.StringVar(&opts.Since, "since", "", "correct the verdict for this tree: the prompt is the delta since it, and the stored verdict keeps its rows")
	flags.StringVar(&opts.Dismiss, "dismiss", "", "retire one row of this tree's verdict: <path>:<line>, with --because")
	flags.StringVar(&opts.Because, "because", "", "why the row is retired: the evidence a dismissal carries")
	flags.StringVar(&opts.Base, "base", reviewapp.DefaultBase, "what to compare the candidate against (empty: against nothing, everything counts as new)")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(withoutEmptyLens(args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi review -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi review only takes flags (run odachi review -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	// The app reads a zero as the caller that never chose a count, because an int
	// cannot tell the two apart. A written zero is refused here, where the flags
	// still know the difference, and before anything is read.
	if hasFlag(args, "runs") && opts.Runs < 1 {
		_, _ = fmt.Fprintf(stderr, "odachi: --runs %d: a verdict holds between 1 and %d draws, and each one is an answer per lens\n", opts.Runs, reviewapp.MaxRuns)
		return start.CodeBlocked
	}
	// A zero is the caller that named nothing; a written zero or a negative is a
	// number no run can obey, refused where the flags still know the difference.
	if hasFlag(args, "timeout") && opts.Timeout <= 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: --timeout %d: a reviewer answer gets a positive number of seconds (the default is %d)\n", opts.Timeout, reviewapp.ExecTimeoutSeconds)
		return start.CodeBlocked
	}

	// The four forms answer different questions, and asking for two at once is a
	// mistake worth naming instead of resolving by precedence.
	forms := 0
	for _, used := range []bool{opts.Exec != "", opts.Attach != "", opts.Show, opts.All, opts.Refute != ""} {
		if used {
			forms++
		}
	}
	if forms > 1 {
		_, _ = fmt.Fprintln(stderr, `odachi: --exec, --attach, --show, --all and --refute do not go together: choose a single form (odachi review | odachi review --exec "<command>" | odachi review --attach <file> | odachi review --show | odachi review --all | odachi review --refute <verdict>)`)
		return start.CodeBlocked
	}

	// --since corrects a verdict, so it belongs to the forms that produce one: a
	// correction of a read-only form would be a flag nobody reads.
	if opts.Since != "" && (opts.Show || opts.All || opts.Refute != "" || opts.Dismiss != "") {
		_, _ = fmt.Fprintln(stderr, "odachi: --since corrects a verdict; it does not go with --show, --all, --refute or --dismiss")
		return start.CodeBlocked
	}
	// The base of a correction is the one its predecessor judged: a --base beside
	// --since would be accepted and silently replaced, and a flag that does nothing
	// is a lie about what the run obeyed.
	if opts.Since != "" && hasFlag(args, "base") {
		_, _ = fmt.Fprintln(stderr, "odachi: --since keeps the base of the verdict it corrects; drop --base (the stored verdict names it)")
		return start.CodeBlocked
	}

	// A candidate-bearing review asks the same change-range question as check.
	// --all only lists stored verdicts, so an unresolved remote cannot change its
	// answer and must not block it.
	if !opts.All {
		changeBase, err := selectedChangeBase(dir, opts.Base, flagSet(flags, "base"))
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
			return start.CodeBlocked
		}
		opts.ChangeBase = changeBase
	}

	opts.Dir = dir
	opts.Store = storeRoot(dir)
	// The project's lens table is read here, not inside the verb: a malformed file
	// blocks with the path and the fix, which is the CLI's job to say.
	config, err := reviewapp.Config(dir, osFiles{}, reviewModeCodec{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.LensModels = config.Lenses
	opts.MaxPromptKB = config.MaxPromptKB
	opts.KeepPrompts = config.KeepPrompts
	opts.Checks = config.Checks
	opts.CheckTimeout = config.CheckTimeout
	// The file's lens budget applies only when --timeout was not given: a flag
	// the caller typed this run outranks a number written months ago (0440).
	if !flagSet(flags, "timeout") {
		opts.Timeout = config.LensTimeout
	}
	// The dismissal records whose word it is; the operating system already knows
	// who is at the keyboard, and a single-user CLI needs nothing more.
	opts.By = firstOf(os.Getenv("USERNAME"), os.Getenv("USER"))

	return reportReview(reviewapp.Run(opts, disk(dir), gitRepo{}, osShell{}, reviewLenses{}, hostModel{}, &osLock{}), asJSON, stdout, stderr)
}

// hasFlag reports whether the caller wrote --name in any of the spellings the flag
// package accepts: the parsed values cannot tell a default from a flag the caller
// set, and this run has to know.
func hasFlag(args []string, name string) bool {
	for _, arg := range args {
		for _, prefix := range []string{"--" + name, "-" + name} {
			if arg == prefix || strings.HasPrefix(arg, prefix+"=") {
				return true
			}
		}
	}
	return false
}

// runReviewProbe measures the four lenses against a fixture with defects planted
// in it, and prints what each one found. It is the inspection lane of the review
// verb: the bare form prints the prompt and runs nobody, and --exec answers it.
func runReviewProbe(dir string, args []string, stdout, stderr io.Writer) int {
	const usageLine = "usage: odachi review probe [--fixture <dir>] [--runs N] [--blind] [--exec \"<command>\"] [--model <id>]"

	flags := flag.NewFlagSet("odachi review probe", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	opts := lensprobe.Options{Dir: dir}
	flags.StringVar(&opts.Fixture, "fixture", "", "a fixture folder with base/, clean/, seeded/ and manifest.json (default: the one that ships with the binary)")
	flags.StringVar(&opts.Exec, "exec", "", "run this command once per lens with {prompt} as the file to read (and {model} replaced); it answers the measurement")
	flags.StringVar(&opts.Model, "model", "", "model that replaces {model} in --exec")
	flags.IntVar(&opts.Runs, "runs", 1, "how many draws the measurement holds: the median and the range of each number, 1 to 10")
	flags.BoolVar(&opts.Blind, "blind", false, "run the arm before the reader: no frozen candidate, and the reviewer runs in an empty directory")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(stdout, usageLine)
			return start.CodeOK
		}
		_, _ = fmt.Fprintf(stderr, "odachi: invalid flag: %s; %s\n", oneLine(err.Error()), usageLine)
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; %s\n", flags.Arg(0), usageLine)
		return start.CodeBlocked
	}

	result := lensprobe.Run(opts, disk(dir), gitRepo{}, osShell{}, reviewLenses{})
	if result.Prompt != "" {
		_, _ = fmt.Fprint(stdout, result.Prompt)
	}
	for _, line := range result.Lines {
		_, _ = fmt.Fprintln(stdout, line)
	}
	if result.Code != lensprobe.CodeOK {
		_, _ = fmt.Fprintln(stderr, "odachi: "+result.Summary)
		return result.Code
	}
	_, _ = fmt.Fprintln(stdout, result.Summary)
	return result.Code
}

// runReviewWaive records the human's decision that the current feature lands without
// a review verdict, with the reason the gate reads at the close. It is the lane a
// project with one model needs, and it is a decision on the document rather than a
// flag that dies with the shell.
func runReviewWaive(dir string, args []string, stdout, stderr io.Writer) int {
	const usageLine = `usage: odachi review waive --because "<why>" [--row <fingerprint>] [--json]`

	flags := flag.NewFlagSet("odachi review waive", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		because string
		row     string
		asJSON  bool
	)
	flags.StringVar(&because, "because", "", "why the feature lands without a verdict, or why the tree ships with this row open")
	flags.StringVar(&row, "row", "", "the fingerprint of one blocking row the decision answers, as the gate prints it")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(stdout, usageLine)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; "+usageLine)
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; %s\n", flags.Arg(0), usageLine)
		return start.CodeBlocked
	}

	result := reviewapp.Waive(reviewapp.WaiveOptions{
		Dir:     dir,
		Because: because,
		Row:     row,
		By:      firstOf(os.Getenv("USERNAME"), os.Getenv("USER")),
	}, disk(dir))
	return reportReview(result, asJSON, stdout, stderr)
}

// runReviewChecks answers or records what this clone agreed to run. The grammar is
// the mode's: the action is a word, not a flag value, and --json works before or
// after it.
func runReviewChecks(dir string, args []string, stdout, stderr io.Writer) int {
	const usageLine = "usage: odachi review checks [status|approve] [--json]"

	const (
		actionStatus  = "status"
		actionApprove = "approve"
	)

	action := actionStatus
	actionSeen := false
	asJSON := false

	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			_, _ = fmt.Fprintln(stdout, usageLine)
			return start.CodeOK
		case "--json", "-json":
			asJSON = true
		case actionStatus, actionApprove:
			if actionSeen {
				_, _ = fmt.Fprintln(stderr, "odachi: the checks action is chosen once; "+usageLine)
				return start.CodeBlocked
			}
			action = arg
			actionSeen = true
		default:
			_, _ = fmt.Fprintf(stderr, "odachi: I do not understand %q; %s\n", arg, usageLine)
			return start.CodeBlocked
		}
	}

	opts := reviewapp.CheckOptions{
		Dir:   dir,
		Store: storeRoot(dir),
		By:    firstOf(os.Getenv("USERNAME"), os.Getenv("USER")),
	}
	if action == actionApprove {
		return reportReview(reviewapp.Approve(opts, osFiles{}, reviewModeCodec{}), asJSON, stdout, stderr)
	}
	return reportReview(reviewapp.CheckStatus(opts, osFiles{}, reviewModeCodec{}), asJSON, stdout, stderr)
}

// runReviewMode parses the small mode grammar by hand: the action is a word,
// not a flag value, and `--json` should work before or after it.
func runReviewMode(dir string, args []string, stdout, stderr io.Writer) int {
	const usageLine = "usage: odachi review mode [status|on|off] [--json]"

	action := reviewapp.ModeStatus
	actionSeen := false
	asJSON := false

	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			_, _ = fmt.Fprintln(stdout, usageLine)
			return start.CodeOK
		case "--json", "-json":
			asJSON = true
		case reviewapp.ModeStatus, reviewapp.ModeOn, reviewapp.ModeOff:
			if actionSeen {
				_, _ = fmt.Fprintln(stderr, "odachi: the review mode is chosen once; "+usageLine)
				return start.CodeBlocked
			}
			action = arg
			actionSeen = true
		default:
			_, _ = fmt.Fprintf(stderr, "odachi: I do not understand %q; %s\n", arg, usageLine)
			return start.CodeBlocked
		}
	}

	result := reviewapp.Mode(reviewapp.ModeOptions{Dir: dir, Action: action}, disk(dir), reviewModeCodec{})
	return reportReview(result, asJSON, stdout, stderr)
}

// withoutEmptyLens is what makes `odachi review --lens --show` work: the flag
// package would read `--show` as the value of `--lens`, and a lens with no value
// means "the lenses the evidence asks for". Only the bare flag is rewritten, so
// `--lens risk` is untouched.
func withoutEmptyLens(args []string) []string {
	normalized := make([]string, 0, len(args))
	for i, arg := range args {
		if arg == "-lens" || arg == "--lens" {
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "-") {
				normalized = append(normalized, arg+"=")
				continue
			}
		}
		normalized = append(normalized, arg)
	}
	return normalized
}

// runUndo parses the flags, wires the Files adapter and reports the result.
func runUndo(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi undo", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		opts   undo.Options
		asJSON bool
	)

	flags.BoolVar(&opts.List, "list", false, "what can be undone, with its date")
	flags.BoolVar(&opts.Collect, "collect", false, "move old backups into the clone's store")
	flags.StringVar(&opts.File, "file", "", "only that artifact: brief | profile | fence | task")
	flags.StringVar(&opts.Artifact, "artifact", "", "the one document to restore: the path --list prints, or its file name")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi undo -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi undo only takes flags (run odachi undo -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	// A folder that is not a git repository has no store, and undo still works
	// there: start creates a project without a repository and saves its versions
	// beside the artifacts, and undo reads exactly those.
	opts.Dir = dir
	opts.Store = storeRoot(dir)
	return reportUndo(undo.Run(opts, disk(dir), &osLock{}), asJSON, stdout, stderr)
}

// runClean parses the flags, resolves the clone's store and reports what it
// accumulated. The report is the verb: it reads, names and measures, and writes
// nothing.
func runClean(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi clean", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		opts   clean.Options
		asJSON bool
	)

	flags.BoolVar(&opts.Apply, "apply", false, "remove what the report names, keeping the declared lifetimes")
	flags.BoolVar(&opts.Legacy, "legacy", false, "with --apply, also remove the notes an older agent left in the git directory")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi clean -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi clean only takes flags (run odachi clean -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	opts.Dir = dir
	opts.Store = storeRoot(dir)
	limits, from, problem := cleanLimits(dir)
	if problem != "" {
		_, _ = fmt.Fprintln(stderr, "odachi: "+problem)
		return start.CodeBlocked
	}
	opts.KeepVerdicts = limits.KeepVerdicts
	opts.KeepPrompts = limits.KeepPrompts
	opts.LimitsFrom = from
	return reportClean(clean.Run(opts, disk(dir), &osLock{}), asJSON, stdout, stderr)
}

// reportClean prints the report: the map a human reads, or the same map as JSON
// for a machine.
func reportClean(result clean.Result, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		payload := struct {
			Code    int           `json:"code"`
			Message string        `json:"message"`
			Lines   []string      `json:"lines"`
			Report  *clean.Report `json:"report,omitempty"`
		}{Code: result.Code, Message: result.Message, Lines: result.Lines}
		if result.Code == clean.CodeOK {
			report := result.Report
			payload.Report = &report
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+oneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}
	return reportOutcome(outcome{Code: result.Code, Message: result.Message, Lines: result.Lines}, false, stdout, stderr)
}

// runStore parses the two words of `odachi store` and dispatches the one action
// that exists. The action is a word and not a flag, like `review mode`.
func runStore(dir string, args []string, stdout, stderr io.Writer) int {
	const usageLine = "usage: odachi store move [--dry-run] [--json]"

	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: store needs an action: "+usageLine)
		return start.CodeBlocked
	}
	if args[0] != "move" {
		_, _ = fmt.Fprintf(stderr, "odachi: store %s is not an action; %s\n", args[0], usageLine)
		return start.CodeBlocked
	}

	dryRun := false
	asJSON := false
	for _, arg := range args[1:] {
		switch arg {
		case "--dry-run":
			dryRun = true
		case "--json":
			asJSON = true
		case "-h", "--help":
			_, _ = fmt.Fprintln(stdout, usageLine)
			return start.CodeOK
		default:
			_, _ = fmt.Fprintf(stderr, "odachi: %s is not a flag of store move; %s\n", arg, usageLine)
			return start.CodeBlocked
		}
	}

	storeRoot, err := store.Root(dir, gitRepo{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error())+"; odachi store move needs the clone's store, so run it inside a git repository")
		return start.CodeBlocked
	}

	result := storemove.Run(storemove.Options{Dir: dir, Store: storeRoot, DryRun: dryRun}, disk(dir), &osLock{})
	if asJSON {
		return reportStoreMoveJSON(result, stdout, stderr)
	}
	for _, line := range result.Lines {
		_, _ = fmt.Fprintln(stdout, line)
	}
	if result.Code != storemove.CodeOK {
		_, _ = fmt.Fprintln(stderr, "odachi: "+result.Message)
	}
	return result.Code
}

// reportStoreMoveJSON prints the migration as one object.
func reportStoreMoveJSON(result storemove.Result, stdout, stderr io.Writer) int {
	files := result.Files
	if files == nil {
		files = []string{}
	}
	payload := struct {
		Code    int      `json:"code"`
		Message string   `json:"message"`
		Lines   []string `json:"lines,omitempty"`
		Files   []string `json:"files"`
	}{Code: result.Code, Message: result.Message, Lines: result.Lines, Files: files}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	_, _ = fmt.Fprintln(stdout, string(data))
	return result.Code
}

// reportCheck prints the gate's verdict. A ready run is silent under --quiet,
// because the commit-msg hook runs it on every commit; a blocked run always
// says what blocks and which command unblocks it.
func reportCheck(result check.Result, profileName string, quiet, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		files := result.Files
		if files == nil {
			files = []string{}
		}
		payload := struct {
			Code    int      `json:"code"`
			Reason  string   `json:"reason"`
			Message string   `json:"message"`
			Next    string   `json:"next,omitempty"`
			Lines   []string `json:"lines,omitempty"`
			Proof   string   `json:"proof,omitempty"`
			Files   []string `json:"files"`
		}{
			Code:    result.Code,
			Reason:  result.Reason,
			Message: result.Message,
			Next:    result.Next,
			Lines:   result.Lines,
			Proof:   result.Proof,
			Files:   files,
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+oneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}

	if result.Code == start.CodeOK && quiet {
		// A ready run is silent for the hook, except for what the run has to say and
		// did not stop: a reminder nobody reads is not a reminder.
		if result.Note != "" {
			note := voiceLine(profileName, result.Note)
			_, _ = fmt.Fprintln(stderr, "odachi: "+note)
		}
		return result.Code
	}

	lines := result.Lines
	if len(lines) == 0 {
		lines = []string{result.Message}
	}
	lines = voiceLines(profileName, lines)

	out := stdout
	if result.Code != start.CodeOK {
		out = stderr
	}
	for i, line := range lines {
		if i == 0 && result.Code != start.CodeOK {
			line = "odachi: " + line
		}
		_, _ = fmt.Fprintln(out, line)
	}
	return result.Code
}

// reportReview prints the review. The prompt is the deliverable of the bare form,
// so it is printed as one block exactly as the reviewer will read it; a failed
// review prints the command's own output, because that is the diagnosis.
func reportReview(result reviewapp.Result, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		files := result.Files
		if files == nil {
			files = []string{}
		}
		payload := struct {
			Code       int                   `json:"code"`
			Message    string                `json:"message"`
			Lines      []string              `json:"lines,omitempty"`
			Prompt     string                `json:"prompt,omitempty"`
			Output     string                `json:"output,omitempty"`
			Verdict    *domainreview.Verdict `json:"verdict,omitempty"`
			Lenses     []string              `json:"lenses,omitempty"`
			Refutation any                   `json:"refutation,omitempty"`
			Files      []string              `json:"files"`
		}{
			Code:       result.Code,
			Message:    result.Message,
			Lines:      result.Lines,
			Prompt:     result.Prompt,
			Output:     result.Output,
			Verdict:    result.Verdict,
			Lenses:     result.Lenses,
			Refutation: result.Refutation,
			Files:      files,
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+oneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}

	if result.Prompt != "" {
		// The store copy is the one an agent hands to a reviewer; stdout stays the
		// prompt alone, because a pipe into a reviewer must carry nothing else.
		// The run's own notices — a takeover line, the prompt's size — go to
		// stderr, so the early return does not drop them.
		for _, line := range result.Lines {
			_, _ = fmt.Fprintln(stderr, "odachi: "+line)
		}
		for _, file := range result.Files {
			_, _ = fmt.Fprintln(stderr, "odachi: the prompt is also at "+file)
		}
		_, _ = fmt.Fprint(stdout, result.Prompt)
		if !strings.HasSuffix(result.Prompt, "\n") {
			_, _ = fmt.Fprintln(stdout)
		}
		return result.Code
	}

	if result.Code == start.CodeOK {
		for _, line := range result.Lines {
			_, _ = fmt.Fprintln(stdout, line)
		}
		if len(result.Lines) == 0 {
			_, _ = fmt.Fprintln(stdout, result.Message)
		}
		return result.Code
	}

	_, _ = fmt.Fprintln(stderr, "odachi: "+result.Message)
	if len(result.Lines) > 1 {
		for _, line := range result.Lines[1:] {
			_, _ = fmt.Fprintln(stderr, line)
		}
	}
	if result.Output != "" {
		_, _ = fmt.Fprint(stderr, result.Output)
		if !strings.HasSuffix(result.Output, "\n") {
			_, _ = fmt.Fprintln(stderr)
		}
	}
	return result.Code
}

// modelFlag collects the repeatable --model values. The flag names one client
// per occurrence (`--model opencode=<id>`), and the app owns the grammar: this
// type only remembers what was typed.
type modelFlag []string

func (m *modelFlag) String() string { return strings.Join(*m, ",") }

func (m *modelFlag) Set(value string) error {
	*m = append(*m, value)
	return nil
}

// runInit parses the flags and wires the Files adapter.
func runInit(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		asJSON      bool
		skillsScope string
		agents      string
		models      modelFlag
		global      bool
	)
	flags.BoolVar(&asJSON, "json", false, "machine output")
	flags.StringVar(&skillsScope, "skills", "", "where to install the skills: home | project (default: the stored choice, the copy already here, or home)")
	flags.StringVar(&agents, "agents", "", "which clients receive the home door: opencode | claude | both")
	flags.Var(&models, "model", "client=model (repeatable): the model opencode or claude reads")
	// --global was the only way to install the door until 0242 and it is now what
	// every run does. It stays accepted, and hidden from the help, so a script
	// written for an older version keeps working; a flag that cannot change the
	// outcome is not offered as a choice.
	flags.BoolVar(&global, "global", false, "the default since 0242: init always installs the home door; kept so an older script does not break")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi init -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi init only takes flags (run odachi init -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	if skillsScope != "" {
		if _, err := persona.NormalizeSkills(skillsScope); err != nil {
			_, _ = fmt.Fprintf(stderr, "odachi: --skills has to be \"project\" or \"home\", not %q; project leaves the skills in the project, home leaves them in ~/.agents/skills\n", skillsScope)
			return start.CodeBlocked
		}
		skillsScope = strings.ToLower(strings.TrimSpace(skillsScope))
	}
	if strings.TrimSpace(agents) != "" {
		if _, err := persona.NormalizeSelection(agents); err != nil {
			_, _ = fmt.Fprintf(stderr, "odachi: %s; use opencode, claude or both\n", oneLine(err.Error()))
			return start.CodeBlocked
		}
	}
	selectedModels, err := initapp.ParseModels(models)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}

	created, err := ensureHistory(dir)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+err.Error())
		return start.CodeBlocked
	}
	// A repository that already has a commit is a project that already lives, and
	// adopting odachi there is a different job from starting one: the CLI reads
	// that fact and the app decides the footprint. A folder whose history this run
	// just created is not that case, and neither is a repository git cannot read:
	// that one is a refusal, because the answer would install a footprint nobody
	// chose.
	existing, err := repositoryLives(dir, created)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+err.Error())
		return start.CodeBlocked
	}

	// Since 0242 init always installs the door in the home: an agent lives only
	// there, and the project keeps the rules, the plan and the hook. A machine
	// that says it may not be touched cannot run the job, so the refusal names the
	// variable instead of writing half of it.
	if os.Getenv("ODACHI_NO_SETUP") != "" {
		_, _ = fmt.Fprintln(stderr, "odachi: ODACHI_NO_SETUP=1 is set: init writes the door in the home and the home is not touched; unset the variable to run init")
		return start.CodeBlocked
	}

	result := initapp.Run(initapp.Options{
		Dir:            dir,
		Exe:            hookExe(),
		PathMissing:    pathMissing(),
		Profiles:       writtenProfile{},
		Agents:         agents,
		Models:         selectedModels,
		AgentSelection: agentSelection{},
		Home:           osHome{},
		Global:         true,
		Review:         reviewDefault{},
		Skills:         skillsScope,
		Existing:       existing,
	}, disk(dir), &initSkills{dir: dir, verb: "odachi init"})
	if created {
		line := "project history: I created it in this folder (git init); it is what lets me prove that a proof belongs to this state of the code"
		result.Lines = append([]string{line}, result.Lines...)
	}
	if len(result.Files) > 0 || created {
		result.Files = append([]string{".git/"}, result.Files...)
	}

	// init prints its own block, so the voice is picked here rather than in
	// reportOutcome. The profile in force decides the language, never the files
	// this run wrote (0359).
	voice := voiceProfileName(dir, "odachi init")
	return reportInit(result, voice, asJSON, stdout, stderr)
}

// runSetup parses the flags and installs the global half. It takes no directory:
// the point is that the folder the human is in is not touched. The installer
// runs it after copying the binary, so the first conversation already has an
// agent that knows the verbs.
func runSetup(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi setup", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		agents string
		models modelFlag
		asJSON bool
		dryRun bool
	)
	flags.StringVar(&agents, "agents", "", "opencode | claude | both (default: the clients installed in the home)")
	flags.Var(&models, "model", "client=model (repeatable): the model opencode or claude reads")
	flags.BoolVar(&dryRun, "dry-run", false, "report every file this run would write, and write none")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi setup -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi setup only takes flags (run odachi setup -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	selectedModels, err := initapp.ParseModels(models)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}

	if os.Getenv("ODACHI_NO_SETUP") != "" {
		_, _ = fmt.Fprintln(stderr, "odachi: ODACHI_NO_SETUP=1 is set: this machine's home is not touched; unset it to run setup")
		return start.CodeBlocked
	}

	result := initapp.RunSetup(initapp.Options{
		Profiles: writtenProfile{},
		Agents:   agents,
		Models:   selectedModels,
		Home:     osHome{},
		DryRun:   dryRun,
	}, setupFiles(dryRun), &initSkills{dir: ".", verb: "odachi setup"})
	// setup is a different verb; only init, start and level are translated (0359).
	return reportInit(result, "", asJSON, stdout, stderr)
}

// setupFiles is the disk the machine refresh reads through. A rehearsal gets a
// port that answers every question from the real disk and swallows every write:
// the run compares the bytes it would write and reports them, and not one byte
// moves. It lives in the CLI because it is a decision about this verb; the app
// only learns, through the report, that it was a rehearsal.
func setupFiles(dryRun bool) initapp.Files {
	if !dryRun {
		return osFiles{}
	}
	return &dryRunFiles{real: osFiles{}}
}

// dryRunFiles is the rehearsal's disk: reads are real, writes are recorded and
// dropped. Backup is recorded too, because a run that would rewrite a file also
// would copy it first, and the report should not claim a backup nobody took.
type dryRunFiles struct {
	real osFiles
}

func (f *dryRunFiles) Exists(path string) (bool, error) { return f.real.Exists(path) }
func (f *dryRunFiles) Read(path string) ([]byte, error) { return f.real.Read(path) }
func (f *dryRunFiles) Write(string, []byte) error       { return nil }
func (f *dryRunFiles) Backup(path string) (string, error) {
	return path + ".bak", nil
}
func (f *dryRunFiles) MakeExecutable(string) error { return nil }
func (f *dryRunFiles) Remove(string) error         { return nil }

// initSkills is the join between `odachi init` and `odachi pack`. init decides
// where the skills go — the project's cross-client directory, or the human's home
// when the scope says one copy per machine — and pack owns how a skill is
// installed: the destination table, the backup before a differing file, the
// identical bytes skipped.
//
// The join lives here, in the CLI, and not in internal/app/init importing
// internal/app/pack: the CLI is the only layer that already wires pack's payload
// and its two adapters, and an app that imports another app would inherit its
// error strings and its destination table for a job that is not its own.
type initSkills struct {
	dir string
	// verb is the command this run is: the refusal names it, because a failed
	// `setup` that says `init` sends the human to a command this run already did.
	verb string
}

// Install writes the skills job the scope asks for and turns what pack reports
// into the lines a human reads. Project scope keeps the old two destinations: the
// curriculum in the project and bootstrap in the home. Home scope puts the whole
// payload in the home; it never deletes a project copy an earlier run left.
func (s initSkills) Install(scope string, dryRun bool) initapp.SkillReport {
	// A binary that does not carry its own payload is a failed install for every
	// scope: there is nothing to put in the project and nothing in the machine, so
	// the run did not do its job. It is not a destination left pending.
	if _, ok := bundledskills.Bootstrap(); !ok {
		return initapp.SkillReport{
			Blocked: "this binary does not carry the " + bundledskills.BootstrapName + " skill: it is an incomplete installation; download odachi again",
			Next:    s.verb,
			Fatal:   true,
		}
	}

	if scope == persona.SkillsHome {
		all, err := bundledskills.All()
		if err != nil {
			return initapp.SkillReport{Blocked: oneLine(err.Error()) + "; download odachi again", Next: s.verb, Fatal: true}
		}
		home := pack.Run(pack.Options{Agents: agent.Standard, Scope: string(agent.ScopeHome), Dir: s.dir, Skills: payload(all), DryRun: dryRun}, disk(s.dir), osHome{})
		report := s.report(scope, scopedResult{scope: string(agent.ScopeHome), result: home})
		if standard, err := agent.Resolve(agent.Standard); err == nil {
			exists, err := (osFiles{}).Exists(filepath.Join(s.dir, filepath.FromSlash(standard.Dest)))
			if err == nil && exists {
				report.Notice = append(report.Notice, standard.Display()+": it already had a copy from an earlier init; I did not touch it: now the skills live in "+standard.In(agent.ScopeHome).Display())
			}
		}
		return report
	}

	curriculum, err := bundledskills.Curriculum()
	if err != nil {
		return initapp.SkillReport{Blocked: oneLine(err.Error()) + "; download odachi again", Next: s.verb, Fatal: true}
	}
	bootstrap, _ := bundledskills.Bootstrap()

	// The project gets the craft, in the cross-client location every client
	// reads. The home gets the one skill that teaches how to arrive, because
	// before a project exists the home is the only place a skill can live.
	project := pack.Run(pack.Options{Agents: agent.Standard, Dir: s.dir, Skills: payload(curriculum), DryRun: dryRun}, disk(s.dir), osHome{})
	home := pack.Run(pack.Options{Agents: agent.Standard, Scope: string(agent.ScopeHome), Dir: s.dir, Skills: payload([]bundledskills.Skill{bootstrap}), DryRun: dryRun}, disk(s.dir), osHome{})
	return s.report(scope,
		scopedResult{scope: string(agent.ScopeProject), result: project},
		scopedResult{scope: string(agent.ScopeHome), result: home},
	)
}

// scopedResult is one pack run and the scope it was asked for. The scope decides
// whether a failure there leaves the project without the craft.
type scopedResult struct {
	scope  string
	result pack.Result
}

// report turns the pack results into one SkillReport. It is shared by the two
// scopes so the failure sentences and the fatal rule cannot drift.
func (s initSkills) report(scope string, results ...scopedResult) initapp.SkillReport {
	report := initapp.SkillReport{}
	for _, scoped := range results {
		result := scoped.result
		for _, dest := range result.Dests {
			report.Dests = append(report.Dests, initapp.SkillDest{
				Label:     dest.Dest,
				Installed: dest.Installed,
				Replaced:  dest.BackedUp,
				Written:   dest.Written,
				Unchanged: dest.Unchanged,
				Files:     dest.Files,
			})
		}
		if result.Code == pack.CodeOK || report.Blocked != "" {
			continue
		}
		report.Blocked = blockedSkills(result, s.verb)
		report.Next = s.verb
		// The rule is the scope the run chose, not the folder that failed: a
		// destination that failed for the scope this project asked for leaves it
		// without the craft -the project's own copy, or the machine that is now
		// the only place it lives. Any other destination is pending.
		report.Fatal = scoped.scope == scope
	}
	report.Notice = append(report.Notice, s.otherProjectCopy()...)
	return report
}

// otherProjectCopy acknowledges a second project location: somebody who ran
// `pack --agents opencode` before init has the curriculum in that client's native
// directory too. init writes one project location and never deletes, so it says
// the other copy is there instead of pretending it is not.
func (s initSkills) otherProjectCopy() []string {
	files := osFiles{}
	standard, err := agent.Resolve(agent.Standard)
	if err != nil {
		return nil
	}
	lines := []string{}
	for _, a := range agent.Supported() {
		if a.Scope != agent.ScopeProject {
			continue
		}
		exists, err := files.Exists(filepath.Join(s.dir, filepath.FromSlash(a.Dest)))
		if err != nil || !exists {
			continue
		}
		lines = append(lines, a.Display()+": it already has a copy of the skills (odachi pack --agents "+a.Name+" put it there); I do not touch it: the project one is "+standard.Display())
	}
	return lines
}

// blockedSkills is the sentence for a destination that could not be written:
// the file, the reason the adapter gave, and the command that retries it -the
// verb that ran, because a failed `setup` that says `init` sends the human to a
// command this run already did.
func blockedSkills(result pack.Result, verb string) string {
	for _, dest := range result.Dests {
		if dest.Failure == nil {
			continue
		}
		return "could not write " + dest.Failure.Path + ": " + dest.Failure.Reason + "; check the permissions and run " + verb + " again"
	}
	return oneLine(result.Message)
}

// payload converts the embedded skills into the shape pack installs: the folder
// travels whole, so a reference the SKILL.md links to is never left behind.
func payload(skills []bundledskills.Skill) []pack.Skill {
	out := make([]pack.Skill, 0, len(skills))
	for _, s := range skills {
		files := make([]pack.File, 0, len(s.Files))
		for _, file := range s.Files {
			files = append(files, pack.File{Path: file.Path, Content: file.Content})
		}
		out = append(out, pack.Skill{Name: s.Name, Files: files})
	}
	return out
}

// voiceProfileName asks the one resolver which profile is in force without
// changing any domain input. A run that cannot resolve has no voice, and keeps
// the English bytes it would have printed before this feature (0359).
func voiceProfileName(dir, verb string) string {
	loaded, code, _ := currentProfile(dir, verb, false)
	if code != start.CodeOK || loaded == nil {
		return ""
	}
	return loaded.Name
}

// reportInit prints what init did. Unlike the other verbs it always prints its
// block on a block, because the block contains the three lines the human has to
// paste into a hook odachi did not write.
func reportInit(result initapp.Result, profileName string, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		files := result.Files
		if files == nil {
			files = []string{}
		}
		skills := make([]initSkillDest, 0, len(result.SkillDests))
		for _, dest := range result.SkillDests {
			destFiles := dest.Files
			if destFiles == nil {
				destFiles = []string{}
			}
			skills = append(skills, initSkillDest{
				Dest:      dest.Label,
				Installed: dest.Installed,
				Replaced:  dest.Replaced,
				Unchanged: dest.Unchanged,
				Files:     destFiles,
			})
		}
		personas := make([]initPersonaDest, 0, len(result.PersonaDests))
		for _, dest := range result.PersonaDests {
			destFiles := dest.Files
			if destFiles == nil {
				destFiles = []string{}
			}
			personas = append(personas, initPersonaDest{
				Client:    dest.Client,
				Scope:     dest.Scope,
				Dir:       dest.Dir,
				Written:   dest.Written,
				Unchanged: dest.Kept,
				Files:     destFiles,
			})
		}
		payload := struct {
			Code     int               `json:"code"`
			Message  string            `json:"message"`
			Next     string            `json:"next,omitempty"`
			Lines    []string          `json:"lines,omitempty"`
			Files    []string          `json:"files"`
			Skills   []initSkillDest   `json:"skills"`
			Personas []initPersonaDest `json:"personas"`
			DryRun   bool              `json:"dry_run,omitempty"`
		}{
			Code:     result.Code,
			Message:  result.Message,
			Next:     result.Next,
			Lines:    result.Lines,
			Files:    files,
			Skills:   skills,
			Personas: personas,
			DryRun:   result.DryRun,
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+oneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}

	lines := result.Lines
	if len(lines) == 0 {
		lines = []string{result.Message}
	}

	out := stdout
	if result.Code != start.CodeOK {
		out = stderr
	}
	for i, line := range voiceLines(profileName, lines) {
		if i == 0 && result.Code != start.CodeOK {
			line = "odachi: " + line
		}
		_, _ = fmt.Fprintln(out, line)
	}
	return result.Code
}

// initSkillDest is one row of the machine report: the same destination a human
// reads on the same run, with what it got.
type initSkillDest struct {
	Dest      string   `json:"dest"`
	Installed int      `json:"installed"`
	Replaced  int      `json:"replaced,omitempty"`
	Unchanged int      `json:"unchanged"`
	Files     []string `json:"files"`
}

// initPersonaDest is one client's native agent in the same report: which client,
// which scope, where it reads agents from, what this run did there, and the file
// it owns. Project and home are two rows because they are two files with two
// jobs: the mirror obeys the project, the door works in any folder.
type initPersonaDest struct {
	Client    string   `json:"client"`
	Scope     string   `json:"scope"`
	Dir       string   `json:"dir"`
	Written   int      `json:"written"`
	Unchanged int      `json:"unchanged"`
	Files     []string `json:"files"`
}

// outcome is what every verb hands the printer: one line for a human, or JSON
// for a machine. start, ask, level and summary all return this shape.
type outcome struct {
	Code    int
	Message string
	Lines   []string
	Profile string
	Task    string
	Files   []string
	// Voice is the profile in force at the printing boundary. It has no JSON
	// tag and never reaches the payload: it only picks the human language for
	// start and level (0359).
	Voice string
}

// report prints the result of `odachi start`.
func report(result start.Result, profileName string, asJSON bool, stdout, stderr io.Writer) int {
	return reportOutcome(outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Profile: result.Profile,
		Task:    result.Task,
		Files:   result.Files,
		Voice:   profileName,
	}, asJSON, stdout, stderr)
}

// reportAsk prints the result of `odachi ask`.
func reportAsk(result ask.Result, asJSON bool, stdout, stderr io.Writer) int {
	return reportOutcome(outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Task:    result.Task,
		Files:   result.Files,
	}, asJSON, stdout, stderr)
}

// reportPlan prints the result of `odachi plan`.
func reportPlan(result plan.Result, asJSON bool, stdout, stderr io.Writer) int {
	return reportOutcome(outcome{
		Code:    result.Code,
		Message: result.Message,
		Task:    result.Task,
		Files:   result.Files,
	}, asJSON, stdout, stderr)
}

// reportLevel prints the result of `odachi level`.
func reportLevel(result level.Result, profileName string, asJSON bool, stdout, stderr io.Writer) int {
	return reportOutcome(outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Profile: result.Profile,
		Task:    result.Task,
		Files:   result.Files,
		Voice:   profileName,
	}, asJSON, stdout, stderr)
}

// reportSummary prints the result of `odachi summary`.
func reportSummary(result summary.Result, asJSON bool, stdout, stderr io.Writer) int {
	return reportOutcome(outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Task:    result.Task,
		Files:   result.Files,
	}, asJSON, stdout, stderr)
}

// reportUndo prints the result of `odachi undo`.
func reportUndo(result undo.Result, asJSON bool, stdout, stderr io.Writer) int {
	return reportOutcome(outcome{
		Code:    result.Code,
		Message: result.Message,
		Lines:   result.Lines,
		Files:   result.Files,
	}, asJSON, stdout, stderr)
}

// reportOutcome prints the result and returns the exit code. Machine output is
// JSON; human output is the block the verb built, on stderr when the run is
// blocked.
func reportOutcome(o outcome, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		files := o.Files
		if files == nil {
			files = []string{}
		}
		payload := struct {
			Code    int      `json:"code"`
			Message string   `json:"message"`
			Lines   []string `json:"lines,omitempty"`
			Profile string   `json:"profile,omitempty"`
			Task    string   `json:"task,omitempty"`
			Files   []string `json:"files"`
		}{
			Code:    o.Code,
			Message: o.Message,
			Lines:   o.Lines,
			Profile: o.Profile,
			Task:    o.Task,
			Files:   files,
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+oneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return o.Code
	}

	if o.Code == start.CodeOK {
		for _, line := range voiceLines(o.Voice, humanLines(o)) {
			_, _ = fmt.Fprintln(stdout, line)
		}
		return o.Code
	}
	_, _ = fmt.Fprintln(stderr, "odachi: "+voiceLine(o.Voice, o.Message))
	return o.Code
}

// humanLines is the block a human reads: whatever the verb listed, or the one
// line it reported when the verb has no block.
func humanLines(o outcome) []string {
	if len(o.Lines) > 0 {
		return o.Lines
	}
	return []string{o.Message}
}

// usage is the help a human reads with `odachi start -h`.
func usage(out io.Writer) {
	_, _ = fmt.Fprint(out, `odachi · two hands: you decide, the agent builds

usage:
  odachi                      the same as odachi start
`)
	// One table owns the list; the bare-invocation line above is a description,
	// not a verb, and stays outside it (0360).
	for _, v := range verbCatalog {
		for _, line := range v.usage {
			_, _ = fmt.Fprintln(out, line)
		}
	}
	_, _ = fmt.Fprint(out, `
the version:
  --version       prints "odachi <version>" and exits 0 (a build without ldflags says dev)

check flags:
  --run s         run the command and write this tree's proof
  --proof path    use a proof that is already written (agents and CI)
  --message path  the message file a commit-msg hook was handed: judge the change
                  before it is a commit, and defer the proof to the tree it carries
  --base ref      what to compare the fence against (default HEAD; empty: against nothing)
  --fence-from ref  read the fence from this git ref instead of the worktree (CI: the base branch)
  --ci            judge the tree the way CI does: the fence and the base come from the
                  remote's default branch, so a policy that lands before the feature is
                  verified before a push; it takes no --base or --fence-from beside it
  --timeout n     seconds --run may take (default 900)
  --quiet         prints nothing when ready except the reminder the hook must read
  --require-review  requires a valid verdict and, for a named Risk, independent
                  verification at a non-passive close (default: the project mode)
  --no-review     bypasses the review and verification gate for this one run
                 (CI: no clone store and no model calls)
  --json          machine output

review flags:
  --exec s        run this command with the prompt on stdin (and {prompt} as the path to that
                  same file) and save the verdict it answers; a command that names
                  {verdict} writes its answer in that file and stdout is diagnosis
  --model s       model that replaces {model} in --exec (default: the session's, or
                  ODACHI_MODEL)
  --attach path   save a verdict or a refutation that is already written (agent or human)
  --show          which verdict exists for this tree, or that there is none
  --all           every verdict the clone's store holds, newest first: the tree a
                  correction is named after comes from here
  --since tree    correct the verdict for that tree: the prompt is only what moved since
                  those bytes, and the stored verdict carries its rows
  --lens s        explicit lens: risk | readability | reliability | resilience | all
  --runs n        how many draws each lens answers: n calls per lens filed as one
                  verdict, 1 to 10 (default 1); a later run pays only the draws missing
  --timeout n     seconds one reviewer answer may take (default 600): name it for a diff
                  larger than the default
  --refute path   print the refuter's prompt for that verdict
  --base ref      what to compare the candidate against (default HEAD; empty: against nothing)
  --json          machine output

review mode:
  odachi review mode status   whether the project requires review at a non-passive close
  odachi review mode on       a non-passive close requires a valid verdict; a named Risk requires independent verification
  odachi review mode off      review and verification are optional, even when the hook runs check
  the mode lives in odd/review.toml; --require-review forces it and --no-review bypasses one run

review checks:
  odachi review checks           what odd/review.toml declares, and whether this clone agreed
  odachi review checks approve   this clone agrees to run those exact commands: the record
                                 lives in the store, so a cloned repository runs nothing
                                 until the person who cloned it says so

verify flags:
  --exec s        run this command with the prompt on stdin (and {prompt} as a path to it)
                  and store the record it answers under the tree this worktree is; without
                  it the verb prints the prompt and runs nobody
  --model id      the model that replaces {model} in --exec (default: the verify key in
                  odd/review.toml, then the model of the session odachi runs in)
  --feature N     the feature number whose words the verifier reads (default: the newest),
                  for the close that lands after a newer feature opened
  --timeout n     seconds the verifier may take (default 1800)

plan flags:
  --req R<n>      requirement the new step is tied to
  --route s       who runs the new step: inline (the parent) | delegated (another
                  agent); a step with no route is not declared, never assumed inline
  --agent s       agent that runs a delegated step; an inline step has none
  --skill s       skill a delegated step owes (repeatable); the plan records it
                  and odachi delegate resolves it to the exact path
  --done T<n>     step that is marked done
  --commit sha    commit that closed the step (goes with --done; its tree is recorded when git can read it)
  --json          machine output

undo flags:
  --list          what can be undone, with its date
  --collect       move old backups into the clone's store; it deletes no version
  --file s        only that artifact: brief | profile | fence | task
  --artifact s    the one document to restore: the path --list prints, or its
                  file name; it is the way out of a project with several tasks
  --json          machine output

clean flags:
  (no flags)      what this clone accumulated, who owns each class and what it
                  would do; it reads and removes nothing
  --apply         remove what the report names, keeping the declared lifetimes:
                  the newest 10 review records, the newest 5 versions of each
                  file, and it empties the scratch folder
  --legacy        with --apply, also remove the notes an older agent left in .git/
  --json          machine output, with the same map as data

skills flags:
  --check         validate each skill and SKILLS.md; exits 1 when something does not comply
  --write         regenerate SKILLS.md from the frontmatter
  --resolve s     the skills a step of the current feature would receive, with their
                  exact path and whether they come from the project or the home
  --json          machine output

pack flags:
  --agents s      only these agents, comma-separated (default: the detected ones);
                  standard is the folder every client reads (.agents/skills)
  --scope s       project | home: the same agent, in the other root (default: the one in the table)
  --dest path     install everything in this folder: absolute, or relative to the project
  --dry-run       what it would do, without writing anything
  --json          machine output

bench flags:
  --journeys s    only these journeys, comma-separated
  --binary path   the binary each journey runs (default: the one that is running)
  --json          machine output

init flags:
  --skills s      project | home: the project carries the craft skills; home leaves all of
                  them in ~/.agents/skills and writes no copy in the project. Without the
                  flag a plain init keeps the choice the store recorded, and a project that
                  never chose keeps project
  --agents s      opencode | claude | both (default both): which clients receive the native
                  agent and the home door; the choice stays in the clone's store
                  and does not delete the files another client already has
  --model s       <client>=<model>, repeatable: opencode and claude are the clients.
                  The value goes where that client reads it -the root "model" of
                  ~/.config/opencode/opencode.json (or an existing .jsonc) and
                  ~/.claude/settings.json- which is the file the tui writes too.
                  A different value is replaced in place; every other byte stays.
  --global        install the home door: the agent that shows up in any folder,
                  not only in this project, and make it OpenCode's default agent.
                  It is opt-in: without the flag nothing is written
                  to your home, because the selector of any folder is yours.
                  A global install leaves the project's agent files alone -the
                  door and its subagents in the home are the ones that run, and the
                  project keeps only the rules and the plan, the choice stored in
                  agents.toml. A plain init is the run that writes a project's own
  --json          machine output, with the destinations of the skills and of the agent

adopting odachi in a repository that already lives: a project with a commit and no copy of the
craft at .agents/skills gets the minimal footprint -AGENTS.md, .gitignore and the hook here, the
craft refreshed in the machine (~/.agents/skills) and no project agent, and the run says so.
--skills project and --agents put the copies back in the project and are stored; a plain init
afterwards honours them, and naming a client does not decide where the craft goes. A project that
already carries that copy keeps it (a bare .agents/ is not it: that folder belongs to other tools
too), and a folder with no history still gets the full install.

role: a role's skill goes to the folder every client reads, in the scope the project has:
  ./.agents/skills in a project that carries its craft, ~/.agents/skills in one that keeps it in
  the machine. The role never decides the scope -the store and the adoption do, and a project
  that never ran init keeps the project copy- so a role cannot hand the next init a folder it
  wrote itself.

setup flags:
  odachi setup    the global half only, from any folder: the bootstrap skill in
                  ~/.agents/skills, the door for the clients found in the home,
                  and OpenCode's default agent. It writes nothing here. The
                  installer runs it, so the user only installs odachi and talks.
                  After an upgrade it is the one command that refreshes the
                  machine: run it twice and the second run changes nothing.
  --agents s      opencode | claude | both (default: the clients installed in the home)
  --model s       <client>=<model>, repeatable: opencode and claude are the clients.
                  The value goes where that client reads it -the root "model" of
                  ~/.config/opencode/opencode.json (or an existing .jsonc) and
                  ~/.claude/settings.json, which is created when missing.
  --dry-run       report every file this run would write, and write none: the
                  rehearsal names each destination, says "would write", and leaves
                  the bytes exactly as they were
  --json          machine output

what init leaves written, in one command (~/.agents/skills is the default; --skills project puts the craft here):
  AGENTS.md              the rules block the agent reads, with the voice at the end
  .gitignore             /proof/, /.odachi/reviews/ and *.bak-* do not dirty the tree
  .git/hooks/commit-msg  no commit without odachi check --message green
  .agents/skills         with --skills project: this project's own copy of the craft
  ~/.agents/skills       the default: one copy of the craft per machine

no command writes an agent file in the project: the agent is the door in the home.

the home door -the agent that shows up in any folder- is opt-in: an init without
--global does not write it. With --global it goes to ~/.config/opencode/agents and
~/.claude/output-styles, one per chosen client, with the subagents it invokes
next to it, and OpenCode gets default_agent
in ~/.config/opencode/opencode.json (or the .jsonc that already exists) unless a
default you picked is already there.

with --agents opencode nothing is written to .claude, and with --agents claude nothing is
written to .opencode; the files of a client that is already installed are not deleted. The choice
is kept in the clone's store and a later init preserves it; without the file, the default
is still both.

with --skills home, all the skills go to ~/.agents/skills and the project gets no copy;
if it already had .agents/skills from an earlier init, it is not deleted: it is reported.
The flag is a decision and not a one-time order: it is kept in the clone's store, and a
later plain init answers the same way until --skills names the other value.

the odachi-worker and odachi-verify subagents are invoked by the agent, they are not chosen with
a key. The parent hands them the task doc, the step, the surfaces, the commands and
the skill paths; they come back with evidence and ≤2k tokens, and they do not commit.

the voice —how the agent talks to you— is the last section of the block, and the binary
writes it: novato when there is no odd/profile.toml yet, otherwise the one of the profile
it names. The native agent has two copies per chosen client: the project
mirror, with the same rules and the same voice, and the home door, which shows up
in any folder and reads the project block when it exists; when it does not exist, it guides you to start with
odachi init and odachi start. odachi level --to <profile> changes the profile, that
section and the project mirror, and touches nothing else in the block.

flags:
  --outcome s     answer 1: what has to exist when we finish
  --audience s    answer 2: phone | cpu | both
  --done s        answer 3 (repeatable): how you will know it worked
  --exclude s     answer 4 (repeatable): no-goal by key or free text
  --sensitive s   answer 5: none | names | health | money
  --deadline s    answer 6: today | week | relaxed
  --learn s       answer 7 (repeatable): what you want to learn
  --brief path    read the brief this path carries instead of asking, and record it as brief.md
  --force         rewrite an existing brief.md (it is backed up first)
  --waive-review  record that this feature lands without a review verdict (the proof and the fence still apply)
  --waive-undo    record that this feature lands without the row that reverts the change;
                  --because "<why>" is its reason, and without it the run is refused
  --light         open a feature that fits one line: no brief, one step with the same words,
                  and the fence and the voice untouched; the line is the requirement
  --json          machine output

delegate:
  odachi delegate <taskdoc> --step T1 --reason <reason> --trigger <evidence> --return-bound <tokens>
      --surface <path> --command <command>
      validates and prints the prompt a parent hands a delegated worker: the task,
      requirement, role, reason, trigger, surfaces, commands, resolved skills and
      return bound. The surfaces and the commands are required and come from the
      invocation; the skills are the ones the plan recorded. An incomplete mission
      is refused before any prompt is printed.

delegate flags:
  --reason s        why this step leaves the parent: independent-parallelism | context-backstop
                    only; a writer hand-off never takes an explorer or per-action reason
  --trigger s       required: the evidence that launched this delegation
  --return-bound n  required: approximate tokens the worker may return, 1..8192
  --surface path    required: exact repository-relative path the worker may edit (repeatable)
  --command s       required: verification command the worker runs (repeatable) and reports
                    as <command>: <observed result>

run:
  odachi run <status|next|events|dispatch> --run <id> [--json]
      reads one local run from the clone's journal: status is the full picture,
      next is the one command that follows, and events is the proven log in order.
      dispatch runs one Planned worker under one lease, one fresh grant and one
      fresh session. The pending attempt is durable before its only prompt; a
      successful actor still awaits T2 output capture, so dispatch never fabricates
      an output tree or settles success. Other future mutating actions and recover
      still fail closed until their coordinator step lands.

run flags:
  --run id        required: the canonical run identity the journal was started with
  --expected n    dispatch only: required expected journal revision (CAS guard)
  --key s         dispatch only: required idempotency key for this intent
  --role worker   dispatch only: T1 accepts a worker mission only
  --model id      dispatch only: optional planned provider/model identity
  --json          machine output: the view, dispatch evidence or refusal as one object

after start:
  odachi ask "<question>"                       record an open question
  odachi ask --answer "<answer>" [--for P1]     record your answer
  odachi ask --craft "<decision>" --because "<reason>"  record a decision the agent took
  odachi ask --change "<words>" --req R1        record the requirement the human changed; its steps reopen
  odachi plan "<text>" [--req R1] [--route inline | delegated --agent <name> --skill <name>]   add the next step to the task doc
  odachi plan --done T2 [--commit abc1234]      mark a step done; the tree of its commit is recorded
  odachi level                                  see your facts; it proposes senior when earned
  odachi level --to <profile>                   apply a profile and its voice (both are backed up)
  odachi summary                                what is done in each feature
  odachi design list [slug]                     the designs a project keeps, their artboards and open comments
  odachi design comments <slug> [--resolve ids]  what a person asked on the artboards, or mark it resolved
  odachi design open [slug] [--port n] [--no-browser]  the canvas: every artboard, click to comment
  odachi design stop                           close the canvas this clone opened
  odachi design handoff <slug>/<artboard>      the chosen artboard, ready to implement
  odachi design sync                           write design/system.md from the project's stylesheets
  odachi undo                                   restore the last thing odachi wrote (the current one is backed up)
  odachi undo --list                            what can be undone, with its date
  odachi undo --file brief                      only that one: brief | profile | fence | task
  odachi clean                                  what this clone accumulated, who owns it, and
                                                 what each class would do
  odachi evidence export <tree> --out <path>    the verdict, verification and proof of that tree
                                                  as one portable bundle, keyed by the tree
  odachi check                                  is it ready? brief, fence, questions, planned requirements and proof
  odachi check --run "<command>"                run the proof and save it with its tree
  odachi review                                 the review prompt for this candidate, also saved
                                                 in the clone's store and named on stderr
  odachi review --exec "<command>"              run the reviewer with the prompt on stdin and save its verdict
  odachi review --exec "agent {prompt}"         the same, but the reviewer receives the prompt path
  odachi review --exec "agent --write {verdict}"  the answer comes from that file, and stdout is diagnosis
  odachi review --attach <file>                 save a verdict or a refutation that is already written
  odachi review --since <tree>                  correct that verdict: the prompt is only what moved,
                                                 and the stored verdict keeps its rows
  odachi review --show                          which verdict exists for this tree
  odachi review --all                           every verdict the clone's store holds, newest first
  odachi review --lens risk                     add a lens to the ones the evidence asks for
  odachi review --lens --show                   which lenses this tree asks for and which are missing
  odachi review --refute <verdict>              the refuter's prompt for that verdict
  odachi check --require-review                 requires a valid verdict and named-risk verification for this tree
  odachi verify --exec "<command>"              run the independent verifier and store this tree's record
  odachi doctor                                 nineteen health checks, read-only
  odachi bench                                  measures how a person gets stuck (in-band / dead-end)
  odachi init                                   AGENTS.md (with the profile voice) + the hook
                                                 + the agent door in the home, the one that runs in
                                                 every folder, + the craft in ~/.agents/skills
                                                 (odachi init --skills project keeps a copy here)
  odachi setup                                  the home half alone: the door, the subagents and the
                                                 craft; writes nothing in the current folder
  odachi tui                                    the wizard: detects the state, chooses clients, skills,
                                                 voice and review, and applies each with the verbs above
  odachi skills                                 the project's skills and their trigger
  odachi skills --check                         validate (CI runs it); exit 1 when something does not comply
  odachi skills --write                         regenerate SKILLS.md from the frontmatter
  odachi skills --resolve T1                    what T1 would receive: path and scope of each skill
  odachi skill new <slug> --scope project           create .agents/skills/<slug>/SKILL.md and its SKILLS.md
  odachi skill new <slug> --scope home              the same, once per machine in ~/.agents/skills
  odachi pack --agents claude,codex             install the bundled skills into each agent
  odachi pack --agents standard                 in ./.agents/skills, the folder every client reads
  odachi pack --agents standard --scope home    in ~/.agents/skills: one copy for every project
  odachi pack --agents opencode --scope home    the project agent, installed in your home
  odachi pack --agents my-client --dest ./skills-x  a client with its own path
  odachi pack --dry-run                         what it would copy, without writing anything

exit codes: 0 artifacts written · 1 blocked · 2 a human answer is missing
`)
}

// isTerminal reports whether the input is a terminal. Anything else (a pipe, a
// file, a test) means no human is there to answer.
func isTerminal(in io.Reader) bool {
	file, ok := in.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// streamTarget is the writer a run streams to, or nil when the writer is not a
// terminal. A pipe nobody drains fills and blocks the command writing to it; the
// proof already keeps both streams, so the live copy is a courtesy a terminal
// can accept and a pipe cannot.
func streamTarget(w io.Writer) io.Writer {
	file, ok := w.(*os.File)
	if !ok {
		return nil
	}
	info, err := file.Stat()
	if err != nil {
		return nil
	}
	if info.Mode()&os.ModeCharDevice == 0 {
		return nil
	}
	return w
}

// stringList is a repeatable string flag: --done a --done b.
type stringList []string

func (l *stringList) String() string {
	return strings.Join(*l, ", ")
}

func (l *stringList) Set(value string) error {
	*l = append(*l, value)
	return nil
}

// oneLine keeps a CLI message on one line whatever an adapter said.
func oneLine(message string) string {
	return oneline.Line(message)
}

// firstOf is the first non-empty value: two environment names for the same fact
// (Windows and the rest), and joining them would invent a person.
func firstOf(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
