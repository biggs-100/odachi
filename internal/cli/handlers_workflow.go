package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"github.com/biggs-100/odachi/internal/app/ask"
	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/app/level"
	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/app/progress"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/app/summary"
	"io"
	"strings"
)

func RunStart(dir string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi start", flag.ContinueOnError)
	// Flag errors are translated into one English line below, so the standard
	// library's own usage dump is discarded.
	flags.SetOutput(io.Discard)

	var (
		opts    start.Options
		done    StringList
		exclude StringList
		learn   StringList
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
	flags.BoolVar(&force, "force", false, "append this feature to an existing brief.md as a new block, keeping the previous ones (backed up first)")
	flags.BoolVar(&opts.WaiveReview, "waive-review", false, "record that this feature lands without a review verdict (the proof and the fence still apply)")
	flags.BoolVar(&opts.WaiveUndo, "waive-undo", false, "record that this feature lands without the row that reverts the change, and why: --because is its reason")
	flags.StringVar(&opts.WaiveUndoReason, "because", "", "the reason a waiver carries; --waive-undo without it is refused")
	flags.BoolVar(&opts.Light, "light", false, "open a feature that fits one line: no brief, one step with the same words (at most 120 characters)")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("start", stdout)
			return start.CodeOK
		}
		message := "odachi: invalid flag: " + OneLine(err.Error()) + "; run odachi start -h to see the flags"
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
	opts.Store = StoreRoot(dir)
	// The feature starts from the commit that exists now: the task doc records
	// it, and the closing gate asks for the review of that diff. A repository
	// with no commit records the empty tree instead -written into its object
	// database, so the close can diff against it- because recording nothing
	// left plan --done to report a count it never took (0487). A folder git
	// cannot read records nothing, as it always did. Both lanes, flags and
	// --light, read the base here, before either writes its document.
	if base, err := (Git{}).FeatureBase(dir); err == nil {
		opts.Base = base
	}
	opts.Done = done
	opts.Exclude = exclude
	opts.Learn = learn
	opts.BriefPath = brief
	opts.Force = force
	// No terminal (or machine output) means no human to ask: the run uses the
	// flags or exits 2 naming them.
	opts.Machine = asJSON || !IsTerminal(stdin)

	// The voice is a printing decision: ask the one resolver which profile is in
	// force (including the machine default), without touching the profile the
	// domain runs under (0359).
	voice := VoiceProfileName(dir, "odachi start")

	loaded, code, message := LoadProfile(dir, "odachi start")
	if code != start.CodeOK {
		return Report(start.Result{Code: code, Message: message}, voice, asJSON, stdout, stderr)
	}
	opts.Profile = loaded

	files := Disk(dir)
	opts.ExternalState = files.docs != nil
	agents, agentsCode, agentsMessage := StoredAgents(dir, "odachi start")
	if agentsCode != start.CodeOK {
		return Report(start.Result{Code: agentsCode, Message: agentsMessage}, voice, asJSON, stdout, stderr)
	}
	opts.Agents = agents

	var interview start.Interview
	if !opts.Machine {
		interview = NewTerminalInterview(stdin, stdout)
	}

	return Report(start.Run(opts, interview, files, &Lock{}), voice, asJSON, stdout, stderr)
}

