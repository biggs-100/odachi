package lease_test

import (
	"errors"
	"strings"
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/lease"
)

// policy builds the policy a lease records, failing the test before any
// assertion when the surfaces themselves are not canonical.
func policy(t *testing.T, surfaces ...string) domain.Policy {
	t.Helper()
	built, err := domain.NewPolicy(surfaces)
	if err != nil {
		t.Fatalf("NewPolicy(%q) error = %v", surfaces, err)
	}
	return built
}

// TestPolicyAllowsTheExactPathAndItsDescendants: a surface is a file or a
// directory. The exact path is allowed and anything below surface+"/" is
// allowed, because a worker edits a tree and never a prefix of a name.
func TestPolicyAllowsTheExactPathAndItsDescendants(t *testing.T) {
	built := policy(t, "internal/app")

	for _, path := range []string{"internal/app", "internal/app/lease/enforce.go", "internal/app/a"} {
		change := domain.Change{Path: path, Kind: domain.ChangeModified, Mode: "100644"}
		if !built.Allows(change) {
			t.Errorf("Allows(%q) = false, want the surface or a descendant", path)
		}
	}
}

// TestPolicyRefusesASiblingThatSharesThePrefix: "a/b" and "a/bc" are different
// names, and a string prefix test that forgot the separator would widen the
// mission by one file the human never fenced.
func TestPolicyRefusesASiblingThatSharesThePrefix(t *testing.T) {
	built := policy(t, "a/b")

	for _, path := range []string{"a/bc", "a/bc/file.go", "a"} {
		change := domain.Change{Path: path, Kind: domain.ChangeModified, Mode: "100644"}
		if built.Allows(change) {
			t.Errorf("Allows(%q) = true, want the sibling refused", path)
		}
	}
}

// TestPolicyComparesPathsCaseSensitively: Windows accepts both spellings of one
// file, but the record is enforced by bytes. Folding case would let a worker
// edit a path the task doc never named.
func TestPolicyComparesPathsCaseSensitively(t *testing.T) {
	built := policy(t, "internal/app")

	change := domain.Change{Path: "Internal/App/enforce.go", Kind: domain.ChangeModified, Mode: "100644"}
	if built.Allows(change) {
		t.Fatal("Allows with a case-only difference = true, want the byte comparison to refuse it")
	}
}

// TestPolicyRefusesPathsThatCanEscapeASurface: an absolute path, a backslash, a
// dot segment or a traversal is not a repository-relative name. It is refused
// even when its text begins with a surface, because the refusal happens before
// the prefix test can be fooled.
func TestPolicyRefusesPathsThatCanEscapeASurface(t *testing.T) {
	built := policy(t, "a/b")

	for _, path := range []string{
		"/a/b/file.go",
		"a\\b\\file.go",
		"a/b/../x.go",
		"a/b/./file.go",
		"a/b//file.go",
		"a/b/../../etc/passwd",
	} {
		change := domain.Change{Path: path, Kind: domain.ChangeModified, Mode: "100644"}
		if built.Allows(change) {
			t.Errorf("Allows(%q) = true, want the hostile path refused", path)
		}
	}
}

// TestPolicyRefusesNonRegularModes: a symlink, a gitlink or a mode this build
// does not know is not a file the surface policy can fence. Only the two regular
// git modes are allowed.
func TestPolicyRefusesNonRegularModes(t *testing.T) {
	built := policy(t, "a/b")

	for _, mode := range []string{"120000", "160000", "100664", "", "000000"} {
		change := domain.Change{Path: "a/b/file", Kind: domain.ChangeAdded, Mode: mode}
		if built.Allows(change) {
			t.Errorf("Allows(mode %q) = true, want a non-regular refusal", mode)
		}
	}
	for _, mode := range []string{"100644", "100755"} {
		change := domain.Change{Path: "a/b/file", Kind: domain.ChangeModified, Mode: mode}
		if !built.Allows(change) {
			t.Errorf("Allows(regular mode %q) = false, want it allowed", mode)
		}
	}
}

