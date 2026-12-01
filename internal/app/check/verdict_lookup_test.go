package check_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// storeOfHistory seeds a review store with verdicts that all speak for the
// feature: each judged from an earlier base, so telling one from another costs
// git an ancestry question. It returns the fake files and the tree of the newest
// verdict, stamped so the store's own order is the order the gate reads (0376).
func storeOfHistory(t *testing.T, featureBase string, older int) (map[string]string, string, map[string]time.Time) {
	t.Helper()

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(featureBase, true)
	seeded := map[string]time.Time{}

	instant := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	newest := ""
	for i := 0; i < older; i++ {
		tree := fmt.Sprintf("%040x", i+1)
		base := fmt.Sprintf("%040x", 1000+i)
		path := filepath.ToSlash(reviewPath(tree))
		files[path] = verdictFileWithRowsAtBase(t, tree, base, nil)
		seeded[path] = instant.Add(time.Duration(i) * time.Minute)
	}

	newest = currentTree
	path := filepath.ToSlash(reviewPath(newest))
	files[path] = verdictFileWithRowsAtBase(t, newest, fmt.Sprintf("%040x", 1000+older),
		[]domainreview.Pass{{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability}})
	seeded[path] = instant.Add(time.Duration(older+1) * time.Minute)

	return files, newest, seeded
}

// TestTheVerdictLookupAsksGitAboutTheAnswer: a store with two hundred verdicts
// makes the gate ask git about each one, and every question is a process: on a
// Windows machine that was 24.6 seconds of a 29 second check, paid again by the
// commit hook. The newest covering verdict is the answer, and the rest was never
// the question (0376).
func TestTheVerdictLookupAsksGitAboutTheAnswer(t *testing.T) {
	const featureBase = "3ba149ebc39c806fc9a0e832b3decd15eb82f1cc"

	files, newest, stamped := storeOfHistory(t, featureBase, 40)
	fake := newFakeFiles(files)
	fake.modTimes = stamped

	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
		ancestor: func(older, newer string) (bool, error) {
			return newer == featureBase, nil
		},
	}

	got := run(t, fake, git, check.Options{ReviewMode: true, RequireReview: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the store's newest verdict did not close the feature: %s (%s)", got.Message, got.Next)
	}
	if lines := strings.Join(got.Lines, "\n"); !strings.Contains(lines, newest) {
		t.Errorf("the report does not name the newest verdict:\n%s", lines)
	}

	// The answer needs one ancestry question about the newest base. Reading the
	// store's other forty is the cost this feature exists to end: anything that
	// grows with the store is the defect, so the bound is a constant, not a ratio.
	if asked := git.resolveCalls + git.ancestorCalls; asked > 6 {
		t.Errorf("the gate asked git %d questions for one answer (resolve=%d ancestor=%d): the lookup walks the store",
			asked, git.resolveCalls, git.ancestorCalls)
	}
}

// TestAnOlderVerdictStillSpeaksWhenTheNewerOneDoesNot: stopping early is only
// right if the order is the answer's. A newer verdict that judged from a later
// base never saw the feature start, so the gate keeps reading -and the verdict
// for this tree, judged from the feature's own start, is the one it names (0376).
func TestAnOlderVerdictStillSpeaksWhenTheNewerOneDoesNot(t *testing.T) {
	const featureBase = "3ba149ebc39c806fc9a0e832b3decd15eb82f1cc"
	const laterBase = "9e9a800f6d1578115dafb0b154ff34bfa4499bd8"

	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = reviewableDoc(featureBase, true)

	instant := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	stamped := map[string]time.Time{}

	coveringPath := filepath.ToSlash(reviewPath(currentTree))
	files[coveringPath] = verdictFileWithRowsAtBase(t, currentTree, featureBase,
		[]domainreview.Pass{{Path: "internal/app/check/check.go", Blob: checkBlob, Lens: domainreview.Reliability}})
	stamped[coveringPath] = instant

	// Newer, another tree, and it begins inside the feature: it cannot speak.
	inside := otherTree
	insidePath := filepath.ToSlash(reviewPath(inside))
	files[insidePath] = verdictFileWithRowsAtBase(t, inside, laterBase, nil)
	stamped[insidePath] = instant.Add(time.Minute)

	fake := newFakeFiles(files)
	fake.modTimes = stamped

	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
		ancestor: func(older, newer string) (bool, error) {
			return false, nil
		},
	}

	got := run(t, fake, git, check.Options{ReviewMode: true, RequireReview: true})

	if got.Code != int(gate.Ready) {
		t.Fatalf("the covering verdict was not found behind the newer one: %s (%s)", got.Message, got.Next)
	}
	lines := strings.Join(got.Lines, "\n")
	if !strings.Contains(lines, currentTree) {
		t.Errorf("the report does not name the verdict that covers the feature:\n%s", lines)
	}
	if strings.Contains(lines, inside) {
		t.Errorf("the report names the verdict that began inside the feature:\n%s", lines)
	}
}