// RunAsk parses the flags, wires the Files adapter and reports the result.
func RunAsk(dir string, args []string, stdout, stderr io.Writer) int {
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
	flags.StringVar(&opts.Requirement, "req", "", "R<n> the change names (required with --change, unless --spec names the spec)")
	flags.StringVar(&opts.Spec, "spec", "", "S<n> of the brief spec the change is about (required with --change when --req is not given)")
	flags.Var((*StringList)(&opts.Options), "option", "an allowed answer for the question (repeatable)")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	// The documented shape starts with the question, so a leading argument is
	// the question and the flags may come after it.
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		opts.Question = args[0]
		args = args[1:]
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("ask", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi ask -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi ask takes a single question in quotes\n", flags.Arg(0))
		return start.CodeBlocked
	}

	feature, err := FeatureNumber(featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Feature = feature
	opts.Dir = dir
	return ReportAsk(ask.Run(opts, Disk(dir)), asJSON, stdout, stderr)
}

// RunPlan parses the flags, wires the Files adapter and reports the result.
func RunPlan(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi plan", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		opts        plan.Options
		featureFlag string
		because     string
		asJSON      bool
	)

	flags.StringVar(&opts.Requirement, "req", "", "R<n> of the requirement the new step is tied to")
	flags.Var((*StringList)(&opts.Specs), "spec", "spec of this feature's brief block the new step answers, S<n> (repeatable or comma-separated)")
	flags.StringVar(&opts.Route, "route", "", "who runs the new step: inline | delegated")
	flags.StringVar(&opts.Agent, "agent", "", "agent that runs a delegated step (goes with --route delegated)")
	flags.Var((*StringList)(&opts.Skills), "skill", "skill a delegated step owes (repeatable)")
	flags.StringVar(&opts.Done, "done", "", "T<n> of the step that is marked done")
	flags.StringVar(&opts.Commit, "commit", "", "commit that closed the step (goes with --done)")
	flags.BoolVar(&opts.WaiveExam, "waive-exam", false, "record that a documentation-only skill change closes without a new exam: --because is its reason")
	flags.StringVar(&because, "because", "", "the reason an exam waiver or an over-budget correction carries")
	flags.BoolVar(&opts.Correction, "correction", false, "open a step for a review finding after all steps closed: it has a proportional line budget and needs --because to exceed it")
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
			UsageFor("plan", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi plan -h to see the flags")
		return start.CodeBlocked
	}

	if opts.WaiveExam {
		opts.WaiveExamReason = because
	} else {
		opts.CorrectionReason = because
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
			if _, ok := CraftPath(dir, name); !ok {
				_, _ = fmt.Fprintf(stderr, "odachi: the skill %q is not installed; the ones I know are %s\n", raw, CraftList(CraftNames(dir)))
				return start.CodeBlocked
			}
		}
	}

	feature, err := FeatureNumber(featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Feature = feature
	opts.Dir = dir
	opts.Git = Git{}
	return ReportPlan(plan.Run(opts, Disk(dir)), asJSON, stdout, stderr)
}

// RunLevel parses the flags, reads the profile in force and reports the result.
func RunLevel(dir string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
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
			UsageFor("level", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi level -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi level only takes flags (run odachi level -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	current, code, message := CurrentProfile(dir, "odachi level", asJSON || !IsTerminal(stdin))
	// The profile the resolver already found is the voice of this run: --to may
	// change the profile written, but the sentence the human reads is chosen
	// here, at the printing boundary (0359).
	voice := ""
	if code == start.CodeOK && current != nil {
		voice = current.Name
	}
	if code != start.CodeOK {
		return ReportLevel(level.Result{Code: code, Message: message}, voice, asJSON, stdout, stderr)
	}

	agents, agentsCode, agentsMessage := StoredAgents(dir, "odachi level")
	if agentsCode != start.CodeOK {
		return ReportLevel(level.Result{Code: agentsCode, Message: agentsMessage}, voice, asJSON, stdout, stderr)
	}

	files := Disk(dir)
	levelOpts := level.Options{Dir: dir, Current: *current, To: to, Agents: agents}
	levelOpts.Global = files.docs != nil
	return ReportLevel(level.Run(levelOpts, files), voice, asJSON, stdout, stderr)
}

// RunSummary parses the flags and prints the derived report.
func RunSummary(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi summary", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var asJSON, all bool
	var featureFlag string
	var limit int
	flags.BoolVar(&all, "all", false, "print every feature (the full report) instead of the default window")
	flags.StringVar(&featureFlag, "feature", "", "print only the feature with this number (padded or not)")
	flags.IntVar(&limit, "limit", summary.DefaultLimit, "how many newest features the default report prints")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("summary", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi summary -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi summary takes no arguments (run odachi summary -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	featureSet, limitSet := false, false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "feature":
			featureSet = true
		case "limit":
			limitSet = true
		}
	})
	feature, err := FeatureNumber(featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error())+"; run odachi summary -h to see the flags")
		return start.CodeBlocked
	}
	if featureSet && feature <= 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: --feature must be a positive feature number; run odachi summary -h to see the flags")
		return start.CodeBlocked
	}
	if limitSet && limit <= 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: --limit must be positive; run odachi summary -h to see the flags")
		return start.CodeBlocked
	}
	if all && (featureSet || limitSet) {
		_, _ = fmt.Fprintln(stderr, "odachi: --all prints every feature and cannot be combined with --feature or --limit; run odachi summary -h to see the flags")
		return start.CodeBlocked
	}
	if featureSet && limitSet {
		_, _ = fmt.Fprintln(stderr, "odachi: --limit and --feature cannot be combined; --feature prints exactly one feature; run odachi summary -h to see the flags")
		return start.CodeBlocked
	}

	return ReportSummary(summary.Run(summary.Options{Dir: dir, All: all, Feature: feature, Limit: limit}, Disk(dir)), asJSON, stdout, stderr)
}

