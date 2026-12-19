// Package taskdoc parses odd/tasks/NNNN-<slug>.md: the textual requirements,
// the observable done-when list, the ordered steps with their commits, and the
// chronological history. The agent writes it, the human reads it.
//
// Parse is total: malformed input never panics. Render is the canonical form,
// and Parse(Render(d)) == d for any document Parse produced.
package taskdoc

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Requirement is one textual requirement, quoted from the user.
type Requirement struct{ ID, Text string }

// Step is one ordered unit of work. Requirement and Commit are empty when the
// agent has not linked them yet.
//
// Route says who runs the step and Agent names the executor when it is not the
// parent. Both are declarations: the tool never infers that a step without a
// route was run inline, because a document written before the field existed
// says nothing instead of saying the parent did it.
type Step struct {
	ID, Text, Requirement, Commit string
	Route, Agent                  string
	// Correction marks a step opened after all planned steps closed to answer a
	// review finding; its authored lines are weighed against the correction
	// budget, not the normal slice.
	Correction bool
	// Skills are the craft a delegated step owes, by name: the plan records
	// them, and `odachi delegate` resolves them to the exact paths the worker
	// reads. An empty list says the step owes none, which the delegation writes
	// as an explicit "none" rather than an absent section.
	Skills []string
	// Specs are the brief specs the step answers, cited by number (S1, S2…)
	// in the order of the feature block's "What must exist" bullets. The
	// step names the number and never copies the bullet's text (0496). An
	// empty list cites none, which is every step written before specs
	// existed.
	Specs []string
	Done  bool
}

// The two routes a step can declare.
const (
	// RouteInline is the parent that runs the step itself.
	RouteInline = "inline"
	// RouteDelegated is another agent that runs it, named in Agent.
	RouteDelegated = "delegated"
)

// routePrefix opens the tail part that says who runs the step.
const routePrefix = "route:"

// skillsPrefix opens the tail part that names the craft a delegated step owes.
const skillsPrefix = "skills:"

// specsPrefix opens the prefixed spelling of the specs a step cites. The
// canonical rendering writes them bare ("S1,S3"), like the requirement id
// beside them; the prefix is read too, because a hand-written line may
// spell them the way route and skills are spelled.
const specsPrefix = "specs:"

// specPrefix is the singular spelling of the same prefixed token.
const specPrefix = "spec:"

// TaskDoc is the parsed task document.
type TaskDoc struct {
	Title string
	// Base is the commit this feature started from: the gate asks for the review
	// of that diff, not of the commit that closes the feature.
	Base string
	// Mirror is the Engram topic this document mirrors to, carried in the
	// header so no reader has to guess it (0496). Empty on every document
	// written before the locator existed; a rewrite through start or plan
	// stamps it from the doc's slug.
	Mirror string
	// ReviewWaived is the human's decision that this feature lands without a
	// review verdict. The gate names it instead of hiding it; the proof and the
	// fence still apply.
	ReviewWaived bool
	// UndoWaived is the human's decision that this feature lands without the row
	// that reverts the change: a refactor whose behavior did not change stays
	// green when reverted, and the tool does not guess intent (0052). A waiver
	// without a reason is no waiver: the reason is what a reviewer reads.
	UndoWaived       bool
	UndoWaiverReason string
	// ExamWaived is the human's decision that this feature lands without paying
	// a new skill exam after a documentation-only change. It carries its reason
	// in the same preamble, like the undo waiver.
	ExamWaived       bool
	ExamWaiverReason string
	// Light says the feature was opened as one line: a quoted requirement and one
	// step with the same words, no brief. The artifact carries the shape, so no
	// command line has to remember it (0166).
	Light bool
	// AuthoredLines is the feature's original authored line count recorded at
	// its first close, before any correction; corrections are budgeted relative
	// to it. Zero on a legacy document that closed before this field existed.
	AuthoredLines int
	// SliceAccepted is how many authored lines the human accepts for a close that
	// owes a verifier, and SliceReason is the sentence that pays for it. Zero means
	// nobody accepted anything, which is the limit standing as written (0340).
	SliceAccepted int
	SliceReason   string
	Requirements  []Requirement
	DoneWhen      []string
	Steps         []Step
	History       []string
}

