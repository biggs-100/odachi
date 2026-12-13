package run

import (
	"encoding/hex"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/biggs-100/odachi/internal/domain/grant"
	"github.com/biggs-100/odachi/internal/domain/review"
)

// Digest is the canonical SHA-256 digest of the task document a run was
// authorized against. It is stored, not recomputed: a run that reads different
// bytes must be invalidated instead of silently rebased.
type Digest [32]byte

// ParseDigest accepts only lowercase canonical SHA-256 hex.
func ParseDigest(value string) (Digest, error) {
	var digest Digest
	decoded, err := hex.DecodeString(value)
	if err != nil || len(decoded) != len(digest) {
		return digest, ErrInvalidDigest
	}
	copy(digest[:], decoded)
	if digest == (Digest{}) || digest.String() != value {
		return digest, ErrInvalidDigest
	}
	return digest, nil
}

// Validate reports whether the digest is present.
func (digest Digest) Validate() error {
	if digest == (Digest{}) {
		return ErrInvalidDigest
	}
	return nil
}

// String returns the canonical hex spelling.
func (digest Digest) String() string { return hex.EncodeToString(digest[:]) }

// Task is the canonical binding of one run to one step of one task document.
// Step and Requirement are the document's ids (T1, R1); the opaque StepID is
// the run's own identity for the unit.
type Task struct {
	Path        string
	Digest      Digest
	Step        string
	Requirement string
}

// Validate checks the task binding. A requirement may be absent when the step
// cites none; when present it is canonical.
func (t Task) Validate() error {
	if err := canonicalRepoPath(t.Path); err != nil {
		return fmt.Errorf("%w: task path: %w", ErrInvalidTask, err)
	}
	if err := t.Digest.Validate(); err != nil {
		return fmt.Errorf("%w: task digest: %w", ErrInvalidTask, err)
	}
	if err := canonicalTaskID(t.Step, 'T'); err != nil {
		return fmt.Errorf("%w: step %q: %w", ErrInvalidTask, t.Step, err)
	}
	if t.Requirement != "" {
		if err := canonicalTaskID(t.Requirement, 'R'); err != nil {
			return fmt.Errorf("%w: requirement %q: %w", ErrInvalidTask, t.Requirement, err)
		}
	}
	return nil
}

// CandidateOrigin names where the run's current candidate came from. It is not
// free text: a candidate is the authority's, a successful worker attempt's
// output, or an explicit correction.
type CandidateOrigin string

const (
	// CandidateAuthority is the candidate the authorization named.
	CandidateAuthority CandidateOrigin = "authority"
	// CandidateWorker is the output tree of a successful worker attempt.
	CandidateWorker CandidateOrigin = "worker"
	// CandidateCorrection is the tree an explicit correction created.
	CandidateCorrection CandidateOrigin = "correction"
	// CandidateInline is the tree an inline completion produced.
	CandidateInline CandidateOrigin = "inline"
)

// Valid reports whether the origin is in the closed vocabulary.
func (origin CandidateOrigin) Valid() bool {
	switch origin {
	case CandidateAuthority, CandidateWorker, CandidateCorrection, CandidateInline:
		return true
	default:
		return false
	}
}

// Candidate is the base and tree a run works over. Both are canonical git
// hashes. The base never changes; one bounded correction changes the tree.
type Candidate struct {
	Base string
	Tree string
}

// Validate checks both hashes.
func (c Candidate) Validate() error {
	if !canonicalTreeHash(c.Base) {
		return fmt.Errorf("%w: base %q is not a canonical tree hash", ErrInvalidCandidate, c.Base)
	}
	if !canonicalTreeHash(c.Tree) {
		return fmt.Errorf("%w: tree %q is not a canonical tree hash", ErrInvalidCandidate, c.Tree)
	}
	return nil
}

// MaxTimeout is the longest wall-clock one attempt may run. A timeout is a
// bound, not a preference: zero or a longer value is refused at the edge.
const MaxTimeout = 24 * time.Hour

// Mode is what an authorization permits. Change work may dispatch a writer;
// read-only work never does, whatever route it records.
type Mode string

const (
	// ModeChange authorizes edits inside the run's surfaces.
	ModeChange Mode = "change"
	// ModeReadOnly authorizes reading, review and verification only.
	ModeReadOnly Mode = "read-only"
)

// Valid reports whether the mode is in the closed vocabulary.
func (mode Mode) Valid() bool {
	switch mode {
	case ModeChange, ModeReadOnly:
		return true
	default:
		return false
	}
}

