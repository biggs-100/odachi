// Package resume renders the truthful next-session note from artifacts already
// sealed in the clone: the newest task doc, proof, verdict, verification, open
// questions and installed version. It never keeps a parallel memory.
package resume

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/proof"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/verify"
)

const (
	CodeOK      = 0
	CodeBlocked = 1
	// File is the convention name `resume --write` writes.
	File = "docs/next-session.md"
)

// Reader is what Build needs: read artifacts from disk.
type Reader interface {
	Exists(path string) (bool, error)
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
}

// Files is the disk port: read artifacts, back up an existing note, write it.
type Files interface {
	Reader
	Backup(path string) (string, error)
	Write(path string, data []byte) error
}

// Options is one resume invocation.
type Options struct {
	Dir     string
	Store   string
	Version string
}

// Snapshot is every fact the next-session note states. Missing artifacts are
// "none"; unreadable ones are "unreadable" so the note never invents a value.
type Snapshot struct {
	Feature      string
	Task         string
	Steps        string
	Open         int
	Questions    []string
	Proof        string
	Verdict      string
	Verification string
	Installed    string
	Totals       string
}

// Result is what the CLI prints or writes.
type Result struct {
	Code     int
	Message  string
	Lines    []string
	Document string
	Snapshot Snapshot
	Files    []string
}

// Build reads the real artifacts and returns the snapshot + rendered document.
func Build(opts Options, files Reader) (Snapshot, string, error) {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	docs, err := tasks.All(files, opts.Dir)
	if err != nil {
		return Snapshot{}, "", err
	}
	snap := Snapshot{
		Feature: "none", Task: "none", Steps: "0 of 0 done",
		Proof: "none", Verdict: "none", Verification: "none",
		Installed: "odachi " + strings.TrimSpace(opts.Version), Totals: tasks.Totals(docs),
	}
	if strings.TrimSpace(snap.Installed) == "odachi" {
		snap.Installed = "odachi unknown"
	}
	if len(docs) == 0 {
		return snap, Render(snap), nil
	}
	doc := docs[len(docs)-1]
	done, total := doc.Doc.Progress()
	snap.Feature = fmt.Sprintf("%04d · %s", doc.Number, doc.Slug)
	snap.Task = doc.Rel
	snap.Steps = fmt.Sprintf("%d of %d done", done, total)
	for _, q := range doc.Doc.OpenQuestions() {
		snap.Open++
		snap.Questions = append(snap.Questions, q.ID+` · "`+q.Text+`"`)
	}
	proofPath := filepath.Join(opts.Dir, "proof", proofFile(doc))
	tree := ""
	exists, existsErr := files.Exists(proofPath)
	if existsErr != nil {
		snap.Proof = "unreadable"
	} else if exists {
		data, err := files.Read(proofPath)
		if err != nil {
			snap.Proof = "unreadable"
		} else {
			parsed, parseErr := proof.Parse(string(data))
			if parseErr != nil || strings.TrimSpace(parsed.Tree) == "" {
				snap.Proof = "unreadable"
			} else {
				tree = strings.TrimSpace(parsed.Tree)
				snap.Proof = "tree " + tree
			}
		}
	}
	if tree != "" && opts.Store != "" {
		snap.Verdict = readVerdict(files, opts.Store, tree)
		snap.Verification = readVerification(files, opts.Store, tree)
	} else if snap.Proof == "unreadable" {
		// The tree is unknown, so verdict and verification cannot be called
		// absent: their artifacts may exist for a tree nobody can name.
		snap.Verdict = "unknown: proof tree unreadable"
		snap.Verification = "unknown: proof tree unreadable"
	}
	return snap, Render(snap), nil
}

func proofFile(doc tasks.Document) string {
	if doc.Number == 0 {
		return "change-" + doc.Slug + ".txt"
	}
	return fmt.Sprintf("%04d-%s.txt", doc.Number, doc.Slug)
}

func readVerdict(files Reader, root, tree string) string {
	rel, err := domainreview.Path(tree)
	if err != nil {
		return "unreadable"
	}
	path := filepath.Join(root, filepath.FromSlash(rel))
	exists, err := files.Exists(path)
	if err != nil {
		return "unreadable"
	}
	if !exists {
		return "none"
	}
	data, err := files.Read(path)
	if err != nil {
		return "unreadable"
	}
	verdict, err := domainreview.Parse(data)
	if err != nil {
		return "unreadable"
	}
	return fmt.Sprintf("%s for tree %s", verdict.Verdict, tree)
}

