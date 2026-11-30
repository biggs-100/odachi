package lease_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	applease "github.com/biggs-100/odachi/internal/app/lease"
	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
)

// fakeWorktrees is the narrow enumeration port with an injectable failure and a
// call log, so a refusal that must not reach git is provable.
type fakeWorktrees struct {
	changes []domainlease.Change
	err     error
	calls   []string
}

func (fake *fakeWorktrees) Changes(_ context.Context, dir, baseTree string) ([]domainlease.Change, error) {
	fake.calls = append(fake.calls, dir+"@"+baseTree)
	return fake.changes, fake.err
}

// newEnforcer wires the fake port the way the command wires the real one.
func newEnforcer(t *testing.T, port applease.Worktrees) applease.Enforcer {
	t.Helper()
	return applease.Enforcer{Worktrees: port}
}

// modified is the ordinary in-surface change most tests start from.
func modified(path string) domainlease.Change {
	return domainlease.Change{Path: path, Kind: domainlease.ChangeModified, Mode: "100644"}
}

// TestBeforeRefusesAWorktreeThatAlreadyCarriesChanges: a worker's surfaces are
// fenced from the base, so anything already dirty is someone else's work. It is
// refused before a worker starts, and the refusal names what it found.
func TestBeforeRefusesAWorktreeThatAlreadyCarriesChanges(t *testing.T) {
	port := &fakeWorktrees{changes: []domainlease.Change{
		modified("worker/one.go"),
		{Path: "worker/two.go", Kind: domainlease.ChangeAdded, Mode: "100644"},
	}}
	enforcer := newEnforcer(t, port)

	err := enforcer.Before(context.Background(), "/lease", "tree")
	if !errors.Is(err, applease.ErrDirtyWorktree) {
		t.Fatalf("Before(dirty) error = %v, want ErrDirtyWorktree", err)
	}
	if !strings.Contains(err.Error(), "worker/one.go") {
		t.Errorf("Before(dirty) error = %q, want the changed path named", err)
	}
	if want := []string{"/lease@tree"}; !slices.Equal(port.calls, want) {
		t.Errorf("port calls = %q, want %q", port.calls, want)
	}
}

// TestBeforePassesACleanWorktree: an empty enumeration is the only answer that
// lets the worker start.
func TestBeforePassesACleanWorktree(t *testing.T) {
	port := &fakeWorktrees{}
	enforcer := newEnforcer(t, port)

	if err := enforcer.Before(context.Background(), "/lease", "tree"); err != nil {
		t.Fatalf("Before(clean) error = %v, want nil", err)
	}
}

// TestAfterAllowsAChangeOnAnExactSurfaceOrBelowIt: both spellings a surface
// fences -the file itself and a path under it- pass unchanged.
func TestAfterAllowsAChangeOnAnExactSurfaceOrBelowIt(t *testing.T) {
	port := &fakeWorktrees{changes: []domainlease.Change{
		modified("docs/guide.md"),
		modified("internal/app/lease/enforce.go"),
	}}
	enforcer := newEnforcer(t, port)

	violations, err := enforcer.After(context.Background(), "/lease", "tree", []string{"docs/guide.md", "internal/app"})
	if err != nil {
		t.Fatalf("After(valid) error = %v, want nil", err)
	}
	if len(violations) != 0 {
		t.Fatalf("After(valid) violations = %v, want none", violations)
	}
}

// TestAfterRefusesASiblingThatSharesASurfacePrefix: a/b is not a fence around
// a/bc, and the refusal is the one a caller branches on.
func TestAfterRefusesASiblingThatSharesASurfacePrefix(t *testing.T) {
	port := &fakeWorktrees{changes: []domainlease.Change{modified("a/bc/out.go")}}
	enforcer := newEnforcer(t, port)

	violations, err := enforcer.After(context.Background(), "/lease", "tree", []string{"a/b"})
	if !errors.Is(err, applease.ErrSurfaceViolation) {
		t.Fatalf("After(sibling) error = %v, want ErrSurfaceViolation", err)
	}
	if len(violations) != 1 || violations[0].Path != "a/bc/out.go" || violations[0].Code != domainlease.ViolationOutsideSurface {
		t.Fatalf("After(sibling) violations = %+v, want the sibling outside the surface", violations)
	}
}

