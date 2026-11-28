package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/app/runview"
	"github.com/biggs-100/odachi/internal/app/start"
	rundomain "github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// runUsageLine is the one shape `odachi run` accepts. It is printed whenever the
// action, the flags or the identity are wrong, so a human reads the same line
// from every refusal (0366).
const runUsageLine = "usage: odachi run <status|next|events> --run <id> [--json]"

const (
	runActionStatus = "status"
	runActionNext   = "next"
	runActionEvents = "events"
)

// runFutureActions is the closed set of mutating actions `run` recognizes
// before their coordinator step lands: every command a run state accepts, plus
// the one verb a refusal names for a journal that cannot be proven. A
// recognized name fails closed as a needs-decision; an unknown word stays a
// typo. The set is derived from rundomain.Allowed instead of repeated here, so
// a domain verb cannot drift from the dispatcher; run_test.go derives the same
// set independently from the domain and runstore.RecoveryCommand (0366 T9).
var runFutureActions = runDomainActions()

// runDomainActions unions the commands every state accepts. status, next and
// events are the read-only, implemented actions, so they never enter this set.
func runDomainActions() map[string]struct{} {
	actions := make(map[string]struct{})
	for state := rundomain.StateAuthorized; state <= rundomain.StateInvalidated; state++ {
		for _, kind := range rundomain.Allowed(state) {
			actions[string(kind)] = struct{}{}
		}
	}
	// recover is the one action no state accepts: it is the verb a refusal
	// prints for a journal that cannot be proven.
	actions["recover"] = struct{}{}
	return actions
}

// runRun reads one proven journal and projects it without moving it. The reads
// are `status`, `next` and `events`: none of them touches a model, spawns an
// actor or runs the command it suggests.
func runRun(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: run needs an action; "+runUsageLine)
		return start.CodeBlocked
	}
	if args[0] == "-h" || args[0] == "--help" {
		_, _ = fmt.Fprintln(stdout, runUsageLine)
		return start.CodeOK
	}
	action := args[0]
	switch action {
	case runActionStatus, runActionNext, runActionEvents:
	default:
		if _, future := runFutureActions[action]; future {
			// A verb `next` already prints is recognized before any flag is
			// parsed: the read-only milestone never executes it, and calling it
			// unknown would send the human into a dead end.
			_, _ = fmt.Fprintf(stderr, "odachi: %s is a future coordinator action; it is not implemented by the read-only run milestone, so nothing was moved; %s\n", action, runUsageLine)
			return runview.ExitBlocked
		}
		_, _ = fmt.Fprintf(stderr, "odachi: %s is not an action of run; %s\n", action, runUsageLine)
		return start.CodeBlocked
	}

	flags := flag.NewFlagSet("odachi run "+action, flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		runID  string
		asJSON bool
	)
	flags.StringVar(&runID, "run", "", "canonical run identity the journal was started with")
	flags.BoolVar(&asJSON, "json", false, "machine output")

	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(stdout, runUsageLine)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+oneLine(err.Error())+"; run odachi run -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; %s\n", flags.Arg(0), runUsageLine)
		return start.CodeBlocked
	}

	// The store is resolved before the identity is checked so the refusal that
	// names a missing --run can also name where the runs live.
	root, err := store.Root(dir, gitRepo{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(err.Error())+"; odachi run needs the clone's store, so run it inside a git repository")
		return start.CodeBlocked
	}
	runsRoot := store.Path(root, store.Runs)

	if strings.TrimSpace(runID) == "" {
		_, _ = fmt.Fprintf(stderr, "odachi: --run <id> is required: the runs live under %s; %s\n", runsRoot, runUsageLine)
		return start.CodeBlocked
	}
	id, err := rundomain.ParseRunID(runID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "odachi: --run %q is not a canonical run id: %s; the runs live under %s\n", runID, oneLine(err.Error()), runsRoot)
		return start.CodeBlocked
	}

	journal, err := runstore.Reconstruct(runsRoot, id)
	if err != nil {
		return reportRunFailure(runview.Failure(id, err), asJSON, stdout, stderr)
	}
	switch action {
	case runActionStatus:
		return reportRunStatus(runview.Status(journal), asJSON, stdout, stderr)
	case runActionNext:
		return reportRunNext(runview.Next(journal), asJSON, stdout, stderr)
	default:
		return reportRunEvents(runview.Events(journal), asJSON, stdout, stderr)
	}
}

// runStatusReport is the JSON envelope of `run status`: the common code and
// message, with the view under its verb name (0366).
type runStatusReport struct {
	Code    int                `json:"code"`
	Message string             `json:"message"`
	Status  runview.StatusView `json:"status"`
}

// runNextReport is the JSON envelope of `run next`.
type runNextReport struct {
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Next    runview.NextView `json:"next"`
}

