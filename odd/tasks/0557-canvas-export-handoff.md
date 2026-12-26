# canvas-export-handoff
Base: a32a1c4c0ad0daff209051c72a9ea2a76bafd2bd
Mirror: odd/0557-canvas-export-handoff/tasks
Authored: 1613

## Requirements (verbatim, from the user)
R1 · ""siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""

## Done when
- every artboard header offers Export HTML, Export PNG and Export PDF; Export PNG captures the artboard at its own size through the browser's tab capture (getDisplayMedia, preferCurrentTab), crops to the artboard, downloads <name>.png, hides the canvas chrome while capturing and always restores the page; a browser without tab capture or a denied/stopped capture is told honestly
- Export PDF verifies the artboard is served, prints a print-only copy at the artboard's width and height with @page size Wpx Hpx and margin 0, calls window.print() so the browser saves it as PDF, and removes its holder on afterprint
- POST api/design/<slug>/handoff {file, note?} validates the artboard against the manifest, applies the same handoff state as `odachi design handoff` (chosen, status sent, sentAt if new, updatedAt, feature, optional note), writes handoffs.json atomically, appends the chosen-artboard History line to the linked feature document when it exists, and broadcasts handoffs; the canvas shows Implement this on every unchosen artboard and refreshes the Chosen/sent/Compare badges in place
- design/<slug>/parts.json (version 1) stores parts with id, file, selector, excerpt, note, createdAt, status open|resolved, sentAt and resolvedAt; ParseParts, RenderParts, Resolve and Reopen follow the comments contract (never drop or reorder, refuse unknown version)
- POST api/design/<slug>/parts {file, selector, excerpt?, note, send} appends a part, validates lengths, queues it through the existing design queue when send is true and OPENCODE_SESSION_ID is set (recording sentAt), and broadcasts parts; POST api/design/<slug>/parts/<id> resolves it and POST api/design/<slug>/parts/<id>/reopen reopens it, both keeping every other field and returning 404 for unknown ids
- GET api/design/<slug> and api/designs include the design's parts; the watcher announces parts when parts.json is created or changes
- the canvas sidebar has Comments, Quality and Parts tabs; the Comment popover has Implement only this, which posts a part for the picked element; the Parts tab lists parts with file/selector, excerpt, note, date, sent/not sent, status and Resolve/Reopen/Copy
- the three non-blocking 0556 review findings are closed: a system board created before the first watcher tick after /api/designs is announced, the unused rgbText helper is gone, and normalizeLength has no unreachable branch
- skills/design/references/files.md documents handoffs.json and parts.json, and the contract baseline is raised on purpose
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0557)

## Steps
- [x] T1 · Export artboards as PNG and PDF from the board header   R1 · route:inline · tree:d5b5119fc07ba7aa898095493f71af6fdfa1e790
- [x] T2 · Add the handoff route and Implement this in the canvas   R1 · route:inline · tree:021d46c1f3f42b86b8b8d6f573a1ae65f7200773
- [x] T3 · Add parts (domain, routes, Parts tab and Implement only this)   R1 · route:inline · tree:83d8b6c1ff88ff8373b51f115868b5777d68244c
- [x] T4 · Close the 0556 review follow-ups and document the protocol   R1 · route:inline · tree:a645930c8c19d8199da67039650762cb0102f8c6
- [x] T5 · Cover the slice with tests, name it in the changelog and close with proof   R1 · route:inline · tree:c3a4623dffb547298835b220a7d4546e3aa6262c

## History
L1 · ""siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""
L2 · OFICIO · "PNG export uses the browser's tab capture and PDF export uses the browser's print dialog" (porque the sandboxed artboard cannot be read or rasterized by the canvas and no external rendering library is added)
L3 · OFICIO · "the canvas handoff route writes the same state and feature history as odachi design handoff" (porque the canvas is another caller of the same files, never a second source of truth)
L4 · OFICIO · "parts live in design/<slug>/parts.json with open/resolved, sentAt and resolvedAt like comments" (porque a part is a small request the agent reads from the folder and the canvas delivers through the same design queue)
L5 · OFICIO · "the first /api/designs read seeds the watcher baseline" (porque the page has just been told what the system board is, so a board created after that answer must be announced as new)
L6 · OFICIO · "numeric token matching normalizes CSS units and prefers the token kind of the measured property" (porque computed styles answer px while system.md keeps the source units, and one value can belong to radius and spacing)
