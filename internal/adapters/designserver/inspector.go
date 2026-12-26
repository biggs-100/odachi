package designserver

import "strings"

// inspector is the script every artboard receives: a sandboxed page cannot be
// read by the canvas, so the page itself names the element a person clicks,
// measures it in inspect mode, answers pins, runs the accessibility checks when
// the canvas asks (odachi:quality) and locates a finding (odachi:quality-show).
// It stays quiet until the canvas asks for something.
const inspector = `<script>(function () {
  "use strict";
  if (window.parent === window) { return; }
  var commenting = false;
  var inspecting = false;

  function post(message) { window.parent.postMessage(message, "*"); }

  function squeeze(text) { return String(text || "").replace(/\s+/g, " ").trim(); }

  function clip(text, max) {
    text = String(text || "");
    return text.length > max ? text.slice(0, max - 1) + "\u2026" : text;
  }

  function selectorFor(node) {
    var parts = [];
    while (node && node.nodeType === 1 && parts.length < 5) {
      var part = node.tagName.toLowerCase();
      if (node.id) { parts.unshift(part + "#" + node.id); break; }
      var parent = node.parentElement;
      if (parent) {
        var index = 1;
        for (var i = 0; i < parent.children.length; i++) {
          if (parent.children[i] === node) { break; }
          if (parent.children[i].tagName === node.tagName) { index++; }
        }
        part += ":nth-of-type(" + index + ")";
      }
      parts.unshift(part);
      node = parent;
    }
    return parts.join(" > ");
  }

  function ownText(element) {
    var text = "";
    for (var i = 0; i < element.childNodes.length; i++) {
      if (element.childNodes[i].nodeType === 3) { text += element.childNodes[i].textContent; }
    }
    return squeeze(text);
  }

  function parseColor(text) {
    if (typeof text !== "string") { return null; }
    var match = /^rgba?\(\s*([\d.]+)\s*[, ]\s*([\d.]+)\s*[, ]\s*([\d.]+)\s*(?:[,/]\s*([\d.]+)(%?)\s*)?\)$/.exec(text.trim());
    if (!match) { return null; }
    var alpha = match[4] === undefined ? 1 : Number(match[4]) / (match[5] ? 100 : 1);
    var color = { r: Number(match[1]), g: Number(match[2]), b: Number(match[3]), a: alpha };
    if (![color.r, color.g, color.b].every(function (channel) { return channel >= 0 && channel <= 255; })) { return null; }
    return alpha >= 0 && alpha <= 1 ? color : null;
  }

  // The background behind an element: its own and its ancestors' backgrounds
  // composited up to the first opaque one, over the white page. A gradient or
  // a color this cannot read makes it null instead of guessing.
  function backgroundOf(element) {
    var layers = [];
    for (var node = element; node; node = node.parentElement) {
      var style = window.getComputedStyle(node);
      if (style.backgroundImage && style.backgroundImage !== "none") { return null; }
      var color = parseColor(style.backgroundColor);
      if (color === null && style.backgroundColor && style.backgroundColor !== "transparent") { return null; }
      if (color && color.a > 0) {
        layers.push(color);
        if (color.a >= 1) { break; }
      }
    }
    var base = { r: 255, g: 255, b: 255, a: 1 };
    for (var i = layers.length - 1; i >= 0; i--) {
      base = layers[i].a >= 1 ? { r: layers[i].r, g: layers[i].g, b: layers[i].b, a: 1 } : overLayer(layers[i], base);
    }
    return base;
  }

  function linear(value) {
    var unit = value / 255;
    return unit <= 0.04045 ? unit / 12.92 : Math.pow((unit + 0.055) / 1.055, 2.4);
  }

  function luminance(color) {
    return 0.2126 * linear(color.r) + 0.7152 * linear(color.g) + 0.0722 * linear(color.b);
  }

  // WCAG contrast ratio, and the same floored to two decimals: 4.499 is not a pass.
  function contrastOf(a, b) {
    var high = Math.max(luminance(a), luminance(b));
    var low = Math.min(luminance(a), luminance(b));
    var ratio = (high + 0.05) / (low + 0.05);
    return { ratio: ratio, text: String(Math.floor(ratio * 100) / 100) };
  }

  function hexOf(color) {
    return "#" + [color.r, color.g, color.b].map(function (channel) {
      return Math.round(channel).toString(16).padStart(2, "0");
    }).join("");
  }

  function rgbText(color) {
    return "rgb(" + Math.round(color.r) + ", " + Math.round(color.g) + ", " + Math.round(color.b) + ")";
  }

  // top composited over under, either translucent (alpha kept, channels not
  // premultiplied), rounded to whole channels.
  function overLayer(top, under) {
    var a = top.a + under.a * (1 - top.a);
    if (a <= 0) { return { r: 0, g: 0, b: 0, a: 0 }; }
    function mix(t, u) { return Math.round((t * top.a + u * under.a * (1 - top.a)) / a); }
    return { r: mix(top.r, under.r), g: mix(top.g, under.g), b: mix(top.b, under.b), a: a };
  }

  function fadedUp(element) {
    for (var node = element; node; node = node.parentElement) {
      var own = parseFloat(window.getComputedStyle(node).opacity);
      if (isFinite(own) && own < 1) { return true; }
    }
    return false;
  }

  // The element's text and background as finally seen: backgrounds composite
  // up to the first opaque one, and each ancestor's opacity fades what it holds
  // over what lies behind it, ending over the white page. Null when the text is
  // not drawn at all or a gradient or unreadable color is in the way.
  function seenColorsOf(element, color) {
    if (!fadedUp(element)) {
      var behind = backgroundOf(element);
      if (!behind || color.a <= 0) { return null; }
      return { foreground: color.a < 1 ? overLayer(color, behind) : { r: color.r, g: color.g, b: color.b }, background: behind };
    }
    var text = color;
    var beside = { r: 0, g: 0, b: 0, a: 0 };
    var drawn = color.a;
    for (var node = element; node; node = node.parentElement) {
      var style = window.getComputedStyle(node);
      var covered = text.a >= 1 && beside.a >= 1;
      if (!covered) {
        if (style.backgroundImage && style.backgroundImage !== "none") { return null; }
        var fill = parseColor(style.backgroundColor);
        if (fill === null && style.backgroundColor && style.backgroundColor !== "transparent") { return null; }
        if (fill && fill.a > 0) {
          text = overLayer(text, fill);
          beside = overLayer(beside, fill);
        }
      }
      var own = parseFloat(style.opacity);
      if (isFinite(own) && own < 1) {
        var fade = Math.max(own, 0);
        drawn *= fade;
        text = { r: text.r, g: text.g, b: text.b, a: text.a * fade };
        beside = { r: beside.r, g: beside.g, b: beside.b, a: beside.a * fade };
      }
    }
    if (drawn <= 0) { return null; }
    var page = { r: 255, g: 255, b: 255, a: 1 };
    function seen(layer) {
      var color = overLayer(layer, page);
      return { r: color.r, g: color.g, b: color.b };
    }
    return { foreground: seen(text), background: seen(beside) };
  }

  function weightOf(value) {
    if (value === "bold") { return 700; }
    var number = parseFloat(value);
    return isFinite(number) ? number : 400;
  }

  // WCAG 2.x text contrast: AA asks 4.5:1, or 3:1 for large text (24 px, or
  // 18.66 px at 700 weight). The inspector and the Quality checks share this
  // one rule so their verdicts can never disagree.
  var AA_NORMAL = 4.5;
  var AA_LARGE = 3;
  var LARGE_TEXT_PX = 24;
  var LARGE_TEXT_BOLD_PX = 18.66;
  var LARGE_TEXT_BOLD_WEIGHT = 700;

  function isLargeText(style) {
    var size = parseFloat(style.fontSize);
    return isFinite(size) && (size >= LARGE_TEXT_PX || (size >= LARGE_TEXT_BOLD_PX && weightOf(style.fontWeight) >= LARGE_TEXT_BOLD_WEIGHT));
  }

  function measure(element) {
    var style = window.getComputedStyle(element);
    var rect = element.getBoundingClientRect();
    var textColor = parseColor(style.color);
    var seen = textColor ? seenColorsOf(element, textColor) : null;
    var ratio = seen ? contrastOf(seen.foreground, seen.background) : null;
    var large = isLargeText(style);
    return {
      selector: selectorFor(element),
      color: style.color,
      // The element's own declared background, never a composited or inherited
      // one: token matching and the fix comment ask about what this element declares.
      background: style.backgroundColor || "",
      fontFamily: style.fontFamily,
      fontSize: style.fontSize,
      fontWeight: style.fontWeight,
      lineHeight: style.lineHeight,
      letterSpacing: style.letterSpacing,
      padding: [style.paddingTop, style.paddingRight, style.paddingBottom, style.paddingLeft],
      margin: [style.marginTop, style.marginRight, style.marginBottom, style.marginLeft],
      borderRadius: style.borderRadius,
      width: Math.round(rect.width),
      height: Math.round(rect.height),
      rootFontSize: parseFloat(window.getComputedStyle(document.documentElement).fontSize) || 16,
      largeText: large,
      contrast: ratio ? { ratio: ratio.ratio, text: ratio.text, foreground: hexOf(seen.foreground), background: hexOf(seen.background), need: large ? AA_LARGE : AA_NORMAL } : null
    };
  }

  // ---- accessibility checks ----
  // The canvas cannot read a sandboxed artboard's DOM, so the checks run here,
  // inside the page, when the canvas asks for them (odachi:quality). Each
  // check is deterministic: a passing run is the same list every time.
  var CHECKS = ["contrast", "target", "alt", "label", "heading"];
  var MAX_FAILURES = 20;
  var MAX_ADVICE = 10;
  var MAX_SCAN = 3000;
  var MAX_TEXT = 300;
  var MIN_TARGET = 24;
  var ADVISED_TARGET = 44;
  var SKIPPED_TAGS = { html: 1, head: 1, meta: 1, link: 1, script: 1, style: 1, noscript: 1, template: 1, title: 1, base: 1 };
  var UNLABELED_INPUTS = { hidden: 1, submit: 1, button: 1, reset: 1, image: 1 };
  var LABEL_HINT = "Add a <label for>, aria-label or aria-labelledby; a placeholder is not a label.";

  function isShown(element, style) {
    if (style.display === "none" || style.visibility === "hidden" || style.visibility === "collapse" || parseFloat(style.opacity) === 0) { return false; }
    var rect = element.getBoundingClientRect();
    return rect.width > 0 && rect.height > 0;
  }

  function isInteractive(element) {
    var tag = element.localName;
    if (element.hasAttribute("disabled")) { return false; }
    if (tag === "a") { return element.hasAttribute("href"); }
    if (tag === "button" || tag === "select" || tag === "textarea") { return true; }
    if (tag === "input") { return (element.getAttribute("type") || "").toLowerCase() !== "hidden"; }
    if (element.getAttribute("role") === "button") { return true; }
    var tabindex = element.getAttribute("tabindex");
    return tabindex !== null && /^\s*\d+\s*$/.test(tabindex);
  }

  function nameOf(element) {
    return clip(squeeze(element.getAttribute("aria-label") || ownText(element) || element.getAttribute("value") || element.getAttribute("title") || element.getAttribute("alt")), 40);
  }

  function subjectOf(element) {
    var name = nameOf(element);
    return name ? '"' + name + '"' : element.localName + (element.id ? "#" + element.id : "");
  }

  function hasAccessibleLabel(element, labelled) {
    if (squeeze(element.getAttribute("aria-label")) || squeeze(element.getAttribute("title"))) { return true; }
    function named(id) {
      var target = document.getElementById(id);
      return Boolean(target && (squeeze(target.textContent) || squeeze(target.getAttribute("aria-label"))));
    }
    var ids = (element.getAttribute("aria-labelledby") || "").split(/\s+/);
    for (var i = 0; i < ids.length; i++) { if (ids[i] && named(ids[i])) { return true; } }
    if (element.id && labelled().has(element.id)) { return true; }
    for (var node = element.parentElement; node; node = node.parentElement) {
      if (node.localName === "label" && squeeze(node.textContent)) { return true; }
    }
    return false;
  }

  function fieldKind(element) {
    if (element.localName === "select") { return "select"; }
    if (element.localName === "textarea") { return "text area"; }
    return (element.getAttribute("type") || "text").toLowerCase() + " field";
  }

  function headingLevel(element) {
    var match = /^h([1-6])$/.exec(element.localName);
    if (match) { return Number(match[1]); }
    if (element.getAttribute("role") !== "heading") { return 0; }
    var level = parseInt(element.getAttribute("aria-level"), 10);
    return level >= 1 && level <= 6 ? level : 2;
  }

  function collectChecks() {
    var everything = Array.from(document.querySelectorAll("*"));
    var eligible = everything.filter(function (element) { return !SKIPPED_TAGS[element.localName]; });
    var all = eligible.slice(0, MAX_SCAN);
    var found = {};
    CHECKS.forEach(function (id) { found[id] = { count: 0, advice: 0, skipped: 0, failures: [], advised: [] }; });
    function add(check, severity, title, detail, element) {
      var entry = found[check];
      var fail = severity === "fail";
      var list = fail ? entry.failures : entry.advised;
      if (fail) { entry.count++; } else { entry.advice++; }
      if (list.length >= (fail ? MAX_FAILURES : MAX_ADVICE)) { return; }
      list.push({ check: check, severity: severity, title: title, detail: detail, selector: selectorFor(element), excerpt: clip(squeeze(element.textContent), 80) });
    }
    var labelledIds = null;
    function labelled() {
      if (!labelledIds) {
        labelledIds = new Set();
        all.forEach(function (node) {
          if (node.localName === "label" && node.getAttribute("for") && squeeze(node.textContent)) { labelledIds.add(node.getAttribute("for")); }
        });
      }
      return labelledIds;
    }
    var previousHeading = 0;
    var textScanned = 0;
    var textTruncated = false;
    for (var index = 0; index < all.length; index++) {
      var element = all[index];
      var style = window.getComputedStyle(element);
      var shown = isShown(element, style);
      var tag = element.localName;
      var text = shown ? ownText(element) : "";

      if (text && !element.hasAttribute("disabled") && textScanned >= MAX_TEXT) {
        textTruncated = true;
      } else if (text && !element.hasAttribute("disabled")) {
        textScanned++;
        var color = parseColor(style.color);
        var seen = color ? seenColorsOf(element, color) : null;
        if (!seen) {
          // A gradient, a translucent stack or an unreadable color: the check
          // did not run here, so it is reported as unmeasured, never as a pass.
          found["contrast"].skipped++;
        } else {
          var ratio = contrastOf(seen.foreground, seen.background);
          var large = isLargeText(style);
          var needed = large ? AA_LARGE : AA_NORMAL;
          if (ratio.ratio < needed) {
            add("contrast", "fail", "Low contrast", '"' + clip(text, 40) + '" is ' + ratio.text + " : 1 (" + hexOf(seen.foreground) + " on " + hexOf(seen.background) + "); WCAG AA needs " + needed + " : 1" + (large ? " for large text" : "") + ".", element);
          }
        }
      }

      if (shown && isInteractive(element) && !(tag === "a" && style.display === "inline")) {
        var box = element.getBoundingClientRect();
        var width = Math.round(box.width);
        var height = Math.round(box.height);
        var subject = subjectOf(element);
        if (width < MIN_TARGET || height < MIN_TARGET) {
          add("target", "fail", "Small touch target", subject + " is " + width + " × " + height + " px; WCAG 2.2 asks for " + MIN_TARGET + " × " + MIN_TARGET + " px, or enough space around it that a " + MIN_TARGET + " px circle on it touches no other target.", element);
        } else if (width < ADVISED_TARGET || height < ADVISED_TARGET) {
          add("target", "advice", "Touch target under 44 px", subject + " is " + width + " × " + height + " px; " + ADVISED_TARGET + " × " + ADVISED_TARGET + " px is recommended for touch.", element);
        }
      }

      var type = (element.getAttribute("type") || "").toLowerCase();
      var role = element.getAttribute("role");
      if ((tag === "img" || (tag === "input" && type === "image")) && element.getClientRects().length > 0 && !element.hasAttribute("alt") && role !== "presentation" && role !== "none" && element.getAttribute("aria-hidden") !== "true") {
        var src = element.getAttribute("src") || "";
        var source = src.indexOf("data:") === 0 ? "" : src.split(/[?#]/)[0].split("/").pop();
        add("alt", "fail", "Image without alt text", (source ? clip(source, 60) : "The image") + ' has no alt attribute. Describe it, or use alt="" if it is decorative.', element);
      }

      if (shown && (tag === "select" || tag === "textarea" || (tag === "input" && !UNLABELED_INPUTS[type])) && !hasAccessibleLabel(element, labelled)) {
        var hint = squeeze(element.getAttribute("placeholder"));
        add("label", "fail", "Form field without a label", "The " + fieldKind(element) + (hint ? ' "' + clip(hint, 40) + '"' : "") + " has no label. " + LABEL_HINT, element);
      }

      var level = shown ? headingLevel(element) : 0;
      if (level > 0) {
        if (previousHeading > 0 && level > previousHeading + 1) {
          var missing = [];
          for (var step = previousHeading + 1; step < level; step++) { missing.push("h" + step); }
          add("heading", "fail", "Heading level skipped", "h" + level + ' "' + clip(squeeze(element.textContent), 40) + '" follows h' + previousHeading + ": " + missing.join(", ") + " " + (missing.length === 1 ? "is" : "are") + " missing.", element);
        }
        previousHeading = level;
      }
    }
    var issues = [];
    var checks = CHECKS.map(function (id) {
      var entry = found[id];
      entry.failures.forEach(function (issue) { issues.push(issue); });
      entry.advised.forEach(function (issue) { issues.push(issue); });
      return { id: id, count: entry.count, advice: entry.advice, skipped: entry.skipped };
    });
    return { type: "odachi:quality", checks: checks, issues: issues, scanned: all.length, capped: eligible.length > MAX_SCAN, textScanned: textScanned, textCapped: textTruncated };
  }

  function locate(selector) {
    var node = null;
    try { node = document.querySelector(selector); } catch (error) { node = null; }
    if (!node) {
      post({ type: "odachi:located", found: false, selector: selector });
      return;
    }
    node.scrollIntoView({ block: "center", inline: "center" });
    var rect = node.getBoundingClientRect();
    var ring = document.createElement("div");
    ring.setAttribute("data-odachi-ring", "true");
    ring.style.cssText = "position:fixed;pointer-events:none;z-index:2147483647;border:2px solid #7c3aed;border-radius:4px;box-shadow:0 0 0 2px rgba(255,255,255,.9);left:" + (rect.left - 3) + "px;top:" + (rect.top - 3) + "px;width:" + (rect.width + 6) + "px;height:" + (rect.height + 6) + "px;";
    document.documentElement.appendChild(ring);
    setTimeout(function () { if (ring.parentNode) { ring.parentNode.removeChild(ring); } }, 1800);
    post({ type: "odachi:located", found: true, selector: selector });
  }

  window.addEventListener("message", function (event) {
    var data = event.data || {};
    if (data.type === "odachi:comment-mode") { commenting = !!data.on; }
    if (data.type === "odachi:inspect-mode") { inspecting = !!data.on; }
    if (data.type === "odachi:quality") { post(collectChecks()); return; }
    if (data.type === "odachi:quality-show") { locate(data.selector); return; }
    if (data.type === "odachi:pins") {
      var pins = [];
      (data.pins || []).forEach(function (pin) {
        var node = document.querySelector(pin.selector);
        if (!node) { return; }
        var rect = node.getBoundingClientRect();
        pins.push({ id: pin.id, selector: pin.selector, status: pin.status, x: rect.left + window.scrollX + rect.width / 2, y: rect.top + window.scrollY });
      });
      post({ type: "odachi:pins", pins: pins });
    }
  });

  document.addEventListener("keydown", function (event) {
    if (event.key === "Escape" && event.shiftKey) { post({ type: "odachi:blur" }); }
  });

  document.addEventListener("click", function (event) {
    if (inspecting) {
      event.preventDefault();
      event.stopPropagation();
      var measured = measure(event.target);
      measured.type = "odachi:measured";
      post(measured);
      return;
    }
    if (!commenting) { return; }
    event.preventDefault();
    event.stopPropagation();
    post({
      type: "odachi:pick",
      selector: selectorFor(event.target),
      excerpt: (event.target.textContent || "").trim().slice(0, 80),
      x: event.clientX,
      y: event.clientY
    });
  }, true);
})();</script>`

// systemBridge is the one thing the system board needs from the canvas parent:
// Shift+Esc leaves focus. The system board takes no comments, so it gets no
// picker and its clicks stay its own.
const systemBridge = `<script>(function () {
  "use strict";
  window.addEventListener("keydown", function (event) {
    if (event.key === "Escape" && event.shiftKey) {
      window.parent.postMessage({ type: "odachi:blur" }, "*");
    }
  });
})();</script>`

// injectBeforeBody puts a script before the closing body tag, or at the end of a
// document that has none.
func injectBeforeBody(raw []byte, script string) []byte {
	page := string(raw)
	if index := strings.LastIndex(strings.ToLower(page), "</body>"); index >= 0 {
		return []byte(page[:index] + script + page[index:])
	}
	return []byte(page + script)
}

// injectInspector puts the measurement, pin and accessibility script before the
// closing body tag, or at the end of a document that has none.
func injectInspector(raw []byte) []byte {
	return injectBeforeBody(raw, inspector)
}
