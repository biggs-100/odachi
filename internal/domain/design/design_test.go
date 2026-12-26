package design_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/design"
)

// fixture is the manifest the skill writes, kept as bytes: the format is a
// contract with every client, so a test reads it the way an older writer wrote it.
const fixture = `{
  "title": "Pricing page",
  "brief": "Pricing page for a note-taking app aimed at students",
  "feature": "odd/tasks/pricing-page.md",
  "artboards": [
    { "file": "01-comparison-table.html", "title": "Comparison table", "tradeoff": "Dense and scannable; weaker emotional pull", "width": 1440, "height": 900 },
    { "file": "02-single-plan-hero.html", "title": "Single plan hero", "tradeoff": "Strong focus; hides plan differences", "width": 1440, "height": 900 }
  ]
}
`

func TestAManifestFromTheSkillParsesAndRendersBack(t *testing.T) {
	got, err := design.ParseManifest([]byte(fixture))
	if err != nil {
		t.Fatalf("ParseManifest: %v", err)
	}
	if got.Title != "Pricing page" || len(got.Artboards) != 2 {
		t.Fatalf("manifest = %+v", got)
	}
	if got.Feature != "odd/tasks/pricing-page.md" {
		t.Errorf("the feature link is lost: %q", got.Feature)
	}

	// Round trip: the canonical bytes parse to the same manifest.
	again, err := design.ParseManifest(design.RenderManifest(got))
	if err != nil {
		t.Fatalf("ParseManifest(Render): %v", err)
	}
	if again.Title != got.Title || len(again.Artboards) != len(got.Artboards) || again.Artboards[0].Tradeoff != got.Artboards[0].Tradeoff {
		t.Fatalf("round trip lost content: %+v", again)
	}
}

// A manifest that the canvas cannot draw is refused by name, so the skill learns
// what to fix instead of a design that opens empty.
func TestAManifestTheCanvasCannotDrawIsRefusedByName(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"not json", "{", "valid JSON"},
		{"no title", `{"artboards":[{"file":"a.html","tradeoff":"x","width":1,"height":1}]}`, "no title"},
		{"no artboard", `{"title":"x","artboards":[]}`, "no artboard"},
		{"a path instead of a file", `{"title":"x","artboards":[{"file":"../a.html","tradeoff":"x","width":1,"height":1}]}`, "has no path"},
		{"the same file twice", `{"title":"x","artboards":[{"file":"a.html","tradeoff":"x","width":1,"height":1},{"file":"a.html","tradeoff":"y","width":1,"height":1}]}`, "twice"},
		{"no viewport", `{"title":"x","artboards":[{"file":"a.html","tradeoff":"x"}]}`, "no viewport"},
		{"no tradeoff", `{"title":"x","artboards":[{"file":"a.html","width":1,"height":1}]}`, "tradeoff"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := design.ParseManifest([]byte(c.raw))
			if err == nil {
				t.Fatalf("a manifest that cannot be drawn parsed")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not say %q", err, c.want)
			}
		})
	}
}

// The manifest names the screenshot the artboard was judged by: the file sits
// beside the artboard, and the canonical bytes keep it, so a client that has no
// command reads the same name the next writer writes.
func TestAManifestNamesTheScreenshotItWasJudgedBy(t *testing.T) {
	raw := `{"title":"x","artboards":[{"file":"01-home.html","title":"Home","tradeoff":"x","width":1440,"height":1000,"screenshot":"01-home.png"}]}`

	got, err := design.ParseManifest([]byte(raw))
	if err != nil {
		t.Fatalf("ParseManifest: %v", err)
	}
	if out := string(design.RenderManifest(got)); !strings.Contains(out, `"screenshot": "01-home.png"`) {
		t.Fatalf("the canonical manifest lost the screenshot:\n%s", out)
	}
}

