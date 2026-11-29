package lease_test

import (
	"errors"
	"strings"
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/lease"
	"github.com/biggs-100/odachi/internal/domain/run"
)

// identity builds a non-zero identity of the kind the run domain mints, without
// touching randomness: the value only has to be present and canonical.
func identity(fill byte) (run.RunID, run.AttemptID) {
	var runID run.RunID
	var attemptID run.AttemptID
	runID[0] = fill
	attemptID[0] = fill + 1
	return runID, attemptID
}

// TestIdentityIsDerivedFromRunAndAttemptAndCarriesNoSeparator: the identity is a
// path name, so it must be one segment: two attempts derive two names, one
// attempt always derives the same name, and no separator can split it.
func TestIdentityIsDerivedFromRunAndAttemptAndCarriesNoSeparator(t *testing.T) {
	runID, attempt := identity(1)
	otherRun, otherAttempt := identity(10)

	first, err := domain.NewID(runID, attempt)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	again, err := domain.NewID(runID, attempt)
	if err != nil {
		t.Fatalf("NewID() again error = %v", err)
	}
	if first != again {
		t.Fatalf("NewID() is not deterministic: %v then %v", first, again)
	}

	secondAttempt, err := domain.NewID(runID, otherAttempt)
	if err != nil {
		t.Fatalf("NewID(other attempt) error = %v", err)
	}
	secondRun, err := domain.NewID(otherRun, attempt)
	if err != nil {
		t.Fatalf("NewID(other run) error = %v", err)
	}
	if first == secondAttempt || first == secondRun {
		t.Fatal("two different attempts derived the same lease identity")
	}

	spelled := first.String()
	if len(spelled) != 64 {
		t.Fatalf("encoded identity %q is %d characters, want 64", spelled, len(spelled))
	}
	for _, separator := range []string{"/", "\\", ":", ".", " ", "\x00"} {
		if strings.Contains(spelled, separator) {
			t.Fatalf("encoded identity %q carries the separator %q", spelled, separator)
		}
	}

	parsed, err := domain.ParseID(spelled)
	if err != nil {
		t.Fatalf("ParseID(%q) error = %v", spelled, err)
	}
	if parsed != first {
		t.Fatalf("ParseID() = %v, want %v", parsed, first)
	}
}

// TestIdentityRefusesAZeroOrNonCanonicalValue: an identity is only ever derived,
// never read from a caller, so a zero identity or a path-shaped spelling is a
// refusal rather than a name derived from missing input.
func TestIdentityRefusesAZeroOrNonCanonicalValue(t *testing.T) {
	runID, attempt := identity(1)

	if _, err := domain.NewID(run.RunID{}, attempt); !errors.Is(err, domain.ErrInvalidIdentity) {
		t.Fatalf("NewID(zero run) error = %v, want ErrInvalidIdentity", err)
	}
	if _, err := domain.NewID(runID, run.AttemptID{}); !errors.Is(err, domain.ErrInvalidIdentity) {
		t.Fatalf("NewID(zero attempt) error = %v, want ErrInvalidIdentity", err)
	}

	for _, value := range []string{
		"",
		".",
		"..",
		"../lease",
		"/lease",
		strings.Repeat("a", 63),
		strings.Repeat("a", 65),
		strings.Repeat("A", 64),
		strings.Repeat("a", 64) + "/",
		strings.Repeat("0", 64),
	} {
		t.Run(value, func(t *testing.T) {
			if _, err := domain.ParseID(value); !errors.Is(err, domain.ErrInvalidIdentity) {
				t.Fatalf("ParseID(%q) error = %v, want ErrInvalidIdentity", value, err)
			}
		})
	}
}