// TestAfterRefusesACaseOnlyDifference: the recorded surface is enforced by
// bytes even where the filesystem is case-insensitive.
func TestAfterRefusesACaseOnlyDifference(t *testing.T) {
	port := &fakeWorktrees{changes: []domainlease.Change{modified("Internal/App/enforce.go")}}
	enforcer := newEnforcer(t, port)

	if _, err := enforcer.After(context.Background(), "/lease", "tree", []string{"internal/app"}); !errors.Is(err, applease.ErrSurfaceViolation) {
		t.Fatalf("After(case-only) error = %v, want ErrSurfaceViolation", err)
	}
}

// TestAfterRefusesADeletionOutsideTheSurfaces: a deletion changes a path as
// surely as an edit does, and a surface that only checked additions would let a
// worker remove code it was never fenced around.
func TestAfterRefusesADeletionOutsideTheSurfaces(t *testing.T) {
	port := &fakeWorktrees{changes: []domainlease.Change{
		{Path: "internal/app/removed.go", Kind: domainlease.ChangeDeleted, Mode: "100644"},
	}}
	enforcer := newEnforcer(t, port)

	violations, err := enforcer.After(context.Background(), "/lease", "tree", []string{"docs"})
	if !errors.Is(err, applease.ErrSurfaceViolation) {
		t.Fatalf("After(deletion) error = %v, want ErrSurfaceViolation", err)
	}
	if len(violations) != 1 || violations[0].Kind != domainlease.ChangeDeleted {
		t.Fatalf("After(deletion) violations = %+v, want the deletion reported", violations)
	}
}

// TestAfterRefusesBothSidesOfARename: git splits a rename into a deletion and an
// addition before the policy sees it, so moving a file out of a surface is
// refused on both the path that vanished and the path that appeared.
func TestAfterRefusesBothSidesOfARename(t *testing.T) {
	port := &fakeWorktrees{changes: []domainlease.Change{
		{Path: "a/b/file.go", Kind: domainlease.ChangeDeleted, Mode: "100644"},
		{Path: "a/c/file.go", Kind: domainlease.ChangeAdded, Mode: "100644"},
	}}
	enforcer := newEnforcer(t, port)

	violations, err := enforcer.After(context.Background(), "/lease", "tree", []string{"a/b"})
	if !errors.Is(err, applease.ErrSurfaceViolation) {
		t.Fatalf("After(rename) error = %v, want ErrSurfaceViolation", err)
	}
	if len(violations) != 1 || violations[0].Path != "a/c/file.go" {
		t.Fatalf("After(rename) violations = %+v, want the addition outside the surface", violations)
	}
}

// TestAfterRefusesANonRegularEntry: a symlink, a gitlink or an unknown mode is
// not a file the surface policy can fence, and the caller hears the non-regular
// sentinel instead of a generic failure.
func TestAfterRefusesANonRegularEntry(t *testing.T) {
	for _, mode := range []string{"120000", "160000", "100664", ""} {
		t.Run("mode "+mode, func(t *testing.T) {
			port := &fakeWorktrees{changes: []domainlease.Change{
				{Path: "internal/app/link", Kind: domainlease.ChangeAdded, Mode: mode},
			}}
			enforcer := newEnforcer(t, port)

			violations, err := enforcer.After(context.Background(), "/lease", "tree", []string{"internal/app"})
			if !errors.Is(err, applease.ErrNonRegularEntry) {
				t.Fatalf("After(mode %q) error = %v, want ErrNonRegularEntry", mode, err)
			}
			if len(violations) != 1 || violations[0].Code != domainlease.ViolationNonRegularMode {
				t.Fatalf("After(mode %q) violations = %+v, want a non-regular violation", mode, violations)
			}
		})
	}
}

