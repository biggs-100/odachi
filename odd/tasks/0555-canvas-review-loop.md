# canvas-review-loop
Base: d386981532cd06e9dcc3a5bc3cda6cae060ae8ea
Mirror: odd/0555-canvas-review-loop/tasks
Authored: 808

## Requirements (verbatim, from the user)
R1 · ""siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""

## Done when
- a comments or handoffs change (SSE, save, resolve, reopen, send all, or an external file edit) calls a partial refresh that updates comments, pins, handoff badges and minimap without calling render(), without exiting focus and without reloading any iframe
- design/system.html changes are announced by the server watcher and reload the system iframe; Shift+Esc inside the system board returns to the canvas
- in All sizes, each of the manifest, phone and tablet frames draws its pins in its own pins box
- the comments panel has Open (n) and Resolved (n) filters; a card shows file, selector, excerpt, date, sent/not sent, screenshot thumbnail and Resolve or Reopen; clicking a card scrolls to and flashes its pin; Copy copies the comment; Send all (N) shows the number of open unsent comments
- GET api/design/<slug>/screenshots/<name> serves png/jpeg/gif/webp screenshots under design/<slug>/.screenshots with the canvas token, Host and Origin rules, refusing traversal, symlinks and other types
- POST api/design/<slug>/comments/<id>/reopen sets a resolved comment back to open and keeps every other field
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0555)

## Steps
- [x] T1 · Refresh comments and handoffs in place and live-reload the system board   R1 · route:inline · tree:60a7d4f20c43457d5d18b1ab4f71c032ba3f205e
- [x] T2 · Fix All sizes pins and add the screenshot preview route   R1 · route:inline · tree:9d41d1b2e999280155e79248b2b478da470974cc
- [x] T3 · Upgrade the comments panel with filters, jump, reopen, copy and the send count   R1 · route:inline · tree:10c26801e6458dbdfd2dc158aa047a74179f5ce0
- [x] T4 · Cover the canvas review loop with tests, name it in the changelog and close with proof   R1 · route:inline · tree:0f8c310af57316da47795e1ec8a92a5baeb7ad6f

## History
L1 · ""siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""
L2 · OFICIO · "comments and handoffs refresh through refreshPanels instead of render" (porque the boards and iframe documents must survive a live update so the reviewer keeps focus and scroll)
L3 · OFICIO · "sandboxed frames reload by assigning their own src" (porque contentWindow.location.reload() is refused cross-origin for sandboxed opaque-origin frames)
L4 · OFICIO · "the screenshot route serves only bare image names from the design's own screenshots folder through readInsideDesign" (porque the canvas must not become a file browser and must refuse traversal and symlink escapes)
L5 · OFICIO · "pins are drawn through the frame's own pins box, recorded per frame" (porque All sizes renders three frames in one wrapper and coordinates belong to each frame)