func readVerification(files Reader, root, tree string) string {
	rel, err := verify.Path(tree)
	if err != nil {
		return "unreadable"
	}
	path := filepath.Join(root, filepath.FromSlash(rel))
	exists, err := files.Exists(path)
	if err != nil {
		return "unreadable"
	}
	if !exists {
		return "none"
	}
	data, err := files.Read(path)
	if err != nil {
		return "unreadable"
	}
	record, err := verify.Parse(data)
	if err != nil {
		return "unreadable"
	}
	return fmt.Sprintf("%s for tree %s", record.Verdict, tree)
}

// Render writes the deterministic next-session document.
func Render(snap Snapshot) string {
	var b strings.Builder
	b.WriteString("# Next session\n\n")
	b.WriteString("feature: " + snap.Feature + "\n")
	b.WriteString("task: " + snap.Task + "\n")
	b.WriteString("steps: " + snap.Steps + "\n")
	fmt.Fprintf(&b, "open questions: %d\n", snap.Open)
	for _, q := range snap.Questions {
		b.WriteString("question: " + q + "\n")
	}
	b.WriteString("proof: " + snap.Proof + "\n")
	b.WriteString("verdict: " + snap.Verdict + "\n")
	b.WriteString("verification: " + snap.Verification + "\n")
	b.WriteString("installed: " + snap.Installed + "\n\n")
	b.WriteString(snap.Totals + "\n")
	return b.String()
}

// Run prints the document, and with write stores it under File using the
// existing backup edge before replacing an older note.
func Run(opts Options, files Files, write bool) Result {
	snap, document, err := Build(opts, files)
	if err != nil {
		return Result{Code: CodeBlocked, Message: err.Error(), Lines: []string{err.Error()}}
	}
	result := Result{Code: CodeOK, Message: "next session", Document: document, Snapshot: snap}
	if !write {
		result.Message = "the next-session document was printed"
		result.Lines = strings.Split(strings.TrimRight(document, "\n"), "\n")
		return result
	}
	path := filepath.Join(opts.Dir, filepath.FromSlash(File))
	exists, err := files.Exists(path)
	if err != nil {
		return Result{Code: CodeBlocked, Message: "could not check " + File + ": " + err.Error()}
	}
	if exists {
		if _, err := files.Backup(path); err != nil {
			return Result{Code: CodeBlocked, Message: "could not back up " + File + ": " + err.Error()}
		}
	}
	if err := files.Write(path, []byte(document)); err != nil {
		return Result{Code: CodeBlocked, Message: "could not write " + File + ": " + err.Error()}
	}
	result.Message = "wrote " + File
	result.Files = []string{File}
	result.Lines = []string{"wrote " + File, "backup: " + backupNote(exists)}
	return result
}

func backupNote(exists bool) string {
	if exists {
		return "previous bytes saved by the store backup"
	}
	return "there was no previous file"
}

// ParseMarkers reads the marker lines of a rendered next-session note.
func ParseMarkers(content string) map[string]string {
	markers := map[string]string{}
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		for _, key := range []string{"feature", "task", "steps", "open questions", "proof", "verdict", "verification", "installed", "total"} {
			if strings.HasPrefix(trimmed, key+": ") {
				if _, seen := markers[key]; !seen {
					markers[key] = strings.TrimSpace(strings.TrimPrefix(trimmed, key+": "))
				}
				break
			}
		}
	}
	return markers
}

// Stale lists the fields where content disagrees with the current snapshot. A
// legacy note with no new markers returns nil: the old doctor check governs it.
func Stale(content string, snap Snapshot) []string {
	markers := ParseMarkers(content)
	if _, ok := markers["proof"]; !ok {
		if _, ok := markers["installed"]; !ok {
			return nil
		}
	}
	expected := map[string]string{
		"feature": snap.Feature, "proof": snap.Proof, "verdict": snap.Verdict,
		"verification": snap.Verification, "installed": snap.Installed,
		"total": strings.TrimSpace(strings.TrimPrefix(snap.Totals, "total:")),
	}
	var stale []string
	for _, key := range []string{"feature", "proof", "verdict", "verification", "installed", "total"} {
		if got, ok := markers[key]; ok && got != expected[key] {
			stale = append(stale, fmt.Sprintf("%s says %q and the tool counts %q", key, got, expected[key]))
		} else if !ok {
			stale = append(stale, fmt.Sprintf("%s is missing; the tool expects %q", key, expected[key]))
		}
	}
	return stale
}
