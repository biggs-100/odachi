package designserver

import (
	"strings"
	"testing"
)

// The injected inspector measures type, spacing, radius and contrast and runs
// the deterministic accessibility checks on request; the canvas can only read
// these answers because the sandboxed page posts them.
func TestTheInjectedInspectorMeasuresAndRunsQualityChecks(t *testing.T) {
	root := project(t)
	base := canvas(t, root)

	body := getText(t, base+"/artboard/pricing/01-a.html")
	for _, want := range []string{
		"odachi:measured",
		"odachi:quality",
		"odachi:quality-show",
		"odachi:located",
		"fontSize: style.fontSize",
		"lineHeight: style.lineHeight",
		"letterSpacing: style.letterSpacing",
		"padding: [style.paddingTop",
		"margin: [style.marginTop",
		"borderRadius: style.borderRadius",
		"contrast: ratio ?",
		`background: style.backgroundColor || "",`,
		"function contrastOf(a, b) {",
		"function overLayer(top, under) {",
		"function isLargeText(style) {",
		"var AA_NORMAL = 4.5;",
		"var AA_LARGE = 3;",
		"var LARGE_TEXT_PX = 24;",
		"function collectChecks() {",
		`var CHECKS = ["contrast", "target", "alt", "label", "heading"];`,
		"var MIN_TARGET = 24;",
		"var ADVISED_TARGET = 44;",
		`add("contrast", "fail", "contrast"`,
		`add("target", "fail", "targetSmall"`,
		`add("target", "advice", "targetAdvised"`,
		`add("alt", "fail", "alt"`,
		`add("label", "fail", "label"`,
		`add("heading", "fail", "heading"`,
		"skipped: entry.skipped",
		"capped: eligible.length > MAX_SCAN",
		"textScanned: textScanned",
		"data-odachi-ring",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the injected inspector does not carry %q", want)
		}
	}
}
