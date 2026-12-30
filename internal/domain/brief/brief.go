// Package brief parses brief.md, the human-owned vision artifact: what has to
// exist, when it is done, what is explicitly out of scope, and which durable
// decisions are already taken.
//
// Parse is total: any input, however malformed, yields a Brief and never
// panics. Unknown sections are ignored so the human can write notes in the
// same file without breaking the tool.
package brief

import (
	"fmt"
	"strings"
)

// Brief is the parsed brief.md. Every list holds one entry per bullet line.
type Brief struct {
	Name      string
	Outcome   []string
	DoneWhen  []string
	NonGoals  []string
	Decisions []string

	// Retired is the exact text of every bullet a retirement resolved to. The
	// file keeps the original bullet; this is what the declaration named, so a
	// reader can see which decision was retired without guessing the prefix.
	Retired []string
	// RetireProblems is one line per retirement declaration that could not
	// resolve: no bullet, more than one, or one already retired. The gate reads
	// it the way it reads a missing section: the brief is not usable until the
	// human fixes the line.
	RetireProblems []string
}

// The canonical English headers. The artifacts are English; the agent chat is
// the human's language. The Spanish headers stay as read-only aliases so a
// brief written before the language migration still parses.
const (
	headerName      = "# "
	headerOutcome   = "## What must exist"
	headerDoneWhen  = "## Done when"
	headerNonGoals  = "## Not included (first version)"
	headerDecisions = "## Decisions taken"
	headerRetired   = "## Retired"

	headerOutcomeES   = "## Qué tiene que existir"
	headerDoneWhenES  = "## Listo cuando"
	headerNonGoalsES  = "## NO incluye (primera versión)"
	headerDecisionsES = "## Decisiones tomadas"
	headerRetiredES   = "## Retirado"
)

// chapter names the brief part a section header feeds, if any. Unknown
// sections return "" and their content is ignored.
//
// The canonical English headers stay exact; the two human drafts that drop the
// parenthetical -`## Not included` and `## Decisions`- are the same chapters,
// and so is a qualified spelling such as `## Not included (first slice)`. A
// draft that writes either is read, never emptied into canonical headings that
// carry nothing.
func chapter(header string) string {
	lower := strings.ToLower(strings.TrimSpace(header))
	switch {
	case lower == strings.ToLower(headerOutcome), lower == strings.ToLower(headerOutcomeES):
		return "outcome"
	case lower == strings.ToLower(headerDoneWhen), lower == strings.ToLower(headerDoneWhenES):
		return "donewhen"
	case lower == strings.ToLower(headerNonGoals), lower == strings.ToLower(headerNonGoalsES),
		strings.HasPrefix(lower, "## not included"), strings.HasPrefix(lower, "## no incluye"):
		return "nongoals"
	case lower == strings.ToLower(headerDecisions), lower == strings.ToLower(headerDecisionsES),
		strings.HasPrefix(lower, "## decisions"), strings.HasPrefix(lower, "## decisiones"):
		return "decisions"
	case lower == strings.ToLower(headerRetired), lower == strings.ToLower(headerRetiredES):
		return "retired"
	default:
		return ""
	}
}

// Parse reads a brief.md and returns its parts. Bullet lines outside a known
// section, empty bullets, and unknown headers are ignored. A bullet is read as
// a list item, so a line that follows it without a blank line in between
// continues it: the human drafts at 80 columns and the tool keeps the sentence
// whole (0256).
//
// The Retired section is different: its bullets are retirement declarations, not
// entries. Each one names an earlier bullet by prefix, and Parse resolves it
// against what the file declared before that line. A brief with no Retired
// section parses exactly as it did before the section existed.
func Parse(md string) Brief {
	var b Brief
	section := ""
	// open is the list the last bullet was appended to. A following line joins
	// that bullet until a blank line, a header or another bullet ends it.
	var open *[]string

	// declared keeps every bullet in file order. A retirement resolves against
	// the entries before it, and each entry points at its list so a wrapped
	// bullet is matched by the text it ended with, not the text it started with.
	var declared []declaredBullet
	var retirements []retirement
	// openRetirement is the declaration a following prose line continues, or -1.
	openRetirement := -1

	for raw := range strings.SplitSeq(md, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" {
			open = nil
			openRetirement = -1
			continue
		}

		// A header always ends the previous section, known or not.
		if strings.HasPrefix(line, "## ") {
			section = chapter(line)
			open = nil
			openRetirement = -1
			continue
		}
		if strings.HasPrefix(line, headerName) {
			b.Name = strings.TrimSpace(strings.TrimPrefix(line, headerName))
			section = ""
			open = nil
			openRetirement = -1
			continue
		}
		if strings.HasPrefix(line, "#") {
			// Deeper or malformed header: not part of any brief section.
			section = ""
			open = nil
			openRetirement = -1
			continue
		}

		if !strings.HasPrefix(line, "-") {
			// Prose under a bullet is that bullet's own continuation.
			if openRetirement >= 0 {
				retirements[openRetirement].prefix += " " + line
				continue
			}
			if open != nil && len(*open) > 0 {
				(*open)[len(*open)-1] += " " + line
			}
			continue
		}

		item, ok := bullet(line)
		if !ok {
			// An empty bullet ends the one above it and carries nothing.
			open = nil
			openRetirement = -1
			continue
		}
		if section == "retired" {
			retirements = append(retirements, retirement{prefix: item, before: len(declared)})
			openRetirement = len(retirements) - 1
			open = nil
			continue
		}
		openRetirement = -1

		var list *[]string
		switch section {
		case "outcome":
			list = &b.Outcome
		case "donewhen":
			list = &b.DoneWhen
		case "nongoals":
			list = &b.NonGoals
		case "decisions":
			list = &b.Decisions
		default:
			open = nil
			continue
		}
		*list = append(*list, item)
		declared = append(declared, declaredBullet{list: list, index: len(*list) - 1})
		open = list
	}

	b.resolveRetirements(declared, retirements)
	return b
}

