package doctor

import (
	"path"
	"sort"

	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
	corpus "github.com/biggs-100/odachi/internal/skilleval"
)

// examLedger is check 19: how many of the skills this binary ships have no exam.
//
// The debt belongs to the tree that carries the corpus, because only there it can
// be paid. A project that carries none says so instead of inheriting a warning it
// cannot fix: the payload's exams are odachi's debt, not its users' (0400).
func (r *runner) examLedger() domaindoctor.Check {
	where := path.Join("internal/skilleval", corpus.Root)

	present, err := r.isDir(where)
	if err != nil {
		return r.unreadable(domaindoctor.CheckExams, where, err)
	}
	if !present {
		return domaindoctor.OK(domaindoctor.CheckExams,
			"no "+where+": a project that carries no corpus has no exam debt to count")
	}

	bundled, err := r.bundledSkills()
	if err != nil {
		return r.unreadable(domaindoctor.CheckExams, "the skills this binary ships", err)
	}
	shipped := make([]string, 0, len(bundled))
	for name := range bundled {
		shipped = append(shipped, name)
	}
	sort.Strings(shipped)

	exams, err := corpus.Names()
	if err != nil {
		return domaindoctor.Broken(domaindoctor.CheckExams, oneLine(err.Error()),
			"run odachi doctor from the binary that ships the corpus, or fix the build that left it out")
	}
	return domaindoctor.Exams(shipped, exams)
}
