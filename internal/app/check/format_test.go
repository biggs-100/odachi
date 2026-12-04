package check_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
	domainverify "github.com/biggs-100/odachi/internal/domain/verify"
)

// TestACloseRefusesAnUnformattedTree: CI runs `gofmt -l .` and refuses what it
// prints, so a local close that said ready for the same tree sent a person to a red
// pull request and a second cycle. The gate reads the Go files this change carries
// and refuses them by name, before the proof is called ready.
func TestACloseRefusesAnUnformattedTree(t *testing.T) {
	files := readyFiles()
	files["a.go"] = "package turnos\n\nfunc Saluda(){\n}\n"

	got := run(t, newFakeFiles(files), &fakeGit{tree: currentTree, changed: []string{"a.go"}}, check.Options{})
	if got.Code == 0 {
		t.Fatalf("an unformatted tree was ready: %s", got.Message)
	}
	said := got.Message + "\n" + strings.Join(got.Lines, "\n")
	for _, want := range []string{"a.go", "gofmt -w ."} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not carry %q:\n%s", want, said)
		}
	}

	// The same tree, formatted, passes the same question: the refusal is about the
	// bytes, not about carrying a Go file.
	files["a.go"] = "package turnos\n\nfunc Saluda() {\n}\n"
	if got := run(t, newFakeFiles(files), &fakeGit{tree: currentTree, changed: []string{"a.go"}}, check.Options{}); got.Code != 0 {
		t.Fatalf("a formatted tree = %d (%s), want ready", got.Code, got.Message)
	}
}

// TestAnUnparseableGoFileIsRefusedByName: gofmt refuses a file it cannot parse, and
// so does the gate: the name is what a reader opens, and an unreadable shape is not
// a formatting preference.
func TestAnUnparseableGoFileIsRefusedByName(t *testing.T) {
	files := readyFiles()
	files["b.go"] = "package turnos\n\nfunc Rota( {\n"

	got := run(t, newFakeFiles(files), &fakeGit{tree: currentTree, changed: []string{"b.go"}}, check.Options{})
	if got.Code == 0 {
		t.Fatalf("a tree that does not parse was ready: %s", got.Message)
	}
	said := got.Message + "\n" + strings.Join(got.Lines, "\n")
	for _, want := range []string{"b.go", "do not parse", "gofmt -w ."} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not carry %q:\n%s", want, said)
		}
	}
}

// TestACommittedGoFileIsCheckedAgainstTheFeatureBase: the file that hurts is the one
// the branch already committed. The worktree against HEAD does not carry it, so the
// gate reads the feature's range -the document's base to this tree-, which is the
// tree CI judges.
func TestACommittedGoFileIsCheckedAgainstTheFeatureBase(t *testing.T) {
	const base = "1111222233334444555566667777888899990000"
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = taskdoc.TaskDoc{
		Title:        "turnos",
		Base:         base,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
	}.Render()
	files["a.go"] = "package turnos\n\nfunc Saluda(){\n}\n"

	git := &fakeGit{tree: currentTree}
	git.betweenByFrom = map[string][]string{base: {"a.go"}}

	got := run(t, newFakeFiles(files), git, check.Options{})
	if got.Code == 0 {
		t.Fatalf("an unformatted file committed on the branch was ready: %s", got.Message)
	}
	if !strings.Contains(got.Message, "a.go") {
		t.Errorf("the refusal does not name a.go: %s", got.Message)
	}
}

// TestADeletedGoFileIsSkipped: the path a change deleted has no bytes to format,
// and the skip is what keeps a deletion from being read as an unreadable file.
func TestADeletedGoFileIsSkipped(t *testing.T) {
	files := readyFiles()
	files["odd/tasks/0007-turnos.md"] = taskdoc.TaskDoc{
		Title:        "turnos",
		Base:         "1111222233334444555566667777888899990000",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
	}.Render()

	git := &fakeGit{tree: currentTree}
	git.betweenByFrom = map[string][]string{"1111222233334444555566667777888899990000": {"borrado.go"}}

	if got := run(t, newFakeFiles(files), git, check.Options{}); got.Code != 0 {
		t.Fatalf("a deleted Go file was = %d (%s), want ready", got.Code, got.Message)
	}
}

