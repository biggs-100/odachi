package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/biggs-100/odachi/internal/adapters/shellcmd"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/app/tasks"
	verifyapp "github.com/biggs-100/odachi/internal/app/verify"
	"github.com/biggs-100/odachi/internal/domain/change"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// runVerify runs the independent verifier of the current tree and stores the
// record it answers. It composes the question from what the project already
// wrote -the requirement, the promises, the risk the commits declared- so the
// verifier reads the human's words and not a summary of them.
func runVerify(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi verify", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		execFlag    string
		modelFlag   string
		featureFlag string
		timeout     int
	)

	flags.StringVar(&execFlag, "exec", "", "run this command with the prompt on stdin (and {prompt} as a path to it) and store the record it answers")
	flags.StringVar(&modelFlag, "model", "", "model that replaces {model} in --exec (default: the verify key in odd/review.toml, or the session's)")
	flags.IntVar(&timeout, "timeout", verifyapp.DefaultTimeout, "seconds the verifier may take")
	// The newest document is the default, as it always was; the flag exists for
	// the close that lands after a newer feature opened, where the words that have
	// to hold are the older feature's (0374). It is read as text because the number
	// a human copies from the task document is zero-padded, and an int flag reads a
	// leading zero as octal: 0374 would be 252.
	flags.StringVar(&featureFlag, "feature", "", "the feature number whose words the verifier reads, padded or not (default: the newest)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi verify -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi verify takes flags only (run odachi verify -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	feature, err := featureNumber(featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}

	opts := verifyapp.Options{
		Dir:            dir,
		Store:          storeRoot(dir),
		Exec:           execFlag,
		TimeoutSeconds: timeout,
		// The silence budgets are the adapter's own numbers, read from the
		// constants its clock uses: the sentence the verb prints and the clock
		// that stopped the run cannot drift apart.
		FirstOutput: shellcmd.FirstOutputTimeout,
		Idle:        shellcmd.IdleTimeout,
	}

	// The verifier's model is resolved here, where every other choice an option
	// carries is read: the flag, then the project's file, then the session. The
	// verb receives one identity and never asks which of the three answered.
	model, err := verifyModel(dir, execFlag, modelFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Model = model

	// The feature's own words. A project with no task document has nothing to
	// verify, and the verb says so instead of composing a prompt about nothing.
	current, err := tasks.Feature(osFiles{}, dir, feature)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Document = current.Rel
	opts.Requirement = firstRequirement(current.Doc)
	opts.DoneWhen = current.Doc.DoneWhen
	opts.Risks = declaredRisks(dir, current.Doc.Base)

	result := verifyapp.Run(opts, osFiles{}, gitRepo{}, osShell{})

	for _, line := range result.Lines {
		_, _ = fmt.Fprintln(stdout, line)
	}
	if result.Code != verifyapp.CodeOK {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(result.Message))
	}
	return result.Code
}

// verifyModel resolves the identity the verifier command runs with: the flag
// wins, the project's file comes next, and the session's model is the last resort.
// The bare form asks nobody, so it pays no probe and reads no file; only a typed
// --model is kept, because the verb refuses a model that would change nothing.
//
// A command that does not carry {model} cannot use any of them: reading the
// project's key there would hand the verb a model it never had, and the verb
// would refuse a run that worked yesterday and blame a value the human did not
// type (the review's critical finding).
func verifyModel(dir, execFlag, name string) (string, error) {
	model := strings.TrimSpace(name)
	if strings.TrimSpace(execFlag) == "" || !strings.Contains(execFlag, verifyapp.ModelToken) {
		return model, nil
	}
	if model == "" {
		config, err := reviewapp.Config(dir, osFiles{}, reviewModeCodec{})
		if err != nil {
			return "", err
		}
		model = strings.TrimSpace(config.Verify)
	}
	if model == "" {
		model = hostModel{}.Model(dir)
	}
	return model, nil
}

// firstRequirement is R1 when the document carries it, and the first requirement
// otherwise: the verifier reads the human's sentence, never a rewrite of it.
//
// The sentence is the one the human gave last. `ask --change` keeps R1 as it is and
// writes their new words to the history, so a verifier that read R1 alone would
// judge a clause they already dropped and refuse a tree nobody disputes (0379).
func firstRequirement(doc taskdoc.TaskDoc) string {
	id, text := "", ""
	for _, requirement := range doc.Requirements {
		if strings.EqualFold(strings.TrimSpace(requirement.ID), "R1") {
			id, text = requirement.ID, requirement.Text
			break
		}
	}
	if text == "" && len(doc.Requirements) > 0 {
		id, text = doc.Requirements[0].ID, doc.Requirements[0].Text
	}
	if text == "" {
		return ""
	}
	for _, event := range doc.Events() {
		if event.Kind != taskdoc.KindChange || !strings.EqualFold(strings.TrimSpace(event.ID), strings.TrimSpace(id)) {
			continue
		}
		if change := strings.TrimSpace(event.Text); change != "" {
			text = change
		}
	}
	return text
}

// declaredRisks is what the feature's commits said they can hurt. A repository
// that cannot answer, or a range with no readable declaration, asks for no
// verification: the ready note is where an unreadable line is named, and this verb
// does not judge it a second time.
func declaredRisks(dir, base string) []string {
	if strings.TrimSpace(base) == "" {
		return nil
	}
	messages, err := gitRepo{}.Messages(dir, base)
	if err != nil {
		return nil
	}
	risk, err := change.ParseRisk(messages)
	if err != nil {
		return nil
	}
	return risk.Named
}