// declaredBullet is one bullet the brief read, in file order: the list it lives
// in and its place there. The pair is its identity: two bullets with the same
// text declared at different places are different bullets, and a retirement
// resolves to one of them, never to the text.
type declaredBullet struct {
	list  *[]string
	index int
}

// key is the bullet's identity, stable while the text around it is edited.
func (d declaredBullet) key() bulletKey {
	return bulletKey(d)
}

// text is what the bullet reads now: a wrapped bullet grew after it was read.
func (d declaredBullet) text() string {
	return (*d.list)[d.index]
}

// bulletKey identifies one declared bullet by where it was declared.
type bulletKey struct {
	list  *[]string
	index int
}

// retirement is one declaration under the Retired section: the prefix the human
// wrote and how many bullets existed before its line.
type retirement struct {
	prefix string
	before int
}

// resolveRetirements matches every declaration against the bullets declared
// before it. A prefix that names exactly one bullet retires it, and the
// non-goals drop it: the fence is built from them, and a retired non-goal must
// stop protecting. The other lists keep it, because only the non-goals feed a
// machine. No match, more than one, or one already retired becomes a problem the
// brief gate reports.
func (b *Brief) resolveRetirements(declared []declaredBullet, retirements []retirement) {
	retired := make(map[bulletKey]bool, len(retirements))
	for _, r := range retirements {
		var matches []declaredBullet
		for _, d := range declared[:r.before] {
			if strings.HasPrefix(d.text(), r.prefix) {
				matches = append(matches, d)
			}
		}
		switch {
		case len(matches) == 0:
			b.RetireProblems = append(b.RetireProblems, fmt.Sprintf("retired %q matches no bullet", r.prefix))
		case len(matches) > 1:
			texts := make([]string, len(matches))
			for i, match := range matches {
				texts[i] = match.text()
			}
			b.RetireProblems = append(b.RetireProblems, fmt.Sprintf("retired %q matches %d bullets (%s); write more characters",
				r.prefix, len(matches), strings.Join(texts, "; ")))
		case retired[matches[0].key()]:
			b.RetireProblems = append(b.RetireProblems, fmt.Sprintf("retired %q matches a bullet already retired: %s", r.prefix, matches[0].text()))
		default:
			retired[matches[0].key()] = true
			b.Retired = append(b.Retired, matches[0].text())
		}
	}
	if len(retired) == 0 {
		return
	}
	// Filter by identity, not by text: a later block may declare the same words
	// again, and that bullet was not the one retired.
	kept := b.NonGoals[:0]
	for index, goal := range b.NonGoals {
		if !retired[bulletKey{list: &b.NonGoals, index: index}] {
			kept = append(kept, goal)
		}
	}
	b.NonGoals = kept
}

// Render returns the canonical brief.md: the title when the brief has a name,
// then the four canonical English sections in the order a human reads them.
// Empty items are skipped: an empty bullet carries nothing and Parse would drop
// it anyway.
//
// It writes what a new brief is made of, not a parsed one back out: the Retired
// record is dropped, so Parse(Render(b)) round-trips every section Render writes
// and not the retirements. The brief is append-only for retirements -a
// retirement is added to the file and never re-rendered- and no live caller
// renders an existing brief: Render writes a fresh one and RenderFeature appends
// a new block to a file whose Retired section stays where it is.
func Render(b Brief) string {
	var out strings.Builder

	if name := strings.TrimSpace(b.Name); name != "" {
		out.WriteString(headerName + name + "\n\n")
	}

	out.WriteString(RenderFeature(b))

	return out.String()
}

// RenderFeature writes the four canonical sections without the title line: the
// block a second feature appends to a brief that already exists (0271). The
// sections are the ones Parse already reads, repeated, so the reader and the
// writer live on one grammar.
func RenderFeature(b Brief) string {
	var out strings.Builder

	sections := []struct {
		header string
		items  []string
	}{
		{headerOutcome, b.Outcome},
		{headerDoneWhen, b.DoneWhen},
		{headerNonGoals, b.NonGoals},
		{headerDecisions, b.Decisions},
	}

	for _, section := range sections {
		if out.Len() > 0 {
			out.WriteString("\n")
		}
		out.WriteString(section.header + "\n")
		for _, item := range section.items {
			if strings.TrimSpace(item) == "" {
				continue
			}
			out.WriteString("- " + item + "\n")
		}
	}

	return out.String()
}

// Missing returns the English labels of the required parts that are empty, in
// the order the canonical brief declares them. An empty result means the brief
// is complete enough to work from.
func (b Brief) Missing() []string {
	var missing []string
	if len(b.Outcome) == 0 {
		missing = append(missing, "what must exist")
	}
	if len(b.DoneWhen) == 0 {
		missing = append(missing, "done when")
	}
	// Non-goals are deliberately not required. The interview lets the human pick
	// none, and forcing one invents a rule they never meant; a false fence
	// violation teaches the wrong lesson. When the list is empty, fence.toml
	// explains what a rule is for instead of pretending to protect something.
	return missing
}

// bullet returns the text of a "- ..." line. An empty bullet is not a bullet:
// it carries no content the agent could act on.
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