// TestAfterReturnsASortedDeduplicatedBoundedList: the error a human reads and
// the list a caller records must be deterministic and must not grow with a
// hostile tree. The bound is MaxViolations and it is the truncated length.
func TestAfterReturnsASortedDeduplicatedBoundedList(t *testing.T) {
	const outside = applease.MaxViolations + 20
	changes := make([]domainlease.Change, 0, outside*2)
	for i := range outside {
		changes = append(changes, modified(fmt.Sprintf("out/%03d.go", outside-i)))
	}
	// Three copies of the lowest path land inside the retained prefix, so the
	// collapse has to happen before the cut: a truncated tail cannot hide it.
	const duplicate = "out/001.go"
	changes = append(changes, modified(duplicate), modified(duplicate))

	port := &fakeWorktrees{changes: changes}
	enforcer := newEnforcer(t, port)

	violations, err := enforcer.After(context.Background(), "/lease", "tree", []string{"in"})
	if !errors.Is(err, applease.ErrSurfaceViolation) {
		t.Fatalf("After(hostile) error = %v, want ErrSurfaceViolation", err)
	}
	if len(violations) != applease.MaxViolations {
		t.Fatalf("After(hostile) returned %d violations, want the documented bound %d", len(violations), applease.MaxViolations)
	}
	if !slices.IsSortedFunc(violations, func(left, right domainlease.Violation) int {
		return strings.Compare(left.Path, right.Path)
	}) {
		t.Error("After(hostile) violations are not sorted by path")
	}
	for i := 1; i < len(violations); i++ {
		if violations[i] == violations[i-1] {
			t.Errorf("After(hostile) returned the duplicate %+v twice", violations[i])
		}
	}
}

// TestAfterDeduplicatesBeforeBounding: the collapse is not left to the cut. The
// list here sits under the bound on purpose, so no truncation can mask a missing
// collapse: a repeat inside the retained prefix is named once, and the count the
// caller reports is the pre-de-duplication total - how much was left, not how
// much is shown.
func TestAfterDeduplicatesBeforeBounding(t *testing.T) {
	changes := []domainlease.Change{
		modified("out/001.go"),
		modified("out/001.go"),
		modified("out/001.go"),
		modified("out/002.go"),
		modified("out/003.go"),
	}
	enforcer := newEnforcer(t, &fakeWorktrees{changes: changes})

	violations, err := enforcer.After(t.Context(), "/lease", "tree", []string{"in"})
	if !errors.Is(err, applease.ErrSurfaceViolation) {
		t.Fatalf("After(duplicates) error = %v, want ErrSurfaceViolation", err)
	}
	paths := make([]string, 0, len(violations))
	for _, violation := range violations {
		paths = append(paths, violation.Path)
	}
	if want := []string{"out/001.go", "out/002.go", "out/003.go"}; !slices.Equal(paths, want) {
		t.Fatalf("After(duplicates) paths = %q, want the distinct paths %q", paths, want)
	}
	if want := "5 violation(s), showing 3"; !strings.Contains(err.Error(), want) {
		t.Errorf("After(duplicates) error = %q, want %q: the total counts before de-duplication", err, want)
	}
}

