package check

import (
	"encoding/json"
	"slices"
	"strings"
)

// The warnings a ready report names once per tree (0489). The self-judge
// warning reaches the human through Result.Note -the commit-msg hook prints
// it on every commit- and the slice-size note through the report's lines;
// repeating either on the same tree teaches the reader to stop reading.
const (
	warningSelfJudge = "self-judge"
	warningSliceSize = "slice-size"
)

// seenWarningsFile is where check records, per tree, which of those warnings
// it already printed: one small JSON map, tree -> kinds, in the clone's
// store beside the verdicts and the verifications that are also named by
// tree. A different tree is a different key, so a warning may print again
// there: once per tree is the contract, not once forever.
const seenWarningsFile = "seen-warnings.json"

// seenWarnings is that map: the kinds each tree has already been told about.
type seenWarnings map[string][]string

// has reports whether tree was already told kind.
func (seen seenWarnings) has(tree, kind string) bool {
	return slices.Contains(seen[tree], kind)
}

// isSelfJudgeNote reports whether a review note is the self-judge warning -
// the verdict written by the model that produced the proof - as opposed to
// the other notes a review leaves (a waived row, a softened refusal), which
// repeat as today because each names a decision or a refusal, not a repeat.
func isSelfJudgeNote(note string) bool {
	return strings.HasPrefix(note, "warning: the review of ") &&
		strings.Contains(note, "was written by the model that produced the proof")
}

// seenAvailable reports whether this run can remember a print at all: a
// store to remember it in, a disk port to read it through, and a tree to
// remember it under. Without one -CI has no clone store- there is no
// persistence and the warnings print every time, exactly as they did before
// this record existed.
func (r *runner) seenAvailable() bool {
	return r.files != nil && r.opts.Store != "" && r.tree != ""
}

// loadSeenWarnings reads the record of printed warnings. A missing or
// unreadable file reads as empty, and so does a corrupt one: this file is
// bookkeeping, never evidence, so no check refuses over it and the next
// successful write repairs it in place.
func (r *runner) loadSeenWarnings() seenWarnings {
	seen := seenWarnings{}
	if !r.seenAvailable() {
		return seen
	}
	data, err := r.files.Read(r.storeFile(seenWarningsFile))
	if err != nil {
		return seen
	}
	if err := json.Unmarshal(data, &seen); err != nil || seen == nil {
		return seenWarnings{}
	}
	return seen
}

// recordSeenWarnings adds the kinds this run printed for this tree to the
// record and writes it back. The write is best-effort: a failed seen-write
// never fails or alters the check result -the warning simply prints again
// next run- so its error is deliberately not the run's to report.
//
// The load/record coupling (see the load site in check.go's report): the
// caller hands over the record it loaded to decide suppression, and that
// loaded map is what gets written back merged. A nil record therefore
// reloads from the store before merging -writing an empty-based map would
// silently erase every other tree's entries.
//
// check is a non-lock verb, so two checks racing on one tree may both print
// a warning once before either records it; that repeat is acceptable. The
// write goes through the Files port, whose real adapter replaces the file
// atomically (a temporary file renamed over the target), so a race can lose
// a record but never leave a torn one behind.
func (r *runner) recordSeenWarnings(seen seenWarnings, kinds ...string) {
	if !r.seenAvailable() || len(kinds) == 0 {
		return
	}
	if seen == nil {
		seen = r.loadSeenWarnings()
	}
	for _, kind := range kinds {
		if !seen.has(r.tree, kind) {
			seen[r.tree] = append(seen[r.tree], kind)
		}
	}
	slices.Sort(seen[r.tree])
	data, err := json.MarshalIndent(seen, "", "  ")
	if err != nil {
		return
	}
	_ = r.files.Write(r.storeFile(seenWarningsFile), append(data, '\n'))
}