// The canonical English headers. The artifacts are English; the agent chat is
// the human's language. The Spanish headers stay as read-only aliases so a
// task document written before the language migration still parses.
const (
	headerTitle        = "# "
	headerRequirements = "## Requirements (verbatim, from the user)"
	headerDoneWhen     = "## Done when"
	headerSteps        = "## Steps"
	headerHistory      = "## History"

	// reviewWaivedLine is the human's decision that this feature lands without a
	// review verdict. It lives in the preamble, where the gate reads it, and it
	// is the only ceremony a small change may skip: the proof and the fence stay.
	reviewWaivedLine = "Review: waived"

	// undoWaivedPrefix is the human's decision that this feature lands without
	// the row that reverts the change. The line carries its reason: a waiver
	// nobody can read is a silence with a flag (0052).
	undoWaivedPrefix = "Undo: waived - "

	// examWaivedPrefix is the human's decision to close a documentation-only
	// skill change without paying a new exam. Reason is part of the decision.
	examWaivedPrefix = "Exam: waived - "

	// lightLine says the feature was opened as one line: a quoted requirement and
	// one step with the same words, no brief. It is a decision the artifact
	// carries, read where the base and the waiver are read.
	lightLine = "Light: yes"

	// sliceAcceptedPrefix opens the human's decision that a close owing a verifier
	// may carry more authored lines than the slice. It lives in the preamble with
	// the base and the waivers for the same reason -a line in the history that
	// carries it is prose- and it carries the number it accepts and the reason it
	// accepts it: a waiver nobody can read is a silence with a number (0340).
	sliceAcceptedPrefix = "Slice: "
	// authoredPrefix records the original authored lines at the feature's first
	// close so a later correction can be weighed against its share.
	authoredPrefix = "Authored: "

	headerRequirementsES = "## Requisitos (textual, del usuario)"
	headerDoneWhenES     = "## Listo cuando"
	headerStepsES        = "## Pasos"
	headerHistoryES      = "## Historial"
)

// checkboxPrefix opens a step line: "- [x] " or "- [ ] ".
const checkboxPrefix = "- ["

// basePrefix opens the one preamble line Parse reads besides the title: the
// commit the feature started from.
const basePrefix = "Base: "

// mirrorPrefix opens the preamble line that carries the document's mirror
// locator: the Engram topic the agent mirrors the full doc to (0496).
const mirrorPrefix = "Mirror: "

// Separator between an id and its text, and between a requirement and its
// commit. The human reads these documents, so the glyph is the one the
// canonical example uses.
const sep = " · "

var (
	// idPattern is R1, R2, ... or T1, T2, ...: a letter run then a number.
	idPattern = regexp.MustCompile(`^[A-Za-z]+\d+$`)

	// gapPattern is the wide gap that separates step text from its
	// requirement/route/commit tail. The canonical form uses three spaces so a
	// " · " inside the text stays part of the text.
	gapPattern = regexp.MustCompile(`[ \t]{2,}`)

	// tailSepPattern splits the tail into its parts: the requirement, the route
	// and the commit, in that order. Tolerant of a hand-written line that has no
	// spaces around the glyph, because a document is read by people first.
	tailSepPattern = regexp.MustCompile(`\s*·\s*`)
)

// section names the task-doc part a header feeds, or "" for an unknown header.
func section(header string) string {
	switch header {
	case headerRequirements, headerRequirementsES:
		return "requirements"
	case headerDoneWhen, headerDoneWhenES:
		return "donewhen"
	case headerSteps, headerStepsES:
		return "steps"
	case headerHistory, headerHistoryES:
		return "history"
	default:
		return ""
	}
}

