package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/shellcmd"
	reviewapp "github.com/biggs-100/odachi/internal/app/review"
	"github.com/biggs-100/odachi/internal/app/start"
	"github.com/biggs-100/odachi/internal/app/tasks"
	verifyapp "github.com/biggs-100/odachi/internal/app/verify"
	"github.com/biggs-100/odachi/internal/domain/change"
	reviewdomain "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// verifySilence turns --silence-seconds into the two silence budgets the probe
// takes; zero disables the silence clock and leaves --timeout as the only stop.
func verifySilence(seconds int) (time.Duration, time.Duration, error) {
	if seconds < 0 {
		return 0, 0, fmt.Errorf("--silence-seconds must be zero or more seconds (0 disables the silence clock)")
	}
	budget := time.Duration(seconds) * time.Second
	return budget, budget, nil
}

// splitNames reads a comma-separated flag into the names it carries, in order,
// without blanks: the probe wants names, not a sentence.
func splitNames(list string) []string {
	var names []string
	for _, name := range strings.Split(list, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// RunVerify runs the independent verifier of the current tree and stores the
// record it answers. It composes the question from what the project already
// wrote -the requirement, the promises, the risk the commits declared- so the
// verifier reads the human's words and not a summary of them.
func RunVerify(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi verify", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		execFlag    string
		ModelFlag   string
		featureFlag string
		stepFlag    string
		passEnvFlag string
		timeout     int
		silence     int
	)

	flags.StringVar(&execFlag, "exec", "", "run this command with the prompt on stdin (and {prompt} as a path to it) and store the record it answers")
	flags.StringVar(&ModelFlag, "model", "", "model that replaces {model} in --exec (default: the verify key in odd/review.toml, or the session's)")
	flags.StringVar(&passEnvFlag, "pass-env", "", "comma-separated environment names the verifier may inherit; the probe keeps its clean environment for every other name")
	flags.IntVar(&silence, "silence-seconds", int(shellcmd.FirstOutputTimeout/time.Second), "seconds the verifier may stay silent before the silence clock stops it (0 disables the silence clock and leaves --timeout as the only stop; process-tree CPU progress counts as work)")
	flags.IntVar(&timeout, "timeout", verifyapp.DefaultTimeout, "seconds the verifier may take")
	// The newest document is the default, as it always was; the flag exists for
	// the close that lands after a newer feature opened, where the words that have
	// to hold are the older feature's (0374). It is read as text because the number
	// a human copies from the task document is zero-padded, and an int flag reads a
	// leading zero as octal: 0374 would be 252.
	flags.StringVar(&featureFlag, "feature", "", "the feature number whose words the verifier reads, padded or not (default: the newest)")
	flags.StringVar(&stepFlag, "step", "", "the step that closes, judged alone with its tied requirement (default: the whole feature)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("verify", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi verify -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi verify takes flags only (run odachi verify -h)\n", flags.Arg(0))
		return start.CodeBlocked
	}
	feature, err := FeatureNumber(featureFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}

	firstOutput, idle, silenceErr := verifySilence(silence)
	if silenceErr != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(silenceErr.Error())+"; run odachi verify -h to see the flags")
		return start.CodeBlocked
	}
	opts := verifyapp.Options{
		Dir:            dir,
		Store:          StoreRoot(dir),
		Exec:           execFlag,
		PassEnv:        splitNames(passEnvFlag),
		TimeoutSeconds: timeout,
		// The silence budgets come from one flag so a human sets one number;
		// the shipped default is the adapter's own constant.
		FirstOutput: firstOutput,
		Idle:        idle,
	}

	// The feature's own words. A project with no task document has nothing to
	// verify, and the verb says so instead of composing a prompt about nothing.
	// The document is read before the model is resolved so a --step the document
	// does not declare is refused on the question itself, before anyone is paid
	// to answer it.
	current, err := tasks.Feature(Disk(dir), dir, feature)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Document = current.Rel
	if strings.TrimSpace(stepFlag) != "" {
		// --step scopes the question to one step of this document (--feature
		// picked the document above): the verifier reads that step and the
		// requirement it cites, and the feature's promises are not fed at all.
		scope, err := verifyStep(current.Doc, stepFlag)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
			return start.CodeBlocked
		}
		opts.StepID = scope.ID
		opts.StepText = scope.Text
		opts.StepRequirementID = scope.RequirementID
		opts.StepRequirement = scope.Requirement
	} else {
		opts.Requirement = firstRequirement(current.Doc)
		opts.DoneWhen = current.Doc.DoneWhen
	}
	opts.Risks = declaredRisks(dir, current.Doc.Base)
	opts.Base = strings.TrimSpace(current.Doc.Base)
	if opts.Base != "" {
		gitAdapter := Git{}
		_, changed, diff, err := gitAdapter.Candidate(dir, opts.Base)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "odachi: could not read the change against base "+opts.Base+": "+OneLine(err.Error())+"; the verifier was not started: check the base and run odachi verify again")
			return start.CodeBlocked
		}
		opts.Changed = changed
		opts.Diff = diff
	}

	// The verifier's model is resolved here, where every other choice an option
	// carries is read: the flag, then the project's file, then the session. The
	// verb receives one identity and never asks which of the three answered.
	model, err := verifyModel(dir, execFlag, ModelFlag)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	opts.Model = model

	stopStatus := func() {}
	if strings.TrimSpace(execFlag) != "" {
		stopStatus = trackRun(dir, "verify", execFlag)
	}
	defer stopStatus()
	result := verifyapp.Run(opts, Disk(dir), Git{}, Shell{})

	// A verifier is a second reading only when it is another judge: the same
	// weights answering the question is one opinion written twice. It is a
	// statement, not a refusal - a single-model machine can still verify, and
	// the line is what keeps the record honest (0048).
	if result.Code == verifyapp.CodeOK {
		if line := singleModelLine(model, HostModel{}.Model(dir)); line != "" {
			result.Lines = append(result.Lines, line)
		}
	}

	for _, line := range redactDiagnostics(result.Lines) {
		_, _ = fmt.Fprintln(stdout, line)
	}
	if result.Code != verifyapp.CodeOK {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(redactDiagnostic(result.Message)))
	}
	return result.Code
}

