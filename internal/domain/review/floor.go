package review

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// This file is the deterministic floor of ADR 0016: what the candidate's own
// writing is, read from the diff before any model runs. It does three things,
// all reproducible in milliseconds:
//
//   - it names the audit set, the new-file lines a finding may cite;
//   - it names the categories those lines touch, from a fixed vocabulary (the
//     categories the four lenses exist for);
//   - it applies earned blocking: a finding that can block must cite that set,
//     or its severity goes down one tier before the verdict is stored.
//
// It never changes which lenses a tree asks for: that stays ADR 0010's
// path-based tiering, and the fence of this feature keeps it that way. The
// class here is the same class reported to the reviewer, not a second
// selection rule.

// FloorContext is how many lines around a changed line still count as the
// finding's immediate context. Three is enough for a signature and its caller,
// and small enough that a finding about the rest of the file is not "here".
const FloorContext = 3

// FloorRow is one changed file's audit set: the new-file line numbers the
// candidate added, and the signal categories their text carries.
type FloorRow struct {
	Path    string
	Lines   []int
	Signals []string
	// Hits is the evidence behind Signals: one entry per (signal, term) this
	// file carries, at its first added line. A hit names the matched term and
	// where it fired, never the line's own content, so a reason can point at
	// the line without carrying what the line says.
	Hits []SignalHit
}

// SignalHit is one term that fired a signal category on one added line: the
// category, the fixed-vocabulary term that matched, and the new-file line it
// matched on.
type SignalHit struct {
	Signal string
	Term   string
	Line   int
}

// Floor is the deterministic reading of one candidate. Class is the path class
// the lenses were chosen from, reported so the reviewer reads the same sentence
// the gate does.
type Floor struct {
	Class Tier
	Rows  []FloorRow
}

// floorSignals is the fixed vocabulary the floor reads on added lines. It is
// small on purpose: every token names a category a lens already exists for, and
// a token nobody acts on would be noise dressed as evidence.
var floorSignals = []struct {
	name   string
	tokens []string
}{
	{name: "concurrency", tokens: []string{"go func", "chan ", "sync.", "atomic.", "mutex", "<-"}},
	{name: "secrets", tokens: []string{"password", "secret", "token", "api_key", "apikey", "private_key", "sk-", "ghp_", "github_pat_", "xoxb-", "xoxp-", "bearer ", "-----begin "}},
	{name: "network", tokens: []string{"http.", "net.", "sql.", "os.open", "os.create", "exec."}},
	{name: "failure", tokens: []string{"panic(", "os.exit", "log.fatal"}},
	{name: "time", tokens: []string{"time.sleep", "sleep("}},
}

// FloorFor reads a unified diff into the candidate's audit set. Only added
// lines are the candidate's own writing; a hunk's context lines belong to
// nobody's citation. A deletion has no new-file line, so it contributes none: a
// finding about a removed file has to cite elsewhere or lose its blocking
// claim. A diff with no readable hunk is a floor with no rows, and a floor with
// no rows judges nothing.
//
// The class is the content-aware one: the path class is the floor and these
// rows can raise it, never lower it (see Assess).
func FloorFor(paths []string, diff string) Floor {
	rows, texts := readRows(diff)
	floor := Floor{Rows: withoutDropped(rows, texts)}
	floor.Class = assessClass(paths, floor.Rows)
	return floor
}

// withoutDropped drops the rows that contribute no signals, for either of
// two reasons. Plumbing is the files the tool installed: their text talks
// about secrets and commands because that is their job, and a signal read
// there would raise the class of the project that adopted the tool - a skill
// that says "never hardcode a secret" is not a security change in this
// repository. Generated files are the built-in catalog of generated.go
// (0494): nobody wrote their lines by hand, so no signal - secrets,
// concurrency or any other - may be read from them; the header half of the
// catalog is recognized from the row's own diff lines, which readRows
// collected for exactly this filter and then discards.
func withoutDropped(rows []FloorRow, texts []string) []FloorRow {
	kept := rows[:0]
	for i, row := range rows {
		text := ""
		if i < len(texts) {
			text = texts[i]
		}
		if isPlumbing(row.Path) || IsGenerated(row.Path, text) {
			continue
		}
		kept = append(kept, row)
	}
	return kept
}

// Assess is the class of the candidate with the diff's content taken into
// account: the path class is the floor, and ordinary code whose added lines
// spawn concurrency or touch secrets is raised to full. Content adds review; it
// never removes it, and prose never turns a document into code.
func Assess(paths []string, diff string) Tier {
	return FloorFor(paths, diff).Class
}