// TestDraftRefusesAnOwnerOrSurfaceThatIsNotCanonical: the draft is validated
// before any git or store work, so a hostile owner or surface never reaches a
// lease record or a worktree.
func TestDraftRefusesAnOwnerOrSurfaceThatIsNotCanonical(t *testing.T) {
	runID, attempt := identity(1)

	for _, owner := range []string{"", " ", " worker", "worker ", "wor\tker", "wor\x00ker"} {
		t.Run("owner "+owner, func(t *testing.T) {
			_, err := domain.NewDraft(runID, attempt, owner, []string{"internal/app"})
			if !errors.Is(err, domain.ErrInvalidOwner) {
				t.Fatalf("NewDraft(owner %q) error = %v, want ErrInvalidOwner", owner, err)
			}
		})
	}

	for _, surfaces := range [][]string{
		nil,
		{},
		{""},
		{"/abs/path"},
		{"."},
		{".."},
		{"a/../b"},
		{"a//b"},
		{"a/./b"},
		{`internal\app`},
		{"C:/drive"},
		{"internal/app\x00"},
		{"internal/app", "internal/app"},
	} {
		t.Run(strings.Join(surfaces, ","), func(t *testing.T) {
			_, err := domain.NewDraft(runID, attempt, "odachi-worker", surfaces)
			if !errors.Is(err, domain.ErrInvalidSurface) {
				t.Fatalf("NewDraft(surfaces %q) error = %v, want ErrInvalidSurface", surfaces, err)
			}
		})
	}

	draft, err := domain.NewDraft(runID, attempt, "odachi-worker", []string{"internal/app", "internal/domain"})
	if err != nil {
		t.Fatalf("NewDraft() error = %v", err)
	}
	if err := draft.ID().Validate(); err != nil {
		t.Fatalf("draft identity: %v", err)
	}
}

// TestRecordBindsCanonicalBaseHashesAndACanonicalUTCInstant: T3 reads the record
// to decide staleness, so a base hash or an instant in any other spelling is
// refused instead of compared as text.
func TestRecordBindsCanonicalBaseHashesAndACanonicalUTCInstant(t *testing.T) {
	runID, attempt := identity(1)
	draft, err := domain.NewDraft(runID, attempt, "odachi-worker", []string{"internal/app"})
	if err != nil {
		t.Fatalf("NewDraft() error = %v", err)
	}

	commit := strings.Repeat("a", 40)
	tree := strings.Repeat("b", 40)
	record, err := draft.Record(commit, tree, "2026-11-28T10:00:00Z")
	if err != nil {
		t.Fatalf("Record() error = %v", err)
	}
	if err := record.Validate(); err != nil {
		t.Fatalf("Record.Validate() error = %v", err)
	}
	if record.ID != draft.ID() || record.Run != runID || record.Attempt != attempt {
		t.Fatal("the record does not bind the identity it was drafted from")
	}
	if record.BaseCommit != commit || record.BaseTree != tree || record.CreatedAt != "2026-11-28T10:00:00Z" {
		t.Fatalf("record = %+v, want the base hashes and the UTC instant", record)
	}

	for _, base := range []string{"", strings.Repeat("A", 40), strings.Repeat("a", 39), strings.Repeat("g", 40)} {
		if _, err := draft.Record(base, tree, "2026-11-28T10:00:00Z"); !errors.Is(err, domain.ErrInvalidBase) {
			t.Fatalf("Record(base %q) error = %v, want ErrInvalidBase", base, err)
		}
	}
	for _, baseTree := range []string{"", strings.Repeat("B", 40), strings.Repeat("b", 63)} {
		if _, err := draft.Record(commit, baseTree, "2026-11-28T10:00:00Z"); !errors.Is(err, domain.ErrInvalidBase) {
			t.Fatalf("Record(tree %q) error = %v, want ErrInvalidBase", baseTree, err)
		}
	}
	for _, instant := range []string{
		"",
		"2026-11-28T10:00:00+02:00",
		"2026-11-28T10:00:00.5Z",
		"2026-11-28 10:00:00Z",
		"2026-11-28T10:00:00z",
	} {
		if _, err := draft.Record(commit, tree, instant); !errors.Is(err, domain.ErrInvalidCreatedAt) {
			t.Fatalf("Record(created %q) error = %v, want ErrInvalidCreatedAt", instant, err)
		}
	}
}