// Parse reads a task document. Content outside the canonical sections, and
// lines that do not match a canonical shape, are ignored rather than fatal:
// an agent appending a note must not break progress tracking.
func Parse(md string) TaskDoc {
	var d TaskDoc
	current := ""
	// preamble is the only place the base line is read: after the title and
	// before the first section. `current == ""` is not enough, because an unknown
	// header or a `###` note also clears it, and a note later in the document
	// would become the commit the closing gate must name.
	preamble := true

	for _, raw := range strings.Split(md, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "## ") {
			current = section(line)
			preamble = false
			continue
		}
		if strings.HasPrefix(line, headerTitle) {
			d.Title = strings.TrimSpace(strings.TrimPrefix(line, headerTitle))
			current = ""
			continue
		}
		if strings.HasPrefix(line, "#") {
			current = ""
			continue
		}

		// The base lives in the preamble, between the title and the first
		// section. Only that position is read: a "Base: " inside the history is
		// prose the human wrote, not a field.
		if preamble && strings.HasPrefix(line, basePrefix) {
			d.Base = strings.TrimSpace(strings.TrimPrefix(line, basePrefix))
			continue
		}

		// The mirror locator lives in the same preamble: a "Mirror: " line
		// in the history is prose, not the topic this doc mirrors to.
		if preamble && strings.HasPrefix(line, mirrorPrefix) {
			d.Mirror = strings.TrimSpace(strings.TrimPrefix(line, mirrorPrefix))
			continue
		}

		// The waiver lives in the same preamble for the same reason: a line in
		// the history that says "Review: waived" is prose, not a decision the
		// gate must obey.
		if preamble && line == reviewWaivedLine {
			d.ReviewWaived = true
			continue
		}

		// The undo waiver is a decision of the same kind, and it only counts with
		// the reason it carries: a line that waves at the row without one waives
		// nothing (0052).
		if preamble && strings.HasPrefix(line, undoWaivedPrefix) {
			reason := strings.TrimSpace(strings.TrimPrefix(line, undoWaivedPrefix))
			if reason != "" {
				d.UndoWaived = true
				d.UndoWaiverReason = reason
				continue
			}
		}

		if preamble && strings.HasPrefix(line, examWaivedPrefix) {
			reason := strings.TrimSpace(strings.TrimPrefix(line, examWaivedPrefix))
			if reason != "" {
				d.ExamWaived = true
				d.ExamWaiverReason = reason
				continue
			}
		}

		// The lane is a decision of the same kind, in the same place: a line in the
		// history that says "Light: yes" is prose, not a shape the gate must obey.
		if preamble && line == lightLine {
			d.Light = true
			continue
		}

		// The accepted overage is the last decision of that kind: a number the
		// human accepts for a close that owes a verifier, with the reason that
		// pays for it. Without both it accepts nothing and the slice stands (0340).
		if preamble && strings.HasPrefix(line, sliceAcceptedPrefix) {
			if lines, reason, ok := parseSliceAccepted(strings.TrimPrefix(line, sliceAcceptedPrefix)); ok {
				d.SliceAccepted, d.SliceReason = lines, reason
				continue
			}
		}
		if preamble && strings.HasPrefix(line, authoredPrefix) {
			if n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, authoredPrefix))); err == nil && n >= 0 {
				d.AuthoredLines = n
				continue
			}
		}

		switch current {
		case "requirements":
			if r, ok := parseRequirement(line); ok {
				d.Requirements = append(d.Requirements, r)
			}
		case "donewhen":
			if item, ok := bullet(line); ok {
				d.DoneWhen = append(d.DoneWhen, item)
			}
		case "steps":
			if s, ok := parseStep(line); ok {
				d.Steps = append(d.Steps, s)
			}
		case "history":
			// History lines are free text with a user-chosen id prefix; keep
			// them verbatim so nothing the human said is lost or reworded.
			d.History = append(d.History, line)
		}
	}

	return d
}

// parseSliceAccepted reads the tail of an acceptance line: the number of authored
// lines the human accepts, then " - ", then the reason. Both halves are required:
// a number without a reason is a decision nobody can weigh, and a reason without a
// number accepts no size at all (0340).
func parseSliceAccepted(rest string) (int, string, bool) {
	number, reason, ok := strings.Cut(rest, " - ")
	if !ok {
		return 0, "", false
	}
	lines, err := strconv.Atoi(strings.TrimSpace(number))
	if err != nil || lines <= 0 {
		return 0, "", false
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return 0, "", false
	}
	return lines, reason, true
}

