// Package summary implements `odachi summary`: the derived report of every
// feature — its slug, its first requirement verbatim, the steps, the open
// questions and the tail of its history — followed by one line of totals.
//
// It reports what is on disk and narrates nothing: the teaching about the week
// is the agent's job (T8), not the binary's.
package summary

import (
	"fmt"

	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/oneline"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// Exit codes (Contract IV).
const (
	// CodeOK means the report was printed.
	CodeOK = 0
	// CodeBlocked means the project could not be read.
	CodeBlocked = 1
)

// historyWindow is how many history lines per feature the report shows: enough
// to remember where it stopped, short enough to read in one screen.
const historyWindow = 3

// firstRequirement is the requirement the report quotes: the user's own words.
const firstRequirement = "R1"

// DefaultLimit is how many newest features a plain `odachi summary` prints:
// enough to see the current work, short enough to read without dumping every
// feature ever written into the agent's context. --all lifts it.
const DefaultLimit = 5

// Options is one `odachi summary` invocation.
type Options struct {
	Dir     string
	All     bool
	Feature int
	Limit   int
}

// Files is the disk port: the report only reads.
type Files interface {
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
}

// Result is what the CLI prints and exits with. It has the same shape as
// start.Result; Lines carries the block a human reads and Message the one-line
// headline.
type Result struct {
	Code    int
	Message string
	Lines   []string
	Task    string
	Files   []string
}

// Run performs one `odachi summary`.
func Run(opts Options, files Files) Result {
	if opts.Dir == "" {
		opts.Dir = "."
	}

	docs, err := tasks.All(files, opts.Dir)
	if err != nil {
		return Result{Code: CodeBlocked, Message: oneLine(err.Error())}
	}
	// The documents odachi does not read are named, never silently skipped: a
	// project that keeps another shape hears it once instead of wondering why the
	// count is short.
	skipped, _ := tasks.Skipped(files, opts.Dir)
	if len(docs) == 0 {
		// A project with nothing built yet is a fact, not a failure.
		message := "no features yet: run odachi start to create the first one"
		if line := tasks.SkippedLine(skipped); line != "" {
			return Result{Code: CodeOK, Message: message, Lines: []string{message, line}}
		}
		return Result{Code: CodeOK, Message: message}
	}

	if opts.Feature < 0 {
		return Result{Code: CodeBlocked, Message: "feature number must be positive"}
	}

	shown := docs
	if opts.Feature > 0 {
		found := false
		for _, doc := range docs {
			if doc.Number == opts.Feature {
				shown = []tasks.Document{doc}
				found = true
				break
			}
		}
		if !found {
			return Result{Code: CodeBlocked, Message: tasks.NotFound(docs, opts.Feature)}
		}
	} else if !opts.All {
		limit := opts.Limit
		if limit <= 0 {
			limit = DefaultLimit
		}
		if len(docs) > limit {
			start := len(docs) - limit
			keep := make(map[int]bool, len(docs))
			for i := start; i < len(docs); i++ {
				keep[i] = true
			}
			for i, doc := range docs {
				if i >= start {
					continue
				}
				done, steps := doc.Doc.Progress()
				if done < steps || len(doc.Doc.OpenQuestions()) > 0 {
					keep[i] = true
				}
			}
			shown = make([]tasks.Document, 0, len(keep))
			for i, doc := range docs {
				if keep[i] {
					shown = append(shown, doc)
				}
			}
		}
	}

	lines := make([]string, 0, len(shown)*4+4)

	for i, doc := range shown {
		if i > 0 {
			lines = append(lines, "")
		}

		done, steps := doc.Doc.Progress()
		open := len(doc.Doc.OpenQuestions())

		lines = append(lines, fmt.Sprintf("%04d-%s · steps: %d of %d · %s",
			doc.Number, doc.Slug, done, steps, tasks.Plural(open, "open question", "open questions")))
		lines = append(lines, "  "+requirementLine(doc.Doc))
		lines = append(lines, "  history:")

		history := tail(doc.Doc.History, historyWindow)
		if len(history) == 0 {
			lines = append(lines, "    (no lines yet)")
		}
		for _, line := range history {
			lines = append(lines, "    "+line)
		}
	}

	note := ""
	if !opts.All && opts.Feature == 0 && len(shown) < len(docs) {
		note = fmt.Sprintf("showing %d of %d features; odachi summary --all for every feature, --feature N for one, --limit N for another window", len(shown), len(docs))
	}
	totals := tasks.Totals(docs)
	lines = append(lines, "")
	if note != "" {
		lines = append(lines, note)
	}
	lines = append(lines, totals)
	if line := tasks.SkippedLine(skipped); line != "" {
		lines = append(lines, line)
	}

	return Result{Code: CodeOK, Message: totals, Lines: lines}
}

// requirementLine quotes R1 verbatim: it is the user's own sentence, and the
// report must not paraphrase it.
func requirementLine(doc taskdoc.TaskDoc) string {
	for _, requirement := range doc.Requirements {
		if requirement.ID == firstRequirement {
			return firstRequirement + ` · "` + requirement.Text + `"`
		}
	}
	if len(doc.Requirements) > 0 {
		first := doc.Requirements[0]
		return first.ID + ` · "` + first.Text + `"`
	}
	return firstRequirement + " · (no requirement yet)"
}

// tail returns the last n lines of the history.
func tail(lines []string, n int) []string {
	if len(lines) <= n {
		return lines
	}
	return lines[len(lines)-n:]
}

// oneLine keeps every message to a single line, whatever an adapter said.
func oneLine(message string) string {
	return oneline.Line(message)
}
