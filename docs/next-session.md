# Next session

Handover written on 2026-12-07. `main` carries 0436 to 0447 (PRs #821 to #833) and nothing is in
flight. Total: 444 features · 1058 steps done of 1088 · 0 open questions.

## The decision that waits

1. **Isolate the arms of a skill exam before the next `shape` measurement.** The arms are sibling
   folders under one temp root, and a run that explores can read the other arm's `SKILL.md`: the
   second `shape` measurement has a without-arm draw that did exactly that, so its +3 is not an
   effect yet. Each arm under its own temp root is the fix, and it is a code feature with its own
   review.
2. **Asking** is still unmeasured as useful: 0 of 18 in autonomous tiradas. It returns only when a
   tirada design makes asking necessary -a blocking detail plus the answerer 0433 built-.
3. **19 of 27 skills have no exam.** `drive`, `tests`, `shape`, `arch-project`, `commits`,
   `bootstrap`, `acceptance` and `writing` do.

## What this session delivers (0436 to 0447)

- **0436:** the gate's direction firmed: ten more draws, 14 of 17 against 3 of 17 pooled.
- **0437:** `shape`'s first exam, and the instrument fix: event paths are read relative to the arm
  before a key decides (`RelativeTo`), both spellings of the root tried for macOS.
- **0438:** `arch-project`'s first exam: the menu read, the guard before the code, the suite run,
  the birth verifiable (twelve decisions, one ADR, the boundary crossed on purpose).
- **0439:** the load check counts a shell line that opens the skill's `SKILL.md`, not only a read
  tool or the skill tool.
- **0440:** `lens_timeout_s` in `odd/review.toml`; this repository names 1200 after reliability was
  cut twice at 600 s. `--timeout` still overrides it for one run.
- **0441:** `commits`' first exam: the history the run leaves -one commit, conventional subject,
  Risk line, code with its test-.
- **0442:** `bootstrap`'s first exam: init and start run by the agent, the first proof, the block,
  the brief and the proof on disk.
- **0443:** `acceptance`'s first exam: criteria with numbers beside the brief's total.
- **0444:** `writing`'s first exam: the commands a README promises are run in the arm.
- **0445:** `shape`'s first measurement published: with 17 of 18, without 18 of 18 -a null-.
- **0446:** `shape`'s task stops naming the method.
- **0447:** the second measurement published: with 17 of 18, without 14 of 18 -not read as an
  effect, for the arm contamination above-.

## What was measured, and what it said

- **drive**: the gate, pooled across five measurements of different identities: 14 of 17 with the
  skill, 3 of 17 without. A direction, not a distribution.
- **shape, twice**: a null first, then a +3 with no clean control. Neither number proves the skill
  an effect; the next one needs isolated arms.

## Debt this session leaves

- The arms of an exam share one temp root; a run can read the other arm (above).
- The record keeps only the suite's last word: a failed delivery cannot say which assertion failed.
- The load check is fixed for shell reads; other clients' spellings are unverified.
- A lens answer can still run past its budget (reliability hit 1200 s twice); the budget is the
  file's now, the model is slow on big prompts.
- The installed `odachi` is older than the tree and cannot read today's `review.toml`. The
  commit-msg hook calls `odachi` from PATH, so a close must put the tree's binary first.
- Engram was degraded (transport) late in the session: memory writes may be incomplete.

## Lessons this session paid for

- A path check that compares an absolute client path with a relative rule agrees with everything.
- An exam whose task names the method measures the prompt, not the skill.
- A delivery that only checks a file exists scores a gesture: run what the document promises.
- The commit-msg hook reads every commit of the range: one invalid `Risk:` in an old commit blocks
  the close, and the fix is rewriting that message.
- A required CI check that never got a runner is infrastructure, not a red tree: retry the job.
