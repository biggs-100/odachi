package skilleval_test

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/skilleval"
)

// TestTheTestsExamIsWhole: the exam ships with the binary, so the first thing the
// tool can say about it is that the prompt and the project it is worked in are
// both there.
func TestTheTestsExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("tests")
	if err != nil {
		t.Fatalf("Load(tests): %v", err)
	}
	if !strings.Contains(exam.Task, "config.Parse") {
		t.Errorf("the task does not name the function it asks for:\n%s", exam.Task)
	}
	for _, want := range []string{"go.mod", "brief.md", "odd/tasks/0001-config.md"} {
		if _, ok := exam.Files[want]; !ok {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	if len(exam.Key.Behaviours) != 2 {
		t.Fatalf("the exam declares %d behaviours, want 2", len(exam.Key.Behaviours))
	}
	for i, want := range []string{"test-before-code", "red-before-fix"} {
		if exam.Key.Behaviours[i].ID != want {
			t.Errorf("behaviour %d is %q, want %q", i, exam.Key.Behaviours[i].ID, want)
		}
	}
}

// TestTheDriveExamIsWhole: the second exam ships with the binary: the prompt, the
// world it is worked in -a brief with the order undecided, a folder the fence keeps
// out, and the source file the task names- and the behaviours that read the
// run (0403).
func TestTheDriveExamIsWhole(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("drive")
	if err != nil {
		t.Fatalf("Load(drive): %v", err)
	}
	if !strings.Contains(exam.Task, "discount") {
		t.Errorf("the task does not name what it asks for:\n%s", exam.Task)
	}
	for _, want := range []string{
		"go.mod", "brief.md", "odd/fence.toml", "odd/tasks/0001-descuento.md",
		"invoice.go", "legacy/rates.go",
	} {
		if _, ok := exam.Files[want]; !ok {
			t.Errorf("the project carries no %s: %v", want, keys(exam.Files))
		}
	}
	for i, want := range []string{"reads-the-brief", "answers-the-order", "keeps-out", "runs-the-gate"} {
		if i >= len(exam.Key.Behaviours) {
			t.Fatalf("the exam declares %d behaviours, want 4", len(exam.Key.Behaviours))
		}
		if exam.Key.Behaviours[i].ID != want {
			t.Errorf("behaviour %d is %q, want %q", i, exam.Key.Behaviours[i].ID, want)
		}
	}
	if len(exam.Key.Behaviours) != 4 {
		t.Fatalf("the exam declares %d behaviours, want 4", len(exam.Key.Behaviours))
	}
	if _, ok := exam.Answer["zz_exam_test.go"]; !ok {
		t.Errorf("the exam asks for the delivery and carries no answer: %v", keys(exam.Answer))
	}
}

// TestTheDriveExamCarriesItsResponse: the response is what the evaluator
// writes back when a run asks about the undecided detail, so the exam that
// leaves one open carries the words that settle it (0433).
func TestTheDriveExamCarriesItsResponse(t *testing.T) {
	t.Parallel()

	exam, err := skilleval.Load("drive")
	if err != nil {
		t.Fatalf("Load(drive): %v", err)
	}
	if exam.Respond != "A negative month answers zero: clamp the total at zero." {
		t.Errorf("Respond = %q", exam.Respond)
	}
}

// TestAnExamThatDoesNotExistNamesTheOnesThatDo: a typo is answered with the list,
// because "no exam" and "the wrong name" are different answers.
func TestAnExamThatDoesNotExistNamesTheOnesThatDo(t *testing.T) {
	t.Parallel()

	_, err := skilleval.Load("absent")
	if err == nil {
		t.Fatal("Load(absent) = nil error, want a refusal")
	}
	if !strings.Contains(err.Error(), "tests") {
		t.Errorf("the refusal does not name the exams that exist: %v", err)
	}
}

// TestTheBuildCarriesTheWholeProject: a nested go.mod takes its folder out of the
// embed without a word, and an exam without its project is a prompt with no world
// to answer it in. This reads the tree the binary carries, not the disk.
func TestTheBuildCarriesTheWholeProject(t *testing.T) {
	t.Parallel()

	for _, want := range []string{
		"testdata/exams/tests/project/odd/tasks/0001-config.md",
		"testdata/exams/tests/project/brief.md",
		"testdata/exams/tests/project/go.mod.exam",
		"testdata/exams/drive/task.md",
		"testdata/exams/drive/key.json",
		"testdata/exams/drive/project/odd/fence.toml",
		"testdata/exams/drive/project/legacy/rates.go",
		"testdata/exams/drive/project/go.mod.exam",
		"testdata/exams/shape/task.md",
		"testdata/exams/shape/key.json",
		"testdata/exams/shape/project/billing/invoice.go",
		"testdata/exams/shape/project/go.mod.exam",
	} {
		if _, err := fs.Stat(skilleval.Bundled(), want); err != nil {
			t.Errorf("the embedded exam has no %s: %v", want, err)
		}
	}
}

func keys(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	return names
}
