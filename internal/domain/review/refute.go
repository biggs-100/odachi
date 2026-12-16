package review

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/biggs-100/odachi/internal/domain/answer"
	"github.com/biggs-100/odachi/internal/domain/schema"
)

// The two things a refuter may say about one finding. There is no third: an
// answer that is not one of these two is not an answer.
const (
	// Stands means the finding survives: it is real, causal and defensible.
	Stands = "stands"
	// Refuted means the finding does not survive, and the refuter could cite the
	// evidence that shows it.
	Refuted = "refuted"
)

// Judgment is one finding's survival, with the evidence that decided it. Why is
// the price of a refutation: no citation, no refutation.
type Judgment struct {
	// ID is the finding's stable name inside the verdict: F1 is the first finding
	// the reviewer filed, F2 the second.
	ID      string `json:"id"`
	Verdict string `json:"verdict"`
	Why     string `json:"why"`
}

// CitationStatus is the one decision every refutation consumer shares. Valid is
// the only status that lends a vote; invalid and ambiguous both keep the finding
// standing.
type CitationStatus string

const (
	CitationValid     CitationStatus = "valid"
	CitationInvalid   CitationStatus = "invalid"
	CitationAmbiguous CitationStatus = "ambiguous"
)

// CitationEvidence is the candidate evidence available to check a locator. Diff
// is authoritative when present; Source is the cited file's contents when no
// diff is available. Tree binds both to the candidate the refutation names.
type CitationEvidence struct {
	Tree   string
	Diff   string
	Source string
}

// CitationInput is one refutation judgment bound to the finding it answers.
type CitationInput struct {
	FindingID    string
	Finding      Finding
	Locator      string
	DeclaredTree string
	Evidence     CitationEvidence
}

// CitationResult explains the shared decision without turning ambiguity into a
// vote. Reason is empty only for CitationValid.
type CitationResult struct {
	Status CitationStatus
	Reason string
}

var (
	lineCitation  = regexp.MustCompile(`(?:^|[\s"'` + "`" + `(\[{])([^\r\n"'` + "`" + `()\[\]{}]+?):([1-9][0-9]*)\b`)
	quoteCitation = regexp.MustCompile(`(?:^|[\s"'` + "`" + `(\[{])([^\r\n"'` + "`" + `()\[\]{}]+?)(?:\s*:\s*|\s+)(?:"([^"\n]+)"|'([^'\n]+)'|` + "`([^`\n]+)`" + `)`)
)

// SealedFrom is the schema from which a refutation's `at` is the instant this
// clone sealed the file and the refuter's own hour, when it disagrees, is kept in
// DeclaredAt. A file written under it carries a time nothing can attribute: it is
// either the refuter's word or the clock of the clone that stored it, and no field
// says which (0291).
const SealedFrom = 8

// Refutation is the refuter's answer about one verdict. It is stored beside the
// verdict, named after the same tree, and written once.
type Refutation struct {
	// Schema is the version of this file's shape, stamped by the tool. The
	// refutation was the fourth strict decoder and the only one with no number to
	// announce itself: without it, the next field it gains reads as an unknown key
	// in every binary older than the change (0291).
	Schema int    `json:"schema"`
	Tree   string `json:"tree"`
	// Refuter names the account that answered. The quorum counts accounts, so two
	// answers from one name are one opinion written twice.
	Refuter string `json:"refuter,omitempty"`
	// At is the instant the tool sealed this file: the clock of the clone that
	// wrote it, never the refuter's word. A refutation stored before SealedFrom
	// carries the refuter's own time here, and nothing can tell the two apart; the
	// field is honest from the schema that introduced DeclaredAt onwards.
	At string `json:"at"`
	// DeclaredAt is the time the refuter wrote, kept only when it parses and
	// disagrees with At. A refuter that claims a round hour is evidence about the
	// refuter, and dropping it would erase the only trace of a wrong clock.
	DeclaredAt string `json:"declared_at,omitempty"`
	// Evidence is the candidate diff this answer was judged against. A refutation
	// is evidence, and a citation nobody can re-read against the bytes is a
	// sentence: the file carries what it cited so a later candidate that inherits
	// the row does not depend on a prompt the store prunes.
	Evidence    string     `json:"evidence,omitempty"`
	Refutations []Judgment `json:"refutations"`
}

// The two shapes a stored document can have. They share no key and both are
// decoded strictly, so the discriminator is unambiguous.
const (
	// KindVerdict is a review verdict.
	KindVerdict = "verdict"
	// KindRefutation is a refuter's answer.
	KindRefutation = "refutation"
	// KindUnknown is neither.
	KindUnknown = ""
)

// FindingIDs names the findings in the order the reviewer filed them. The ids are
// positions, so they do not move when a human re-reads the same file.
func FindingIDs(findings []Finding) []string {
	ids := make([]string, 0, len(findings))
	for i := range findings {
		ids = append(ids, findingID(i))
	}
	return ids
}

// findingID is the id of the finding at index i.
func findingID(i int) string {
	return "F" + strconv.Itoa(i+1)
}

// ParseRefutation reads a refuter's answer, or a stored refutation: the stored
// document is the answer plus the two facts the tool stamps, so both decode with
// the same function.
//
// The object is located first, because a refuter that narrates before or after
// its answer still answered; decoding the object itself is strict -an unknown
// field is refused- because a refutation the tool half-understands could lift a
// block on evidence nobody can point at.
func ParseRefutation(data []byte) (Refutation, error) {
	text := strings.TrimSpace(string(data))
	if text == "" {
		return Refutation{}, errors.New("the refutation is empty: there is nothing to save")
	}

	object, ok := answer.LastObject(text)
	if !ok {
		return Refutation{}, errors.New("the refutation is not valid JSON: the answer carries no JSON object")
	}

	// Compatibility is the first decision: a record from a newer odachi must
	// receive the upgrade instruction before its citations or unknown fields can
	// be mistaken for damage.
	var head struct {
		Schema int `json:"schema"`
	}
	if json.Unmarshal([]byte(object), &head) == nil {
		if _, err := schema.Read(head.Schema); err != nil {
			return Refutation{}, fmt.Errorf("the refutation cannot be read: %w", err)
		}
	}

	decoder := json.NewDecoder(strings.NewReader(object))
	decoder.DisallowUnknownFields()

	var parsed Refutation
	if err := decoder.Decode(&parsed); err != nil {
		return Refutation{}, fmt.Errorf("the refutation is not valid JSON: %s", oneLine(err.Error()))
	}

	for i, judgment := range parsed.Refutations {
		if strings.TrimSpace(judgment.ID) == "" {
			return Refutation{}, fmt.Errorf("refutation %d does not say id: each answer names the finding it judges", i+1)
		}
		switch judgment.Verdict {
		case Stands, Refuted:
		default:
			return Refutation{}, fmt.Errorf("the refutation of %s says verdict %q; the only values are %q and %q",
				judgment.ID, judgment.Verdict, Stands, Refuted)
		}
		if judgment.Verdict == Refuted {
			result := ValidateCitation(CitationInput{FindingID: judgment.ID, Locator: judgment.Why})
			if result.Status == CitationInvalid {
				return Refutation{}, fmt.Errorf("the refutation of %s: %s", judgment.ID, result.Reason)
			}
		}
	}

	if parsed.Schema == 0 {
		// A refutation written before the field existed: answered as the first
		// schema, so a caller never compares against "no version".
		parsed.Schema = schema.First
	}
	if parsed.Refutations == nil {
		parsed.Refutations = []Judgment{}
	}
	return parsed, nil
}

