package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/review"
)

// noveltyDiffs are one-line hunks at new-file line 3 in each diff role:
// the same content added, or the same content as context.
const (
	noveltyAddedDiff   = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n+nuevo\n"
	noveltyContextDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,1 @@\n nuevo\n"
	noveltyFreshDiff   = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n+recien llegado\n"
)

// TestNovelCitationIsDiffRoleInsensitive: the same line content is not new
// evidence merely because its diff role flipped between the predecessor
// and the current candidate (0500 correction 6, verifier probe).
func TestNovelCitationIsDiffRoleInsensitive(t *testing.T) {
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Why: "a.go:3 el turno se pierde", Lens: "reliability"}
	input := func(diff string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      finding.Why,
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: diff},
		}
	}
	predecessor := func(diff string) review.CitationEvidence {
		return review.CitationEvidence{Tree: otherTreeFixture, Diff: diff}
	}

	cases := []struct {
		name        string
		current     string
		predecessor string
		wantNovel   bool
	}{
		{"added then context", noveltyContextDiff, noveltyAddedDiff, false},
		{"context then added", noveltyAddedDiff, noveltyContextDiff, false},
		{"added then added", noveltyAddedDiff, noveltyAddedDiff, false},
		{"successor-only content", noveltyFreshDiff, noveltyAddedDiff, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := review.NovelCitation(input(tc.current), predecessor(tc.predecessor)); got != tc.wantNovel {
				t.Errorf("NovelCitation = %v, want %v", got, tc.wantNovel)
			}
		})
	}
}

// TestCitationAnchorCrossesPathLineAndBlob: the same cited content
// anchors alike whatever path, line, lens or blob each finding arrived
// with, and different content anchors differently (0500 correction 12).
func TestNovelCitationAnchorCrossesPathLineAndBlob(t *testing.T) {
	predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: noveltyAddedDiff}
	before := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Why: "pierde el turno", Lens: "reliability"}

	renamed := review.Finding{Path: "b.go", Line: 4, Severity: review.Blocker, Causal: true, Why: "b.go:4 el turno se pierde", Lens: "readability"}
	current := review.CitationEvidence{Tree: currentTreeFixture, Diff: "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -2,1 +3,2 @@\n+inserted above\n+nuevo\n"}

	anchorBefore := review.CitationAnchor(before, predecessor)
	anchorAfter := review.CitationAnchor(renamed, current)
	if anchorBefore == "" || anchorBefore != anchorAfter {
		t.Fatalf("anchors = %q (before) vs %q (after a rename+shift), want equal non-empty", anchorBefore, anchorAfter)
	}

	fresh := review.Finding{Path: "b.go", Line: 4, Severity: review.Blocker, Causal: true, Why: "b.go:4 otro defecto", Lens: "readability"}
	freshEvidence := review.CitationEvidence{Tree: currentTreeFixture, Diff: "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -2,1 +3,2 @@\n+inserted above\n+recien llegado\n"}
	if got := review.CitationAnchor(fresh, freshEvidence); got == anchorBefore || got == "" {
		t.Errorf("anchor of successor-only content = %q, want non-empty and different from %q", got, anchorBefore)
	}
}

// TestNovelCitationAppendedLocatorOutsideLocusDoesNotYield: a novel
// citation appended beside the row's own locator, naming an unrelated
// new line, is not evidence for this row (0500 correction 18, verifier
// probe B) — yield requires the citation to pertain to the finding's
// own locus.
func TestNovelCitationAppendedLocatorOutsideLocusDoesNotYield(t *testing.T) {
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	current := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,2 @@\n+nuevo\n+linea nueva\n"
	predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: noveltyAddedDiff}
	in := review.CitationInput{
		FindingID:    "F1",
		Finding:      finding,
		Locator:      "a.go:3 pierde el turno y a.go:4 otro defecto",
		DeclaredTree: currentTreeFixture,
		Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: current},
	}
	if review.NovelCitation(in, predecessor) {
		t.Error("an appended unrelated novel locator yielded, want tied-to-the-row novelty only")
	}
	// The same novel line cited by a finding at its own locus (line 4)
	// does yield.
	atLocus := in
	atLocus.Finding = review.Finding{Path: "a.go", Line: 4, Severity: review.Critical, Causal: true, Lens: "reliability"}
	atLocus.Locator = "a.go:4 otro defecto"
	if !review.NovelCitation(atLocus, predecessor) {
		t.Error("a novel citation at the finding's own locus did not yield, want stands")
	}
}

