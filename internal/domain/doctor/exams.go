package doctor

import (
	"fmt"
	"sort"
	"strings"
)

// Exams is check 19: the skills the binary ships whose text nobody measured. The
// debt is a warning and a number, never a problem: a text nobody measured is a
// rule nobody can repeat, and no command is broken by it. It is the same shape the
// rules ledger took for a rule nothing enforces (0312, 0400).
//
// The skill that has an exam is not in the debt, and the line says how many of
// all of them are missing instead of only how many there are: "26 of 27" tells a
// human both the size of the payload and the size of the hole.
func Exams(shipped, exams []string) Check {
	measured := make(map[string]bool, len(exams))
	for _, exam := range exams {
		measured[exam] = true
	}

	var debt []string
	for _, skill := range shipped {
		if !measured[skill] {
			debt = append(debt, skill)
		}
	}
	sort.Strings(debt)

	if len(debt) == 0 {
		return OK(CheckExams, plural(len(shipped), "skill", "skills")+", every one measured")
	}
	return Warning(CheckExams, fmt.Sprintf("%d of %s have no exam: %s",
		len(debt), plural(len(shipped), "skill", "skills"), strings.Join(first(debt, 4), ", ")))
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
