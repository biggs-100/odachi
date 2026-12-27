package design

import (
	"strings"
	"testing"
)

// canvasSource is everything the browser runs for the canvas: the markup, the
// stylesheet and the script, which are served as three embedded files.
func canvasSource() string {
	return string(Canvas()) + "\n" + string(CanvasCSS()) + "\n" + string(CanvasJS())
}

// The canvas ships as three embedded files: the markup links its same-origin
// stylesheet and script, so the canvas CSP can refuse inline code.
func TestTheCanvasShipsAsMarkupStylesheetAndScript(t *testing.T) {
	page := string(Canvas())
	if !strings.Contains(page, `<link id="canvas-style" rel="stylesheet" href="canvas.css">`) {
		t.Errorf("canvas.html does not link canvas.css")
	}
	if !strings.Contains(page, `<script src="canvas.js"></script>`) {
		t.Errorf("canvas.html does not load canvas.js")
	}
	for _, forbidden := range []string{"<style", "<script>", `style="`, " onclick=", " onchange=", " onload="} {
		if strings.Contains(page, forbidden) {
			t.Errorf("canvas.html carries %q; the canvas CSP refuses inline code and styles", forbidden)
		}
	}
	if strings.Contains(page, "function render()") {
		t.Errorf("canvas.html still carries the inline script")
	}
	css := string(CanvasCSS())
	for _, want := range []string{":root { color-scheme: light;", "@media (prefers-reduced-motion: reduce) {", "#inspector { position:fixed;", ".frame-wrap.artboard-frames { display:flex;"} {
		if !strings.Contains(css, want) {
			t.Errorf("canvas.css does not carry %q", want)
		}
	}
	if strings.Contains(css, "<style") || strings.Contains(css, "</style>") {
		t.Errorf("canvas.css carries HTML style tags")
	}
	js := string(CanvasJS())
	for _, want := range []string{"(function () {", `"use strict";`} {
		if !strings.Contains(js, want) {
			t.Errorf("canvas.js does not carry %q", want)
		}
	}
	if !strings.HasSuffix(js, "})();\n") {
		t.Errorf("canvas.js does not end with the closing IIFE")
	}
	if strings.Contains(js, "<script") || strings.Contains(js, "</script>") {
		t.Errorf("canvas.js carries HTML script tags")
	}
}

