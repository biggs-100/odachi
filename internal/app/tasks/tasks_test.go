package tasks_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// fakeFiles is the disk in memory: it lists directories and reads files, which
// is all this package needs.
type fakeFiles struct{ files map[string][]byte }

func newFakeFiles(seed map[string]string) *fakeFiles {
	f := &fakeFiles{files: map[string][]byte{}}
	for path, content := range seed {
		f.files[path] = []byte(content)
	}
	return f
}

func (f *fakeFiles) List(dir string) ([]string, error) {
	var names []string
	for path := range f.files {
		if filepath.Dir(path) == dir {
			names = append(names, filepath.Base(path))
		}
	}
	slices.Sort(names)
	return names, nil
}

func (f *fakeFiles) Read(path string) ([]byte, error) {
	data, ok := f.files[path]
	if !ok {
		return nil, fmt.Errorf("missing file: %s", path)
	}
	return data, nil
}

// doc renders a minimal canonical task document for the given outcome.
func doc(title, outcome string) string {
	return "# " + title + "\n\n## Requisitos (textual, del usuario)\nR1 · \"" + outcome + "\"\n\n## Historial\nL1 · \"" + outcome + "\"\n"
}

// TestCurrentIsTheHighestNumber: there is one task document in play, always the
// last feature the human opened.
// TestSkippedNamesTheDocumentsOdachiDoesNotRead: the folder may hold another
// shape - ODD names a feature without a number - and the tool says which files
// it cannot read instead of dropping them silently.
func TestSkippedNamesTheDocumentsOdachiDoesNotRead(t *testing.T) {
	files := newFakeFiles(map[string]string{
		filepath.Join("raiz", "odd", "tasks", "0007-turnos.md"):        "",
		filepath.Join("raiz", "odd", "tasks", "qonta-einvoicing.md"):   "",
		filepath.Join("raiz", "odd", "tasks", "qonta-pos.md.bak-2026"): "",
		filepath.Join("raiz", "odd", "tasks", "notas.txt"):             "",
	})

	skipped, err := tasks.Skipped(files, "raiz")
	if err != nil {
		t.Fatalf("Skipped: %v", err)
	}
	if !slices.Equal(skipped, []string{"qonta-einvoicing.md"}) {
		t.Errorf("Skipped = %v, want only the .md that is not numbered", skipped)
	}
	if line := tasks.SkippedLine(skipped); !strings.Contains(line, "qonta-einvoicing.md") || !strings.Contains(line, "1 document") {
		t.Errorf("SkippedLine = %q, want the count and the name", line)
	}
	if line := tasks.SkippedLine(nil); line != "" {
		t.Errorf("SkippedLine(nil) = %q, want silence", line)
	}
}

func TestCurrentIsTheHighestNumber(t *testing.T) {
	files := newFakeFiles(map[string]string{
		filepath.Join("raiz", "odd", "tasks", "0001-reservar-turnos.md"): doc("reservar-turnos", "reservar turnos"),
		filepath.Join("raiz", "odd", "tasks", "0002-facturar-obras.md"):  doc("facturar-obras", "facturar a las obras sociales"),
		filepath.Join("raiz", "odd", "tasks", "0007-cobrar-senas.md"):    doc("cobrar-senas", "cobrar señas"),
		// Housekeeping that must never be mistaken for a feature.
		filepath.Join("raiz", "odd", "tasks", "0008-viejo.md.bak-1a2b3c4d"): "respaldo",
		filepath.Join("raiz", "odd", "tasks", "notas.md"):                   "una nota suelta",
	})

	current, err := tasks.Current(files, "raiz")
	if err != nil {
		t.Fatalf("Current: %v", err)
	}

	if current.Number != 7 {
		t.Errorf("Number = %d, want 7", current.Number)
	}
	if current.Slug != "cobrar-senas" {
		t.Errorf("Slug = %q, want cobrar-senas", current.Slug)
	}
	if current.Rel != "odd/tasks/0007-cobrar-senas.md" {
		t.Errorf("Rel = %q, want odd/tasks/0007-cobrar-senas.md", current.Rel)
	}
	if current.Doc.Requirements[0].Text != "cobrar señas" {
		t.Errorf("the document was not parsed: %+v", current.Doc)
	}
	if !strings.HasSuffix(filepath.ToSlash(current.Path), "odd/tasks/0007-cobrar-senas.md") {
		t.Errorf("Path = %q, want the file on disk", current.Path)
	}
}

// TestCurrentWithoutADocumentNamesStart: a project with no feature yet is not a
// crash, and the message names the command that creates one.
func TestCurrentWithoutADocumentNamesStart(t *testing.T) {
	_, err := tasks.Current(newFakeFiles(nil), "raiz")
	if err == nil {
		t.Fatal("Current on an empty project = nil error, want one")
	}
	if !strings.Contains(err.Error(), "odachi start") {
		t.Errorf("error %q does not name odachi start", err)
	}
	if !strings.Contains(err.Error(), "odd/tasks") {
		t.Errorf("error %q does not name the directory it looked in", err)
	}
	if strings.Contains(err.Error(), "\n") {
		t.Errorf("error must be one line: %q", err)
	}
}

