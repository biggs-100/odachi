package check

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/biggs-100/odachi/internal/app/tasks"
	"github.com/biggs-100/odachi/internal/domain/authorship"
	"github.com/biggs-100/odachi/internal/domain/gate"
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

// sliceWarning is sliceContext's early twin (0492): the same measurement and
// the same sentence, asked of a proof run instead of a close that owes a
// verifier. It exists because the close is too late for its reader: by the
// time the number prints there, splitting the work means rewriting history,
// while the `check --run` a feature takes mid-work is exactly where "this
// slice is already past 400" can still change the plan. The warning starts
// past gate.SliceLines -at the limit there is nothing to warn about- and it
// names the number the task doc wrote, or the method's 400 when it wrote
// none, exactly as the close's context does.
func (r *runner) sliceWarning(feature *tasks.Document) string {
	lines, expected, ok := r.sliceSize(feature)
	if !ok || lines <= gate.SliceLines {
		return ""
	}
	return sliceText(lines, expected)
}

// sliceSize measures the authored lines since the feature's base, and the
// number they are measured against: the plan's own when it wrote one, the
// method's 400 when it did not (0374). A feature with no base, or a diff git
// cannot read, has no measurement: inventing a number here would describe
// work nobody weighed, and the rows that read the tree already name what
// cannot be read, so the slice stays silent instead.
func (r *runner) sliceSize(feature *tasks.Document) (lines, expected int, ok bool) {
	base, _, _, known := featureReview(feature)
	if !known || base == "" {
		return 0, 0, false
	}
	_, _, diff, err := r.candidate(r.opts.Dir, base)
	if err != nil {
		return 0, 0, false
	}
	expected = feature.Doc.SliceAccepted
	if expected == 0 {
		expected = gate.SliceLines
	}
	return authorship.Lines(diff), expected, true
}

// sliceText is the one sentence both slice readers print, so the early
// warning and the close's context cannot drift apart in wording.
func sliceText(lines, expected int) string {
	return fmt.Sprintf("the candidate is %d authored lines; the task doc expects %d", lines, expected)
}

// earlySliceLine delivers the proof run's slice warning on a blocked report
// (0492): the note a refusal would otherwise lose, which is precisely when
// the plan is about to change. It is only ever set past the limit on a
// --run, so a blocked report without one keeps printing no slice note, as
// it always did (0489). The print is recorded through the same once-per-tree
// record the ready branch uses, so the first ready run on this tree does
// not say it again; a tree already told gets an empty line back.
func (r *runner) earlySliceLine() string {
	if r.sliceWarningNote == "" {
		return ""
	}
	seen := r.loadSeenWarnings()
	if seen.has(r.tree, warningSliceSize) {
		return ""
	}
	r.recordSeenWarnings(seen, warningSliceSize)
	return r.sliceWarningNote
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
