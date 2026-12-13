# Next session

Handover written on 2026-12-13. `main` carries the fifteen-friction
report (odachi 0.72.0, Windows + PowerShell) merged and released:
0485, 0486 and 0487 landed as PRs #876-#878 in stack order, and
**v0.73.0** was tagged from the release PR merge (#879) the same day
— binaries signed and attested, notes verbatim from the changelog
section. A second report from another project (close-chore loop,
stale lock, coverage rejects, frozen cleanup, warning noise) was
verified against current code and split in two: **0488 closed** on
`feat/0488-el-chore-del` (pending its PR) kills the chore loop;
0489 (platform hygiene) is the next feature to open.
`## Unreleased` in the changelog names 0488.

total: 485 features · 1183 steps done of 1213 · 0 open questions

## The decision that waits

1. **Open 0489 (platform hygiene) from the 0488 branch tip, then push
   both PRs.** 0489 carries what the second report left: lock pid
   liveness (today a dead pid blocks for up to 10 minutes of heartbeat
   staleness), frozen-candidate grandchildren outliving the retry
   window, repeated check warnings with no per-run silence, and
   reviewer timeouts on large diffs. The 0488 branch is closed and
   green (whole-feature verdict approved after a correction chain,
   drive exam unaffected — no skill body moved in 0488).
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