// TestAfterKeepsTheNonRegularClassBeyondTheBound: the list is truncated, but
// the class a caller branches on is decided over the whole refusal. A symlink
// sorted past the cut still has to answer ErrNonRegularEntry.
func TestAfterKeepsTheNonRegularClassBeyondTheBound(t *testing.T) {
	changes := make([]domainlease.Change, 0, applease.MaxViolations+1)
	for i := range applease.MaxViolations {
		changes = append(changes, modified(fmt.Sprintf("out/%03d.go", i)))
	}
	changes = append(changes, domainlease.Change{Path: "zzz/link", Kind: domainlease.ChangeAdded, Mode: "120000"})

	enforcer := newEnforcer(t, &fakeWorktrees{changes: changes})
	violations, err := enforcer.After(context.Background(), "/lease", "tree", []string{"in"})
	if !errors.Is(err, applease.ErrSurfaceViolation) {
		t.Fatalf("After(overflow) error = %v, want ErrSurfaceViolation", err)
	}
	if !errors.Is(err, applease.ErrNonRegularEntry) {
		t.Fatalf("After(overflow) error = %v, want the truncated non-regular entry to keep its class", err)
	}
	if len(violations) != applease.MaxViolations {
		t.Fatalf("After(overflow) returned %d violations, want %d", len(violations), applease.MaxViolations)
	}
	if slices.ContainsFunc(violations, func(v domainlease.Violation) bool { return v.Path == "zzz/link" }) {
		t.Fatal("After(overflow) returned the truncated entry, want the bound respected")
	}
}

// TestEnforcerRefusesACancelledContextBeforeItAsksGit: a cancelled attempt owes
// no enumeration, and the port proves it was never asked.
func TestEnforcerRefusesACancelledContextBeforeItAsksGit(t *testing.T) {
	port := &fakeWorktrees{}
	enforcer := newEnforcer(t, port)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := enforcer.Before(ctx, "/lease", "tree"); err == nil {
		t.Fatal("Before(cancelled) error = nil, want a refusal")
	}
	if _, err := enforcer.After(ctx, "/lease", "tree", []string{"a"}); err == nil {
		t.Fatal("After(cancelled) error = nil, want a refusal")
	}
	if len(port.calls) != 0 {
		t.Fatalf("port calls = %q, want none after cancellation", port.calls)
	}
}

// TestEnforcerRefusesInvalidSurfacesBeforeItAsksGit: the surfaces are validated
// before enumeration, so a lease with a hostile surface never reaches the tree.
func TestEnforcerRefusesInvalidSurfacesBeforeItAsksGit(t *testing.T) {
	port := &fakeWorktrees{}
	enforcer := newEnforcer(t, port)

	_, err := enforcer.After(context.Background(), "/lease", "tree", []string{"../escape"})
	if !errors.Is(err, domainlease.ErrInvalidSurface) {
		t.Fatalf("After(traversal surface) error = %v, want ErrInvalidSurface", err)
	}
	if len(port.calls) != 0 {
		t.Fatalf("port calls = %q, want none before surface validation", port.calls)
	}
}

// TestEnforcerFailsClosedWithoutAPort: an unwired enforcer cannot prove the
// tree is clean, so it refuses instead of answering "clean".
func TestEnforcerFailsClosedWithoutAPort(t *testing.T) {
	var enforcer applease.Enforcer

	if err := enforcer.Before(context.Background(), "/lease", "tree"); err == nil {
		t.Fatal("Before(no port) error = nil, want a refusal")
	}
	if _, err := enforcer.After(context.Background(), "/lease", "tree", []string{"a"}); err == nil {
		t.Fatal("After(no port) error = nil, want a refusal")
	}
}

// TestEnforcerPropagatesAnEnumerationFailure: a tree git cannot read is not a
// clean tree, and the cause survives so the caller can tell them apart.
func TestEnforcerPropagatesAnEnumerationFailure(t *testing.T) {
	cause := errors.New("git exploded")
	port := &fakeWorktrees{err: cause}
	enforcer := newEnforcer(t, port)

	if err := enforcer.Before(context.Background(), "/lease", "tree"); !errors.Is(err, cause) {
		t.Fatalf("Before(git error) error = %v, want the cause", err)
	}
	if _, err := enforcer.After(context.Background(), "/lease", "tree", []string{"a"}); !errors.Is(err, cause) {
		t.Fatalf("After(git error) error = %v, want the cause", err)
	}
}
