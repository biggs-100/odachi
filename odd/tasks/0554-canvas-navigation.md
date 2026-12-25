# canvas-navigation
Base: 66733d9b244c4e70daad61655f87fda825288bd8
Mirror: odd/0554-canvas-navigation/tasks
Authored: 721

## Requirements (verbatim, from the user)
R1 · ""quiero que hagas un analicis profundo de la ux del canvas de diseño y lo compares con el de gentle-design, siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""

## Done when
- mouse wheel pans, Ctrl/Cmd+wheel zooms at the pointer keeping the world point under the pointer fixed, and the wheel over an artboard zooms at the same rate as over empty canvas (no double zoom)
- drag, Space+drag and middle-button drag pan the canvas; when Space is held a drag never enters focus
- Fit fits all boards (width and height, any arrangement) and runs again on resize while the view is still auto-fitted; "0" and "F" do the same
- keyboard shortcuts V (navigate), C (comment), I (inspect), F/0 (fit), + / - (zoom), arrows (pan), M (minimap), ] (comments panel), ? (shortcuts help), Esc and Shift+Esc work when focus is not in a text field; a shortcuts dialog lists them
- every artboard shield is focusable and Enter/Space enters focus; Shift+Esc returns and restores the previous zoom and scroll
- a minimap shows a block per artboard, the chosen artboard accented, and the visible viewport; clicking or dragging in it moves the view; M toggles it; it hides in focus and Compare
- zoom, size mode and custom size, send mode, minimap visibility, panel collapsed state and inspect mode survive a browser reload; the first load fits all artboards
- the initial hint matches the real controls: scroll or drag pans, Ctrl/Cmd+wheel zooms, click focuses
- the header wraps at narrow widths and a Comments button collapses or shows the aside
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0554)

## Steps
- [x] T1 · Anchor zoom at the pointer, pan with wheel, space drag and middle drag, fit every artboard and persist the view   R1 · route:inline · tree:93b9da0ab94bc72ac8ca738c84834ad66c1ede6f
- [x] T2 · Add keyboard shortcuts, a shortcut help dialog and keyboard-focusable artboards   R1 · route:inline · tree:a52de0e062376382289bcf5d623c81680a1f9555
- [x] T3 · Add the minimap, make the header wrap and let the comments panel collapse   R1 · route:inline · tree:e56c2087fcfce73a35679d2ea277dde7d7f68870
- [x] T4 · Cover the canvas navigation with tests, name it in the changelog and close with proof   R1 · route:inline · tree:f1a01ccd71c003ae1d3224892dc520841a16fea7

## History
L1 · ""quiero que hagas un analicis profundo de la ux del canvas de diseño y lo compares con el de gentle-design, siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar""
L2 · OFICIO · "wheel pans and Ctrl/Cmd+wheel zooms at the pointer; trackpad pinch maps to Ctrl+wheel" (porque standard canvas convention keeps ordinary scrolling predictable and still gives pointer-anchored zoom one modifier away)
L3 · OFICIO · "view preferences live in localStorage under odachi-design:view while layout stays in the server's layout.json" (porque comfort settings are per browser and must not change the design folder protocol or the server store)
L4 · OFICIO · "the minimap is a map, not an editor: clicking or dragging it moves only the viewport" (porque spatial navigation must never change selection or content, and keyboard arrows remain the alternative)