// TestAVerdictOfAFormattingOnlyTreeSpeaksForThisOne: the algorithm of the case. A
// reviewed close, then gofmt runs on one file the review judged. The bytes are the
// same code, so the verdict speaks and the close owes no second review - the cost
// 0397 exists to remove.
func TestAVerdictOfAFormattingOnlyTreeSpeaksForThisOne(t *testing.T) {
	const base = "abc1234"
	const judged = "1111222233334444555566667777888899990000"
	const path = "internal/gastos/x.go"

	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	// The judged tree carried the file unformatted; this tree carries gofmt's output.
	files.files[filepath.Join(dir, filepath.FromSlash(path))] = []byte("package gastos\n\nfunc X() {\n}\n")

	git := &fakeGit{
		tree:     currentTree,
		changed:  []string{"odd/tasks/0007-turnos.md"},
		between:  []string{path},
		messages: []string{"pay the invoice\n\nRisk: contract\n"},
	}
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {path}}
	git.filesAt = map[string]string{judged + ":" + path: "package gastos\n\nfunc X(){\n}\n"}
	files.files[verifyPath(judged)] = []byte(verificationFile(t, judged, "otro/modelo", domainverify.Verified, nil))

	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   domainreview.Lenses(domainreview.Full),
		Passes:   []domainreview.Pass{{Path: path, Blob: checkBlob, Lens: domainreview.Reliability}},
	}, judged, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	files.files[reviewPath(judged)] = domainreview.Render(sealed)

	if got := run(t, files, git, check.Options{ReviewMode: true}); got.Code != 0 {
		t.Fatalf("a formatting-only delta owed a second verdict = %d (%s)\n%s", got.Code, got.Message, strings.Join(got.Lines, "\n"))
	}
}

// TestAFormattingDeltaDoesNotBypassABlocker: paperwork reuses an approval, not an
// open decision. A verdict that asked for changes at the judged tree keeps asking
// after gofmt, and whitespace is not an answer.
func TestAFormattingDeltaDoesNotBypassABlocker(t *testing.T) {
	const base = "abc1234"
	const judged = "1111222233334444555566667777888899990000"
	const path = "internal/gastos/x.go"

	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	files.files[filepath.Join(dir, filepath.FromSlash(path))] = []byte("package gastos\n\nfunc X() {\n}\n")

	git := &fakeGit{
		tree:     currentTree,
		changed:  []string{"odd/tasks/0007-turnos.md"},
		between:  []string{path},
		messages: []string{"pay the invoice\n\nRisk: contract\n"},
	}
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {path}}
	git.filesAt = map[string]string{judged + ":" + path: "package gastos\n\nfunc X(){\n}\n"}
	files.files[verifyPath(judged)] = []byte(verificationFile(t, judged, "otro/modelo", domainverify.Verified, nil))

	blocking, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   domainreview.Lenses(domainreview.Full),
		Findings: []domainreview.Finding{{
			Path: path, Line: 3, Severity: domainreview.Critical, Causal: true,
			Lens: domainreview.Reliability, Why: "pierde la transaccion", Blob: checkBlob,
			Evidence: domainreview.EvidenceCited,
		}},
	}, judged, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the blocking verdict: %v", err)
	}
	files.files[reviewPath(judged)] = domainreview.Render(blocking)

	if got := run(t, files, git, check.Options{ReviewMode: true}); got.Code == 0 {
		t.Fatalf("a formatting fix answered a blocking row: %s", got.Message)
	}
}

// TestAWaivedRowKeepsTheFormattingDeltaReady: a verdict is never rewritten, so the
// gate settles its rows out of band. A row the document waived at the judged tree is
// answered, and a gofmt fix after it does not owe a second review.
func TestAWaivedRowKeepsTheFormattingDeltaReady(t *testing.T) {
	const base = "abc1234"
	const judged = "1111222233334444555566667777888899990000"
	const path = "internal/gastos/x.go"

	row := domainreview.Finding{
		Path: path, Line: 3, Severity: domainreview.Critical, Causal: true,
		Lens: domainreview.Reliability, Why: "pierde la transaccion", Blob: checkBlob,
		Evidence: domainreview.EvidenceCited,
	}

	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(taskdoc.TaskDoc{
		Title:        "turnos",
		Base:         base,
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
		Steps:        []taskdoc.Step{{ID: "T1", Text: "reservar un turno", Requirement: "R1", Done: true, Commit: "abc1234"}},
		History:      []string{`L1 · "waived the row ` + domainreview.Fingerprint(row) + `: the row is stale, by USER"`},
	}.Render())
	files.files[filepath.Join(dir, filepath.FromSlash(path))] = []byte("package gastos\n\nfunc X() {\n}\n")

	git := &fakeGit{
		tree:     currentTree,
		changed:  []string{"odd/tasks/0007-turnos.md"},
		between:  []string{path},
		messages: []string{"pay the invoice\n\nRisk: contract\n"},
	}
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {path}}
	git.filesAt = map[string]string{judged + ":" + path: "package gastos\n\nfunc X(){\n}\n"}
	files.files[verifyPath(judged)] = []byte(verificationFile(t, judged, "otro/modelo", domainverify.Verified, nil))

	blocking, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   domainreview.Lenses(domainreview.Full),
		Findings: []domainreview.Finding{row},
	}, judged, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the waived verdict: %v", err)
	}
	files.files[reviewPath(judged)] = domainreview.Render(blocking)

	if got := run(t, files, git, check.Options{ReviewMode: true}); got.Code != 0 {
		t.Fatalf("a waived row owed a second verdict after gofmt = %d (%s)\n%s", got.Code, got.Message, strings.Join(got.Lines, "\n"))
	}
}

