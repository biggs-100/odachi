package run

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// identitySize is the byte width of every opaque identity. It matches the grant
// domain: 256 bits, base64url without padding, a canonical spelling only.
const identitySize = 32

// RunID is the opaque identity of one local run.
type RunID [identitySize]byte

// StepID is the opaque identity of the planned unit this run executes.
type StepID [identitySize]byte

// AttemptID is the opaque identity of one dispatch of one actor.
type AttemptID [identitySize]byte

// NewAttemptID returns a cryptographically random, non-zero attempt identity.
// A dispatch never derives an attempt from caller text or reuses a prior one.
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