// TestNovelCitationAppendedQuoteOutsideLocusDoesNotYield: probe B in
// quote form (0500 correction 19) — a novel quoted fragment from another
// line of the same file, appended beside the row's own locator, is not
// evidence for this row. The same fragment cited by a finding at its own
// line does yield.
func TestNovelCitationAppendedQuoteOutsideLocusDoesNotYield(t *testing.T) {
	current := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,2 @@\n+nuevo\n+linea nueva\n"
	predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: noveltyAddedDiff}

	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	in := review.CitationInput{
		FindingID:    "F1",
		Finding:      finding,
		Locator:      "a.go:3 pierde el turno y a.go \"+linea nueva\" otro defecto",
		DeclaredTree: currentTreeFixture,
		Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: current},
	}
	if review.NovelCitationFor(in, predecessor, "nuevo") {
		t.Error("an appended unrelated quote yielded, want locus-tied novelty only")
	}

	atOwnLine := in
	atOwnLine.Finding = review.Finding{Path: "a.go", Line: 4, Severity: review.Critical, Causal: true, Lens: "reliability"}
	atOwnLine.Locator = "a.go \"+linea nueva\" otro defecto"
	if !review.NovelCitationFor(atOwnLine, predecessor, "nuevo") {
		t.Error("a novel fragment at the finding's own line did not yield, want stands")
	}
}

// TestNovelCitationAppendedGenericQuoteDoesNotYield: the tie check must
// apply the same distinctive-containment predicate as anchor matching
// (0500 correction 20) — a novel quote from an unrelated line that merely
// contains the record's generic anchor word ("return" inside
// "return err") must not tie, and so must not yield.
func TestNovelCitationAppendedGenericQuoteDoesNotYield(t *testing.T) {
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	current := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,2 @@\n+nuevo\n+return err\n"
	predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: noveltyAddedDiff}
	in := review.CitationInput{
		FindingID:    "F1",
		Finding:      finding,
		Locator:      "a.go:3 pierde el turno y a.go \"+return err\" otro defecto",
		DeclaredTree: currentTreeFixture,
		Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: current},
	}
	if review.NovelCitationFor(in, predecessor, "return") {
		t.Error("an appended generic-anchor quote yielded, want locus/content tie via the shared predicate")
	}

	// Guard: a novel fragment overlapping a distinctive record anchor
	// from another line still ties and yields.
	distinctive := review.CitationEvidence{Tree: otherTreeFixture, Diff: "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,1 @@\n+retorna pierde el turno siempre que falla\n"}
	atOtherLine := in
	atOtherLine.Evidence = review.CitationEvidence{Tree: currentTreeFixture, Diff: "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,1 +3,2 @@\n+nuevo\n+pierde el turno siempre que falla de nuevo\n"}
	atOtherLine.Locator = "a.go:3 pierde el turno y a.go \"+pierde el turno siempre que falla de nuevo\" otro defecto"
	if !review.NovelCitationFor(atOtherLine, distinctive, "pierde el turno siempre que falla") {
		t.Error("a distinctive overlapping novel fragment did not yield, want stands")
	}
}

// TestNovelCitationBareQuoteOfUnchangedLongLine: a bare-content quote of
// an unchanged long line must read present against clipped predecessor
// evidence, exactly as the locator spelling does (0500 correction 21,
// verifier domain probe) — including a partial quote whose clipped
// prefix form matches. Genuinely new long content still yields.
func TestNovelCitationBareQuoteOfUnchangedLongLine(t *testing.T) {
	payload := strings.Repeat("x", 599)
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	current := longPayloadDiff('+', payload)
	predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: clippedLongDiff('+', payload)}
	input := func(locator string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      locator,
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: current},
		}
	}

	if review.NovelCitation(input("a.go \""+payload+"\""), predecessor) {
		t.Error("bare quote of the unchanged long line read as novel, want shown")
	}
	if review.NovelCitation(input("a.go \""+strings.Repeat("x", 550)+"\""), predecessor) {
		t.Error("550-rune partial bare quote read as novel, want shown by its clipped prefix")
	}

	fresh := review.CitationEvidence{Tree: otherTreeFixture, Diff: clippedLongDiff('+', payload)}
	freshInput := input("a.go \"" + strings.Repeat("y", 599) + "\"")
	freshInput.Evidence = review.CitationEvidence{Tree: currentTreeFixture, Diff: longPayloadDiff('+', strings.Repeat("y", 599))}
	if !review.NovelCitation(freshInput, fresh) {
		t.Error("genuinely new long content did not yield novel, want stands")
	}
}

