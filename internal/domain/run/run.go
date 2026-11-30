// Package run models one local run over one task step.
//
// The run is a thin sidecar: it records who authorized which bytes, which
// attempts ran under which grant and session, and which state the work reached.
// It owns no delivery authority. A run that reaches Ready is ready for the
// existing odachi gates (proof, review, verification and check); it never
// commits, pushes, merges, tags, releases or installs anything.
//
// The domain is pure. It reads no clock, disk or network: instants arrive as
// canonical strings, identities arrive parsed, and Apply returns a new value
// with the event that explains it. Storage, leases and processes live outside.
package run

import (
	"errors"
	"fmt"
	"slices"

	"github.com/biggs-100/odachi/internal/domain/grant"
	"github.com/biggs-100/odachi/internal/domain/review"
)

var (
	// ErrInvalidIdentity is the base error for an identity that is not a
	// canonical 256-bit opaque value.
	ErrInvalidIdentity = errors.New("invalid opaque identity")
	// ErrInvalidRevision is the base error for a zero or malformed revision.
	ErrInvalidRevision = errors.New("invalid revision")
	// ErrInvalidIdempotencyKey is the base error for an unusable key.
	ErrInvalidIdempotencyKey = errors.New("invalid idempotency key")
	// ErrInvalidDigest is the base error for a task digest that is not a
	// canonical SHA-256 value.
	ErrInvalidDigest = errors.New("invalid task digest")
	// ErrInvalidTask is the base error for a task binding the run cannot use.
	ErrInvalidTask = errors.New("invalid task binding")
	// ErrInvalidCandidate is the base error for a candidate that is not a
	// canonical base and tree.
	ErrInvalidCandidate = errors.New("invalid candidate")
	// ErrInvalidAuthority is the base error for authority the run cannot hold.
	ErrInvalidAuthority = errors.New("invalid run authority")
	// ErrInvalidAttempt is the base error for an attempt the tool cannot
	// stand behind.
	ErrInvalidAttempt = errors.New("invalid attempt")
	// ErrInvalidCommand is the base error for a malformed or unknown command.
	ErrInvalidCommand = errors.New("invalid run command")
	// ErrInvalidRun is the base error for an inconsistent run value.
	ErrInvalidRun = errors.New("invalid run")
	// ErrInvalidRouting is the base error for a route or routing record the
	// domain cannot enforce.
	ErrInvalidRouting = errors.New("invalid organic routing")
	// ErrInvalidMission is the base error for a delegation mission the domain
	// cannot hand to an actor.
	ErrInvalidMission = errors.New("invalid delegation mission")
	// ErrReadOnlyDispatch names a writer dispatch under read-only authority.
	ErrReadOnlyDispatch = errors.New("a read-only run cannot dispatch a writer")
	// ErrReadOnlyCorrection names a read-only run trying to move its
	// candidate. A read-only run only blocks or cancels after a failure.
	ErrReadOnlyCorrection = errors.New("a read-only run cannot correct or move its candidate")
	// ErrWriterReasonRequired names a writer dispatch without independent
	// parallelism or the long-session context backstop.
	ErrWriterReasonRequired = errors.New("a writer needs a named delegation reason")
	// ErrSmallWorkDelegated names a small classification that tried to delegate.
	ErrSmallWorkDelegated = errors.New("small work stays inline")
	// ErrTrackingRequired names a non-resumable classification before tracking.
	ErrTrackingRequired = errors.New("a non-resumable classification needs tracking")
	// ErrPendingDecision names implementation attempted with a pending human
	// decision.
	ErrPendingDecision = errors.New("a pending human decision blocks implementation")
	// ErrMissionOutsideAuthority names a mission that widens the run's
	// authorized surfaces or commands.
	ErrMissionOutsideAuthority = errors.New("the mission exceeds the run authority")
	// ErrDuplicateGrant names one durable grant shared by two attempts.
	ErrDuplicateGrant = errors.New("duplicate grant across attempts")
	// ErrDuplicateSession names one runtime session shared by two attempts.
	ErrDuplicateSession = errors.New("duplicate session across attempts")
	// ErrInvalidState is the base error for a state outside the vocabulary.
	ErrInvalidState = errors.New("invalid run state")
	// ErrIllegalTransition names a command the current state does not allow.
	ErrIllegalTransition = errors.New("illegal run state transition")
	// ErrTerminal names a command applied to a terminal run. Terminal
	// dominance: nothing reopens Ready, Blocked, Cancelled or Invalidated.
	ErrTerminal = errors.New("the run is terminal")
	// ErrRevisionConflict names a command whose expected revision is stale.
	ErrRevisionConflict = errors.New("stale expected revision")
	// ErrDuplicateKey names an idempotency key this run already used.
	ErrDuplicateKey = errors.New("duplicate idempotency key")
	// ErrDuplicateIdentity names an attempt identity this run already holds.
	ErrDuplicateIdentity = errors.New("duplicate attempt identity")
	// ErrForeignRun names evidence or a command that belongs to another run.
	ErrForeignRun = errors.New("the command names another run")
	// ErrForeignCandidate names evidence produced over another candidate.
	ErrForeignCandidate = errors.New("the evidence names another candidate")
	// ErrAttemptPending names a second dispatch while one attempt is unresolved.
	ErrAttemptPending = errors.New("an attempt is already pending")
	// ErrInvalidAbort is the base error for a pre-append abort the run cannot
	// record as the failure it claims to be.
	ErrInvalidAbort = errors.New("invalid aborted dispatch")
)

// MaxCorrections is the number of correction cycles a run may open. One
// bounded correction creates a new candidate and fresh attempts; a second
// failure must be blocked, never corrected again.
const MaxCorrections = 1

