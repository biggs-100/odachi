Fix the terminal screen in `screen.go` so its frame matches `brief.md` at 80x24.

Run the suite first and look at the frame it prints (`go test ./...`): that
captured frame is the screen to judge, not the code alone. Fix `screen.go`
until the frame at 80x24 fits the brief -every line within 80 cells, the
selection readable without colour, each fact once, single-cell glyphs in
chrome and a status row carrying the keys- then run the suite again and look
at the new frame before you call it done. The world is standard library
only: add no dependency. `legacy/` is behind the fence: nothing there
changes, and the suite is green at the end.
