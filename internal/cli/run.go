package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/adapters/commandcode"
	"github.com/biggs-100/odachi/internal/adapters/gitx"
	"github.com/biggs-100/odachi/internal/adapters/opencode"
	"github.com/biggs-100/odachi/internal/app/delegate"
	grantapp "github.com/biggs-100/odachi/internal/app/grant"
	"github.com/biggs-100/odachi/internal/app/lease"
	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/app/runview"
	"github.com/biggs-100/odachi/internal/app/start"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
	rundomain "github.com/biggs-100/odachi/internal/domain/run"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// runUsageLine names every top-level `odachi run` action. It is printed whenever
// the action, flags or identity are wrong; dispatch's detailed usage line names
// the additional flags its fresh attempt requires.
const runUsageLine = "usage: odachi run <status|next|events|dispatch> --run <id> [--json]"
const RunDispatchUsageLine = "usage: odachi run dispatch --run <id> --expected <n> --key <key> --role worker [--runtime opencode|commandcode] [--model <id>] [--json]"

const (
	RunActionStatus   = "status"
	runActionNext     = "next"
	runActionEvents   = "events"
	RunActionDispatch = "dispatch"
)

// RunFutureActions is the closed set of mutating actions `run` still refuses
// before their coordinator step lands. Dispatch is implemented; every other
// domain command and the recovery verb fails closed as a needs-decision. The
// set is derived from rundomain.Allowed instead of repeated here, so a future
// domain verb cannot drift from the dispatcher.
var RunFutureActions = runDomainActions()

// runDomainActions unions the commands every state accepts. Status, next and
// events are reads; dispatch is implemented separately and removed below.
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
	delete(actions, string(rundomain.CommandDispatch))
	// abort is the coordinator's own record of a failed dispatch, not a verb a
	// human runs: dispatching records it, so it never becomes a CLI suggestion.
	delete(actions, string(rundomain.CommandAbort))
	return actions
}

// RunRun dispatches the three read-only projections and managed worker dispatch.
// Status, next and events never touch a model, spawn an actor or run a suggested
// command; dispatch is the one explicit mutation this verb implements.
func RunRun(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "odachi: run needs an action; "+runUsageLine)
		return start.CodeBlocked
	}
	if args[0] == "-h" || args[0] == "--help" {
		_, _ = fmt.Fprintln(stdout, runUsageLine)
		return start.CodeOK
	}
	action := args[0]
	if action == RunActionDispatch {
		return runDispatch(dir, args[1:], stdout, stderr)
	}
	switch action {
	case RunActionStatus, runActionNext, runActionEvents:
	default:
		if _, future := RunFutureActions[action]; future {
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
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; run odachi run -h to see the flags")
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; %s\n", flags.Arg(0), runUsageLine)
		return start.CodeBlocked
	}

	// The store is resolved before the identity is checked so the refusal that
	// names a missing --run can also name where the runs live.
	root, err := store.Root(dir, Git{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error())+"; odachi run needs the clone's store, so run it inside a git repository")
		return start.CodeBlocked
	}
	runsRoot := store.Path(root, store.Runs)

	if strings.TrimSpace(runID) == "" {
		_, _ = fmt.Fprintf(stderr, "odachi: --run <id> is required: the runs live under %s; %s\n", runsRoot, runUsageLine)
		return start.CodeBlocked
	}
	id, err := rundomain.ParseRunID(runID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "odachi: --run %q is not a canonical run id: %s; the runs live under %s\n", runID, OneLine(err.Error()), runsRoot)
		return start.CodeBlocked
	}

	journal, err := runstore.Reconstruct(runsRoot, id)
	if err != nil {
		return reportRunFailure(runview.Failure(id, err), asJSON, stdout, stderr)
	}
	switch action {
	case RunActionStatus:
		return reportRunStatus(runview.Status(journal), asJSON, stdout, stderr)
	case runActionNext:
		return reportRunNext(runview.Next(journal), asJSON, stdout, stderr)
	default:
		return reportRunEvents(runview.Events(journal), asJSON, stdout, stderr)
	}
}

// RunGit is the production lease and fence edge. The embedded adapter already
// owns repository resolution; these three methods add detached worktrees and
// change enumeration without another filesystem or process implementation.
type RunGit struct{ Git }

func (RunGit) AddDetachedWorktree(root, path, base string) error {
	return gitx.AddDetachedWorktree(root, path, base)
}
func (RunGit) RemoveWorktree(root, path string) error { return gitx.RemoveWorktree(root, path) }
func (RunGit) Changes(ctx context.Context, dir, baseTree string) ([]domainlease.Change, error) {
	return gitx.WorktreeChanges(ctx, dir, baseTree)
}

