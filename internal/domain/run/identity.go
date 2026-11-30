package run

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
)

// identitySize is the byte width of every opaque identity. It matches the grant
// domain: 256 bits, base64url without padding, a canonical spelling only.
const identitySize = 32

// attemptKeyDomain separates the deterministic attempt derivation from any other
// use of the same hash, so a key can never collide with another identity rule.
const attemptKeyDomain = "odachi/run-attempt/v1"

// RunID is the opaque identity of one local run.
type RunID [identitySize]byte

// StepID is the opaque identity of the planned unit this run executes.
type StepID [identitySize]byte

// AttemptID is the opaque identity of one dispatch of one actor.
type AttemptID [identitySize]byte

// NewAttemptID returns a cryptographically random, non-zero attempt identity.
// It exists for callers that need an opaque identity with no intent behind it;
// a managed dispatch derives its attempt from its key instead.
func NewAttemptID() (AttemptID, error) {
	for {
		var id AttemptID
		if _, err := rand.Read(id[:]); err != nil {
			return AttemptID{}, fmt.Errorf("generate attempt ID: %w", err)
		}
		if id.Validate() == nil {
			return id, nil
		}
	}
}

// AttemptIDFor derives the attempt identity one dispatch key names. The same run
// and the same key always derive the same attempt, so a retry reaches the one
// lease that key already created instead of allocating a second one. The
// derivation is length-prefixed over the run identity and the key, so no two
// inputs can share a byte split.
func AttemptIDFor(runID RunID, key IdempotencyKey) (AttemptID, error) {
	if err := runID.Validate(); err != nil {
		return AttemptID{}, fmt.Errorf("%w: %w", ErrInvalidIdentity, err)
	}
	if err := key.Validate(); err != nil {
		return AttemptID{}, fmt.Errorf("%w: %w", ErrInvalidIdempotencyKey, err)
	}

	hasher := sha256.New()
	writeIdentityField(hasher, attemptKeyDomain)
	writeIdentityField(hasher, runID.String())
	writeIdentityField(hasher, key.String())

	var id AttemptID
	copy(id[:], hasher.Sum(nil))
	if err := id.Validate(); err != nil {
		return AttemptID{}, err
	}
	return id, nil
}

// writeIdentityField writes one length-prefixed field, so a value carrying the
// separator cannot collide with a different split of the same bytes.
func writeIdentityField(writer io.Writer, value string) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(value)))
	_, _ = writer.Write(length[:])
	_, _ = writer.Write([]byte(value))
}

// ParseRunID accepts only the canonical encoding of a non-zero 256-bit value.
func ParseRunID(value string) (RunID, error) {
	raw, err := parseIdentity(value)
	return RunID(raw), err
}

// ParseStepID accepts only the canonical encoding of a non-zero 256-bit value.
func ParseStepID(value string) (StepID, error) {
	raw, err := parseIdentity(value)
	return StepID(raw), err
}

// ParseAttemptID accepts only the canonical encoding of a non-zero 256-bit value.
func ParseAttemptID(value string) (AttemptID, error) {
	raw, err := parseIdentity(value)
	return AttemptID(raw), err
}

// Validate reports whether the identity is present.
func (id RunID) Validate() error { return validateIdentity(id[:]) }

// Validate reports whether the identity is present.
func (id StepID) Validate() error { return validateIdentity(id[:]) }

// Validate reports whether the identity is present.
func (id AttemptID) Validate() error { return validateIdentity(id[:]) }

// String returns the canonical encoding.
func (id RunID) String() string { return formatIdentity(id[:]) }

// String returns the canonical encoding.
func (id StepID) String() string { return formatIdentity(id[:]) }

// String returns the canonical encoding.
func (id AttemptID) String() string { return formatIdentity(id[:]) }

func parseIdentity(value string) ([identitySize]byte, error) {
	var raw [identitySize]byte
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(decoded) != identitySize {
		return raw, ErrInvalidIdentity
	}
	copy(raw[:], decoded)
	if validateIdentity(raw[:]) != nil || formatIdentity(raw[:]) != value {
		return raw, ErrInvalidIdentity
	}
	return raw, nil
}

func validateIdentity(raw []byte) error {
	for _, b := range raw {
		if b != 0 {
			return nil
		}
	}
	return ErrInvalidIdentity
}

func formatIdentity(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}
