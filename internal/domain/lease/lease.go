// Package lease models one durable claim on a detached worktree: the identity a
// run and an attempt derive, and the record that binds that identity to the base
// the worker starts from and the surfaces it may edit.
//
// The domain is pure. It reads no clock, disk or network: the base hashes and the
// creation instant arrive as canonical strings, and the identity is derived from
// identities the caller already validated. Git and storage live outside, in the
// adapters and the application service that compose this value.
package lease

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/biggs-100/odachi/internal/domain/run"
)

const (
	// identitySize is the byte width of the derived lease identity. It is the
	// width of the run and grant identities this one is derived from.
	identitySize = 32
	// identityDomain separates this derivation from any other use of the same
	// digest, so a lease identity can never collide with another fact.
	identityDomain = "odachi/lease/v1"
	// maxOwner bounds the owner label. It is a name, not prose.
	maxOwner = 256
	// maxSurface bounds one repository-relative surface. It mirrors the run's
	// authority grammar.
	maxSurface = 512
)

// The domain names every refusal, so a caller can branch on the cause without
// matching a message.
var (
	// ErrInvalidLease is the base error for an inconsistent lease value.
	ErrInvalidLease = errors.New("invalid lease")
	// ErrInvalidIdentity is the base error for a lease identity that is not a
	// value derived from a present run and attempt.
	ErrInvalidIdentity = errors.New("invalid lease identity")
	// ErrInvalidOwner is the base error for a missing or non-canonical owner.
	ErrInvalidOwner = errors.New("invalid lease owner")
	// ErrInvalidBase is the base error for a base commit or tree that is not a
	// canonical git hash.
	ErrInvalidBase = errors.New("invalid lease base")
	// ErrInvalidSurface is the base error for an edit surface that is not a clean
	// repository-relative path.
	ErrInvalidSurface = errors.New("invalid lease surface")
	// ErrInvalidCreatedAt is the base error for a creation instant that is not
	// the canonical UTC spelling of an RFC 3339 time.
	ErrInvalidCreatedAt = errors.New("invalid lease creation time")
)

// ID is the derived identity of one lease: 256 bits of SHA-256 over the run and
// the attempt it belongs to.
//
// It is not a random value and it is not read from a caller. The derivation is
// the rule that makes a retry the same lease and a different attempt a different
// one, so the name can never be supplied as free text. The canonical spelling is
// lowercase hex, which carries no path separator, no dot segment and no drive
// letter: it is safe as one directory name by construction.
type ID [identitySize]byte

// NewID derives the lease identity from the run and the attempt that hold it.
// Both must be present: a lease of no run or of no attempt names nothing.
func NewID(runID run.RunID, attemptID run.AttemptID) (ID, error) {
	if err := runID.Validate(); err != nil {
		return ID{}, fmt.Errorf("%w: run identity: %w", ErrInvalidIdentity, err)
	}
	if err := attemptID.Validate(); err != nil {
		return ID{}, fmt.Errorf("%w: attempt identity: %w", ErrInvalidIdentity, err)
	}

	hasher := sha256.New()
	writeField(hasher, identityDomain)
	writeField(hasher, runID.String())
	writeField(hasher, attemptID.String())

	var id ID
	copy(id[:], hasher.Sum(nil))
	return id, nil
}

// ParseID accepts only the canonical lowercase hex spelling of a non-zero
// identity. The round trip is the test: an uppercase or shortened spelling names
// a different file path than the writer published.
func ParseID(value string) (ID, error) {
	decoded, err := hex.DecodeString(value)
	if err != nil || len(decoded) != identitySize {
		return ID{}, ErrInvalidIdentity
	}
	var id ID
	copy(id[:], decoded)
	if id.Validate() != nil || id.String() != value {
		return ID{}, ErrInvalidIdentity
	}
	return id, nil
}

// Validate reports whether the identity is present.
func (id ID) Validate() error {
	if id == (ID{}) {
		return ErrInvalidIdentity
	}
	return nil
}

// String returns the canonical lowercase hex spelling.
func (id ID) String() string { return hex.EncodeToString(id[:]) }

// writeField writes one length-prefixed field, so a value containing the
// separator could not collide with a different split of the same bytes.
func writeField(writer io.Writer, value string) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(value)))
	_, _ = writer.Write(length[:])
	_, _ = writer.Write([]byte(value))
}

// Draft is a lease whose identity, owner and surfaces are already validated but
// whose base tree is not known yet. It exists so the caller can refuse every
// hostile input before it creates a worktree or publishes a record.
type Draft struct {
	id       ID
	run      run.RunID
	attempt  run.AttemptID
	owner    string
	surfaces []string
}

// NewDraft validates the parts of a lease that need no repository: the derived
// identity, the owner and the edit surfaces. The surfaces are copied, so a later
// edit to the caller's slice cannot widen what the worker may touch.
func NewDraft(runID run.RunID, attemptID run.AttemptID, owner string, surfaces []string) (Draft, error) {
	id, err := NewID(runID, attemptID)
	if err != nil {
		return Draft{}, err
	}
	if err := validateOwner(owner); err != nil {
		return Draft{}, err
	}
	owned, err := canonicalSurfaces(surfaces)
	if err != nil {
		return Draft{}, err
	}
	return Draft{id: id, run: runID, attempt: attemptID, owner: owner, surfaces: owned}, nil
}

// ID is the identity this draft derives, and the name both the worktree and the
// record hang from.
func (draft Draft) ID() ID { return draft.id }