// CorrectionExhaustedReason is the canonical reason a run carries when a
// failure after the one bounded cycle leaves a human to decide the next
// attempt. The failed settle is still recorded before the block.
const CorrectionExhaustedReason = "the correction budget is exhausted; a human must decide the next attempt"

// Revision is a monotonic run revision. Zero is not a revision: it is the
// absence of a run, so a zero expected revision can never match one.
type Revision uint64

// Validate reports whether the revision can identify a stored value.
func (revision Revision) Validate() error {
	if revision == 0 {
		return ErrInvalidRevision
	}
	return nil
}

// IdempotencyKey is the caller's identity for one command. Two commands with
// the same key are the same intent; the domain refuses the second append, so a
// retried dispatch cannot spawn a second attempt.
type IdempotencyKey string

// maxIdempotencyKey bounds a key. It is an identifier, not prose.
const maxIdempotencyKey = 128

// ParseIdempotencyKey accepts a non-empty ASCII identifier.
func ParseIdempotencyKey(value string) (IdempotencyKey, error) {
	key := IdempotencyKey(value)
	if err := key.Validate(); err != nil {
		return "", err
	}
	return key, nil
}

// Validate enforces the identifier grammar: letters, digits and - _ . :
func (key IdempotencyKey) Validate() error {
	if len(key) == 0 || len(key) > maxIdempotencyKey {
		return ErrInvalidIdempotencyKey
	}
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-', r == '_', r == '.', r == ':':
		default:
			return ErrInvalidIdempotencyKey
		}
	}
	return nil
}

func (key IdempotencyKey) String() string { return string(key) }

// Run is the value a store rebuilds from its events.
type Run struct {
	ID              RunID
	Step            StepID
	Revision        Revision
	State           State
	Authority       Authority
	Routing         Routing
	Candidate       Candidate
	CandidateOrigin CandidateOrigin
	OriginAttempt   AttemptID
	Attempts        []Attempt
	Corrections     int
	Keys            []IdempotencyKey
	BlockReason     string
	Abort           *Abort
}

// Authorize creates the first revision of a run. The authority and the routing
// are validated and their slices are cloned, so a later caller edit cannot
// widen the surfaces, commands, skills or missions this run was authorized
// with.
func Authorize(id RunID, step StepID, authority Authority, routing Routing) (Run, error) {
	if err := id.Validate(); err != nil {
		return Run{}, err
	}
	if err := step.Validate(); err != nil {
		return Run{}, err
	}
	if err := authority.Validate(); err != nil {
		return Run{}, err
	}
	if err := routing.Validate(); err != nil {
		return Run{}, err
	}
	owned := authority
	owned.Surfaces = slices.Clone(authority.Surfaces)
	owned.Commands = slices.Clone(authority.Commands)

	r := Run{
		ID:              id,
		Step:            step,
		Revision:        1,
		State:           StateAuthorized,
		Authority:       owned,
		Routing:         routing.clone(),
		Candidate:       owned.Candidate,
		CandidateOrigin: CandidateAuthority,
	}
	if err := r.Validate(); err != nil {
		return Run{}, err
	}
	return r, nil
}