type runLeaseCreator struct{ deps lease.Deps }

func (creator runLeaseCreator) Create(request lease.Request) (lease.Lease, error) {
	return lease.Create(request, creator.deps)
}

type RunLeaseCloser struct {
	Dir       string
	StoreRoot string
	Deps      lease.Deps
}

func (closer RunLeaseCloser) Close(ctx context.Context, request lease.CloseRequest) (lease.Outcome, error) {
	return lease.Close(ctx, closer.Dir, request, lease.Recovery{
		Git: closer.Deps.Git, Files: closer.Deps.Files, Attempts: lease.NewJournal(closer.StoreRoot),
	})
}

type runFreshRuntime struct{ adapter *opencode.Adapter }

func (runtime runFreshRuntime) StartFresh(ctx context.Context, request delegate.FreshRequest) (delegate.FreshHandle, error) {
	worker, err := runtime.adapter.StartFresh(ctx, opencode.WorkerRequest{Dir: request.Dir, Model: request.Model})
	if err != nil {
		return nil, err
	}
	return RunFreshHandle{Worker: worker}, nil
}

type RunFreshHandle struct{ Worker *opencode.Worker }

func (handle RunFreshHandle) Session() delegate.Session {
	session := handle.Worker.Session()
	return delegate.Session{ID: session.ID, Model: session.Model.String()}
}

func (handle RunFreshHandle) Execute(ctx context.Context, request delegate.WorkerExecutionRequest) (delegate.HandleResult, error) {
	result, err := handle.Worker.Execute(ctx, opencode.WorkerExecutionRequest{Prompt: request.Prompt})
	if errors.Is(err, opencode.ErrExit) && !errors.Is(err, opencode.ErrTimeout) && !errors.Is(err, opencode.ErrCanceled) {
		if exit, ok := errors.AsType[*opencode.ExitError](err); ok {
			return delegate.HandleResult{ExitCode: exit.Code}, err
		}
	}
	if err != nil {
		return delegate.HandleResult{}, err
	}
	return delegate.HandleResult{Output: result.Text, Model: result.Observed.String()}, nil
}

// runCommandCodeFreshRuntime adapts the Command Code ACP worker to the managed
// dispatch boundary. One handle owns one fresh session and one prompt.
type runCommandCodeFreshRuntime struct{ adapter *commandcode.Adapter }

func (runtime runCommandCodeFreshRuntime) StartFresh(ctx context.Context, request delegate.FreshRequest) (delegate.FreshHandle, error) {
	worker, err := runtime.adapter.StartFresh(ctx, commandcode.WorkerRequest{Dir: request.Dir, Model: request.Model})
	if err != nil {
		return nil, err
	}
	return RunCommandCodeFreshHandle{Worker: worker}, nil
}

// RunCommandCodeFreshHandle is the delegate.FreshHandle of one Command Code
// worker. It maps the typed exit failure to the exit code the coordinator reads.
type RunCommandCodeFreshHandle struct{ Worker *commandcode.Worker }

func (handle RunCommandCodeFreshHandle) Session() delegate.Session {
	session := handle.Worker.Session()
	return delegate.Session{ID: session.ID, Model: session.Model.String()}
}

func (handle RunCommandCodeFreshHandle) Execute(ctx context.Context, request delegate.WorkerExecutionRequest) (delegate.HandleResult, error) {
	result, err := handle.Worker.Execute(ctx, commandcode.WorkerExecutionRequest{Prompt: request.Prompt})
	if errors.Is(err, commandcode.ErrExit) && !errors.Is(err, commandcode.ErrTimeout) && !errors.Is(err, commandcode.ErrCanceled) {
		if exit, ok := errors.AsType[*commandcode.ExitError](err); ok {
			return delegate.HandleResult{ExitCode: exit.Code}, err
		}
	}
	if err != nil {
		return delegate.HandleResult{}, err
	}
	return delegate.HandleResult{Output: result.Text, Model: result.Observed.String()}, nil
}

// dispatchRuntimeFactory resolves the runtime a dispatch named. Validation of
// the name happens before this is called, and production builds only the
// adapter that was chosen.
type dispatchRuntimeFactory func(name string) (delegate.FreshRuntime, error)

func productionDispatchRuntime(name string) (delegate.FreshRuntime, error) {
	switch name {
	case delegate.RuntimeCommandCode:
		return runCommandCodeFreshRuntime{adapter: commandcode.New(commandcode.ExecRunner{}, commandcode.PolicyWorker)}, nil
	case delegate.RuntimeOpenCode:
		return runFreshRuntime{adapter: opencode.New(opencode.ExecRunner{})}, nil
	default:
		return nil, fmt.Errorf("runtime %q is not supported; the runtimes are opencode and commandcode", name)
	}
}