// A screenshot that is not a file inside the design folder is refused by name,
// the way the artboard's own file is: a manifest names files, not paths.
func TestAScreenshotOutsideTheFolderIsRefusedByName(t *testing.T) {
	for _, shot := range []string{"../01-home.png", "shots/01-home.png", `shots\\01-home.png`} {
		t.Run(shot, func(t *testing.T) {
			raw := `{"title":"x","artboards":[{"file":"01-home.html","tradeoff":"x","width":1,"height":1,"screenshot":"` + shot + `"}]}`
			_, err := design.ParseManifest([]byte(raw))
			if err == nil {
				t.Fatalf("a screenshot outside the folder parsed: %q", shot)
			}
			if !strings.Contains(err.Error(), "screenshot") {
				t.Fatalf("error %q does not name the screenshot", err)
			}
		})
	}
}

// commentsFixture is the sample the skill documents, verbatim: a client that has
// no command reads this file, so its shape is part of the contract.
const commentsFixture = `{
  "version": 1,
  "comments": [
    { "id": "k3x9p2ab", "file": "02-bold.html", "selector": "body > header > h1", "excerpt": "Ship faster", "comment": "Make the headline shorter.", "createdAt": "2026-10-26T10:00:00.000Z", "status": "open", "sentAt": null, "resolvedAt": null },
    { "id": "m7q2w9cd", "file": "02-bold.html", "selector": "#cta", "excerpt": "Start", "comment": "The button jumps during the hover transition.", "screenshot": ".screenshots/m7q2w9cd.png", "createdAt": "2026-10-26T10:05:00.000Z", "status": "open", "sentAt": null, "resolvedAt": null }
  ]
}
`

func TestTheCommentsFileFromTheSkillParses(t *testing.T) {
	got, err := design.ParseComments([]byte(commentsFixture))
	if err != nil {
		t.Fatalf("ParseComments: %v", err)
	}
	if len(got.Open()) != 2 {
		t.Fatalf("open comments = %d, want 2", len(got.Open()))
	}
	if got.Comments[1].Screenshot != ".screenshots/m7q2w9cd.png" {
		t.Errorf("the screenshot is lost: %+v", got.Comments[1])
	}
}

// A version this binary does not know is refused by name: accepting the future in
// silence is how a format stops being a contract.
func TestACommentsVersionThisBinaryDoesNotKnowIsRefused(t *testing.T) {
	raw := strings.Replace(commentsFixture, `"version": 1`, `"version": 9`, 1)
	_, err := design.ParseComments([]byte(raw))
	if err == nil || !strings.Contains(err.Error(), "version 9") {
		t.Fatalf("error = %v, want the version named", err)
	}
}

// Resolving keeps every entry, in order, and names the ids it did not find: the
// file is the history of what a person asked for, and an agent that resolves a typo
// must learn it was a typo.
func TestResolveKeepsTheHistoryAndNamesWhatItDidNotFind(t *testing.T) {
	got, err := design.ParseComments([]byte(commentsFixture))
	if err != nil {
		t.Fatalf("ParseComments: %v", err)
	}

	after, missing := got.Resolve([]string{"k3x9p2ab", "nope"}, "2026-10-31T00:00:00.000Z")

	if len(after.Comments) != 2 {
		t.Fatalf("resolving dropped entries: %d", len(after.Comments))
	}
	if after.Comments[0].Status != design.StatusResolved || after.Comments[0].ResolvedAt == nil || *after.Comments[0].ResolvedAt == "" {
		t.Errorf("the comment was not resolved: %+v", after.Comments[0])
	}
	if after.Comments[1].Status != design.StatusOpen {
		t.Errorf("a comment nobody named was resolved: %+v", after.Comments[1])
	}
	if len(missing) != 1 || missing[0] != "nope" {
		t.Errorf("missing = %v, want [nope]", missing)
	}
	if len(after.Open()) != 1 {
		t.Errorf("open after resolve = %d, want 1", len(after.Open()))
	}
}