// TestNovelCitationMultiLineQuoteClipsPerLine: the clipped-prefix needle
// for quotes is per line, like clipLongLines itself (0500 correction
// 22) — a multi-line fragment whose lines each sit under the limit but
// whose total passes it must not match the predecessor on a whole-string
// 499-rune prefix alone: a genuinely new last line stands novel. The
// unchanged multi-line quote stays not novel.
func TestNovelCitationMultiLineQuoteClipsPerLine(t *testing.T) {
	lineA := strings.Repeat("a", 300)
	lineBOld := strings.Repeat("b", 300)
	lineBNew := strings.Repeat("b", 299) + "N"
	diffOf := func(lineB string) string {
		return "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n " + lineA + "\n+" + lineB + "\n"
	}
	finding := review.Finding{Path: "a.go", Line: 2, Severity: review.Critical, Causal: true, Lens: "reliability"}
	predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: diffOf(lineBOld)}

	changed := review.CitationInput{
		FindingID:    "F1",
		Finding:      finding,
		Locator:      "a.go \" " + lineA + "\n+" + lineBNew + "\"",
		DeclaredTree: currentTreeFixture,
		Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: diffOf(lineBNew)},
	}
	if !review.NovelCitation(changed, predecessor) {
		t.Error("multi-line quote with a genuinely new last line read as shown, want novel")
	}

	unchanged := changed
	unchanged.Locator = "a.go \" " + lineA + "\n+" + lineBOld + "\""
	unchanged.Evidence = review.CitationEvidence{Tree: currentTreeFixture, Diff: diffOf(lineBOld)}
	if review.NovelCitation(unchanged, predecessor) {
		t.Error("unchanged multi-line quote read as novel, want shown")
	}
}

// TestNovelCitationMultiLineQuoteWithClippedFirstLine: presence for a
// multi-line quote whose first line runs past the shown limit is judged
// per line against predecessor evidence in every form (0500 correction
// 23) — the first line surviving only clipped, the second whole. The
// unchanged quote is not novel in either role direction; a genuinely
// new second line still yields.
func TestNovelCitationMultiLineQuoteWithClippedFirstLine(t *testing.T) {
	payload := strings.Repeat("x", 599)
	clipped := "+" + strings.Repeat("x", 499) + "... [truncated: line has 600 chars]"
	diffOf := func(first, second string) string {
		return "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,2 +3,2 @@\n" + first + "\n" + second + "\n"
	}
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	input := func(locator, diff string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      locator,
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: diff},
		}
	}
	quote := "a.go \"" + payload + "\n+dos\""

	// Predecessor added the long line (shown clipped), successor carries
	// it as context: the bare quote reads present per line.
	if review.NovelCitation(input(quote, diffOf(" "+payload, "+dos")), review.CitationEvidence{Tree: otherTreeFixture, Diff: diffOf(clipped, "+dos")}) {
		t.Error("unchanged multi-line quote with clipped first line read as novel (context now)")
	}
	// Reverse: predecessor context (shown clipped), successor added.
	if review.NovelCitation(input(quote, diffOf("+"+payload, "+dos")), review.CitationEvidence{Tree: otherTreeFixture, Diff: diffOf(" "+strings.Repeat("x", 499)+"... [truncated: line has 600 chars]", "+dos")}) {
		t.Error("unchanged multi-line quote read as novel (added now)")
	}

	// Guard: same shape, genuinely new second line -> novel stands.
	newSecond := input("a.go \""+payload+"\n+tres\" el turno se pierde", diffOf(" "+payload, "+tres"))
	if !review.NovelCitation(newSecond, review.CitationEvidence{Tree: otherTreeFixture, Diff: diffOf(clipped, "+dos")}) {
		t.Error("multi-line quote with a new second line did not yield novel, want stands")
	}
}

