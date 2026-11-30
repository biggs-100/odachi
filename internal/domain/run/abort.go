package run

import (
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/biggs-100/odachi/internal/domain/grant"
)

// AbortStage is the closed vocabulary of the point at which a managed dispatch
// failed before its attempt could be appended. It is not a message: the stage
// says where the authority chain stopped, and the reason says what happened.
type AbortStage string

const (
	// AbortGrantIssue is a grant that could not be issued or came back
	// unbound.
	AbortGrantIssue AbortStage = "grant-issue"
	// AbortGrantClaim is a grant that could not be claimed.
	AbortGrantClaim AbortStage = "grant-claim"
	// AbortStartFresh is a runtime that could not create a fresh session.
	AbortStartFresh AbortStage = "start-fresh"
	// AbortSession is a session whose facts the run refuses: a missing
	// identity, an unusable observed model, or a grant that will not bind it.
	AbortSession AbortStage = "session"
	// AbortBindSession is a durable session binding that failed or named
	// another grant.
	AbortBindSession AbortStage = "bind-session"
	// AbortDispatchAppend is the initial dispatch append: a CAS conflict, a
	// write failure or an unknown journal outcome.
	AbortDispatchAppend AbortStage = "dispatch-append"
)

// Valid reports whether the stage is in the closed vocabulary.
func (stage AbortStage) Valid() bool {
	switch stage {
	case AbortGrantIssue, AbortGrantClaim, AbortStartFresh, AbortSession, AbortBindSession, AbortDispatchAppend:
		return true
	default:
		return false
	}
}

// LeaseID is the canonical identity of the exact lease a failed dispatch
// created. The lease domain derives it from the run and the attempt; this pure
// package carries the spelling so an abort can prove which lease it speaks for
// without importing the lease domain. Cleanup compares it byte for byte.
type LeaseID [identitySize]byte

// ParseLeaseID accepts only the canonical lowercase hex spelling of a non-zero
// 256-bit value.
func ParseLeaseID(value string) (LeaseID, error) {
	decoded, err := hex.DecodeString(value)
	if len(value) != 2*identitySize || err != nil {
		return LeaseID{}, ErrInvalidIdentity
	}
	var id LeaseID
	copy(id[:], decoded)
	if err := id.Validate(); err != nil || id.String() != value {
		return LeaseID{}, ErrInvalidIdentity
	}
	return id, nil
}

// Validate reports whether the lease identity is present.
func (id LeaseID) Validate() error {
	if id == (LeaseID{}) {
		return ErrInvalidIdentity
	}
	return nil
}

// String returns the canonical lowercase hex spelling.
func (id LeaseID) String() string { return hex.EncodeToString(id[:]) }

// Abort is one managed dispatch that failed before its attempt had authority.
// It is a dedicated event instead of a fourth outcome: every Attempt in a run
// still names a grant and a session that existed, and the abort is the one
// durable record replay, status and lease cleanup read.
//
// It carries the exact lease the failed dispatch created: identity, owner,
// base commit and tree, surfaces and creation instant. Grant and Session are
// optional because a failure can happen before either exists.
type Abort struct {
	Run        RunID
	Key        IdempotencyKey
	Attempt    AttemptID
	Stage      AbortStage
	Reason     string
	Lease      LeaseID
	Owner      string
	BaseCommit string
	BaseTree   string
	Surfaces   []string
	CreatedAt  string
	OccurredAt string
	Grant      grant.ID
	Session    grant.SessionID
}

