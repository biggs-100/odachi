# Next session

Handover written on 2026-12-12. `main` carries through 0481 merged
(PRs #871 and #872). This branch (`feat/0482-la-tui-nombra`) carries 0482
closed, pending its PR. `## Unreleased` in the changelog names 0479
through 0482 for the next release.

total: 479 features · 1150 steps done of 1180 · 0 open questions

## The decision that waits

1. **Open the PR for 0482.** The branch authors about 1500 lines against
   `main`, past the 400-line PR budget — and steps T2 and T3 each pass it
   alone, so chaining does not avoid the `size:exception` label either.
   Push and PR are the human's call.
2. **Choose the next feature after that.** Candidates, in the order this
   session left them:
   - **Pay down part of the exam debt.** 19 of 27 shipped skills have no
     exam (doctor check 19); `skills eval` exists and is better than
     gentle-ai's contract-only validation — the gap is coverage, starting
     with `drive` and `bootstrap`;
   - the quorum: doctor 17 reports 1 model of 4 lenses (`deepseek-v4.1-flash`
     everywhere) — a second model in a lens row of `odd/review.toml` buys
     independence at per-review cost;
   - the P2 of the gentle-design comparison: a Decision Gates table in the
     `design` skill body, plus self-contained 3D and vendored-library
     sections — open only when a real brief needs 3D or a library;
   - export PNG/PDF from the canvas (fenced out of 0469 on purpose:
     rasterizing is another decision and another cost);
   - split the head of the size baseline, `internal/app/review/review.go`.

## What this branch delivers (0482)

- **0481, phase two of the TUI comparison:** the model picker filters while
  typing and every editor gained a real cursor. The filter owns the
  keyboard on open — printable runes (j/k/q included) narrow the catalog
  case-insensitively, arrows walk the filtered subset, backspace and
  ctrl+u edit it, esc clears before closing, and the manual-entry row
  stays reachable with an empty state naming it. The count line shows
  matches over the host total while filtering. The shared editor buffer
  gained a cursor position: arrows, Home, End and Delete act at it, typing
  inserts in place, and one helper draws it at its position in all four
  editors. Enter's validations and esc's cancel are unchanged, and the
  saved frames are byte-identical.
- **0482, phase three of the TUI comparison:** what is fixed is named, the
  apply shows its progress, and `?` lists the keys. A check's severity now
  draws muted with its reason in text (`CRITICAL · fijo`) instead of in
  the editable value style — the only read-only value drawn as editable.
  Confirming runs the apply as a chain of one-step BubbleTea commands
  (done / in-progress / failed marks, esc and q blocked mid-flight),
  dispatched through the new shared `configure.Normalized` + `ApplyOne`
  so the TUI and `configure.Apply` keep one normalization and one
  dispatch. `?` in navigation opens the complete key list by context
  (esc or `?` restores the exact prior frame); inside the editor and
  the picker filter `?` still writes text. Navigation footers name
  `? ayuda` and the 20 frames changed on that line only.

## What was measured, and what it said

- **Odachi TUI vs gentle-ai TUI, compared before building.** Two read-only
  maps with `path:line` evidence. Tied at 22/40 on the critique heuristics
  with opposite profiles: odachi ahead on minimalism, consistency and
  recovery; gentle-ai ahead on system status during installs, destructive
  confirmations and measuring the terminal at all. Odachi's named debts
  from that map were the missing width handling and saved frames (paid by
  0479), cell-width counting (paid by 0480 after the verdict caught it),
  and these two keyboard debts (paid by 0481).
- **The baseline frames indicted the old code by themselves.** Before any
  change, all four size files per screen were byte-identical (the model
  never handled `WindowSizeMsg`), and exactly one line overflowed: the
  models notice at 104 cells. The frames made the defect visible without a
  model judging it.
- **The size cap caught test growth at the close proof.** The full suite
  failed once on 0481: `tui_picker_test.go` reached 1202 lines against the
  800-line archtest cap. The new filter and editor tests moved to their
  own files with assertions unchanged; splitting by behavior kept every
  file under the cap without a baseline exception.
- **The size cap caught two more files on 0482.** `tui_test.go` reached
  962 lines with the apply-progress tests and `tui_view_test.go` 978 with
  the help tests; both split by behavior (`tui_apply_test.go`,
  `tui_help_test.go`) with assertions unchanged, the same remedy as 0481.
  The T2 design also earned an extraction instead of a replication: the
  step chain starts from `configure.Normalized` and dispatches through
  the new `configure.ApplyOne`, one normalization and one dispatch for
  `configure.Apply` and the TUI alike.
- **Proofs paid this branch:** `go test ./...` green for the 0482 close
  tree (undo row `noticed`, after both size splits), verdict approved on
  the reliability lens (base `16b89d7`, tree `81aa47d3`) judged by
  `opencode-go/deepseek-v4.1-flash` through `review --exec`.
