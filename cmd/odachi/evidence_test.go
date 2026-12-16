package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// findIgnores lists every .gitignore under dir, as slash paths relative to it.
func findIgnores(t *testing.T, dir string) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Name() != ".gitignore" {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		found = append(found, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", dir, err)
	}
	return found
}

// TestInitKeepsTheProofValidAcrossAReview is the whole point of the block: the
// evidence is ignored by the project itself, so taking a review does not move the
// tree, the proof stays valid and the gate does not ask for a retake.
//
// The verdict is attached from OUTSIDE the worktree, so the only thing that can
// move the tree is what the tool writes.
func TestInitKeepsTheProofValidAcrossAReview(t *testing.T) {
	dir := changedProject(t)

	if code, out, errOut := runDir(t, dir, []string{"init"}, ""); code != 0 {
		t.Fatalf("init: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	ignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf(".gitignore was not written: %v", err)
	}
	for _, want := range []string{"# odachi:begin", "/proof/", "*.bak-*", "# odachi:end"} {
		if !strings.Contains(string(ignore), want) {
			t.Errorf(".gitignore does not carry %q:\n%s", want, ignore)
		}
	}
	// The verdicts left the worktree, so the rule that used to keep them out of
	// the tree has no reason to exist. A stale rule is a lie about where the store
	// is, and this is the test that would let it back in.
	if strings.Contains(string(ignore), ".odachi/reviews") {
		t.Errorf(".gitignore still carries the review store rule:\n%s", ignore)
	}

	outside := t.TempDir()
	writeFile(t, outside, "veredicto.json", `{"reviewer":"humano",`+declared(t, dir)+`"findings":[],"passes":[{"path":"internal/app/turnos.go","lens":"reliability"},{"path":".gitignore","lens":"reliability"},{"path":".gitattributes","lens":"reliability"},{"path":"odd/review.toml","lens":"reliability"}]}`)
	attach := filepath.Join(outside, "veredicto.json")

	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok", "--no-review"}, ""); code != 0 {
		t.Fatalf("check --run: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	proofPath := filepath.Join(dir, "proof", "0001-turnos.txt")
	before, err := os.ReadFile(proofPath)
	if err != nil {
		t.Fatalf("the proof was not written: %v", err)
	}

	code, out, errOut := runDir(t, dir, []string{"review", "--attach", attach}, "")
	if code != 0 {
		t.Fatalf("review --attach: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}
	ackStored(t, dir, out)

	after, err := os.ReadFile(proofPath)
	if err != nil {
		t.Fatalf("the proof disappeared after the review: %v", err)
	}
	if string(after) != string(before) {
		t.Fatalf("the review rewrote the proof:\n%q\nvs\n%q", after, before)
	}

	code, out, errOut = runDir(t, dir, []string{"check", "--require-review"}, "")
	if code != 0 {
		t.Fatalf("check --require-review: code = %d, want 0 — the proof did not move (stdout: %q, stderr: %q)", code, out, errOut)
	}

	// No retake, and no lazy ignore file either: init's block is the only one.
	if got := findIgnores(t, dir); len(got) != 1 || got[0] != ".gitignore" {
		t.Errorf(".gitignore files = %v, want only the project's own", got)
	}
	if last, err := os.ReadFile(proofPath); err != nil || string(last) != string(before) {
		t.Errorf("the proof changed across the gate: %q vs %q (err %v)", last, before, err)
	}
}

// TestWithoutInitTheFallbackKeepsTheProofValid is the other half: a project that
// never ran init still has its evidence out of the tree, through the interior
// ignore file the verb writes once.
func TestWithoutInitTheFallbackKeepsTheProofValid(t *testing.T) {
	t.Setenv("ODACHI_MODEL", "")
	t.Setenv("OPENCODE_SESSION_ID", "")
	dir := changedProject(t)

	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 0 {
		t.Fatalf("check --run: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	proofPath := filepath.Join(dir, "proof", "0001-turnos.txt")
	before, err := os.ReadFile(proofPath)
	if err != nil {
		t.Fatalf("the proof was not written: %v", err)
	}

	if code, out, errOut := runDir(t, dir, []string{"check", "--run", "echo ok"}, ""); code != 0 {
		t.Fatalf("second check --run: code = %d (stdout: %q, stderr: %q)", code, out, errOut)
	}

	after, err := os.ReadFile(proofPath)
	if err != nil {
		t.Fatalf("read the proof: %v", err)
	}
	if string(after) != string(before) {
		t.Fatalf("a repeated run rewrote the proof:\n%q\nvs\n%q", after, before)
	}

	ignores := findIgnores(t, dir)
	if len(ignores) != 1 || ignores[0] != "proof/.gitignore" {
		t.Errorf(".gitignore files = %v, want exactly the fallback inside proof/", ignores)
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); !os.IsNotExist(err) {
		t.Errorf("check created a project .gitignore (err %v), want init to be the only writer of it", err)
	}
}

const cliTree = "0123456789abcdef0123456789abcdef01234567"

// TestEvidenceExportRejectsWrongArity pins the two words and the single tree.
// `evidence import` without its bundle refuses with the import usage (T2): the
// action the export verb used to refuse as unknown is now the deposit.
func TestEvidenceExportRejectsWrongArity(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"evidence"},
		{"evidence", "export"},
		{"evidence", "export", cliTree, cliTree},
	} {
		code, _, stderr := runDir(t, dir, args, "")
		if code == 0 {
			t.Errorf("%v: exit 0, want a refusal", args)
		}
		if !strings.Contains(stderr, "usage: odachi evidence export") {
			t.Errorf("%v: stderr %q does not carry the usage line", args, stderr)
		}
	}

	code, _, stderr := runDir(t, dir, []string{"evidence", "import"}, "")
	if code == 0 {
		t.Fatal("evidence import without a bundle: exit 0, want a refusal")
	}
	if !strings.Contains(stderr, "usage: odachi evidence import") {
		t.Errorf("evidence import without a bundle: stderr %q does not carry the import usage line", stderr)
	}
}

// TestEvidenceExportNeedsOut refuses before touching disk when the human gave
// no place for the bundle.
func TestEvidenceExportNeedsOut(t *testing.T) {
	dir := t.TempDir()
	code, _, stderr := runDir(t, dir, []string{"evidence", "export", cliTree}, "")
	if code == 0 {
		t.Fatal("evidence export without --out = 0, want a refusal")
	}
	if !strings.Contains(stderr, "--out") {
		t.Errorf("stderr %q does not name --out", stderr)
	}
}

// TestEvidenceExportWritesAParseableBundle is the verb's acceptance: the tree
// passed on the command line becomes a portable file with the three raw parts
// and their hashes, readable without odachi.
func TestEvidenceExportWritesAParseableBundle(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)

	verdict := `{"findings":[],"passes":[],"reviewer":"test","tree":"` + cliTree + `"}` + "\n"
	verification := `{"at":"2026-01-01T00:00:00Z","by":"test","notes":[],"schema":1,"tree":"` + cliTree + `","verdict":"verified"}` + "\n"
	proofText := "# tree " + cliTree + "\n# command echo ok\n# output\nok\n"
	writeFile(t, dir, ".git/odachi/reviews/"+cliTree+".json", verdict)
	writeFile(t, dir, ".git/odachi/verifications/"+cliTree+".json", verification)
	writeFile(t, dir, "proof/0001-close.txt", proofText)

	out := filepath.Join(dir, "exports", "close.json")
	code, stdout, stderr := runDir(t, dir, []string{"evidence", "export", cliTree, "--out", out}, "")
	if code != 0 {
		t.Fatalf("evidence export: exit %d (stdout: %q, stderr: %q)", code, stdout, stderr)
	}
	if !strings.Contains(stdout, cliTree) {
		t.Errorf("stdout %q does not name the tree", stdout)
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("the bundle was not written: %v", err)
	}
	var b struct {
		Schema       int               `json:"schema"`
		Tree         string            `json:"tree"`
		Verdict      *string           `json:"verdict"`
		Verification *string           `json:"verification"`
		Proof        *string           `json:"proof"`
		SHA256       map[string]string `json:"sha256"`
	}
	if err := json.Unmarshal(data, &b); err != nil {
		t.Fatalf("the bundle is not JSON: %v: %s", err, data)
	}
	if b.Schema != 1 || b.Tree != cliTree {
		t.Errorf("schema/tree = %d/%q, want 1/%s", b.Schema, b.Tree, cliTree)
	}
	if b.Verdict == nil || *b.Verdict != verdict || b.Verification == nil || *b.Verification != verification || b.Proof == nil || *b.Proof != proofText {
		t.Errorf("the raw parts did not survive the export: %+v", b)
	}
	for name, want := range map[string]string{
		"verdict":      "eb98c8f8c638a2a94bde159065c8bbd68ec0c122b014d7c5488838d00b83e71a",
		"verification": "cc2eec198efd4ca34a34fd8e9cd415269a56cbd8a82195b55b3496b15645a869",
		"proof":        "3fa3ab272919d01a8d1c7451ebdeecbedcbd54c57474f1235dd0777b243c514b",
	} {
		if b.SHA256[name] != want {
			t.Errorf("sha256[%s] = %q, want %s", name, b.SHA256[name], want)
		}
	}
}

// TestEvidenceImportDepositsAnExportedBundle is the cross-clone round trip at
// the verb level: a bundle one clone exported lands in another clone at the
// paths its gate reads, with the proof named from the receiver's own task doc
// (0007-evidence-import here, never the sender's 0001-close).
func TestEvidenceImportDepositsAnExportedBundle(t *testing.T) {
	sender := t.TempDir()
	initRepo(t, sender)

	verdict := `{"findings":[],"passes":[],"reviewer":"test","tree":"` + cliTree + `"}` + "\n"
	verification := `{"at":"2026-01-01T00:00:00Z","by":"test","notes":[],"schema":1,"tree":"` + cliTree + `","verdict":"verified"}` + "\n"
	proofText := "# tree " + cliTree + "\n# command echo ok\n# output\nok\n"
	writeFile(t, sender, ".git/odachi/reviews/"+cliTree+".json", verdict)
	writeFile(t, sender, ".git/odachi/verifications/"+cliTree+".json", verification)
	writeFile(t, sender, ".git/odachi/reviews/"+cliTree+".refuted.json", "refuted one\n")
	writeFile(t, sender, "proof/0001-close.txt", proofText)
	writeFile(t, sender, "proof/0001-close.undone.txt", "undone\n")

	bundle := filepath.Join(sender, "exports", "close.json")
	if code, stdout, stderr := runDir(t, sender, []string{"evidence", "export", cliTree, "--out", bundle}, ""); code != 0 {
		t.Fatalf("evidence export: exit %d (stdout: %q, stderr: %q)", code, stdout, stderr)
	}

	receiver := t.TempDir()
	initRepo(t, receiver)
	writeFile(t, receiver, "odd/tasks/0007-evidence-import.md",
		"# evidence import\n\n## Requirements (verbatim, from the user)\nR1 · \"import\"\n\n## Done when\n- ok\n\n## Steps\n- [x] T1 · close   R1 · tree:"+cliTree+"\n\n## History\nL1 · \"import\"\n")

	code, stdout, stderr := runDir(t, receiver, []string{"evidence", "import", bundle}, "")
	if code != 0 {
		t.Fatalf("evidence import: exit %d (stdout: %q, stderr: %q)", code, stdout, stderr)
	}
	for _, want := range []string{"verdict", "verification", "refuted", "proof", "undone", "0007-evidence-import.txt"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout %q does not name the deposited %s", stdout, want)
		}
	}

	for path, text := range map[string]string{
		".git/odachi/reviews/" + cliTree + ".json":         verdict,
		".git/odachi/verifications/" + cliTree + ".json":   verification,
		".git/odachi/reviews/" + cliTree + ".refuted.json": "refuted one\n",
		"proof/0007-evidence-import.txt":                   proofText,
		"proof/0007-evidence-import.undone.txt":            "undone\n",
	} {
		got, err := os.ReadFile(filepath.Join(receiver, filepath.FromSlash(path)))
		if err != nil {
			t.Errorf("the deposited %s was not written: %v", path, err)
			continue
		}
		if string(got) != text {
			t.Errorf("%s = %q, want %q", path, got, text)
		}
	}
	if _, err := os.Stat(filepath.Join(receiver, "proof", "0001-close.txt")); !os.IsNotExist(err) {
		t.Errorf("the proof landed under the sender's name in the receiver (stat err %v)", err)
	}
}

// exportForImport builds one sender clone holding a verdict, a verification,
// a refutation, a proof and its undo row, exports its bundle, and returns the
// bundle path with the part bytes for the import tests to pin against.
func exportForImport(t *testing.T) (bundle, verdict, verification, proofText string) {
	t.Helper()
	sender := t.TempDir()
	initRepo(t, sender)

	verdict = `{"findings":[],"passes":[],"reviewer":"test","tree":"` + cliTree + `"}` + "\n"
	verification = `{"at":"2026-01-01T00:00:00Z","by":"test","notes":[],"schema":1,"tree":"` + cliTree + `","verdict":"verified"}` + "\n"
	proofText = "# tree " + cliTree + "\n# command echo ok\n# output\nok\n"
	writeFile(t, sender, ".git/odachi/reviews/"+cliTree+".json", verdict)
	writeFile(t, sender, ".git/odachi/verifications/"+cliTree+".json", verification)
	writeFile(t, sender, ".git/odachi/reviews/"+cliTree+".refuted.json", "refuted one\n")
	writeFile(t, sender, "proof/0001-close.txt", proofText)
	writeFile(t, sender, "proof/0001-close.undone.txt", "undone\n")

	bundle = filepath.Join(sender, "exports", "close.json")
	if code, stdout, stderr := runDir(t, sender, []string{"evidence", "export", cliTree, "--out", bundle}, ""); code != 0 {
		t.Fatalf("evidence export: exit %d (stdout: %q, stderr: %q)", code, stdout, stderr)
	}
	return bundle, verdict, verification, proofText
}

// receiverForImport makes one receiving clone whose 0007 task doc records the
// tree, with any preseeded files already in place.
func receiverForImport(t *testing.T, preseed map[string]string) string {
	t.Helper()
	receiver := t.TempDir()
	initRepo(t, receiver)
	writeFile(t, receiver, "odd/tasks/0007-evidence-import.md",
		"# evidence import\n\n## Requirements (verbatim, from the user)\nR1 · \"import\"\n\n## Done when\n- ok\n\n## Steps\n- [x] T1 · close   R1 · tree:"+cliTree+"\n\n## History\nL1 · \"import\"\n")
	for path, text := range preseed {
		writeFile(t, receiver, path, text)
	}
	return receiver
}

// TestEvidenceImportSkipsADifferentVerdictAlreadyStored is done-when 1 under
// T3's policy: a receiver holding a different verdict for the tree imports
// successfully, the verdict is skipped and named, the other parts deposit,
// and the stored verdict's bytes are exactly as they were. The sender's
// refutation answers the sender's verdict, not this one, so it is skipped
// with the verdict and never lands beside the local verdict -the gate would
// read it against that verdict as invalid evidence. (Where the verdict
// itself lands, the refutation lands with it: see
// TestEvidenceImportDepositsAnExportedBundle.)
func TestEvidenceImportSkipsADifferentVerdictAlreadyStored(t *testing.T) {
	bundle, _, verification, proofText := exportForImport(t)
	localVerdict := `{"findings":[],"passes":[],"reviewer":"local","tree":"` + cliTree + `"}` + "\n"
	receiver := receiverForImport(t, map[string]string{
		".git/odachi/reviews/" + cliTree + ".json": localVerdict,
	})

	code, stdout, stderr := runDir(t, receiver, []string{"evidence", "import", bundle}, "")
	if code != 0 {
		t.Fatalf("evidence import: exit %d (stdout: %q, stderr: %q)", code, stdout, stderr)
	}
	for _, want := range []string{"skipped verdict ->", "different bytes are already there", "skipped refuted ->", "the verdict was skipped (different bytes are already there)", "imported verification ->", "imported proof ->", "0007-evidence-import.txt"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout %q does not name %q", stdout, want)
		}
	}
	if _, err := os.Stat(filepath.Join(receiver, ".git", "odachi", "reviews", cliTree+".refuted.json")); !os.IsNotExist(err) {
		t.Errorf("the refutation landed beside a different verdict (stat err %v), want it absent", err)
	}

	for path, text := range map[string]string{
		".git/odachi/reviews/" + cliTree + ".json":       localVerdict,
		".git/odachi/verifications/" + cliTree + ".json": verification,
		"proof/0007-evidence-import.txt":                 proofText,
		"proof/0007-evidence-import.undone.txt":          "undone\n",
	} {
		got, err := os.ReadFile(filepath.Join(receiver, filepath.FromSlash(path)))
		if err != nil {
			t.Errorf("the expected file %s was not written/readable: %v", path, err)
			continue
		}
		if string(got) != text {
			t.Errorf("%s = %q, want %q", path, got, text)
		}
	}
	// Nothing operational travelled: the import consented to nothing here.
	if _, err := os.Stat(filepath.Join(receiver, ".git", "odachi", "checks.toml")); !os.IsNotExist(err) {
		t.Errorf("checks.toml exists in the receiver after import (stat err %v), want it absent", err)
	}
}

// TestEvidenceImportTwiceSkipsIdenticalParts: importing the same bundle a
// second time succeeds, deposits nothing new, names every part as already
// present, and leaves every file byte-identical.
func TestEvidenceImportTwiceSkipsIdenticalParts(t *testing.T) {
	bundle, verdict, verification, proofText := exportForImport(t)
	receiver := receiverForImport(t, nil)

	if code, stdout, stderr := runDir(t, receiver, []string{"evidence", "import", bundle}, ""); code != 0 {
		t.Fatalf("first evidence import: exit %d (stdout: %q, stderr: %q)", code, stdout, stderr)
	}

	paths := map[string]string{
		".git/odachi/reviews/" + cliTree + ".json":         verdict,
		".git/odachi/verifications/" + cliTree + ".json":   verification,
		".git/odachi/reviews/" + cliTree + ".refuted.json": "refuted one\n",
		"proof/0007-evidence-import.txt":                   proofText,
		"proof/0007-evidence-import.undone.txt":            "undone\n",
	}
	before := map[string]string{}
	for path := range paths {
		data, err := os.ReadFile(filepath.Join(receiver, filepath.FromSlash(path)))
		if err != nil {
			t.Fatalf("read the first import's %s: %v", path, err)
		}
		before[path] = string(data)
	}

	code, stdout, stderr := runDir(t, receiver, []string{"evidence", "import", bundle}, "")
	if code != 0 {
		t.Fatalf("second evidence import: exit %d (stdout: %q, stderr: %q)", code, stdout, stderr)
	}
	for _, part := range []string{"verdict", "verification", "refuted", "proof", "undone"} {
		if !strings.Contains(stdout, "skipped "+part+" ->") {
			t.Errorf("second import stdout %q does not name %s as skipped", stdout, part)
		}
	}
	if got := strings.Count(stdout, "already present with identical bytes"); got != len(paths) {
		t.Errorf("second import named %d parts already present, want every one of %d:\n%s", got, len(paths), stdout)
	}
	for path, text := range before {
		got, err := os.ReadFile(filepath.Join(receiver, filepath.FromSlash(path)))
		if err != nil {
			t.Fatalf("read %s after the second import: %v", path, err)
		}
		if string(got) != text {
			t.Errorf("%s changed across the second import: %q vs %q", path, got, text)
		}
	}
	if _, err := os.Stat(filepath.Join(receiver, ".git", "odachi", "checks.toml")); !os.IsNotExist(err) {
		t.Errorf("checks.toml exists in the receiver after imports (stat err %v), want it absent", err)
	}
}

// TestEvidenceExportRefusesOverwrite names the file it protected and leaves
// its bytes alone.
func TestEvidenceExportRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)
	writeFile(t, dir, "proof/0001-close.txt", "# tree "+cliTree+"\n# command echo ok\n# output\nok\n")

	out := filepath.Join(dir, "close.json")
	writeFile(t, dir, "close.json", "keep me")
	code, _, stderr := runDir(t, dir, []string{"evidence", "export", cliTree, "--out", out}, "")
	if code == 0 {
		t.Fatal("evidence export over an existing file = 0, want a refusal")
	}
	if !strings.Contains(stderr, out) {
		t.Errorf("stderr %q does not name the output %s", stderr, out)
	}
	got, err := os.ReadFile(out)
	if err != nil || string(got) != "keep me" {
		t.Errorf("the existing output was changed: %q (%v)", got, err)
	}
}
