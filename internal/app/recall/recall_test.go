package recall_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/recall"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

const dir = "/proyecto"

type fakeFiles struct {
	files       map[string][]byte
	readErr     error
	readErrPath string
	existsErr   error
	listErr     error
	isDirErr    error
}

func newFakeFiles(seed map[string]string) *fakeFiles {
	f := &fakeFiles{files: map[string][]byte{}}
	for path, content := range seed {
		f.files[path] = []byte(content)
	}
	return f
}

func projectPath(rel string) string { return filepath.Join(dir, filepath.FromSlash(rel)) }

func (f *fakeFiles) List(target string) ([]string, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	seen := map[string]bool{}
	for path := range f.files {
		rel, err := filepath.Rel(target, path)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) == 0 || parts[0] == "." {
			continue
		}
		seen[parts[0]] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

func (f *fakeFiles) Read(path string) ([]byte, error) {
	if f.readErr != nil && (f.readErrPath == "" || path == f.readErrPath) {
		return nil, f.readErr
	}
	data, ok := f.files[path]
	if !ok {
		return nil, errors.New("missing file: " + path)
	}
	return data, nil
}

func (f *fakeFiles) Exists(path string) (bool, error) {
	if f.existsErr != nil {
		return false, f.existsErr
	}
	_, ok := f.files[path]
	return ok, nil
}

func (f *fakeFiles) IsDir(path string) (bool, error) {
	if f.isDirErr != nil {
		return false, f.isDirErr
	}
	prefix := path + string(filepath.Separator)
	for file := range f.files {
		if filepath.Dir(file) == path || strings.HasPrefix(file, prefix) {
			return true, nil
		}
	}
	return false, nil
}

func featureDoc(done, total int) string {
	doc := taskdoc.TaskDoc{
		Title:        "reserva",
		Requirements: []taskdoc.Requirement{{ID: "R1", Text: "reservar turnos"}},
		DoneWhen:     []string{"reservo un turno"},
		History:      []string{`L1 · "reservar turnos"`},
	}
	for i := 1; i <= total; i++ {
		doc.Steps = append(doc.Steps, taskdoc.Step{
			ID:     fmt.Sprintf("T%d", i),
			Text:   fmt.Sprintf("paso %d", i),
			Done:   i <= done,
			Commit: "4a1c9f",
		})
	}
	return doc.Render()
}

func projectFiles() *fakeFiles {
	return newFakeFiles(map[string]string{
		projectPath("odd/tasks/0007-reserva.md"): featureDoc(1, 2),
		projectPath("brief.md"):                  "# proyecto\n\n## 0006 · viejo\n\n## What must exist\n- older vision\n\n## 0007 · reserva\n\n## What must exist\n- reservar turnos\n- cancelar turnos\n\n## Done when\n- reservo un turno\n",
		projectPath("CHANGELOG.md"):              "# Changelog\n\n## v0.0.9 - 2026-01-02\n\n- newest work\n\n## v0.0.8 - 2026-01-01\n\n- older release\n",
		projectPath("proof/0007-reserva.txt"):    "# tree abc123\n# command go test ./...\n# output\nok\n",
	})
}

func TestRecallCardCarriesCurrentBriefChangelogAndResumeFacts(t *testing.T) {
	t.Parallel()
	res := recall.Run(recall.Options{Dir: dir, Version: "0.88.4"}, projectFiles())

	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	card := res.Card
	for _, want := range []string{
		"feature: 0007 · reserva",
		"task: odd/tasks/0007-reserva.md",
		"steps: 1 of 2 done · 0 open questions",
		"next: T2 · paso 2",
		"## brief",
		"reservar turnos",
		"## changelog",
		"newest work",
		"proof: tree abc123",
		"verdict: none",
		"installed: odachi 0.88.4",
	} {
		if !strings.Contains(card, want) {
			t.Errorf("card lacks %q:\n%s", want, card)
		}
	}
	for _, old := range []string{"older vision", "older release"} {
		if strings.Contains(card, old) {
			t.Errorf("card leaked older memory %q:\n%s", old, card)
		}
	}
	if len(res.Card) > recall.MaxCardBytes {
		t.Errorf("card is %d bytes, want <= %d", len(res.Card), recall.MaxCardBytes)
	}
}

func TestRecallCardClipsLargeSectionsToTheBudget(t *testing.T) {
	t.Parallel()
	files := newFakeFiles(map[string]string{
		projectPath("odd/tasks/0007-reserva.md"): featureDoc(0, 1),
		projectPath("brief.md"):                  "## 0007 · reserva\n\n## What must exist\n" + strings.Repeat("- brief line\n", 500),
		projectPath("CHANGELOG.md"):              "## v0.0.9 - 2026-01-02\n\n" + strings.Repeat("- changelog line\n", 500) + "\n",
	})
	res := recall.Run(recall.Options{Dir: dir}, files)

	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	if len(res.Card) > recall.MaxCardBytes {
		t.Errorf("card is %d bytes, want <= %d", len(res.Card), recall.MaxCardBytes)
	}
	if !strings.Contains(res.Card, "[clipped]") {
		t.Errorf("a large section was not marked clipped:\n%s", res.Card[:min(400, len(res.Card))])
	}
}

func TestRecallCardStillWorksWithoutChangelogOrProof(t *testing.T) {
	t.Parallel()
	files := newFakeFiles(map[string]string{
		projectPath("odd/tasks/0007-reserva.md"): featureDoc(0, 1),
		projectPath("brief.md"):                  "## 0007 · reserva\n\n## What must exist\n- reservar turnos\n",
	})
	res := recall.Run(recall.Options{Dir: dir}, files)
	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	for _, want := range []string{"reservar turnos", "changelog:", "proof: none"} {
		if !strings.Contains(res.Card, want) {
			t.Errorf("card lacks %q:\n%s", want, res.Card)
		}
	}
}

func TestRecallCardOnAProjectWithoutFeaturesSaysSo(t *testing.T) {
	t.Parallel()
	res := recall.Run(recall.Options{Dir: dir}, newFakeFiles(nil))
	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, want OK; message = %q", res.Code, res.Message)
	}
	if !strings.Contains(res.Message, "odachi start") {
		t.Errorf("message %q does not name odachi start", res.Message)
	}
}