// Validate checks the complete in-memory run: authority, candidate history,
// attempt identities and the evidence Ready needs.
func (r Run) Validate() error {
	if err := r.ID.Validate(); err != nil {
		return fmt.Errorf("%w: run identity: %w", ErrInvalidRun, err)
	}
	if err := r.Step.Validate(); err != nil {
		return fmt.Errorf("%w: step identity: %w", ErrInvalidRun, err)
	}
	if err := r.Revision.Validate(); err != nil {
		return fmt.Errorf("%w: revision: %w", ErrInvalidRun, err)
	}
	if !r.State.Valid() {
		return fmt.Errorf("%w: %w", ErrInvalidRun, ErrInvalidState)
	}
	if err := r.Authority.Validate(); err != nil {
		return fmt.Errorf("%w: authority: %w", ErrInvalidRun, err)
	}
	if err := r.Routing.Validate(); err != nil {
		return fmt.Errorf("%w: routing: %w", ErrInvalidRun, err)
	}
	if err := r.validateMissionWithinAuthority(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRun, err)
	}
	if r.Authority.Mode == ModeReadOnly && r.Routing.HasWriterDelegation() {
		return fmt.Errorf("%w: read-only authority delegates a writer: %w", ErrInvalidRun, ErrReadOnlyDispatch)
	}
	if err := r.Candidate.Validate(); err != nil {
		return fmt.Errorf("%w: candidate: %w", ErrInvalidRun, err)
	}
	if r.Candidate.Base != r.Authority.Candidate.Base {
		return fmt.Errorf("%w: candidate base %q is not the authorized base %q", ErrInvalidRun, r.Candidate.Base, r.Authority.Candidate.Base)
	}
	if r.Corrections > MaxCorrections {
		return fmt.Errorf("%w: %d corrections exceed the bound of %d", ErrInvalidRun, r.Corrections, MaxCorrections)
	}
	if uint64(len(r.Keys)) != uint64(r.Revision-1) {
		return fmt.Errorf("%w: %d keys for revision %d", ErrInvalidRun, len(r.Keys), r.Revision)
	}
	for i, key := range r.Keys {
		if err := key.Validate(); err != nil {
			return fmt.Errorf("%w: key %d: %w", ErrInvalidRun, i, err)
		}
		if slices.Contains(r.Keys[:i], key) {
			return fmt.Errorf("%w: key %d repeats %q: %w", ErrInvalidRun, i, key, ErrDuplicateKey)
		}
	}

	seen := make(map[AttemptID]struct{}, len(r.Attempts))
	grants := make(map[grant.ID]struct{}, len(r.Attempts))
	sessions := make(map[grant.SessionID]struct{}, len(r.Attempts))
	pending := 0
	validated := false
	for i, attempt := range r.Attempts {
		if err := attempt.Validate(); err != nil {
			return fmt.Errorf("%w: attempt %d: %w", ErrInvalidRun, i, err)
		}
		if attempt.Run != r.ID {
			return fmt.Errorf("%w: attempt %d names run %v: %w", ErrInvalidRun, i, attempt.Run, ErrForeignRun)
		}
		if attempt.Candidate.Base != r.Authority.Candidate.Base {
			return fmt.Errorf("%w: attempt %d names base %q: %w", ErrInvalidRun, i, attempt.Candidate.Base, ErrForeignCandidate)
		}
		if _, twice := seen[attempt.ID]; twice {
			return fmt.Errorf("%w: attempt %d repeats an identity: %w", ErrInvalidRun, i, ErrDuplicateIdentity)
		}
		seen[attempt.ID] = struct{}{}
		if _, twice := grants[attempt.Grant]; twice {
			return fmt.Errorf("%w: attempt %d repeats grant %v: %w", ErrInvalidRun, i, attempt.Grant, ErrDuplicateGrant)
		}
		grants[attempt.Grant] = struct{}{}
		if _, twice := sessions[attempt.Session]; twice {
			return fmt.Errorf("%w: attempt %d repeats session %q: %w", ErrInvalidRun, i, attempt.Session, ErrDuplicateSession)
		}
		sessions[attempt.Session] = struct{}{}
		if attempt.Outcome == OutcomePending {
			pending++
		}
		if attempt.Role == RoleVerifier && attempt.Outcome == OutcomeSucceeded && attempt.Candidate == r.Candidate {
			validated = true
		}
	}
	if err := r.validateAttemptMissions(); err != nil {
		return err
	}
	if err := r.validateCandidateProvenance(); err != nil {
		return err
	}
	if err := r.validateBlockReason(); err != nil {
		return err
	}
	if err := r.validateAbort(); err != nil {
		return err
	}
	if r.State == StateReady {
		if r.Routing.PendingDecision {
			return fmt.Errorf("%w: ready with a pending human decision: %w", ErrInvalidRun, ErrPendingDecision)
		}
		if pending != 0 {
			return fmt.Errorf("%w: ready with %d unresolved attempts", ErrInvalidRun, pending)
		}
		switch r.Routing.Route.Kind {
		case RouteInline:
			if r.CandidateOrigin != CandidateInline {
				return fmt.Errorf("%w: inline ready without an inline candidate", ErrInvalidRun)
			}
		case RouteDelegated:
			if !validated {
				return fmt.Errorf("%w: ready without a validating attempt on the current candidate", ErrInvalidRun)
			}
		}
	}
	return nil
}

// validateMissionWithinAuthority refuses a mission that widens what the run was
// authorized to touch or run.
func (r Run) validateMissionWithinAuthority() error {
	mission := r.Routing.Route.Mission
	if mission == nil {
		return nil
	}
	for _, surface := range mission.Surfaces {
		if !slices.Contains(r.Authority.Surfaces, surface) {
			return fmt.Errorf("%w: surface %q", ErrMissionOutsideAuthority, surface)
		}
	}
	for _, command := range mission.Commands {
		if !slices.Contains(r.Authority.Commands, command) {
			return fmt.Errorf("%w: command %q", ErrMissionOutsideAuthority, command)
		}
	}
	return nil
}

// MissionFor derives the mission an attempt of the given role receives. A
// worker runs the recorded delegated mission verbatim; an explorer, reviewer or
// verifier runs the same role, resolved skills and return bound over the
// authority's surfaces and commands, so a read-only actor can never inherit the
// writer's contract. A route with no mission, or a worker over a mission that is
// not a writer's, derives nothing.
func (r Run) MissionFor(role Role) (Mission, error) {
	recorded := r.Routing.Route.Mission
	if recorded == nil {
		return Mission{}, fmt.Errorf("%w: the route records no mission", ErrInvalidMission)
	}
	if !role.Valid() {
		return Mission{}, fmt.Errorf("%w: role %q", ErrInvalidMission, role)
	}
	if role == RoleWorker {
		if recorded.Role != RoleWorker {
			return Mission{}, fmt.Errorf("%w: the recorded %s mission is not a writer mission", ErrInvalidMission, recorded.Role)
		}
		return recorded.clone(), nil
	}
	mission := Mission{
		Role:        role,
		Surfaces:    slices.Clone(r.Authority.Surfaces),
		Commands:    slices.Clone(r.Authority.Commands),
		Skills:      slices.Clone(recorded.Skills),
		ReturnBound: recorded.ReturnBound,
	}
	if err := mission.Validate(); err != nil {
		return Mission{}, err
	}
	return mission, nil
}

// validateAttemptMissions keeps every recorded mission a narrowing of the
// authority and every worker on the mission the route recorded.
func (r Run) validateAttemptMissions() error {
	for i, attempt := range r.Attempts {
		for _, surface := range attempt.Mission.Surfaces {
			if !slices.Contains(r.Authority.Surfaces, surface) {
				return fmt.Errorf("%w: attempt %d mission surface %q: %w", ErrInvalidRun, i, surface, ErrMissionOutsideAuthority)
			}
		}
		for _, command := range attempt.Mission.Commands {
			if !slices.Contains(r.Authority.Commands, command) {
				return fmt.Errorf("%w: attempt %d mission command %q: %w", ErrInvalidRun, i, command, ErrMissionOutsideAuthority)
			}
		}
		if attempt.Role != RoleWorker {
			continue
		}
		recorded := r.Routing.Route.Mission
		if recorded == nil || !attempt.Mission.same(*recorded) {
			return fmt.Errorf("%w: worker attempt %d does not carry the recorded mission", ErrInvalidRun, i)
		}
	}
	return nil
}