// Reopening brings a resolved comment back to open, keeps every other field and
// the order of the history, and names the ids it did not find.
func TestReopenBringsAResolvedCommentBackAndKeepsTheRest(t *testing.T) {
	got, err := design.ParseComments([]byte(commentsFixture))
	if err != nil {
		t.Fatalf("ParseComments: %v", err)
	}
	sentAt := "2026-10-26T10:01:00.000Z"
	got.Comments[0].SentAt = &sentAt

	resolved, _ := got.Resolve([]string{"k3x9p2ab"}, "2026-10-31T00:00:00.000Z")
	reopened, missing := resolved.Reopen([]string{"k3x9p2ab", "nope"})

	if len(reopened.Comments) != 2 {
		t.Fatalf("reopening dropped entries: %d", len(reopened.Comments))
	}
	if reopened.Comments[0].Status != design.StatusOpen || reopened.Comments[0].ResolvedAt != nil {
		t.Errorf("the comment was not reopened: %+v", reopened.Comments[0])
	}
	if reopened.Comments[0].CreatedAt != "2026-10-26T10:00:00.000Z" {
		t.Errorf("reopening changed another field: %+v", reopened.Comments[0])
	}
	if reopened.Comments[0].SentAt == nil || *reopened.Comments[0].SentAt != sentAt {
		t.Errorf("reopening changed sentAt: %+v", reopened.Comments[0].SentAt)
	}
	if reopened.Comments[1].Status != design.StatusOpen {
		t.Errorf("a comment nobody named changed: %+v", reopened.Comments[1])
	}
	if len(missing) != 1 || missing[0] != "nope" {
		t.Errorf("missing = %v, want [nope]", missing)
	}
}

// The file the writer emits parses back to what it wrote, and an unset date is null
// -the shape the skill documents and the fixture carries- not an empty string.
func TestTheCommentsFileRoundTrips(t *testing.T) {
	got, err := design.ParseComments([]byte(commentsFixture))
	if err != nil {
		t.Fatalf("ParseComments: %v", err)
	}

	rendered := string(design.RenderComments(got))
	if !strings.Contains(rendered, `"sentAt": null`) || !strings.Contains(rendered, `"resolvedAt": null`) {
		t.Fatalf("an unset date is not null:\n%s", rendered)
	}

	again, err := design.ParseComments([]byte(rendered))
	if err != nil {
		t.Fatalf("ParseComments(Render): %v", err)
	}
	if len(again.Comments) != len(got.Comments) {
		t.Fatalf("round trip lost comments: %d vs %d", len(again.Comments), len(got.Comments))
	}
	if again.Comments[0].ID != got.Comments[0].ID || again.Comments[0].Status != got.Comments[0].Status || again.Comments[0].Screenshot != got.Comments[0].Screenshot {
		t.Fatalf("round trip changed a comment: %+v vs %+v", again.Comments[0], got.Comments[0])
	}

	// A resolved comment carries the moment, and survives the same trip.
	resolved, _ := got.Resolve([]string{"k3x9p2ab"}, "2026-11-01T00:00:00.000Z")
	back, err := design.ParseComments(design.RenderComments(resolved))
	if err != nil {
		t.Fatalf("ParseComments(Render(resolved)): %v", err)
	}
	if back.Comments[0].ResolvedAt == nil || *back.Comments[0].ResolvedAt != "2026-11-01T00:00:00.000Z" {
		t.Fatalf("the resolution did not survive: %+v", back.Comments[0])
	}
}

const partsFixture = `{
  "version": 1,
  "parts": [
    { "id": "p1", "file": "02-bold.html", "selector": "#cta", "excerpt": "Start", "note": "Only the button.", "createdAt": "2026-10-26T10:00:00.000Z", "status": "open", "sentAt": "2026-10-26T10:01:00.000Z", "resolvedAt": null },
    { "id": "p2", "file": "02-bold.html", "selector": "h1", "note": "Only the title.", "createdAt": "2026-10-26T10:05:00.000Z", "status": "open", "sentAt": null, "resolvedAt": null }
  ]
}
`