func TestRecallCardListsMemoryNotes(t *testing.T) {
	t.Parallel()
	files := projectFiles()
	files.files[projectPath("odd/memory/next/todo.md")] = []byte("# Todo\n\nShip the bounded memory views.\n")
	files.files[projectPath("odd/memory/lesson/fact.md")] = []byte("## Fact\n\nShort notes beat long ones.\n")
	files.files[projectPath("odd/memory/README.md")] = []byte("# Memory\n\nHow to write notes.\n")

	res := recall.Run(recall.Options{Dir: dir}, files)
	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	for _, want := range []string{"## memory", "odd/memory/next/todo.md · Todo", "odd/memory/lesson/fact.md · Fact"} {
		if !strings.Contains(res.Card, want) {
			t.Errorf("card lacks memory note detail %q:\n%s", want, res.Card)
		}
	}
	if strings.Contains(res.Card, "· #") {
		t.Errorf("memory note titles kept their markdown marks:\n%s", res.Card)
	}
	if strings.Contains(res.Card, "odd/memory/README.md") {
		t.Errorf("card listed the memory README:\n%s", res.Card)
	}
	if len(res.Card) > recall.MaxCardBytes {
		t.Errorf("card is %d bytes, want <= %d", len(res.Card), recall.MaxCardBytes)
	}
}

func TestRecallCardRefusesAnUnreadableBrief(t *testing.T) {
	t.Parallel()
	files := projectFiles()
	files.readErr = errors.New("permission denied")
	files.readErrPath = projectPath("brief.md")
	res := recall.Run(recall.Options{Dir: dir}, files)
	if res.Code != recall.CodeBlocked {
		t.Fatalf("Code = %d, want blocked; message = %q", res.Code, res.Message)
	}
	if !strings.Contains(res.Message, "brief.md") || !strings.Contains(res.Message, "permission denied") {
		t.Errorf("message %q does not name the unreadable brief", res.Message)
	}
}

func TestRecallCardKeepsStateAndBudgetWhenEverySectionIsLarge(t *testing.T) {
	t.Parallel()
	files := projectFiles()
	files.files[projectPath("brief.md")] = []byte("## 0007 · reserva\n\n## What must exist\n" + strings.Repeat("- brief line\n", 400))
	files.files[projectPath("CHANGELOG.md")] = []byte("## v0.0.9 - 2026-01-02\n\n" + strings.Repeat("- changelog line\n", 400))
	for i := 0; i < 8; i++ {
		name := fmt.Sprintf("note-%02d.md", i)
		files.files[projectPath("odd/memory/lesson/"+name)] = []byte("# " + strings.Repeat("long memory title ", 8) + "\n\n" + strings.Repeat("memory line ", 30))
	}
	res := recall.Run(recall.Options{Dir: dir, Version: "0.88.4"}, files)
	if res.Code != recall.CodeOK {
		t.Fatalf("Code = %d, message = %q", res.Code, res.Message)
	}
	if len(res.Card) > recall.MaxCardBytes {
		t.Errorf("card is %d bytes, want <= %d", len(res.Card), recall.MaxCardBytes)
	}
	if len(res.Card) != recall.MaxCardBytes {
		t.Errorf("card is %d bytes, want the budget %d after the shrink loop", len(res.Card), recall.MaxCardBytes)
	}
	if !strings.Contains(res.Card, "[clipped]") {
		t.Errorf("the budget loop did not clip a section:\n%s", res.Card)
	}
	for _, want := range []string{"## state", "proof: tree abc123", "installed: odachi 0.88.4", "total:"} {
		if !strings.Contains(res.Card, want) {
			t.Errorf("large card lost state fact %q:\n%s", want, res.Card)
		}
	}
}