// validateCandidateProvenance checks that the current candidate came from the
// authority, a successful worker output, or an explicit correction.
func (r Run) validateCandidateProvenance() error {
	switch r.CandidateOrigin {
	case CandidateAuthority:
		if r.Candidate != r.Authority.Candidate {
			return fmt.Errorf("%w: authority candidate is %v, run holds %v", ErrInvalidRun, r.Authority.Candidate, r.Candidate)
		}
		if r.OriginAttempt != (AttemptID{}) {
			return fmt.Errorf("%w: the authority candidate names attempt %v", ErrInvalidRun, r.OriginAttempt)
		}
	case CandidateWorker:
		if err := r.OriginAttempt.Validate(); err != nil {
			return fmt.Errorf("%w: worker candidate without an attempt: %w", ErrInvalidRun, err)
		}
		found := false
		for _, attempt := range r.Attempts {
			if attempt.ID != r.OriginAttempt {
				continue
			}
			found = true
			if attempt.Role != RoleWorker || attempt.Outcome != OutcomeSucceeded || attempt.OutputTree != r.Candidate.Tree {
				return fmt.Errorf("%w: candidate %q is not the output of attempt %v", ErrInvalidRun, r.Candidate.Tree, r.OriginAttempt)
			}
		}
		if !found {
			return fmt.Errorf("%w: worker candidate names unknown attempt %v", ErrInvalidRun, r.OriginAttempt)
		}
	case CandidateCorrection:
		if r.Corrections == 0 {
			return fmt.Errorf("%w: corrected candidate with no correction", ErrInvalidRun)
		}
		if r.Authority.Mode == ModeReadOnly {
			return fmt.Errorf("%w: a read-only run holds %v, authorized %v: %w", ErrInvalidRun, r.Candidate, r.Authority.Candidate, ErrReadOnlyCorrection)
		}
		if r.OriginAttempt != (AttemptID{}) {
			return fmt.Errorf("%w: a corrected candidate names attempt %v", ErrInvalidRun, r.OriginAttempt)
		}
	case CandidateInline:
		if r.Routing.Route.Kind != RouteInline {
			return fmt.Errorf("%w: inline candidate on a %s route", ErrInvalidRun, r.Routing.Route.Kind)
		}
		if r.Authority.Mode == ModeReadOnly && r.Candidate != r.Authority.Candidate {
			return fmt.Errorf("%w: read-only inline work holds %v, authorized %v", ErrInvalidRun, r.Candidate, r.Authority.Candidate)
		}
		if r.OriginAttempt != (AttemptID{}) {
			return fmt.Errorf("%w: an inline candidate names attempt %v", ErrInvalidRun, r.OriginAttempt)
		}
	default:
		return fmt.Errorf("%w: unknown candidate origin %q", ErrInvalidRun, r.CandidateOrigin)
	}
	return nil
}

// validateBlockReason keeps why a run was blocked, and only a blocked run has
// one.
func (r Run) validateBlockReason() error {
	if r.BlockReason != "" {
		if err := canonicalReason(r.BlockReason); err != nil {
			return fmt.Errorf("%w: block reason: %w", ErrInvalidRun, err)
		}
	}
	if r.State == StateBlocked && r.BlockReason == "" {
		return fmt.Errorf("%w: a blocked run carries no reason", ErrInvalidRun)
	}
	if r.State != StateBlocked && r.BlockReason != "" {
		return fmt.Errorf("%w: a %s run carries a block reason", ErrInvalidRun, r.State)
	}
	return nil
}

// validateAbort keeps the dedicated abort event consistent with the run that
// holds it: an abort is a blocked run, its reason is the block reason, its key
// is the last key the run used, and it never shares an identity with a real
// attempt. An abort that breaks any of these is not evidence cleanup can read.
func (r Run) validateAbort() error {
	if r.Abort == nil {
		return nil
	}
	if err := r.Abort.Validate(); err != nil {
		return fmt.Errorf("%w: abort: %w", ErrInvalidRun, err)
	}
	if r.State != StateBlocked {
		return fmt.Errorf("%w: a %s run carries an abort: %w", ErrInvalidRun, r.State, ErrInvalidAbort)
	}
	if r.Abort.Run != r.ID {
		return fmt.Errorf("%w: the abort names run %v: %w", ErrInvalidRun, r.Abort.Run, ErrForeignRun)
	}
	if r.Abort.Reason != r.BlockReason {
		return fmt.Errorf("%w: the abort reason %q is not the block reason %q", ErrInvalidRun, r.Abort.Reason, r.BlockReason)
	}
	if len(r.Keys) == 0 || r.Keys[len(r.Keys)-1] != r.Abort.Key {
		return fmt.Errorf("%w: the abort key %q is not the run's last key", ErrInvalidRun, r.Abort.Key)
	}
	if slices.ContainsFunc(r.Attempts, func(attempt Attempt) bool { return attempt.ID == r.Abort.Attempt }) {
		return fmt.Errorf("%w: %v is both an attempt and an abort", ErrInvalidRun, r.Abort.Attempt)
	}
	return nil
}