// RenderRefutation writes the canonical refutation file: indented JSON, an empty
// array instead of null, and a trailing newline. Two renders of the same
// refutation are the same bytes.
func RenderRefutation(r Refutation) []byte {
	canonical := r
	if canonical.Refutations == nil {
		canonical.Refutations = []Judgment{}
	}

	data, err := json.MarshalIndent(canonical, "", "  ")
	if err != nil {
		// Unreachable: every field is a string or a slice of structs of strings.
		return []byte("{}\n")
	}
	return append(data, '\n')
}

// SealRefutation completes a refuter's answer into the document that is stored:
// it validates every id against the findings that actually block, stamps the
// tree and the instant, and applies the one rule the whole verb exists for.
//
// A blocking finding the refuter did not answer stands. A refutation with no
// evidence is not a refutation. Doubt always votes for keeping the finding.
func SealRefutation(r Refutation, findings []Finding, evidence CitationEvidence, now time.Time) (Refutation, error) {
	tree := strings.TrimSpace(evidence.Tree)
	if tree == "" {
		return Refutation{}, errors.New("there is no tree: I cannot save a refutation that does not say what it refuted")
	}
	if declared := strings.TrimSpace(r.Tree); declared != "" && declared != tree {
		return Refutation{}, fmt.Errorf("the refutation is from tree %s and this tree is %s: matching finding ids do not bind evidence to another candidate", declared, tree)
	}
	if strings.TrimSpace(r.Tree) == "" {
		r.Tree = tree
	}
	for i := range r.Refutations {
		r.Refutations[i] = normalized(r.Refutations[i], strings.TrimSpace(r.Refutations[i].ID))
	}
	// The refuter judged the shown diff its prompt carried, markers included:
	// clipped long lines (0493) and generated files summarized (0494). Seal
	// against that shown text and store it, so a quote of the cut or of the
	// summary seals and the sealed evidence is the same text inheritance
	// will check against.
	evidence.Diff = shownDiff(evidence.Diff)
	if err := r.validateCitationResults(findings, evidence); err != nil {
		return Refutation{}, err
	}

	blocking := blockingIDs(findings)

	answered := make(map[string]Judgment, len(r.Refutations))
	for _, judgment := range r.Refutations {
		id := strings.TrimSpace(judgment.ID)
		if _, ok := blocking[id]; !ok {
			return Refutation{}, fmt.Errorf(
				"the refutation talks about %s, which is not a causal BLOCKER or CRITICAL of this verdict: the refuter can only judge the ones that block", id)
		}
		if _, twice := answered[id]; twice {
			return Refutation{}, fmt.Errorf("the refutation repeats %s: one answer per finding", id)
		}
		switch judgment.Verdict {
		case Stands, Refuted:
		default:
			return Refutation{}, fmt.Errorf("the refutation of %s says verdict %q; the only values are %q and %q",
				id, judgment.Verdict, Stands, Refuted)
		}
		answered[id] = normalized(judgment, id)
	}

	sealed := Refutation{
		Schema:      schema.Current,
		Tree:        tree,
		Refuter:     strings.TrimSpace(r.Refuter),
		At:          stamp(now),
		DeclaredAt:  declared(r.At, now),
		Evidence:    evidence.Diff,
		Refutations: make([]Judgment, 0, len(blocking)),
	}
	// A draft that already carries a claim is one this tool sealed before, and then
	// its At is the stamp this tool wrote -not the refuter's word-. Reading that as
	// a claim would print "the refuter wrote" a time the clone wrote and would drop
	// the claim the first seal read, so the preserved field decides, not the empty
	// one: the answer is not allowed to depend on how far apart the two seals fell
	// (0291).
	if claim := strings.TrimSpace(r.DeclaredAt); claim != "" {
		sealed.DeclaredAt = claim
	}
	// The stored record is in the verdict's file order and covers every blocking
	// finding, so a reader a month later sees the whole question and not just the
	// half the refuter answered.
	for i := range findings {
		id := findingID(i)
		if _, ok := blocking[id]; !ok {
			continue
		}
		judgment, ok := answered[id]
		if !ok {
			judgment = Judgment{ID: id, Verdict: Stands, Why: "no answer from the refuter: the finding stands"}
		}
		sealed.Refutations = append(sealed.Refutations, judgment)
	}
	return sealed, nil
}

// ValidateCitation is the single decision used by parsing, sealing, inheritance
// and the check gate. Every locator in the prose is considered: the first
// evidence-valid candidate wins, ambiguity survives when no candidate can be
// decided, and invalid is returned only when every candidate contradicts the
// available evidence.
func ValidateCitation(in CitationInput) CitationResult {
	candidates := parseCitationsForFinding(in.Locator, in.Finding.Path)
	if len(candidates) == 0 {
		if located, ok := parseCitation(in.Locator); ok {
			candidates = append(candidates, located)
		}
	}
	if len(candidates) == 0 {
		if path := strings.TrimSpace(in.Finding.Path); path != "" {
			return CitationResult{CitationInvalid, fmt.Sprintf("needs a citation: use %s:%d or %s plus a quoted fragment from the candidate", path, max(in.Finding.Line, 1), path)}
		}
		return CitationResult{CitationInvalid, "needs a citation: use path:line or a path plus a quoted candidate fragment"}
	}

	invalid := CitationResult{Status: CitationInvalid}
	ambiguous := CitationResult{}
	for _, located := range candidates {
		result := validateLocatedCitation(in, located)
		switch result.Status {
		case CitationValid:
			return result
		case CitationAmbiguous:
			if ambiguous.Status == "" {
				ambiguous = result
			}
		default:
			if invalid.Reason == "" {
				invalid = result
			}
		}
	}
	if ambiguous.Status != "" {
		return ambiguous
	}
	return invalid
}