// TestPolicyRefusesAnUnknownChangeKind: the four kinds are the whole grammar. A
// value decoded from elsewhere is refused rather than read as "some change".
func TestPolicyRefusesAnUnknownChangeKind(t *testing.T) {
	built := policy(t, "a/b")

	change := domain.Change{Path: "a/b/file", Kind: domain.ChangeKind("copied"), Mode: "100644"}
	if built.Allows(change) {
		t.Fatal("Allows(unknown kind) = true, want it refused")
	}
}

// TestPolicyNamesTheRefusalOfEveryViolation: the caller branches on the code to
// tell "outside the mission" from "a non-regular entry", so each violation
// carries the reason that decided it and keeps the change it names.
func TestPolicyNamesTheRefusalOfEveryViolation(t *testing.T) {
	built := policy(t, "a/b")

	changes := []domain.Change{
		{Path: "a/b/ok.go", Kind: domain.ChangeModified, Mode: "100644"},
		{Path: "a/bc/out.go", Kind: domain.ChangeModified, Mode: "100644"},
		{Path: "a\\b\\hostile.go", Kind: domain.ChangeModified, Mode: "100644"},
		{Path: "a/b/link", Kind: domain.ChangeTypeChanged, Mode: "120000"},
		{Path: "a/b/odd", Kind: domain.ChangeKind("copied"), Mode: "100644"},
	}

	violations := built.Violations(changes)
	if len(violations) != len(changes)-1 {
		t.Fatalf("Violations() = %v, want one per refused change", violations)
	}

	want := []domain.ViolationCode{
		domain.ViolationOutsideSurface,
		domain.ViolationInvalidPath,
		domain.ViolationNonRegularMode,
		domain.ViolationInvalidChange,
	}
	for i, violation := range violations {
		if violation.Code != want[i] {
			t.Errorf("violation %d = %+v, want code %q", i, violation, want[i])
		}
		if violation.Path != changes[i+1].Path {
			t.Errorf("violation %d names %q, want %q", i, violation.Path, changes[i+1].Path)
		}
	}
}

// TestNewPolicyRefusesAnEmptySurfaceSet: a lease with no surfaces is not a
// permission to edit everything, so the policy cannot be built.
func TestNewPolicyRefusesAnEmptySurfaceSet(t *testing.T) {
	if _, err := domain.NewPolicy(nil); !errors.Is(err, domain.ErrInvalidSurface) {
		t.Fatalf("NewPolicy(nil) error = %v, want ErrInvalidSurface", err)
	}
}

// TestPolicyHonorsADirectorySurfaceSpelledWithATrailingSlash: delegate names
// a tree as "src/domain/", and the lease must fence it as the tree it is:
// the slash is normalized away so the surface+"/" prefix match behaves, and
// a sibling sharing the prefix stays outside.
func TestPolicyHonorsADirectorySurfaceSpelledWithATrailingSlash(t *testing.T) {
	built := policy(t, "src/domain/")

	for _, path := range []string{"src/domain", "src/domain/new_file.go", "src/domain/sub/deep.go"} {
		change := domain.Change{Path: path, Kind: domain.ChangeAdded, Mode: "100644"}
		if !built.Allows(change) {
			t.Errorf("Allows(%q) = false, want the directory tree allowed", path)
		}
	}
	change := domain.Change{Path: "src/domainx/file.go", Kind: domain.ChangeAdded, Mode: "100644"}
	if built.Allows(change) {
		t.Error("Allows(sibling) = true, want the prefix sibling refused")
	}
}

// TestNewDraftRecordsADirectorySurfaceWithoutItsTrailingSlash: the record a
// lease publishes carries the normalized surface, so every later comparison
// (grant binding, abort, enforcement) reads the same spelling.
func TestNewDraftRecordsADirectorySurfaceWithoutItsTrailingSlash(t *testing.T) {
	runID, attempt := identity(1)
	draft, err := domain.NewDraft(runID, attempt, "odachi-worker", []string{"src/domain/"})
	if err != nil {
		t.Fatalf("NewDraft() error = %v, want none", err)
	}
	record, err := draft.Record(strings.Repeat("a", 40), strings.Repeat("b", 40), "2026-11-29T10:00:00Z")
	if err != nil {
		t.Fatalf("Record() error = %v, want none", err)
	}
	if len(record.Surfaces) != 1 || record.Surfaces[0] != "src/domain" {
		t.Errorf("record surfaces = %v, want [src/domain]", record.Surfaces)
	}
}
