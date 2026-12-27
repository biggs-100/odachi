package design

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The canvas page has no JavaScript test framework, but a few of its rules are
// pure functions (length normalization, comment state, the translation lookup)
// and a broken one of those would still pass every substring test. When `node`
// is on PATH this test runs them for real; without node it skips, never fails.
func TestTheCanvasPureRulesBehave(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on PATH; pure JavaScript rules are checked in a browser instead")
	}

	dir := t.TempDir()
	pagePath := filepath.Join(dir, "canvas.html")
	if err := os.WriteFile(pagePath, Canvas(), 0o644); err != nil {
		t.Fatal(err)
	}
	jsPath := filepath.Join(dir, "canvas.js")
	if err := os.WriteFile(jsPath, CanvasJS(), 0o644); err != nil {
		t.Fatal(err)
	}
	scriptPath := filepath.Join(dir, "canvas-rules-check.js")
	if err := os.WriteFile(scriptPath, []byte(canvasRulesCheck), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(node, scriptPath, pagePath, jsPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node %s: %v\n%s", scriptPath, err, output)
	}
	if !strings.Contains(string(output), "ok") {
		t.Fatalf("the rules check printed no ok:\n%s", output)
	}
}

// canvasRulesCheck extracts the real functions and the real ES dictionary from
// the embedded canvas script (never a copy) and exercises them; the markup is
// read separately for the static translation keys.
const canvasRulesCheck = `
const fs = require("fs");
const assert = require("assert");
const html = fs.readFileSync(process.argv[2], "utf8");
const source = fs.readFileSync(process.argv[3], "utf8");
const lines = source.split("\n");

function block(startPredicate, endPredicate, name) {
  const start = lines.findIndex(startPredicate);
  if (start < 0) throw new Error("not found: " + name);
  let end = start + 1;
  while (end < lines.length && !endPredicate(lines[end])) end++;
  if (end >= lines.length) throw new Error("unterminated: " + name);
  return lines.slice(start, end + 1).join("\n");
}

function fn(name) {
  return block(
    (line) => line.startsWith("  function " + name + "("),
    (line) => line === "  }",
    "function " + name
  );
}

const ES = new Function("return " + block(
  (line) => line.startsWith("  var ES = {"),
  (line) => line === "  };",
  "ES"
).replace(/^  var ES = /, ""))();

const state = { lang: "en" };
const t = new Function("state", "ES", fn("t") + "\nreturn t;")(state, ES);
const normalizeLength = new Function(fn("normalizeLength") + "\nreturn normalizeLength;")();
const commentState = new Function("t", fn("commentState") + "\nreturn commentState;")(t);
const SIZE_PRESETS = new Function("return " + block(
  (line) => line.startsWith("  var SIZE_PRESETS = {"),
  (line) => line === "  };",
  "SIZE_PRESETS"
).replace(/^  var SIZE_PRESETS = /, ""))();
const sizeLabel = new Function("t", "SIZE_PRESETS", fn("sizeLabel") + "\nreturn sizeLabel;")(t, SIZE_PRESETS);
const allSizesLabel = new Function("t", "SIZE_PRESETS", "sizeLabel", fn("allSizesLabel") + "\nreturn allSizesLabel;")(t, SIZE_PRESETS, sizeLabel);
const modeState = { inspect: false, comment: false };
const modeHint = new Function("state", "t", fn("modeHint") + "\nreturn modeHint;")(modeState, t);

// 1. Lengths in different CSS units normalize to px before comparing.
const measured = { fontSize: "16px", rootFontSize: "16px" };
assert.strictEqual(normalizeLength("16px", measured), "16px");
assert.strictEqual(normalizeLength("1rem", measured), "16px");
assert.strictEqual(normalizeLength("2rem", measured), "32px");
assert.strictEqual(normalizeLength("1.5em", measured), "24px");
assert.strictEqual(normalizeLength("1.5", measured), "24px");
assert.strictEqual(normalizeLength("150%", measured), "24px");
assert.strictEqual(normalizeLength("8px", measured), "8px");
assert.strictEqual(normalizeLength("8PX", measured), "8px");
assert.strictEqual(normalizeLength("normal", measured), "normal");
assert.strictEqual(normalizeLength("auto", measured), "auto");
assert.strictEqual(normalizeLength("calc(1rem + 2px)", measured), "calc(1rem + 2px)");
assert.strictEqual(
  normalizeLength("2rem", { fontSize: "16px", rootFontSize: "20px" }),
  "40px"
);

// 2. The translation lookup falls back to English and substitutes variables.
assert.strictEqual(t("Copy"), "Copy");
assert.strictEqual(t("not a key"), "not a key");
assert.strictEqual(t("Send all ({count})", { count: 3 }), "Send all (3)");
state.lang = "es";
assert.strictEqual(t("Copy"), "Copiar");
assert.strictEqual(t("Send all ({count})", { count: 3 }), "Enviar todo (3)");
assert.strictEqual(t("not a key"), "not a key");

// 3. A resolved comment still says whether it was sent, in both languages.
assert.strictEqual(commentState({ status: "open", sentAt: null }), "no enviado");
assert.strictEqual(commentState({ status: "open", sentAt: "t" }), "enviado");
assert.strictEqual(commentState({ status: "resolved", sentAt: "t" }), "resuelto · enviado");
assert.strictEqual(commentState({ status: "resolved", sentAt: null }), "resuelto · no enviado");
state.lang = "en";
assert.strictEqual(commentState({ status: "open", sentAt: null }), "not sent");
assert.strictEqual(commentState({ status: "open", sentAt: "t" }), "sent");
assert.strictEqual(commentState({ status: "resolved", sentAt: "t" }), "resolved · sent");
assert.strictEqual(commentState({ status: "resolved", sentAt: null }), "resolved · not sent");

// 4. The All sizes label is composed from SIZE_PRESETS, in both languages.
state.lang = "en";
assert.strictEqual(allSizesLabel(1440, 900), "All sizes (Phone 390×844 · Tablet 820×1180 · Manifest 1440×900)");
state.lang = "es";
assert.strictEqual(allSizesLabel(1440, 900), "Todos los tamaños (Teléfono 390×844 · Tablet 820×1180 · Manifiesto 1440×900)");
SIZE_PRESETS.phone.w = 375;
SIZE_PRESETS.phone.h = 812;
state.lang = "en";
assert.strictEqual(allSizesLabel(1440, 900), "All sizes (Phone 375×812 · Tablet 820×1180 · Manifest 1440×900)");
SIZE_PRESETS.phone.w = 390;
SIZE_PRESETS.phone.h = 844;

// 5. The visible hint and the mode announcements share one source.
state.lang = "en";
assert.strictEqual(modeHint(), "Navigate: scroll or drag to pan, Ctrl/Cmd + wheel zooms. Click an artboard to focus it at 100%.");
modeState.comment = true;
assert.strictEqual(modeHint(), "Comment mode: click an element in an artboard. Clicks do not follow links. Esc leaves.");
modeState.inspect = true;
assert.strictEqual(modeHint(), "Inspect mode: click an element to measure it against design/system.md. Esc leaves.");
modeState.comment = false;
modeState.inspect = false;
state.lang = "es";
assert.strictEqual(modeHint(), "Navegar: desplaza o arrastra para mover, Ctrl/Cmd + rueda hace zoom. Haz clic en una lámina para enfocarla al 100%.");
state.lang = "en";

// 6. Every static data-i18n string has a Spanish entry.
const staticKeys = new Set();
for (const m of html.matchAll(/data-i18n="([^"]+)"/g)) staticKeys.add(m[1]);
for (const m of html.matchAll(/data-i18n-(?:title|aria-label|placeholder)="([^"]+)"/g)) staticKeys.add(m[1]);
const missingStatic = [...staticKeys].filter((key) => !Object.prototype.hasOwnProperty.call(ES, key));
assert.deepStrictEqual(missingStatic, [], "data-i18n keys missing from ES");

// 7. Every literal first argument of t(...) has a Spanish entry too.
function firstArg(index) {
  let depth = 0, quote = null;
  for (let i = index; i < source.length; i++) {
    const c = source[i];
    if (quote) {
      if (c === "\\") { i++; continue; }
      if (c === quote) quote = null;
      continue;
    }
    if (c === '"' || c === "'") { quote = c; continue; }
    if (c === "(") { depth++; continue; }
    if (c === ")") { depth--; if (depth === 0) return source.slice(index + 1, i); continue; }
    if (c === "," && depth === 1) return source.slice(index + 1, i);
  }
  return "";
}
const missingDynamic = [];
const callRe = /(?<![A-Za-z0-9_$.])t\(/g;
let match;
while ((match = callRe.exec(source))) {
  const arg = firstArg(match.index + 1);
  for (const literal of arg.matchAll(/"((?:[^"\\]|\\.)*)"/g)) {
    let value;
    try { value = JSON.parse('"' + literal[1] + '"'); } catch (error) { continue; }
    // A nested ternary inside one t(...) call lists alternatives; only whole
    // argument strings are dictionary keys, but every alternative in ES is fine
    // to require as well, except the plain lowercase values of theme checks.
    if (value === "auto" || value === "light") continue;
    if (!Object.prototype.hasOwnProperty.call(ES, value)) missingDynamic.push(value);
  }
}
assert.deepStrictEqual([...new Set(missingDynamic)], [], "t() keys missing from ES");

console.log("ok");
`