// Resolving and reopening a part keeps every other field (including sentAt),
// keeps the order, never mutates the original, and names missing ids.
func TestResolveAndReopenAPartKeepsEveryOtherField(t *testing.T) {
	got, err := design.ParseParts([]byte(partsFixture))
	if err != nil {
		t.Fatalf("ParseParts: %v", err)
	}
	if len(got.Parts) != 2 || got.Parts[0].ID != "p1" || got.Parts[1].ID != "p2" {
		t.Fatalf("ParseParts = %+v", got.Parts)
	}

	resolved, missing := got.Resolve([]string{"p1", "nope"}, "2026-10-31T00:00:00.000Z")
	if len(resolved.Parts) != 2 || resolved.Parts[0].Status != design.PartStatusResolved || resolved.Parts[0].ResolvedAt == nil {
		t.Fatalf("Resolve = %+v", resolved.Parts)
	}
	if resolved.Parts[0].SentAt == nil || *resolved.Parts[0].SentAt != "2026-10-26T10:01:00.000Z" {
		t.Errorf("Resolve changed sentAt: %+v", resolved.Parts[0])
	}
	if resolved.Parts[0].Note != "Only the button." || resolved.Parts[0].CreatedAt != "2026-10-26T10:00:00.000Z" {
		t.Errorf("Resolve changed another field: %+v", resolved.Parts[0])
	}
	if resolved.Parts[1].Status != design.PartStatusOpen {
		t.Errorf("a part nobody named changed: %+v", resolved.Parts[1])
	}
	if got.Parts[0].Status != design.PartStatusOpen {
		t.Error("Resolve mutated the original list")
	}
	if len(missing) != 1 || missing[0] != "nope" {
		t.Errorf("missing = %v, want [nope]", missing)
	}

	reopened, missing := resolved.Reopen([]string{"p1"})
	if len(missing) != 0 {
		t.Errorf("Reopen missing = %v, want none", missing)
	}
	if reopened.Parts[0].Status != design.PartStatusOpen || reopened.Parts[0].ResolvedAt != nil {
		t.Errorf("Reopen = %+v", reopened.Parts[0])
	}
	if reopened.Parts[0].SentAt == nil || *reopened.Parts[0].SentAt != "2026-10-26T10:01:00.000Z" {
		t.Errorf("Reopen changed sentAt: %+v", reopened.Parts[0])
	}

	rendered := string(design.RenderParts(reopened))
	if !strings.Contains(rendered, `"sentAt": "2026-10-26T10:01:00.000Z"`) || !strings.Contains(rendered, `"resolvedAt": null`) {
		t.Errorf("RenderParts lost a field:\n%s", rendered)
	}
	again, err := design.ParseParts([]byte(rendered))
	if err != nil {
		t.Fatalf("ParseParts(RenderParts): %v", err)
	}
	if len(again.Parts) != 2 || again.Parts[1].SentAt != nil {
		t.Errorf("round trip changed a part: %+v", again.Parts)
	}
}

// A parts file with an unknown version or an unusable entry is refused by name.
func TestPartsRefuseUnknownVersionAndUnusableEntries(t *testing.T) {
	bad := []struct {
		name string
		raw  string
	}{
		{"version", `{"version": 9, "parts": []}`},
		{"json", `{"version": 1, "parts": [}`},
		{"id", `{"version": 1, "parts": [{"id": "", "file": "a.html", "selector": "h1", "note": "x", "status": "open"}]}`},
		{"file", `{"version": 1, "parts": [{"id": "p", "file": "", "selector": "h1", "note": "x", "status": "open"}]}`},
		{"selector", `{"version": 1, "parts": [{"id": "p", "file": "a.html", "selector": "", "note": "x", "status": "open"}]}`},
		{"note", `{"version": 1, "parts": [{"id": "p", "file": "a.html", "selector": "h1", "note": " ", "status": "open"}]}`},
		{"status", `{"version": 1, "parts": [{"id": "p", "file": "a.html", "selector": "h1", "note": "x", "status": "done"}]}`},
	}
	for _, test := range bad {
		if _, err := design.ParseParts([]byte(test.raw)); err == nil {
			t.Errorf("%s: ParseParts accepted %s", test.name, test.raw)
		}
	}
}

