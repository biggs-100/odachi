# Next session

Handover written on 2026-12-22. `main` carries through **v0.87.1** (release PR
#945 merged as `fa087d20`, tag `v0.87.1` pushed, GitHub Release published and
attested), and four features closed after v0.87.0: 0530, 0532, 0533 and 0534.
The installed binary on this machine is **0.87.1**, the released one. No
feature branches remain.

total: 530 features · 1327 steps done of 1357 · 0 open questions

## The decision that waits

1. **Batching the git calls.** The proof suite is slow because ~65 integration
   tests spawn the CLI and each invocation pays dozens of git subprocesses on
   Windows. Measured this session: `cmd/odachi` alone is ~407 s warm at
   `-parallel 8` and ~426 s at `-parallel 16`, so the parallelism cap is not the
   lever. This is its own large feature (the brief already knows the line:
   0377/0378, fewer git calls), not a quick fix.
2. **Vendored fonts and CSS.** The artboard CSP names the canvas origin, but a
   font loaded from an opaque-origin frame is CORS-checked and the vendor route
   sends no `Access-Control-Allow-Origin`. Either add it deliberately or keep the
   vendor rule to JS/CSS.
3. **A light lane cannot record a correction.** After a review finding,
   `odachi plan --correction` is refused ("a second step is the signal to leave
   the lane"). In 0533 the fix went into the same commit as the code and the task
   doc's `tree:` line still names the pre-correction tree.
4. **The nested verifier.** The wrapper that runs `odachi-verify` through
   `opencode run` lives in `.git/odachi/scratch`, not in the repository. The
   probe environment is an allowlist by design; the nested client chain is what
   fails, so this is not an odachi defect to file.

## The last four features

- **0534** the merged verdict keeps each half's model for its lenses: the
  identity gate no longer refuses a close whose review named nobody.
- **0533** the canvas serves one vendored library from `design/<slug>/vendor/`
  under the artboard CSP. The review found that `'self'` can never match in the
  sandboxed frame (opaque origin); the policy now names the canvas origin as a
  host source.
- **0532** the design skill points at `ui-craft`'s decision gates, bounds motion
  and 3D to the artboard, and documents resolving a comment without the CLI.
- **0530** the design skill inventories the atoms before composing a screen.

## Measured this session, worth remembering

- **The suite's cost is the processes, not the parallelism.** `cmd/odachi`:
  ~617 s cold, ~407 s warm at `-parallel 8`, ~426 s at `-parallel 16`. Of 449
  tests, 435 are fast and ~65 carry almost all the time.
- **A sandboxed iframe with `allow-scripts` only has an opaque origin**, where
  CSP `'self'` never matches; a host source does. The artboard CSP needed the
  origin spelled out.
- **`mergeVerdicts` carried the single model only from the existing half**, so a
  verdict merged lens by lens lost every attribution. Fixed in 0534 with a test
  that pins each half's model.
- **The probe environment is an allowlist on purpose**: `PATH`, `SystemRoot`,
  `COMSPEC`, `PATHEXT` and toolchain roots stay; `HOME`, `USERPROFILE` and
  `TEMP` point at a private scratch.
- **`size.baseline` pins both ways**: a file that shrinks fails until its number
  is lowered too.
- **The commit hook checks the staged tree, not the worktree.** The proof covers
  the worktree, so the task document has to be staged before the proof passes.
- **A light feature is one step**: a correction after a review leaves the lane.

## What is left

- The git-call batching above.
- The font/CORS question for vendored assets.
- The probe's precision has not been re-measured on the improved clean arm.
- The 94% approval rate is still unexplained: the research cannot tell "the work
  arrives filtered" from "the review is a formality".