// TestNovelCitationTrailingSpaceReadsPresent: novelty compares the same
// trimmed content anchors compare (0500 correction 24) — a successor
// line that only gained a trailing space is the predecessor line, for
// locator and quoted citations alike.
func TestNovelCitationTrailingSpaceReadsPresent(t *testing.T) {
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: noveltyAddedDiff}
	input := func(locator, diff string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      locator,
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: diff},
		}
	}
	trailing := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n+nuevo \n"

	if review.NovelCitation(input("a.go:3 el turno se pierde", trailing), predecessor) {
		t.Error("locator to a trailing-space line read as novel, want shown")
	}
	if review.NovelCitation(input("a.go \"nuevo \"", trailing), predecessor) {
		t.Error("quoted trailing-space content read as novel, want shown")
	}
}

// TestNovelCitationInternalWhitespaceStaysExact: the chosen semantics
// (0500 correction 24) — trimming is ends-only, exactly as anchorOf
// normalizes: an internal whitespace change (collapsed runs, tab for
// spaces) is new content and yields novel.
func TestNovelCitationInternalWhitespaceStaysExact(t *testing.T) {
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n+nuevo  doble\n"}
	current := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n+nuevo doble\n"
	in := review.CitationInput{
		FindingID:    "F1",
		Finding:      finding,
		Locator:      "a.go:3 el turno se pierde",
		DeclaredTree: currentTreeFixture,
		Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: current},
	}
	if !review.NovelCitation(in, predecessor) {
		t.Error("collapsed internal whitespace read as shown, want exact-internal semantics (novel)")
	}
}

// TestNovelCitationIndentedLongLineReadsPresent: a locator citation to
// an indented line past the shown limit must read present against the
// clipped predecessor form in EITHER role and with a trailing space
// added (0500 correction 25) — the untrimmed clipped prefix is the form
// that survives there; trimming the indent first shifts the prefix past
// what the predecessor ever showed. Genuinely new indented content
// still yields novel.
func TestNovelCitationIndentedLongLineReadsPresent(t *testing.T) {
	indent := strings.Repeat(" ", 60)
	payload := strings.Repeat("x", 550)
	bare := indent + payload

	shownLine := func(marker byte) string {
		line := string(marker) + bare
		runes := []rune(line)
		return string(runes[:500]) + "... [truncated: line has " + itoa(len(runes)) + " chars]"
	}
	diffOf := func(line string) string {
		return "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n" + line + "\n"
	}
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	input := func(diff string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      "a.go:3 el turno se pierde",
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: diff},
		}
	}

	cases := []struct {
		name        string
		current     string
		predecessor string
		wantNovel   bool
	}{
		{"flipped role, context predecessor clipped", diffOf("+" + bare), diffOf(shownLine(' ')), false},
		{"flipped role, added predecessor clipped", diffOf(" " + bare), diffOf(shownLine('+')), false},
		{"same role added, trailing space added", diffOf("+" + bare + " "), diffOf(shownLine('+')), false},
		{"genuinely new indented content", diffOf("+" + indent + strings.Repeat("y", 550)), diffOf(shownLine('+')), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: tc.predecessor}
			if got := review.NovelCitation(input(tc.current), predecessor); got != tc.wantNovel {
				t.Errorf("NovelCitation = %v, want %v", got, tc.wantNovel)
			}
		})
	}
}

