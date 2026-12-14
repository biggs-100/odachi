# Next session

Handover written on 2026-12-14. `main` carries through **v0.74.0** (PRs
#876-#884). Three feature branches sit UNPUSHED, stacked in this order:
`feat/0488-el-chore-del` → `feat/0489-la-plataforma-no` →
`feat/0490-la-tui-interactiva` (current tip, checked out). Each is closed
and green on its own tip (verdict, verification and full-suite proof).
`## Unreleased` on the 0488 tip names 0488 and 0489; 0490's entry is on
its tip.

total: 487 features · 1193 steps done of 1223 · 0 open questions

## The decision that waits

1. **Push and open the three PRs in stack order** (0488 against `main`,
   then 0489, then 0490), each with the `size:exception` label and its
   reason in the body. Then a release: **v0.75.0** (minor: contracts
   changed in all three). Push, PR and release stay the human's call.
2. **Model choice for big-diff closes**: muse-ember and subq both time out
   on a ~5k-line whole-feature candidate at 1800s for some lenses;
   per-lens top-ups with another model finished them. The session
   instruction "use muse-ember for review" did not persist to config
   (`odd/review.toml` still names DeepSeek per lens).
3. **Next feature candidate**: named model profiles (a bundle of lens +
   verify + client + subagent models switched at once) — the layer
   gentle-ai does not have either. The hub 0490 built is its base.

## The last three features

- **0488** closed the chore loop: verdicts seal resolved bases (never the
  literal `HEAD`), the closing `--since` names the feature's own verdict,
  a documents-only correction carries its verdict forward, a different
  base pays as a new question, `--fill` replaces a wrong inspection
  declaration, and plain `review` defaults to the feature document base.
- **0489** platform hygiene: a dead-pid lock is named and taken after a
  5m grace in every case (no hostname shortcut; ADR 0061), frozen
  candidates retry ~12s and sweep at 2m dead heartbeat, check warnings
  print once per tree, and a default-budget lens timeout retries once at
  double.
- **0490** the TUI: full-screen with a shared frame, the models hub edits
  lenses + verifier + clients + subagents, `lens_timeout_s` editable in
  Limits, subagent models declared in `[subagents]` and rendered only
  when assigned.

## Research kept from this session

gentle-ai's review config lives in `~/.gentle-ai/state.json` (RDD switch
+ per-host role maps, three key vocabularies) plus clone-local off-only
overrides under `.git/gentle-ai/`; it has NO named model profiles, only
hardcoded per-host presets. Its TUI is alt-screen, ~45 screens, no
shared chrome in the classic flow, best-in-class searchable OpenCode
model picker, no free-text model entry. Odachi now matches or exceeds it
on the hub surfaces and adds `lens_timeout_s` + subagent models, which
gentle-ai keeps as hardcoded policy.
