// Package runview projects one proven run journal into read-only views.
//
// The projections are pure: they read no clock, disk, process or network and
// they never move a run. They exist so the CLI can print one JSON document whose
// field order, spelling and next command are stable across calls. The journal
// arrives already reconstructed by runstore; this package adds no proof of its
// own.
package runview

import (
	"errors"
	"strconv"

	"github.com/biggs-100/odachi/internal/app/runstore"
	"github.com/biggs-100/odachi/internal/domain/grant"
	"github.com/biggs-100/odachi/internal/domain/run"
)

// Exit codes a projected next action or failure names. They are part of the
// contract a human and a script read, so they are named here.
const (
	// ExitOK is a terminal or ready run with nothing left to refuse.
	ExitOK = 0
	// ExitBlocked is an unresolved or ambiguous run a human must inspect.
	ExitBlocked = 2
	// ExitMissingRun is a run that does not exist.
	ExitMissingRun = 1
)

// Cause tokens are stable so a script never parses prose.
const (
	CauseSnapshotMissing = "snapshot_missing"
	CauseSnapshotCorrupt = "snapshot_corrupt"
	CauseEventGap        = "event_gap"
	CausePartialTail     = "partial_tail"
	CauseForeignEntry    = "foreign_entry"
	CauseSchemaUnknown   = "schema_unknown"
	CauseUnknown         = "unknown"
)

const (
	ambiguousDescription = "an attempt is pending or the run is running; the outcome is ambiguous and must be inspected before settle"
	fallbackDescription  = "the run state needs inspection before any command"
	// pendingDecisionDescription is the refusal the domain already applies to
	// finish-inline and worker dispatch: a planned route that would implement
	// cannot move while a human decision is open. Read-only roles still run.
	pendingDecisionDescription = "a pending human decision blocks implementation; answer it before finish-inline or a worker dispatch"
)

// StatusView is the full read-only picture of one run: its identity, the
// authorization it was created with, the candidate it holds, its routing and
// the attempts recorded so far.
type StatusView struct {
	RunID            string            `json:"run_id"`
	Step             string            `json:"step"`
	State            string            `json:"state"`
	Revision         uint64            `json:"revision"`
	ExpectedRevision uint64            `json:"expected_revision"`
	Authorization    AuthorizationView `json:"authorization"`
	Candidate        CandidateView     `json:"candidate"`
	CandidateOrigin  string            `json:"candidate_origin"`
	Routing          RoutingView       `json:"routing"`
	BlockReason      string            `json:"block_reason,omitempty"`
	Corrections      int               `json:"corrections"`
	Attempts         []AttemptView     `json:"attempts"`
	PendingAttempt   string            `json:"pending_attempt,omitempty"`
	Abort            *AbortView        `json:"abort,omitempty"`
}

// AbortView is the durable record of a dispatch that failed before its attempt
// had authority: the exact lease it created and the stage it stopped at. It is
// the reason a blocked run carries and the only evidence cleanup reads.
type AbortView struct {
	Attempt    string   `json:"attempt"`
	Stage      string   `json:"stage"`
	Reason     string   `json:"reason"`
	Lease      string   `json:"lease"`
	Owner      string   `json:"owner"`
	BaseCommit string   `json:"base_commit"`
	BaseTree   string   `json:"base_tree"`
	Surfaces   []string `json:"surfaces"`
	CreatedAt  string   `json:"created_at"`
	OccurredAt string   `json:"occurred_at"`
	Grant      string   `json:"grant,omitempty"`
	Session    string   `json:"session,omitempty"`
}

// AuthorizationView is the human's authorization as the run stored it.
type AuthorizationView struct {
	Mode      string        `json:"mode"`
	Task      TaskView      `json:"task"`
	Candidate CandidateView `json:"candidate"`
	Surfaces  []string      `json:"surfaces"`
	Commands  []string      `json:"commands"`
	Policy    uint64        `json:"policy"`
	TimeoutNS int64         `json:"timeout_ns"`
}

// TaskView is the task document binding: the exact bytes and the step they plan.
type TaskView struct {
	Path        string `json:"path"`
	Digest      string `json:"digest"`
	Step        string `json:"step"`
	Requirement string `json:"requirement,omitempty"`
}

