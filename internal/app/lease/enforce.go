package lease

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	domainlease "github.com/biggs-100/odachi/internal/domain/lease"
)

// MaxViolations is the documented bound of a refusal this package returns. A
// worker meets a worktree, not a hostile 100k-file dump: the first entries are
// enough to fix the mission, and the count says how much was left. The list is
// sorted and de-duplicated before it is truncated, so the same tree always names
// the same entries.
const MaxViolations = 64

// The application names the refusals of the fence, because it owns the moment a
// worker may start or close. Each is a sentinel so a caller can tell "the tree
// was already dirty" from "the worker left the mission".
var (
	// ErrDirtyWorktree reports changes that predate the worker. A lease is fenced
	// from a clean base, so someone else's edits are not this attempt's work.
	ErrDirtyWorktree = errors.New("lease: the worktree already carries changes")
	// ErrSurfaceViolation reports a change at a path no mission surface fences.
	ErrSurfaceViolation = errors.New("lease: change outside the mission surfaces")
	// ErrNonRegularEntry reports a symlink, a gitlink or a mode outside git's
	// regular set.
	ErrNonRegularEntry = errors.New("lease: non-regular worktree entry")
)

// Worktrees is the narrow repository edge the fence needs: the changes one
// worktree carries against the tree its lease recorded. It is an interface so the
// ordering a refusal depends on is provable without a repository.
type Worktrees interface {
	Changes(ctx context.Context, dir, baseTree string) ([]domainlease.Change, error)
}

// Enforcer applies the fence around one worker attempt. The zero value refuses
// everything: a missing port cannot prove a tree clean, and failing closed is the
// only safe answer.
type Enforcer struct {
	Worktrees Worktrees
}

// Before refuses a worktree that already carries changes. It runs after the
// worktree is created at the base and before the worker starts, so every change
// the tree carries afterwards belongs to the attempt.
func (enforcer Enforcer) Before(ctx context.Context, dir, baseTree string) error {
	if err := enforcer.ready(ctx); err != nil {
		return err
	}
	changes, err := enforcer.enumerate(ctx, dir, baseTree)
	if err != nil {
		return err
	}
	if len(changes) == 0 {
		return nil
	}

	paths := make([]string, 0, len(changes))
	for _, change := range changes {
		paths = append(paths, change.Path)
	}
	slices.Sort(paths)
	paths = slices.Compact(paths)
	total := len(paths)
	if len(paths) > MaxViolations {
		paths = paths[:MaxViolations]
	}
	return fmt.Errorf("%w: %d pre-existing path(s), showing %d: %s", ErrDirtyWorktree, total, len(paths), strings.Join(paths, ", "))
}

// After refuses a change outside the surfaces the lease recorded, or a change
// that is not a regular file. It returns the sorted, de-duplicated and bounded
// violations it found together with the sentinel that names each class, so a
// caller can report and act without parsing a message.
func (enforcer Enforcer) After(ctx context.Context, dir, baseTree string, surfaces []string) ([]domainlease.Violation, error) {
	if err := enforcer.ready(ctx); err != nil {
		return nil, err
	}
	policy, err := domainlease.NewPolicy(surfaces)
	if err != nil {
		return nil, err
	}
	changes, err := enforcer.enumerate(ctx, dir, baseTree)
	if err != nil {
		return nil, err
	}

	violations := policy.Violations(changes)
	if len(violations) == 0 {
		return nil, nil
	}
	// The sentinels are decided over the whole list, not the bounded one: a
	// non-regular entry beyond the bound still has to name its class.
	outside := hasAny(violations, domainlease.ViolationOutsideSurface, domainlease.ViolationInvalidPath)
	nonRegular := hasAny(violations, domainlease.ViolationNonRegularMode)
	total := len(violations)
	violations = bound(violations)

	causes := make([]error, 0, 3)
	if outside {
		causes = append(causes, ErrSurfaceViolation)
	}
	if nonRegular {
		causes = append(causes, ErrNonRegularEntry)
	}
	causes = append(causes, fmt.Errorf("%d violation(s), showing %d: %s", total, len(violations), describe(violations)))
	return violations, errors.Join(causes...)
}

// ready refuses an attempt before it asks a port that cannot answer it. A nil
// context is a programming error, and a cancelled one owes no enumeration.
func (enforcer Enforcer) ready(ctx context.Context) error {
	switch {
	case ctx == nil:
		return errors.New("lease: the context is missing")
	case enforcer.Worktrees == nil:
		return errors.New("lease: the worktree adapter is missing")
	default:
		return ctx.Err()
	}
}

// enumerate asks the port and checks the cancellation again, because a context
// cancelled during the call must not be read as a partial, clean answer.
func (enforcer Enforcer) enumerate(ctx context.Context, dir, baseTree string) ([]domainlease.Change, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("lease: the worktree directory is missing")
	}
	if strings.TrimSpace(baseTree) == "" {
		return nil, errors.New("lease: the base tree is missing")
	}
	changes, err := enforcer.Worktrees.Changes(ctx, dir, baseTree)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return changes, nil
}

// bound sorts by path, then reason, de-duplicates exact entries and truncates to
// the documented bound. Sorting first is what makes the truncation stable.
func bound(violations []domainlease.Violation) []domainlease.Violation {
	slices.SortFunc(violations, func(left, right domainlease.Violation) int {
		return cmp.Or(
			cmp.Compare(left.Path, right.Path),
			cmp.Compare(string(left.Code), string(right.Code)),
			cmp.Compare(string(left.Kind), string(right.Kind)),
			cmp.Compare(left.Mode, right.Mode),
		)
	})
	violations = slices.Compact(violations)
	if len(violations) > MaxViolations {
		violations = violations[:MaxViolations]
	}
	return slices.Clip(violations)
}

// hasAny reports whether one of the codes is present.
func hasAny(violations []domainlease.Violation, codes ...domainlease.ViolationCode) bool {
	for _, violation := range violations {
		if slices.Contains(codes, violation.Code) {
			return true
		}
	}
	return false
}

// describe renders the bounded list a human reads: path, kind, mode and reason.
func describe(violations []domainlease.Violation) string {
	parts := make([]string, 0, len(violations))
	for _, violation := range violations {
		parts = append(parts, fmt.Sprintf("%s (%s, %s, %s)", violation.Path, violation.Kind, violation.Mode, violation.Code))
	}
	return strings.Join(parts, ", ")
}