func validateLocatedCitation(in CitationInput, located citation) CitationResult {
	if path := strings.TrimSpace(in.Finding.Path); path != "" && RowPath(located.path) != RowPath(path) {
		return CitationResult{CitationInvalid, fmt.Sprintf("cites %s, but the finding is about %s", located.path, path)}
	}
	if strings.TrimSpace(in.FindingID) == "" || strings.TrimSpace(in.Finding.Path) == "" {
		return CitationResult{CitationAmbiguous, "ambiguous: the finding identity or path is missing"}
	}
	declared := strings.TrimSpace(in.DeclaredTree)
	available := strings.TrimSpace(in.Evidence.Tree)
	if declared == "" || available == "" {
		return CitationResult{CitationAmbiguous, "ambiguous: the declared or available evidence tree is missing"}
	}
	if declared != available {
		return CitationResult{CitationInvalid, fmt.Sprintf("the refutation names tree %s, but the available evidence is tree %s", declared, available)}
	}

	diff := in.Evidence.Diff
	source := in.Evidence.Source
	if strings.TrimSpace(diff) == "" && strings.TrimSpace(source) == "" {
		return CitationResult{CitationAmbiguous, "ambiguous: the candidate diff and source evidence are missing or empty"}
	}

	if located.line > 0 {
		if strings.TrimSpace(diff) != "" {
			file, known, checkable := citationDiffFile(diff, located.path)
			if !checkable {
				return CitationResult{CitationAmbiguous, "ambiguous: the candidate diff cannot be read"}
			}
			if !known {
				return CitationResult{CitationInvalid, fmt.Sprintf("cites %s, which is not in the available candidate diff", located.path)}
			}
			if !diffHasLine(file.text, located.line) {
				return CitationResult{CitationInvalid, fmt.Sprintf("cites %s:%d, which is not a checkable line in the candidate", located.path, located.line)}
			}
		} else if !sourceHasLine(source, located.line) {
			return CitationResult{CitationInvalid, fmt.Sprintf("cites %s:%d, which is not a line in the available source", located.path, located.line)}
		}
		return CitationResult{Status: CitationValid}
	}

	quote := strings.TrimSpace(located.quote)
	if strings.TrimSpace(diff) != "" {
		file, known, checkable := citationDiffFile(diff, located.path)
		if !checkable {
			return CitationResult{CitationAmbiguous, "ambiguous: the candidate diff cannot be read"}
		}
		if !known {
			return CitationResult{CitationInvalid, fmt.Sprintf("cites %s, which is not in the available candidate diff", located.path)}
		}
		// The evidence may carry either era's text - the raw diff a refutation
		// sealed before the shown text existed, or the shown diff the prompt
		// has carried since (long lines clipped, generated files summarized):
		// a quote validates against the form it was taken from.
		candidate := candidateDiffText(file.text)
		shown := candidateDiffText(shownDiff(file.text))
		if !strings.Contains(candidate, quote) && !strings.Contains(clipLongLines(candidate), quote) && !strings.Contains(shown, quote) {
			return CitationResult{CitationInvalid, fmt.Sprintf("quotes %q, which is not a fragment in the candidate's %s", quote, located.path)}
		}
	} else if !strings.Contains(source, quote) {
		return CitationResult{CitationInvalid, fmt.Sprintf("quotes %q, which is not a fragment in the available source for %s", quote, located.path)}
	}
	return CitationResult{Status: CitationValid}
}

// NovelCitation reports whether the locator is a valid citation against the
// current evidence whose cited content is absent from the predecessor
// evidence (0500 correction). Presence in the current cumulative diff is
// not novelty — a predecessor's own line or fragment still stands there —
// so a parrot repeating the locator it was handed validates against the
// current evidence and against the predecessor's alike, and only content
// the predecessor never showed counts as new. For a path:line citation the
// content is that line's text in the current diff, compared without its
// diff role prefix — added there, context here, or the reverse is the
// same content, not new evidence (0500 correction 6); for a quoted
// fragment it is the quote itself. No predecessor evidence at all
// contradicts nothing, so validity against the current evidence decides.
func NovelCitation(in CitationInput, predecessor CitationEvidence) bool {
	return NovelCitationFor(in, predecessor, "")
}

// NovelCitationFor is NovelCitation about one dismissed record: a novel
// citation only yields for that record when it pertains to the record's
// locus or content (0500 correction 19) — a quoted fragment tied when
// its containing current line is the finding's own line or its content
// overlaps the record's anchor. An appended quote from an unrelated line
// of the same file validates anywhere in that file's diff yet proves
// nothing about this row.
func NovelCitationFor(in CitationInput, predecessor CitationEvidence, recordAnchor string) bool {
	candidates := parseCitationsForFinding(in.Locator, in.Finding.Path)
	if len(candidates) == 0 {
		if located, ok := parseCitation(in.Locator); ok {
			candidates = append(candidates, located)
		}
	}
	for _, located := range candidates {
		if !tiedToFinding(located, in.Finding) {
			continue
		}
		if validateLocatedCitation(in, located).Status != CitationValid {
			continue
		}
		if located.line == 0 && !quoteTiedToRecord(located, in, recordAnchor) {
			continue
		}
		if citedAbsent(located, in, predecessor, recordAnchor) {
			return true
		}
	}
	return false
}

// quoteTiedToRecord reports whether a quoted fragment pertains to the
// dismissed record: its containing line in the current evidence is the
// finding's own line, or its normalized content matches the record's
// anchor under AnchorsMatch — the one predicate both matching seams
// share (0500 correction 20).
func quoteTiedToRecord(located citation, in CitationInput, recordAnchor string) bool {
	if start, ok := quoteContainingLine(located, in.Evidence); ok {
		// The quote spans consecutive candidate lines from its first;
		// it pertains to this row when the finding's line falls inside
		// that span (a multi-line fragment need not start on it).
		span := strings.Count(strings.TrimSpace(stripDiffRoles(located.quote)), "\n") + 1
		if in.Finding.Line >= start && in.Finding.Line < start+span {
			return true
		}
	}
	quote := anchorOf(located, in.Evidence)
	if quote == "" || strings.TrimSpace(recordAnchor) == "" {
		return false
	}
	return AnchorsMatch(quote, recordAnchor)
}

// minContainedAnchorRunes bounds anchor containment, the one rule both
// seams share (0500 corrections 19-20, refined 26): a proper substring
// counts as the same cited content only when the shorter anchor is
// DISTINCTIVE — at least this many runes AND at least two words. Below
// it, or as a single generic word at any length ('nuevo', 'return',
// 'password'), anchors appear inside countless unrelated lines and must
// not nominate a dismissal; exact equality always matches, at any
// length.
const minContainedAnchorRunes = 8

// AnchorsMatch reports whether two cited-content anchors name the same
// defect content: exact equality always, or proper containment either
// way when the shorter anchor is distinctive (minContainedAnchorRunes
// runes and two words) and sits at word boundaries in the longer —
// 'el turno' inside 'retorna pierde el turno siempre' matches;
// 'return' inside 'return err' does not. This is the single
// distinctive-containment predicate: dismissal matching and quote tying
// both go through it (0500 corrections 20, 26).
func AnchorsMatch(a, b string) bool {
	if a == b {
		return a != ""
	}
	shorter, longer := a, b
	if len([]rune(a)) > len([]rune(b)) {
		shorter, longer = b, a
	}
	if !distinctiveAnchor(shorter) {
		return false
	}
	return containsAligned(longer, shorter)
}