// RunProgress prints where the open feature stands. It reads the project's
// review switch the same way check does, so the report never claims a gate the
// project turned off, and it writes nothing.
func RunProgress(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi progress", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var asJSON, brief bool
	flags.BoolVar(&asJSON, "json", false, "machine output: the same report as one object")
	flags.BoolVar(&brief, "brief", false, "print only the current feature's block from brief.md instead of the progress report")
	featureFlag := flags.String("feature", "", "the feature number to report on, padded or not (default: the highest)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("progress", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi progress -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi progress takes no arguments (run odachi progress -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	feature, err := FeatureNumber(*featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}

	if brief {
		result := progress.Run(progress.Options{Dir: dir, Feature: feature, Brief: true}, Disk(dir), Git{})
		if asJSON {
			return ReportProgressJSON(result, stdout, stderr)
		}
		for _, line := range redactDiagnostics(result.Lines) {
			_, _ = fmt.Fprintln(stdout, line)
		}
		return result.Code
	}

	resolved, err := reviewapp.ResolvedConfig(dir, Disk(dir), ReviewModeCodec{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	enabled := resolved.Config.Mode == reviewapp.ModeOn

	result := progress.Run(progress.Options{
		Dir:        dir,
		Store:      StoreRoot(dir),
		ReviewMode: enabled,
		Feature:    feature,
		// The gate's own rule, asked instead of re-derived: one owner, one answer.
		Review: func() (bool, string, error) {
			return check.ReviewOwed(check.Options{Dir: dir, Store: StoreRoot(dir), ReviewMode: enabled, ReviewModeSource: resolved.Sources.Mode, Feature: feature}, Disk(dir), Git{})
		},
	}, Disk(dir), Git{})

	if asJSON {
		return ReportProgressJSON(result, stdout, stderr)
	}
	for _, line := range redactDiagnostics(result.Lines) {
		_, _ = fmt.Fprintln(stdout, line)
	}
	return result.Code
}

// reportProgressJSON prints the report as one object: the same facts the lines
// carry, for a renderer that lives in another program. The names are the contract.
func ReportProgressJSON(result progress.Result, stdout, stderr io.Writer) int {
	payload := struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		State   *progress.State `json:"state,omitempty"`
		Brief   string          `json:"brief,omitempty"`
	}{Code: result.Code, Message: result.Message, State: result.State, Brief: result.Brief}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: could not print the report as JSON: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	_, _ = fmt.Fprintln(stdout, string(data))
	return result.Code
}

// RunCheck parses the flags, wires the three adapters and reports the gate.
func RunCheck(dir string, args []string, stdout, stderr io.Writer) int {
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
	// The flag's zero is "not typed": the budget a run obeys is the resolved
	// proof_timeout_s (global over project over the shipped default), and a
	// typed --timeout outranks every layer for this one run (0498). FlagSet
	// below tells a typed zero from this sentinel.
	flags.IntVar(&opts.TimeoutSeconds, "timeout", 0, "seconds --run may take")
	flags.BoolVar(&opts.Quiet, "quiet", false, "prints nothing when ready (for the hook)")
	flags.BoolVar(&opts.RequireReview, "require-review", false, "requires a valid review verdict and, for a named Risk, independent verification (default: project mode at a non-passive close)")
	flags.BoolVar(&noReview, "no-review", false, "bypasses this run's review and verification gate (CI: no clone store and no model calls)")
	flags.BoolVar(&asJSON, "json", false, "machine output")
	flags.StringVar(&featureFlag, "feature", "", "the feature number to judge, padded or not (default: the highest)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("check", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi check -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi check only takes flags (run odachi check -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	feature, err := FeatureNumber(featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Feature = feature
	// Only a typed --timeout is refused at zero or below: untyped, the zero
	// is the sentinel the resolved proof_timeout_s replaces below (0498).
	if FlagSet(flags, "timeout") && opts.TimeoutSeconds <= 0 {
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
	if ci && (FlagSet(flags, "base") || FlagSet(flags, "fence-from")) {
		_, _ = fmt.Fprintln(stderr, "odachi: --ci reads the fence and the base from the remote's default branch, so --base and --fence-from beside it say it twice: drop that flag, or drop --ci and name the base yourself")
		return start.CodeBlocked
	}
	// The ref is named, not resolved to a commit: CI reads the base branch as this
	// clone sees it, and the proof records that ref, so a stale base is visible
	// instead of guessed around.
	if ci {
		base, err := Git{}.RemoteBase(dir)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		opts.Base = base
		opts.FenceFrom = base
	}

	// The trailer lane reads the same default branch --ci reads, or the base the
	// human named. A clone with no remote and no --base keeps the lane closed.
	// An existing remote whose default ref is unresolved blocks: silently judging
	// HEAD would omit committed evidence, so the refusal names fetch or --base.
	changeBase, err := SelectedChangeBase(dir, opts.Base, FlagSet(flags, "base") || ci)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.ChangeBase = changeBase

	// The resolved chain owns the default; the flags are the exception for
	// one run. A malformed switch in any layer blocks instead of quietly
	// reading as off: a human who wrote `mode = "on"` must not get a gate
	// that never opened. The deciding layer travels with the answer, so
	// the gate's lines name it instead of crediting the project file
	// (0495).
	opts.NoReview = noReview
	// The resolved chain is read when the mode decision needs it or when the
	// proof budget does: an untyped --timeout takes proof_timeout_s from the
	// layers (global over project over the shipped default), a typed one
	// already outranks them, and a malformed layer refuses either way
	// instead of quietly spending a number nobody chose (0498).
	if !FlagSet(flags, "timeout") || (!opts.RequireReview && !noReview) {
		var modeFiles reviewapp.ModeFiles = Disk(dir)
		if opts.Message != "" {
			modeFiles = StagedModeFiles{Root: dir}
		}
		resolved, err := reviewapp.ResolvedConfig(dir, modeFiles, ReviewModeCodec{})
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		if !FlagSet(flags, "timeout") {
			opts.TimeoutSeconds = resolved.Config.ProofTimeout
		}
		if !opts.RequireReview && !noReview {
			opts.ReviewMode = resolved.Config.Mode == reviewapp.ModeOn
			opts.ReviewModeSource = resolved.Sources.Mode
		}
	}

	opts.Dir = dir
	opts.Store = StoreRoot(dir)
	opts.Lock = &Lock{}
	opts.JSON = asJSON
	// A close names the store's growth, and the verb that owns the policy answers
	// it: the retention is read once, and only the closing tree asks.
	opts.Growth = StoreGrowth{Dir: dir}
	// Only a run records who ran it. Resolving the model costs a process, so a
	// check that judges an existing proof (the hook, CI) pays nothing.
	if opts.Run != "" {
		opts.Model = HostModel{}.Model(dir)
		// The proof's output reaches the human while the command runs: a lock is a
		// silence no report can explain after the fact. Only a terminal can take
		// that stream: a pipe nobody drains blocks the command writing to it, and
		// the proof keeps every byte either way.
		opts.Out = StreamTarget(stderr)
		opts.Progress = progressTarget(stderr)
	}
	// The profile is read here, at the boundary that prints, and nowhere inside
	// the gate: a voice cannot change a reason, a code or a proof (0355).
	profileName := ""
	if loaded, code, _ := LoadProfile(dir, "odachi check"); code == start.CodeOK && loaded != nil {
		profileName = loaded.Name
	}
	stopStatus := func() {}
	if opts.Run != "" {
		stopStatus = trackRun(dir, "proof", opts.Run)
	}
	defer stopStatus()
	return ReportCheck(check.Run(opts, Disk(dir), Git{}, Shell{}), profileName, opts.Quiet, asJSON, stdout, stderr)
}

// FlagSet says whether the human typed this flag. The zero value cannot answer
// it: --base defaults to HEAD, so "not named" and "named HEAD" would read alike.
func FlagSet(flags *flag.FlagSet, name string) bool {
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
func SelectedChangeBase(dir, base string, explicit bool) (string, error) {
	if explicit {
		return strings.TrimSpace(base), nil
	}
	remote, err := (Git{}).RemoteBase(dir)
	if errors.Is(err, gitx.ErrNoOrigin) || errors.Is(err, gitx.ErrNoRepository) {
		return "", nil
	}
	return remote, err
}

// RunReview parses the flags, wires the four adapters and reports the verdict.