// Next returns the first step that is not done, in document order.
func (d TaskDoc) Next() (Step, bool) {
	for _, s := range d.Steps {
		if !s.Done {
			return s, true
		}
	}
	return Step{}, false
}

// Progress returns how many steps are done and how many exist.
func (d TaskDoc) Progress() (done, total int) {
	for _, s := range d.Steps {
		if s.Done {
			done++
		}
	}
	return done, len(d.Steps)
}

// Record marks the step with the given id as done and records its commit. An
// unknown id is an error and leaves the receiver untouched. The receiver is a
// value, and the steps slice is cloned, so the caller's document is never
// mutated by surprise.
func (d TaskDoc) Record(id, commit string) (TaskDoc, error) {
	for i, s := range d.Steps {
		if s.ID != id {
			continue
		}
		steps := make([]Step, len(d.Steps))
		copy(steps, d.Steps)
		steps[i].Done = true
		steps[i].Commit = commit
		d.Steps = steps
		return d, nil
	}
	return d, fmt.Errorf("unknown step: %q; steps available: %s", id, stepIDs(d.Steps))
}

// Render returns the canonical form. Parse(Render(d)) equals d for every
// document Parse produced.
func (d TaskDoc) Render() string {
	var b strings.Builder

	if d.Title != "" {
		b.WriteString(headerTitle + d.Title + "\n")
	}
	if d.Base != "" {
		b.WriteString(basePrefix + d.Base + "\n")
	}
	if d.Mirror != "" {
		b.WriteString(mirrorPrefix + d.Mirror + "\n")
	}
	if d.ReviewWaived {
		b.WriteString(reviewWaivedLine + "\n")
	}
	if d.UndoWaived {
		b.WriteString(undoWaivedPrefix + d.UndoWaiverReason + "\n")
	}
	if d.ExamWaived {
		b.WriteString(examWaivedPrefix + d.ExamWaiverReason + "\n")
	}
	if d.Light {
		b.WriteString(lightLine + "\n")
	}
	// The acceptance is the human's, and a render that drops it would delete a
	// decision on the next step that closes: it is written where it was read (0340).
	if d.SliceAccepted > 0 && d.SliceReason != "" {
		fmt.Fprintf(&b, "%s%d - %s\n", sliceAcceptedPrefix, d.SliceAccepted, d.SliceReason)
	}
	if d.AuthoredLines > 0 {
		fmt.Fprintf(&b, "%s%d\n", authoredPrefix, d.AuthoredLines)
	}

	b.WriteString("\n" + headerRequirements + "\n")
	for _, r := range d.Requirements {
		fmt.Fprintf(&b, "%s%s\"%s\"\n", r.ID, sep, r.Text)
	}

	b.WriteString("\n" + headerDoneWhen + "\n")
	for _, item := range d.DoneWhen {
		b.WriteString("- " + item + "\n")
	}

	b.WriteString("\n" + headerSteps + "\n")
	for _, s := range d.Steps {
		b.WriteString(renderStep(s) + "\n")
	}

	b.WriteString("\n" + headerHistory + "\n")
	for _, h := range d.History {
		b.WriteString(h + "\n")
	}

	return b.String()
}

// renderStep writes one canonical step line:
//
//   - [x] T1 · text   R1 · tree:4a1c9f
//   - [ ] T2 · text   R1 · S2 · route:delegated/odachi-worker
//   - [ ] T3 · text   · route:inline
//
// The tail is the requirement, then the specs it cites, then the route,
// then the commit, so a reader finds who ran the step next to the bytes it
// produced. A commit, a spec or a route without a requirement link has no
// first slot, so it renders after a lone "·" and Parse reads it back into
// the same Step.
func renderStep(s Step) string {
	box := "[ ]"
	if s.Done {
		box = "[x]"
	}
	line := fmt.Sprintf("- %s %s%s%s", box, s.ID, sep, s.Text)

	tail := make([]string, 0, 4)
	if s.Requirement != "" {
		tail = append(tail, s.Requirement)
	}
	if specs := renderSpecs(s); specs != "" {
		tail = append(tail, specs)
	}
	if route := renderRoute(s); route != "" {
		tail = append(tail, route)
	}
	if skills := renderSkills(s); skills != "" {
		tail = append(tail, skills)
	}
	if s.Correction {
		tail = append(tail, "correction")
	}
	if s.Commit != "" {
		tail = append(tail, s.Commit)
	}

	switch {
	case len(tail) == 0:
		return line
	case s.Requirement == "":
		return line + "   · " + strings.Join(tail, sep)
	default:
		return line + "   " + strings.Join(tail, sep)
	}
}