// Authority is what the run is allowed to touch and run. It is the run's copy
// of the human's authorization: the mode, the task bytes, the candidate, the
// edit surfaces, the verification commands, the policy revision in force and
// the wall-clock bound one attempt may run.
type Authority struct {
	Mode      Mode
	Task      Task
	Candidate Candidate
	Surfaces  []string
	Commands  []string
	Policy    Revision
	Timeout   time.Duration
}

// Validate refuses empty or malformed authority: a run without surfaces, a
// command, a task digest or a policy revision is not authorized work.
func (a Authority) Validate() error {
	if !a.Mode.Valid() {
		return fmt.Errorf("%w: mode %q", ErrInvalidAuthority, a.Mode)
	}
	if err := a.Task.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidAuthority, err)
	}
	if err := a.Candidate.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidAuthority, err)
	}
	if len(a.Surfaces) == 0 {
		return fmt.Errorf("%w: no authorized edit surface", ErrInvalidAuthority)
	}
	seenSurfaces := make([]string, 0, len(a.Surfaces))
	for i, surface := range a.Surfaces {
		if err := canonicalRepoPath(NormalizedSurface(surface)); err != nil {
			return fmt.Errorf("%w: surface %d: %w", ErrInvalidAuthority, i, err)
		}
		normalized := NormalizedSurface(surface)
		if slices.Contains(seenSurfaces, normalized) {
			return fmt.Errorf("%w: surface %q appears twice", ErrInvalidAuthority, surface)
		}
		seenSurfaces = append(seenSurfaces, normalized)
	}
	if len(a.Commands) == 0 {
		return fmt.Errorf("%w: no authorized command", ErrInvalidAuthority)
	}
	for i, command := range a.Commands {
		if err := canonicalCommandText(command); err != nil {
			return fmt.Errorf("%w: command %d: %w", ErrInvalidAuthority, i, err)
		}
		if slices.Contains(a.Commands[:i], command) {
			return fmt.Errorf("%w: command %q appears twice", ErrInvalidAuthority, command)
		}
	}
	if err := a.Policy.Validate(); err != nil {
		return fmt.Errorf("%w: policy revision: %w", ErrInvalidAuthority, err)
	}
	if a.Timeout <= 0 || a.Timeout > MaxTimeout {
		return fmt.Errorf("%w: timeout %s is not bounded by %s", ErrInvalidAuthority, a.Timeout, MaxTimeout)
	}
	return nil
}

// Role is the kind of actor an attempt dispatches.
type Role string

const (
	// RoleWorker edits inside the authorized surfaces.
	RoleWorker Role = "worker"
	// RoleExplorer reads to map or explore and never edits.
	RoleExplorer Role = "explorer"
	// RoleReviewer reads the frozen candidate and never moves it.
	RoleReviewer Role = "reviewer"
	// RoleVerifier reads the frozen candidate and never moves it.
	RoleVerifier Role = "verifier"
)

// Valid reports whether the role is in the closed vocabulary.
func (role Role) Valid() bool {
	switch role {
	case RoleWorker, RoleExplorer, RoleReviewer, RoleVerifier:
		return true
	default:
		return false
	}
}

// Outcome is what an attempt ended as. Pending is the dispatched state; the
// other two are facts the tool records when the attempt is settled.
type Outcome string

const (
	// OutcomePending is a dispatched attempt with no recorded result.
	OutcomePending Outcome = "pending"
	// OutcomeSucceeded is a zero-exit attempt over a stable candidate.
	OutcomeSucceeded Outcome = "succeeded"
	// OutcomeFailed is an attempt that exited non-zero or broke its binding.
	OutcomeFailed Outcome = "failed"
)

// Valid reports whether the outcome is in the closed vocabulary.
func (outcome Outcome) Valid() bool {
	switch outcome {
	case OutcomePending, OutcomeSucceeded, OutcomeFailed:
		return true
	default:
		return false
	}
}

// Attempt is one dispatch of one actor under one durable grant and one fresh
// session. Mission is the contract that actor actually received, derived by its
// role: a worker runs the recorded mission, and explorer, reviewer and verifier
// run a role-correct mission narrowed from the authority. PlannedModel may be
// empty because OpenCode resolves its default; ObservedModel is recorded later
// and is the fact. A variant is not part of the identity, so planned and
// observed may differ only there.
type Attempt struct {
	ID            AttemptID
	Run           RunID
	Role          Role
	Runtime       string
	PlannedModel  string
	ObservedModel string
	Grant         grant.ID
	Session       grant.SessionID
	Candidate     Candidate
	Mission       Mission
	OutputTree    string
	StartedAt     string
	FinishedAt    string
	Outcome       Outcome
}

