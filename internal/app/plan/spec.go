package plan

import (
	"fmt"
	"path/filepath"

	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/brief"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// checkSpecs validates the specs a new step cites against the feature's
// own brief block and returns them canonicalized. A citation the block
// does not carry -out of range or malformed- is refused naming the valid
// ones for this feature; a feature with no block to read names why it has
// none instead of a range nobody wrote (0496).
func checkSpecs(current tasks.Document, files Files, opts Options) ([]string, string) {
	if len(opts.Specs) == 0 {
		return nil, ""
	}

	texts, note := specTexts(current, files, opts)
	valid := brief.SpecRange(len(texts))

	cited, err := taskdoc.CanonicalSpecs(opts.Specs)
	if err != nil {
		return nil, oneLine(err.Error()) + "; the valid specs for this feature are " + valid
	}
	for _, id := range cited {
		if _, ok := brief.ResolveSpec(texts, id); ok {
			continue
		}
		if note != "" {
			return nil, fmt.Sprintf("the spec %s cannot be cited: %s; the valid specs for this feature are %s", id, note, valid)
		}
		return nil, fmt.Sprintf("the spec %s is not in this feature; the valid specs for this feature are %s", id, valid)
	}
	return cited, ""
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
