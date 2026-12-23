package plan

import (
	"strings"

	"github.com/biggs-100/odachi/internal/app/tasks"
)

// lightStepRefusal explains why a light feature cannot open a second step and
// what to do instead. A correction stays in the one step: re-record it, then
// correct the review. Kept beside plan.go so the light lane stays under the
// file-size cap (0547).
func lightStepRefusal(current tasks.Document, correction bool) string {
	stepID := "T1"
	if len(current.Doc.Steps) > 0 && strings.TrimSpace(current.Doc.Steps[0].ID) != "" {
		stepID = current.Doc.Steps[0].ID
	}
	if correction {
		return "this is a light feature: it has one step, so a correction stays in " + stepID +
			" - fix the code, re-record it with odachi plan --done " + stepID +
			" --commit <sha>, then run odachi review --since <tree> and odachi review --ack <token> before committing; " +
			"to leave the lane write a brief and run odachi start again"
	}
	return "this is a light feature: a second step is the signal to leave the lane; a correction re-records " +
		stepID + " with odachi plan --done " + stepID + " --commit <sha> and odachi review --since <tree>; " +
		"to write a brief and leave the lane run odachi start again"
}

// lightCorrectionGuidance is the one-line continuation closeGuidance appends
// for a light feature: it names the re-record lane instead of the
// --correction step that light refuses (0547).
func lightCorrectionGuidance(id string) string {
	return " · if review finds a finding after all steps closed: stay in " + id +
		" - fix the code, re-record it with odachi plan --done " + id +
		" --commit <sha>, run the correction review with odachi review --since <tree> and odachi review --ack <token> before committing, and keep this docs commit separate"
}