// ModelMismatch reports whether a planned model and the observed model name
// different identities. It never changes a verdict; it keeps the fact visible.
func (a Attempt) ModelMismatch() bool {
	if a.PlannedModel == "" || a.ObservedModel == "" {
		return false
	}
	return modelIdentity(a.PlannedModel) != modelIdentity(a.ObservedModel)
}

// Validate checks every binding of one attempt. A pending attempt carries no
// result; a settled attempt names its instants, its observed model and, for a
// reviewer or verifier, the very tree it was handed.
func (a Attempt) Validate() error {
	if err := a.ID.Validate(); err != nil {
		return fmt.Errorf("%w: identity: %w", ErrInvalidAttempt, err)
	}
	if err := a.Run.Validate(); err != nil {
		return fmt.Errorf("%w: run identity: %w", ErrInvalidAttempt, err)
	}
	role := a.Role
	if !role.Valid() {
		return fmt.Errorf("%w: role %q", ErrInvalidAttempt, a.Role)
	}
	if err := a.Mission.Validate(); err != nil {
		return fmt.Errorf("%w: mission: %w", ErrInvalidAttempt, err)
	}
	if a.Mission.Role != role {
		// A reviewer or verifier must never be handed the worker's mission:
		// its role decides what it may do.
		return fmt.Errorf("%w: a %s attempt carries a %s mission", ErrInvalidAttempt, role, a.Mission.Role)
	}
	if !canonicalRuntime(a.Runtime) {
		return fmt.Errorf("%w: runtime %q is not a canonical runtime name", ErrInvalidAttempt, a.Runtime)
	}
	if a.PlannedModel != "" {
		if err := canonicalModel(a.PlannedModel); err != nil {
			return fmt.Errorf("%w: planned model: %w", ErrInvalidAttempt, err)
		}
	}
	if a.ObservedModel != "" {
		if err := canonicalModel(a.ObservedModel); err != nil {
			return fmt.Errorf("%w: observed model: %w", ErrInvalidAttempt, err)
		}
	}
	if err := a.Grant.Validate(); err != nil {
		return fmt.Errorf("%w: grant: %w", ErrInvalidAttempt, err)
	}
	if !safeSession(string(a.Session)) {
		return fmt.Errorf("%w: session %q is not a safe identity", ErrInvalidAttempt, a.Session)
	}
	if err := a.Candidate.Validate(); err != nil {
		return fmt.Errorf("%w: candidate: %w", ErrInvalidAttempt, err)
	}
	if a.OutputTree != "" && !canonicalTreeHash(a.OutputTree) {
		return fmt.Errorf("%w: output tree %q is not a canonical tree hash", ErrInvalidAttempt, a.OutputTree)
	}
	if !a.Outcome.Valid() {
		return fmt.Errorf("%w: outcome %q", ErrInvalidAttempt, a.Outcome)
	}

	if a.Outcome == OutcomePending {
		if a.ObservedModel != "" {
			return fmt.Errorf("%w: a pending attempt names an observed model", ErrInvalidAttempt)
		}
		if a.OutputTree != "" {
			return fmt.Errorf("%w: a pending attempt names an output tree", ErrInvalidAttempt)
		}
		if a.FinishedAt != "" {
			return fmt.Errorf("%w: a pending attempt names a finish", ErrInvalidAttempt)
		}
		if a.StartedAt != "" {
			// The start instant is validated where it arrives, so a malformed
			// spelling is refused at dispatch instead of poisoning settlement.
			if _, err := canonicalInstant(a.StartedAt); err != nil {
				return fmt.Errorf("%w: started_at %q is not canonical RFC3339 UTC", ErrInvalidAttempt, a.StartedAt)
			}
		}
		return nil
	}

	if a.ObservedModel == "" {
		return fmt.Errorf("%w: a settled attempt names no observed model", ErrInvalidAttempt)
	}
	if a.StartedAt == "" || a.FinishedAt == "" {
		return fmt.Errorf("%w: a settled attempt names both instants", ErrInvalidAttempt)
	}
	started, err := canonicalInstant(a.StartedAt)
	if err != nil {
		return fmt.Errorf("%w: started_at %q is not canonical RFC3339 UTC", ErrInvalidAttempt, a.StartedAt)
	}
	finished, err := canonicalInstant(a.FinishedAt)
	if err != nil {
		return fmt.Errorf("%w: finished_at %q is not canonical RFC3339 UTC", ErrInvalidAttempt, a.FinishedAt)
	}
	if finished.Before(started) {
		return fmt.Errorf("%w: finished %s before started %s", ErrInvalidAttempt, a.FinishedAt, a.StartedAt)
	}
	if a.Role == RoleWorker && a.Outcome == OutcomeSucceeded && a.OutputTree == "" {
		return fmt.Errorf("%w: a succeeded worker names no output tree", ErrInvalidAttempt)
	}
	switch a.Role {
	case RoleReviewer, RoleVerifier:
		// A settled review or verification always names the frozen tree it
		// read, including a failure: no evidence after a snapshot mismatch.
		if a.OutputTree == "" {
			return fmt.Errorf("%w: a settled %s names no tree it read", ErrInvalidAttempt, a.Role)
		}
		if a.OutputTree != a.Candidate.Tree {
			return fmt.Errorf("%w: a %s names output tree %q and candidate tree %q", ErrInvalidAttempt, a.Role, a.OutputTree, a.Candidate.Tree)
		}
	case RoleExplorer:
		if a.OutputTree != "" && a.OutputTree != a.Candidate.Tree {
			return fmt.Errorf("%w: an explorer names output tree %q and candidate tree %q", ErrInvalidAttempt, a.OutputTree, a.Candidate.Tree)
		}
	}
	return nil
}

