package run

// State is the lifecycle of one run. The values are ordered by the happy path,
// not by time: CorrectionRequired may be entered from Running, Reviewing or
// Validating, and it is the only state that hands back to Planned.
type State uint8

const (
	// StateAuthorized is the run before its plan is recorded.
	StateAuthorized State = iota + 1
	// StatePlanned is a plan that may dispatch its worker.
	StatePlanned
	// StateRunning is the worker attempt in flight or its result open.
	StateRunning
	// StateVerifying is the local verification step between worker and review.
	StateVerifying
	// StateReviewing is a frozen candidate under a reviewer.
	StateReviewing
	// StateCorrectionRequired is the one bounded correction cycle.
	StateCorrectionRequired
	// StateValidating is a frozen candidate under an independent verifier.
	StateValidating
	// StateReady is readiness for the existing odachi gates.
	StateReady
	// StateBlocked is a run a human must decide: recovery, not replay.
	StateBlocked
	// StateCancelled is a run the human stopped.
	StateCancelled
	// StateInvalidated is a run whose authorization no longer matches its bytes.
	StateInvalidated
)

// String returns the wire spelling of the state.
func (state State) String() string {
	switch state {
	case StateAuthorized:
		return "authorized"
	case StatePlanned:
		return "planned"
	case StateRunning:
		return "running"
	case StateVerifying:
		return "verifying"
	case StateReviewing:
		return "reviewing"
	case StateCorrectionRequired:
		return "correction-required"
	case StateValidating:
		return "validating"
	case StateReady:
		return "ready"
	case StateBlocked:
		return "blocked"
	case StateCancelled:
		return "cancelled"
	case StateInvalidated:
		return "invalidated"
	default:
		return "unknown"
	}
}

// Valid reports whether the state is in the closed vocabulary.
func (state State) Valid() bool {
	switch state {
	case StateAuthorized, StatePlanned, StateRunning, StateVerifying,
		StateReviewing, StateCorrectionRequired, StateValidating,
		StateReady, StateBlocked, StateCancelled, StateInvalidated:
		return true
	default:
		return false
	}
}

// Terminal reports terminal dominance: no command reopens these states.
func (state State) Terminal() bool {
	switch state {
	case StateReady, StateBlocked, StateCancelled, StateInvalidated:
		return true
	default:
		return false
	}
}

// CommandKind is the closed vocabulary of intents. There is deliberately no
// delivery kind: the run holds no authority to commit, push, merge, tag,
// release or install, so Ready is readiness for the existing odachi gates.
type CommandKind string

const (
	// CommandPlan records the plan: Authorized to Planned.
	CommandPlan CommandKind = "plan"
	// CommandDispatch starts the actor the current state needs.
	CommandDispatch CommandKind = "dispatch"
	// CommandSettle records a dispatched attempt's result.
	CommandSettle CommandKind = "settle"
	// CommandPassVerification moves the local verification to review.
	CommandPassVerification CommandKind = "pass-verification"
	// CommandReclassify replaces the route after an explorer settled back to
	// Planned, with a validated new routing value.
	CommandReclassify CommandKind = "reclassify"
	// CommandCorrect opens the corrected candidate after a failure.
	CommandCorrect CommandKind = "correct"
	// CommandFinishInline records inline work and closes the run at Ready.
	CommandFinishInline CommandKind = "finish-inline"
	// CommandBlock stops the run for a human decision.
	CommandBlock CommandKind = "block"
	// CommandAbort records a managed dispatch that failed before its attempt
	// could be appended. It is not a block by prose: the abort payload is the
	// durable evidence replay and lease cleanup read.
	CommandAbort CommandKind = "abort"
	// CommandCancel stops the run by the human's will.
	CommandCancel CommandKind = "cancel"
	// CommandInvalidate stops the run because its authorization no longer holds.
	CommandInvalidate CommandKind = "invalidate"
)

// Valid reports whether the kind is in the closed vocabulary.
func (kind CommandKind) Valid() bool {
	switch kind {
	case CommandPlan, CommandDispatch, CommandSettle, CommandPassVerification,
		CommandReclassify, CommandCorrect, CommandFinishInline, CommandBlock, CommandAbort, CommandCancel, CommandInvalidate:
		return true
	default:
		return false
	}
}

// Allowed returns the commands the state accepts, in a fresh slice. A terminal
// state accepts none, and Ready is the strongest case: the next action belongs
// to the existing gates, not to the run.
func Allowed(state State) []CommandKind {
	switch state {
	case StateAuthorized:
		return []CommandKind{CommandPlan, CommandBlock, CommandCancel, CommandInvalidate}
	case StatePlanned:
		return []CommandKind{CommandDispatch, CommandSettle, CommandReclassify, CommandFinishInline, CommandAbort, CommandBlock, CommandCancel, CommandInvalidate}
	case StateRunning:
		return []CommandKind{CommandSettle, CommandBlock, CommandCancel, CommandInvalidate}
	case StateVerifying:
		return []CommandKind{CommandPassVerification, CommandBlock, CommandCancel, CommandInvalidate}
	case StateReviewing:
		return []CommandKind{CommandDispatch, CommandSettle, CommandBlock, CommandCancel, CommandInvalidate}
	case StateCorrectionRequired:
		return []CommandKind{CommandCorrect, CommandBlock, CommandCancel, CommandInvalidate}
	case StateValidating:
		return []CommandKind{CommandDispatch, CommandSettle, CommandBlock, CommandCancel, CommandInvalidate}
	case StateReady, StateBlocked, StateCancelled, StateInvalidated:
		return nil
	default:
		return nil
	}
}

// actorRole is the role a settlement expects in each state. Planned settles an
// explorer; the other states settle their one actor. Dispatch chooses its role
// from the routing because Planned may dispatch any delegated mission.
func actorRole(state State) (Role, bool) {
	switch state {
	case StatePlanned:
		return RoleExplorer, true
	case StateRunning:
		return RoleWorker, true
	case StateReviewing:
		return RoleReviewer, true
	case StateValidating:
		return RoleVerifier, true
	default:
		return "", false
	}
}

// dispatchRole is the role a dispatch starts. Planned follows the delegated
// mission, so read-only work can explore, review or verify without a worker;
// Reviewing and Validating keep their one actor.
func dispatchRole(state State, routing Routing) (Role, bool) {
	switch state {
	case StatePlanned:
		if routing.Route.Kind == RouteDelegated && routing.Route.Mission != nil {
			return routing.Route.Mission.Role, true
		}
		return "", false
	case StateReviewing:
		return RoleReviewer, true
	case StateValidating:
		return RoleVerifier, true
	default:
		return "", false
	}
}
