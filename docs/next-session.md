# Next session

Handover written on 2026-12-09. `main` carries 0464 (PR #853) and 0465 (PR #854), both merged
and their branches deleted; nothing is in flight.

total: 462 features · 1105 steps done of 1135 · 0 open questions

## The decision that waits

1. **Choose the next feature.** Candidates, in the order this session left them:
   - split the head of the size baseline, `internal/app/review/review.go` (5193 lines, pinned):
     one feature per file, as the TUI split in 0454;
   - the quorum: doctor 17 reports 1 model of 4 lenses (`deepseek-v4.1-flash` everywhere) -
     a second model in a lens row of `odd/review.toml` buys independence at per-review cost,
     and this session's closes were all same-model proof and verdict (a second reading, the
     gate says, not a second opinion);
   - the multi-agent registry from the comparison that opened the 2026-12-08 session, only
     when a real demand appears - until then it is speculation.
2. **Asking** is still unmeasured as useful: 0 of 18 in autonomous tiradas. It returns only when a
   tirada design makes asking necessary -a blocking detail plus the answerer 0433 built-.
3. **19 of 27 skills have no exam** (doctor check 19 says the same today): `drive`, `tests`,
   `shape`, `arch-project`, `commits`, `bootstrap`, `acceptance` and `writing` do - bootstrap's
   record is new this session (below).

## What this session delivers (0464, 0465)

- **0464:** `review --show` prices the review before paying it - per required lens, the model it
  would pay (flag, then `odd/review.toml`, then session) and the draws typed or the default
  one, running nobody; the handler refuses over-ceiling runs and invalid models for the
  forecast too, pinned at the command level. The 400-line PR budget moved from skill advice to
  the `pr-check` workflow (fails over 400 additions-plus-deletions unless `size:exception`),
  and `pull-request` declares itself sole owner of the PR cut in the shipped payload -
  `branch-pr`, `chained-pr` and `work-unit-commits` stay home copies, not shipped.
- **0465:** the init help stops contradicting the code - `--global` is no longer presented as
  opt-in (init always installs the home door since 0242) and the skills default is one sentence
  everywhere (stored choice, copy already here, then home), in the usage prose, the bootstrap
  skill and TUI detection, pinned by a semantics test. `review mode status` and `check` name
  the source that decided the mode (the file declares on/off, or off by absence); the defaults
  themselves do not change. The bench publishes the measured cost of closing (`closebudget.baseline`,
  both directions): 6, 5, 4 and 4 commands across the closing journeys, 0 human prompts on
  every one. And `undo --list` groups by artifact kind - brief, profile, fence, task with
  entry counts - instead of one flat sequence of hundreds.

## What was measured, and what it said

- **Odachi vs gentle-ai, twice.** The review/PR comparison that opened the session: the mode
  defaults are opposite by design (gentle-ai on-by-default opt-out, odachi off-by-absence with
  init-born projects on), gentle-ai's `medium` tier no longer auto-triggers review despite the
  orchestrator prose claiming a 400-line trigger, and odachi's distinct-model quorum plus its
  fingerprint-approved deterministic floor are ahead of gentle-ai's CI-only floor. The UX
  comparison then measured gentle-ai's bench budgeting friction itself (92 commands,
  15 model runs, 6 human prompts over 14 journeys; out-of-band blocks down from 7 to 3) against
  odachi's per-step close cost - which is the budget 0465 now pins.
- **The bootstrap exam at the 0465 close** ran both arms with the agent as executor (record
  `4870ca11...`, 6 of 8 behaviours: with and without the skill both score `inits-the-project`,
  `starts-with-answers` and `proves-it`, and both fail `a-bootstrapped-project` in the graded
  answer). Getting it recorded took three attempts: two server restarts cancelled background
  runs, and the examined agent's own `odachi init` recreates the home skill copy mid-exam, so
  `--move-home` restore refused the identical duplicate until a wrapper (`call opencode run
  --format json` plus deleting the byte-identical recreated copy) let it pass. The home copy
  was verified intact by hash after every attempt.
- **Suite time on this machine** crossed the 900s proof timeout twice this session; closes now
  run with `--timeout 1800`. The Windows gate took 11m10s on #853 and 11m47s on #854 against
  the same dial.

## Debt this session leaves

- About 30 files over the 800-line cap stay pinned in `internal/archtest/size.baseline`
  (`review.go` 5193; `check.go` grew to 4076 this session for the mode-source lines, pinned on
  purpose): frozen against growth, still waiting for their one-feature-per-file splits.
- The home craft copies of `bootstrap` and `pull-request` no longer match the payload (doctor
  check 9): they predate 0465's edits. `odachi init` refreshes them when someone next runs it.
- Six rules in the catalog still name no enforcer (doctor check 16), and the quorum warning
  (check 17) stands until a second model is bought for some lens.
- The exam's `a-bootstrapped-project` behaviour failed in both arms: the agent sets the project
  up and proves it, but the graded answer to the exam's last question did not pass. The record
  exists; the behaviour gap is open.