// TestAnOldRefutationLendsNoVoteAndIsNotCalledUnreadable: a refutation sealed
// before schema 13 carries no diff, and its prompt may be pruned. Its citation
// cannot be re-read, so its row stands and the close asks for a review; the gate
// never calls a valid answer unreadable, which would be a diagnosis it cannot
// support.
func TestAnOldRefutationLendsNoVoteAndIsNotCalledUnreadable(t *testing.T) {
	const base = "abc1234"
	const judged = "1111222233334444555566667777888899990000"
	const path = "internal/gastos/x.go"

	row := domainreview.Finding{
		Path: path, Line: 3, Severity: domainreview.Critical, Causal: true,
		Lens: domainreview.Reliability, Why: "pierde la transaccion", Blob: checkBlob,
		Evidence: domainreview.EvidenceCited,
	}

	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(base, true))
	files.files[filepath.Join(dir, filepath.FromSlash(path))] = []byte("package gastos\n\nfunc X() {\n}\n")

	git := &fakeGit{
		tree:     currentTree,
		changed:  []string{"odd/tasks/0007-turnos.md"},
		between:  []string{path},
		messages: []string{"pay the invoice\n\nRisk: contract\n"},
	}
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {path}}
	git.filesAt = map[string]string{judged + ":" + path: "package gastos\n\nfunc X(){\n}\n"}
	files.files[verifyPath(judged)] = []byte(verificationFile(t, judged, "otro/modelo", domainverify.Verified, nil))

	blocking, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   domainreview.Lenses(domainreview.Full),
		Findings: []domainreview.Finding{row},
	}, judged, base, reviewInstant)
	if err != nil {
		t.Fatalf("sealing the verdict: %v", err)
	}
	files.files[reviewPath(judged)] = domainreview.Render(blocking)
	files.files[refutationPath(judged)] = []byte(`{"schema":12,"tree":"` + judged + `","refuter":"refuter","at":"2026-12-04T00:00:00Z","refutations":[{"id":"F1","verdict":"refuted","why":"internal/gastos/x.go:3 la transaccion guarda el turno"}]}`)

	result := run(t, files, git, check.Options{ReviewMode: true})
	if result.Code == 0 {
		t.Fatalf("a refutation with no evidence approved the delta: %s", result.Message)
	}
	said := strings.Join(append([]string{result.Message}, result.Lines...), "\n")
	if strings.Contains(said, "cannot be read") {
		t.Errorf("the gate calls a valid refutation unreadable:\n%s", said)
	}
	if !strings.Contains(said, "--since "+judged) {
		t.Errorf("the refusal does not name the way out:\n%s", said)
	}
}

// TestAVerificationOfAFormattingOnlyTreeSpeaksForThisOne: the same rule for the
// verifier's record, and the report says which tree it is for.
func TestAVerificationOfAFormattingOnlyTreeSpeaksForThisOne(t *testing.T) {
	const judged = "1111222233334444555566667777888899990000"
	const path = "internal/gastos/x.go"

	files, git := closedRiskFixture()
	files.files[filepath.Join(dir, filepath.FromSlash(path))] = []byte("package gastos\n\nfunc X() {\n}\n")
	files.files[verifyPath(judged)] = []byte(verificationFile(t, judged, "otro/modelo", domainverify.Verified, nil))
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {path}}
	git.filesAt = map[string]string{judged + ":" + path: "package gastos\n\nfunc X(){\n}\n"}

	result := run(t, files, git, check.Options{NoReview: true, RequireReview: true})
	if result.Code != 0 {
		t.Fatalf("a formatting-only delta owed a second verifier = %d (%s)", result.Code, result.Message)
	}
	lines := strings.Join(result.Lines, "\n")
	if !strings.Contains(lines, "only its formatting moved") || !strings.Contains(lines, judged) {
		t.Errorf("the report does not say which tree the verification is for:\n%s", lines)
	}
}

// TestACodeChangeStaysUndoneByTheFormattingRule: the rule is about gofmt's output,
// not about Go files. A real edit to the same file still owes the verdict.
func TestACodeChangeStaysUndoneByTheFormattingRule(t *testing.T) {
	const judged = "1111222233334444555566667777888899990000"
	const path = "internal/gastos/x.go"

	files, git := closedRiskFixture()
	files.files[filepath.Join(dir, filepath.FromSlash(path))] = []byte("package gastos\n\nfunc Y() {\n}\n")
	git.commitTrees = []string{judged}
	git.betweenByFrom = map[string][]string{judged: {path}}
	git.filesAt = map[string]string{judged + ":" + path: "package gastos\n\nfunc X(){\n}\n"}

	if got := run(t, files, git, check.Options{NoReview: true, RequireReview: true}); got.Code == 0 {
		t.Fatalf("a code change was read as formatting: %s", got.Message)
	}
}