// TestAnchorsMatchDistinctiveContainment: proper containment matches
// only when the shorter anchor is distinctive — at least 8 runes AND at
// least two words, word-boundary aligned (0500 correction 26). Single
// generic words never nominate by containment at any length; exact
// equality always matches.
func TestAnchorsMatchDistinctiveContainment(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want bool
	}{
		{"eight-rune two-word fragment inside predecessor line", "retorna pierde el turno siempre que falla", "el turno", true},
		{"single generic word password", "password", "password = \"x\"", false},
		{"single generic word return", "return", "return err", false},
		{"twelve-rune two-word phrase still matches", "return error", "return error: handle it", true},
		{"exact equality at any length", "nuevo", "nuevo", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := review.AnchorsMatch(tc.a, tc.b); got != tc.want {
				t.Errorf("AnchorsMatch(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// TestNovelCitationQuotingTheRecordAnchorIsNotNovel: the matched
// record's stored anchor IS predecessor-shown content (0500 correction
// 28) — quoting it back, even with no surviving predecessor evidence,
// is not new evidence. A genuinely new fragment still yields.
func TestNovelCitationQuotingTheRecordAnchorIsNotNovel(t *testing.T) {
	finding := review.Finding{Path: "a.go", Line: 2, Severity: review.Critical, Causal: true, Lens: "reliability"}
	current := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,2 @@\n+inserted above\n+nuevo\n"
	input := func(locator string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      locator,
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: current},
		}
	}
	empty := review.CitationEvidence{Tree: otherTreeFixture}

	if review.NovelCitationFor(input("a.go \"+nuevo\" el turno se pierde"), empty, "nuevo") {
		t.Error("quoting the record's own anchor read as novel on empty evidence, want shown")
	}
	freshInput := input("a.go \"+fragmento fresco\" el turno se pierde")
	freshInput.Evidence = review.CitationEvidence{Tree: currentTreeFixture, Diff: "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,2 @@\n+inserted above\n+fragmento fresco\n"}
	if !review.NovelCitationFor(freshInput, empty, "nuevo") {
		t.Error("genuinely new fragment on empty evidence did not yield, want stands")
	}
	// The quote is in the current diff at line 2, so it validates; with
	// successor-only text but the anchor word inside it, containment
	// against the anchor still reads present when distinctive.
	if review.NovelCitationFor(input("a.go \"+nuevo\" el turno se pierde"), review.CitationEvidence{Tree: otherTreeFixture, Diff: noveltyAddedDiff}, "nuevo") {
		t.Error("quoting the anchor against non-empty evidence read as novel, want shown")
	}
}

// TestNovelCitationFullLongLineAgainstClippedAnchor: stored anchors are
// clipped to the shown prefix, so quoting the full long line back must
// read present by its clipped form (0500 correction 29) — bare and
// prefixed spellings alike — while genuinely new long content stands.
func TestNovelCitationFullLongLineAgainstClippedAnchor(t *testing.T) {
	payload := strings.Repeat("x", 599)
	clippedAnchor := strings.Repeat("x", 499)
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	current := longPayloadDiff('+', payload)
	predecessor := review.CitationEvidence{Tree: otherTreeFixture}
	input := func(locator string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      locator,
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: current},
		}
	}

	if review.NovelCitationFor(input("a.go \""+payload+"\" el turno se pierde"), predecessor, clippedAnchor) {
		t.Error("bare full long-line quote against its clipped stored anchor read as novel, want shown")
	}
	if review.NovelCitationFor(input("a.go \"+ "+payload+"\" el turno se pierde"), predecessor, clippedAnchor) {
		t.Error("prefixed full long-line quote against its clipped stored anchor read as novel, want shown")
	}

	freshInput := input("a.go \"" + strings.Repeat("y", 599) + "\" el turno se pierde")
	freshInput.Evidence = review.CitationEvidence{Tree: currentTreeFixture, Diff: longPayloadDiff('+', strings.Repeat("y", 599))}
	if !review.NovelCitationFor(freshInput, predecessor, clippedAnchor) {
		t.Error("genuinely new long content did not yield novel, want stands")
	}
}

const (
	currentTreeFixture = "4a1c9f7d2e3b5a6c8d9e0f1a2b3c4d5e6f7a8b9c"
	otherTreeFixture   = "9f2b7c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b"
)

