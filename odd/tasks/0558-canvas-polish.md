# canvas-polish
Base: adf2c0b281ee9a8be3d6b26654d04ef693f88b20
Mirror: odd/0558-canvas-polish/tasks
Authored: 2634

## Requirements (verbatim, from the user)
R1 · ""siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""

## Done when
- the header has a Theme select with Auto, Light and Dark; Auto follows prefers-color-scheme; the choice is stored in localStorage `odachi-design:view` under `theme` and survives a reload; CSS variables switch with `data-theme` and `@media (prefers-reduced-motion: reduce)` disables transitions and animations
- the shortcuts dialog shows an input per rebindable key (Navigate, Comment, Inspect, Fit, Minimap, Comments panel, Shortcuts help) with the current binding; typing a valid single character rebinds it at once in the keydown handler, the `aria-keyshortcuts` attributes, the button titles and the dialog; a key that is reserved (arrows, Space, Escape, Enter, 0, +, -) or already used by another action is refused with a visible message and the old binding stays; `Reset shortcuts` restores the defaults; bindings persist in `odachi-design:view` under `keys`
- a visually hidden `aria-live="polite"` announcer (`#announcer`) receives every action status message (comment/part/handoff actions, copy, focus enter/exit, mode changes, quality run finished, language/theme/shortcut changes), while the visible status line keeps working as before; Compare traps Tab and Shift+Tab inside its dialog while open and returns focus to the element that opened it when closed
- on a touch screen one finger drags the stage to pan and two fingers pinch to zoom anchored at the midpoint of the fingers; touch gestures never enter focus, never start while an artboard is focused, and do not interfere with Comment or Inspect clicks; `#stage` uses `touch-action: none` while the handlers own the gestures
- the header has a Language select with English and Español; the choice is stored in `odachi-design:view` under `lang`; every canvas interface string (header controls and titles, hints, tabs, buttons, comments, Quality chips and findings, Parts, Compare, inspector report lines and fix text, shortcuts dialog, export and print messages, status line messages, popover placeholder) is translated and switching language updates the open UI immediately without reloading boards; the Quality findings are sent by the injected inspector as structured kinds and variables so the canvas can render them in either language
- the injected inspector's quality issues carry `kind` and `vars` (contrast, targetSmall, targetAdvised, alt, label, heading) instead of English sentences; the canvas formats them in English or Spanish with the same wording as before
- `addComment` and `addPart` share one save-then-queue helper and `sendComments` and `sendParts` share one queue-batch helper (a queue write error is reported and never silently dropped); `exportArtboardPng` is split into named stages with one owner for cleanup; the handoff commit (read state, Apply, backup in the clone store, write, log the feature History with the last-line dedupe) lives in one shared function used by both `POST api/design/<slug>/handoff` and `odachi design handoff`
- a pure-JS behavior test (Go test running `node` when available, skipping otherwise) exercises `normalizeLength`, `commentState` and the translation dictionary so the canvas's pure rules are not covered by substring tests only
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0558)

## Steps
- [x] T1 · Add the theme switch and reduced-motion support   R1 · route:inline · tree:5fd1054961289a043e9b82dc3c4659b8b6342c7d
- [x] T2 · Make the keyboard shortcuts customizable from the shortcuts dialog   R1 · route:inline · tree:4a756ade95eef9a928121746878269129fc353c4
- [x] T3 · Add the screen-reader announcer and trap focus in Compare   R1 · route:inline · tree:6092b016bb0e83e55c4d6847662322e3c6e82eb0
- [x] T4 · Add touch pan and pinch zoom to the canvas   R1 · route:inline · tree:b850bbf3be41c239cfc50b66300df9d543ffcb59
- [x] T5 · Translate the canvas interface to Spanish with a live language switch   R1 · route:inline · tree:3aa5b72f5c495437e314d45ff4939416a7969900
- [x] T6 · Close the 0557 readability follow-ups: shared queue helper, PNG stages, shared handoff commit   R1 · route:inline · tree:264d650add47e6f758d0361bbfc7ba5736188669
- [x] T7 · Cover the canvas polish with tests, name it in the changelog and close with proof   R1 · route:inline · tree:75da5f1fb5ba99fa33c5982ddc64c0cbd0517c76

## History
L1 · ""siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""
L2 · OFICIO · "the Spanish dictionary is keyed by the English source string and a missing entry falls back to English" (porque English stays readable in the code and a missing translation never leaves blank UI)
L3 · OFICIO · "the injected inspector sends Quality findings as structured kinds and variables" (porque the sandboxed artboard cannot be read by the canvas and the wording must follow the chosen language)
L4 · OFICIO · "seven single-character shortcuts are rebindable while navigation keys (arrows, Space, Esc, Enter, 0, +, -) stay fixed" (porque arrows, Space and Esc are the reliable fallback and mode/panel shortcuts are the ones a person customizes)
L5 · OFICIO · "the announcer is a hidden aria-live region separate from the visible status line" (porque the visible line also shows passive design summary text that must not be announced on every render)
L6 · OFICIO · "the canvas handoff and odachi design handoff share appdesign.CommitHandoff and the clone-store backup" (porque two writers of handoffs.json must share one state transition, one History dedupe and one backup location)
L7 · OFICIO · "comments and parts share queueOne and queueBatch" (porque persist-before-deliver is one invariant and its rollback must not drift between resources)
L8 · OFICIO · "the Node-backed pure-JS test skips when node is absent" (porque a Go-only machine must still build green while machines with node exercise normalizeLength, commentState and dictionary coverage)
L9 · OFICIO · "the theme is a localStorage view preference" (porque comfort settings are per browser and the design folder protocol stays server-owned)