// renderRoute is the one spelling of a route: "route:inline", or
// "route:delegated/<agent>" when another agent runs the step.
func renderRoute(s Step) string {
	switch {
	case s.Route == "":
		return ""
	case s.Agent != "":
		return routePrefix + s.Route + "/" + s.Agent
	default:
		return routePrefix + s.Route
	}
}

// renderSkills is the one spelling of a delegated step's craft: "skills:tests",
// or "skills:drive,tests". Empty when the step declares none, so a step that
// wrote no field says nothing instead of saying "none".
func renderSkills(s Step) string {
	if len(s.Skills) == 0 {
		return ""
	}
	return skillsPrefix + strings.Join(s.Skills, ",")
}

// renderSpecs is the one spelling of the specs a step cites: bare ids
// joined by a comma ("S1,S3"), like the requirement id beside them. Empty
// when the step cites none, so a step written before specs existed renders
// exactly as it always has.
func renderSpecs(s Step) string {
	if len(s.Specs) == 0 {
		return ""
	}
	return strings.Join(s.Specs, ",")
}

// parseRequirement reads one `R1 · "text"` line. The quotes are the human's
// mark that the text is the user's own words; they are not part of the text.
func parseRequirement(line string) (Requirement, bool) {
	id, rest, ok := cut(line)
	if !ok || !idPattern.MatchString(id) {
		return Requirement{}, false
	}
	text := strings.TrimSpace(rest)
	if !strings.HasPrefix(text, `"`) {
		return Requirement{ID: id, Text: text}, true
	}
	// Tolerate an unterminated quote rather than dropping what the user said.
	text = strings.TrimSuffix(strings.TrimPrefix(text, `"`), `"`)
	return Requirement{ID: id, Text: strings.TrimSpace(text)}, true
}

// parseStep reads one `- [x] T1 · text   R1 · route:inline · tree:abc` line. The
// requirement, route and commit tail is optional; the checkbox decides Done.
func parseStep(line string) (Step, bool) {
	if !strings.HasPrefix(line, checkboxPrefix) {
		return Step{}, false
	}
	close := strings.Index(line, "]")
	if close < 0 {
		return Step{}, false
	}
	done := strings.EqualFold(strings.TrimSpace(line[len(checkboxPrefix):close]), "x")

	rest := line[close+1:]
	id, tail, ok := cut(strings.TrimSpace(rest))
	if !ok || !idPattern.MatchString(id) {
		return Step{}, false
	}

	step := Step{ID: id, Done: done}
	// Split the tail on the wide gap; keep the text trimmed on the right so
	// the canonical three-space gap does not become part of it.
	tail = strings.TrimRight(tail, " \t")
	segments := gapPattern.Split(tail, -1)
	if len(segments) > 1 {
		last := segments[len(segments)-1]
		if parsed, ok := parseTail(last); ok {
			step.Requirement, step.Route, step.Agent, step.Commit = parsed.requirement, parsed.route, parsed.agent, parsed.commit
			step.Skills = parsed.skills
			step.Specs = parsed.specs
			step.Correction = parsed.correction
			step.Text = strings.Join(segments[:len(segments)-1], "  ")
			return step, true
		}
	}
	step.Text = tail
	return step, true
}

// tail is the facts a step line carries after its text, in order.
type tail struct {
	requirement, route, agent, commit string
	skills, specs                     []string
	correction                        bool
}

