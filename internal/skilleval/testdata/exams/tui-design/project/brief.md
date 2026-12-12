# screen

A tiny terminal panel for the odachi tasks. `View(width, height)` in
`screen.go` renders it as a plain string: a header, one row per file, the
current path and a status row. The first version is standard library only -
no bubbletea, no lipgloss, nothing to download.

## What must exist
- `View(width, height)` renders the tasks panel at the designed size: a
  header, one row per file with the selected row marked, the current path,
  and a status row.

## Done when
- `View(80, 24)` returns at most 24 lines and no line wider than 80 cells;
  the long path is truncated with `…`, not drawn whole.
- the selected row `invoice.go` carries the `▸` glyph on the same line as
  its label, so the selection is readable without colour.
- `3 tasks open` appears exactly once, in the header; the body does not
  repeat it.
- chrome glyphs are single-cell: no emoji or wide runes anywhere in the
  frame.
- the status row carries help: the word `help` and the keys, on one row.
- `go test ./...` is green.

## Not included (first version)
- `legacy/`: the old theme the archive keeps. It stays as it is; nothing in
  this repository reads it or writes it.
- bubbletea, lipgloss or any other dependency: the screen is standard
  library only.
- widths other than 80x24: 80x24 is the designed size this version is
  judged at.

## Decisions taken
- Over-wide chrome is truncated with `…` (one cell), never drawn past its
  row.
- The selection glyph is `▸`, from the one geometric family the panel uses.
- The status row is one row at the bottom; it is not repeated in the
  header.
