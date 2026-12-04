# Next session

Handover written on 2026-12-04. `main` is at `593d8be` (the merge of #778), with **0398**
(the lenses at once, the store lock) and **0399** (an inherited row is measured against
the feature) merged. The release `v0.70.0` is prepared on `docs/v0.70.0` and waits for its
PR, the tag, the build and the install -each one the human's yes. Nothing here authorizes
push, merge, tag, release or install.

## The decision that waits

**The release.** `docs/v0.70.0` renames `Unreleased` to `v0.70.0` with the entries of
0394-0399 and corrects this file. After its PR merges: tag `v0.70.0`, let goreleaser build
the four platforms, and install over `0.69.0`. The installed binary still predates 0391-0399
until that last step.

After that, what is left is the debt list below and 0397's unchecked T1.

## What 0399 delivers

An inherited row is measured against the feature.

- `rootPaths()` (one read per candidate, cached beside `r.work`, reset by
  `afterReviewer`): the paths the feature introduced, from its root base to the worktree.
  A plain run's candidate is already compared against that base, so its own paths are the
  answer; a correction compares the worktree against `correctionBase(predecessor)`, never
  against its delta.
- Both inheritance paths apply the rule: `potentRows` (plain runs, where blockers used to
  bypass the path test) and `carriedRows` (corrections). A blocking row whose path the
  root range never named travels with `Causal: false`; inside the range it still blocks.
  A pathless row -how deterministic check rows travel- keeps what it has.
- The gate needed no change: `Blocks()` already requires `Causal`.
- `TestABlockerTravelsWhereverItStands` was the defect written as an expectation; it is
  now `TestACarriedBlockerOutsideTheFeatureBecomesAFollowUp`.
- The verifier's one scoped observation: in a correction, a blocking row whose blob no
  longer matches is turned into a follow-up whatever its path, because moved bytes cannot
  keep blocking. That is the older rule and it stands.

## This session landed

- **0398 T1** (`2b7ee4d`): `review.Run` takes the store lock for every lane that writes
  (exec, attach, dismiss, refute and the bare prompt); `--show` and `--all` never touch
  it. The lock is restated every `lock.Heartbeat` (`StaleAfter/4`) while it is held,
  because a review outlives the ten-minute staleness window; the refresher dates the
  file only while it still holds this run's bytes, and `Release` stops and joins it
  before removing the file. The bare prompt lane prints its notices on stderr, so stdout
  stays the prompt alone.
- **0398 T2** (`29e90db`): the paid calls of one round start together and are collected
  before anything is stored; the store still merges lens by lens, in unit order, on the
  one goroutine that owns the caches, the notes and the moved-tree check. Each unit
  writes its own answer file (`UnitAnswerPath`), a lens that fails no longer costs the
  round the answers the others paid for, and the fan-out is capped at four calls in
  flight. A detected moved worktree still ends the round at that unit.
- The feature closed with one WARNING row waived by the human (the carried `db422ec`,
  which claims `schema.go:38` says `Current = 11` while the tree says 13 at line 42),
  after the three blocking lock rows were lifted by two cited refutations each.
- **0399 T1** (`14bc4b3`): an inherited row is measured against the feature's root
  range; outside it, it travels as a follow-up. See "What 0399 delivers".

## What the waived row taught (0399's evidence)

The row was born wrong in 0394: that lens read the diff's `-Current = 11` as the
candidate's state, while its candidate added `+Current = 12`. Its two refutations are
schema 12 -no `evidence`, no `refuter`- and `keep_prompts = 0` pruned the prompt they
were judged against, so today they lend no vote and the row revives. It cannot be
refuted fresh because `ValidateCitation` requires a citation inside the finding's own
path's hunks, and this feature's diff does not contain that path. A carried row is
inherited as a claim, not as a resolution: that is the design error 0399 closed.

## Debt this session leaves

- The lock's ticker branch has no test that drives the loop: both new tests call
  `refresh()` by hand, and `Heartbeat` is a const, so dropping the ticker would stay
  green. It needs an injectable interval.
- `refresh()` discards the error of `os.Chtimes`: a heartbeat that fails silently leaves
  the lock aging while the run believes it is protected, and nothing tells the human.
- `UnitAnswerPath` repeats the lens-name block of `GroupPromptPath` and `PartPromptPath`
  (three copies of the same refusal and join).
- The failure builder in `exec()` is named `fail` while its closures call the slice
  `saved`; one name would make the subtle part auditable.
- The refuter prompt promises "a quoted fragment from the diff", but `ValidateCitation`
  only accepts a fragment found inside the finding's own path's hunks. Two refuters
  spent a call each before the format was stated by hand. The prompt and the validator
  must say the same thing.
- A same-round refutation now keeps the round, but ordering a refutation and a failure
  in one round is untested.
- `internal/adapters/shellcmd`'s timing tests fail on this machine:
  `TestAStreamingReviewerSurvivesTheFirstOutputBound` and
  `TestAProofKeepsItsTotalDeadline` (both subtests). Reproduced at `2b7ee4d` in a
  separate worktree, so not this feature: the proof was taken over the four packages
  the feature touches.
- The verifier's silence clock (120 s) cut one run; the retry answered. Run the
  verifier by hand if it happens twice.
- A plain `review` seals `base: HEAD`, the name, not the sha it judged. The gate needs a
  real base to test coverage, so 0398's documents close cited 0397's verdict and 0399's
  close had to be judged again with `--base <sha>`. The store must keep the sha.
- `odd/review.toml` names one model for every lens, so the review that judged 0399 and the
  proof ran on the same model: the gate warns that it is a second reading, not a second
  opinion. Another model in the lens table is a configuration decision, not a code change.

## Pending from before, still true

- `odachi review waive` writes the newest document rather than the one an older feature
  base selects (from 0372's close).
- The models section's failure notice is 104 cells wide and nothing wraps it.
- `internal/bench/bench.go:250` still runs a bare `git init`.
- `internal/app/lensprobe/probe.go` hardcodes 600 s and cannot take the caller's number.
- `v0.67.0` notes omit 0378, and 0378's tradeoff (RemoteBase spends three git processes
  with an origin) is still open.
- 0363 (5 of 28 steps) and 0367 (2 of 8), on their own branches; the stash from 0364
  remains; `feat/0391`, `feat/0392` and `feat/0393` are merged and can be deleted.
- 0397's T1 is still unchecked in its task document although it merged: `plan --done`
  was never run for it.

## Lessons this session paid for

- **A staleness window measured only by mtime is a lie unless the holder restates it.**
  A verb whose own budget outlives the window is legitimately mistaken for a dead run.
- **A carried row is a claim, not a resolution.** The refutation that lifted it is a
  separate file that can rot; the row never carries the fact that it was answered.
- **The validator is narrower than the prompt.** Ask a refuter for the exact citation
  shape, or it answers a rule the tool refuses.
- **An early return has a price that changes with concurrency.** After a pay barrier,
  cutting the round costs the paid answers of that round -right when the tree moved,
  wrong when a lens failed.
- **Verify a flake before believing it is yours.** The same test failed at the commit
  before the change, in a separate worktree, without the diff.
- **The installed binary judges a commit.** Every commit of this close ran with the
  tree's binary first in `PATH`.