// TestAllIsSortedByNumber: summary reports every feature in the order the human
// opened them.
func TestAllIsSortedByNumber(t *testing.T) {
	files := newFakeFiles(map[string]string{
		filepath.Join("raiz", "odd", "tasks", "0002-facturar-obras.md"):  doc("facturar-obras", "facturar"),
		filepath.Join("raiz", "odd", "tasks", "0001-reservar-turnos.md"): doc("reservar-turnos", "reservar"),
		filepath.Join("raiz", "odd", "tasks", "0010-cobrar-senas.md"):    doc("cobrar-senas", "cobrar"),
	})

	all, err := tasks.All(files, "raiz")
	if err != nil {
		t.Fatalf("All: %v", err)
	}

	got := make([]int, 0, len(all))
	for _, d := range all {
		got = append(got, d.Number)
	}
	if want := []int{1, 2, 10}; !slices.Equal(got, want) {
		t.Fatalf("numbers = %v, want %v", got, want)
	}
}

// TestAllOnAnEmptyProjectIsEmpty: no feature is not a failure to report, it is
// a fact the caller narrates.
func TestAllOnAnEmptyProjectIsEmpty(t *testing.T) {
	all, err := tasks.All(newFakeFiles(nil), "raiz")
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(all) != 0 {
		t.Errorf("All = %+v, want nothing", all)
	}
}

// TestTheLongListCountsTheRest: a folder with more foreign documents than the
// line can hold still prints one line. The first three are named, the rest are
// counted; an off-by-one here would misname the documents of doctor, start and
// summary with every test green.
func TestTheLongListCountsTheRest(t *testing.T) {
	line := tasks.SkippedLine([]string{"a.md", "b.md", "c.md", "d.md", "e.md"})

	if !strings.Contains(line, "a.md, b.md, c.md and 2 more") {
		t.Errorf("SkippedLine = %q, want the first three and the rest counted", line)
	}
	if strings.Contains(line, "d.md") || strings.Contains(line, "e.md") {
		t.Errorf("SkippedLine = %q, want the tail counted, not listed", line)
	}

	// The limit itself is silent: three names are three names, not "and 0 more".
	exact := tasks.SkippedLine([]string{"a.md", "b.md", "c.md"})
	if strings.Contains(exact, "more") {
		t.Errorf("SkippedLine = %q, want no remainder when the list fits", exact)
	}
}

// TestFeatureSelectsByNumber: a project may hold more than one feature, and the
// verbs that read or write one can be told which. Zero keeps today's answer -the
// highest- and a number the project does not have names the ones it does.
func TestFeatureSelectsByNumber(t *testing.T) {
	files := newFakeFiles(map[string]string{
		filepath.Join("raiz", "odd", "tasks", "0001-turnos.md"): "# turnos\n",
		filepath.Join("raiz", "odd", "tasks", "0002-otro.md"):   "# otro\n",
		filepath.Join("raiz", "odd", "tasks", "qonta-notas.md"): "# notas\n",
	})

	first, err := tasks.Feature(files, "raiz", 1)
	if err != nil {
		t.Fatalf("Feature(1): %v", err)
	}
	if first.Number != 1 || first.Slug != "turnos" {
		t.Errorf("Feature(1) = %04d-%s, want 0001-turnos", first.Number, first.Slug)
	}

	current, err := tasks.Feature(files, "raiz", 0)
	if err != nil {
		t.Fatalf("Feature(0): %v", err)
	}
	if current.Number != 2 {
		t.Errorf("Feature(0) = %04d, want the highest, 0002", current.Number)
	}

	_, err = tasks.Feature(files, "raiz", 9)
	if err == nil {
		t.Fatal("Feature(9) = nil error, want the numbers that exist")
	}
	for _, want := range []string{"0009", "0001-turnos", "0002-otro"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err.Error(), want)
		}
	}
	if strings.Contains(err.Error(), "qonta-notas") {
		t.Errorf("error %q names a document odachi does not read", err.Error())
	}

	// A negative number is unknown, not a way to ask for the default.
	if _, err := tasks.Feature(files, "raiz", -1); err == nil || !strings.Contains(err.Error(), "0001-turnos") {
		t.Errorf("Feature(-1) = %v, want the numbers that exist", err)
	}
}

// atBaseFull is a real-looking commit: a document may record the short hash git
// printed when its feature started while a run names the full one, or the other
// way round.
const atBaseFull = "4c731875f8d24af429d3d0fc7991d42b234a995d"