// CandidateView is one base and tree pair.
type CandidateView struct {
	Base string `json:"base"`
	Tree string `json:"tree"`
}

// RoutingView is the organic-delegation record.
type RoutingView struct {
	Phase           string       `json:"phase"`
	Evidence        EvidenceView `json:"evidence"`
	Understood      bool         `json:"understood"`
	ContainedRisk   bool         `json:"contained_risk"`
	Resumable       bool         `json:"resumable"`
	PendingDecision bool         `json:"pending_decision"`
	Risks           []string     `json:"risks"`
	Route           RouteView    `json:"route"`
}

// EvidenceView is the bounded evidence the classification consumed.
type EvidenceView struct {
	Calls   int `json:"calls"`
	Lookups int `json:"lookups"`
	Output  int `json:"output"`
	Context int `json:"context"`
}

// RouteView is the inline or delegated route with its trigger.
type RouteView struct {
	Kind        string           `json:"kind"`
	Reason      string           `json:"reason,omitempty"`
	Trigger     string           `json:"trigger"`
	Mission     *MissionView     `json:"mission,omitempty"`
	Permissions *PermissionsView `json:"permissions,omitempty"`
}

// MissionView is the mechanical contract a delegated actor received.
type MissionView struct {
	Role        string   `json:"role"`
	Surfaces    []string `json:"surfaces"`
	Commands    []string `json:"commands"`
	Skills      []string `json:"skills"`
	ReturnBound int      `json:"return_bound"`
}

// PermissionsView is what a mission's role may do, derived from the role.
type PermissionsView struct {
	ReadOnly    bool `json:"read_only"`
	MayEdit     bool `json:"may_edit"`
	MayRun      bool `json:"may_run"`
	MayDelegate bool `json:"may_delegate"`
}

// AttemptView is one dispatch and its result.
type AttemptView struct {
	ID            string `json:"id"`
	Role          string `json:"role"`
	Outcome       string `json:"outcome"`
	Runtime       string `json:"runtime"`
	PlannedModel  string `json:"planned_model,omitempty"`
	ObservedModel string `json:"observed_model,omitempty"`
	ModelMismatch bool   `json:"model_mismatch"`
	Grant         string `json:"grant"`
	Session       string `json:"session"`
	StartedAt     string `json:"started_at,omitempty"`
	FinishedAt    string `json:"finished_at,omitempty"`
	OutputTree    string `json:"output_tree,omitempty"`
}

// NextView is exactly one next action and the exact command that runs it.
type NextView struct {
	Action           string `json:"action"`
	Command          string `json:"command"`
	Exit             int    `json:"exit"`
	State            string `json:"state"`
	ExpectedRevision uint64 `json:"expected_revision"`
	Description      string `json:"description"`
	Mission          string `json:"mission,omitempty"`
}

// EventsView is the ordered event log after the genesis authorization.
type EventsView struct {
	Count  int         `json:"count"`
	Events []EventView `json:"events"`
}

// EventView is one command that produced one revision.
type EventView struct {
	Sequence        uint64        `json:"sequence"`
	Expected        uint64        `json:"expected"`
	Key             string        `json:"key"`
	Kind            string        `json:"kind"`
	State           string        `json:"state"`
	Candidate       CandidateView `json:"candidate"`
	CandidateOrigin string        `json:"candidate_origin"`
	Attempt         string        `json:"attempt,omitempty"`
	Reason          string        `json:"reason,omitempty"`
	Routing         *RoutingView  `json:"routing,omitempty"`
	Abort           *AbortView    `json:"abort,omitempty"`
}

// FailureView is the typed answer for a journal this tool refuses to present.
type FailureView struct {
	RunID    string `json:"run_id"`
	Cause    string `json:"cause"`
	Detail   string `json:"detail"`
	Revision uint64 `json:"revision,omitzero"`
	Recovery string `json:"recovery"`
	Exit     int    `json:"exit"`
}

