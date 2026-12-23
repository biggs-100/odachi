package start

import (
	"path/filepath"
	"strings"

	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// mirrorTopicFor names the memory topic after the document itself. The file
// name carries the feature number, so two features whose first three words
// agree never share one topic and a save cannot replace the other's plan
// (0543). A document written before this keeps the topic its header records:
// the past is not rewritten.
func mirrorTopicFor(taskPath string) string {
	return "odd/" + strings.TrimSuffix(filepath.Base(taskPath), ".md") + "/tasks"
}

// mirrorTopicToName is the topic the human is told to mirror to: a reused
// document keeps the one its header records, and a new one is named after
// itself (0543).
func (r *runner) mirrorTopicToName(taskPath string, reused bool) string {
	mirror := mirrorTopicFor(taskPath)
	if !reused {
		return mirror
	}
	if data, err := r.files.Read(filepath.Join(r.opts.Dir, taskPath)); err == nil {
		if topic := taskdoc.Parse(string(data)).MirrorTopic(); topic != "" {
			return topic
		}
	}
	return mirror
}