// TestDismissalAnchorRoundTripsAndLegacySidecarsParse: the anchor field
// writes and reads back, and a sidecar written before the field existed
// (no anchor key) still parses — strict decoding accepts the old shape
// unchanged (0500 correction 13).
func TestDismissalAnchorRoundTripsAndLegacySidecarsParse(t *testing.T) {
	withAnchor := review.Dismissals{Rows: []review.Dismissal{{
		Fingerprint: "39946ac72a89d734",
		Path:        "a.go",
		Line:        3,
		Reason:      "la prueba existe",
		By:          "humano",
		Anchor:      "nuevo",
	}}}
	parsed, err := review.ParseDismissals(review.RenderDismissals(withAnchor))
	if err != nil {
		t.Fatalf("parse with anchor: %v", err)
	}
	if len(parsed.Rows) != 1 || parsed.Rows[0].Anchor != "nuevo" {
		t.Fatalf("rows = %+v, want the anchor round-tripped", parsed.Rows)
	}

	legacy := []byte("{\n  \"dismissed\": [\n    {\n      \"fingerprint\": \"39946ac72a89d734\",\n      \"path\": \"a.go\",\n      \"line\": 3,\n      \"reason\": \"la prueba existe\"\n    }\n  ]\n}\n")
	parsedLegacy, err := review.ParseDismissals(legacy)
	if err != nil {
		t.Fatalf("parse legacy sidecar: %v", err)
	}
	if len(parsedLegacy.Rows) != 1 || parsedLegacy.Rows[0].Anchor != "" {
		t.Fatalf("rows = %+v, want one row with no anchor", parsedLegacy.Rows)
	}
}

// generatedRawDiff and generatedShownDiff are one added bundle line in raw
// form and in the shown form a seal stores since 0494: the generated
// summary naming the path, its content omitted.
var (
	generatedRawDiff   = "diff --git a/dist/bundle.js b/dist/bundle.js\n--- a/dist/bundle.js\n+++ b/dist/bundle.js\n@@ -0,0 +1 @@\n+" + strings.Repeat("x", 600) + "\n"
	generatedShownDiff = "diff --git a/dist/bundle.js b/dist/bundle.js\n--- a/dist/bundle.js\n+++ b/dist/bundle.js\n@@ -0,0 +1 @@\n+[generated file omitted: dist/bundle.js (7 lines, 1234 bytes in the diff): generated file, diff omitted]\n"
)

// TestNovelCitationGeneratedSummaryCountsAsShown: a locator-only citation
// to a generated file whose predecessor evidence is the shown summary is
// not novel — the summary naming the path is the form in which that line
// was shown (0500 correction 9, verifier domain probe). A fragment quoted
// from the raw generated content, absent from the summary, still is.
func TestNovelCitationGeneratedSummaryCountsAsShown(t *testing.T) {
	bundleFinding := review.Finding{Path: "dist/bundle.js", Line: 1, Severity: review.Critical, Causal: true, Lens: "reliability"}
	input := func(finding review.Finding, locator, diff string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      locator,
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: diff},
		}
	}
	predecessor := review.CitationEvidence{Tree: otherTreeFixture, Diff: generatedShownDiff}

	if review.NovelCitation(input(bundleFinding, "dist/bundle.js:1 el turno se pierde", generatedRawDiff), predecessor) {
		t.Error("locator-only citation to a summarized generated file read as novel, want shown")
	}

	ordinary := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Lens: "reliability"}
	if !review.NovelCitation(input(ordinary, "a.go:3 el turno se pierde", noveltyAddedDiff), predecessor) {
		t.Error("locator to an ordinary line absent from the predecessor read as shown, want novel")
	}

	fragmentDiff := "diff --git a/dist/bundle.js b/dist/bundle.js\n--- a/dist/bundle.js\n+++ b/dist/bundle.js\n@@ -0,0 +1 @@\n+contenido generado nuevo\n"
	if !review.NovelCitation(input(bundleFinding, "dist/bundle.js \"+contenido generado nuevo\"", fragmentDiff), predecessor) {
		t.Error("a fragment absent from the shown summary read as shown, want novel (fragment semantics unchanged)")
	}
}

// twoLineDiffs are the same two content lines in opposite diff roles per
// line: context+added now, added+context in the predecessor, and the
// reverse (0500 correction 8, verifier probe).
const (
	twoLineContextAddedDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n uno\n+dos\n"
	twoLineAddedContextDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n+uno\n dos\n"
	twoLineFreshDiff        = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n uno\n+recien llegado\n"
)