// assessClass is the one rule both Assess and Need answer, so the review
// selection and the gate's demand can never disagree.
func assessClass(paths []string, rows []FloorRow) Tier {
	pathClass := Classify(paths)
	if pathClass != Focused {
		// Passive has nothing for a lens to look at and Full already asks for
		// everything: only ordinary code has room to be raised.
		return pathClass
	}

	for _, row := range rows {
		if slices.Contains(row.Signals, "concurrency") || slices.Contains(row.Signals, "secrets") {
			return Full
		}
	}
	return Focused
}

// rowsFor is the floor rows of one path, compared in the same spelling coverage
// uses.
func (f Floor) rowsFor(path string) []FloorRow {
	normalized := normalizePath(path)
	var rows []FloorRow
	for _, row := range f.Rows {
		if normalizePath(row.Path) == normalized {
			rows = append(rows, row)
		}
	}
	return rows
}

// readRows is the diff parser: the candidate's added lines, with the signals
// their text carries. It also returns, per row, the row's candidate lines
// (added and context, in order) so the caller can recognize a generated
// header from the lines the diff itself carries; that text is used for the
// filter and never kept in a row. File headers are read only outside a hunk:
// the hunk header's own counts say where the hunk ends, so an added line
// that merely starts like a header stays the candidate's writing instead of
// opening a file that does not exist.
func readRows(diff string) ([]FloorRow, []string) {
	var rows []FloorRow
	var texts []string

	var row *FloorRow
	newLine := 0
	inHunk := false
	oldLeft, newLeft := 0, 0
	spend := func(oldLine, newLineCount bool) {
		if oldLine && oldLeft > 0 {
			oldLeft--
		}
		if newLineCount && newLeft > 0 {
			newLeft--
		}
		if oldLeft == 0 && newLeft == 0 {
			inHunk = false
		}
	}

	for _, line := range strings.Split(strings.ReplaceAll(diff, "\r\n", "\n"), "\n") {
		switch {
		case !inHunk && strings.HasPrefix(line, "+++ "):
			row = nil
			path := strings.TrimPrefix(line, "+++ ")
			path = strings.TrimPrefix(path, "b/")
			if path == "" || path == "/dev/null" {
				continue
			}
			rows = append(rows, FloorRow{Path: path})
			texts = append(texts, "")
			row = &rows[len(rows)-1]

		case !inHunk && strings.HasPrefix(line, "@@ "):
			if row == nil {
				// A deletion's hunk (its +++ named /dev/null, so no row was
				// opened) has nothing to audit. Entering it would strand the
				// parser inside: its lines spend no count while row is nil,
				// and every file after the deletion would be lost.
				continue
			}
			target, oldCount, newCount, ok := hunkSpan(line)
			if !ok {
				continue
			}
			inHunk = true
			newLine = target
			oldLeft, newLeft = oldCount, newCount
			spend(false, false)

		case !inHunk || row == nil:
			continue

		case strings.HasPrefix(line, "+"):
			row.Lines = append(row.Lines, newLine)
			row.Signals, row.Hits = addSignals(row.Signals, row.Hits, strings.TrimPrefix(line, "+"), newLine)
			texts[len(texts)-1] += strings.TrimPrefix(line, "+") + "\n"
			newLine++
			spend(false, true)

		case strings.HasPrefix(line, "-"):
			// A removed line has no new-file number: it is not an audit target.
			spend(true, false)

		case strings.HasPrefix(line, "\\"):
			// "\ No newline at end of file" is metadata, not a line.

		case strings.HasPrefix(line, " "):
			texts[len(texts)-1] += strings.TrimPrefix(line, " ") + "\n"
			newLine++
			spend(true, true)
		}
	}

	return rows, texts
}

// hunkSpan reads a hunk header `@@ -a,b +c,d @@`: the new file's first line
// and both sides' line counts, so the parser knows where the hunk ends. A
// span without a comma counts one line, which is how git writes a count of
// one. The first span of each side wins: words after the closing @@ are the
// enclosing function, not spans.
func hunkSpan(header string) (int, int, int, bool) {
	start, newCount, sawNew := 0, 0, false
	oldCount, sawOld := 0, false
	for _, part := range strings.Split(header, " ") {
		switch {
		case strings.HasPrefix(part, "-") && !sawOld:
			_, count, ok := spanCounts(part[1:])
			if !ok {
				return 0, 0, 0, false
			}
			oldCount, sawOld = count, true
		case strings.HasPrefix(part, "+") && !sawNew:
			s, count, ok := spanCounts(part[1:])
			if !ok {
				return 0, 0, 0, false
			}
			start, newCount, sawNew = s, count, true
		}
	}
	return start, oldCount, newCount, sawNew
}

