package skilleval

import (
	"sort"
	"strings"
)

// The two folders one skill owns in the tree: its text, which the client loads,
// and the exam that measures it. The exam is part of the identity, so editing the
// key or the task is editing what the record answers for (0410).
const (
	skillsRoot = "skills/"
	examsRoot  = "internal/skilleval/testdata/exams/"
)

// Changed answers which of the named skills own a path the tree changed. A path
// outside both folders names no skill, and a folder whose name is not one of the
// named skills -the embed fixture, a folder that starts like another- names none
// either: the answer is an intersection, not a guess (0410).
func Changed(paths, names []string) []string {
	owned := make(map[string]bool, len(names))
	for _, name := range names {
		owned[name] = true
	}

	seen := make(map[string]bool, len(paths))
	for _, path := range paths {
		path = strings.TrimPrefix(path, "./")
		var name string
		switch {
		case strings.HasPrefix(path, skillsRoot):
			name = firstSegment(strings.TrimPrefix(path, skillsRoot))
		case strings.HasPrefix(path, examsRoot):
			name = firstSegment(strings.TrimPrefix(path, examsRoot))
		}
		if name != "" && owned[name] {
			seen[name] = true
		}
	}

	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// firstSegment is the folder a path names, and empty when the path names none:
// a file called "skills" owns no skill, and a path that stops at the slash does
// not either.
func firstSegment(rest string) string {
	if rest == "" || strings.HasPrefix(rest, "/") {
		return ""
	}
	name, _, _ := strings.Cut(rest, "/")
	return name
}

// Close is what a tree that changed skills owes the exam.
type Close struct {
	// Unpaid is the changed skills with an exam and no record for the identity
	// this tree gives them: the close blocks on these, because the number the
	// record would carry is the one nobody paid for.
	Unpaid []string
	// Unmeasured is the changed skills with no exam at all: the close names them
	// and lets the tree through, because a skill nobody measured is debt to pay,
	// not a gate the agent can pass by writing a test (0410).
	Unmeasured []string
}

// Demanded applies the graduated rule: the skills whose exam exists are required,
// and the ones nobody can measure yet are named. It is pure, so the caller owns
// the files, the identity and the store, and this function owns the policy.
func Demanded(changed, examined []string, recorded map[string]bool) Close {
	hasExam := make(map[string]bool, len(examined))
	for _, name := range examined {
		hasExam[name] = true
	}

	var closed Close
	for _, name := range changed {
		switch {
		case !hasExam[name]:
			closed.Unmeasured = append(closed.Unmeasured, name)
		case !recorded[name]:
			closed.Unpaid = append(closed.Unpaid, name)
		}
	}
	sort.Strings(closed.Unpaid)
	sort.Strings(closed.Unmeasured)
	return closed
}

// AnyUnpaid reports whether the close blocks: the warning lane never does.
func (c Close) AnyUnpaid() bool { return len(c.Unpaid) > 0 }
