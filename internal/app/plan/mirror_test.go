package plan_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/plan"
	"github.com/biggs-100/odachi/internal/domain/taskdoc"
)

// mirrorTopic is the topic the seed feature (0001-reserva-de-turno) mirrors to.
const mirrorTopic = "odd/reserva-de-turno/tasks"

// TestPlanAddNamesAndStampsTheMirrorTopic: adding a step to a doc that
// carries no locator stamps it in the header and the answer names the
// topic the agent must mirror to.
func TestPlanAddNamesAndStampsTheMirrorTopic(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Text: "un paso mas"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, "mirror to "+mirrorTopic) {
		t.Errorf("message %q does not name the mirror topic", res.Message)
	}
	doc := taskdoc.Parse(files.content(t))
	if doc.Mirror != mirrorTopic {
		t.Errorf("Mirror = %q, want %q stamped by the rewrite", doc.Mirror, mirrorTopic)
	}
}

// TestPlanDoneNamesAndStampsTheMirrorTopic: closing a step on a legacy doc
// stamps the locator its re-render legitimately adds, and the close names
// the topic to mirror the closed doc to.
func TestPlanDoneNamesAndStampsTheMirrorTopic(t *testing.T) {
	files := project()

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T2", Commit: "deadbee"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, "mirror to "+mirrorTopic) {
		t.Errorf("message %q does not name the mirror topic", res.Message)
	}
	doc := taskdoc.Parse(files.content(t))
	if doc.Mirror != mirrorTopic {
		t.Errorf("Mirror = %q, want %q stamped by the rewrite", doc.Mirror, mirrorTopic)
	}
	if !doc.Steps[1].Done {
		t.Errorf("T2 = %+v, want it done", doc.Steps[1])
	}
}

// TestPlanAlreadyDoneNamesTheTopicWithoutWriting: a no-op close writes
// nothing, so it stamps nothing -but its answer still names the topic.
func TestPlanAlreadyDoneNamesTheTopicWithoutWriting(t *testing.T) {
	files := project()
	before := files.content(t)

	res := plan.Run(plan.Options{Dir: "raiz", Done: "T1"}, files)

	if res.Code != plan.CodeOK {
		t.Fatalf("Code = %d, want %d (message: %s)", res.Code, plan.CodeOK, res.Message)
	}
	if !strings.Contains(res.Message, "mirror to "+mirrorTopic) {
		t.Errorf("message %q does not name the mirror topic", res.Message)
	}
	if len(files.wrote) != 0 {
		t.Errorf("a no-op wrote %v, want nothing", files.wrote)
	}
	if got := files.content(t); got != before {
		t.Errorf("a no-op rewrote the document:\n%s", got)
	}
}