// Record binds the resolved base commit, its tree and the creation instant to the
// draft. The result is validated, so a caller can never publish a value the
// domain refuses.
func (draft Draft) Record(baseCommit, baseTree, createdAt string) (Record, error) {
	record := Record{
		ID:         draft.id,
		Run:        draft.run,
		Attempt:    draft.attempt,
		Owner:      draft.owner,
		BaseCommit: baseCommit,
		BaseTree:   baseTree,
		Surfaces:   slices.Clone(draft.surfaces),
		CreatedAt:  createdAt,
	}
	if err := record.Validate(); err != nil {
		return Record{}, err
	}
	return record, nil
}

// Record is the durable value one lease publishes: which run and attempt hold it,
// who owns it, the commit and tree the worktree was checked out at, the surfaces
// the worker may edit and when it was created.
type Record struct {
	ID         ID
	Run        run.RunID
	Attempt    run.AttemptID
	Owner      string
	BaseCommit string
	BaseTree   string
	Surfaces   []string
	CreatedAt  string
}

// Validate checks the whole record. A decoded record goes through this function,
// so a hand-edited hash, a widened surface or a local-time instant is refused
// instead of trusted.
func (record Record) Validate() error {
	if err := record.ID.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidLease, err)
	}
	if err := record.Run.Validate(); err != nil {
		return fmt.Errorf("%w: run identity: %w", ErrInvalidLease, err)
	}
	if err := record.Attempt.Validate(); err != nil {
		return fmt.Errorf("%w: attempt identity: %w", ErrInvalidLease, err)
	}
	// The identity is derived, never stored free: a record whose three parts were
	// edited independently would reattribute a lease to another attempt, so the
	// derivation is the check that binds them before any other field can matter.
	expected, err := NewID(record.Run, record.Attempt)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidLease, err)
	}
	if record.ID != expected {
		return fmt.Errorf("%w: identity %s is not the derivation of run %s and attempt %s: %w", ErrInvalidLease, record.ID, record.Run, record.Attempt, ErrInvalidIdentity)
	}
	if err := validateOwner(record.Owner); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidLease, err)
	}
	if !canonicalHash(record.BaseCommit) {
		return fmt.Errorf("%w: base commit %q is not a canonical git hash: %w", ErrInvalidLease, record.BaseCommit, ErrInvalidBase)
	}
	if !canonicalHash(record.BaseTree) {
		return fmt.Errorf("%w: base tree %q is not a canonical git hash: %w", ErrInvalidLease, record.BaseTree, ErrInvalidBase)
	}
	if _, err := canonicalSurfaces(record.Surfaces); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidLease, err)
	}
	if err := validateCreatedAt(record.CreatedAt); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidLease, err)
	}
	return nil
}

// validateOwner accepts a present, trimmed, printable label. The owner is a name
// for the attempt, never a path: no value here reaches a directory name.
func validateOwner(value string) error {
	if value == "" || len(value) > maxOwner {
		return fmt.Errorf("%w: %q is empty or too long", ErrInvalidOwner, value)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("%w: %q is not UTF-8", ErrInvalidOwner, value)
	}
	if strings.TrimSpace(value) != value {
		return fmt.Errorf("%w: %q carries surrounding whitespace", ErrInvalidOwner, value)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("%w: %q carries a control character", ErrInvalidOwner, value)
		}
	}
	return nil
}

// canonicalSurfaces validates and copies the edit surfaces. Each is a clean,
// repository-relative, slash-separated path: no root, no traversal, no absolute
// path, no backslash, no drive letter and no control character. A trailing
// slash names a directory and is normalized away, so the stored spelling is
// the one fences matches against. A surface set is what the worker may edit,
// so a duplicate is refused rather than collapsed.
func canonicalSurfaces(surfaces []string) ([]string, error) {
	if len(surfaces) == 0 {
		return nil, fmt.Errorf("%w: the lease names no edit surface", ErrInvalidSurface)
	}
	owned := make([]string, len(surfaces))
	for i, surface := range surfaces {
		normalized := run.NormalizedSurface(surface)
		if err := validateSurface(normalized); err != nil {
			return nil, fmt.Errorf("%w: surface %d: %w", ErrInvalidSurface, i, err)
		}
		if slices.Contains(owned[:i], normalized) {
			return nil, fmt.Errorf("%w: surface %q appears twice", ErrInvalidSurface, surface)
		}
		owned[i] = normalized
	}
	return owned, nil
}

// validateSurface is the one rule canonicalSurfaces applies per path.
func validateSurface(value string) error {
	if value == "" || len(value) > maxSurface {
		return fmt.Errorf("path %q is empty or too long", value)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("path %q is not UTF-8", value)
	}
	if strings.ContainsRune(value, '\\') {
		return fmt.Errorf("path %q carries a backslash", value)
	}
	if strings.ContainsRune(value, ':') {
		return fmt.Errorf("path %q carries a drive or stream separator", value)
	}
	if path.IsAbs(value) || value == "." || path.Clean(value) != value {
		return fmt.Errorf("path %q is not a clean repository-relative path", value)
	}
	if value == ".." || strings.HasPrefix(value, "../") || strings.Contains(value, "/../") {
		return fmt.Errorf("path %q escapes the repository", value)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("path %q carries a control character", value)
		}
	}
	return nil
}

// canonicalHash accepts exactly the hex git writes for a commit or a tree: 40 or
// 64 lowercase characters, whole.
func canonicalHash(value string) bool {
	if len(value) != 40 && len(value) != 64 {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// validateCreatedAt accepts only the canonical UTC RFC 3339 spelling the writer
// publishes, so T3 can compare instants as text and read them as time.
func validateCreatedAt(value string) error {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return fmt.Errorf("%w: %q is not RFC 3339: %w", ErrInvalidCreatedAt, value, err)
	}
	if parsed.UTC().Format(time.RFC3339) != value {
		return fmt.Errorf("%w: %q is not the canonical UTC spelling", ErrInvalidCreatedAt, value)
	}
	return nil
}
