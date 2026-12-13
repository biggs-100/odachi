package review

import (
	"fmt"
	"strings"
)

// sweptCandidatesLine is the one line a sweep adds to a result: how many
// stale frozen candidates the temp folder lost, and which ones. Empty when
// nothing was swept, so the happy path stays quiet — a line announced on
// every run would train the reader to skip the one that matters.
func sweptCandidatesLine(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	noun := "candidates"
	if len(paths) == 1 {
		noun = "candidate"
	}
	return fmt.Sprintf("swept %d stale frozen %s in the temp folder: %s", len(paths), noun, strings.Join(paths, ", "))
}