// The canvas can only name a gap it can see: the page reads the manifest's
// screenshot and calls the artboard that has none by name (0176).
func TestTheCanvasNamesAnArtboardWithoutAScreenshot(t *testing.T) {
	page := canvasSource()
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
	page := canvasSource()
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
	page := canvasSource()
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
	page := canvasSource()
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
	page := canvasSource()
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
	page := canvasSource()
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

// The canvas navigates the way a person expects: zoom stays anchored at the
// pointer, the wheel over an artboard is handled once (the shield has no wheel
// listener of its own), Fit measures every board and the view is remembered.
func TestTheCanvasAnchorsZoomFitsEveryBoardAndRemembersTheView(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		"var ZOOM_MIN = 0.05, ZOOM_MAX = 4;",
		`var VIEW_KEY = "odachi-design:view";`,
		"function zoomAt(clientX, clientY, nextZoom) {",
		"function zoomCenter(factor) {",
		"function fitAll() {",
		"boards.scrollWidth",
		"boards.scrollHeight",
		`window.addEventListener("resize", function () {`,
		"if (event.ctrlKey || event.metaKey) {",
		"window.localStorage.setItem(VIEW_KEY, JSON.stringify({",
		`stage.addEventListener("scroll", function () { updateMinimap(); savePrefs(); });`,
		"Navigate: scroll or drag to pan, Ctrl/Cmd + wheel zooms. Click an artboard to focus it at 100%.",
		"minimap: state.minimap,",
		"panelCollapsed: state.panelCollapsed",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
	for _, forbidden := range []string{
		`shield.addEventListener("wheel", onWheel`,
		"the wheel scrolls.",
		"Navigate: the wheel zooms, drag pans.",
		"var widest = 0;",
	} {
		if strings.Contains(page, forbidden) {
			t.Errorf("the canvas still carries the old behavior %q", forbidden)
		}
	}
}

// The canvas is keyboard driven: artboard shields are buttons that open on
// Enter or Space, single-key shortcuts cover the modes and navigation, and a
// dialog lists them so the human can discover them.
func TestTheCanvasIsKeyboardDrivenAndHasAShortcutsDialog(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="shortcuts-open"`,
		`aria-keyshortcuts="C"`,
		`aria-keyshortcuts="I"`,
		`<dialog id="shortcuts" aria-labelledby="shortcuts-title">`,
		`shield.setAttribute("role", "button");`,
		`shield.setAttribute("tabindex", "0");`,
		"function bindShield(shield, board, label) {",
		`shield.addEventListener("keydown", function (event) {`,
		`shield.addEventListener("keyup", function (event) {`,
		"function blurControl() {",
		"blurControl();",
		"if (state.space) { state.spaceDragged = true; }",
		"if (!state.space) {",
		"event.preventDefault();",
		"function panBy(dx, dy) {",
		"function openShortcuts() {",
		"function closeShortcuts() {",
		`shortcutsDialog.removeAttribute("open");`,
		`key === state.keys.fit || key === "0"`,
		`key === "ArrowLeft" || key === "ArrowRight" || key === "ArrowUp" || key === "ArrowDown"`,
		"if (event.shiftKey && event.key === \"Escape\") {",
		`if (event.key === "Escape") {`,
		"if (compareOpen()) {",
		"compareBox.style.display = \"none\";",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// A comment or handoff change refreshes the panel, pins and board headers in
// place: it never rebuilds the boards or exits focus, and the system board and
// artboards are reloaded by assigning their own src because sandboxed frames are
// cross-origin.
func TestTheCanvasRefreshesCommentsWithoutRebuildingBoards(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		"function reloadDesigns() {",
		"function refreshPanels() {",
		"function updateBoardHeads() {",
		"function refreshPins() {",
		`if (names.indexOf("comments") >= 0 || names.indexOf("handoffs") >= 0 || names.indexOf("parts") >= 0) { refreshPanels(); }`,
		`names.indexOf("system.html") >= 0`,
		`frame.__pins = pinBox;`,
		`extra.__pins = extraPins;`,
		`className: "frame-unit"`,
		`var live = current();`,
		`if (live) { sendPins(live, frame, pinBox); }`,
		`if (live) { sendPins(live, extra, extraPins); }`,
		`var box = frame.__pins || frame.parentElement.querySelector(".pins");`,
		`systemFrame.src = systemFrame.src;`,
		`target.src = target.src;`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
	for _, forbidden := range []string{
		`frame.contentWindow.location.reload()`,
	} {
		if strings.Contains(page, forbidden) {
			t.Errorf("the canvas still carries the cross-origin reload %q", forbidden)
		}
	}
}

// The comments panel is a review surface: filters with counts, excerpt, date,
// sent state, screenshot previews, reopen and copy, and the real Send all count.
func TestTheCommentsPanelShowsFiltersStatesScreenshotsAndActions(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="filter-open"`,
		`id="filter-resolved"`,
		`id="send-all"`,
		`Send all (0)`,
		"function updateSendAllLabel() {",
		`button.textContent = t("Send all ({count})", { count: unsent });`,
		"function jumpToComment(comment) {",
		"function copyComment(comment) {",
		"function reopen_(id) {",
		`className: "comment-shot"`,
		`src: "api/design/" + design.slug + "/screenshots/" + encodeURIComponent(name),`,
		`api("api/design/" + state.slug + "/comments/" + id + "/reopen", {`,
		`t("Reopen")`,
		`t("Copy")`,
		`t("Resolve")`,
		`state.commentFilter = "open";`,
		`state.commentFilter = "resolved";`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// The element inspector measures type, spacing, radius and contrast, matches
// numeric lengths against the token table served at GET api/system/tokens, and
// copies its report; Ask agent to fix names numeric mismatches and failing
// contrast too.
func TestTheInspectorMeasuresTypeSpacingRadiusAndContrast(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="insp-copy"`,
		"function loadSystemTokens() {",
		`api("api/system/tokens")`,
		"function normalizeLength(value, measured) {",
		"function matchTokenValue(value, measured, label) {",
		"function tokenValueLine(label, value, measured) {",
		"function spacingLine(label, sides, measured) {",
		"function contrastLine(contrast, largeText) {",
		"function inspectionLines(measured, report) {",
		"function isUnmatchedLength(label, value, measured) {",
		"function inspectionFindings(measured, report) {",
		"function copyInspection() {",
		`copyToClipboard(m.file + " - " + m.selector + "\n" + (m.lines || []).join("\n"), t("copied inspection of {selector}", { selector: m.selector }));`,
		`tokenValueLine("Font size", measured.fontSize, measured)`,
		`tokenValueLine("Line height", measured.lineHeight, measured)`,
		`tokenValueLine("Letter spacing", measured.letterSpacing, measured)`,
		`spacingLine("Padding", measured.padding, measured)`,
		`spacingLine("Margin", measured.margin, measured)`,
		`tokenValueLine("Radius", measured.borderRadius, measured)`,
		`t("Box") + ": " + (measured.width || 0) + "×" + (measured.height || 0) + " px"`,
		"contrastLine(measured.contrast, measured.largeText)",
		`var need = contrast.need;`,
		`[["Font size", measured.fontSize], ["Line height", measured.lineHeight], ["Letter spacing", measured.letterSpacing], ["Radius", measured.borderRadius]]`,
		`measured.contrast.ratio < measured.contrast.need`,
		"WCAG AA ",
		`largeText ? t(" for large text") : ""`,
		"system tokens unavailable",
		`var lines = m.findings || [];`,
		`fontSize: data.fontSize,`,
		`padding: data.padding,`,
		`borderRadius: data.borderRadius,`,
		`rootFontSize: data.rootFontSize,`,
		`contrast: data.contrast`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// The Quality tab asks every artboard's injected inspector for deterministic
// accessibility checks, groups the findings per frame, lets the human show or
// comment on one, and survives comment refreshes without a full render.
func TestTheQualityTabRunsDeterministicAccessibilityChecks(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="panel-tabs"`,
		`id="tab-comments"`,
		`id="tab-quality"`,
		`id="comments-panel"`,
		`id="quality-panel"`,
		`id="quality-run"`,
		`id="quality-summary"`,
		`role="tablist"`,
		`aria-selected="true"`,
		`var QUALITY_NAMES = { contrast: "Contrast", target: "Target size", alt: "Alt text", label: "Labels", heading: "Headings" };`,
		"function qualityKey(frame) {",
		"function runQualityChecks() {",
		"function forgetQuality(frame) {",
		"function renderQuality() {",
		`forgetQuality(target);`,
		`"An artboard reloaded; run checks again to refresh its findings."`,
		"function showQualityIssue(entry, issue) {",
		"function commentOnIssue(entry, issue) {",
		`if (entry.sizeLabel === "All sizes") {`,
		"function setPanelTab(tab) {",
		`frame.contentWindow.postMessage({ type: "odachi:quality" }, "*");`,
		`frame.contentWindow.postMessage({ type: "odachi:quality-show", selector: issue.selector }, "*");`,
		`data.type === "odachi:quality"`,
		`data.type === "odachi:located"`,
		"Run checks to scan contrast, alt text, labels, heading order and target size in every artboard.",
		"No answer from the artboard; reload it and run checks again.",
		`t("Only the first {count} elements were checked (the artboard has more).", { count: entry.scanned })`,
		`t("Only the first {count} text elements were checked for contrast.", { count: entry.textScanned })`,
		`t("Contrast could not be measured on {count} text elements (a gradient, transparency or an unreadable color is in the way).", { count: unmeasured })`,
		"state.quality[qk].textScanned = data.textScanned || 0;",
		`state.quality = {};`,
		`state.panelTab = tab === "quality" || tab === "parts" ? tab : "comments";`,
		`document.getElementById("tab-comments").addEventListener("click", function () { setPanelTab("comments"); });`,
		`document.getElementById("tab-quality").addEventListener("click", function () { setPanelTab("quality"); });`,
		`document.getElementById("quality-run").addEventListener("click", runQualityChecks);`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// Compare shows both panes at the artboard's real size and scales them together
// when the pair is wider than the window; a resolved comment card keeps saying
// whether it was sent.
func TestCompareScalesToFitAndResolvedCardsShowDelivery(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="compare-fit-field"`,
		`id="compare-fit"`,
		`id="compare-scroll"`,
		`id="compare-sizer"`,
		`id="compare-panes"`,
		"function compareWith(design, artboard, previewUrl) {",
		"function closeCompare() {",
		"function layoutCompare() {",
		"artboardFrame.width = artboard.width;",
		"appFrame.width = artboard.width;",
		`field.style.display = wide ? "inline-flex" : "none";`,
		`panes.style.transform = scale === 1 ? "none" : "scale(" + scale.toFixed(3) + ")";`,
		`sizer.style.width = scale === 1 ? "" : Math.ceil(neededWidth * scale) + "px";`,
		`sizer.style.height = scale === 1 ? "" : Math.ceil(panes.offsetHeight * scale) + "px";`,
		`document.getElementById("compare-fit").addEventListener("change", layoutCompare);`,
		`if (compareOpen()) { layoutCompare(); }`,
		"function commentState(comment) {",
		`var delivery = t(comment.sentAt ? "sent" : "not sent");`,
		`return comment.status === "resolved" ? t("resolved") + " · " + delivery : delivery;`,
		"function reviewCard(item, bodyText, extra, actions, options) {",
		"function reviewActions(item, resolve, reopen, copy) {",
		`commentState(item) + (item.createdAt ? " · " + item.createdAt : "")`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// The minimap shows every board and the visible viewport, moves only the view,
// and the panel collapses; the header wraps instead of overflowing at narrow
// widths.
func TestTheCanvasDrawsTheMinimapAndLetsThePanelCollapse(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="minimap"`,
		`id="minimap-map"`,
		`id="minimap-toggle"`,
		`id="comments-toggle"`,
		`document.getElementById("minimap-toggle").addEventListener("click", function () { setMinimap(!state.minimap); });`,
		`document.getElementById("comments-toggle").addEventListener("click", function () { setPanelCollapsed(!state.panelCollapsed); });`,
		`"minimap-board chosen"`,
		`"minimap-view"`,
		"function updateMinimap() {",
		"function moveViewToMinimap(event) {",
		"function setMinimap(on) {",
		"function setPanelCollapsed(collapsed) {",
		"body.panel-collapsed { --aside:0px; }",
		"--aside:clamp(260px,28vw,320px);",
		"header { display:flex; flex-wrap:wrap;",
		`key === state.keys.minimap`,
		`key === state.keys.panel`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// The single-key shortcuts can be rebound from the shortcuts dialog, refused
// when reserved or duplicated, reset to the defaults and remembered in prefs.
func TestTheKeyboardShortcutsAreCustomizableAndRemembered(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`var DEFAULT_KEYS = { navigate: "v", comment: "c", inspect: "i", fit: "f", minimap: "m", panel: "]", help: "?" };`,
		"var SHORTCUT_ACTIONS = [",
		`var RESERVED_KEYS = ["0", "+", "-", "=", "_", " ", "arrowleft", "arrowright", "arrowup", "arrowdown", "escape", "enter", "tab"];`,
		"function copyDefaultKeys() {",
		"function normalizeShortcut(raw) {",
		"function shortcutLabel(key) {",
		"function actionLabel(id) {",
		"function validShortcutFor(actionID, raw) {",
		`if (lowered === " " || RESERVED_KEYS.indexOf(lowered) >= 0) { return { error: t("That key is reserved; choose another one.") }; }`,
		`if (event.key === "Tab") { return; }`,
		`if (RESERVED_KEYS.indexOf(event.key.toLowerCase()) >= 0) {`,
		`state.keys = copyDefaultKeys();`,
		"function loadShortcutKeys(saved) {",
		"function updateShortcutUI() {",
		"function rebindShortcut(input) {",
		`state.keys = loadShortcutKeys(savedPrefs.keys);`,
		`keys: state.keys`,
		`input.value = shortcutLabel(state.keys[id]);`,
		`set("mode", shortcutLabel(state.keys.comment));`,
		`set("fit", shortcutLabel(state.keys.fit) + " 0");`,
		`set("shortcuts-open", shortcutLabel(state.keys.help));`,
		`input.value = shortcutLabel(state.keys[actionID]);`,
		`errorLine.textContent = checked.error;`,
		`if (checked.key === state.keys[actionID]) {`,
		`state.keys[actionID] = checked.key;`,
		`if (event.key.length === 1) {`,
		`event.target.value = event.key;`,
		`rebindShortcut(event.target);`,
		`shortcutInputs[si].addEventListener("change", function (event) { rebindShortcut(event.target); });`,
		`document.getElementById("shortcuts-reset").addEventListener("click", function () {`,
		`shortcutsDialog.addEventListener("cancel", function (event) {`,
		`if (document.activeElement && document.activeElement.classList.contains("shortcut-key")) {`,
		`id="shortcuts-error"`,
		`id="shortcuts-reset"`,
		`data-action="navigate"`,
		`data-action="comment"`,
		`data-action="inspect"`,
		`data-action="fit"`,
		`data-action="minimap"`,
		`data-action="panel"`,
		`data-action="help"`,
		`>Reset shortcuts</button>`,
		`"A shortcut is one character."`,
		`"That key is reserved; choose another one."`,
		`t("That key is already used by {action}.", { action: t(action.label) })`,
		`announce(t("Shortcuts reset to the defaults."));`,
		`key === state.keys.navigate`,
		`key === state.keys.comment`,
		`key === state.keys.inspect`,
		`key === state.keys.help`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// The theme switch is a persisted view preference and reduced motion is honored.
func TestTheThemeSwitchAndReducedMotion(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="theme"`,
		`<option value="auto" data-i18n="Auto">Auto</option>`,
		`<option value="light" data-i18n="Light">Light</option>`,
		`<option value="dark" data-i18n="Dark">Dark</option>`,
		`function applyTheme() {`,
		`document.documentElement.setAttribute("data-theme", state.theme);`,
		`document.documentElement.removeAttribute("data-theme");`,
		`if (["auto", "light", "dark"].indexOf(savedPrefs.theme) >= 0) { state.theme = savedPrefs.theme; }`,
		`theme: state.theme,`,
		`:root:not([data-theme="light"])`,
		`:root[data-theme="dark"]`,
		`@media (prefers-reduced-motion: reduce) {`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// Every artboard header exports PNG and PDF beside HTML, and the handoff
// decision is recorded from the canvas through the same state the command
// writes.
func TestTheCanvasExportsPngAndPdfAndRecordsTheHandoff(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="export-stage"`,
		`holder.id = "print-holder";`,
		`t("Export PNG")`,
		`t("Export PDF")`,
		`t("Export HTML")`,
		`exportPng.addEventListener("click", function () { exportArtboardPng(design, artboard); });`,
		`exportPdf.addEventListener("click", function () { exportArtboardPdf(design, artboard); });`,
		"function exportArtboardPng(design, artboard) {",
		"function withTimeout(promise, ms, message) {",
		`navigator.mediaDevices.getDisplayMedia({ video: { displaySurface: "browser" }, audio: false, preferCurrentTab: true })`,
		`document.body.classList.add("exporting");`,
		`document.body.classList.remove("exporting");`,
		`track.addEventListener("ended", function () {`,
		`"The capture stopped before the artboard could be read."`,
		`var served = fetch(design.urls[artboard.file], { cache: "no-store" }).then(function (response) {`,
		`t("The artboard answered HTTP {status}.", { status: response.status })`,
		`context.drawImage(video, rect.left * sx, rect.top * sy, rect.width * sx, rect.height * sy, 0, 0, canvas.width, canvas.height);`,
		`canvas.toBlob(resolve, "image/png");`,
		`var name = artboard.file.replace(/\.[^.]+$/, "") + ".png";`,
		`"Tab capture is not available in this browser; use your browser's screenshot tool instead."`,
		"function stageExportFrame(design, artboard) {",
		"function captureExportFrame(stream, staged) {",
		"function cropExportFrame(video, frame) {",
		`return captureExportFrame(stream, staged).then(function (video) {`,
		`return cropExportFrame(video, staged.frame);`,
		"function exportArtboardPdf(design, artboard) {",
		`if (exportingPdf) { return; }`,
		`withTimeout(fetch(url, { cache: "no-store" }), 5000, t("The artboard did not answer in time."))`,
		`withTimeout(loaded, 5000, t("The artboard did not load in time."))`,
		`return sheet.insertRule("@page { size: " + width + "px " + height + "px; margin: 0; }", sheet.cssRules.length);`,
		`removePageRule(sheet, pageRule);`,
		`var styleLink = document.getElementById("canvas-style");`,
		`window.addEventListener("afterprint", done);`,
		`window.print();`,
		`t("Implement this")`,
		`implement.addEventListener("click", function () { implementThis(design, artboard); });`,
		"function implementThis(design, artboard) {",
		`if (state.handoffPending) { return; }`,
		`state.handoffPending = true;`,
		`api("api/design/" + design.slug + "/handoff", {`,
		`t("handoff sent: {file}", { file: artboard.file })`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// Parts are created from the picked element in Comment mode, listed in their
// own tab, and resolved or reopened through the canvas routes.
func TestTheCanvasShowsAndCreatesParts(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="tab-parts"`,
		`id="parts-panel"`,
		`id="parts-count"`,
		`id="parts-toolbar"`,
		`id="parts-send"`,
		`id="parts"`,
		`id="part"`,
		`>Implement only this</button>`,
		"function renderParts() {",
		"function newPartID() {",
		"function savePart() {",
		`if (!state.pending || state.partPending) { return; }`,
		`state.partPending = true;`,
		`id: state.pending.partId,`,
		"function sendParts() {",
		"function resolvePart_(id) {",
		"function reopenPart_(id) {",
		"function copyPart(part) {",
		`api("api/design/" + state.slug + "/parts", {`,
		`api("api/design/" + state.slug + "/parts/send", {`,
		`api("api/design/" + state.slug + "/parts/" + id, {`,
		`api("api/design/" + state.slug + "/parts/" + id + "/reopen", {`,
		`send: true`,
		`t("part sent: {selector}", { selector: part.selector })`,
		`t("part saved, not queued: {error}", { error: reply.queueError })`,
		`t("part saved; send it with Send in Parts")`,
		`t("part saved; this canvas has no session to send it to")`,
		`"No parts yet. In Comment mode click an element in an artboard and choose Implement only this."`,
		`document.getElementById("part").addEventListener("click", savePart);`,
		`document.getElementById("parts-send").addEventListener("click", sendParts);`,
		`document.getElementById("tab-parts").addEventListener("click", function () { setPanelTab("parts"); });`,
		`if (state.panelTab === "parts") { renderParts(); }`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// The canvas speaks English and Spanish; the choice is remembered and applied
// live to static labels, tabs and the dynamic panels without rebuilding boards.
func TestTheCanvasSwitchesLanguageAndAnnouncesChanges(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="lang"`,
		`<option value="en">English</option>`,
		`<option value="es">Español</option>`,
		`var ES = {`,
		`"Copy": "Copiar",`,
		`"Back to canvas": "Volver al lienzo",`,
		`"Comments": "Comentarios",`,
		`"Quality": "Calidad",`,
		`"Parts": "Partes",`,
		`"Low contrast": "Contraste bajo",`,
		`"Navigate: scroll or drag to pan, Ctrl/Cmd + wheel zooms. Click an artboard to focus it at 100%."`,
		`function t(text, vars) {`,
		`var out = state.lang === "es" && Object.prototype.hasOwnProperty.call(ES, text) ? ES[text] : text;`,
		`out = out.replace(/\{(\w+)\}/g, function (_, name) {`,
		`function collectI18n() {`,
		`function applyI18n() {`,
		`function applyLanguage() {`,
		`document.documentElement.lang = state.lang === "es" ? "es" : "en";`,
		`applyI18n();`,
		`renderComments();`,
		`renderQuality();`,
		`renderParts();`,
		`if (savedPrefs.lang === "es") { state.lang = "es"; }`,
		`lang: state.lang,`,
		`state.lang = event.target.value === "es" ? "es" : "en";`,
		`data-i18n="Comments"`,
		`data-i18n="Quality"`,
		`data-i18n="Parts"`,
		`data-i18n="Copy"`,
		`data-i18n-aria-label="Theme"`,
		`data-i18n-placeholder="What should change here?"`,
		`function announce(message) {`,
		`function say(message) {`,
		`role="status" aria-live="polite" aria-atomic="true"`,
		`id="announcer"`,
		`node.textContent = String(message);`,
		`stateLine.textContent = message;`,
		`announce(message);`,
		`function exitFocus(silent) {`,
		`var quiet = silent === true;`,
		`say(t("Back to canvas"));`,
		`if (state.focus) { exitFocus(true); }`,
		`document.getElementById("back").addEventListener("click", function () { exitFocus(); });`,
		`function updateSystemBoardLabels() {`,
		`head.parentNode.replaceChild(systemBoardHead(), head);`,
		`function systemBoardHead() {`,
		`function allSizesLabel(width, height) {`,
		`function modeHint() {`,
		`updateSystemBoardLabels();`,
		`function updateShieldLabels() {`,
		`shield.setAttribute("aria-label", artboardShieldLabel(title));`,
		`function artboardShieldLabel(title) { return t("Focus artboard: {title}", { title: title }); }`,
		`updateShieldLabels();`,
		`"Quality checks finished, but 1 artboard did not answer.": "Los chequeos terminaron, pero 1 lámina no respondió.",`,
		`"Quality checks finished, but {count} artboards did not answer.": "Los chequeos terminaron, pero {count} láminas no respondieron.",`,
		`refreshPins();`,
		`function qualitySummaryAnnounce() {`,
		`qualitySummaryAnnounce();`,
		`alt: t("Screenshot attached to the comment"),`,
		`"Screenshot attached to the comment": "Captura adjunta al comentario",`,
		`"comment saved, not queued: {error}": "comentario guardado, sin encolar: {error}",`,
		`message = t("comment saved, not queued: {error}", { error: comment.queueError });`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// Compare traps keyboard focus inside its dialog and returns focus to the
// element that opened it when closed, including when Shift+Esc comes from the
// sandboxed artboard.
func TestCompareTrapsFocusAndRestoresIt(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`id="compare" role="dialog" aria-modal="true"`,
		`function trapFocus(container, event) {`,
		`document.addEventListener("focusin", function (event) {`,
		`if (!compareOpen() || compareBox.contains(event.target)) { return; }`,
		`restore: document.activeElement`,
		`document.getElementById("compare-back").focus();`,
		`if (restore && document.contains(restore) && typeof restore.focus === "function") { restore.focus(); }`,
		`if (event.key === "Tab" && compareOpen()) {`,
		`trapFocus(compareBox, event);`,
		`if (data.type === "odachi:blur") {`,
		`if (compareOpen()) {`,
		`closeCompare();`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}

// On a touch screen one finger pans the stage, two fingers pinch zoom at their
// midpoint and a tap on an artboard still focuses it.
func TestTheCanvasHandlesTouchGestures(t *testing.T) {
	page := canvasSource()
	for _, want := range []string{
		`#stage { flex:1; overflow:auto; position:relative; cursor:grab; touch-action:none;`,
		`body.has-focus #stage { touch-action:auto; }`,
		`function touchDistance(a, b) {`,
		`function onTouchStart(event) {`,
		`function onTouchMove(event) {`,
		`function onTouchEnd(event) {`,
		`var touchGesture = null;`,
		`stage.addEventListener("touchstart", onTouchStart, { passive: false });`,
		`stage.addEventListener("touchmove", onTouchMove, { passive: false });`,
		`stage.addEventListener("touchend", onTouchEnd);`,
		`stage.addEventListener("touchcancel", onTouchCancel);`,
		`function onTouchCancel() { touchGesture = null; }`,
		`var control = node && node.closest ? node.closest("button, a[href], input, select, textarea, label, summary") : null;`,
		`if (!shield && control) { return; }`,
		`stage.scrollLeft = touchGesture.left - dx;`,
		`stage.scrollTop = touchGesture.top - dy;`,
		`zoomAt(midX, midY, touchGesture.zoom * (touchDistance(a, b) / touchGesture.distance));`,
		`if (gesture.mode === "pan" && !gesture.moved && gesture.shield && !state.comment && !state.inspect) {`,
		`if (board) { enterFocus(board); }`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the canvas does not carry %q", want)
		}
	}
}