// TestNovelCitationTwoLineQuoteIsRoleInsensitive: a quoted two-line
// fragment whose lines flipped diff role between predecessor and current
// evidence is the same evidence, not new — in both directions. One
// genuinely new successor line keeps the citation novel (guard).
func TestNovelCitationTwoLineQuoteIsRoleInsensitive(t *testing.T) {
	quoteOf := func(current string) string {
		switch current {
		case twoLineContextAddedDiff:
			return " uno\n+dos"
		case twoLineAddedContextDiff:
			return "+uno\n dos"
		default:
			return " uno\n+recien llegado"
		}
	}
	input := func(diff string) review.CitationInput {
		finding := review.Finding{Path: "a.go", Line: 2, Severity: review.Critical, Causal: true, Lens: "reliability"}
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      "a.go \"" + quoteOf(diff) + "\"",
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: diff},
		}
	}
	predecessor := func(diff string) review.CitationEvidence {
		return review.CitationEvidence{Tree: otherTreeFixture, Diff: diff}
	}

	cases := []struct {
		name        string
		current     string
		predecessor string
		wantNovel   bool
	}{
		{"context+added now, added+context before", twoLineContextAddedDiff, twoLineAddedContextDiff, false},
		{"added+context now, context+added before", twoLineAddedContextDiff, twoLineContextAddedDiff, false},
		{"one genuinely new successor line", twoLineFreshDiff, twoLineAddedContextDiff, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := review.NovelCitation(input(tc.current), predecessor(tc.predecessor)); got != tc.wantNovel {
				t.Errorf("NovelCitation = %v, want %v", got, tc.wantNovel)
			}
		})
	}
}

// longPayload is one diff line of 600 runes with its prefix: past the
// 500-rune shown limit, so sealed predecessor evidence holds it clipped.
func longPayloadDiff(marker byte, payload string) string {
	return "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n" + string(marker) + payload + "\n"
}

// clippedLongDiff is the shown form of longPayloadDiff: the prefixed line
// cut at the limit, marker naming its full length, as SealRefutation
// stores since 0493.
func clippedLongDiff(marker byte, payload string) string {
	line := string(marker) + payload
	clipped := line[:500] + "... [truncated: line has 600 chars]"
	return "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -2,1 +3,1 @@\n" + clipped + "\n"
}

// TestNovelCitationLongLineIsRoleAndClipInsensitive: for a line past the
// shown limit, the predecessor evidence shows only its clipped form, and
// the role prefix differs between eras — novelty must compare content
// forms, not raw prefixed needles (0500 correction 7, verifier probe).
func TestNovelCitationLongLineIsRoleAndClipInsensitive(t *testing.T) {
	payload := ""
	for i := 0; i < 599; i++ {
		payload += "x"
	}
	freshPayload := ""
	for i := 0; i < 599; i++ {
		freshPayload += "y"
	}
	finding := review.Finding{Path: "a.go", Line: 3, Severity: review.Critical, Causal: true, Why: "a.go:3 el turno se pierde", Lens: "reliability"}
	input := func(diff string) review.CitationInput {
		return review.CitationInput{
			FindingID:    "F1",
			Finding:      finding,
			Locator:      finding.Why,
			DeclaredTree: currentTreeFixture,
			Evidence:     review.CitationEvidence{Tree: currentTreeFixture, Diff: diff},
		}
	}
	predecessor := func(diff string) review.CitationEvidence {
		return review.CitationEvidence{Tree: otherTreeFixture, Diff: diff}
	}

	cases := []struct {
		name        string
		current     string
		predecessor string
		wantNovel   bool
	}{
		{"added clipped predecessor, context now", longPayloadDiff(' ', payload), clippedLongDiff('+', payload), false},
		{"context clipped predecessor, added now", longPayloadDiff('+', payload), clippedLongDiff(' ', payload), false},
		{"added clipped predecessor, added now", longPayloadDiff('+', payload), clippedLongDiff('+', payload), false},
		{"genuinely new long content", longPayloadDiff('+', freshPayload), clippedLongDiff('+', payload), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := review.NovelCitation(input(tc.current), predecessor(tc.predecessor)); got != tc.wantNovel {
				t.Errorf("NovelCitation = %v, want %v", got, tc.wantNovel)
			}
		})
	}
}