// quoteMatchesAnchor reports whether a normalized quoted fragment reads
// as the matched record's own shown content: equal to the record anchor,
// or a distinctive fragment contained in it at word boundaries — the
// quote direction of AnchorsMatch only (0500 correction 28). A quote
// extending BEYOND the anchor carries new content and does not match
// here; the evidence forms below judge that extension.
func quoteMatchesAnchor(normalizedQuote, recordAnchor string) bool {
	if normalizedQuote == recordAnchor {
		return normalizedQuote != ""
	}
	if distinctiveAnchor(normalizedQuote) && containsAligned(recordAnchor, normalizedQuote) {
		return true
	}
	// Clipped storage (0500 correction 29): the stored anchor is the
	// shown prefix of its line, clipped by anchorOf — so compare clipped
	// forms symmetrically. A full quote whose per-line clipped prefix
	// equals (or sits inside) the clipped anchor reads present; a quote
	// extending beyond an UNCLIPPED anchor still does not, because its
	// clipped form contains the anchor rather than sitting inside it.
	clippedQuote := clippedQuotePrefix(normalizedQuote)
	clippedAnchor := clippedQuotePrefix(recordAnchor)
	if clippedQuote == clippedAnchor {
		return clippedQuote != ""
	}
	return distinctiveAnchor(clippedQuote) && containsAligned(clippedAnchor, clippedQuote)
}

// containsAligned reports whether shorter occurs in longer at a word
// boundary on both ends of the contained span.
func containsAligned(longer, shorter string) bool {
	for at := 0; ; {
		idx := strings.Index(longer[at:], shorter)
		if idx < 0 {
			return false
		}
		start := at + idx
		end := start + len(shorter)
		if wordBoundary(longer, start) && wordBoundaryEnd(longer, end) {
			return true
		}
		at = start + 1
	}
}

// distinctiveAnchor reports whether a contained anchor is distinctive
// enough to nominate by substring: at least minContainedAnchorRunes
// runes and at least two words. A single word, however long, is generic
// vocabulary, not a defect's content (0500 correction 26).
func distinctiveAnchor(s string) bool {
	if len([]rune(s)) < minContainedAnchorRunes {
		return false
	}
	return len(strings.Fields(s)) >= 2
}

func wordBoundary(text string, at int) bool {
	if at <= 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(text[:at])
	return !isWordRune(r)
}

func wordBoundaryEnd(text string, at int) bool {
	if at >= len(text) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(text[at:])
	return !isWordRune(r)
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// quoteContainingLine finds the new-file line of the first candidate line
// whose bare content carries the quote's first normalized line, in the
// evidence the citation validated against.
func quoteContainingLine(located citation, evidence CitationEvidence) (int, bool) {
	quoteLines := strings.Split(stripDiffRoles(located.quote), "\n")
	if len(quoteLines) == 0 {
		return 0, false
	}
	first := strings.TrimSpace(quoteLines[0])
	if first == "" {
		return 0, false
	}
	if strings.TrimSpace(evidence.Diff) != "" {
		file, known, checkable := citationDiffFile(evidence.Diff, located.path)
		if !known || !checkable {
			return 0, false
		}
		current := 0
		inHunk := false
		for raw := range strings.SplitSeq(strings.ReplaceAll(file.text, "\r\n", "\n"), "\n") {
			if strings.HasPrefix(raw, "@@ ") {
				start, ok := hunkStart(raw)
				if !ok {
					inHunk = false
					continue
				}
				current, inHunk = start, true
				continue
			}
			if !inHunk || raw == "" {
				continue
			}
			switch raw[0] {
			case '+', ' ':
				if strings.Contains(raw[1:], first) {
					return current, true
				}
				current++
			case '-', '\\':
			}
		}
		return 0, false
	}
	for i, line := range strings.Split(strings.TrimSuffix(strings.ReplaceAll(evidence.Source, "\r\n", "\n"), "\n"), "\n") {
		if strings.Contains(line, first) {
			return i + 1, true
		}
	}
	return 0, false
}

// tiedToFinding reports whether a citation pertains to the finding's own
// locus (0500 correction 18): a quoted fragment anchored to the finding's
// path, or a path:line locator naming the finding's exact line. A novel
// citation appended beside the row's own locator — another line, another
// defect — does not yield for this row, however new its content is.
func tiedToFinding(located citation, finding Finding) bool {
	if RowPath(located.path) != RowPath(finding.Path) {
		return false
	}
	if located.line == 0 {
		return true
	}
	return located.line == finding.Line
}

// citedAbsent reports whether what a validated citation points at does not
// appear in the predecessor evidence, in either of the forms evidence
// takes (raw diff, shown diff, or source text).
func citedAbsent(located citation, in CitationInput, predecessor CitationEvidence, recordAnchor string) bool {
	// The matched record's stored anchor is predecessor-shown content
	// (0500 correction 28): quoting it back — equal to it, or a
	// distinctive fragment contained in it — is present by construction,
	// even when no predecessor evidence survives to search. The quote
	// CONTAINING the anchor does not count: its extension beyond the
	// anchor is new content, judged absent through the forms below.
	if located.line == 0 {
		if ra := strings.TrimSpace(recordAnchor); ra != "" && quoteMatchesAnchor(strings.TrimSpace(stripDiffRoles(located.quote)), ra) {
			return false
		}
	}
	if strings.TrimSpace(predecessor.Diff) == "" && strings.TrimSpace(predecessor.Source) == "" {
		// No predecessor evidence to compare against — the human-dismissal
		// shape, whose sidecar carries no diff and whose prompt may be
		// pruned (0500 correction 3). A repeated path:line locator proves
		// nothing there: it may have been handed over verbatim. Only a
		// quoted fragment — content the successor itself quotes from the
		// current diff — counts as new evidence in that shape.
		return located.line == 0 && strings.TrimSpace(located.quote) != ""
	}
	texts := []string{predecessor.Diff, candidateDiffText(predecessor.Diff), candidateDiffText(shownDiff(predecessor.Diff)), predecessor.Source}

	// Era-tolerant needles (0500 correction 2): predecessor evidence sealed
	// since 0493 is the shown form, where a line over the limit survives
	// only clipped — first the limit's runes plus the marker naming its
	// length. The raw current line therefore never matches its own clipped
	// predecessor form, so presence is also tested in the clipped form,
	// built by the one clipLongLines helper shownDiff itself uses.
	var needles []string
	quoteBare := ""
	if located.line > 0 {
		full, bare, ok := citedLineContent(located, in.Evidence)
		if !ok || strings.TrimSpace(full) == "" {
			return false
		}
		// Role-insensitive (0500 correction 6), clip-form-insensitive
		// (correction 7), and trimmed at the ends (correction 24): every
		// bare form matches the same line in any predecessor role, the
		// clipped full line matches its shown form in the same role, and
		// the content prefixes match the clipped form in the opposite
		// role — both spellings, because trimming an indented line
		// shifts its prefix past what the predecessor showed (correction
		// 25). Internal whitespace stays exact.
		needles = append([]string{clipLongLines(full)}, bareForms(bare)...)
	} else {
		quote := strings.TrimSpace(located.quote)
		if quote == "" {
			return false
		}
		// Clip-form-insensitive (0500 correction 21), per line
		// (correction 22): a bare quote of an unchanged long line never
		// matches its clipped predecessor form whole, in either role —
		// the bare clipped prefix does, exactly as the locator branch's
		// clippedContentPrefix needle, applied line by line so a new
		// line deep in a multi-line fragment still reads absent.
		bare := strings.TrimSpace(stripDiffRoles(quote))
		quoteBare = bare
		// Trimmed per line too (0500 correction 24): the same ends-only
		// normalization anchors use, applied to every bare form searched.
		needles = []string{quote, clipLongLines(quote), clippedQuotePrefix(bare), trimLines(bare), clippedQuotePrefix(trimLines(bare))}
	}
	for _, text := range texts {
		for _, needle := range needles {
			if needle != "" && strings.Contains(text, needle) {
				return false
			}
		}
		// A generated file's shown form is its summary line, content
		// omitted (0494): for a path:line citation the summary naming
		// the cited path is how that line was shown, so it counts as
		// already present however the raw content compares (0500
		// correction 9). Quoted fragments keep the semantics above.
		if located.line > 0 && generatedSummaryNames(text, located.path) {
			return false
		}
	}
	// Role-insensitive quote comparison (0500 correction 8): a multi-line
	// fragment whose lines flipped diff role between the diffs — context
	// here, added there, or the reverse — is the same evidence, so the
	// quote and each predecessor text are also compared with one leading
	// diff-role marker stripped per line. Path:line needles above already
	// compare bare content; this is the same normalization for quotes.
	if located.line == 0 {
		if normalized := trimLines(stripDiffRoles(strings.TrimSpace(located.quote))); strings.TrimSpace(normalized) != "" {
			for _, text := range texts {
				// The clipped prefix too (0500 corrections 21-22): a bare
				// long quote matches the clipped predecessor line once
				// both sides are role-stripped and prefix-clipped per
				// line, as clipLongLines itself clips per line.
				if stripped := stripDiffRoles(text); strings.Contains(stripped, normalized) || strings.Contains(stripped, clippedQuotePrefix(normalized)) {
					return false
				}
			}
		}
		// Per-line presence (0500 correction 23): a multi-line quote whose
		// first line survives only clipped in the predecessor evidence
		// has the marker between its lines, so no whole-quote needle
		// matches — but every line present under some form means the
		// fragment as a whole was already shown.
		if quoteLinesPresent(quoteBare, texts) {
			return false
		}
	}
	return true
}

// quoteLinesPresent reports whether every content line of a bare quoted
// fragment appears in predecessor evidence under some form: whole line
// in a role-stripped text, or its clipped prefix there (the shown form
// of a long line, marker and all, contains that prefix in either role).
// One absent line makes the fragment novel — the guard correction 22
// pinned for genuinely new successor lines.
func quoteLinesPresent(bare string, texts []string) bool {
	stripped := make([]string, len(texts))
	for i, text := range texts {
		stripped[i] = stripDiffRoles(text)
	}
	for _, rawLine := range strings.Split(bare, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		present := false
		for _, text := range stripped {
			if strings.Contains(text, line) || strings.Contains(text, clippedContentPrefix(line)) {
				present = true
				break
			}
		}
		if !present {
			return false
		}
	}
	return true
}

// trimLines trims trailing and leading whitespace on every line: the
// ends-only normalization anchors already use, applied line by line so
// quote presence compares the same trimmed content (0500 correction
// 24). Internal whitespace runs stay exact.
func trimLines(text string) string {
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.Join(lines, "\n")
}

// stripDiffRoles removes one leading diff-role marker ('+', '-' or ' ')
// from every line: the same content in either role normalizes to the same
// text, so a role-flipped fragment compares equal to what the
// predecessor showed (0500 correction 8).
func stripDiffRoles(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" && (line[0] == '+' || line[0] == '-' || line[0] == ' ') {
			lines[i] = line[1:]
		}
	}
	return strings.Join(lines, "\n")
}

