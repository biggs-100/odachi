# Next session

Handover written on 2026-12-14. `main` carries through v0.73.0
(PRs #876-#880). The second report from another project (close-chore
loop, stale lock, coverage rejects, frozen cleanup, warning noise)
was verified and split in two: **0488** (the chore loop: resolved
sealed bases, feature-verdict `--since`, docs-only carry,
base-aware re-pay, fillable declarations, doc-base default) is
closed on `feat/0488-el-chore-del`, and **0489** (platform hygiene:
lock pid liveness with grace-for-all per human-confirmed CAMBIO
wording and ADR 0061, wider discard window + sooner sweep,
once-per-tree warnings, default-timeout retry) is closed on
`feat/0489-la-plataforma-no` stacked on it. Both branches pending
their PRs, in that order. `## Unreleased` names 0488 and 0489.

total: 486 features · 1188 steps done of 1218 · 0 open questions

## The decision that waits

1. **Push and open PRs #0488 then #0489, stacked.** Both are closed
   and green (whole-feature verdicts approved after correction
   chains; 0489's reviews/verifications ran on
   `opencode-go/muse-ember-1.1-free` per the human's session
   instruction — the `opencode/` free variant had hit its usage
   limit). Authored lines from base: 0488 ~4012, 0489 ~2061 — both
   need the `size:exception` label with the reason in the body.
   Push and PRs are the human's call. Afterwards: the next release
   (v0.74.0 by the minor rule) whenever the human decides.
2. **Choose the next feature after that.** Candidates carried over,
   in the order previous sessions left them:
   - pay down part of the exam debt (15 of 27 shipped skills have no
     exam; `drive` was re-paid this session under its new identity:
     with 12/12, without 10/12, record `drive 6775d1eab6fd8549`);
   - the quorum: doctor 17 reports 1 model of 4 lenses;
   - the `size.baseline` head: `internal/app/review/review.go` and
     `internal/app/check/check.go` keep growing pins (0485–0487
     raised several); splitting the head was already a candidate.

## What the stack delivers

- **0485 — verify judges the step, attach stamps the model, fill
  completes the rows.** `verify --step Tn` scopes the prompt to one
  step and its tied requirement (unscoped keeps the whole-feature
  words; unknown steps refused naming the valid ids). A refuted
  verification blocks `check` in every mode; a missing record keeps
  the mode rule and `--no-review` stays the one-run bypass.
  `review --attach --model` (or the session) stamps every lens answer
  that omits its model and refuses at save time when none can be
  named. `review --fill --exec` re-asks only missing coverage rows
  or a missing lens and merges programmatically into the kept answer
  or the stored partial verdict.
- **0486 — gate messages say how to get out.** The cannot-ask start
  refusal names each missing enum with its accepted values from one
  shared slice set. Each `--exclude` of the run is reported as
  parsed; a free-text exclusion naming path tokens becomes a fence
  rule (directories normalized to `/**`; URLs, dates, prose slashes
  and control bytes never become paths; extraction scoped to what
  the run received — external drafts mine, the accumulated brief
  itself does not). Missing-review `next:` lines carry the resolved
  `--exec` form with `--model`/`--base` composed, already-stored
  nexts name the exact paying command, and the bare ready lines
  (new files, undo not owed, untaken count) carry a `why:`. Lens
  classifier content signals name file, line and matched term —
  never line content or a secret value.
- **0487 — start and platform keep their promises.** Frozen-candidate
  discard retries with bounded backoff (~3.2s worst case); run roots
  carry a heartbeat a live run renews, and review/verify sweep stale
  leftovers by heartbeat death, naming what they removed. `init`
  writes `.gitattributes` (`* text=auto eol=lf`) only when absent.
  A commit-less project records the repository's own empty tree
  (object written, any hash length) as placeholder base: adds open
  unweighed with no commit, restamps happen only to readable commits
  carrying no closed step, and `plan --done` counts instead of
  declining. `plan --done` names its record commit and drive
  documents the second commit of the close. `init` warns that the
  session model judges every lens and seeds commented lens rows;
  drive's close example names `--model` and `--timeout`.
  `delegate` accepts directory surfaces with tree semantics and a
  writer-only `bounded-step` reason; globs stay refused.

## Measured during the work

- The new machinery ran live on this repo's own closes: `--fill`
  completed two partial verdicts (T2 of 0486, T4 of 0486), the sweep
  removed stale candidates mid-session, `verify --step` judged every
  step of 0485–0487, and one refutation (sha256 empty-tree counting)
  was caught by the step verifier and fixed before close.
- The 0486 close needed a `--because` third correction (extraction
  scope by draft identity); the 0487 T3 close needed three
  correction rounds (restamp-over-closed-steps, unreadable parents
  in shallow clones, sha256 recognition) — each causal row was
  verified against the code before fixing.