// parseTail reads the last segment of a step line when it is the canonical tail
// and reports false when it is not: a segment that is neither an id nor a tail
// opened by a lone "·" is text, exactly as it was before routes existed.
//
// A route is "route:<word>" or "route:delegated/<agent>". A word the tool does
// not know is kept as it was written, so the document is never rewritten with a
// meaning its author did not give it.
func parseTail(segment string) (tail, bool) {
	trimmed := strings.TrimSpace(segment)
	parts := tailSepPattern.Split(trimmed, -1)
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			kept = append(kept, part)
		}
	}
	if len(kept) == 0 {
		return tail{}, false
	}

	// A tail is either a requirement id or an old commit-only tail, which the
	// canonical form writes after a single "·": "   · 4a1c9f". The dot says the
	// first part is not a requirement, even when it looks like one: a sha whose
	// letters run into digits ("cafe123") is exactly what idPattern matches.
	leadingDot := strings.HasPrefix(trimmed, "·")
	if !leadingDot && !idPattern.MatchString(kept[0]) {
		if _, isSpecs := specList(kept[0]); !isSpecs {
			return tail{}, false
		}
	}

	var parsed tail
	if !leadingDot {
		if list, isSpecs := specList(kept[0]); isSpecs {
			// A bare spec list opening the tail cites specs with no
			// requirement in front of it. Requirements are R ids, so an
			// S<n> first part is a citation, never a link (0496).
			parsed.specs = list
			kept = kept[1:]
		} else if idPattern.MatchString(kept[0]) {
			parsed.requirement = kept[0]
			kept = kept[1:]
		}
	}
	for _, part := range kept {
		if spec, isSpecs := strings.CutPrefix(part, specsPrefix); isSpecs {
			if list, ok := specList(spec); ok {
				parsed.specs = append(parsed.specs, list...)
			}
			continue
		}
		if spec, isSpec := strings.CutPrefix(part, specPrefix); isSpec {
			if list, ok := specList(spec); ok {
				parsed.specs = append(parsed.specs, list...)
			}
			continue
		}
		if list, isSpecs := specList(part); isSpecs {
			parsed.specs = append(parsed.specs, list...)
			continue
		}
		if spec, isRoute := strings.CutPrefix(part, routePrefix); isRoute {
			parsed.route, parsed.agent = splitRoute(spec)
			continue
		}
		if spec, isSkills := strings.CutPrefix(part, skillsPrefix); isSkills {
			for _, name := range strings.Split(spec, ",") {
				if name = strings.TrimSpace(name); name != "" {
					parsed.skills = append(parsed.skills, name)
				}
			}
			continue
		}
		if part == "correction" {
			parsed.correction = true
			continue
		}
		if parsed.commit != "" {
			// Two non-route parts: the tail says two things about the same slot,
			// and keeping the last one would rewrite the line behind its reader.
			// The line stays text, which round-trips unchanged (0165).
			return tail{}, false
		}
		parsed.commit = part
	}
	return parsed, true
}

// splitRoute reads "inline" or "delegated/odachi-worker" into its two halves.
func splitRoute(spec string) (route, agent string) {
	route, agent, _ = strings.Cut(spec, "/")
	return strings.TrimSpace(route), strings.TrimSpace(agent)
}

// cut splits a line at the first id/text separator and trims the id.
func cut(line string) (string, string, bool) {
	i := strings.Index(line, sep)
	if i < 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:i]), line[i+len(sep):], true
}

// bullet returns the text of a "- ..." line; an empty bullet is not a bullet.
func bullet(line string) (string, bool) {
	if !strings.HasPrefix(line, "-") {
		return "", false
	}
	item := strings.TrimSpace(strings.TrimPrefix(line, "-"))
	if item == "" {
		return "", false
	}
	return item, true
}

// stepIDs lists the known ids for an error message, so the caller can fix it
// without opening the file. Empty means the document declares no steps.
func stepIDs(steps []Step) string {
	if len(steps) == 0 {
		return "none"
	}
	ids := make([]string, 0, len(steps))
	for _, s := range steps {
		ids = append(ids, s.ID)
	}
	return strings.Join(ids, ", ")
}
