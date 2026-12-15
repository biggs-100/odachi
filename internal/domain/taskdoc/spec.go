package taskdoc

import (
	"fmt"
	"strings"
)

// CanonicalSpecs validates and normalizes the specs a step cites: each
// entry may itself be a comma-separated list ("S1,S3"), case does not
// matter, duplicates collapse to their first writing, and anything that is
// not S<n> with n starting at 1 is refused naming what was refused. An
// empty list stays empty: a step that answers no spec simply passes none,
// which is every step written before specs existed.
func CanonicalSpecs(specs []string) ([]string, error) {
	seen := make(map[string]bool, len(specs))
	kept := make([]string, 0, len(specs))
	for _, raw := range specs {
		for _, piece := range strings.Split(raw, ",") {
			id := strings.ToUpper(strings.TrimSpace(piece))
			if !isSpecID(id) {
				return nil, fmt.Errorf("the spec %q is not a spec: write S<n> with n starting at 1 (for example S2), or drop --spec", piece)
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			kept = append(kept, id)
		}
	}
	if len(kept) == 0 {
		return nil, nil
	}
	return kept, nil
}

// CitesSpec reports whether the step answers the spec, ignoring case
// because an agent typing `--spec s2` means S2.
func (s Step) CitesSpec(id string) bool {
	want := strings.ToUpper(strings.TrimSpace(id))
	for _, spec := range s.Specs {
		if strings.EqualFold(spec, want) {
			return true
		}
	}
	return false
}

// isSpecID reports whether id is one spec citation already in canonical
// spelling: "S" then a number that does not start at zero.
func isSpecID(id string) bool {
	if len(id) < 2 || (id[0] != 'S' && id[0] != 's') {
		return false
	}
	if id[1] < '1' || id[1] > '9' {
		return false
	}
	for _, r := range id[1:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// specList reads one tail part that lists specs bare ("S1,S3") into
// canonical ids, and reports false when any piece is not a spec: a commit
// or a word that merely starts like one is not a citation.
func specList(part string) ([]string, bool) {
	pieces := strings.Split(part, ",")
	ids := make([]string, 0, len(pieces))
	for _, piece := range pieces {
		id := strings.ToUpper(strings.TrimSpace(piece))
		if !isSpecID(id) {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}
