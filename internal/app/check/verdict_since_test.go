package check_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/biggs-100/odachi/internal/app/check"
	"github.com/biggs-100/odachi/internal/domain/gate"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// The closing refusal's correction suggestion (0488 T2): when the closing
// tree has no verdict, check names the tree a correction should start from.
// That tree must be THIS feature's verdict, never an older feature's - even
// when this feature's verdict predates the sealing fix and stores the
// literal base "HEAD", which today resolves against the closing commit and
// so fails to cover, sending the search to an older verdict.

// sinceGit wraps the fake git with the anchoring history the repaired-base
// rule reads: which commit landed each verdict's tree, that commit's
// parent, and the trees the feature range carries.
type sinceGit struct {
	check.Git
	featureTrees   []string
	commitByTree   map[string]string
	parentByCommit map[string]string
	rootCommits    map[string]bool
	refNames       map[string]bool
	emptyTreeAns   string
	// repairedAsks counts RepairedBase questions when a test wires it: the
	// closing suggestion must repair each stored base once, never per loop.
	repairedAsks *int
}

func (g sinceGit) CommitTrees(root, base string) ([]string, error) {
	return g.featureTrees, nil
}

func (g sinceGit) IsEmptyTree(root, base string) bool {
	trimmed := strings.TrimSpace(base)
	return trimmed == check.EmptyTree || (g.emptyTreeAns != "" && trimmed == g.emptyTreeAns)
}

// RepairedBase mirrors gitx.RepairedBase over this fake's history: a
// symbolic spelling anchors to the parent of the commit that landed the
// tree, a root anchor repairs to the empty tree, and a hex spelling
// resolves as the sha it names.
func (g sinceGit) RepairedBase(root, tree, base string) (string, bool) {
	if g.repairedAsks != nil {
		*g.repairedAsks++
	}
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		return "", false
	}
	if g.IsEmptyTree(root, trimmed) {
		return trimmed, true
	}
	if g.refNames[trimmed] || !hexShape(trimmed) {
		anchor := g.commitByTree[tree]
		if anchor == "" {
			return "", false
		}
		if g.rootCommits[anchor] {
			if g.emptyTreeAns == "" {
				return check.EmptyTree, true
			}
			return g.emptyTreeAns, true
		}
		parent := g.parentByCommit[anchor]
		if parent == "" {
			return "", false
		}
		return parent, true
	}
	if len(trimmed) == 40 || len(trimmed) == 64 {
		return trimmed, true
	}
	resolved, err := g.Resolve(root, trimmed)
	if err != nil || strings.TrimSpace(resolved) == "" {
		return "", false
	}
	return strings.TrimSpace(resolved), true
}

// IsEmptyTree is the fake git's answer for the placeholder spellings: the
// sha1 constant and the sha256 repository's empty tree.
func (g *fakeGit) IsEmptyTree(root, base string) bool {
	trimmed := strings.TrimSpace(base)
	return trimmed == check.EmptyTree || trimmed == "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321"
}

// RepairedBase is the fake git's repaired base: the fake carries no
// anchoring history, so a hex spelling resolves to itself and a symbolic
// one cannot be anchored here - the answer the old covering rule already
// gave a literal. Tests about anchoring wrap this fake in sinceGit.
func (g *fakeGit) RepairedBase(root, tree, base string) (string, bool) {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		return "", false
	}
	if g.IsEmptyTree(root, trimmed) {
		return trimmed, true
	}
	if !hexShape(trimmed) {
		return "", false
	}
	if len(trimmed) == 40 || len(trimmed) == 64 {
		return trimmed, true
	}
	resolved, err := g.Resolve(root, trimmed)
	if err != nil || strings.TrimSpace(resolved) == "" {
		return "", false
	}
	return strings.TrimSpace(resolved), true
}

