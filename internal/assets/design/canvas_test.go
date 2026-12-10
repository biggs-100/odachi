package design

import (
	"strings"
	"testing"
)

// The canvas can only name a gap it can see: the page reads the manifest's
// screenshot and calls the artboard that has none by name (0176).
func TestTheCanvasNamesAnArtboardWithoutAScreenshot(t *testing.T) {
	page := string(Canvas())
	for _, want := range []string{"artboard.screenshot", "no screenshot"} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// The plugin is thin on purpose: the queue contract lives in odachi's Go tests, and
// the plugin only hands each file to the session and removes it.
func TestThePluginDeliversTheQueue(t *testing.T) {
	plugin := string(Plugin())
	for _, want := range []string{"ctx.session.prompt", "design-queue", "unlink"} {
		if !strings.Contains(plugin, want) {
			t.Errorf("the plugin does not carry %q", want)
		}
	}
}

// A second open moves the tab that is already there: the page listens for the
// server's show event, updates the URL in place, and re-renders. The artboards are
// sandboxed, so the picker and the mode message are the only way in.
func TestTheCanvasMovesOnAShowEvent(t *testing.T) {
	page := string(Canvas())
	for _, want := range []string{"show:", "searchParams.set(\"design\"", "sandbox", "allow-scripts", "odachi:pick", "odachi:comment-mode", "Chosen", "Compare", "handoffs", "previewUrl", "Back to canvas", "odachi:pins", "odachi:blur", "Send all", "Collect", "enterFocus", "shiftKey", "Design system"} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
	if strings.Contains(page, "allow-scripts allow-same-origin") || strings.Contains(page, `sandbox", "allow-same-origin`) {
		t.Errorf("the canvas grants the artboard its own origin: the sandbox is not a sandbox")
	}
}

// The inspector mode is wired end to end: the page asks for measured values,
// the injected inspector answers with them, the measurement goes to the match
// route, and the panel can turn a mismatch into the fix comment. Any missing
// link leaves a button that does nothing.
func TestTheCanvasInspectsAnElementAgainstTheSystem(t *testing.T) {
	page := string(Canvas())
	for _, want := range []string{
		`id="inspect-mode"`,
		"odachi:inspect-mode",
		"odachi:measured",
		"api/system/match",
		"Ask agent to fix",
		"no token",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// The remembered layout is wired into the canvas: the arrangement selector,
// the per-arrangement classes, the GET that restores it and the POST that
// persists a drag. A missing link means the layout the server saved is never
// shown or never kept.
func TestTheCanvasAppliesAndPersistsTheLayout(t *testing.T) {
	page := string(Canvas())
	for _, want := range []string{
		`id="layout-mode"`,
		"layout-row",
		"layout-column",
		"layout-grid",
		"layout-free",
		"/layout",
		"arrangement",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// Each board menu offers Export HTML against the export route: the download
// is the one link, so a missing menu entry is an export nobody can reach.
func TestTheCanvasOffersExportHTMLOnEachBoard(t *testing.T) {
	page := string(Canvas())
	for _, want := range []string{
		"Export HTML",
		"/export/",
		"download",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// The size selector resizes what the artboard is drawn at — Phone and Tablet
// presets, Desktop as the manifest size, a custom width/height pair, and All
// sizes side by side — without ever touching the manifest, which stays the
// size the design was authored at.
func TestTheCanvasSizesAnArtboardByDevice(t *testing.T) {
	page := string(Canvas())
	for _, want := range []string{
		`id="size-mode"`,
		"value=\"phone\"",
		"value=\"tablet\"",
		"value=\"desktop\"",
		"value=\"all\"",
		"value=\"custom\"",
		"390",
		"844",
		"820",
		"1180",
		"data-size",
		"size-custom-w",
		"size-custom-h",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}