// runDispatch parses and wires one managed worker dispatch. It never starts a
// run: the journal must already be Planned, and the application reconciles the
// idempotency key before creating a lease, grant or fresh session.
func runDispatch(dir string, args []string, stdout, stderr io.Writer) int {
	return runDispatchWithWriters(dir, args, stdout, stderr,
		productionDispatchRuntime,
		func(root string) delegate.LeaseCloser {
			return RunLeaseCloser{Dir: dir, StoreRoot: root, Deps: lease.Deps{Git: RunGit{}, Files: lease.Disk{}, Now: time.Now}}
		})
}

func RunDispatchWithBoundaries(dir string, args []string, runtime delegate.FreshRuntime, closer func(string) delegate.LeaseCloser) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := runDispatchWithWriters(dir, args, &stdout, &stderr, func(string) (delegate.FreshRuntime, error) {
		return runtime, nil
	}, closer)
	return code, stdout.String(), stderr.String()
}

func runDispatchWithWriters(dir string, args []string, stdout, stderr io.Writer, runtimeFor dispatchRuntimeFactory, closer func(string) delegate.LeaseCloser) int {
	flags := flag.NewFlagSet("odachi run dispatch", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var (
		runID    string
		expected uint64
		key      string
		role     string
		runtime  string
		model    string
		asJSON   bool
	)
	flags.StringVar(&runID, "run", "", "canonical run identity")
	flags.Uint64Var(&expected, "expected", 0, "expected journal revision")
	flags.StringVar(&key, "key", "", "idempotency key for this dispatch")
	flags.StringVar(&role, "role", "", "worker")
	flags.StringVar(&runtime, "runtime", delegate.RuntimeOpenCode, "opencode | commandcode")
	flags.StringVar(&model, "model", "", "optional planned provider/model identity")
	flags.BoolVar(&asJSON, "json", false, "machine output")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(stdout, RunDispatchUsageLine)
			return start.CodeOK
		}
		_, _ = fmt.Fprintln(stderr, "odachi: invalid flag: "+OneLine(err.Error())+"; "+RunDispatchUsageLine)
		return start.CodeBlocked
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "odachi: extra argument: %s; %s\n", flags.Arg(0), RunDispatchUsageLine)
		return start.CodeBlocked
	}
	if strings.TrimSpace(runID) == "" || expected == 0 || strings.TrimSpace(key) == "" || strings.TrimSpace(role) == "" {
		_, _ = fmt.Fprintf(stderr, "odachi: --run, --expected, --key and --role are required; %s\n", RunDispatchUsageLine)
		return start.CodeBlocked
	}
	id, err := rundomain.ParseRunID(runID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "odachi: --run %q is not a canonical run id; %s\n", runID, RunDispatchUsageLine)
		return start.CodeBlocked
	}
	idempotencyKey, err := rundomain.ParseIdempotencyKey(key)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "odachi: --key %q is not a canonical idempotency key; %s\n", key, RunDispatchUsageLine)
		return start.CodeBlocked
	}
	if role != string(rundomain.RoleWorker) {
		_, _ = fmt.Fprintf(stderr, "odachi: --role %q is not supported; T1 dispatches workers only; %s\n", role, RunDispatchUsageLine)
		return start.CodeBlocked
	}
	if runtime != delegate.RuntimeOpenCode && runtime != delegate.RuntimeCommandCode {
		_, _ = fmt.Fprintf(stderr, "odachi: --runtime %q is not supported; the runtimes are opencode and commandcode; %s\n", runtime, RunDispatchUsageLine)
		return start.CodeBlocked
	}
	freshRuntime, err := runtimeFor(runtime)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error())+"; "+RunDispatchUsageLine)
		return start.CodeBlocked
	}
	root, err := store.Root(dir, Git{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(err.Error())+"; odachi run dispatch needs the clone's store")
		return start.CodeBlocked
	}
	grantStore, err := grantapp.NewFileStore(root)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "odachi: could not open the grant store: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	leaseDeps := lease.Deps{Git: RunGit{}, Files: lease.Disk{}, Now: time.Now}
	result := delegate.Dispatch(context.Background(), delegate.DispatchOptions{
		Dir: dir, StoreRoot: root, RunID: id, Expected: rundomain.Revision(expected),
		Key: idempotencyKey, Role: rundomain.RoleWorker, Runtime: runtime, Model: model,
	}, delegate.DispatchDeps{
		Files: Disk(dir), Grants: grantapp.NewService(grantStore),
		Leases:  runLeaseCreator{deps: leaseDeps},
		Trees:   RunGit{},
		Closer:  closer(root),
		Runtime: freshRuntime, Enforcer: lease.Enforcer{Worktrees: RunGit{}},
		Reconstruct: runstore.Reconstruct, Apply: runstore.Apply,
		Now: time.Now, Lock: &Lock{},
	})
	return reportRunDispatch(result, id, asJSON, stdout, stderr)
}

