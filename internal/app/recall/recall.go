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

	notes, err := memoryNoteLines(opts.Dir, files, 6)
	if err != nil {
		return blocked(oneLine(err.Error()))
	}

	done, total := doc.Doc.Progress()
	var header strings.Builder
	header.WriteString("# memory card\n\n")
	fmt.Fprintf(&header, "feature: %04d · %s\n", doc.Number, doc.Slug)
	header.WriteString("task: " + doc.Rel + "\n")
	fmt.Fprintf(&header, "steps: %d of %d done · %d open questions\n", done, total, len(doc.Doc.OpenQuestions()))
	header.WriteString("next: " + nextStep(doc.Doc.Steps))

	state := []string{
		"proof: " + snap.Proof,
		"verdict: " + snap.Verdict,
		"verification: " + snap.Verification,
		"installed: " + snap.Installed,
		snap.Totals,
	}

	sections := []cardSection{
		{title: "brief", text: clip(strings.TrimRight(briefResult.Brief, "\n"), maxBriefBytes)},
		{title: "changelog", text: clip(changelogText, maxChangelogBytes)},
	}
	if len(notes) > 0 {
		sections = append(sections, cardSection{title: "memory", text: clip(strings.Join(notes, "\n"), maxMemoryBytes)})
	}

	body := renderCard(header.String(), sections, state)
	for len(body) > MaxCardBytes-1 {
		largest := -1
		for i := range sections {
			if len(sections[i].text) == 0 {
				continue
			}
			if largest < 0 || len(sections[i].text) > len(sections[largest].text) {
				largest = i
			}
		}
		if largest < 0 {
			break
		}
		over := len(body) - (MaxCardBytes - 1)
		target := len(sections[largest].text) - over
		if target < 0 {
			target = 0
		}
		sections[largest].text = clip(sections[largest].text, target)
		body = renderCard(header.String(), sections, state)
	}
	if len(body) > MaxCardBytes-1 {
		body = clip(body, MaxCardBytes-1)
	}
	lines := strings.Split(body, "\n")
	return Result{
		Code:    CodeOK,
		Message: fmt.Sprintf("memory card for %04d · %s", doc.Number, doc.Slug),
		Lines:   lines,
		Card:    body + "\n",
	}
}

type cardSection struct {
	title string
	text  string
}

func renderCard(header string, sections []cardSection, state []string) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(header, "\n"))
	for _, section := range sections {
		b.WriteString("\n\n## " + section.title + "\n")
		b.WriteString(section.text)
	}
	b.WriteString("\n\n## state\n")
	b.WriteString(strings.Join(state, "\n"))
	return strings.TrimRight(b.String(), "\n")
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
	if limit <= 0 {
		return ""
	}
	if len(text) <= limit {
		return text
	}
	if limit <= len(clipMarker) {
		return ""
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
