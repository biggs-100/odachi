package doctor

import (
	"fmt"
	"sort"
	"strings"
)

// Exams is check 19: the skills the binary ships whose text nobody measured, and
// -when it happens- an exam that names a skill the binary no longer ships. The
// debt is a warning and a number, never a problem: a text nobody measured is a
// rule nobody can repeat, and no command is broken by it. It is the same shape the
// rules ledger took for a rule nothing enforces (0312, 0400).
//
// The skill that has an exam is not in the debt, and the line says how many of all
// of them are missing instead of only how many there are: "26 of 27" tells a human
// both the size of the payload and the size of the hole. An orphan exam is named
// and is not coverage: a renamed skill leaves its exam behind, and that exam
// measures nothing while looking like one more that does.
func Exams(shipped, exams []string) Check {
	measured := make(map[string]bool, len(exams))
	for _, exam := range exams {
		measured[exam] = true
	}
	carried := make(map[string]bool, len(shipped))
	for _, skill := range shipped {
		carried[skill] = true
	}

	var debt []string
	for _, skill := range shipped {
		if !measured[skill] {
			debt = append(debt, skill)
		}
	}
	sort.Strings(debt)

	var orphans []string
	for _, exam := range exams {
		if !carried[exam] {
			orphans = append(orphans, exam)
		}
	}
	sort.Strings(orphans)

	if len(debt) == 0 && len(orphans) == 0 {
		return OK(CheckExams, plural(len(shipped), "skill", "skills")+", every one measured")
	}

	parts := make([]string, 0, 2)
	if len(debt) > 0 {
		parts = append(parts, fmt.Sprintf("%d of %s have no exam: %s",
			len(debt), plural(len(shipped), "skill", "skills"), strings.Join(first(debt, 4), ", ")))
	} else {
		parts = append(parts, plural(len(shipped), "skill", "skills")+", every one measured")
	}
	if len(orphans) > 0 {
		parts = append(parts, fmt.Sprintf("%s names a skill this binary does not ship: %s",
			plural(len(orphans), "exam", "exams"), strings.Join(first(orphans, 4), ", ")))
	}
	return Warning(CheckExams, strings.Join(parts, "; "))
}

// first keeps a doctor line one line: the first n names and how many it hid. The
// number is the debt and the names are the way in; naming twenty-six skills would
// be a paragraph nobody reads (0299).
func first(items []string, n int) []string {
	if len(items) <= n {
		return items
	}
	return append(append([]string{}, items[:n]...), fmt.Sprintf("and %d more", len(items)-n))
}