// TestRecordOwnsItsSurfacesSoALaterEditCannotWidenTheLease: the surfaces decide
// what a worker may edit, so the draft and every record it produces hold their
// own copy.
func TestRecordOwnsItsSurfacesSoALaterEditCannotWidenTheLease(t *testing.T) {
	runID, attempt := identity(1)
	surfaces := []string{"internal/app"}
	draft, err := domain.NewDraft(runID, attempt, "odachi-worker", surfaces)
	if err != nil {
		t.Fatalf("NewDraft() error = %v", err)
	}

	surfaces[0] = "internal/domain"
	first, err := draft.Record(strings.Repeat("a", 40), strings.Repeat("b", 40), "2026-11-28T10:00:00Z")
	if err != nil {
		t.Fatalf("Record() error = %v", err)
	}
	if first.Surfaces[0] != "internal/app" {
		t.Fatalf("record surfaces = %q, want the draft's own copy", first.Surfaces)
	}

	first.Surfaces[0] = "."
	second, err := draft.Record(strings.Repeat("a", 40), strings.Repeat("b", 40), "2026-11-28T10:00:00Z")
	if err != nil {
		t.Fatalf("Record() again error = %v", err)
	}
	if second.Surfaces[0] != "internal/app" {
		t.Fatalf("second record surfaces = %q, want an unshared copy", second.Surfaces)
	}
}

// TestRecordValidateRefusesAnIdentityThatIsNotTheDerivationOfItsRunAndAttempt: the
// identity is derived from the run and the attempt, so a record whose three parts
// were edited independently would reattribute a lease to another attempt; Validate
// refuses it instead of accepting three facts that cannot all be true.
func TestRecordValidateRefusesAnIdentityThatIsNotTheDerivationOfItsRunAndAttempt(t *testing.T) {
	runID, attempt := identity(1)
	otherRun, otherAttempt := identity(10)
	draft, err := domain.NewDraft(runID, attempt, "odachi-worker", []string{"internal/app"})
	if err != nil {
		t.Fatalf("NewDraft() error = %v", err)
	}
	record, err := draft.Record(strings.Repeat("a", 40), strings.Repeat("b", 40), "2026-11-28T10:00:00Z")
	if err != nil {
		t.Fatalf("Record() error = %v", err)
	}
	if err := record.Validate(); err != nil {
		t.Fatalf("Validate() of the derived record error = %v", err)
	}

	foreign, err := domain.NewID(otherRun, otherAttempt)
	if err != nil {
		t.Fatalf("NewID(other) error = %v", err)
	}

	tampered := record
	tampered.ID = foreign
	err = tampered.Validate()
	if !errors.Is(err, domain.ErrInvalidIdentity) {
		t.Fatalf("Validate(copied identity) error = %v, want ErrInvalidIdentity", err)
	}
	if !errors.Is(err, domain.ErrInvalidLease) {
		t.Fatalf("Validate(copied identity) error = %v, want ErrInvalidLease", err)
	}

	tampered = record
	tampered.Run = otherRun
	if err := tampered.Validate(); !errors.Is(err, domain.ErrInvalidIdentity) {
		t.Fatalf("Validate(copied run) error = %v, want ErrInvalidIdentity", err)
	}

	tampered = record
	tampered.Attempt = otherAttempt
	if err := tampered.Validate(); !errors.Is(err, domain.ErrInvalidIdentity) {
		t.Fatalf("Validate(copied attempt) error = %v, want ErrInvalidIdentity", err)
	}
}

// TestRecordValidateRefusesATamperedValue: a decoded record is validated, so a
// hand-edited base hash or an empty identity is never accepted as this lease.
func TestRecordValidateRefusesATamperedValue(t *testing.T) {
	if err := (domain.Record{}).Validate(); !errors.Is(err, domain.ErrInvalidIdentity) {
		t.Fatalf("zero Record.Validate() error = %v, want ErrInvalidIdentity", err)
	}

	runID, attempt := identity(1)
	draft, err := domain.NewDraft(runID, attempt, "odachi-worker", []string{"internal/app"})
	if err != nil {
		t.Fatalf("NewDraft() error = %v", err)
	}
	record, err := draft.Record(strings.Repeat("a", 40), strings.Repeat("b", 40), "2026-11-28T10:00:00Z")
	if err != nil {
		t.Fatalf("Record() error = %v", err)
	}

	tampered := record
	tampered.BaseTree = strings.Repeat("c", 39)
	if err := tampered.Validate(); !errors.Is(err, domain.ErrInvalidBase) {
		t.Fatalf("tampered tree error = %v, want ErrInvalidBase", err)
	}
	tampered = record
	tampered.Surfaces = []string{"../outside"}
	if err := tampered.Validate(); !errors.Is(err, domain.ErrInvalidSurface) {
		t.Fatalf("tampered surfaces error = %v, want ErrInvalidSurface", err)
	}
}