// clone owns the mission slices a caller could still be holding.
func (a Attempt) clone() Attempt {
	next := a
	next.Mission = a.Mission.clone()
	return next
}

// canonicalRepoPath accepts a repository-relative, slash-separated path or
// narrow glob that is already clean. It refuses the root itself, traversal,
// absolute paths, backslashes, drive letters and control characters.
func canonicalRepoPath(value string) error {
	if value == "" || len(value) > 512 {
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

// canonicalTaskID accepts T1, T2, ... or R1, R2, ... with no padding.
func canonicalTaskID(value string, prefix byte) error {
	if len(value) < 2 || len(value) > 7 || value[0] != prefix {
		return fmt.Errorf("%q is not a canonical step id", value)
	}
	digits := value[1:]
	number, err := strconv.Atoi(digits)
	if err != nil || number <= 0 || strconv.Itoa(number) != digits {
		return fmt.Errorf("%q is not a canonical step id", value)
	}
	return nil
}

// canonicalCommandText accepts the verification command the run may execute.
// It is one trimmed line, never a control sequence.
func canonicalCommandText(value string) error {
	if value == "" || len(value) > 512 {
		return fmt.Errorf("command %q is empty or too long", value)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("command %q is not UTF-8", value)
	}
	if strings.TrimSpace(value) != value {
		return fmt.Errorf("command %q carries surrounding whitespace", value)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("command %q carries a control character", value)
		}
	}
	return nil
}

// canonicalReason validates the one-line reason a blocked run carries.
func canonicalReason(value string) error {
	if value == "" || len(value) > 512 {
		return fmt.Errorf("reason %q is empty or too long", value)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("reason %q is not UTF-8", value)
	}
	if strings.TrimSpace(value) != value {
		return fmt.Errorf("reason %q carries surrounding whitespace", value)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("reason %q carries a control character", value)
		}
	}
	return nil
}

// canonicalRuntime accepts a lowercase runtime identifier.
func canonicalRuntime(value string) bool {
	if len(value) == 0 || len(value) > 64 {
		return false
	}
	for i, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
		case i > 0 && (r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.'):
		default:
			return false
		}
	}
	return true
}

// safeSession mirrors the grant domain's session grammar. The domain keeps its
// validator unexported, so this is the same rule, not a second one.
func safeSession(value string) bool {
	if len(value) == 0 || len(value) > 256 {
		return false
	}
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-', r == '_', r == '.', r == ':':
		default:
			return false
		}
	}
	return true
}

// canonicalModel refuses whitespace and shell code. The model replaces
// {model} inside a command, so it is an identifier; review.NormalizeModel owns
// the one alphabet.
func canonicalModel(value string) error {
	if value != strings.TrimSpace(value) {
		return fmt.Errorf("model %q carries surrounding whitespace", value)
	}
	_, err := review.NormalizeModel(value)
	return err
}

// canonicalTreeHash accepts the hex git writes for a tree or a commit: 40 or
// 64 lowercase characters, whole.
func canonicalTreeHash(value string) bool {
	return canonicalHex(value, 40, 64)
}

func canonicalHex(value string, lengths ...int) bool {
	matched := false
	for _, length := range lengths {
		if len(value) == length {
			matched = true
			break
		}
	}
	if !matched {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// canonicalInstant accepts the UTC, RFC3339 spelling the tool seals.
func canonicalInstant(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	if parsed.UTC().Format(time.RFC3339) != value {
		return time.Time{}, fmt.Errorf("%s is not the canonical UTC spelling", value)
	}
	return parsed, nil
}
