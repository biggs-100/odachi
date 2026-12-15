package taskdoc

import "strings"

// MirrorTopic names the Engram topic this document mirrors to: the
// locator the header records when it has one, else the topic derived
// from the doc's own slug -the title start writes- so a verb that
// rewrites a legacy doc can stamp the same line start stamps (0496).
func (d TaskDoc) MirrorTopic() string {
	if topic := strings.TrimSpace(d.Mirror); topic != "" {
		return topic
	}
	if slug := strings.TrimSpace(d.Title); slug != "" {
		return "odd/" + slug + "/tasks"
	}
	return ""
}
