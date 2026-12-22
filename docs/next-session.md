# Next session

Handover written on 2026-12-22. `main` carries through **v0.87.3** (release PR
#953 merged as `84588cf3`, tag `v0.87.3` pushed, GitHub Release published and
attested), and four features closed after v0.87.2: 0536, 0537, 0538 and 0539.
The installed binary on this machine is **0.87.3**, the released one. Four older
branches carry unproven work, three stashes are kept, and no extra worktree
remains.

total: 535 features · 1332 steps done of 1362 · 0 open questions

## The decision that waits

1. **Batching the git calls.** This is the one open backlog item and it wants a
   session of its own. Measured: `cmd/odachi` alone is ~407 s warm at
   `-parallel 8` and ~426 s at `-parallel 16`, so the parallelism cap is not the
   lever; 435 of 449 tests are fast and ~65 integration tests carry almost all
   the time, each spawning the CLI and paying dozens of git subprocesses on
   Windows. A first bounded slice: profile one slow test with `-cpuprofile` to
   see whether git spawn or the test's own work dominates.

## The last five features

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

- The git-call batching above, with its profiling slice.
- Four branches with unproven work (`docs/0364-delivery-handover`,
  `docs/handover-peru-research`, `feature/design-skill-parity`,
  `fix/doctor-clean`) and three stashes (`0371`, `0394`+schema, the `0364` task
  doc): read each diff before dropping anything.
- The probe's precision has not been re-measured on the improved clean arm.
- The 94% approval rate is still unexplained: the research cannot tell "the work
  arrives filtered" from "the review is a formality".