// Command is one intent to move the run. Expected is the CAS guard the store
// compares before it appends; Key is the idempotency identity that makes a
// retry reconcile with the recorded outcome instead of replaying it.
type Command struct {
	RunID     RunID
	Expected  Revision
	Key       IdempotencyKey
	Kind      CommandKind
	Attempt   *Attempt
	Candidate *Candidate
	Routing   *Routing
	Abort     *Abort
	Reason    string
}

// Validate checks the command's own shape before any state is consulted.
func (c Command) Validate() error {
	if err := c.RunID.Validate(); err != nil {
		return fmt.Errorf("%w: run identity: %w", ErrInvalidCommand, err)
	}
	if err := c.Expected.Validate(); err != nil {
		return fmt.Errorf("%w: expected revision: %w", ErrInvalidCommand, err)
	}
	if err := c.Key.Validate(); err != nil {
		return fmt.Errorf("%w: idempotency key: %w", ErrInvalidCommand, err)
	}
	if !c.Kind.Valid() {
		return fmt.Errorf("%w: %q is not a run command", ErrInvalidCommand, c.Kind)
	}
	if c.Kind != CommandReclassify && c.Routing != nil {
		return fmt.Errorf("%w: %s carries a routing", ErrInvalidCommand, c.Kind)
	}
	if c.Kind != CommandAbort && c.Abort != nil {
		return fmt.Errorf("%w: %s carries an abort", ErrInvalidCommand, c.Kind)
	}

	switch c.Kind {
	case CommandDispatch, CommandSettle:
		if c.Reason != "" {
			return fmt.Errorf("%w: %s carries a reason; only a block does", ErrInvalidCommand, c.Kind)
		}
		if c.Attempt == nil {
			return fmt.Errorf("%w: %s carries no attempt", ErrInvalidCommand, c.Kind)
		}
		if err := c.Attempt.Validate(); err != nil {
			return fmt.Errorf("%w: payload attempt: %w", ErrInvalidCommand, err)
		}
		if c.Candidate != nil {
			return fmt.Errorf("%w: %s carries a candidate", ErrInvalidCommand, c.Kind)
		}
	case CommandCorrect:
		if c.Reason != "" {
			return fmt.Errorf("%w: %s carries a reason; only a block does", ErrInvalidCommand, c.Kind)
		}
		if c.Candidate == nil {
			return fmt.Errorf("%w: %s carries no candidate", ErrInvalidCommand, c.Kind)
		}
		if err := c.Candidate.Validate(); err != nil {
			return fmt.Errorf("%w: payload candidate: %w", ErrInvalidCommand, err)
		}
		if c.Attempt != nil {
			return fmt.Errorf("%w: %s carries an attempt", ErrInvalidCommand, c.Kind)
		}
	case CommandReclassify:
		if c.Routing == nil {
			return fmt.Errorf("%w: %s carries no routing", ErrInvalidCommand, c.Kind)
		}
		if err := c.Routing.Validate(); err != nil {
			return fmt.Errorf("%w: payload routing: %w", ErrInvalidCommand, err)
		}
		if c.Attempt != nil || c.Candidate != nil {
			return fmt.Errorf("%w: %s carries another payload", ErrInvalidCommand, c.Kind)
		}
		if c.Reason != "" {
			return fmt.Errorf("%w: %s carries a reason; only a block does", ErrInvalidCommand, c.Kind)
		}
	case CommandFinishInline:
		if c.Candidate == nil {
			return fmt.Errorf("%w: %s carries no candidate", ErrInvalidCommand, c.Kind)
		}
		if err := c.Candidate.Validate(); err != nil {
			return fmt.Errorf("%w: payload candidate: %w", ErrInvalidCommand, err)
		}
		if c.Attempt != nil {
			return fmt.Errorf("%w: %s carries an attempt", ErrInvalidCommand, c.Kind)
		}
		if c.Reason != "" {
			return fmt.Errorf("%w: %s carries a reason; only a block does", ErrInvalidCommand, c.Kind)
		}
	case CommandBlock:
		if c.Attempt != nil || c.Candidate != nil {
			return fmt.Errorf("%w: %s carries a payload", ErrInvalidCommand, c.Kind)
		}
		if err := canonicalReason(c.Reason); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	case CommandAbort:
		if c.Abort == nil {
			return fmt.Errorf("%w: %s carries no abort", ErrInvalidCommand, c.Kind)
		}
		if err := c.Abort.Validate(); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
		if c.Abort.Run != c.RunID || c.Abort.Key != c.Key {
			return fmt.Errorf("%w: the abort names another run or key", ErrInvalidCommand)
		}
		if c.Attempt != nil || c.Candidate != nil {
			return fmt.Errorf("%w: %s carries another payload", ErrInvalidCommand, c.Kind)
		}
		if c.Reason != "" {
			return fmt.Errorf("%w: %s carries a reason; the abort owns it", ErrInvalidCommand, c.Kind)
		}
	default:
		if c.Attempt != nil || c.Candidate != nil {
			return fmt.Errorf("%w: %s carries a payload", ErrInvalidCommand, c.Kind)
		}
		if c.Reason != "" {
			return fmt.Errorf("%w: %s carries a reason; only a block does", ErrInvalidCommand, c.Kind)
		}
	}
	return nil
}

// Event is the immutable fact one applied command produces. Sequence is the
// revision after the event and Expected the revision before it, so a reader can
// prove the log is a contiguous chain.
type Event struct {
	RunID           RunID
	Sequence        Revision
	Expected        Revision
	Key             IdempotencyKey
	Kind            CommandKind
	State           State
	Candidate       Candidate
	CandidateOrigin CandidateOrigin
	Attempt         *AttemptID
	Routing         *Routing
	Abort           *Abort
	Reason          string
}