// clippedQuotePrefix clips a possibly multi-line quote's bare content
// per line, the way clipLongLines clips each shown line (0500
// correction 22): a whole-string prefix would let a fragment whose later
// lines are new match on its unchanged head alone.
func clippedQuotePrefix(bare string) string {
	lines := strings.Split(bare, "\n")
	for i, line := range lines {
		lines[i] = clippedContentPrefix(line)
	}
	return strings.Join(lines, "\n")
}

// bareForms is the one needle set for a cited line's bare content, in
// untrimmed and trimmed spellings, each whole and clipped-prefix form
// (0500 correction 25): trimming first shifts an indented long line's
// prefix beyond the payload a clipped predecessor line ever showed, so
// both spellings must be searched — the same set the quote branch
// carries per line.
func bareForms(bare string) []string {
	trimmed := strings.TrimSpace(bare)
	return []string{bare, trimmed, clippedContentPrefix(bare), clippedContentPrefix(trimmed)}
}

// clippedContentPrefix is the leading content a clipped diff line can
// show in either role: shownDiff clips the prefixed line at
// longLineChars, so at most longLineChars-1 payload runes survive — this
// prefix is a substring of the clipped form whatever marker the
// predecessor's role prefix produced (0500 correction 7).
func clippedContentPrefix(bare string) string {
	runes := []rune(bare)
	if len(runes) <= longLineChars-1 {
		return bare
	}
	return string(runes[:longLineChars-1])
}

// citedLineContent reads the text of one new-file line from the evidence
// the citation validated against, in both spellings novelty compares: the
// whole diff line with its role prefix — whose clipped form is exactly
// what shownDiff sealed, marker count and all (0500 correction 2) — and
// the bare content without the prefix, which is the same line whatever
// role (added, context) either diff gave it (0500 correction 6). A source
// line has no prefix, so both spellings are the line itself.
func citedLineContent(located citation, evidence CitationEvidence) (full, bare string, ok bool) {
	if strings.TrimSpace(evidence.Diff) != "" {
		file, known, checkable := citationDiffFile(evidence.Diff, located.path)
		if !known || !checkable {
			return "", "", false
		}
		current := 0
		inHunk := false
		for raw := range strings.SplitSeq(strings.ReplaceAll(file.text, "\r\n", "\n"), "\n") {
			if strings.HasPrefix(raw, "@@ ") {
				start, ok := hunkStart(raw)
				if !ok {
					inHunk = false
					continue
				}
				current, inHunk = start, true
				continue
			}
			if !inHunk || raw == "" {
				continue
			}
			switch raw[0] {
			case '+', ' ':
				if current == located.line {
					return raw, raw[1:], true
				}
				current++
			case '-', '\\':
			}
		}
		return "", "", false
	}
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(evidence.Source, "\r\n", "\n"), "\n"), "\n")
	if located.line < 1 || located.line > len(lines) {
		return "", "", false
	}
	line := lines[located.line-1]
	return line, line, true
}

