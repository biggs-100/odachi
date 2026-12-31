## The decision that waits

1. **What the review actually catches.** The 94% approval rate was re-measured
   over the whole store: 572 distinct trees, 425 approved and 147
   changes_requested, so **74%**, not 94% - the old number was a sample of 16
   verdicts that retention kept. That erases the alarm but not the question: 74%
   cannot tell "the work arrives filtered" from "the lenses catch little". The
   probe was then re-run on the improved fixture with a free model: the clean
   arm claimed no defect and the seeded arm matched 6 of 6 planted ones, on one
   draw and again on three draws, recorded in `docs/probe-precision.md`. What it
   still cannot say: the 7 seeded noise rows are unclassified by the tool, and
   free-model draws are not a trend.
2. **No release is pending.** v0.89.0 is published and installed (feature
   0570, external project state). Feature 0571 waits for the human to start
   it: migrate legacy repositories to the external layout and clean this
   repository of its tracked `brief.md`, `odd/` rules and memory, `AGENTS.md`
   block and `.gitignore` block, with the migration docs.