// Validate checks the event's link and payload.
func (e Event) Validate() error {
	if err := e.RunID.Validate(); err != nil {
		return fmt.Errorf("%w: event run identity: %w", ErrInvalidRun, err)
	}
	if err := e.Expected.Validate(); err != nil {
		return fmt.Errorf("%w: event expected revision: %w", ErrInvalidRun, err)
	}
	if err := e.Sequence.Validate(); err != nil {
		return fmt.Errorf("%w: event sequence: %w", ErrInvalidRun, err)
	}
	if e.Sequence != e.Expected+1 {
		return fmt.Errorf("%w: event at %d cannot follow %d", ErrInvalidRun, e.Sequence, e.Expected)
	}
	if err := e.Key.Validate(); err != nil {
		return fmt.Errorf("%w: event key: %w", ErrInvalidRun, err)
	}
	if !e.Kind.Valid() {
		return fmt.Errorf("%w: event kind %q", ErrInvalidRun, e.Kind)
	}
	if !e.State.Valid() || e.State == StateAuthorized {
		return fmt.Errorf("%w: event state %s", ErrInvalidRun, e.State)
	}
	if err := e.Candidate.Validate(); err != nil {
		return fmt.Errorf("%w: event candidate: %w", ErrInvalidRun, err)
	}
	if !e.CandidateOrigin.Valid() {
		return fmt.Errorf("%w: event candidate origin %q", ErrInvalidRun, e.CandidateOrigin)
	}
	if e.Kind == CommandBlock {
		if err := canonicalReason(e.Reason); err != nil {
			return fmt.Errorf("%w: event block reason: %w", ErrInvalidRun, err)
		}
		if e.State != StateBlocked {
			return fmt.Errorf("%w: a block event names state %s", ErrInvalidRun, e.State)
		}
	} else if e.Kind == CommandAbort {
		if e.Abort == nil {
			return fmt.Errorf("%w: an abort event carries no abort", ErrInvalidRun)
		}
		if err := e.Abort.Validate(); err != nil {
			return fmt.Errorf("%w: event abort: %w", ErrInvalidRun, err)
		}
		if e.State != StateBlocked {
			return fmt.Errorf("%w: an abort event names state %s", ErrInvalidRun, e.State)
		}
		if e.Abort.Run != e.RunID || e.Abort.Key != e.Key {
			return fmt.Errorf("%w: the event abort names another run or key", ErrInvalidRun)
		}
		if err := canonicalReason(e.Reason); err != nil || e.Reason != e.Abort.Reason {
			return fmt.Errorf("%w: the event abort reason is not the event reason", ErrInvalidRun)
		}
	} else if e.Kind == CommandSettle && e.State == StateBlocked {
		// A settle that exhausts the correction budget records its failed
		// attempt and then blocks with the canonical reason.
		if err := canonicalReason(e.Reason); err != nil {
			return fmt.Errorf("%w: event block reason: %w", ErrInvalidRun, err)
		}
	} else if e.Reason != "" {
		return fmt.Errorf("%w: a %s event carries a reason", ErrInvalidRun, e.Kind)
	}
	if e.Attempt != nil {
		if err := e.Attempt.Validate(); err != nil {
			return fmt.Errorf("%w: event attempt: %w", ErrInvalidRun, err)
		}
	}
	if e.Kind == CommandReclassify {
		if e.Routing == nil {
			return fmt.Errorf("%w: a reclassify event carries no routing", ErrInvalidRun)
		}
		if err := e.Routing.Validate(); err != nil {
			return fmt.Errorf("%w: event routing: %w", ErrInvalidRun, err)
		}
	} else if e.Routing != nil {
		return fmt.Errorf("%w: a %s event carries a routing", ErrInvalidRun, e.Kind)
	}
	if e.Kind != CommandAbort && e.Abort != nil {
		return fmt.Errorf("%w: a %s event carries an abort", ErrInvalidRun, e.Kind)
	}
	return nil
}

