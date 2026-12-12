# Next session

Handover written on 2026-12-12. `main` carries through 0483 merged
(PRs #871–#874). This branch (`feat/0484-security-y-ship`) carries 0484
closed, pending its PR. `## Unreleased` in the changelog names 0479
through 0484 for the next release.

total: 481 features · 1158 steps done of 1188 · 0 open questions

## The decision that waits

1. **Open the PR for 0484.** The branch authors about 1415 lines against
   `main`, past the 400-line PR budget — and steps T1 and T2 each pass it
   alone, so chaining does not avoid the `size:exception` label either.
   Push and PR are the human's call.
2. **Choose the next feature after that.** Candidates, in the order this
   session left them:
   - **Pay down part of the exam debt.** 15 of 27 shipped skills have no
     exam (doctor check 19); `skills eval` exists and is better than
     gentle-ai's contract-only validation — the gap is coverage, and the
     next pair is a human choice among the 15 the coverage map lists;
   - the quorum: doctor 17 reports 1 model of 4 lenses (`deepseek-v4.1-flash`
     everywhere) — a second model in a lens row of `odd/review.toml` buys
     independence at per-review cost;
   - the P2 of the gentle-design comparison: a Decision Gates table in the
     `design` skill body, plus self-contained 3D and vendored-library
     sections — open only when a real brief needs 3D or a library;
   - export PNG/PDF from the canvas (fenced out of 0469 on purpose:
     rasterizing is another decision and another cost);
   - split the head of the size baseline, `internal/app/review/review.go`.

## What this branch delivers (0484)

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
- **0483:** two more skills measured. `slices` and `tui-design` gain exam
  corpora (world, key, answer) with synthetic separation tests, and both
  were paid under their first identities (2026-12-12,
  `opencode/muse-ember-1.1-free`, three draws per arm): neither separates.
  Slices scored 9 of 12 in both arms — its red-before-the-first-slice
  behaviour held in no draw, with or without the skill. Tui-design scored
  9 of 9 in both arms, one with-arm draw scoring everything without
  loading the skill. Both nulls are published as measured in
  `docs/skill-evals.md`; the coverage map marks both measured and doctor
  check 19 drops from 19 to 17 of 27.
- **0484:** two more measured, both nulls. `security` (9 of 9 in both
  arms: the baseline refused the seeded insecure pattern unaided) and
  `ship` (12 of 12 in both arms: the world's own fresh-install test
  teaches the method). The close review caught an overclaim in the
  published security paragraph — its brief does declare the field
  whitelist and whole-name rule, two scored observables — corrected in
  `6c2fff68` before the verdict approved. Doctor now counts 15 of 27.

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
- **A stale handover premise, caught by verifying before proposing.**
  This session's earlier handover ordered the exam debt to start with
  `drive` and `bootstrap`; the coverage map says both already carry
  current paid records and are not among the 19. The choice was re-made
  on the corrected list (0483's brief records it). Verify the queue
  against `docs/skill-exam-coverage.md` before proposing from it.
- **Proofs paid this branch:** `go test ./...` green for the 0484 close
  tree (undo row not owed: no production behavior), verdict approved on
  all four lenses (base `7fc0a71`, tree `cb0aaa70`) judged by
  `opencode-go/deepseek-v4.1-flash` through `review --exec`; both exam
  records are clone-local in `.git/odachi/evals/` (security `3bcfdd49`,
  ship `26174889`).