// spanCounts reads one hunk span body, `c` or `c,d`: the first line and how
// many lines the side carries.
func spanCounts(span string) (int, int, bool) {
	startText, countText, hasCount := strings.Cut(span, ",")
	start, err := strconv.Atoi(startText)
	if err != nil {
		return 0, 0, false
	}
	if !hasCount {
		return start, 1, true
	}
	count, err := strconv.Atoi(countText)
	if err != nil {
		return 0, 0, false
	}
	return start, count, true
}

// hunkStart reads only the new file's first line of a hunk header, for the
// readers that number lines without counting them (refute.go). The floor
// itself uses hunkSpan and its counts.
func hunkStart(header string) (int, bool) {
	start, _, _, ok := hunkSpan(header)
	return start, ok
}

// addSignals adds the categories one added line carries, keeping the fixed
// order and no duplicates, so the same diff always produces the same row bytes.
// It also records the first hit per (signal, term): the term is the first of
// the signal's fixed tokens the line carries, and the line is the new-file
// number the scanner already knows. The line's text itself is never kept.
func addSignals(signals []string, hits []SignalHit, line string, lineNo int) ([]string, []SignalHit) {
	lower := strings.ToLower(line)
	for _, signal := range floorSignals {
		if signal.name == "secrets" {
			if utf8.RuneCountInString(line) > longLineChars || suppressesSecret(lower) {
				continue
			}
		}
		term := ""
		for _, token := range signal.tokens {
			if signal.name == "secrets" {
				if !secretTokenMatches(lower, token) {
					continue
				}
			} else if !strings.Contains(lower, token) {
				continue
			}
			term = token
			break
		}
		if term == "" {
			continue
		}
		if !slices.Contains(signals, signal.name) {
			signals = append(signals, signal.name)
		}
		recorded := false
		for _, hit := range hits {
			if hit.Signal == signal.name && hit.Term == term {
				recorded = true
				break
			}
		}
		if !recorded {
			hits = append(hits, SignalHit{Signal: signal.name, Term: term, Line: lineNo})
		}
	}
	return signals, hits
}

// secretContextLookahead bounds how far past a generic word the credential
// grammar may look for its separator: an identifier continuation and the
// intervening quotes, spaces and closing brackets are a short run, and past
// the bound the line is prose again. (The line itself is at most the 0493
// threshold here, so every scan is bounded regardless.)
const secretContextLookahead = 64

// secretTokenMatches is the secrets signal's own match rule (0494), on a
// line the 0493 length guard already let through. Known token prefixes match
// their own shape; compound credential names match bare; the generic words -
// password, secret, token - match only with credential context on the line.
// Metric identifiers such as Tokens:, token_count: or token_budget are counted
// work, not credentials, and a token word inside a quoted string is prose.
func secretTokenMatches(lower, token string) bool {
	switch token {
	case "api_key", "apikey", "private_key":
		return strings.Contains(lower, token)
	case "sk-", "ghp_", "github_pat_", "xoxb-", "xoxp-", "bearer ", "-----begin ":
		return secretLiteralMatches(lower, token)
	}
	for at := 0; at < len(lower); {
		rel := strings.Index(lower[at:], token)
		if rel < 0 {
			return false
		}
		start := at + rel
		end := start + len(token)
		if !metricTokenIdentifier(lower, start, end, token) && credentialContextAt(lower, start, end, token) {
			return true
		}
		at = end
	}
	return false
}

// suppressesSecret reports whether an added line opts out of the secrets signal
// with the documented marker, so a metric or fixture line can stay out of the
// four-lens class without rewriting its words.
func suppressesSecret(lower string) bool {
	return strings.Contains(lower, "odachi: no-secret") || strings.Contains(lower, "odachi:no-secret")
}

