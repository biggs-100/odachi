# Probe: review `--exec` vs in-harness subagent

## The question and the criterion

When a review runs as a shell command (`review --exec`), it feels much slower
and more expensive than when the same judgment runs as an in-harness subagent.
Decided before running: the subagent path is worth building (attach-side
union/coverage machinery) only if its wall time on the same lens, tree and
model is **under 50%** of the `--exec` path. If the saving is smaller, the
cheaper structural fix is parallelizing lens execution inside the binary,
which keeps every guarantee the binary provides today.

## The instrument

- Fixture: scratch git repo at `%TEMP%\opencode\probe0497\proj` — minimal
  complete brief, fence, review mode on, one Go file changed by one line
  (a planted SQL-concatenation defect for the reliability lens to find or miss).
- Model for both arms: `opencode-go/muse-ember-1.1-free`, resolved from the
  machine global for `--exec`; the subagent ran on the session model.
- `--exec` arm: `odachi review --lens reliability --exec "opencode run
  --model {model} --agent odachi-reviewer --file {prompt}" --timeout 600`,
  timed with a stopwatch around the whole command (prompt generation,
  candidate freeze, subprocess startup and model inference included).
  Installed binary: `odachi 0.77.0`.
- Subagent arm: the same prompt the binary printed for the same fixture
  (`odachi review --lens reliability` → 8,812-byte prompt file), handed to an
  `odachi-reviewer` subagent that read the prompt file itself. Elapsed time
  is an **upper bound**: spawned after 15:04:38 and already answered when
  checked at 15:05:02, so under ~24 s including my own turn latency.
- Tokens were **not** instrumented (no per-run token counter was read on
  either arm); prompt bytes were identical by construction.

## The verdict table

| run | path | wall time | criterion | verdict |
| --- | --- | --- | --- | --- |
| probe0497 exec | `review --exec`, reliability lens | 39.6 s (stopwatch, exact) | — | baseline |
| probe0497 subagent | `odachi-reviewer` subagent, same prompt | ≤ ~24 s (upper bound) | < 50% of exec | **not proven** (bound is ≤ 61%) |

Both arms approved the fixture and both missed the planted injection, so
judgment quality was indistinguishable on this sample.

## The excluded runs

None. One run per arm; nothing was dropped.

## What the data does not show

- Tokens per arm: the suspected startup/system-prompt overhead of a cold
  `opencode run` subprocess is plausible but **unmeasured** here.
- n = 1, small diff (8.8 KB prompt): on this session's real closes the diff
  was hundreds of KB, where sequential lens execution and per-lens prompt
  repetition dominate startup.
- Four-lens parallelism was not measured on either arm; the subagent arm's
  advantage there is concurrency, which this single-lens probe cannot see.
- Subagent elapsed time is bounded by clock readings around the spawn, not
  an instrumented duration.

## What would change the decision

Parallelizing lens execution inside the binary needs no measurement to
justify: four lenses at ~40 s each go from ~160 s sequential to ~40 s wall
with every binary guarantee (timeouts, draws, `--fill`, coverage) intact.
Building the attach-side union for subagent lenses only pays if a token
instrument later shows the subprocess overhead is a large share of cost —
measure that with per-session token counters before building it. Re-run
this probe with token counters on a real-size diff to reopen.
