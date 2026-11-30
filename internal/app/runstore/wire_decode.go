package runstore

import (
	"fmt"
	"slices"
	"time"

	"github.com/biggs-100/odachi/internal/domain/grant"
	"github.com/biggs-100/odachi/internal/domain/run"
)

// decodeRun rebuilds the run a snapshot names. Every identity goes through its
// domain parser, every enum through the domain's own vocabulary, and the value
// is validated before it is returned: a record that decodes is a run the domain
// could have produced, or it is refused.
func decodeRun(w runWire) (run.Run, error) {
	id, err := run.ParseRunID(w.ID)
	if err != nil {
		return run.Run{}, fmt.Errorf("run identity: %w", err)
	}
	step, err := run.ParseStepID(w.Step)
	if err != nil {
		return run.Run{}, fmt.Errorf("step identity: %w", err)
	}
	state, err := parseState(w.State)
	if err != nil {
		return run.Run{}, err
	}
	authority, err := decodeAuthority(w.Authority)
	if err != nil {
		return run.Run{}, fmt.Errorf("authority: %w", err)
	}
	routing, err := decodeRouting(w.Routing)
	if err != nil {
		return run.Run{}, fmt.Errorf("routing: %w", err)
	}
	candidate, err := decodeCandidate(w.Candidate)
	if err != nil {
		return run.Run{}, fmt.Errorf("candidate: %w", err)
	}
	origin := run.CandidateOrigin(w.CandidateOrigin)
	if !origin.Valid() {
		return run.Run{}, fmt.Errorf("%w: candidate origin %q", run.ErrInvalidRun, w.CandidateOrigin)
	}
	var originAttempt run.AttemptID
	if w.OriginAttempt != "" {
		originAttempt, err = run.ParseAttemptID(w.OriginAttempt)
		if err != nil {
			return run.Run{}, fmt.Errorf("origin attempt: %w", err)
		}
	}
	attempts := make([]run.Attempt, len(w.Attempts))
	for i, wire := range w.Attempts {
		attempt, err := decodeAttempt(wire)
		if err != nil {
			return run.Run{}, fmt.Errorf("attempt %d: %w", i, err)
		}
		attempts[i] = attempt
	}
	keys := make([]run.IdempotencyKey, len(w.Keys))
	for i, value := range w.Keys {
		key, err := run.ParseIdempotencyKey(value)
		if err != nil {
			return run.Run{}, fmt.Errorf("key %d: %w", i, err)
		}
		keys[i] = key
	}
	revision := run.Revision(w.Revision)
	if revision > MaxRevision {
		return run.Run{}, fmt.Errorf("%w: %d is beyond the journal's %d", run.ErrInvalidRevision, revision, MaxRevision)
	}
	// The domain counts upward from zero, so a negative count is not a value the
	// writer could have produced, and Validate alone would let it reopen budget.
	if w.Corrections < 0 {
		return run.Run{}, fmt.Errorf("%w: corrections %d is negative", run.ErrInvalidRun, w.Corrections)
	}
	abort, err := decodeAbort(w.Abort)
	if err != nil {
		return run.Run{}, fmt.Errorf("abort: %w", err)
	}

	decoded := run.Run{
		ID:              id,
		Step:            step,
		Revision:        revision,
		State:           state,
		Authority:       authority,
		Routing:         routing,
		Candidate:       candidate,
		CandidateOrigin: origin,
		OriginAttempt:   originAttempt,
		Attempts:        attempts,
		Corrections:     w.Corrections,
		Keys:            keys,
		BlockReason:     w.BlockReason,
		Abort:           abort,
	}
	if err := decoded.Validate(); err != nil {
		return run.Run{}, err
	}
	return decoded, nil
}