// secretLiteralMatches recognises the token shapes a real credential carries,
// independent of the word around it: a provider prefix with enough body to be
// a key, a bearer value long enough to be a token, or a PEM private key header.
func secretLiteralMatches(lower, token string) bool {
	switch token {
	case "bearer ":
		for at := 0; ; {
			rel := strings.Index(lower[at:], token)
			if rel < 0 {
				return false
			}
			value := strings.TrimLeft(lower[at+rel+len(token):], " \t")
			end := 0
			for end < len(value) && end < 256 && isSecretValueByte(value[end]) {
				end++
			}
			if end >= 12 {
				return true
			}
			at += rel + len(token)
		}
	case "-----begin ":
		idx := strings.Index(lower, token)
		if idx < 0 {
			return false
		}
		return strings.Contains(lower[idx+len(token):], "private key-----")
	default:
		for at := 0; ; {
			rel := strings.Index(lower[at:], token)
			if rel < 0 {
				return false
			}
			start := at + rel
			if start > 0 && isIdentifierByte(lower[start-1]) {
				at = start + len(token)
				continue
			}
			value := lower[start+len(token):]
			run := 0
			for run < len(value) && run < 256 && isSecretValueByte(value[run]) {
				run++
			}
			if run >= 8 {
				return true
			}
			at = start + len(token)
		}
	}
}

// isSecretValueByte is one byte a credential body uses: letters, digits and
// the punctuation provider keys carry.
func isSecretValueByte(b byte) bool {
	return isIdentifierByte(b) || b == '-' || b == '+' || b == '/' || b == '.' || b == '~' || b == '='
}

// metricTokenIdentifier reports whether the matched generic word is a metric
// identifier rather than a credential subject: plural tokens, snake or camel
// metric names (token_count, tokenBudget, tokenUsage, tokensUsed, tokenizer).
// The plural rule belongs to tokens only: passwords and secrets stay credential
// words, and tokenValue is not a metric either.
func metricTokenIdentifier(lower string, start, end int, token string) bool {
	wordStart := start
	for wordStart > 0 && isIdentifierByte(lower[wordStart-1]) {
		wordStart--
	}
	wordEnd := end
	for wordEnd < len(lower) && isIdentifierByte(lower[wordEnd]) {
		wordEnd++
	}
	word := lower[wordStart:wordEnd]
	suffix := lower[end:wordEnd]
	if suffix == "" {
		return false
	}
	if suffix == "s" {
		return token == "token"
	}
	for _, marker := range []string{
		"count", "usage", "cost", "budget", "limit", "rate", "total", "metric",
		"length", "size", "estimate", "used", "left", "remaining", "window",
		"bucket", "number", "stat", "counter", "spend", "price", "ratio",
		"izer", "ize", "ized", "izing", "ization",
	} {
		if strings.Contains(word, marker) {
			return true
		}
	}
	return strings.HasPrefix(suffix, "per_") || strings.HasSuffix(word, "_len")
}

// credentialContextAt reads what follows one generic-word occurrence and says
// whether it is credential context: a quoted value right after the word when
// the word is not itself inside a quoted string, or an identifier continuation
// followed by spaces, quotes and closing brackets and then `=` or `:`. For
// `token` the value after the separator must itself look like a credential
// literal or an environment lookup, so `Token: skillCost.Total` stays silent.
func credentialContextAt(lower string, start, end int, token string) bool {
	after := lower[end:]
	quotedBefore := start > 0 && (lower[start-1] == '\'' || lower[start-1] == '"')
	trimmed := strings.TrimLeft(after, " \t")
	if !quotedBefore && trimmed != "" && (trimmed[0] == '\'' || trimmed[0] == '"') {
		if close := strings.IndexByte(trimmed[1:], trimmed[0]); close > 0 {
			if token != "token" || credentialLiteral(trimmed) {
				return true
			}
		}
	}
	i := 0
	for i < len(after) && i < secretContextLookahead && isIdentifierByte(after[i]) {
		i++
	}
	for i < len(after) && i < secretContextLookahead && isInterveningByte(after[i]) {
		i++
	}
	if i >= len(after) || (after[i] != '=' && after[i] != ':') {
		return false
	}
	if token != "token" {
		return true
	}
	return tokenValueCredential(after[i+1:], after[i])
}

// credentialLiteral reports whether a quoted segment after a word looks like a
// value rather than the word's own closing quote in another string.
func credentialLiteral(trimmed string) bool {
	if len(trimmed) < 3 {
		return false
	}
	quote := trimmed[0]
	if quote != '\'' && quote != '"' {
		return false
	}
	close := strings.IndexByte(trimmed[1:], quote)
	return close > 0
}