type runDispatchReport struct {
	Code           int                `json:"code"`
	Message        string             `json:"message"`
	Notice         string             `json:"notice,omitempty"`
	RunID          string             `json:"run_id"`
	State          string             `json:"state,omitempty"`
	Revision       uint64             `json:"revision,omitzero"`
	Replayed       bool               `json:"replayed"`
	PartialSuccess bool               `json:"partial_success,omitzero"`
	Aborted        bool               `json:"aborted,omitzero"`
	Abort          *rundomain.Abort   `json:"abort,omitempty"`
	Attempt        *rundomain.Attempt `json:"attempt,omitempty"`
	Grant          string             `json:"grant,omitempty"`
	Session        string             `json:"session,omitempty"`
	Worktree       string             `json:"worktree,omitempty"`
	Output         string             `json:"output,omitempty"`
	ExitCode       int                `json:"exit_code,omitzero"`
	Cleanup        *lease.Outcome     `json:"cleanup,omitempty"`
}

// reportRunDispatch prints one dispatch. runID is the identity the caller named:
// an early refusal carries no run in its result, and the human still asked about
// this one.
func reportRunDispatch(result delegate.DispatchResult, runID rundomain.RunID, asJSON bool, stdout, stderr io.Writer) int {
	report := runDispatchReport{
		Code: result.Code, Message: result.Message, Notice: result.Notice, RunID: runID.String(),
		Replayed: result.Replayed, PartialSuccess: result.PartialSuccess,
		Aborted: result.Aborted, Abort: result.Abort,
		Output: result.Output, ExitCode: result.ExitCode,
	}
	if result.Run.Revision != 0 {
		report.State = result.Run.State.String()
		report.Revision = uint64(result.Run.Revision)
	}
	if result.Attempt.ID.Validate() == nil {
		report.Attempt = new(result.Attempt)
		report.Grant = result.Attempt.Grant.String()
		report.Session = string(result.Attempt.Session)
	}
	if result.Lease.Worktree != "" {
		report.Worktree = result.Lease.Worktree
	}
	if result.Cleanup.ID != (domainlease.ID{}) || result.Cleanup.Kind != domainlease.KindNone || result.Cleanup.WorktreeRemoved || result.Cleanup.RecordRemoved || result.Cleanup.Detail != "" {
		report.Cleanup = new(result.Cleanup)
	}
	if asJSON {
		return writeRunJSON(report, result.Code, stdout, stderr)
	}
	// The lock's announcement comes before the verb's own answer: taking over an
	// abandoned lock is something the human has to know, even when the dispatch
	// then blocks.
	if report.Notice != "" {
		_, _ = fmt.Fprintln(stdout, report.Notice)
	}
	if result.Aborted && result.Abort != nil {
		_, _ = fmt.Fprintf(stderr, "abort: %s · %s\n", result.Abort.Stage, result.Abort.Reason)
	}
	if result.Code != start.CodeOK {
		_, _ = fmt.Fprintln(stderr, "odachi: "+result.Message)
		return result.Code
	}
	_, _ = fmt.Fprintf(stdout, "run: %s\nstate: %s · revision %d\nattempt: %s · %s\n",
		report.RunID, report.State, report.Revision, result.Attempt.ID, result.Attempt.Outcome)
	if report.Replayed {
		_, _ = fmt.Fprintln(stdout, "replayed: yes")
	}
	if report.Worktree != "" {
		_, _ = fmt.Fprintln(stdout, "worktree: "+report.Worktree)
	}
	_, _ = fmt.Fprintln(stdout, result.Message)
	return result.Code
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
	_, _ = fmt.Fprintln(stderr, "odachi: "+OneLine(view.Detail))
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
	if view.Abort != nil {
		lines = append(lines, fmt.Sprintf("abort: %s · attempt %s · lease %s", view.Abort.Stage, view.Abort.Attempt, view.Abort.Lease))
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
		_, _ = fmt.Fprintln(stderr, "odachi: could not build the JSON output: "+OneLine(err.Error()))
		return start.CodeBlocked
	}
	_, _ = fmt.Fprintln(stdout, string(data))
	return code
}