// singleModelLine is the honest line when the verifier shares the session's
// weights: the same judge answering twice is one opinion written twice, not
// two (0048). It is empty when either identity is unknown or they differ.
func singleModelLine(verifier, session string) string {
	session = strings.TrimSpace(session)
	if session == "" || reviewdomain.ModelIdentity(verifier) != reviewdomain.ModelIdentity(session) {
		return ""
	}
	return "one model: the verifier is the session model (" + session + "), so this is a second reading, not a second opinion; name another model in odd/review.toml when you want evidence instead"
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
		config, err := reviewapp.Config(dir, Disk(dir), ReviewModeCodec{})
		if err != nil {
			return "", err
		}
		model = strings.TrimSpace(config.Verify)
	}
	if model == "" {
		model = HostModel{}.Model(dir)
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
	return changedRequirementWords(doc, id, text)
}

// changedRequirementWords is what the human's requirement became: the last
// `ask --change` for that id wins, over the words the document still carries.
func changedRequirementWords(doc taskdoc.TaskDoc, id, text string) string {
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

// requirementWords is one requirement's current words: what the document
// carries, as changed by the human since.
func requirementWords(doc taskdoc.TaskDoc, id string) string {
	text := ""
	for _, requirement := range doc.Requirements {
		if strings.EqualFold(strings.TrimSpace(requirement.ID), strings.TrimSpace(id)) {
			text = requirement.Text
			break
		}
	}
	return changedRequirementWords(doc, id, text)
}

// verifyStepScope is the one step a scoped verification judges: its own words
// and the requirement it cites, in the document's spelling.
type verifyStepScope struct {
	ID            string
	Text          string
	RequirementID string
	Requirement   string
}

// verifyStep resolves a --step id inside the document the verifier reads. An
// id the document does not declare -unknown or malformed- is refused naming
// the steps it does declare, so the flag can be fixed without opening the file.
func verifyStep(doc taskdoc.TaskDoc, id string) (verifyStepScope, error) {
	wanted := strings.TrimSpace(id)
	for _, step := range doc.Steps {
		if !strings.EqualFold(strings.TrimSpace(step.ID), wanted) {
			continue
		}
		scope := verifyStepScope{
			ID:            strings.TrimSpace(step.ID),
			Text:          strings.TrimSpace(step.Text),
			RequirementID: strings.TrimSpace(step.Requirement),
		}
		if scope.RequirementID != "" {
			scope.Requirement = requirementWords(doc, scope.RequirementID)
		}
		return scope, nil
	}
	return verifyStepScope{}, fmt.Errorf("unknown step: %q; steps available: %s", wanted, verifyStepIDs(doc.Steps))
}

// verifyStepIDs lists a document's step ids for a refusal, or "none" when it
// declares no step at all.
func verifyStepIDs(steps []taskdoc.Step) string {
	if len(steps) == 0 {
		return "none"
	}
	ids := make([]string, 0, len(steps))
	for _, step := range steps {
		ids = append(ids, strings.TrimSpace(step.ID))
	}
	return strings.Join(ids, ", ")
}

// declaredRisks is what the feature's commits said they can hurt. A repository
// that cannot answer, or a range with no readable declaration, asks for no
// verification: the ready note is where an unreadable line is named, and this verb
// does not judge it a second time.
func declaredRisks(dir, base string) []string {
	if strings.TrimSpace(base) == "" {
		return nil
	}
	messages, err := Git{}.Messages(dir, base)
	if err != nil {
		return nil
	}
	risk, err := change.ParseRisk(messages)
	if err != nil {
		return nil
	}
	return risk.Named
}