// docAtBase is a task document whose only interesting fact is the base it
// records, which is the question AtBase answers.
func docAtBase(title, base string) tasks.Document {
	return tasks.Document{Doc: taskdoc.TaskDoc{Title: title, Base: base}}
}

// TestAtBaseExactMatchWins: the document whose recorded Base is the commit the
// run names is the one to judge, even when another document abbreviates it.
func TestAtBaseExactMatchWins(t *testing.T) {
	docs := []tasks.Document{
		docAtBase("abbreviated", atBaseFull[:7]),
		docAtBase("exact", atBaseFull),
	}

	got := tasks.AtBase(docs, atBaseFull)
	if got == nil || got.Doc.Title != "exact" {
		t.Fatalf("AtBase = %+v, want the exact document", got)
	}
}

// TestAtBaseUniquePrefixMatchesEitherDirection: an abbreviation is the same
// commit only while no other document could claim it, and either side may be
// the short spelling.
func TestAtBaseUniquePrefixMatchesEitherDirection(t *testing.T) {
	cases := []struct {
		name     string
		recorded string
		base     string
	}{
		{name: "the document keeps the short hash", recorded: atBaseFull[:7], base: atBaseFull},
		{name: "the run names the short hash", recorded: atBaseFull, base: atBaseFull[:7]},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			docs := []tasks.Document{docAtBase("only", tc.recorded)}

			got := tasks.AtBase(docs, tc.base)
			if got == nil || got.Doc.Title != "only" {
				t.Fatalf("AtBase = %+v, want the unique prefix match", got)
			}
		})
	}
}

// TestAtBaseAmbiguousPrefixIsAGuess: two documents claim the same prefix, so the
// answer is nil and the caller keeps the newest document it already had.
func TestAtBaseAmbiguousPrefixIsAGuess(t *testing.T) {
	docs := []tasks.Document{
		docAtBase("first", "abc1234aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
		docAtBase("second", "abc1234bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"),
	}

	if got := tasks.AtBase(docs, "abc1234"); got != nil {
		t.Fatalf("AtBase = %+v, want nil for an ambiguous prefix", got)
	}
}

// TestAtBaseShortPrefixIsNotACommit: fewer than git's seven characters is not an
// abbreviation a run may act on.
func TestAtBaseShortPrefixIsNotACommit(t *testing.T) {
	docs := []tasks.Document{docAtBase("only", "abc1234"+strings.Repeat("d", 33))}

	if got := tasks.AtBase(docs, "abc123"); got != nil {
		t.Fatalf("AtBase = %+v, want nil for a prefix shorter than seven", got)
	}
}

// TestAtBaseDefaultAndEmptyNameNoDocument: HEAD is a ref and "" is no base; a
// document records a commit, so neither moves the vision away from the newest.
func TestAtBaseDefaultAndEmptyNameNoDocument(t *testing.T) {
	docs := []tasks.Document{
		docAtBase("head", "HEAD"),
		docAtBase("empty", ""),
	}

	for _, base := range []string{"", "HEAD"} {
		if got := tasks.AtBase(docs, base); got != nil {
			t.Errorf("AtBase(%q) = %+v, want nil", base, got)
		}
	}
}

// TestTotalsIsTheOneLine: `summary` prints this line and `doctor` compares it
// with the one docs/next-session.md cites. Two renderers would be two spellings,
// and the comparison would fail on a file that is right.
//
// The step count is a plural like any other: "1 step done of 1" and "3 steps done
// of 3". The old spelling was kept when 0298 moved the renderer because a wording
// change lands with its own reason, and 0305 is that reason.
//
// What this does not prove: that the note quotes it. The check does that, and a
// total nobody copies is a line in a report.
func TestTotalsIsTheOneLine(t *testing.T) {
	cases := []struct {
		name string
		docs []tasks.Document
		want string
	}{
		{
			name: "one feature says the singulars",
			docs: []tasks.Document{{Doc: taskdoc.TaskDoc{
				Steps:   []taskdoc.Step{{ID: "T1", Done: true}},
				History: []string{`L1 · PREGUNTA P1 · "¿se puede cancelar?"`},
			}}},
			want: "total: 1 feature · 1 step done of 1 · 1 open question",
		},
		{
			name: "several features say the plurals",
			docs: []tasks.Document{
				{Doc: taskdoc.TaskDoc{
					Steps:   []taskdoc.Step{{ID: "T1", Done: true}, {ID: "T2"}},
					History: []string{`L1 · PREGUNTA P1 · "¿y esto?"`},
				}},
				{Doc: taskdoc.TaskDoc{Steps: []taskdoc.Step{{ID: "T1"}}}},
			},
			want: "total: 2 features · 1 step done of 3 · 1 open question",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tasks.Totals(tc.docs); got != tc.want {
				t.Errorf("Totals = %q, want %q", got, tc.want)
			}
		})
	}
}