// Validate checks the abort's own shape and its deterministic identity: the
// attempt it names must be the one the run and the caller's key derive, so a
// recorded abort can never point at another dispatch's lease.
func (a Abort) Validate() error {
	if err := a.Run.Validate(); err != nil {
		return fmt.Errorf("%w: abort run identity: %w", ErrInvalidAbort, err)
	}
	if err := a.Key.Validate(); err != nil {
		return fmt.Errorf("%w: abort key: %w", ErrInvalidAbort, err)
	}
	if err := a.Attempt.Validate(); err != nil {
		return fmt.Errorf("%w: abort attempt identity: %w", ErrInvalidAbort, err)
	}
	derived, err := AttemptIDFor(a.Run, a.Key)
	if err != nil || derived != a.Attempt {
		return fmt.Errorf("%w: the abort attempt is not the identity its run and key derive: %w", ErrInvalidAbort, ErrInvalidAttempt)
	}
	if !a.Stage.Valid() {
		return fmt.Errorf("%w: stage %q", ErrInvalidAbort, a.Stage)
	}
	if err := canonicalReason(a.Reason); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidAbort, err)
	}
	if err := a.Lease.Validate(); err != nil {
		return fmt.Errorf("%w: lease identity: %w", ErrInvalidAbort, err)
	}
	if err := canonicalOwner(a.Owner); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidAbort, err)
	}
	if !canonicalTreeHash(a.BaseCommit) {
		return fmt.Errorf("%w: base commit %q is not a canonical commit hash", ErrInvalidAbort, a.BaseCommit)
	}
	if !canonicalTreeHash(a.BaseTree) {
		return fmt.Errorf("%w: base tree %q is not a canonical tree hash", ErrInvalidAbort, a.BaseTree)
	}
	if err := canonicalSurfaceSet(a.Surfaces); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidAbort, err)
	}
	if _, err := canonicalInstant(a.CreatedAt); err != nil {
		return fmt.Errorf("%w: created_at %q is not canonical RFC3339 UTC", ErrInvalidAbort, a.CreatedAt)
	}
	occurred, err := canonicalInstant(a.OccurredAt)
	if err != nil {
		return fmt.Errorf("%w: occurred_at %q is not canonical RFC3339 UTC", ErrInvalidAbort, a.OccurredAt)
	}
	created, err := canonicalInstant(a.CreatedAt)
	if err != nil {
		return fmt.Errorf("%w: created_at %q is not canonical RFC3339 UTC", ErrInvalidAbort, a.CreatedAt)
	}
	if occurred.Before(created) {
		return fmt.Errorf("%w: the abort happened before its lease was created", ErrInvalidAbort)
	}
	if a.Grant != (grant.ID{}) {
		if err := a.Grant.Validate(); err != nil {
			return fmt.Errorf("%w: grant identity: %w", ErrInvalidAbort, err)
		}
	}
	if a.Session != "" && !safeSession(string(a.Session)) {
		return fmt.Errorf("%w: session %q is not a safe identity", ErrInvalidAbort, a.Session)
	}
	return nil
}

// clone owns the surface slice a caller could still be holding, so an applied
// abort cannot be widened after it is recorded.
func (a Abort) clone() Abort {
	next := a
	next.Surfaces = slices.Clone(a.Surfaces)
	return next
}

// canonicalOwner keeps the lease owner one clean, non-empty line. It is the same
// rule the lease domain applies; the two domains cannot share the function
// without one importing the other.
func canonicalOwner(value string) error {
	if value == "" || len(value) > 512 {
		return fmt.Errorf("owner %q is empty or too long", value)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("owner %q is not UTF-8", value)
	}
	if strings.TrimSpace(value) != value {
		return fmt.Errorf("owner %q carries surrounding whitespace", value)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("owner %q carries a control character", value)
		}
	}
	return nil
}

// canonicalSurfaceSet is the abort's surface list: at least one exact
// repository-relative path, never a duplicate. The abort describes a lease that
// existed, so an empty set is not a value a writer could have produced.
func canonicalSurfaceSet(surfaces []string) error {
	if len(surfaces) == 0 {
		return fmt.Errorf("%w: the lease names no surface", ErrInvalidAbort)
	}
	for i, surface := range surfaces {
		if err := canonicalRepoPath(surface); err != nil {
			return fmt.Errorf("%w: surface %q", ErrInvalidAbort, surface)
		}
		if slices.Contains(surfaces[:i], surface) {
			return fmt.Errorf("%w: surface %q repeats", ErrInvalidAbort, surface)
		}
	}
	return nil
}