// CitationAnchor is the content anchor of a finding's citation: the
// normalized cited content — a quoted fragment with diff roles stripped,
// or the bare content of the cited line in the given evidence — clipped
// to the prefix a shown line can carry. Two findings citing the same
// content anchor to the same string whatever lens, severity, blob or
// line number each arrived with (0500 correction 10). Empty when the
// finding cites nothing the evidence can read.
func CitationAnchor(finding Finding, evidence CitationEvidence) string {
	candidates := parseCitationsForFinding(finding.Why, finding.Path)
	if len(candidates) == 0 {
		if located, ok := parseCitation(finding.Why); ok && RowPath(located.path) == RowPath(finding.Path) {
			candidates = append(candidates, located)
		}
	}
	for _, located := range candidates {
		if anchor := anchorOf(located, evidence); anchor != "" {
			return anchor
		}
	}
	for _, ref := range finding.Proof {
		pathPart, linePart, ok := strings.Cut(ref, ":")
		if !ok || RowPath(pathPart) != RowPath(finding.Path) {
			continue
		}
		line, err := strconv.Atoi(strings.TrimSpace(linePart))
		if err != nil || line <= 0 {
			continue
		}
		if anchor := anchorOf(citation{path: pathPart, line: line}, evidence); anchor != "" {
			return anchor
		}
	}
	// No citation anywhere: the finding's own line in this evidence is its
	// anchor — a predecessor row that cited nothing still names the content
	// its line carried when it was judged (0500 correction 10).
	if finding.Line > 0 {
		if anchor := anchorOf(citation{path: finding.Path, line: finding.Line}, evidence); anchor != "" {
			return anchor
		}
	}
	return ""
}

// anchorOf normalizes one citation's content: a quote with diff roles
// stripped per line, a cited line's bare content — either way clipped to
// the prefix a shown line can carry, so clipped and raw forms of the
// same content anchor alike.
func anchorOf(located citation, evidence CitationEvidence) string {
	if located.line > 0 {
		_, bare, ok := citedLineContent(located, evidence)
		if !ok {
			return ""
		}
		return clippedContentPrefix(strings.TrimSpace(bare))
	}
	return clippedContentPrefix(strings.TrimSpace(stripDiffRoles(located.quote)))
}

// CitationResults applies ValidateCitation to every refuted judgment. Stands and
// unanswered rows lend no votes and need no locator.
func (r Refutation) CitationResults(findings []Finding, evidence CitationEvidence) []CitationResult {
	blocking := make(map[string]Finding, len(findings))
	for _, entry := range blockingFindings(findings) {
		blocking[entry.id] = entry.finding
	}
	var results []CitationResult
	for _, judgment := range r.Refutations {
		if judgment.Verdict != Refuted {
			continue
		}
		id := strings.TrimSpace(judgment.ID)
		finding, ok := blocking[id]
		if !ok {
			results = append(results, CitationResult{CitationInvalid, fmt.Sprintf("the refutation talks about %s, which is not a causal BLOCKER or CRITICAL of this verdict", id)})
			continue
		}
		result := ValidateCitation(CitationInput{
			FindingID:    id,
			Finding:      finding,
			Locator:      judgment.Why,
			DeclaredTree: r.Tree,
			Evidence:     evidence,
		})
		if result.Reason != "" {
			result.Reason = "the refutation of " + id + ": " + result.Reason
		}
		results = append(results, result)
	}
	return results
}

func (r Refutation) validateCitationResults(findings []Finding, evidence CitationEvidence) error {
	for _, result := range r.CitationResults(findings, evidence) {
		if result.Status != CitationValid {
			return errors.New(result.Reason)
		}
	}
	return nil
}

// citation is the concrete locator carried inside why. The persisted shape stays
// unchanged: a path and line, or a path and a quoted candidate fragment.
type citation struct {
	path  string
	line  int
	quote string
}

// parseCitation reads path:line or path "quoted fragment" from why without
// changing the persisted shape.
func parseCitation(why string) (citation, bool) {
	if match := lineCitation.FindStringSubmatch(why); len(match) == 3 {
		if line, err := strconv.Atoi(match[2]); err == nil && line > 0 {
			return citation{path: strings.TrimSpace(match[1]), line: line}, true
		}
	}
	match := quoteCitation.FindStringSubmatch(why)
	if len(match) != 5 {
		return citation{}, false
	}
	for _, quote := range match[2:] {
		if strings.TrimSpace(quote) != "" {
			return citation{path: strings.TrimSpace(match[1]), quote: quote}, true
		}
	}
	return citation{}, false
}

// parseCitationsForFinding captures every locator anchored to the exact finding
// path, including paths with spaces. Evaluation decides which mention is useful;
// parsing never lets an earlier quoted mention hide a later valid line.
func parseCitationsForFinding(why, path string) []citation {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	var candidates []citation
	for at := 0; at < len(why); {
		rel := strings.Index(why[at:], path)
		if rel < 0 {
			break
		}
		start := at + rel
		at = start + len(path)
		if start > 0 && !citationBoundary(why[start-1]) {
			continue
		}
		if located, ok := parseCitationTail(path, why[at:]); ok {
			candidates = append(candidates, located)
		}
	}
	return candidates
}

func parseCitationTail(path, tail string) (citation, bool) {
	tail = strings.TrimLeftFunc(tail, func(r rune) bool { return r == ' ' || r == '\t' || r == '\r' || r == '\n' })
	if rest, ok := strings.CutPrefix(tail, ":"); ok {
		tail = strings.TrimSpace(rest)
		end := 0
		for end < len(tail) && tail[end] >= '0' && tail[end] <= '9' {
			end++
		}
		if end > 0 && (end == len(tail) || !citationWord(tail[end])) {
			if line, err := strconv.Atoi(tail[:end]); err == nil && line > 0 {
				return citation{path: path, line: line}, true
			}
		}
	}
	if tail == "" {
		return citation{}, false
	}
	close := tail[0]
	if close != '"' && close != '\'' && close != '`' {
		return citation{}, false
	}
	if end := strings.IndexByte(tail[1:], close); end >= 0 && strings.TrimSpace(tail[1:end+1]) != "" {
		return citation{path: path, quote: tail[1 : end+1]}, true
	}
	return citation{}, false
}

func citationBoundary(b byte) bool {
	switch b {
	case ' ', '\t', '\r', '\n', '"', '\'', '`', '(', '[', '{':
		return true
	default:
		return false
	}
}

func citationWord(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_'
}

// citationDiffFile answers whether the diff is readable and whether it carries
// the cited path. An unreadable diff is insufficient evidence, not a contradiction.
func citationDiffFile(diff, path string) (diffFile, bool, bool) {
	files, err := diffFiles(diff)
	if err != nil {
		return diffFile{}, false, false
	}
	for _, file := range files {
		if RowPath(file.path) == RowPath(path) {
			if !hasReadableHunk(file.text) {
				return file, true, false
			}
			return file, true, true
		}
	}
	return diffFile{}, false, true
}

func hasReadableHunk(text string) bool {
	for line := range strings.SplitSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if _, ok := strings.CutPrefix(line, "@@ "); ok {
			if _, ok := hunkStart(line); ok {
				return true
			}
		}
	}
	return false
}

