// Package recall implements `odachi recall`: one bounded memory card derived
// from the artifacts already in the repository. It keeps no parallel memory;
// every section is a slice of brief.md, the newest CHANGELOG.md section, the
// current task document and the resume facts, clipped to a fixed byte budget.
package recall

import (
	"fmt"
	"strings"
	"unicode/utf8"

	appchangelog "github.com/biggs-100/odachi/internal/app/changelog"
	"github.com/biggs-100/odachi/internal/app/progress"
	"github.com/biggs-100/odachi/internal/app/resume"
	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// MaxCardBytes is the whole memory card budget: small enough to read in one
// screen without pulling the accumulated files into context.
const MaxCardBytes = 4096

const (
	maxBriefBytes     = 1800
	maxChangelogBytes = 1400
	maxMemoryBytes    = 600
	clipMarker        = "\n... [clipped]"
)

// Exit codes.
const (
	CodeOK      = 0
	CodeBlocked = 1
)

// Options is one `odachi recall` invocation.
type Options struct {
	Dir     string
	Store   string
	Version string
	// Query selects compact search hits instead of the card.
	Query string
	// Limit caps search hits; zero uses DefaultSearchLimit.
	Limit int
	// At is a path:line drill-down window inside the search surfaces.
	At string
}

// Files is the read-only disk port: enough to list task docs and memory notes
// and read the artifacts the card derives from.
type Files interface {
	Exists(path string) (bool, error)
	IsDir(path string) (bool, error)
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
}

// Result is what the CLI prints.
type Result struct {
	Code      int
	Message   string
	Lines     []string
	Card      string
	Query     string
	Hits      []Hit
	Truncated bool
	Spot      *Spot
}

// Run builds the current-work memory card, runs a compact search, or expands
// one line into a bounded drill-down window.
func Run(opts Options, files Files) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	if strings.TrimSpace(opts.At) != "" {
		return runAt(opts, files)
	}
	if strings.TrimSpace(opts.Query) != "" {
		return runSearch(opts, files)
	}
	return cardResult(opts, files)
}

func cardResult(opts Options, files Files) Result {
	docs, err := tasks.All(files, opts.Dir)
	if err != nil {
		return blocked(oneLine(err.Error()))
	}
	if len(docs) == 0 {
		message := "no features yet: run odachi start to create the first one"
		return Result{Code: CodeOK, Message: message, Lines: []string{message}}
	}
	doc := docs[len(docs)-1]

	briefResult := progress.Run(progress.Options{Dir: opts.Dir, Feature: doc.Number, Brief: true}, files, nil)
	if briefResult.Code != progress.CodeOK {
		return blocked(briefResult.Message)
	}

	changelogText := ""
	changelogResult := appchangelog.Run(appchangelog.Options{Dir: opts.Dir, Limit: 1}, files)
	if changelogResult.Code == appchangelog.CodeOK {
		changelogText = strings.TrimRight(strings.Join(changelogResult.Lines, "\n"), "\n")
	} else {
		changelogText = "changelog: " + changelogResult.Message
	}

	snap, _, err := resume.Build(resume.Options{Dir: opts.Dir, Store: opts.Store, Version: opts.Version}, files)
	if err != nil {
		return blocked(oneLine(err.Error()))
	}

	done, total := doc.Doc.Progress()
	var b strings.Builder
	b.WriteString("# memory card\n\n")
	fmt.Fprintf(&b, "feature: %04d · %s\n", doc.Number, doc.Slug)
	b.WriteString("task: " + doc.Rel + "\n")
	fmt.Fprintf(&b, "steps: %d of %d done · %d open questions\n", done, total, len(doc.Doc.OpenQuestions()))
	b.WriteString("next: " + nextStep(doc.Doc.Steps) + "\n")
	b.WriteString("\n## brief\n")
	b.WriteString(clip(strings.TrimRight(briefResult.Brief, "\n"), maxBriefBytes))
	b.WriteString("\n\n## changelog\n")
	b.WriteString(clip(changelogText, maxChangelogBytes))
	if notes := memoryNoteLines(opts.Dir, files, 6); len(notes) > 0 {
		b.WriteString("\n\n## memory\n")
		b.WriteString(clip(strings.Join(notes, "\n"), maxMemoryBytes))
	}
	b.WriteString("\n\n## state\n")
	b.WriteString("proof: " + snap.Proof + "\n")
	b.WriteString("verdict: " + snap.Verdict + "\n")
	b.WriteString("verification: " + snap.Verification + "\n")
	b.WriteString("installed: " + snap.Installed + "\n")
	b.WriteString(snap.Totals + "\n")

	card := b.String()
	if len(card) > MaxCardBytes {
		card = clip(strings.TrimRight(card, "\n"), MaxCardBytes)
	}
	lines := strings.Split(strings.TrimRight(card, "\n"), "\n")
	return Result{
		Code:    CodeOK,
		Message: fmt.Sprintf("memory card for %04d · %s", doc.Number, doc.Slug),
		Lines:   lines,
		Card:    strings.Join(lines, "\n") + "\n",
	}
}

func nextStep(steps []taskdoc.Step) string {
	for _, step := range steps {
		if !step.Done {
			return step.ID + " · " + step.Text
		}
	}
	return "none"
}

func clip(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	if limit <= len(clipMarker) {
		return clipMarker[:limit]
	}
	cut := limit - len(clipMarker)
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + clipMarker
}

func blocked(message string) Result {
	return Result{Code: CodeBlocked, Message: message}
}

func oneLine(message string) string { return oneline.Line(message) }
