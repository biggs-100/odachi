package doctor

import (
	"fmt"
	"path"
	"strings"
	"testing"

	domaindoctor "github.com/biggs-100/odachi/internal/domain/doctor"
	corpus "github.com/biggs-100/odachi/internal/skilleval"
	bundledskills "github.com/biggs-100/odachi/skills"
)

// corpusDir is where the exams live in the tree that ships the payload: the
// check counts only where the corpus could pay the debt.
func corpusDir() string {
	return path.Join("internal/skilleval", corpus.Root)
}

// TestCheckNineteenSaysNoCorpusIsNoDebt: a project that carries no corpus has
// nothing to pay with, so the payload's exams are not its debt. The line says so
// instead of warning every user of the binary forever (0400).
func TestCheckNineteenSaysNoCorpusIsNoDebt(t *testing.T) {
	check := checkOf(t, run(configured(), cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi"), domaindoctor.CheckExams)

	if check.Status != domaindoctor.StatusOK {
		t.Fatalf("check %d is %v without a corpus, want ok: %s", domaindoctor.CheckExams, check.Status, domaindoctor.Line(check))
	}
	if !strings.Contains(check.Detail, "no exam debt to count") {
		t.Errorf("the line does not say why the count is absent: %s", check.Detail)
	}
}

// TestCheckNineteenCountsTheShippedSkillsWithNoExam: in the tree that carries the
// corpus, the debt is the shipped skills without an exam, and the line names it.
func TestCheckNineteenCountsTheShippedSkillsWithNoExam(t *testing.T) {
	files := configured()
	files.mkdir(corpusDir())

	check := checkOf(t, run(files, cleanLookup(), cleanProfiles(), "/home/ana/bin/odachi"), domaindoctor.CheckExams)

	if check.Status != domaindoctor.StatusWarning {
		t.Fatalf("check %d is %v with skills nobody measured, want a warning: %s", domaindoctor.CheckExams, check.Status, domaindoctor.Line(check))
	}

	shipped, err := bundledskills.All()
	if err != nil {
		t.Fatalf("the payload cannot be read: %v", err)
	}
	exams, err := corpus.Names()
	if err != nil {
		t.Fatalf("the corpus cannot be read: %v", err)
	}
	want := fmt.Sprintf("%d of %d skills have no exam", len(shipped)-len(exams), len(shipped))
	if !strings.Contains(check.Detail, want) {
		t.Errorf("the line does not say %q: %s", want, check.Detail)
	}
}
