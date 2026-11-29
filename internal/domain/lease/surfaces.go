package lease

import (
	"strings"
)

// The surface policy is the pure half of the lease fence: given the paths a lease
// names and the changes a worktree carries, which change is allowed. It reads no
// disk and no clock, so the rule a worker meets is decided before git runs.
//
// A change path is repository-relative and slash-separated, exactly the spelling
// git prints. The comparison is byte-for-byte and case-sensitive even on a
// case-insensitive filesystem: the recorded surface is a contract about bytes,
// and folding case would widen a fence the human drew around one spelling.

// ChangeKind is the one-letter change git reports, spelled as the word a human
// reads. The four values are the whole grammar this build accepts.
type ChangeKind string

const (
	// ChangeAdded is a path the base tree does not carry.
	ChangeAdded ChangeKind = "added"
	// ChangeModified is a path whose bytes differ from the base tree.
	ChangeModified ChangeKind = "modified"
	// ChangeDeleted is a path the worktree no longer carries.
	ChangeDeleted ChangeKind = "deleted"
	// ChangeTypeChanged is a path whose mode changed type, such as a file that
	// became a symlink.
	ChangeTypeChanged ChangeKind = "type-changed"
)

// Change is one entry a worktree reports against the base tree: the path, what
// happened to it and the raw git mode that describes it. Mode is kept as git
// writes it (100644, 100755, 120000, 160000), never normalized, because the
// refusal must name the entry the worker actually created.
type Change struct {
	Path string
	Kind ChangeKind
	Mode string
}

// ViolationCode is why one change was refused. The caller branches on this value
// instead of matching a message.
type ViolationCode string

const (
	// ViolationOutsideSurface is a regular change at a path no surface fences.
	ViolationOutsideSurface ViolationCode = "outside-surface"
	// ViolationInvalidPath is a path that is not a clean repository-relative
	// name: absolute, backslashed, dotted, traversing or carrying a control
	// character.
	ViolationInvalidPath ViolationCode = "invalid-path"
	// ViolationNonRegularMode is a mode outside 100644 and 100755.
	ViolationNonRegularMode ViolationCode = "non-regular-mode"
	// ViolationInvalidChange is a kind this build does not speak.
	ViolationInvalidChange ViolationCode = "invalid-change"
)

// Violation is one refused change with the reason that decided it. It carries the
// whole change, so a report never loses the mode it refused.
type Violation struct {
	Path string
	Kind ChangeKind
	Mode string
	Code ViolationCode
}

// Policy is the validated set of surfaces one lease may edit. The zero value
// allows nothing, which is the safe direction for a value nobody built.
type Policy struct {
	surfaces []string
}

// NewPolicy validates and copies the surfaces a lease records. A set with no
// surface, a duplicate or a path that is not a clean repository-relative name is
// refused: the policy is the last place a widened surface can be stopped.
func NewPolicy(surfaces []string) (Policy, error) {
	owned, err := canonicalSurfaces(surfaces)
	if err != nil {
		return Policy{}, err
	}
	return Policy{surfaces: owned}, nil
}

// Allows reports whether the change is a regular entry on the exact surface or
// below surface+"/". It is the same rule Violations applies, asked about one
// change.
func (policy Policy) Allows(change Change) bool {
	return policy.violationOf(change) == nil
}

// Violations returns one violation per refused change, in the order the changes
// arrived. The application sorts, de-duplicates and bounds the list it returns;
// the domain keeps the caller's order so the reason stays attached to its entry.
func (policy Policy) Violations(changes []Change) []Violation {
	violations := make([]Violation, 0, len(changes))
	for _, change := range changes {
		if violation := policy.violationOf(change); violation != nil {
			violations = append(violations, *violation)
		}
	}
	return violations
}

// violationOf decides one change. The order is the refusal's precedence: a
// hostile path is refused before any surface is compared, an unknown kind or a
// non-regular mode is refused before the path is placed, and only a regular,
// well-formed change reaches the surface test.
func (policy Policy) violationOf(change Change) *Violation {
	code := ViolationCode("")
	switch {
	case validateSurface(change.Path) != nil:
		code = ViolationInvalidPath
	case !validChangeKind(change.Kind):
		code = ViolationInvalidChange
	case !regularMode(change.Mode):
		code = ViolationNonRegularMode
	case !policy.fences(change.Path):
		code = ViolationOutsideSurface
	default:
		return nil
	}
	return &Violation{Path: change.Path, Kind: change.Kind, Mode: change.Mode, Code: code}
}

// fences reports whether a well-formed path is the surface itself or a descendant
// of it. The separator is part of the prefix: a/b fences a/b/file.go and never
// a/bc, which is the sibling trap a bare HasPrefix would spring.
func (policy Policy) fences(value string) bool {
	for _, surface := range policy.surfaces {
		if value == surface || strings.HasPrefix(value, surface+"/") {
			return true
		}
	}
	return false
}

// validChangeKind reports whether the kind is one of the four git reports.
func validChangeKind(kind ChangeKind) bool {
	switch kind {
	case ChangeAdded, ChangeModified, ChangeDeleted, ChangeTypeChanged:
		return true
	default:
		return false
	}
}

// regularMode reports whether the raw mode names a regular file. The two values
// are git's whole regular set; a symlink, a gitlink and an unknown mode are not
// files the surface policy can fence.
func regularMode(mode string) bool {
	return mode == "100644" || mode == "100755"
}