// decodeAbort rebuilds the optional abort of one snapshot. Absence is not an
// error: only an aborted run carries one.
func decodeAbort(w *abortWire) (*run.Abort, error) {
	if w == nil {
		return nil, nil
	}
	runID, err := run.ParseRunID(w.Run)
	if err != nil {
		return nil, fmt.Errorf("run identity: %w", err)
	}
	key, err := run.ParseIdempotencyKey(w.Key)
	if err != nil {
		return nil, fmt.Errorf("key: %w", err)
	}
	attempt, err := run.ParseAttemptID(w.Attempt)
	if err != nil {
		return nil, fmt.Errorf("attempt identity: %w", err)
	}
	lease, err := run.ParseLeaseID(w.Lease)
	if err != nil {
		return nil, fmt.Errorf("lease identity: %w", err)
	}
	abort := run.Abort{
		Run:        runID,
		Key:        key,
		Attempt:    attempt,
		Stage:      run.AbortStage(w.Stage),
		Reason:     w.Reason,
		Lease:      lease,
		Owner:      w.Owner,
		BaseCommit: w.BaseCommit,
		BaseTree:   w.BaseTree,
		Surfaces:   slices.Clone(w.Surfaces),
		CreatedAt:  w.CreatedAt,
		OccurredAt: w.OccurredAt,
	}
	if w.Grant != "" {
		grantID, err := grant.ParseID(w.Grant)
		if err != nil {
			return nil, fmt.Errorf("grant identity: %w", err)
		}
		abort.Grant = grantID
	}
	if w.Session != "" {
		abort.Session = grant.SessionID(w.Session)
	}
	if err := abort.Validate(); err != nil {
		return nil, err
	}
	return &abort, nil
}

// decodeEvent rebuilds the domain event a link duplicates. The link is not an
// event with extra bytes: it is validated as an event, so a link that names an
// illegal transition is refused before it is compared with any snapshot.
func decodeEvent(link linkWire) (run.Event, error) {
	id, err := run.ParseRunID(link.RunID)
	if err != nil {
		return run.Event{}, fmt.Errorf("event run identity: %w", err)
	}
	key, err := run.ParseIdempotencyKey(link.Key)
	if err != nil {
		return run.Event{}, fmt.Errorf("event key: %w", err)
	}
	kind := run.CommandKind(link.Kind)
	if !kind.Valid() {
		return run.Event{}, fmt.Errorf("%w: event kind %q", run.ErrInvalidRun, link.Kind)
	}
	state, err := parseState(link.State)
	if err != nil {
		return run.Event{}, err
	}
	candidate, err := decodeCandidate(link.Candidate)
	if err != nil {
		return run.Event{}, fmt.Errorf("event candidate: %w", err)
	}
	origin := run.CandidateOrigin(link.CandidateOrigin)
	if !origin.Valid() {
		return run.Event{}, fmt.Errorf("%w: event candidate origin %q", run.ErrInvalidRun, link.CandidateOrigin)
	}

	event := run.Event{
		RunID:           id,
		Sequence:        run.Revision(link.Sequence),
		Expected:        run.Revision(link.Expected),
		Key:             key,
		Kind:            kind,
		State:           state,
		Candidate:       candidate,
		CandidateOrigin: origin,
		Reason:          link.Reason,
	}
	if link.Attempt != "" {
		attempt, err := run.ParseAttemptID(link.Attempt)
		if err != nil {
			return run.Event{}, fmt.Errorf("event attempt: %w", err)
		}
		event.Attempt = &attempt
	}
	if link.Routing != nil {
		routing, err := decodeRouting(*link.Routing)
		if err != nil {
			return run.Event{}, fmt.Errorf("event routing: %w", err)
		}
		event.Routing = &routing
	}
	abort, err := decodeAbort(link.Abort)
	if err != nil {
		return run.Event{}, fmt.Errorf("event abort: %w", err)
	}
	event.Abort = abort
	if err := event.Validate(); err != nil {
		return run.Event{}, err
	}
	return event, nil
}

func decodeAuthority(w authorityWire) (run.Authority, error) {
	mode := run.Mode(w.Mode)
	if !mode.Valid() {
		return run.Authority{}, fmt.Errorf("%w: mode %q", run.ErrInvalidAuthority, w.Mode)
	}
	digest, err := run.ParseDigest(w.Task.Digest)
	if err != nil {
		return run.Authority{}, fmt.Errorf("task digest: %w", err)
	}
	candidate, err := decodeCandidate(w.Candidate)
	if err != nil {
		return run.Authority{}, err
	}
	authority := run.Authority{
		Mode: mode,
		Task: run.Task{
			Path:        w.Task.Path,
			Digest:      digest,
			Step:        w.Task.Step,
			Requirement: w.Task.Requirement,
		},
		Candidate: candidate,
		Surfaces:  slices.Clone(w.Surfaces),
		Commands:  slices.Clone(w.Commands),
		Policy:    run.Revision(w.Policy),
		Timeout:   time.Duration(w.TimeoutNS),
	}
	if err := authority.Validate(); err != nil {
		return run.Authority{}, err
	}
	return authority, nil
}

func decodeCandidate(w candidateWire) (run.Candidate, error) {
	candidate := run.Candidate{Base: w.Base, Tree: w.Tree}
	if err := candidate.Validate(); err != nil {
		return run.Candidate{}, err
	}
	return candidate, nil
}

