// Package tasks finds and reads the task documents of a project: one file per
// feature under odd/tasks, named NNNN-<slug>.md.
//
// The verbs `ask`, `level` and `summary` all need the same answer to "which
// feature are we talking about?", so the answer lives here once instead of
// three times. It is pure orchestration over a small disk port: no os, no
// adapters.
package tasks

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// Dir is where task documents live, relative to the project root.
const Dir = "odd/tasks"

// Document is one task document on disk: the file, its number, its slug, the
// bytes as written and the parsed content.
type Document struct {
	Path   string
	Rel    string
	Number int
	Slug   string
	Raw    string
	Doc    taskdoc.TaskDoc
}

// Files is the disk port this package needs: enough to find and read a task
// document. Every Files adapter that can read a project satisfies it.
type Files interface {
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
}

// All returns every task document, sorted by number, so callers can report them
// in the order the human opened them.
func All(files Files, dir string) ([]Document, error) {
	names, err := files.List(filepath.Join(dir, Dir))
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %w", Dir, err)
	}

	docs := make([]Document, 0, len(names))
	for _, name := range names {
		number, slug, ok := parseName(name)
		if !ok {
			continue
		}

		rel := Dir + "/" + name
		path := filepath.Join(dir, Dir, name)
		data, err := files.Read(path)
		if err != nil {
			return nil, fmt.Errorf("could not read %s: %w", rel, err)
		}

		raw := string(data)
		docs = append(docs, Document{
			Path:   path,
			Rel:    rel,
			Number: number,
			Slug:   slug,
			Raw:    raw,
			Doc:    taskdoc.Parse(raw),
		})
	}

	slices.SortFunc(docs, func(a, b Document) int {
		if a.Number != b.Number {
			return a.Number - b.Number
		}
		return strings.Compare(a.Slug, b.Slug)
	})
	return docs, nil
}

// Skipped returns the documents in the task folder that odachi does not read:
// the ones whose name is not NNNN-<slug>.md. A project that keeps another shape
// - ODD names a feature without a number - hears the truth here instead of
// wondering why summary counts one.
func Skipped(files Files, dir string) ([]string, error) {
	names, err := files.List(filepath.Join(dir, Dir))
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %w", Dir, err)
	}

	var skipped []string
	for _, name := range names {
		if !strings.HasSuffix(strings.ToLower(name), ".md") {
			continue
		}
		if _, _, ok := parseName(name); !ok {
			skipped = append(skipped, name)
		}
	}
	slices.Sort(skipped)
	return skipped, nil
}

// Split separates the documents odachi does not read into the ones that carry a
// plan's shape and the ones that are prose, reading each file once. It is what the
// doctor asks: only the first kind is a loss, and both are named.
func Split(files Files, dir string) (planned, prose []string, err error) {
	skipped, err := Skipped(files, dir)
	if err != nil {
		return nil, nil, err
	}

	for _, name := range skipped {
		data, err := files.Read(filepath.Join(dir, Dir, name))
		if err != nil {
			return nil, nil, fmt.Errorf("could not read %s/%s: %w", Dir, name, err)
		}
		if LooksLikeAPlan(string(data)) {
			planned = append(planned, name)
			continue
		}
		prose = append(prose, name)
	}
	return planned, prose, nil
}

// ProseLine names the documents that carry no plan shape, in the one sentence a
// check has room for: they are skipped and nothing is lost, which is why they are
// named without a warning around them.
func ProseLine(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return fmt.Sprintf("%d document(s) in %s carry no plan shape, so nothing is ignored: %s",
		len(names), Dir, fewNames(names))
}

// LooksLikeAPlan says this text carries the shape a task document has: a base
// commit, a requirement, a step or a history line. A name odachi cannot read plus
// one of those is a feature that would be silently ignored; a name it cannot read
// and none of them is prose.
func LooksLikeAPlan(text string) bool {
	doc := taskdoc.Parse(text)
	return doc.Base != "" || len(doc.Requirements) > 0 || len(doc.Steps) > 0 || len(doc.History) > 0
}

// SkippedLine is the one sentence that names the documents odachi does not read,
// or "" when the folder holds none: the tool says what it skips instead of
// letting a project wonder why summary counts one.
func SkippedLine(skipped []string) string {
	if len(skipped) == 0 {
		return ""
	}
	return fmt.Sprintf("%d document(s) in %s are not features odachi reads: %s (the name is not NNNN-slug.md)",
		len(skipped), Dir, fewNames(skipped))
}

// fewNames lists the first three names and counts the rest, so a folder with
// forty foreign documents still prints one line.
func fewNames(names []string) string {
	const limit = 3
	if len(names) <= limit {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:limit], ", ") + fmt.Sprintf(" and %d more", len(names)-limit)
}

// Current returns the highest-numbered task document: the feature the human is
// working on now. A project with no feature yet is an error a human can read,
// and it names the command that creates the first one.
func Current(files Files, dir string) (Document, error) {
	docs, err := All(files, dir)
	if err != nil {
		return Document{}, err
	}
	if len(docs) == 0 {
		return Document{}, fmt.Errorf("there is no task doc in %s yet; run odachi start to create the first one", Dir)
	}
	return docs[len(docs)-1], nil
}