// candidateDiffText keeps candidate-side hunk lines, including their diff prefix
// so both `+code` and `code` quotations remain checkable. Removed lines and file
// headers are not candidate evidence.
func candidateDiffText(text string) string {
	var candidate strings.Builder
	inHunk := false
	for line := range strings.SplitSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "@@ ") {
			inHunk = true
			continue
		}
		if !inHunk {
			continue
		}
		if strings.HasPrefix(line, "+") || strings.HasPrefix(line, " ") {
			candidate.WriteString(line)
			candidate.WriteByte('\n')
		}
	}
	return candidate.String()
}

// diffHasLine reports whether a new-file line is present as added or context
// evidence in one file's diff. Removed lines have no new-file number.
func diffHasLine(text string, line int) bool {
	current := 0
	inHunk := false
	for raw := range strings.SplitSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(raw, "@@ ") {
			start, ok := hunkStart(raw)
			if !ok {
				inHunk = false
				continue
			}
			current, inHunk = start, true
			continue
		}
		if !inHunk {
			continue
		}
		if raw == "" {
			continue
		}
		switch raw[0] {
		case '+', ' ':
			if current == line {
				return true
			}
			current++
		case '-', '\\':
			// A deletion or the no-newline marker contributes no new-file line.
		}
	}
	return false
}

func sourceHasLine(source string, line int) bool {
	if line <= 0 || strings.TrimSpace(source) == "" {
		return false
	}
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(source, "\r\n", "\n"), "\n"), "\n")
	return line <= len(lines)
}

// normalized applies the evidence rule to one judgment: a refutation without a
// citation is not a refutation.
func normalized(judgment Judgment, id string) Judgment {
	why := strings.TrimSpace(judgment.Why)
	if judgment.Verdict == Refuted && why == "" {
		return Judgment{ID: id, Verdict: Stands, Why: ""}
	}
	return Judgment{ID: id, Verdict: judgment.Verdict, Why: why}
}

// blockingIDs is the set of ids the refuter may judge: causal BLOCKER and
// CRITICAL findings, and nothing else.
func blockingIDs(findings []Finding) map[string]struct{} {
	ids := make(map[string]struct{}, len(findings))
	for i, finding := range findings {
		if finding.Causal && finding.Severity.Blocks() {
			ids[findingID(i)] = struct{}{}
		}
	}
	return ids
}

// Refutes reports whether this refutation lifts the finding with that id. It is
// false for anything else — an unanswered finding, a `stands`, or a "refuted"
// without a citation — because the default is always that the finding stands.
func (r Refutation) Refutes(id string, finding Finding, evidence CitationEvidence) bool {
	for _, judgment := range r.Refutations {
		if strings.TrimSpace(judgment.ID) != strings.TrimSpace(id) {
			continue
		}
		if judgment.Verdict != Refuted {
			return false
		}
		return ValidateCitation(CitationInput{
			FindingID:    id,
			Finding:      finding,
			Locator:      judgment.Why,
			DeclaredTree: r.Tree,
			Evidence:     evidence,
		}).Status == CitationValid
	}
	return false
}

// MaxWitnesses is the most refuters one tree may answer with. A cited claim needs
// one and an argued one two; three is the ceiling, because a block decided by a
// crowd is a block nobody can read.
const MaxWitnesses = 3

// RequiredWitnesses is how many cited refutations lift this finding: one when the
// reviewer quoted the line, two when it only argued. The class is the reviewer's
// own account, and absence reads as argued.
func RequiredWitnesses(f Finding) int {
	if f.EvidenceClass() == EvidenceCited {
		return 1
	}
	return 2
}

// Answers is every refuter's answer filed for one tree, in the order they landed.
// One answer is the common case; two lift an argued finding, and three is the
// ceiling.
type Answers []Refutation

// RefutedBy is how many different accounts refute the finding with a citation. A
// `stands`, or a `refuted` without one, is not one: the default never lifts.
// Counting accounts and not files is the whole promise -two answers from the same
// refuter are one opinion written twice, and a retry would buy a quorum nobody
// paid for.
func (a Answers) RefutedBy(id string, finding Finding, evidence CitationEvidence) int {
	seen := make(map[string]bool, len(a))
	for _, answer := range a {
		if !answer.Refutes(id, finding, evidence) {
			continue
		}
		seen[strings.ToLower(strings.TrimSpace(answer.Refuter))] = true
	}
	return len(seen)
}

// Lifts reports whether the answers are enough to lift this finding, which is the
// whole rule: the class decides how many, and a witness that stands is no witness.
func (a Answers) Lifts(id string, f Finding, evidence CitationEvidence) bool {
	return a.RefutedBy(id, f, evidence) >= RequiredWitnesses(f)
}

// IndexOf names the position of one finding inside its verdict, which is the id a
// refuter answers about. It compares every field that can be reported, not only
// the place: two findings on the same line are two findings, and naming the wrong
// one would count the votes of a row nobody is looking at.
func IndexOf(findings []Finding, finding Finding) int {
	for i := range findings {
		if reflect.DeepEqual(findings[i], finding) {
			return i
		}
	}
	return -1
}

// BlockingAfter returns the first finding that still blocks, in the verdict's
// file order: causal, BLOCKER or CRITICAL, not dismissed with evidence, and not
// lifted by the refutations filed for this tree. Deterministic check rows are not
// refutable; only the exact tree's human dismissal sidecar can retire them.
func BlockingAfter(findings []Finding, answers Answers, evidence CitationEvidence) (Finding, bool) {
	for _, finding := range BlockingAllAfter(findings, answers, evidence) {
		return finding, true
	}
	return Finding{}, false
}

// BlockingAllAfter is every row that still blocks, in the same order and by the
// same rule. A verdict can stand behind more than one row, so a gate that answers
// them has to see all of them: answering the first and stopping is how the second
// one disappears.
func BlockingAllAfter(findings []Finding, answers Answers, evidence CitationEvidence) []Finding {
	var blocking []Finding
	for i, finding := range findings {
		if !finding.Blocks() {
			continue
		}
		// A deterministic tool row is evidence odachi measured, not a reviewer's
		// reasoning. Refutations cannot retire it; only the exact tree's human
		// dismissal sidecar can supply that authority.
		if strings.TrimSpace(finding.Check) != "" {
			blocking = append(blocking, finding)
			continue
		}
		if answers.Lifts(findingID(i), finding, evidence) {
			continue
		}
		blocking = append(blocking, finding)
	}
	return blocking
}

// DeriveAfter is the whole rule with refutations taken into account: a causal
// finding at BLOCKER or CRITICAL that nobody lifted requests changes; everything
// else approves. Deterministic check rows require a human dismissal instead.
func DeriveAfter(findings []Finding, answers Answers, evidence CitationEvidence) string {
	if _, blocking := BlockingAfter(findings, answers, evidence); blocking {
		return ChangesRequested
	}
	return Approved
}

// Rounds is every refutation a tree may collect, in the order they land. The
// readers loop over it so the store's shape is decided in one place.
func Rounds() []int {
	rounds := make([]int, 0, MaxWitnesses)
	for round := 1; round <= MaxWitnesses; round++ {
		rounds = append(rounds, round)
	}
	return rounds
}

