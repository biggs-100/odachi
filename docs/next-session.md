# Next session

Handover written on 2026-12-11. `main` carries 0472 through 0478 merged
(0478 landed as PR #870). This branch (`feat/0480-la-tui-mide`) carries 0479
and 0480 closed, pending its PR. `## Unreleased` in the changelog names 0479
and 0480 for the next release.

total: 477 features · 1143 steps done of 1173 · 0 open questions

## The decision that waits

1. **Open the PR for 0479+0480.** The branch authors about 1100 lines against
   `main` (most of it the 20 saved frames and their tests), past the 400-line
   PR budget: either label it `size:exception` or split it into chained PRs
   (the frames step lands alone first). Push and PR are the human's call.
2. **Choose the next feature after that.** Candidates carried over:
   - pay down part of the exam debt (doctor check 19: 19 of 27 shipped skills
     have no exam), starting with `drive` and `bootstrap`;
   - the quorum: doctor 17 reports 1 model of 4 lenses — a second model in a
     lens row of `odd/review.toml` buys independence at per-review cost;
   - the P2 of the gentle-design comparison (Decision Gates table in the
     `design` skill body), open only when a real brief needs it;
   - the TUI's own phase two, fenced out of 0479: a filter in the model
     picker and a real cursor in the editor, when the human asks for it.

## What this branch delivers (0479-0480)

- **0479:** the TUI fits the real terminal size. The wizard ignored the
  reported size — list windows were fixed caps and a models notice line ran
  104 cells past an 80-column terminal. It now stores `WindowSizeMsg`,
  derives list windows from the height (the 24-row base unchanged, floored at
  both ends), middle-truncates paths, model ids and check commands to their
  row budget, and passes every frame through a width backstop. Twenty saved
  frames (hub, profile, models, limits, checks at 180x50, 120x30, 80x24,
  60x20) pin width, footer and cursor at every designed size.
- **0480:** truncation counts terminal cells, not runes. The 0479 verdict's
  resilience lens caught it: a CJK path or emoji command drew twice the cells
  its budget allowed, so the 60-column promise broke silently.
  `visibleWidth`, middle-truncation and the fit pass now count cells — wide
  runes two, combining marks none — with the ASCII frames byte-identical.

## What was measured, and what it said

- **Odachi TUI vs gentle-ai TUI, compared before building.** Two read-only
  maps with `path:line` evidence. Tied at 22/40 on the critique heuristics
  with opposite profiles: odachi ahead on minimalism, consistency and
  recovery; gentle-ai ahead on system status during installs, destructive
  confirmations and measuring the terminal at all. Odachi's named debts from
  that map were the missing width handling and the missing saved frames —
  both paid by 0479.
- **The baseline frames indicted the old code by themselves.** Before any
  change, all four size files per screen were byte-identical (the model never
  handled `WindowSizeMsg`), and exactly one line overflowed: the models
  notice at 104 cells. The frames made the defect visible without a model
  judging it.
- **The first verdict on 0479 approved with warnings.** Its resilience lens
  found the rune-counting flaw with cited evidence (see 0480 above), which became
  0480 instead of a shipped limitation. A pre-existing CRITICAL about
  `skills/arch-project/references/domain-model.md` rode along as non-causal
  (base-only) and did not block.
- **Proofs paid this branch:** `go test ./...` green for the 0479 close tree
  (with the undo row `noticed`) and again for the 0480 close tree; verdicts
  approved 4 of 4 lenses (0479, base `3228849`) and 1 of 1 (0480, base
  `58132d1`), both judged by `opencode-go/deepseek-v4.1-flash` through
  `review --exec`.
