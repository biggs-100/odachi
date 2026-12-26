# canvas-review-power
Base: ee4d7a8fcf2bfc2f9076153af8d4763eda42d08d
Mirror: odd/0556-canvas-review-power/tasks
Authored: 1423

## Requirements (verbatim, from the user)
R1 · ""siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""

## Done when
- the inspector shows font size, line height, padding, margin, border radius, element size and contrast ratio with a WCAG AA pass/fail verdict, and matches those lengths against the tokens from `GET api/system/tokens` (naming the token or saying `no token`)
- the inspector has a Copy button that copies the measured report, and Ask agent to fix names every measured value without a matching token and a failing contrast
- the sidebar has Comments and Quality tabs; Quality runs contrast (4.5:1, or 3:1 for large text), image alt text, form field labels, heading order and target size (24 px minimum, 44 px advice) checks in every artboard through the injected inspector, shows per-artboard counts and findings with selector, excerpt and detail, marks skipped or capped scans, scrolls to and outlines a finding on click, and offers to comment on it
- Compare draws both panes at the artboard's width and height and offers a Scale to fit checkbox when the pair is wider than the window; checking it scales both panes to fit
- a resolved comment card shows both its resolved state and sent/not sent; the first watcher poll does not announce an already-existing design/system.html; the screenshot symlink test skips when symlinks are unavailable; the reopen tests pin sentAt preservation
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0556)

## Steps
- [x] T1 · Upgrade the element inspector with size, line-height, spacing, radius, contrast, Copy and system token matching   R1 · route:inline · tree:2dbed616678136483806aa61df72cbc7bdff277f
- [x] T2 · Add a Quality tab running deterministic accessibility checks in every artboard   R1 · route:inline · tree:0d769610aa04c2107ec69ac2c9bb4602758b3c50
- [x] T3 · Scale Compare to fit and close the four 0555 review follow-ups   R1 · route:inline · tree:faf06fb2df5f4272e8a5cb994ea4e8c79c57c73f
- [x] T4 · Cover the canvas review power with tests, name it in the changelog and close with proof   R1 · route:inline · tree:cb0b2f4c600bece1d388edf4a7c48af073de9e72

## History
L1 · ""siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""
L2 · OFICIO · "the inspector matches numeric lengths against GET api/system/tokens on the page while color and font keep POST api/system/match" (porque the token table route already exists and keeping color/font matching in Go preserves its weighted distance and source evidence)
L3 · OFICIO · "the Quality checks run inside each artboard's injected inspector" (porque sandboxed frames are cross-origin and the canvas cannot read their DOM)
L4 · OFICIO · "Quality results are grouped per frame and clear on a full render, not on a partial refresh" (porque All sizes has one frame per size and comment refreshes must not rebuild frames or lose results)
L5 · OFICIO · "Compare draws both panes at the artboard's real size and only offers Scale to fit when the pair is wider than the window" (porque 100 percent fidelity is the comparison's purpose and scaling is an explicit opt-in)
L6 · OFICIO · "the first watcher poll seeds design/system.html silently" (porque an existing system board is already loaded by the page and must not reload on connect)