// Feature returns the feature with this number, or the current one when the
// number is zero. A number the project does not have is an error that names the
// features it does: a selector that answers nothing leaves the human guessing
// which numbers exist, and the highest is not an answer to "give me 0001".
func Feature(files Files, dir string, number int) (Document, error) {
	if number == 0 {
		return Current(files, dir)
	}

	docs, err := All(files, dir)
	if err != nil {
		return Document{}, err
	}
	for _, doc := range docs {
		if doc.Number == number {
			return doc, nil
		}
	}
	if len(docs) == 0 {
		return Document{}, fmt.Errorf("there is no task doc in %s yet; run odachi start to create the first one", Dir)
	}

	return Document{}, fmt.Errorf("%s", NotFound(docs, number))
}

// NotFound is the sentence for a number the project does not have: a selector
// that answers nothing leaves the human guessing which numbers exist, and the
// highest is not an answer to "give me 0001".
func NotFound(docs []Document, number int) string {
	names := make([]string, 0, len(docs))
	for _, doc := range docs {
		names = append(names, fmt.Sprintf("%04d-%s", doc.Number, doc.Slug))
	}
	return fmt.Sprintf("there is no feature %04d in %s; the ones odachi reads are %s", number, Dir, fewNames(names))
}

// commitAbbrev is the shortest hexadecimal abbreviation this package accepts as
// a commit: git's own default, long enough that two trees rarely share it. A
// task document records the short hash git printed when its feature started.
const commitAbbrev = 7

// defaultBase is the ref a run names when the human names none, and emptyTree is
// git's hash of the empty tree: the base of a project with no commit yet. Neither
// is a commit a document records, so neither may move the vision.
const (
	defaultBase = "HEAD"
	emptyTree   = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
)

// AtBase returns the document whose recorded Base is the commit this run names,
// or nil when none records it. An exact record wins. A document may keep the
// short hash git printed while the run names the full one, or the other way
// round, so a unique hexadecimal abbreviation of at least seven characters
// matches in either direction. An ambiguous prefix is a guess between two
// features, a shorter one is not a commit, and an empty, default or unknown base
// names no document: each answers nil, and the caller keeps the newest document
// it already had.
func AtBase(docs []Document, base string) *Document {
	base = strings.TrimSpace(base)
	if base == "" || base == defaultBase || base == emptyTree {
		return nil
	}

	var exact, abbreviated *Document
	abbreviatedCount := 0
	for i := range docs {
		recorded := strings.TrimSpace(docs[i].Doc.Base)
		switch {
		case recorded == base:
			exact = &docs[i]
		case sameCommitPrefix(recorded, base):
			abbreviatedCount++
			abbreviated = &docs[i]
		}
	}
	if exact != nil {
		return exact
	}
	if abbreviatedCount == 1 {
		return abbreviated
	}
	return nil
}

// sameCommitPrefix reports whether one side is a hexadecimal abbreviation of the
// other, in either direction. Abbreviations shorter than git's default are not
// compared: a few characters are a guess.
func sameCommitPrefix(a, b string) bool {
	if a == "" || b == "" || a == b {
		return false
	}
	short, long := a, b
	if len(short) > len(long) {
		short, long = long, short
	}
	if len(short) < commitAbbrev || len(short) == len(long) {
		return false
	}
	if !isHex(short) || !isHex(long) {
		return false
	}
	return strings.HasPrefix(long, short)
}

// isHex reports whether every character of s is a hexadecimal digit.
func isHex(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'f':
		case r >= 'A' && r <= 'F':
		default:
			return false
		}
	}
	return true
}

// Totals is the one line that counts the project: how many features, how many
// steps are done of how many, and how many questions wait for an answer. It is
// rendered here because `summary` prints it and `doctor` compares it with the
// line a handover cites: two renderers would be two spellings, and the second
// would warn about a file that is right (0298).
func Totals(docs []Document) string {
	done, steps, open := 0, 0, 0
	for _, doc := range docs {
		d, s := doc.Doc.Progress()
		done += d
		steps += s
		open += len(doc.Doc.OpenQuestions())
	}
	return fmt.Sprintf("total: %s · %s done of %d · %s",
		Plural(len(docs), "feature", "features"),
		Plural(done, "step", "steps"), steps,
		Plural(open, "open question", "open questions"))
}

// Plural renders "1 open question" and "2 open questions": one spelling of the
// rule, so a report and a check cannot count the same way differently.
func Plural(n int, singular, many string) string {
	if n == 1 {
		return "1 " + singular
	}
	return fmt.Sprintf("%d %s", n, many)
}

// parseName reads NNNN-<slug>.md. Anything else in the directory — a backup, a
// note, a document the human named by hand — is housekeeping, not a feature.
func parseName(name string) (number int, slug string, ok bool) {
	if !strings.HasSuffix(name, ".md") {
		return 0, "", false
	}
	base := strings.TrimSuffix(name, ".md")

	prefix, rest, found := strings.Cut(base, "-")
	if !found || len(prefix) != 4 {
		return 0, "", false
	}
	number, err := strconv.Atoi(prefix)
	if err != nil || number <= 0 {
		return 0, "", false
	}
	slug = strings.TrimSpace(rest)
	if slug == "" {
		return 0, "", false
	}
	return number, slug, true
}