// The feature link is a relative .md under odd/tasks/ and nothing else; the
// command and the canvas use the same rule.
func TestValidFeatureDocAcceptsOnlyOddTasksMarkdown(t *testing.T) {
	for _, good := range []string{"odd/tasks/pricing.md", "odd/tasks/0557-canvas-export-handoff.md"} {
		if !design.ValidFeatureDoc(good) {
			t.Errorf("ValidFeatureDoc(%q) = false, want true", good)
		}
	}
	for _, bad := range []string{"", "brief.md", "odd/tasks/pricing.txt", "odd/tasks/../pricing.md", "odd/tasks/sub/../../pricing.md", "/odd/tasks/pricing.md", "odd/tasks/pricing.md "} {
		if design.ValidFeatureDoc(bad) {
			t.Errorf("ValidFeatureDoc(%q) = true, want false", bad)
		}
	}
}

// The command and the canvas record a handoff through the same transition: the
// chosen artboard, the status (sent by default), the first SentAt kept and the
// preview kept unless a new one is given.
func TestHandoffDecisionAppliesAndKeepsSentAt(t *testing.T) {
	initial := design.Handoffs{Version: 1, Handoffs: map[string]design.Handoff{}}
	state := initial.Apply(design.HandoffDecision{File: "02-b.html", Feature: "odd/tasks/pricing.md", Note: "keep", At: "t1"})
	if len(initial.Handoffs) != 0 || initial.Chosen != "" {
		t.Errorf("Apply mutated the original state: %+v", initial)
	}
	entry := state.Handoffs["02-b.html"]
	if state.Chosen != "02-b.html" || entry.Status != design.HandoffSent || entry.SentAt != "t1" || entry.UpdatedAt != "t1" || entry.Feature != "odd/tasks/pricing.md" || entry.Note != "keep" {
		t.Fatalf("first Apply = %+v / %+v", state, entry)
	}

	state = state.Apply(design.HandoffDecision{File: "02-b.html", Status: design.HandoffInProgress, Preview: "http://localhost:3000", Note: "working", At: "t2"})
	entry = state.Handoffs["02-b.html"]
	if entry.SentAt != "t1" {
		t.Errorf("Apply changed the first SentAt: %+v", entry)
	}
	if entry.UpdatedAt != "t2" || entry.Status != design.HandoffInProgress || entry.PreviewURL != "http://localhost:3000" || entry.Note != "working" {
		t.Errorf("second Apply = %+v", entry)
	}

	// A new chosen artboard keeps the previous entry untouched and the old
	// preview only survives when no new one is given.
	state = state.Apply(design.HandoffDecision{File: "01-a.html", At: "t3"})
	if state.Chosen != "01-a.html" || state.Handoffs["01-a.html"].Status != design.HandoffSent || state.Handoffs["01-a.html"].SentAt != "t3" {
		t.Errorf("third Apply = %+v", state)
	}
	if state.Handoffs["02-b.html"].PreviewURL != "http://localhost:3000" {
		t.Errorf("another artboard's handoff changed: %+v", state.Handoffs["02-b.html"])
	}
}

// The feature History sentence is the same for the command and the canvas.
func TestHandoffChosenTextNamesAlternativesOrTheOnlyArtboard(t *testing.T) {
	withTwo := design.HandoffChosenText("pricing", "02-b.html", []string{"01-a.html"})
	if withTwo != "design/pricing/02-b.html chosen for this feature; the alternatives are 01-a.html" {
		t.Errorf("HandoffChosenText with alternatives = %q", withTwo)
	}
	only := design.HandoffChosenText("pricing", "01-a.html", nil)
	if only != "design/pricing/01-a.html chosen for this feature; it is the only artboard" {
		t.Errorf("HandoffChosenText alone = %q", only)
	}
}
