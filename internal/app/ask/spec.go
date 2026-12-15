package ask

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/brief"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// changeBySpec records a change to one spec of the feature's brief block:
// the human's words land in the history naming the spec, and only the done
// steps that cite it reopen (0496). The validation mirrors plan --spec: a
// citation the block does not carry is refused naming the valid ones.
func changeBySpec(current tasks.Document, files Files, opts Options) Result {
	texts, note := specTexts(current, files, opts)
	valid := brief.SpecRange(len(texts))

	cited, err := taskdoc.CanonicalSpecs([]string{opts.Spec})
	if err != nil {
		return blocked(oneLine(err.Error()) + "; the valid specs for this feature are " + valid)
	}
	if len(cited) != 1 {
		return blocked(fmt.Sprintf("the spec %q is not one spec: name one with --spec S<n>; the valid specs for this feature are %s", strings.TrimSpace(opts.Spec), valid))
	}
	id := cited[0]
	if _, ok := brief.ResolveSpec(texts, id); !ok {
		if note != "" {
			return blocked(fmt.Sprintf("the spec %s cannot be cited: %s; the valid specs for this feature are %s", id, note, valid))
		}
		return blocked(fmt.Sprintf("the spec %s is not in this feature; the valid specs for this feature are %s", id, valid))
	}

	line := fmt.Sprintf("L%d · CAMBIO %s · %s", current.Doc.NextLine(), id, quoted(opts.Change))
	grown, reopened := current.Doc.AppendHistory(line).ReopenSpec(id)

	message := "recorded the change in " + current.Rel
	if len(reopened) == 0 {
		message += "; no done step cites " + id + ", nothing reopened"
	} else {
		message += "; reopened " + strings.Join(reopened, ", ")
	}
	return record(current, files, grown, message)
}

// specTexts is the list of spec texts this feature's citations resolve
// against, in order: the bullets of its brief block, or for a light
// feature the one line that is its only spec. The note explains a list
// that could not be read, so the refusal names the missing block instead
// of pretending the feature has no specs.
func specTexts(current tasks.Document, files Files, opts Options) ([]string, string) {
	if current.Doc.Light {
		text := ""
		if len(current.Doc.Requirements) > 0 {
			text = current.Doc.Requirements[0].Text
		}
		return []string{text}, ""
	}

	data, err := files.Read(filepath.Join(opts.Dir, "brief.md"))
	if err != nil {
		return nil, "brief.md could not be read (" + oneLine(err.Error()) + ")"
	}
	block, ok := brief.ParseBlock(string(data), current.Number, current.Slug)
	if !ok {
		return nil, "this feature has no block in brief.md"
	}
	return block.Specs, ""
}
