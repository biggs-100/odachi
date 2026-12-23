# Next session

Handover written on 2026-12-22. `main` carries through **v0.87.3** (release PR
#953 merged as `84588cf3`, tag `v0.87.3` pushed, GitHub Release published and
attested), and seven features closed after v0.87.2: 0536 through 0542.
The installed binary on this machine is **0.87.3**, the released one. Four older
branches carry unproven work, three stashes are kept, and no extra worktree
remains.

total: 538 features · 1335 steps done of 1365 · 0 open questions

## The decision that waits

1. **What the review actually catches.** The 94% approval rate was re-measured
   over the whole store: 572 distinct trees, 425 approved and 147
   changes_requested, so **74%**, not 94% - the old number was a sample of 16
   verdicts that retention kept. That erases the alarm but not the question: 74%
   cannot tell "the work arrives filtered" from "the lenses catch little". The
   probe was then re-run on the improved fixture (2026-12-22, one draw, a free
   model): the clean arm claimed no defect and the seeded arm matched 6 of 6
   planted ones, recorded in `docs/probe-precision.md`. What it still cannot say:
   the 7 seeded noise rows are unclassified by the tool, and one draw of a free
   model is not a trend.

## The last features

- **0542** a snapshot of the worktree with a commit reads HEAD into its index
  with one `read-tree` instead of asking `rev-parse` first: three git processes
  per snapshot, not four.
- **0541** the list of remotes is asked of git once per process, keyed by
  repository: odachi never adds or removes a remote.
- **0540** the clone's common directory is remembered per repository instead of
  being asked on every store operation.
- **0539** a correction re-records a light feature's step instead of refusing a
  second one: the mark moves to the corrected tree and the history keeps the old
  one.
- **0538** the review prompt says the canary lines go at the end of the
  `reviewer` string, so a reviewer stops inventing `canary` or `notes` keys.
- **0537** the canvas serves vendored fonts with `Access-Control-Allow-Origin: *`,
  because a font from the sandboxed artboard is a CORS request with an opaque
  origin.
- **0536** `odachi verify --pass-env NAME` hands the verifier the environment
  names a human declares; the probe stays clean for everything else.
- **0535** the doctor reports the branches, stashes and worktrees git kept
  (check 22), warning and deleting nothing.

## Measured this session, worth remembering

- **The suite's cost is the processes, not the parallelism.** `cmd/odachi`:
  ~617 s cold, ~407 s warm at `-parallel 8`, ~426 s at `-parallel 16`.
- **One slow test spawned 179 git processes** (`TestRefutedBlockerStopsBlockingEndToEnd`).
  Three slices brought it to **123**: the common directory 28 → 1, the remote
  list 10 → 1, and the snapshot's HEAD read 4 → 3 processes. The CPU profile
  showed the cost is spawn and pipe I/O (`runtime.cgocall`), not Go logic.
- **A `.cmd` shim cannot count git calls**: batch eats the caret in
  `HEAD^{commit}`. A compiled `git.exe` shim that logs argv and delegates does.
- **The 94% approval rate was a 16-verdict sample.** The whole store says 74%
  over 572 trees.
- **The probe on the improved fixture (2026-12-22, one draw, free model):**
  clean arm 0 noise, seeded arm 6 of 6 planted defects matched. The 7 seeded
  noise rows, read by hand, are real defects or one defect claimed by a second
  lens - `docs/probe-precision.md` has the table and the limits.
- **A sandboxed iframe with `allow-scripts` only has an opaque origin**, where
  CSP `'self'` never matches; a host source does. Artboards are framed that way,
  so their policy must name the canvas origin.
- **`mergeVerdicts` carried the single model only from the existing half**, so a
  verdict merged lens by lens lost every attribution (fixed in 0534).
- **The probe environment is an allowlist on purpose**: PATH, SystemRoot,
  COMSPEC and toolchain roots stay; HOME, USERPROFILE and TEMP point at a
  private scratch, which is why a nested full client cannot run there.
- **Clean by record, not by guess**: a branch is proved delivered by its patches
  (`git cherry`), by a closed feature document, or by its own closing commit.
  60 branches were pruned this way; their name→SHA is under
  `.git/odachi/scratch/pruned-branches*.txt`.
- **`size.baseline` pins both ways**: a file that shrinks fails until its number
  is lowered too.
- **The commit hook checks the staged tree, not the worktree**, so the task
  document has to be staged before the proof passes.

## What is left

- The batching line stopped after three slices (179 → 123 processes). What the
  map still names, if it is resumed: reading the names off the full diff instead
  of a second diff (~12 processes), and caching `merge-base` and the `go.mod`
  probe (~9). Diminishing returns: the snapshot itself now needs a design idea,
  not a tweak.
- Four branches with unproven work (`docs/0364-delivery-handover`,
  `docs/handover-peru-research`, `feature/design-skill-parity`,
  `fix/doctor-clean`) and three stashes (`0371`, `0394`+schema, the `0364` task
  doc): read each diff before dropping anything.
- The probe was re-measured once on the improved clean arm; it wants a second
  draw, and a per-row classification of its 7 seeded noise rows.
- Whether the 74% approval rate means the work arrives filtered or the lenses
  catch little: the probe says the lenses catch what is planted, not that a real
  tree's defects are the planted kind.