// Status projects one proven journal into its full read-only picture.
func Status(journal runstore.Journal) StatusView {
	record := journal.Run
	attempts := make([]AttemptView, len(record.Attempts))
	pending := ""
	for i, attempt := range record.Attempts {
		attempts[i] = attemptView(attempt)
		if attempt.Outcome == run.OutcomePending && pending == "" {
			pending = attempt.ID.String()
		}
	}
	return StatusView{
		RunID:            record.ID.String(),
		Step:             record.Step.String(),
		State:            record.State.String(),
		Revision:         uint64(record.Revision),
		ExpectedRevision: uint64(record.Revision),
		Authorization: AuthorizationView{
			Mode:      string(record.Authority.Mode),
			Task:      taskView(record.Authority.Task),
			Candidate: candidateView(record.Authority.Candidate),
			Surfaces:  stringsOf(record.Authority.Surfaces),
			Commands:  stringsOf(record.Authority.Commands),
			Policy:    uint64(record.Authority.Policy),
			TimeoutNS: int64(record.Authority.Timeout),
		},
		Candidate:       candidateView(record.Candidate),
		CandidateOrigin: string(record.CandidateOrigin),
		Routing:         routingView(record.Routing),
		BlockReason:     record.BlockReason,
		Corrections:     record.Corrections,
		Attempts:        attempts,
		PendingAttempt:  pending,
		Abort:           abortView(record.Abort),
	}
}

// Next names exactly one next action. An unresolved attempt outranks every
// state because its outcome is unknown: it must be inspected, never guessed or
// respawned. The future mutating verbs carry the current revision as their CAS
// guard and an idempotency key derived from the same revision and verb, so a
// retried command reconciles instead of moving twice.
func Next(journal runstore.Journal) NextView {
	record := journal.Run
	view := NextView{
		State:            record.State.String(),
		ExpectedRevision: uint64(record.Revision),
	}
	if hasPendingAttempt(record.Attempts) || record.State == run.StateRunning {
		return ambiguousStatus(record, view, ambiguousDescription)
	}

	switch record.State {
	case run.StateReady:
		view.Action = "none"
		view.Command = "odachi check"
		view.Description = "the run is ready for the existing odachi gates"
	case run.StateBlocked:
		view.Action = "recover"
		view.Command = runstore.RecoveryCommand(record.ID)
		view.Exit = ExitBlocked
		if record.Abort != nil {
			view.Description = "the run is blocked by a recorded abort; recover it before any other command"
		} else {
			view.Description = "the run is blocked; recover it before any other command"
		}
	case run.StateCancelled, run.StateInvalidated:
		view.Action = "none"
		view.Description = "the run is terminal; no command follows"
	case run.StateCorrectionRequired:
		view.Action = "correct"
		view.Command = mutatingCommand("correct", record)
		view.Description = "one bounded correction creates a new candidate"
	case run.StateVerifying:
		view.Action = "pass-verification"
		view.Command = mutatingCommand("pass-verification", record)
		view.Description = "local verification passes to review"
	case run.StateReviewing:
		return dispatched(record, view, run.RoleReviewer, "dispatch the reviewer")
	case run.StateValidating:
		return dispatched(record, view, run.RoleVerifier, "dispatch the verifier")
	case run.StateAuthorized:
		view.Action = "plan"
		view.Command = mutatingCommand("plan", record)
		view.Description = "record the plan before dispatching"
	case run.StatePlanned:
		if record.Routing.PendingDecision && implementsPendingDecision(record.Routing.Route) {
			return ambiguousStatus(record, view, pendingDecisionDescription)
		}
		switch record.Routing.Route.Kind {
		case run.RouteInline:
			view.Action = "finish-inline"
			view.Command = mutatingCommand("finish-inline", record)
			view.Description = "finish the inline work"
		case run.RouteDelegated:
			mission := record.Routing.Route.Mission
			if mission == nil {
				return ambiguousStatus(record, view, fallbackDescription)
			}
			return dispatched(record, view, mission.Role, "dispatch the delegated "+string(mission.Role))
		default:
			return ambiguousStatus(record, view, fallbackDescription)
		}
	default:
		return ambiguousStatus(record, view, fallbackDescription)
	}
	return view
}