// hexShape reports whether a spelling is made only of hex characters, the
// shape a sha carries in full or abbreviated (0488).
func hexShape(s string) bool {
	if len(s) < 4 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

// sinceVerdictFile seals a stored verdict for tree at base, optionally as
// the correction of corrects, spelled the way stores written before the
// sealing fix spell it.
func sinceVerdictFile(t *testing.T, tree, base, corrects string, at time.Time) string {
	t.Helper()
	sealed, err := domainreview.Seal(domainreview.Verdict{
		Reviewer: "claude",
		Lenses:   []string{domainreview.Reliability},
		Corrects: corrects,
	}, tree, base, at)
	if err != nil {
		t.Fatalf("sealing the seeded verdict: %v", err)
	}
	return string(domainreview.Render(sealed))
}

// The hashes of the --since fixtures: a feature that starts at featureBase,
// an older base it still covers, and the commits the feature landed.
const (
	sinceFeatureBase   = "1111111111111111111111111111111111111111"
	sinceAncestorBase  = "2222222222222222222222222222222222222222"
	sinceFirstCommit   = "3333333333333333333333333333333333333333"
	sinceSecondCommit  = "4444444444444444444444444444444444444444"
	sinceStepCommit    = "5555555555555555555555555555555555555555"
	sinceOlderTree     = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	sinceStepTree      = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	sinceCorrectedTree = "cccccccccccccccccccccccccccccccccccccccc"
)

// newClosingSince seeds a closed feature whose closing tree (currentTree)
// has no verdict; its run method executes check against a fake git whose
// feature range carries featureTrees. The store holds exactly the verdicts
// the caller adds, stamped by their modTimes through addVerdict.
type closingSince struct {
	files *fakeFiles
	// repairedAsks counts the RepairedBase questions one run asked git.
	repairedAsks int
}

func newClosingSince(t *testing.T) *closingSince {
	t.Helper()
	files := newFakeFiles(readyFiles())
	files.files[filepath.Join(dir, "odd", "tasks", "0007-turnos.md")] = []byte(reviewableDoc(sinceFeatureBase, true))
	return &closingSince{files: files}
}

// run executes the closing check and returns its result. The git answers
// the questions the close asks: the feature diff carries code, and the
// ancestor base covers the feature while nothing inside it does.
func (c *closingSince) run(t *testing.T, featureTrees []string, commitsByTree, parents map[string]string) check.Result {
	t.Helper()
	code := []string{"internal/app/check/check.go"}
	underlying := &fakeGit{
		tree:    currentTree,
		changed: code,
		betweenByFrom: map[string][]string{
			sinceFeatureBase:   code,
			sinceOlderTree:     code,
			sinceStepTree:      code,
			sinceCorrectedTree: code,
		},
		ancestor: func(older, newer string) (bool, error) {
			return older == sinceAncestorBase && newer == sinceFeatureBase, nil
		},
	}
	git := sinceGit{
		Git:            underlying,
		featureTrees:   featureTrees,
		commitByTree:   commitsByTree,
		parentByCommit: parents,
		repairedAsks:   &c.repairedAsks,
	}
	got := check.Run(check.Options{
		Dir: dir, Store: store, Base: "HEAD", TimeoutSeconds: 120, ReviewMode: true,
	}, c.files, git, &fakeShell{})
	if got.Code != int(gate.NeedsDecision) || got.Reason != check.ReasonReviewMissing {
		t.Fatalf("the closing tree without a verdict = %d/%q, want the missing-verdict refusal (%s)", got.Code, got.Reason, got.Message)
	}
	return got
}

// addVerdict stamps one verdict into the store at the given instant.
func (c *closingSince) addVerdict(t *testing.T, tree, base, corrects string, at time.Time) {
	t.Helper()
	c.files.files[reviewPath(tree)] = []byte(sinceVerdictFile(t, tree, base, corrects, at))
	if c.files.modTimes == nil {
		c.files.modTimes = map[string]time.Time{}
	}
	c.files.modTimes[reviewPath(tree)] = at
}

var (
	sinceT0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	sinceT1 = sinceT0.Add(time.Hour)
	sinceT2 = sinceT0.Add(2 * time.Hour)
)

// TestTheClosingRefusalExplainsTheStagedTreeSequence: after the closing document
// is staged, the commit hook asks for a verdict on the staged tree. The refusal
// must say that sequence -review the staged tree, acknowledge it, then commit-
// instead of only naming the review command (0547).
func TestTheClosingRefusalExplainsTheStagedTreeSequence(t *testing.T) {
	closing := newClosingSince(t)

	got := closing.run(t, []string{currentTree}, nil, nil)

	lines := strings.Join(got.Lines, "\n")
	for _, want := range []string{"staged tree", "odachi review --ack <token>", "then commit"} {
		if !strings.Contains(lines, want) {
			t.Errorf("the closing refusal does not say %q:\n%s", want, lines)
		}
	}
}

// TestTheClosingRefusalSuggestsThisFeaturesVerdictNeverAnOlderOne: the
// store's newest verdict belongs to an older feature and covers this one,
// while this feature's own verdict predates the sealing fix - it sealed
// the literal base "HEAD", which resolved today names the closing commit,
// not its ancestor. The suggestion names this feature's tree, or the human
// is sent to correct a verdict of another feature (0488).
func TestTheClosingRefusalSuggestsThisFeaturesVerdictNeverAnOlderOne(t *testing.T) {
	closing := newClosingSince(t)
	// The older feature's verdict is the store's newest and covers.
	closing.addVerdict(t, sinceOlderTree, sinceAncestorBase, "", sinceT2)
	// This feature's verdict stored the literal HEAD, and its tree landed
	// in the feature's first commit: the repaired base is that commit's
	// parent, which IS the feature base, so the repaired base covers.
	// Both halves of the preference hold -tree in range, base covering-
	// and the reporter case this step exists for is exactly this one.
	closing.addVerdict(t, sinceStepTree, "HEAD", "", sinceT1)

	got := closing.run(t,
		[]string{currentTree, sinceStepTree},
		map[string]string{sinceStepTree: sinceStepCommit, sinceOlderTree: sinceFirstCommit},
		map[string]string{sinceStepCommit: sinceFeatureBase},
	)

	lines := strings.Join(got.Lines, "\n")
	if want := "or correct it: odachi review --since " + sinceStepTree; !strings.Contains(lines, want) {
		t.Errorf("the refusal does not suggest this feature's verdict %q:\n%s", want, lines)
	}
	if strings.Contains(lines, "--since "+sinceOlderTree) {
		t.Errorf("the refusal suggests the older feature's verdict:\n%s", lines)
	}
}

// TestTheClosingRefusalDoesNotSuggestAFeatureVerdictThatBeganInsideTheFeature:
// a pre-fix verdict sealed "HEAD" from a LATER step commit repairs to a
// parent inside the feature, which does not cover the feature base. A
// correction of it would seal that same inside-feature base and check
// would refuse it again at close -suggesting it prints a --since that
// cannot clear the refusal it was printed by, the loop this feature ends.
// The preference requires covering as well as membership, so the refusal
// falls through to the older covering verdict (0488 F1).
func TestTheClosingRefusalDoesNotSuggestAFeatureVerdictThatBeganInsideTheFeature(t *testing.T) {
	closing := newClosingSince(t)
	closing.addVerdict(t, sinceOlderTree, sinceAncestorBase, "", sinceT2)
	closing.addVerdict(t, sinceStepTree, "HEAD", "", sinceT1)

	got := closing.run(t,
		[]string{currentTree, sinceStepTree},
		map[string]string{sinceStepTree: sinceStepCommit, sinceOlderTree: sinceFirstCommit},
		map[string]string{sinceStepCommit: sinceSecondCommit},
	)

	lines := strings.Join(got.Lines, "\n")
	if want := "or correct it: odachi review --since " + sinceOlderTree; !strings.Contains(lines, want) {
		t.Errorf("the refusal does not fall back to the covering verdict %q:\n%s", want, lines)
	}
	if strings.Contains(lines, "--since "+sinceStepTree) {
		t.Errorf("the refusal suggests a verdict whose repaired base began inside the feature and cannot clear it:\n%s", lines)
	}
}

// TestTheClosingRefusalOmitsTheSuggestionWhenNoVerdictCovers: with only an
// inside-began feature verdict in the store and no covering fallback, the
// refusal prints no --since at all -never a suggestion that cannot close
// (0488 F1).
func TestTheClosingRefusalOmitsTheSuggestionWhenNoVerdictCovers(t *testing.T) {
	closing := newClosingSince(t)
	closing.addVerdict(t, sinceStepTree, "HEAD", "", sinceT1)

	got := closing.run(t,
		[]string{currentTree, sinceStepTree},
		map[string]string{sinceStepTree: sinceStepCommit},
		map[string]string{sinceStepCommit: sinceSecondCommit},
	)

	lines := strings.Join(got.Lines, "\n")
	if strings.Contains(lines, "or correct it") {
		t.Errorf("the refusal suggests a verdict that cannot clear it:\n%s", lines)
	}
}

// TestTheClosingRefusalFallsBackToTheOlderCoveringVerdictWithoutAFeatureOne:
// with no verdict of this feature in the store, the suggestion keeps
// today's answer - the newest verdict whose base covers the feature
// (0488).
func TestTheClosingRefusalFallsBackToTheOlderCoveringVerdictWithoutAFeatureOne(t *testing.T) {
	closing := newClosingSince(t)
	closing.addVerdict(t, sinceOlderTree, sinceAncestorBase, "", sinceT1)

	got := closing.run(t,
		[]string{currentTree, sinceStepTree},
		map[string]string{sinceOlderTree: sinceFirstCommit},
		nil,
	)

	lines := strings.Join(got.Lines, "\n")
	if want := "or correct it: odachi review --since " + sinceOlderTree; !strings.Contains(lines, want) {
		t.Errorf("the refusal does not keep the covering fallback %q:\n%s", want, lines)
	}
}

// TestTheClosingRefusalSuggestsTheFeatureVerdictSealedWithAResolvedBase:
// a verdict sealed after the fix stores the resolved sha, and it is still
// this feature's verdict to suggest - the preference is by feature, not by
// spelling (0488).
func TestTheClosingRefusalSuggestsTheFeatureVerdictSealedWithAResolvedBase(t *testing.T) {
	closing := newClosingSince(t)
	closing.addVerdict(t, sinceOlderTree, sinceAncestorBase, "", sinceT2)
	closing.addVerdict(t, sinceStepTree, sinceFeatureBase, "", sinceT1)

	got := closing.run(t,
		[]string{currentTree, sinceStepTree},
		map[string]string{sinceStepTree: sinceStepCommit},
		nil,
	)

	lines := strings.Join(got.Lines, "\n")
	if want := "or correct it: odachi review --since " + sinceStepTree; !strings.Contains(lines, want) {
		t.Errorf("the refusal does not suggest this feature's verdict %q:\n%s", want, lines)
	}
	if strings.Contains(lines, "--since "+sinceOlderTree) {
		t.Errorf("the refusal suggests the older feature's verdict:\n%s", lines)
	}
}

// TestTheClosingRefusalSuggestsTheCorrectionChainTip: this feature's
// verdict is a correction of its step verdict, and the chain tip - the
// correction - is the tree the suggestion names, even when the store wrote
// the step verdict last (0488).
func TestTheClosingRefusalSuggestsTheCorrectionChainTip(t *testing.T) {
	closing := newClosingSince(t)
	closing.addVerdict(t, sinceOlderTree, sinceAncestorBase, "", sinceT2)
	closing.addVerdict(t, sinceStepTree, "HEAD", "", sinceT1)
	closing.addVerdict(t, sinceCorrectedTree, sinceFeatureBase, sinceStepTree, sinceT0)

	got := closing.run(t,
		[]string{currentTree, sinceCorrectedTree, sinceStepTree},
		map[string]string{sinceStepTree: sinceStepCommit},
		map[string]string{sinceStepCommit: sinceSecondCommit},
	)

	lines := strings.Join(got.Lines, "\n")
	if want := "or correct it: odachi review --since " + sinceCorrectedTree; !strings.Contains(lines, want) {
		t.Errorf("the refusal does not suggest the chain tip %q:\n%s", want, lines)
	}
	if strings.Contains(lines, "--since "+sinceStepTree) {
		t.Errorf("the refusal suggests the corrected step verdict instead of its correction:\n%s", lines)
	}
}

// TestTheClosingSuggestionRepairsEachInFeatureBaseOnce: the suggestion asks
// whether each in-feature verdict's repaired base covers the feature -for a
// symbolic stored base that repair is show-ref probes plus a whole-history
// log-. Asking it in the membership loop and again in the tip loop pays the
// repair twice per verdict on every check, hook included: each in-feature
// verdict is repaired exactly once (0488 correction F1).
func TestTheClosingSuggestionRepairsEachInFeatureBaseOnce(t *testing.T) {
	closing := newClosingSince(t)
	closing.addVerdict(t, sinceOlderTree, sinceAncestorBase, "", sinceT2)
	closing.addVerdict(t, sinceStepTree, "HEAD", "", sinceT1)
	closing.addVerdict(t, sinceCorrectedTree, sinceFeatureBase, sinceStepTree, sinceT0)

	got := closing.run(t,
		[]string{currentTree, sinceCorrectedTree, sinceStepTree},
		map[string]string{sinceStepTree: sinceStepCommit},
		map[string]string{sinceStepCommit: sinceFeatureBase},
	)

	lines := strings.Join(got.Lines, "\n")
	if want := "or correct it: odachi review --since " + sinceCorrectedTree; !strings.Contains(lines, want) {
		t.Errorf("the refusal does not suggest the chain tip %q:\n%s", want, lines)
	}
	// Two verdicts stand in the feature range (the step and its correction);
	// the older feature's verdict is out of range and its base is never
	// repaired. One repair per in-feature verdict, two in all.
	if closing.repairedAsks != 2 {
		t.Errorf("the suggestion repaired stored bases %d time(s), want 2 (once per in-feature verdict)", closing.repairedAsks)
	}
}
