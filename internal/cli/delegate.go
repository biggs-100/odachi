package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	delegateapp "github.com/biggs-100/odachi/internal/app/delegate"
	"github.com/biggs-100/odachi/internal/app/start"
	rundomain "github.com/biggs-100/odachi/internal/domain/run"
)

// craftResolver answers the delegation's two questions with the same order every
// client reads: the project's copy first, then the one the machine keeps.
type craftResolver struct{ dir string }

func (r craftResolver) Path(name string) (string, bool) { return CraftPath(r.dir, name) }
func (r craftResolver) Names() []string                 { return CraftNames(r.dir) }

// DelegateReasonHelp names the writer reasons a delegation accepts. This verb
// prepares a writer, so the explorer and per-action reasons its sibling roles take
// can never apply, and a help that offered them would send a parent into a refusal.
// The text is derived from the domain names so the two cannot drift apart.
const DelegateReasonHelp = "named delegation reason: " +
	string(rundomain.ReasonIndependentParallelism) + "|" + string(rundomain.ReasonContextBackstop) + "|" + string(rundomain.ReasonBoundedStep)

// RunDelegate composes the prompt a parent hands a delegated worker and the
// mission the run records. The task doc and the step are the input; the skills
// are the ones the plan recorded and the reason, trigger and return bound are
// required, so the parent cannot hand over a mission it did not name.
func RunDelegate(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("odachi delegate", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		step        string
		surfaces    StringList
		commands    StringList
		reason      string
		trigger     string
		returnBound int
	)

	flags.StringVar(&step, "step", "", "T<n> of the delegated step to hand over")
	flags.Var(&surfaces, "surface", "path the worker may edit (repeatable)")
	flags.Var(&commands, "command", "verification command the worker runs (repeatable)")
	flags.StringVar(&reason, "reason", "", DelegateReasonHelp)
	flags.StringVar(&trigger, "trigger", "", "the evidence that launched this delegation")
	flags.IntVar(&returnBound, "return-bound", 0, "approximate tokens the worker may return (1..8192)")

	// The documented shape starts with the task doc, so a leading argument is
	// the document and the flags may come after it.
	taskDoc := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		taskDoc = args[0]
		args = args[1:]
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			UsageFor("delegate", stdout)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi delegate -h to see the flags")
		return start.CodeBlocked
	}

	rest := flags.Args()
	if taskDoc == "" && len(rest) == 1 {
		taskDoc = rest[0]
		rest = nil
	}
	switch {
	case taskDoc == "":
		_, _ = fmt.Fprintln(stderr, `odachi: missing the task doc: write odachi delegate odd/tasks/<file>.md --step T1`)
		return start.CodeBlocked
	case len(rest) > 0:
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; odachi delegate takes one task doc\n", rest[0])
		return start.CodeBlocked
	}

	_, result := delegateapp.PrepareMission(delegateapp.Options{
		Dir:         dir,
		TaskDoc:     taskDoc,
		Step:        step,
		Surfaces:    surfaces,
		Commands:    commands,
		Reason:      rundomain.Reason(reason),
		Trigger:     trigger,
		ReturnBound: returnBound,
		Resolver:    craftResolver{dir: dir},
	}, Disk(dir))

	if result.Code != delegateapp.CodeOK {
		_, _ = fmt.Fprintln(stderr, "odachi: "+result.Message)
		return result.Code
	}
	_, _ = fmt.Fprint(stdout, result.Prompt)
	return start.CodeOK
}