// Events projects the proven events in order. The genesis revision has no event,
// so Events holds revisions 2..tail exactly as the journal proved them.
func Events(journal runstore.Journal) EventsView {
	events := make([]EventView, len(journal.Events))
	for i, event := range journal.Events {
		view := EventView{
			Sequence:        uint64(event.Sequence),
			Expected:        uint64(event.Expected),
			Key:             event.Key.String(),
			Kind:            string(event.Kind),
			State:           event.State.String(),
			Candidate:       candidateView(event.Candidate),
			CandidateOrigin: string(event.CandidateOrigin),
			Reason:          event.Reason,
		}
		if event.Attempt != nil {
			view.Attempt = event.Attempt.String()
		}
		if event.Routing != nil {
			routing := routingView(*event.Routing)
			view.Routing = &routing
		}
		view.Abort = abortView(event.Abort)
		events[i] = view
	}
	return EventsView{Count: len(events), Events: events}
}

// Failure maps one journal error to the stable cause token, the proven revision
// when there is one, and exactly one recovery command. A missing run is exit 1;
// every other refusal is exit 2. A journal-level refusal carries revision zero
// and never shows a revision it could not prove.
func Failure(id run.RunID, err error) FailureView {
	view := FailureView{
		RunID:    id.String(),
		Cause:    CauseUnknown,
		Recovery: runstore.RecoveryCommand(id),
		Exit:     ExitBlocked,
	}
	if err != nil {
		view.Detail = err.Error()
	}
	if refusal, ok := errors.AsType[*runstore.Refusal](err); ok {
		if refusal.RunID.Validate() == nil {
			view.RunID = refusal.RunID.String()
		}
		view.Revision = uint64(refusal.Revision)
		if refusal.Recovery != "" {
			view.Recovery = refusal.Recovery
		}
	}

	// The most specific wrapper is checked first: a partial tail wraps an event
	// gap, and the partial tail is the fact a human needs.
	switch {
	case errors.Is(err, runstore.ErrPartialTail):
		view.Cause = CausePartialTail
	case errors.Is(err, runstore.ErrEventGap):
		view.Cause = CauseEventGap
	case errors.Is(err, runstore.ErrForeignEntry):
		view.Cause = CauseForeignEntry
	case errors.Is(err, runstore.ErrSchemaUnknown):
		view.Cause = CauseSchemaUnknown
	case errors.Is(err, runstore.ErrSnapshotCorrupt):
		view.Cause = CauseSnapshotCorrupt
	case errors.Is(err, runstore.ErrSnapshotMissing):
		view.Cause = CauseSnapshotMissing
	}

	if view.Cause == CauseSnapshotMissing && view.Revision == 0 {
		view.Exit = ExitMissingRun
	}
	return view
}

// implementsPendingDecision reports whether the planned route's next action is
// one the domain refuses while a human decision is open: finishing inline work,
// or dispatching the delegated worker. Explorer, reviewer and verifier dispatch
// stay available because Run.Apply allows them.
func implementsPendingDecision(route run.Route) bool {
	switch route.Kind {
	case run.RouteInline:
		return true
	case run.RouteDelegated:
		return route.Mission != nil && route.Mission.Role == run.RoleWorker
	default:
		return false
	}
}

// dispatched is the one next action that starts a role: the CAS-guarded
// dispatch command with the role the state fixed, and the same role as mission.
func dispatched(record run.Run, view NextView, role run.Role, description string) NextView {
	view.Action = "dispatch"
	view.Command = mutatingCommand("dispatch", record) + " --role " + string(role)
	view.Mission = string(role)
	view.Description = description
	return view
}

// ambiguousStatus is the safe answer for an unresolved attempt or an
// unprojectable state: inspect the run, never invent an outcome.
func ambiguousStatus(record run.Run, view NextView, description string) NextView {
	view.Action = "status"
	view.Command = "odachi run status --run " + record.ID.String()
	view.Exit = ExitBlocked
	view.Description = description
	view.Mission = ""
	return view
}

func hasPendingAttempt(attempts []run.Attempt) bool {
	for _, attempt := range attempts {
		if attempt.Outcome == run.OutcomePending {
			return true
		}
	}
	return false
}

