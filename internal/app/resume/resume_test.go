package resume_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/resume"
	"github.com/biggs-100/odachi/internal/domain/proof"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	domainverify "github.com/biggs-100/odachi/internal/domain/verify"
)

func slash(p string) string { return filepath.ToSlash(p) }

type fakeFiles struct {
	files   map[string]string
	backups []string
	written map[string]string
}

func (f *fakeFiles) Exists(path string) (bool, error) { _, ok := f.files[slash(path)]; return ok, nil }
func (f *fakeFiles) List(dir string) ([]string, error) {
	var names []string
	prefix := slash(dir) + "/"
	for path := range f.files {
		if strings.HasPrefix(path, prefix) {
			names = append(names, strings.TrimPrefix(path, prefix))
		}
	}
	return names, nil
}
func (f *fakeFiles) Read(path string) ([]byte, error) { return []byte(f.files[slash(path)]), nil }
func (f *fakeFiles) Backup(path string) (string, error) {
	f.backups = append(f.backups, slash(path))
	return slash(path) + ".bak", nil
}
func (f *fakeFiles) Write(path string, data []byte) error {
	if f.written == nil {
		f.written = map[string]string{}
	}
	f.written[slash(path)] = string(data)
	return nil
}

func TestResumeBuildsTruthfulDocumentAndWritesWithBackup(t *testing.T) {
	tree := strings.Repeat("a", 40)
	verdict, err := domainreview.Seal(domainreview.Verdict{Reviewer: "before", Lenses: []string{"reliability"}}, tree, "base", time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	verification, err := domainverify.Parse([]byte(`{"schema":1,"tree":"` + tree + `","by":"verify","verdict":"verified","notes":["ok"]}`))
	if err != nil {
		t.Fatal(err)
	}
	verification = verification.Seal(time.Date(2026, 12, 19, 12, 1, 0, 0, time.UTC))
	files := &fakeFiles{files: map[string]string{
		"raiz/odd/tasks/0515-continuidad.md":    "# c\nBase: b\n\n## Requirements (verbatim, from the user)\nR1 · \"resume\"\n\n## Done when\n- ok\n\n## Steps\n- [x] T1 · uno   R1 · tree:abc\n- [ ] T2 · dos   R1\n\n## History\nL1 · PREGUNTA P1 · \"¿qué sigue?\"\n",
		"raiz/proof/0515-continuidad.txt":       proof.Render(proof.Proof{Tree: tree, Command: "go test ./...", Output: "ok\n"}),
		"store/reviews/" + tree + ".json":       string(domainreview.Render(verdict)),
		"store/verifications/" + tree + ".json": string(domainverify.Render(verification)),
	}}
	opts := resume.Options{Dir: "raiz", Store: "store", Version: "0.85.0"}
	doc := resume.Run(opts, files, false)
	if doc.Code != resume.CodeOK {
		t.Fatalf("resume = %+v", doc)
	}
	rendered := doc.Document
	for _, want := range []string{"feature: 0515 · continuidad", "steps: 1 of 2 done", "open questions: 1", "P1", "proof: tree " + tree, "verdict: approved for tree " + tree, "verification: verified for tree " + tree, "installed: odachi 0.85.0", "total: 1 feature"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("resume missing %q:\n%s", want, rendered)
		}
	}

	files.files["raiz/docs/next-session.md"] = "old bytes\n"
	written := resume.Run(opts, files, true)
	if written.Code != resume.CodeOK {
		t.Fatalf("resume --write = %+v", written)
	}
	if len(files.backups) != 1 || files.written["raiz/docs/next-session.md"] != rendered {
		t.Errorf("write did not back up and replace the note: backups=%v written=%v", files.backups, files.written)
	}

	if stale := resume.Stale(rendered, doc.Snapshot); len(stale) != 0 {
		t.Errorf("a fresh note is stale: %v", stale)
	}
	changed := doc.Snapshot
	changed.Proof = "tree " + strings.Repeat("b", 40)
	changed.Installed = "odachi 0.86.0"
	stale := resume.Stale(rendered, changed)
	if len(stale) != 2 || !strings.Contains(strings.Join(stale, ";"), "proof") || !strings.Contains(strings.Join(stale, ";"), "installed") {
		t.Errorf("stale = %v, want proof and installed mismatches", stale)
	}
	if len(resume.Stale("legacy note\ntotal: 1 feature · 0 steps done of 0 · 0 open questions\n", changed)) != 0 {
		t.Error("a legacy note with no new markers was called stale")
	}
}

func TestResumeWithoutArtifactsNamesNoneAndDoesNotInvent(t *testing.T) {
	files := &fakeFiles{files: map[string]string{
		"raiz/odd/tasks/0001-sola.md": "# sola\nBase: b\n\n## Requirements (verbatim, from the user)\nR1 · \"x\"\n\n## Done when\n- y\n\n## Steps\n- [ ] T1 · x   R1\n\n## History\nL1 · nota\n",
	}}
	doc := resume.Run(resume.Options{Dir: "raiz", Store: "store", Version: ""}, files, false)
	if doc.Code != resume.CodeOK {
		t.Fatalf("resume = %+v", doc)
	}
	for _, want := range []string{"proof: none", "verdict: none", "verification: none", "installed: odachi unknown"} {
		if !strings.Contains(doc.Document, want) {
			t.Errorf("resume without artifacts missing %q:\n%s", want, doc.Document)
		}
	}

	files.files["raiz/proof/0001-sola.txt"] = "# tree not-a-hash\n"
	unreadable := resume.Run(resume.Options{Dir: "raiz", Store: "store", Version: ""}, files, false)
	if unreadable.Code != resume.CodeOK {
		t.Fatalf("resume with unreadable proof = %+v", unreadable)
	}
	if !strings.Contains(unreadable.Document, "proof: unreadable") ||
		!strings.Contains(unreadable.Document, "verdict: unknown: proof tree unreadable") ||
		!strings.Contains(unreadable.Document, "verification: unknown: proof tree unreadable") {
		t.Errorf("unreadable proof did not name the unknown verdict state:\n%s", unreadable.Document)
	}
}
