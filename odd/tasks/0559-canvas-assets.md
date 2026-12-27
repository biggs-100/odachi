# canvas-assets
Base: b686080967e5974d62f7a290018fe0b381bf1416
Mirror: odd/0559-canvas-assets/tasks
Authored: 7423

## Requirements (verbatim, from the user)
R1 · ""completa todo lo del canvas para poder sacar la release""

## Done when
- internal/assets/design embeds canvas.html, canvas.css and canvas.js separately and exposes Canvas(), CanvasCSS() and CanvasJS(); canvas.html carries a `<link rel="stylesheet" href="canvas.css">` and a `<script src="canvas.js"></script>`, with no inline `<style>` block and no inline script body
- designserver serves the stylesheet at /canvas.css (Content-Type text/css; charset=utf-8) and the script at /canvas.js (Content-Type text/javascript; charset=utf-8) under its token, both with X-Content-Type-Options nosniff and Cache-Control no-store, while a request without the token is refused; `odachi design open` wires all three embedded assets into the server
- the canvas address without the trailing slash redirects to the canonical `/token/` address, so the relative stylesheet and script links resolve
- canvasCSP is `default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-src 'self' http://127.0.0.1:* http://localhost:* http://[::1]:*; frame-ancestors 'none'; base-uri 'none'; form-action 'none'` - no `'unsafe-inline'` anywhere in the canvas policy; artboardCSP stays as it is because artboards are agent-written markup with inline scripts and styles
- the canvas markup has no `style="..."` attributes and no inline event handlers: the eleven static inline styles move to canvas.css, and the All sizes frame wrapper uses a class instead of an inline style
- Export PDF no longer creates a dynamic `<style>` element: it inserts the `@page { size: Wpx Hpx; margin: 0; }` rule into the canvas's same-origin stylesheet with CSSOM insertRule and removes it in done()
- the five 0558 follow-ups are closed: the All sizes label is composed once from SIZE_PRESETS; the hint strings are shared between updateHint() and the mode announcements; the exitFocus silent flag is explicit (`silent === true`) instead of the no-op normalization; canvasFiles only implements the four methods CommitHandoff uses (Exists, Read, Write, Backup) through a narrow HandoffFiles interface; and the shield and Design system label functions are shared between render() and the language refresh
- the canvas contract tests read the page, stylesheet and script together; the Node-backed test extracts the rules from canvas.js; designserver tests cover the two asset routes (status, content type, nosniff, cache, token gate), the redirect without the trailing slash, the canvas CSP without 'unsafe-inline', and that the page references the assets
- the zero-dependency embedded canvas still works in a real browser with no CSP violation: theme, language, shortcuts, Compare, touch, Quality, Parts, handoff and PNG/PDF export wiring behave as before
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0559)

## Steps
- [x] T1 · Embed canvas.css and canvas.js and serve them same-origin under the canvas token   R1 · route:inline · tree:514c7b2c4ab95545a314b149c4c85ed9b80bbf97
- [x] T2 · Drop 'unsafe-inline' from the canvas CSP and move inline styles and the print rule   R1 · route:inline · tree:91bf0d9bbd3196bed1f174c1e2484b4ebbdd6f1e
- [x] T3 · Close the five 0558 readability follow-ups in the canvas and design server   R1 · route:inline · tree:b5c0bb59a9a3905f4a9e045453ba3e49f8b2a12d
- [x] T4 · Cover the asset split with tests, name it in the changelog and close with proof   R1 · route:inline · tree:4157649ccd80ee476b8921f3a616360ad3a085ba

## History
L1 · ""completa todo lo del canvas para poder sacar la release""
L2 · OFICIO · "the canvas stylesheet and script are served from the same origin under the canvas token" (porque script-src 'self' and style-src 'self' replace 'unsafe-inline' without a build step, CDN or network request)
L3 · OFICIO · "the canvas page CSP refuses 'unsafe-inline' while artboardCSP keeps it" (porque the canvas is our own code, but artboards are agent-written markup that legitimately runs inline scripts and styles)
L4 · OFICIO · "the PDF export inserts its @page rule into the canvas's same-origin stylesheet with CSSOM insertRule" (porque style-src 'self' refuses a dynamically created <style> element, while CSSOM edits to a same-origin stylesheet are allowed)
L5 · OFICIO · "CommitHandoff takes a narrow HandoffFiles port: Exists, Read, Write and Backup" (porque the canvas adapter should declare only what a handoff needs, so canvasFiles drops List and any other caller can implement the port without the whole disk port)
L6 · OFICIO · "the canvas address without the trailing slash redirects to the canonical /token/ address" (porque the page loads canvas.css and canvas.js relative to its own directory, and without the slash those relative links resolve outside the token path and 404)
L7 · OFICIO · "the All sizes label is composed once from SIZE_PRESETS and the mode hint once in modeHint()" (porque duplicated literals drift when a preset or a wording changes, so the header, the frames, the Quality headings and the announcements read one source)
