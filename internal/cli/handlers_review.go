package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/app/clean"
	lensprobe "github.com/biggs-100/odachi/internal/app/lensprobe"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/app/storemove"
	"github.com/biggs-100/odachi/internal/app/undo"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/store"
	"io"
	"os"
	"strings"
)

func RunReview(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "probe" {
		return RunReviewProbe(dir, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "mode" {
		return RunReviewMode(dir, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "waive" {
		return RunReviewWaive(dir, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "checks" {
		return RunReviewChecks(dir, args[1:], stdout, stderr)
	}

	flags := flag.NewFlagSet("odachi review", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		opts   reviewapp.Options
		asJSON bool
	)

	flags.StringVar(&opts.Exec, "exec", "", "run this command with the prompt on stdin (and {prompt} as a path to it) and save the verdict it answers, or the file it writes when it names {verdict}")
	flags.StringVar(&opts.Model, "model", "", "model that replaces {model} in --exec and names the judge of an --attach or --fill answer, overriding a declared model (default: the session's, or ODACHI_MODEL)")
	flags.StringVar(&opts.Attach, "attach", "", "save a verdict or a refutation already written in this file; with --fill it merges into the kept answer")
	flags.BoolVar(&opts.Fill, "fill", false, "complete the kept answer a coverage refusal stored for this tree by re-asking only its missing rows (with --exec or --attach it merges the answer and saves; alone it prints the fill prompt)")
	flags.BoolVar(&opts.Show, "show", false, "which verdict exists for this tree, or that there is none (also prices the next review)")
	flags.StringVar(&opts.Ack, "ack", "", "seal this tree's pending approval with the token the store printed: the exact token is the acknowledgement")
	flags.BoolVar(&opts.All, "all", false, "list the newest verdicts the clone's store holds, newest first (default 20; see --limit)")
	flags.IntVar(&opts.Limit, "limit", reviewapp.DefaultAllLimit, "with --all: how many newest verdicts to list (0 lists every verdict)")
	flags.StringVar(&opts.Lens, "lens", "", "explicit lens: risk | readability | reliability | resilience | all (repeatable or comma-separated)")
	flags.IntVar(&opts.Runs, "runs", 1, "how many draws each lens answers: N calls per lens filed as one verdict (1 to 10)")
	flags.IntVar(&opts.Timeout, "timeout", 0, "seconds one reviewer answer may take (default 600, grown ten seconds per KB over 32 KB; no silence clock)")
	flags.StringVar(&opts.Refute, "refute", "", "print the refuter's prompt for this verdict")
	flags.StringVar(&opts.Since, "since", "", "correct the verdict for this tree: the prompt is the delta since it, and the stored verdict keeps its rows")
	flags.StringVar(&opts.Dismiss, "dismiss", "", "retire one row of this tree's verdict: <path>:<line>, with --because")
	flags.StringVar(&opts.Because, "because", "", "why the row is retired: the evidence a dismissal carries")
	flags.StringVar(&opts.Base, "base", reviewapp.DefaultBase, "what to compare the candidate against (empty: against nothing, everything counts as new)")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(WithoutEmptyLens(args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("review", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi review -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi review only takes flags (run odachi review -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	// The app reads a zero as the caller that never chose a count, because an int
	// cannot tell the two apart. A written zero is refused here, where the flags
	// still know the difference, and before anything is read.
	if HasFlag(args, "runs") && opts.Runs < 1 {
		_, _ = fmt.Fprintf(stderr, "odachi: --runs %d: a verdict holds between 1 and %d draws, and each one is an answer per lens\n", opts.Runs, reviewapp.MaxRuns)
		return start.CodeBlocked
	}
	// With --show the count prices the forecast instead of paying it, so it is
	// still bounded by the same ceiling a paid run obeys - refused here, where
	// the flags are known, because the sanitized show below asks for one draw.
	if opts.Show && opts.Runs > reviewapp.MaxRuns {
		_, _ = fmt.Fprintf(stderr, "odachi: --runs %d: a verdict holds between 1 and %d draws, and each one is an answer per lens\n", opts.Runs, reviewapp.MaxRuns)
		return start.CodeBlocked
	}
	// A forecast names the model each lens would pay, so the flag's value is
	// checked as the identifier the exec path would refuse to run with.
	if opts.Show && strings.TrimSpace(opts.Model) != "" {
		if _, err := domainreview.NormalizeModel(opts.Model); err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
	}
	// A zero is the caller that named nothing; a written zero or a negative is a
	// number no run can obey, refused where the flags still know the difference.
	if HasFlag(args, "timeout") && opts.Timeout <= 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: --timeout %d: a reviewer answer gets a positive number of seconds (the default is %d)\n", opts.Timeout, reviewapp.ExecTimeoutSeconds)
		return start.CodeBlocked
	}
	// An empty token matches nothing and the flag was typed: refuse it here,
	// naming the verb that prints the valid one, instead of a mismatch later.
	if HasFlag(args, "ack") && strings.TrimSpace(opts.Ack) == "" {
		_, _ = fmt.Fprintln(stderr, "odachi: --ack needs the token the store printed: run odachi review --show to read it")
		return start.CodeBlocked
	}
	if HasFlag(args, "limit") && opts.Limit < 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: --limit must be zero (every verdict) or a positive count; run odachi review -h to see the flags")
		return start.CodeBlocked
	}
	if HasFlag(args, "limit") && !opts.All {
		_, _ = fmt.Fprintln(stderr, "odachi: --limit only applies to --all: the listing form; run odachi review -h to see the flags")
		return start.CodeBlocked
	}

	// The four forms answer different questions, and asking for two at once is a
	// mistake worth naming instead of resolving by precedence.
	forms := 0
	for _, used := range []bool{opts.Exec != "", opts.Attach != "", opts.Show, opts.All, opts.Refute != "", opts.Ack != ""} {
		if used {
			forms++
		}
	}
	if forms > 1 {
		_, _ = fmt.Fprintln(stderr, `odachi: --exec, --attach, --show, --all, --refute and --ack do not go together: choose a single form (odachi review | odachi review --exec "<command>" | odachi review --attach <file> | odachi review --fill [--exec "<command>"] | odachi review --show | odachi review --all | odachi review --refute <verdict> | odachi review --ack <token>)`)
		return start.CodeBlocked
	}
	// --fill is a modifier of --exec or --attach, not a rival form: it completes
	// a kept answer with a reviewer answer or an attached one, and beside a form
	// that reads or saves a different document it would be accepted and silently
	// ignored.
	if opts.Fill && (opts.Show || opts.All || opts.Refute != "" || opts.Dismiss != "" || opts.Ack != "") {
		_, _ = fmt.Fprintln(stderr, "odachi: --fill does not go with --show, --all, --refute, --dismiss or --ack: it completes the kept answer with --exec or --attach, or prints what to ask alone")
		return start.CodeBlocked
	}

	// --since corrects a verdict, so it belongs to the forms that produce or
	// inspect one: a correction of a form that cannot use it would be a flag
	// nobody reads. --fill is a modifier of --exec or --attach, not a rival
	// form, and it composes with --since to complete the correction's kept answer.
	// --show composes with --since to price the delta instead of the whole feature.
	if opts.Since != "" && (opts.All || opts.Refute != "" || opts.Dismiss != "" || opts.Ack != "") {
		_, _ = fmt.Fprintln(stderr, "odachi: --since corrects a verdict; it does not go with --all, --refute, --dismiss or --ack")
		return start.CodeBlocked
	}
	// The base of a correction is the one its predecessor judged: a --base beside
	// --since would be accepted and silently replaced, and a flag that does nothing
	// is a lie about what the run obeyed.
	if opts.Since != "" && HasFlag(args, "base") {
		_, _ = fmt.Fprintln(stderr, "odachi: --since keeps the base of the verdict it corrects; drop --base (the stored verdict names it)")
		return start.CodeBlocked
	}

	// Whether --base was typed decides at the app layer whether the
	// spelling HEAD is the flag's default or the human's word: a typed
	// base wins byte-for-byte, an untyped one judges from the newest
	// feature document's recorded base (0488).
	opts.BaseExplicit = FlagSet(flags, "base")

	// A candidate-bearing review asks the same change-range question as check.
	// --all only lists stored verdicts, and --ack only reads this tree's stored
	// one, so an unresolved remote cannot change their answer and must not block
	// them.
	if !opts.All && opts.Ack == "" {
		changeBase, err := SelectedChangeBase(dir, opts.Base, FlagSet(flags, "base"))
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		opts.ChangeBase = changeBase
	}

	opts.Dir = dir
	opts.Store = StoreRoot(dir)
	// The effective configuration is read here, not inside the verb: a
	// malformed layer blocks with its path and the fix, which is the CLI's
	// job to say. The resolved provenance travels with it, so --show below
	// can name the layer each model and the mode itself came from (0495).
	resolved, err := reviewapp.ResolvedConfig(dir, Disk(dir), ReviewModeCodec{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	config := resolved.Config
	opts.LensModels = config.Lenses
	opts.LensModelSources = resolved.Sources.Lenses
	opts.Reviewer = config.Reviewer
	opts.ReviewerSource = resolved.Sources.Reviewer
	opts.MaxPromptKB = config.MaxPromptKB
	opts.KeepPrompts = config.KeepPrompts
	opts.Checks = config.Checks
	opts.CheckTimeout = config.CheckTimeout
	// The file's lens budget applies only when --timeout was not given: a flag
	// the caller typed this run outranks a number written months ago (0440).
	// Either spelling names the budget, and a named budget is never retried at
	// double on a timeout -only the shipped default is (0489): the bit travels
	// with the number, so the app can tell a choice from the default however
	// the number arrived. A file that names no budget copies zero and sets no
	// bit, which is the default arriving as it always did.
	if FlagSet(flags, "timeout") {
		opts.TimeoutExplicit = true
	} else {
		opts.Timeout = config.LensTimeout
		opts.TimeoutExplicit = config.LensTimeout != 0
	}
	// The dismissal records whose word it is; the operating system already knows
	// who is at the keyboard, and a single-user CLI needs nothing more.
	opts.By = FirstOf(os.Getenv("USERNAME"), os.Getenv("USER"))

	// --show forecasts the cost instead of paying it: --runs and --model mean
	// "price this many draws with this model" there. The app reads both as
	// exec-only, so they are set aside for the read-only run and restored as
	// the forecast below - the verdict --show reads is the same either way.
	forecastRuns, forecastModel := opts.Runs, opts.Model
	if opts.Show {
		opts.Runs, opts.Model = 1, ""
	}
	stopStatus := func() {}
	if strings.TrimSpace(opts.Exec) != "" {
		stopStatus = trackRun(dir, "review", opts.Exec)
	}
	defer stopStatus()
	result := reviewapp.Run(opts, Disk(dir), Git{}, ReviewShell{}, ReviewLenses{}, HostModel{}, &Lock{})
	if opts.Show {
		result.Lines = reviewapp.ForecastModelLinesWithReviewer(result.Lines, forecastRuns, forecastModel, opts.LensModels, config.Reviewer, resolved.Sources.Reviewer, resolved.Sources.Lenses, func() string {
			return HostModel{}.Model(dir)
		})
		// The mode line rides LAST, not first: the blocked report prints the
		// message plus Lines[1:], reserving the first slot for the message
		// it already printed -a prepended mode line would be exactly the
		// line that branch drops, leaving the layer named only in --json.
		result.Lines = append(result.Lines, reviewapp.DescribeResolvedMode(resolved))
	}
	return ReportReview(result, asJSON, stdout, stderr)
}

// SnapshotDigest is the content identity of a frozen candidate directory, the
// measurement a review takes before paying its reviewers and again after. It
// lives here, with the verb that spends it, because files.go is at its size cap.
func (Git) SnapshotDigest(dir string) (string, error) {
	return gitx.SnapshotDigest(dir)
}

// hasFlag reports whether the caller wrote --name in any of the spellings the flag
// package accepts: the parsed values cannot tell a default from a flag the caller
// set, and this run has to know.
func HasFlag(args []string, name string) bool {
	for _, arg := range args {
		for _, prefix := range []string{"--" + name, "-" + name} {
			if arg == prefix || strings.HasPrefix(arg, prefix+"=") {
				return true
			}
		}
	}
	return false
}

// RunReviewProbe measures the four lenses against a fixture with defects planted
// in it, and prints what each one found. It is the inspection lane of the review
// verb: the bare form prints the prompt and runs nobody, and --exec answers it.
func RunReviewProbe(dir string, args []string, stdout, stderr io.Writer) int {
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
		_, _ = fmt.Fprintf(stderr, "odachi: invalid flag: %s; %s\n", OneLine(err.Error()), usageLine)
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; %s\n", flags.Arg(0), usageLine)
		return start.CodeBlocked
	}

	result := lensprobe.Run(opts, Disk(dir), Git{}, Shell{}, ReviewLenses{})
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

// RunReviewWaive records the human's decision that the current feature lands without
// a review verdict, with the reason the gate reads at the close. It is the lane a
// project with one model needs, and it is a decision on the document rather than a
// flag that dies with the shell.
func RunReviewWaive(dir string, args []string, stdout, stderr io.Writer) int {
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
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; "+usageLine)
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
		By:      FirstOf(os.Getenv("USERNAME"), os.Getenv("USER")),
	}, Disk(dir))
	return ReportReview(result, asJSON, stdout, stderr)
}

// RunReviewChecks answers or records what this clone agreed to run. The grammar is
// the mode's: the action is a word, not a flag value, and --json works before or
// after it.
func RunReviewChecks(dir string, args []string, stdout, stderr io.Writer) int {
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
		Store: StoreRoot(dir),
		By:    FirstOf(os.Getenv("USERNAME"), os.Getenv("USER")),
	}
	if action == actionApprove {
		return ReportReview(reviewapp.Approve(opts, Disk(dir), ReviewModeCodec{}), asJSON, stdout, stderr)
	}
	return ReportReview(reviewapp.CheckStatus(opts, Disk(dir), ReviewModeCodec{}), asJSON, stdout, stderr)
}

// RunReviewMode parses the small mode grammar by hand: the action is a word,
// not a flag value, and `--json` should work before or after it. `--clone`
// scopes the write to this clone's store override instead of the machine's
// global file; the app owns what each scope may say, so `on --clone` reaches
// its refusal rather than dying here as an unknown word.
func RunReviewMode(dir string, args []string, stdout, stderr io.Writer) int {
	const usageLine = "usage: odachi review mode [status|on|off|inherit] [--clone] [--json]"

	action := reviewapp.ModeStatus
	actionSeen := false
	asJSON := false
	clone := false

	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			_, _ = fmt.Fprintln(stdout, usageLine)
			return start.CodeOK
		case "--json", "-json":
			asJSON = true
		case "--clone", "-clone":
			clone = true
		case reviewapp.ModeStatus, reviewapp.ModeOn, reviewapp.ModeOff, reviewapp.ModeInherit:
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

	result := reviewapp.Mode(reviewapp.ModeOptions{Dir: dir, Action: action, Clone: clone}, Disk(dir), ReviewModeCodec{})
	return ReportReview(result, asJSON, stdout, stderr)
}

// withoutEmptyLens is what makes `odachi review --lens --show` work: the flag
// package would read `--show` as the value of `--lens`, and a lens with no value
// means "the lenses the evidence asks for". Only the bare flag is rewritten, so
// `--lens risk` is untouched.
func WithoutEmptyLens(args []string) []string {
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

// RunUndo parses the flags, wires the Files adapter and reports the result.
func RunUndo(dir string, args []string, stdout, stderr io.Writer) int {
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
	flags.BoolVar(&opts.Remove, "remove", false, "delete the artifact --artifact names, keeping its bytes as a version")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("undo", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi undo -h to see the flags")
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
	opts.Store = StoreRoot(dir)
	return ReportUndo(undo.Run(opts, Disk(dir), &Lock{}), asJSON, stdout, stderr)
}

// RunClean parses the flags, resolves the clone's store and reports what it
// accumulated. The report is the verb: it reads, names and measures, and writes
// nothing.
func RunClean(dir string, args []string, stdout, stderr io.Writer) int {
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
			UsageFor("clean", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi clean -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi clean only takes flags (run odachi clean -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}

	opts.Dir = dir
	opts.Store = StoreRoot(dir)
	limits, from, problem := CleanLimits(dir)
	if problem != "" {
		_, _ = fmt.Fprintln(stderr, "odachi: "+problem)
		return start.CodeBlocked
	}
	opts.KeepVerdicts = limits.KeepVerdicts
	opts.KeepPrompts = limits.KeepPrompts
	opts.LimitsFrom = from
	return ReportClean(clean.Run(opts, Disk(dir), &Lock{}), asJSON, stdout, stderr)
}

// reportClean prints the report: the map a human reads, or the same map as JSON
// for a machine.
func ReportClean(result clean.Result, asJSON bool, stdout, stderr io.Writer) int {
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
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}
	return ReportOutcome(Outcome{Code: result.Code, Message: result.Message, Lines: result.Lines}, false, stdout, stderr)
}

// RunStore parses the two words of `odachi store` and dispatches the one action
// that exists. The action is a word and not a flag, like `review mode`.
func RunStore(dir string, args []string, stdout, stderr io.Writer) int {
	const usageLine = "usage: odachi store move [--dry-run] [--json]"

	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: store needs an action: "+usageLine)
		return start.CodeBlocked
	}
	if args[0] == "-h" || args[0] == "--help" {
		UsageFor("store", stdout)
		return start.CodeOK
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

	storeRoot, err := store.Root(dir, Git{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error())+"; odachi store move needs the clone's store, so run it inside a git repository")
		return start.CodeBlocked
	}

	result := storemove.Run(storemove.Options{Dir: dir, Store: storeRoot, DryRun: dryRun}, Disk(dir), &Lock{})
	if asJSON {
		return ReportStoreMoveJSON(result, stdout, stderr)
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
func ReportStoreMoveJSON(result storemove.Result, stdout, stderr io.Writer) int {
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
		_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	_, _ = fmt.Fprintln(stdout, string(data))
	return result.Code
}

// reportCheck prints the gate's verdict. A ready run is silent under --quiet,
// because the commit-msg hook runs it on every commit; a blocked run always
// says what blocks and which command unblocks it.
func ReportCheck(result check.Result, profileName string, quiet, asJSON bool, stdout, stderr io.Writer) int {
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
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		_, _ = fmt.Fprintln(stdout, string(data))
		return result.Code
	}

	if result.Code == start.CodeOK && quiet {
		// A ready run is silent for the hook, except for what the run has to say and
		// did not stop: a reminder nobody reads is not a reminder.
		if result.Note != "" {
			note := VoiceLine(profileName, result.Note)
			_, _ = fmt.Fprintln(stderr, "odachi: "+note)
		}
		return result.Code
	}

	lines := result.Lines
	if len(lines) == 0 {
		lines = []string{result.Message}
	}
	lines = VoiceLines(profileName, lines)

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
func ReportReview(result reviewapp.Result, asJSON bool, stdout, stderr io.Writer) int {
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
			Ack        string                `json:"ack,omitempty"`
		}{
			Code:       result.Code,
			Message:    redactDiagnostic(result.Message),
			Lines:      redactDiagnostics(result.Lines),
			Prompt:     result.Prompt,
			Output:     result.Output,
			Verdict:    result.Verdict,
			Lenses:     result.Lenses,
			Refutation: result.Refutation,
			Files:      files,
			Ack:        result.Ack,
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+OneLine(err.Error()))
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
		for _, line := range redactDiagnostics(result.Lines) {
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
		for _, line := range redactDiagnostics(result.Lines) {
			_, _ = fmt.Fprintln(stdout, line)
		}
		if len(result.Lines) == 0 {
			_, _ = fmt.Fprintln(stdout, redactDiagnostic(result.Message))
		}
		return result.Code
	}

	_, _ = fmt.Fprintln(stderr, "odachi: "+redactDiagnostic(result.Message))
	if len(result.Lines) > 1 {
		for _, line := range redactDiagnostics(result.Lines)[1:] {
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

// ModelFlag collects the repeatable --model values. The flag names one client
// per occurrence (`--model opencode=<id>`), and the app owns the grammar: this
// type only remembers what was typed.