// RefutationName is the file one refuter's answer for one tree lives in. The first
// answer keeps the name a refutation always had, so a tree refuted before the
// votes existed is still read; the next two are numbered, and a fourth has no name.
func RefutationName(tree string, round int) (string, error) {
	if !hashLike(tree) {
		return "", fmt.Errorf("the tree %q cannot be the name of a refutation: it must be a hash", tree)
	}
	if round < 1 || round > MaxWitnesses {
		return "", fmt.Errorf("a tree takes between 1 and %d refutations and this is round %d: the ceiling is what keeps a block from being outvoted", MaxWitnesses, round)
	}
	if round == 1 {
		return tree + ".refuted.json", nil
	}
	return tree + ".refuted." + strconv.Itoa(round) + ".json", nil
}

// RefutationPath is the refutation's path relative to the project root.
func RefutationPath(tree string, round int) (string, error) {
	name, err := RefutationName(tree, round)
	if err != nil {
		return "", err
	}
	return Dir + "/" + name, nil
}

// Sniff says which document these bytes are: the answer a refuter wrote, the
// verdict a reviewer wrote, or neither. A verdict and a refutation share no key,
// and both are decoded strictly, so the top-level "refutations" key decides and
// nothing is guessed. The object is located first for the same reason the two
// parsers locate it: the close asks which document this is before it parses, and
// a narrating answer that passed Sniff would still be refused here.
func Sniff(data []byte) string {
	object, ok := answer.LastObject(string(data))
	if !ok {
		return KindUnknown
	}
	var probe struct {
		Refutations json.RawMessage `json:"refutations"`
	}
	if err := json.Unmarshal([]byte(object), &probe); err != nil {
		return KindUnknown
	}
	if probe.Refutations != nil {
		return KindRefutation
	}
	// A verdict is only a verdict if it would be accepted as one: otherwise the
	// caller would have to guess what a half-written document was meant to be.
	if parsed, err := Parse([]byte(object)); err == nil && parsed.Validate() == nil {
		return KindVerdict
	}
	return KindUnknown
}

// RefuteInput is what the refuter is shown: which verdict, which findings block,
// and the diff it has to cite.
type RefuteInput struct {
	Tree     string
	Base     string
	Reviewer string
	Findings []Finding
	Diff     string
	// Witness is which of the at most MaxWitnesses answers this prompt asks for.
	// Zero means the run did not say, and the prompt leaves the count out.
	Witness int
}

// RefutePrompt renders the refuter's prompt. Content is fixed and pinned by
// tests: this is the only place the "default stands" rule is stated to a model,
// and a prompt that drifts would refute by default.
func RefutePrompt(in RefuteInput) string {
	var out strings.Builder

	out.WriteString("# odachi refuter · tree " + in.Tree + " · base " + in.Base + "\n\n")
	out.WriteString("You are the refuter of this verdict. Your job is not to approve or reject the change:\n")
	out.WriteString("it is to tear down the findings that do not hold, and nothing else.\n\n")

	out.WriteString("## The verdict you are judging\n")
	out.WriteString("- tree: " + in.Tree + "\n")
	out.WriteString("- base: " + in.Base + "\n")
	if strings.TrimSpace(in.Reviewer) != "" {
		out.WriteString("- reviewer: " + in.Reviewer + "\n")
	}
	out.WriteString("\n")

	out.WriteString("## The only thing you can refute\n")
	blocking := blockingFindings(in.Findings)
	if len(blocking) == 0 {
		out.WriteString("(none: this verdict has no causal BLOCKER or CRITICAL, there is nothing to refute)\n")
	}
	for _, entry := range blocking {
		out.WriteString("### " + entry.id + " · " + where(entry.finding) + " · " + string(entry.finding.Severity) + " · " + entry.finding.EvidenceClass() + "\n")
		out.WriteString(entry.finding.Why + "\n\n")
	}

	if in.Witness > 0 {
		out.WriteString("## Which witness you are\n")
		out.WriteString("This is answer " + strconv.Itoa(in.Witness) + " of at most " + strconv.Itoa(MaxWitnesses) + " for this tree. A finding whose evidence is\n")
		out.WriteString(EvidenceCited + " falls with one citation; one that is " + EvidenceArgued + " needs two. Your answer counts the same as\n")
		out.WriteString("any other: it is a vote with a reason, not a verdict.\n\n")
	}

	out.WriteString("## The diff (the only evidence that counts)\n")
	out.WriteString(section(shownDiff(in.Diff)))
	out.WriteString("\n")

	out.WriteString("## The three questions, one answer per finding\n")
	out.WriteString("1. Is it causal of the diff, or was it already there? Cite the diff line that shows it.\n")
	out.WriteString("2. Is it a real defect that affects the user, or a preference?\n")
	out.WriteString("3. Is the evidence enough to defend it before the author?\n\n")

	out.WriteString("## How it is decided\n")
	out.WriteString("- A citation names the finding's path and either `path:line` or a quoted fragment from the diff.\n")
	out.WriteString("- Without a citation from the diff, the finding is not refuted: it stays in `" + Stands + "`. Doubt does not refute.\n")
	out.WriteString("- `" + Refuted + "` only when the three answers hold with the citation.\n")
	out.WriteString("- When in doubt: `" + Stands + "`. Over-refuting is worse than under-refuting.\n")
	out.WriteString("- WARNING and SUGGESTION are not judged: they do not block, and do not add new findings.\n")
	out.WriteString("- The five review rules still hold: a real defect, defensible with evidence,\n")
	out.WriteString("  and causal of this candidate. What was already there is a follow-up.\n\n")

	out.WriteString("## What to return\n")
	out.WriteString(`{"refutations":[{"id":"` + firstID(blocking) + `","verdict":"` + Stands + `|` + Refuted + `","why":"<the three answers and the citation: path:line or path \"quoted diff fragment\">"}]}` + "\n\n")
	out.WriteString("One object per finding in the list above, with its id, in the same order.\n")
	out.WriteString("Answer with the JSON only, without text around it.\n")

	return out.String()
}

// blockingEntry is one refutable finding with the id the answer must use.
type blockingEntry struct {
	id      string
	finding Finding
}

// blockingFindings is the refutable subset, in file order, with ids.
func blockingFindings(findings []Finding) []blockingEntry {
	entries := make([]blockingEntry, 0, len(findings))
	for i, finding := range findings {
		if !finding.Causal || !finding.Severity.Blocks() {
			continue
		}
		entries = append(entries, blockingEntry{id: findingID(i), finding: finding})
	}
	return entries
}

// firstID is the id the answer template shows, so the shape has a real example.
func firstID(entries []blockingEntry) string {
	if len(entries) == 0 {
		return "F1"
	}
	return entries[0].id
}

// where is one finding's location, in the shape the review prompt used.
func where(finding Finding) string {
	if finding.Line > 0 {
		return finding.Path + ":" + strconv.Itoa(finding.Line)
	}
	return finding.Path
}