// mutatingCommand is the exact future invocation for one verb: the current
// revision is the CAS guard and the key names the same revision, so a retry with
// the same key reconciles with the recorded outcome.
func mutatingCommand(verb string, record run.Run) string {
	revision := strconv.FormatUint(uint64(record.Revision), 10)
	return "odachi run " + verb + " --run " + record.ID.String() +
		" --expected " + revision + " --key " + verb + "-" + revision
}

func taskView(task run.Task) TaskView {
	return TaskView{
		Path:        task.Path,
		Digest:      task.Digest.String(),
		Step:        task.Step,
		Requirement: task.Requirement,
	}
}

func candidateView(candidate run.Candidate) CandidateView {
	return CandidateView{Base: candidate.Base, Tree: candidate.Tree}
}

// abortView projects the optional abort. A run that never aborted carries none.
func abortView(abort *run.Abort) *AbortView {
	if abort == nil {
		return nil
	}
	view := &AbortView{
		Attempt:    abort.Attempt.String(),
		Stage:      string(abort.Stage),
		Reason:     abort.Reason,
		Lease:      abort.Lease.String(),
		Owner:      abort.Owner,
		BaseCommit: abort.BaseCommit,
		BaseTree:   abort.BaseTree,
		Surfaces:   stringsOf(abort.Surfaces),
		CreatedAt:  abort.CreatedAt,
		OccurredAt: abort.OccurredAt,
	}
	if abort.Grant != (grant.ID{}) {
		view.Grant = abort.Grant.String()
	}
	if abort.Session != "" {
		view.Session = string(abort.Session)
	}
	return view
}

func attemptView(attempt run.Attempt) AttemptView {
	return AttemptView{
		ID:            attempt.ID.String(),
		Role:          string(attempt.Role),
		Outcome:       string(attempt.Outcome),
		Runtime:       attempt.Runtime,
		PlannedModel:  attempt.PlannedModel,
		ObservedModel: attempt.ObservedModel,
		ModelMismatch: attempt.ModelMismatch(),
		Grant:         attempt.Grant.String(),
		Session:       string(attempt.Session),
		StartedAt:     attempt.StartedAt,
		FinishedAt:    attempt.FinishedAt,
		OutputTree:    attempt.OutputTree,
	}
}

func routingView(routing run.Routing) RoutingView {
	risks := make([]string, len(routing.Risks))
	for i, risk := range routing.Risks {
		risks[i] = string(risk)
	}
	return RoutingView{
		Phase:           string(routing.Phase),
		Evidence:        EvidenceView{Calls: routing.Evidence.Calls, Lookups: routing.Evidence.Lookups, Output: routing.Evidence.Output, Context: routing.Evidence.Context},
		Understood:      routing.Understood,
		ContainedRisk:   routing.ContainedRisk,
		Resumable:       routing.Resumable,
		PendingDecision: routing.PendingDecision,
		Risks:           risks,
		Route:           routeView(routing.Route),
	}
}

func routeView(route run.Route) RouteView {
	view := RouteView{
		Kind:    string(route.Kind),
		Reason:  string(route.Reason),
		Trigger: route.Trigger,
	}
	if route.Mission == nil {
		return view
	}
	mission := *route.Mission
	permissions := mission.Permissions()
	view.Mission = &MissionView{
		Role:        string(mission.Role),
		Surfaces:    stringsOf(mission.Surfaces),
		Commands:    stringsOf(mission.Commands),
		Skills:      stringsOf(mission.Skills),
		ReturnBound: mission.ReturnBound,
	}
	view.Permissions = &PermissionsView{
		ReadOnly:    permissions.ReadOnly,
		MayEdit:     permissions.MayEdit,
		MayRun:      permissions.MayRun,
		MayDelegate: permissions.MayDelegate,
	}
	return view
}

// stringsOf returns a non-nil copy, so an empty list marshals as [] and a later
// caller edit cannot reach the journal.
func stringsOf(values []string) []string {
	out := make([]string, len(values))
	copy(out, values)
	return out
}