func decodeRouting(w routingWire) (run.Routing, error) {
	phase := run.Phase(w.Phase)
	if !phase.Valid() {
		return run.Routing{}, fmt.Errorf("%w: phase %q", run.ErrInvalidRouting, w.Phase)
	}
	risks := make([]run.Risk, len(w.Risks))
	for i, value := range w.Risks {
		risk := run.Risk(value)
		if !risk.Valid() {
			return run.Routing{}, fmt.Errorf("%w: risk %q", run.ErrInvalidRouting, value)
		}
		risks[i] = risk
	}
	route, err := decodeRoute(w.Route)
	if err != nil {
		return run.Routing{}, err
	}
	routing := run.Routing{
		Phase: phase,
		Evidence: run.Evidence{
			Calls:   w.Evidence.Calls,
			Lookups: w.Evidence.Lookups,
			Output:  w.Evidence.Output,
			Context: w.Evidence.Context,
		},
		Understood:      w.Understood,
		ContainedRisk:   w.ContainedRisk,
		Resumable:       w.Resumable,
		PendingDecision: w.PendingDecision,
		Risks:           risks,
		Route:           route,
	}
	if err := routing.Validate(); err != nil {
		return run.Routing{}, err
	}
	return routing, nil
}

func decodeRoute(w routeWire) (run.Route, error) {
	kind := run.RouteKind(w.Kind)
	if !kind.Valid() {
		return run.Route{}, fmt.Errorf("%w: route %q", run.ErrInvalidRouting, w.Kind)
	}
	route := run.Route{Kind: kind, Reason: run.Reason(w.Reason), Trigger: w.Trigger}
	if w.Mission != nil {
		mission, err := decodeMission(*w.Mission)
		if err != nil {
			return run.Route{}, err
		}
		route.Mission = &mission
	}
	return route, nil
}

func decodeMission(w missionWire) (run.Mission, error) {
	mission := run.Mission{
		Role:        run.Role(w.Role),
		Surfaces:    slices.Clone(w.Surfaces),
		Commands:    slices.Clone(w.Commands),
		Skills:      slices.Clone(w.Skills),
		ReturnBound: w.ReturnBound,
	}
	if err := mission.Validate(); err != nil {
		return run.Mission{}, err
	}
	return mission, nil
}

func decodeAttempt(w attemptWire) (run.Attempt, error) {
	id, err := run.ParseAttemptID(w.ID)
	if err != nil {
		return run.Attempt{}, fmt.Errorf("identity: %w", err)
	}
	runID, err := run.ParseRunID(w.Run)
	if err != nil {
		return run.Attempt{}, fmt.Errorf("run identity: %w", err)
	}
	grantID, err := grant.ParseID(w.Grant)
	if err != nil {
		return run.Attempt{}, fmt.Errorf("grant identity: %w", err)
	}
	candidate, err := decodeCandidate(w.Candidate)
	if err != nil {
		return run.Attempt{}, fmt.Errorf("candidate: %w", err)
	}
	mission, err := decodeMission(w.Mission)
	if err != nil {
		return run.Attempt{}, fmt.Errorf("mission: %w", err)
	}
	attempt := run.Attempt{
		ID:            id,
		Run:           runID,
		Role:          run.Role(w.Role),
		Runtime:       w.Runtime,
		PlannedModel:  w.PlannedModel,
		ObservedModel: w.ObservedModel,
		Grant:         grantID,
		Session:       grant.SessionID(w.Session),
		Candidate:     candidate,
		Mission:       mission,
		OutputTree:    w.OutputTree,
		StartedAt:     w.StartedAt,
		FinishedAt:    w.FinishedAt,
		Outcome:       run.Outcome(w.Outcome),
	}
	if err := attempt.Validate(); err != nil {
		return run.Attempt{}, err
	}
	return attempt, nil
}

// stateWire is the closed state vocabulary in one place, so a decode cannot
// drift from the domain's own spelling.
var stateWire = [...]run.State{
	run.StateAuthorized,
	run.StatePlanned,
	run.StateRunning,
	run.StateVerifying,
	run.StateReviewing,
	run.StateCorrectionRequired,
	run.StateValidating,
	run.StateReady,
	run.StateBlocked,
	run.StateCancelled,
	run.StateInvalidated,
}

func parseState(value string) (run.State, error) {
	for _, state := range stateWire {
		if state.String() == value {
			return state, nil
		}
	}
	return 0, fmt.Errorf("%w: state %q", run.ErrInvalidState, value)
}