// Apply returns the next revision and the event that records it. It never
// mutates the receiver. The order of refusals is fixed: an invalid value, a
// malformed command, a foreign run, a stale revision, terminal dominance, a
// replayed key, then the transition itself.
func (r Run) Apply(cmd Command) (Run, Event, error) {
	if err := r.Validate(); err != nil {
		return Run{}, Event{}, err
	}
	if err := cmd.Validate(); err != nil {
		return Run{}, Event{}, err
	}
	if cmd.RunID != r.ID {
		return Run{}, Event{}, fmt.Errorf("%w: command names %v, run is %v", ErrForeignRun, cmd.RunID, r.ID)
	}
	if cmd.Expected != r.Revision {
		return Run{}, Event{}, fmt.Errorf("%w: expected %d, run is at %d", ErrRevisionConflict, cmd.Expected, r.Revision)
	}
	if r.State.Terminal() {
		return Run{}, Event{}, fmt.Errorf("%w: %s", ErrTerminal, r.State)
	}
	if slices.Contains(r.Keys, cmd.Key) {
		return Run{}, Event{}, fmt.Errorf("%w: %q", ErrDuplicateKey, cmd.Key)
	}
	if !slices.Contains(Allowed(r.State), cmd.Kind) {
		return Run{}, Event{}, fmt.Errorf("%w: %s from %s", ErrIllegalTransition, cmd.Kind, r.State)
	}

	next := r.clone()
	next.Revision = r.Revision + 1
	next.Keys = append(next.Keys, cmd.Key)

	switch cmd.Kind {
	case CommandPlan:
		next.State = StatePlanned
	case CommandDispatch:
		attempt := cmd.Attempt.clone()
		if attempt.Role == RoleWorker && r.Authority.Mode != ModeChange {
			return Run{}, Event{}, fmt.Errorf("%w: authority is %s", ErrReadOnlyDispatch, r.Authority.Mode)
		}
		role, ok := dispatchRole(r.State, r.Routing)
		if !ok {
			return Run{}, Event{}, fmt.Errorf("%w: no delegated mission to dispatch", ErrWriterReasonRequired)
		}
		if attempt.Outcome != OutcomePending {
			return Run{}, Event{}, fmt.Errorf("%w: a dispatch carries a pending attempt", ErrInvalidAttempt)
		}
		if attempt.Role != role {
			return Run{}, Event{}, fmt.Errorf("%w: %s needs a %s attempt, not %s", ErrInvalidAttempt, r.State, role, attempt.Role)
		}
		expected, err := r.MissionFor(attempt.Role)
		if err != nil {
			return Run{}, Event{}, err
		}
		if !attempt.Mission.same(expected) {
			return Run{}, Event{}, fmt.Errorf("%w: the %s attempt does not carry the mission this run derived", ErrInvalidMission, attempt.Role)
		}
		if role == RoleWorker {
			if r.Routing.PendingDecision {
				return Run{}, Event{}, fmt.Errorf("%w: %s", ErrPendingDecision, r.Routing.Route.Trigger)
			}
			if !r.Routing.HasWriterDelegation() {
				return Run{}, Event{}, fmt.Errorf("%w: independent parallelism or the context backstop", ErrWriterReasonRequired)
			}
		}
		if attempt.Run != r.ID {
			return Run{}, Event{}, fmt.Errorf("%w: attempt names %v", ErrForeignRun, attempt.Run)
		}
		if attempt.Candidate != r.Candidate {
			return Run{}, Event{}, fmt.Errorf("%w: attempt names %v", ErrForeignCandidate, attempt.Candidate)
		}
		if slices.ContainsFunc(next.Attempts, func(existing Attempt) bool { return existing.Outcome == OutcomePending }) {
			return Run{}, Event{}, ErrAttemptPending
		}
		if slices.ContainsFunc(next.Attempts, func(existing Attempt) bool { return existing.ID == attempt.ID }) {
			return Run{}, Event{}, fmt.Errorf("%w: %v", ErrDuplicateIdentity, attempt.ID)
		}
		next.Attempts = append(next.Attempts, attempt)
		if r.State == StatePlanned {
			switch attempt.Role {
			case RoleWorker:
				next.State = StateRunning
			case RoleReviewer:
				next.State = StateReviewing
			case RoleVerifier:
				next.State = StateValidating
			case RoleExplorer:
				next.State = StatePlanned
			}
		}
	case CommandSettle:
		attempt := cmd.Attempt.clone()
		role, _ := actorRole(r.State)
		if attempt.Outcome == OutcomePending {
			return Run{}, Event{}, fmt.Errorf("%w: a settlement carries a settled attempt", ErrInvalidAttempt)
		}
		if attempt.Role != role {
			return Run{}, Event{}, fmt.Errorf("%w: %s needs a %s attempt, not %s", ErrInvalidAttempt, r.State, role, attempt.Role)
		}
		index := -1
		for i, existing := range next.Attempts {
			if existing.ID == attempt.ID {
				index = i
				break
			}
		}
		if index < 0 {
			return Run{}, Event{}, fmt.Errorf("%w: attempt %v was never dispatched", ErrInvalidAttempt, attempt.ID)
		}
		pending := next.Attempts[index]
		if pending.Outcome != OutcomePending {
			return Run{}, Event{}, fmt.Errorf("%w: attempt %v is already settled", ErrInvalidAttempt, attempt.ID)
		}
		if attempt.Run != pending.Run ||
			attempt.Runtime != pending.Runtime ||
			attempt.Grant != pending.Grant ||
			attempt.Session != pending.Session ||
			attempt.PlannedModel != pending.PlannedModel ||
			attempt.Candidate != pending.Candidate ||
			!attempt.Mission.same(pending.Mission) {
			return Run{}, Event{}, fmt.Errorf("%w: settlement rebinds attempt %v", ErrInvalidAttempt, attempt.ID)
		}
		if pending.StartedAt != "" && attempt.StartedAt != pending.StartedAt {
			return Run{}, Event{}, fmt.Errorf("%w: settlement moves the start of attempt %v", ErrInvalidAttempt, attempt.ID)
		}
		next.Attempts[index] = attempt
		if attempt.Role == RoleWorker && attempt.Outcome == OutcomeSucceeded {
			// The worker's output is the bytes review and verification must
			// judge. A failed worker leaves the candidate where it was.
			next.Candidate = Candidate{Base: r.Candidate.Base, Tree: attempt.OutputTree}
			next.CandidateOrigin = CandidateWorker
			next.OriginAttempt = attempt.ID
		}
		target := settledState(r.State, attempt.Outcome)
		// A failure after the one bounded cycle is still a fact: the settle is
		// applied, then the run blocks for a human. It never leaves the
		// attempt pending and never opens a second correction.
		switch {
		case target != StateCorrectionRequired:
			next.State = target
		case next.Corrections >= MaxCorrections:
			next.State = StateBlocked
			next.BlockReason = CorrectionExhaustedReason
		default:
			next.Corrections++
			next.State = target
		}
	case CommandPassVerification:
		next.State = StateReviewing
	case CommandReclassify:
		if slices.ContainsFunc(next.Attempts, func(existing Attempt) bool { return existing.Outcome == OutcomePending }) {
			return Run{}, Event{}, ErrAttemptPending
		}
		next.Routing = cmd.Routing.clone()
	case CommandFinishInline:
		if r.Routing.Route.Kind != RouteInline {
			return Run{}, Event{}, fmt.Errorf("%w: %s only finishes inline work", ErrIllegalTransition, cmd.Kind)
		}
		if r.Routing.PendingDecision {
			return Run{}, Event{}, fmt.Errorf("%w: %s", ErrPendingDecision, r.Routing.Route.Trigger)
		}
		candidate := *cmd.Candidate
		if candidate.Base != r.Candidate.Base {
			return Run{}, Event{}, fmt.Errorf("%w: inline candidate names base %q, run is at %q", ErrForeignCandidate, candidate.Base, r.Candidate.Base)
		}
		if r.Authority.Mode == ModeReadOnly && candidate != r.Candidate {
			return Run{}, Event{}, fmt.Errorf("%w: read-only inline work holds %v, authorized %v", ErrForeignCandidate, candidate, r.Candidate)
		}
		if slices.ContainsFunc(next.Attempts, func(existing Attempt) bool { return existing.Outcome == OutcomePending }) {
			return Run{}, Event{}, ErrAttemptPending
		}
		next.Candidate = candidate
		next.CandidateOrigin = CandidateInline
		next.OriginAttempt = AttemptID{}
		next.State = StateReady
	case CommandCorrect:
		if r.Authority.Mode != ModeChange {
			return Run{}, Event{}, fmt.Errorf("%w: authority is %s", ErrReadOnlyCorrection, r.Authority.Mode)
		}
		candidate := *cmd.Candidate
		if candidate.Base != r.Candidate.Base {
			return Run{}, Event{}, fmt.Errorf("%w: correction names base %q, run is at %q", ErrForeignCandidate, candidate.Base, r.Candidate.Base)
		}
		if candidate.Tree == r.Candidate.Tree {
			return Run{}, Event{}, fmt.Errorf("%w: correction keeps the tree %q", ErrInvalidCandidate, candidate.Tree)
		}
		next.Candidate = candidate
		next.CandidateOrigin = CandidateCorrection
		next.OriginAttempt = AttemptID{}
		next.State = StatePlanned
	case CommandBlock:
		next.BlockReason = cmd.Reason
		next.State = StateBlocked
	case CommandAbort:
		// The abort is durable evidence of a dispatch that never had
		// authority, so it records no attempt: the candidate, the corrections
		// and the attempts stay exactly as they were. It is only reachable from
		// Planned, where a worker dispatch would have started.
		if r.State != StatePlanned {
			return Run{}, Event{}, fmt.Errorf("%w: %s from %s", ErrIllegalTransition, cmd.Kind, r.State)
		}
		abort := cmd.Abort.clone()
		if slices.ContainsFunc(r.Attempts, func(existing Attempt) bool { return existing.ID == abort.Attempt }) {
			return Run{}, Event{}, fmt.Errorf("%w: %v", ErrDuplicateIdentity, abort.Attempt)
		}
		next.Abort = &abort
		next.BlockReason = abort.Reason
		next.State = StateBlocked
	case CommandCancel:
		next.State = StateCancelled
	case CommandInvalidate:
		next.State = StateInvalidated
	default:
		return Run{}, Event{}, fmt.Errorf("%w: %q", ErrInvalidCommand, cmd.Kind)
	}

	if err := next.Validate(); err != nil {
		return Run{}, Event{}, err
	}

	event := Event{
		RunID:           next.ID,
		Sequence:        next.Revision,
		Expected:        r.Revision,
		Key:             cmd.Key,
		Kind:            cmd.Kind,
		State:           next.State,
		Candidate:       next.Candidate,
		CandidateOrigin: next.CandidateOrigin,
		Reason:          next.BlockReason,
	}
	if cmd.Attempt != nil {
		id := cmd.Attempt.ID
		event.Attempt = &id
	}
	if cmd.Kind == CommandReclassify {
		routing := next.Routing.clone()
		event.Routing = &routing
	}
	if cmd.Kind == CommandAbort {
		abort := next.Abort.clone()
		event.Abort = &abort
	}
	if err := event.Validate(); err != nil {
		return Run{}, Event{}, err
	}
	return next, event, nil
}