// tokenValueCredential says whether the text after a token assignment's
// separator is a credential value: a quoted non-empty literal, an environment
// lookup, or a bare token-like string after `=` or `:` with an optional trailing
// comment or delimiter (TOKEN=abcdef123456 # prod, TOKEN=abcdef123456;,
// TOKEN: abcdef123456). A bare number or a metric reference is not.
func tokenValueCredential(after string, separator byte) bool {
	value := strings.TrimLeft(after, " \t")
	value = strings.TrimPrefix(value, "=")
	value = strings.TrimLeft(value, " \t")
	if value == "" {
		return false
	}
	if value[0] == '\'' || value[0] == '"' {
		return credentialLiteral(value)
	}
	for _, lookup := range []string{"os.getenv", "os.environ", "getenv(", "env(", "process.env", "env::var"} {
		if strings.HasPrefix(value, lookup) {
			return true
		}
	}
	if separator != '=' && separator != ':' {
		return false
	}
	run := 0
	hasDigit, hasLetter := false, false
	for run < len(value) && run < 128 && isSecretValueByte(value[run]) {
		b := value[run]
		if b >= '0' && b <= '9' {
			hasDigit = true
		}
		if b >= 'a' && b <= 'z' {
			hasLetter = true
		}
		run++
	}
	if run < 8 || !hasDigit || !hasLetter {
		return false
	}
	tail := strings.TrimSpace(value[run:])
	if tail == "" {
		return true
	}
	switch tail[0] {
	case '#', ';', ',', ')', ']', '}', '\'', '"':
		return true
	}
	return strings.HasPrefix(tail, "//")
}

// isIdentifierByte is one byte an identifier continues with, on an already
// lowercased line: a letter, a digit or an underscore.
func isIdentifierByte(b byte) bool {
	return b == '_' || ('a' <= b && b <= 'z') || ('0' <= b && b <= '9')
}

// isInterveningByte is one byte that may sit between a credential word (or
// its continuation) and its separator: space, tab, a quote, or a closing
// bracket.
func isInterveningByte(b byte) bool {
	switch b {
	case ' ', '\t', '\'', '"', ']', ')', '}':
		return true
	}
	return false
}

// Earned applies the floor's citation rule to the findings that can block: a
// causal BLOCKER or CRITICAL must cite one of the changed lines or a line
// within FloorContext of one. Without that citation it goes down one tier, and
// the count says how many did. Everything else is untouched: a WARNING was
// never going to block, and a non-causal finding is a follow-up by definition.
//
// A finding about a path the floor does not know is not judged: a deleted file
// or an invented path has no audit set to compare with, and silence is not
// evidence either way.
func Earned(findings []Finding, floor Floor) ([]Finding, int) {
	earned := make([]Finding, len(findings))
	copy(earned, findings)

	downgraded := 0
	for i, finding := range earned {
		if !finding.Blocks() {
			continue
		}
		row, known := floor.Row(finding.Path)
		if !known || row.Earns(finding.Line) {
			continue
		}
		earned[i].Severity = Downgrade(finding.Severity)
		downgraded++
	}
	return earned, downgraded
}

// Row answers one path's audit set, if the floor knows it.
func (f Floor) Row(path string) (FloorRow, bool) {
	normalized := normalizePath(path)
	for _, row := range f.Rows {
		if normalizePath(row.Path) == normalized {
			return row, true
		}
	}
	return FloorRow{}, false
}

// Earns reports whether a finding's line cites this row: one of the added
// lines, or a line within FloorContext of one. Line 0 cites nothing.
func (r FloorRow) Earns(line int) bool {
	if line <= 0 {
		return false
	}
	for _, changed := range r.Lines {
		if math.Abs(float64(line-changed)) <= FloorContext {
			return true
		}
	}
	return false
}

// Downgrade is one tier down: BLOCKER to CRITICAL, CRITICAL to WARNING, WARNING
// to SUGGESTION, and SUGGESTION stays the lowest honest word.
func Downgrade(severity Severity) Severity {
	switch severity {
	case Blocker:
		return Critical
	case Critical:
		return Warning
	case Warning:
		return Suggestion
	default:
		return Suggestion
	}
}

// FloorLines renders the audit set the way the prompt states it: ranges a human
// and a model read the same way.
func FloorLines(lines []int) string {
	if len(lines) == 0 {
		return "none"
	}

	sorted := append([]int(nil), lines...)
	slices.Sort(sorted)

	var parts []string
	start, end := sorted[0], sorted[0]
	flush := func() {
		if start == end {
			parts = append(parts, strconv.Itoa(start))
			return
		}
		parts = append(parts, fmt.Sprintf("%d-%d", start, end))
	}

	for _, line := range sorted[1:] {
		switch {
		case line == end+1:
			end = line
		case line <= end:
			// a duplicate is the same line
		default:
			flush()
			start, end = line, line
		}
	}
	flush()

	return strings.Join(parts, ", ")
}
