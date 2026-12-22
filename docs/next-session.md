# Next session

Handover written on 2026-12-22. `main` carries through **v0.87.2** (release PR
#948 merged as `ce0798c6`, tag `v0.87.2` pushed), and 0535 closed after v0.87.1:
the doctor now counts the branches, stashes and worktrees git kept. The installed
binary on this machine is **0.87.2**. No feature branches remain; the only
branches left are older ones with unproven work.

total: 531 features · 1328 steps done of 1358 · 0 open questions

## The decision that waits

1. **Batching the git calls.** The proof suite is slow because ~65 integration
   tests spawn the CLI and each invocation pays dozens of git subprocesses on
   Windows. Measured: `cmd/odachi` alone is ~407 s warm at `-parallel 8` and
   ~426 s at `-parallel 16`, so the parallelism cap is not the lever. Its own
   large feature, not a quick fix.
2. **Vendored fonts and CSS.** The artboard CSP names the canvas origin, but a
   font loaded from an opaque-origin frame is CORS-checked and the vendor route
   sends no `Access-Control-Allow-Origin`. Either add it deliberately or keep the
   vendor rule to JS/CSS.
3. **The four branches and three stashes that were left.** `docs/0364-delivery-handover`,
   `docs/handover-peru-research`, `feature/design-skill-parity` and `fix/doctor-clean`
   carry commits that no record proves delivered; the stashes hold unique
   patches (`0371`, `0394`+schema, the `0364` task doc). Read each diff before
   dropping anything.
4. **A light lane cannot record a correction.** After a review finding,
   `odachi plan --correction` is refused ("a second step is the signal to leave
   the lane"). In 0533 the fix went into the same commit as the code and the task
   doc's `tree:` line still names the pre-correction tree.

## The last five features

- **0535** the doctor gains check 22: it reads the default branch, the local
  branches it does not carry, the stashes and the extra worktrees, and warns
  without deleting anything.
- **0534** the merged verdict keeps each half's model for its lenses: the
  identity gate no longer refuses a close whose review named nobody.
- **0533** the canvas serves one vendored library from `design/<slug>/vendor/`
  under the artboard CSP, which names the canvas origin because the sandboxed
  frame has an opaque origin (the review found `'self'` could never match).
- **0532** the design skill points at `ui-craft`'s decision gates, bounds motion
  and 3D to the artboard, and documents resolving a comment without the CLI.
- **0530** the design skill inventories the atoms before composing a screen.

## Measured this session, worth remembering

- **The suite's cost is the processes, not the parallelism.** `cmd/odachi`:
  ~617 s cold, ~407 s warm at `-parallel 8`, ~426 s at `-parallel 16`.
- **A sandboxed iframe with `allow-scripts` only has an opaque origin**, where
  CSP `'self'` never matches; a host source does.
- **`mergeVerdicts` carried the single model only from the existing half**, so a
  verdict merged lens by lens lost every attribution (fixed in 0534).
- **The probe environment is an allowlist on purpose**: PATH, SystemRoot,
  COMSPEC and toolchain roots stay; HOME, USERPROFILE and TEMP point at a
  private scratch.
- **Clean by record, not by guess**: a branch is proved delivered by its patches
  (`git cherry`), by a closed feature document, or by its own closing commit -
  never by "it looks old". 60 branches were pruned this way; each one's
  name→SHA is under `.git/odachi/scratch/pruned-branches*.txt`.
- **The commit hook checks the staged tree, not the worktree**, so the task
  document has to be staged before the proof passes.

## What is left

- The git-call batching above.
- The font/CORS question for vendored assets.
- The probe's precision has not been re-measured on the improved clean arm.
- The 94% approval rate is still unexplained: the research cannot tell "the work
  arrives filtered" from "the review is a formality".
