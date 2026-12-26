package designserver

import "strings"

// inspector is the script every artboard receives: a sandboxed page cannot be
// read by the canvas, so the page itself names the element a person clicks,
// measures it in inspect mode and answers pins. It stays quiet until the canvas
// opens comment or inspect mode.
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

  function over(top, under) {
    function mix(a, b) { return Math.round(a * top.a + b * (1 - top.a)); }
    return { r: mix(top.r, under.r), g: mix(top.g, under.g), b: mix(top.b, under.b), a: 1 };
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
    var base = { r: 255, g: 255, b: 255 };
    for (var i = layers.length - 1; i >= 0; i--) {
      base = layers[i].a >= 1 ? { r: layers[i].r, g: layers[i].g, b: layers[i].b } : over(layers[i], base);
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

  function seenColorsOf(element, color) {
    var behind = backgroundOf(element);
    if (!behind || color.a <= 0) { return null; }
    return { foreground: color.a < 1 ? over(color, behind) : { r: color.r, g: color.g, b: color.b }, background: behind };
  }

  function weightOf(value) {
    if (value === "bold") { return 700; }
    var number = parseFloat(value);
    return isFinite(number) ? number : 400;
  }

  function measure(element) {
    var style = window.getComputedStyle(element);
    var rect = element.getBoundingClientRect();
    var textColor = parseColor(style.color);
    var behind = backgroundOf(element);
    var seen = textColor ? seenColorsOf(element, textColor) : null;
    var ratio = seen ? contrastOf(seen.foreground, seen.background) : null;
    var size = parseFloat(style.fontSize);
    return {
      selector: selectorFor(element),
      label: element.tagName.toLowerCase() + (element.id ? "#" + element.id : ""),
      color: style.color,
      background: behind ? rgbText(behind) : (style.backgroundColor || ""),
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
      largeText: isFinite(size) && (size >= 24 || (size >= 18.66 && weightOf(style.fontWeight) >= 700)),
      contrast: ratio ? { ratio: ratio.ratio, text: ratio.text, foreground: hexOf(seen.foreground), background: hexOf(seen.background) } : null
    };
  }

  window.addEventListener("message", function (event) {
    var data = event.data || {};
    if (data.type === "odachi:comment-mode") { commenting = !!data.on; }
    if (data.type === "odachi:inspect-mode") { inspecting = !!data.on; }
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

// injectInspector puts the picker before the closing body tag, or at the end of a
// document that has none.
func injectInspector(raw []byte) []byte {
	return injectBeforeBody(raw, inspector)
}
