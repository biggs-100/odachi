package skilleval

import (
	"sort"
	"strings"
)

// The two folders one skill owns in the tree: its text, which the client loads,
// and the exam that measures it. The exam is part of the identity, so editing the
// key or the task answers a new measurement -but it is not the skill's text, and
// the two questions are not the same (0410, 0411).
const (
	skillsRoot = "skills/"
	examsRoot  = "internal/skilleval/testdata/exams/"
)

// Moved is what a diff moved: the skills whose own text changed, and the skills
// whose exam changed. A path outside both folders names no skill, and a folder
// whose name is not one of the named skills -the embed fixture, a folder that
// starts like another- names none either: the answer is an intersection, not a
// guess (0410).
type Moved struct {
	Text []string
	Exam []string
}

// Changed answers what the paths moved against the names this binary ships.
func Changed(paths, names []string) Moved {
	owned := make(map[string]bool, len(names))
	for _, name := range names {
		owned[name] = true
	}

	text := make(map[string]bool, len(paths))
	exam := make(map[string]bool, len(paths))
	for _, path := range paths {
		path = strings.TrimPrefix(path, "./")
		var name string
		switch {
		case strings.HasPrefix(path, skillsRoot):
			name = firstSegment(strings.TrimPrefix(path, skillsRoot))
			if name != "" && owned[name] {
				text[name] = true
			}
		case strings.HasPrefix(path, examsRoot):
			name = firstSegment(strings.TrimPrefix(path, examsRoot))
			if name != "" && owned[name] {
				exam[name] = true
			}
		}
	}
	return Moved{Text: sortedNames(text), Exam: sortedNames(exam)}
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

// sortedNames is the answer in one order, so two runs over the same tree answer the
// same words.
func sortedNames(seen map[string]bool) []string {
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Close is what a tree that changed skills owes the exam.
type Close struct {
	// Unpaid is the changed skills whose text moved, that have an exam, and that
	// have no record for the identity this tree gives them: the close blocks on
	// these, because the number the record would carry is the one nobody paid for.
	Unpaid []string
	// Unmeasured is the changed skills with no exam at all: the close names them
	// and lets the tree through, because a skill nobody measured is debt to pay,
	// not a gate the agent can pass by writing a test (0410).
	Unmeasured []string
	// ExamChanged is the skills whose exam moved and whose text did not. The old
	// record answers a question no longer asked, so the close names the new
	// identity -and does not block, because paying it is the human's budget and a
	// feature that builds the exam cannot be asked to pay what it is writing (0411).
	ExamChanged []string
}

// Demanded applies the graduated rule: a changed text whose exam exists is
// required, a changed text nobody can measure is named, and an exam-only change is
// named without blocking. It is pure, so the caller owns the files, the identity
// and the store, and this function owns the policy.
func Demanded(moved Moved, examined []string, recorded map[string]bool) Close {
	hasExam := make(map[string]bool, len(examined))
	for _, name := range examined {
		hasExam[name] = true
	}
	textMoved := make(map[string]bool, len(moved.Text))
	for _, name := range moved.Text {
		textMoved[name] = true
	}

	var closed Close
	for _, name := range moved.Text {
		switch {
		case !hasExam[name]:
			closed.Unmeasured = append(closed.Unmeasured, name)
		case !recorded[name]:
			closed.Unpaid = append(closed.Unpaid, name)
		}
	}
	for _, name := range moved.Exam {
		if textMoved[name] || !hasExam[name] || recorded[name] {
			continue
		}
		closed.ExamChanged = append(closed.ExamChanged, name)
	}
	sort.Strings(closed.Unpaid)
	sort.Strings(closed.Unmeasured)
	sort.Strings(closed.ExamChanged)
	return closed
}

// AnyUnpaid reports whether the close blocks: the warning lane never does.
func (c Close) AnyUnpaid() bool { return len(c.Unpaid) > 0 }