// runEventsReport is the JSON envelope of `run events`.
type runEventsReport struct {
	Code    int                `json:"code"`
	Message string             `json:"message"`
	Events  runview.EventsView `json:"events"`
}

// runFailureReport is the refusal a broken journal answers, with the stable
// cause, the proven revision when one exists, exactly one recovery command and
// the same exit the CLI returns (0366).
type runFailureReport struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	RunID    string `json:"run_id"`
	Cause    string `json:"cause"`
	Detail   string `json:"detail"`
	Revision uint64 `json:"revision,omitzero"`
	Recovery string `json:"recovery"`
	Exit     int    `json:"exit"`
}

func reportRunStatus(view runview.StatusView, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		report := runStatusReport{
			Code:    start.CodeOK,
			Message: fmt.Sprintf("run %s: %s at revision %d", view.RunID, view.State, view.Revision),
			Status:  view,
		}
		return writeRunJSON(report, start.CodeOK, stdout, stderr)
	}
	for _, line := range runStatusLines(view) {
		_, _ = fmt.Fprintln(stdout, line)
	}
	return start.CodeOK
}

func reportRunNext(view runview.NextView, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		report := runNextReport{
			Code:    view.Exit,
			Message: "next: " + view.Action,
			Next:    view,
		}
		return writeRunJSON(report, view.Exit, stdout, stderr)
	}
	for _, line := range runNextLines(view) {
		_, _ = fmt.Fprintln(stdout, line)
	}
	return view.Exit
}

func reportRunEvents(view runview.EventsView, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		report := runEventsReport{
			Code:    start.CodeOK,
			Message: fmt.Sprintf("%d proven events", view.Count),
			Events:  view,
		}
		return writeRunJSON(report, start.CodeOK, stdout, stderr)
	}
	for _, line := range runEventsLines(view) {
		_, _ = fmt.Fprintln(stdout, line)
	}
	return start.CodeOK
}

// reportRunFailure prints the refusal on stderr and returns its exit: 1 for a
// run that is not there, 2 for a journal that exists but cannot be proven.
func reportRunFailure(view runview.FailureView, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		report := runFailureReport{
			Code:     view.Exit,
			Message:  view.Detail,
			RunID:    view.RunID,
			Cause:    view.Cause,
			Detail:   view.Detail,
			Revision: view.Revision,
			Recovery: view.Recovery,
			Exit:     view.Exit,
		}
		return writeRunJSON(report, view.Exit, stdout, stderr)
	}
	_, _ = fmt.Fprintln(stderr, "odachi: "+oneLine(view.Detail))
	return view.Exit
}

// runStatusLines is the compact human picture: identity, state and revision,
// candidate, the ODD phase and route with its pending decision, and the block
// reason only when the run carries one (0366).
func runStatusLines(view runview.StatusView) []string {
	pending := "none"
	if view.PendingAttempt != "" {
		pending = view.PendingAttempt
	}
	decision := "no"
	if view.Routing.PendingDecision {
		decision = "yes"
	}
	lines := []string{
		"run: " + view.RunID,
		fmt.Sprintf("state: %s · revision %d (expected %d) · step %s", view.State, view.Revision, view.ExpectedRevision, view.Step),
		fmt.Sprintf("candidate: %s (base %s)", view.Candidate.Tree, view.Candidate.Base),
		fmt.Sprintf("phase: %s · route: %s · pending decision: %s", view.Routing.Phase, view.Routing.Route.Kind, decision),
		fmt.Sprintf("attempts: %d · corrections: %d · pending attempt: %s", len(view.Attempts), view.Corrections, pending),
	}
	if view.BlockReason != "" {
		lines = append(lines, "block reason: "+view.BlockReason)
	}
	return lines
}

// runNextLines names the one action, its exact command and why it follows. A
// terminal run has no command, so that line is omitted rather than left empty.
func runNextLines(view runview.NextView) []string {
	lines := []string{"action: " + view.Action}
	if view.Command != "" {
		lines = append(lines, "command: "+view.Command)
	}
	return append(lines, view.Description)
}

// runEventsLines prints the count and one bounded line per proven event.
func runEventsLines(view runview.EventsView) []string {
	lines := make([]string, 0, view.Count+1)
	lines = append(lines, fmt.Sprintf("events: %d", view.Count))
	for _, event := range view.Events {
		lines = append(lines, fmt.Sprintf("#%d %s · %s · %s", event.Sequence, event.Kind, event.State, event.Key))
	}
	return lines
}

// writeRunJSON marshals one envelope and returns the code it carries. A
// marshal failure is the only path that does not honour it: it blocks instead.
func writeRunJSON(payload any, code int, stdout, stderr io.Writer) int {
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+oneLine(err.Error()))
		return start.CodeBlocked
	}
	_, _ = fmt.Fprintln(stdout, string(data))
	return code
}