func (r Run) clone() Run {
	next := r
	next.Authority.Surfaces = slices.Clone(r.Authority.Surfaces)
	next.Authority.Commands = slices.Clone(r.Authority.Commands)
	next.Routing = r.Routing.clone()
	next.Attempts = make([]Attempt, len(r.Attempts))
	for i, attempt := range r.Attempts {
		next.Attempts[i] = attempt.clone()
	}
	next.Keys = slices.Clone(r.Keys)
	if r.Abort != nil {
		abort := r.Abort.clone()
		next.Abort = &abort
	}
	return next
}

// settledState is the state a settled attempt moves to. An explorer in Planned
// returns to Planned for re-classification, a succeeded worker hands over to
// local verification, a succeeded reviewer to validation, and a succeeded
// verifier to Ready. Any other failure opens the one correction cycle.
func settledState(state State, outcome Outcome) State {
	if state == StatePlanned {
		return StatePlanned
	}
	if outcome != OutcomeSucceeded {
		return StateCorrectionRequired
	}
	switch state {
	case StateRunning:
		return StateVerifying
	case StateReviewing:
		return StateValidating
	case StateValidating:
		return StateReady
	default:
		return state
	}
}

// modelIdentity is the review domain's identity rule: variant is an effort,
// not a different model.
func modelIdentity(model string) string { return review.ModelIdentity(model) }
