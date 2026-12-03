# Next session

Handover written on 2026-12-03. `main` is at `d3907e8` (the merge of #772), and
the close of 0394 sits on its own branch, unmerged. Nothing here authorizes push,
merge, tag, release or install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`, on
  `feat/0394-proof-on-a-fresh-base`, **one commit ahead of `main`**: `2268574`,
  tree `931a866`, verified, reviewed and proved.
- Installed binary: `odachi 0.69.0`. It predates 0391, 0392 and 0393, so a close
  on this tree must run the tree's binary: `go build -o <temp>\odachi.exe
  ./cmd/odachi`, then put that folder first in `PATH` (0312). The commit-msg hook
  reads `odachi` from `PATH`.

## What 0394 delivers

A finding that requests changes carries its proof.

- `Finding.Proof []string` (`internal/domain/review/review.go`), and the review
  file's schema moves to 12 (`internal/domain/schema/schema.go:40`). The
  repository's own `odd/review.toml` and `odd/rules.toml` stay at schema 11 on
  purpose: the gate is built from the base ref and reads those files strictly, so
  a project file that declares the newer number is unreadable to the binary that
  judges it (the rule 0312 left; 0337 met the same wall).
- `reviewerProof` refuses a blocking finding with no proof, a reference to a row
  measured as passed, a row that never measured, an empty path, a path outside the
  tree, and a path the tree cannot be read. `measuredRow` is the one rule shared
  with `reviewerCheckClaims`. Both accept doors are closed: the per-lens parse and
  `storeIn` after `Earned`.
- A refused answer is kept and offered with `--attach`, including the answer whose
  verdict contradicts its own findings.
- The predicate that decides "requests changes" is `Finding.Blocks`, so a row the
  human dismissed owes no proof. The review caught the hand-rolled
  `Causal && Severity.Blocks` refusing a legitimate dismissal with a message that
  was false about the row; the fix is one line plus a test that observed RED first.

## How the close was done, and why

The feature had been implemented on `feat/0390-finding-names-its-check`, rebased
over 0391 and 0393, and could not close: `check` closes the newest task doc in the
tree, the review base must be the base that doc names, and the store holds one
verdict per tree with no way to re-base it. Every document edit changed the tree
and invalidated the verdict made before it.

The close was one clean cycle instead:

1. A fresh branch from `main`, with the code of `720294c` and `bebc397` applied
   and the staged refinements, as one commit (a step is one commit; the hook
   refuses an intermediate commit whose tree has no proof).
2. One task doc, `odd/tasks/0394-un-finding-que.md`, `Base: d3907e8`, carrying the
   original requirement plus the `ask --change` line and the craft history.
3. `odachi verify --exec`, `odachi review --base d3907e8 --timeout 1800 --exec`,
   then `check --run "go test ./internal/app/review ./internal/domain/review
   ./internal/domain/schema ./cmd/odachi"`.
4. One commit with `Risk: contract`, then `plan --done T1`, the craft lines and
   this document.

Two detours cost time and are worth remembering: the first review's readability
lens invented a `why_lens` key and its answer was refused (kept as
`.refused-*.json`); and the reviewer re-raised the stale CRITICAL that claims
`schema.go:38` still says `Current = 11`. The refuter lifted it with a citation to
`internal/domain/review/review.go:138` and the schema evidence in prose: the
citation rule anchors the locator to the finding's own path, not to the file that
contradicts it.

One more wall, this one the tool's: the lens top-up (`odachi review --lens ...`)
rewrote the stored verdict with `base: "HEAD"` instead of the sha the run named.
After the close commit `HEAD` resolves to the close itself, so the gate could not
match the verdict to the document's base and asked for a new review of a
documents-only tree. The two verdicts were restored to `d3907e8` from a backup of
the store -findings and passes untouched- and `931a866` was left as the newest by
mtime, which is what `lastVerdictTree` orders by.

## Debt the review left open

Four WARNING rows, all carried rather than fixed, none blocking:

- `internal/app/review/review.go:2208` — no test attaches a `check:<name>` row on a
  row the measurement passed; deleting the store-door guard would stay green.
- `internal/app/review/review.go:2252` — the declared-verdict branch is unreachable
  in the suite; the existing test refuses earlier for another reason.
- `internal/app/review/review.go:2229` — an unreadable candidate tree throws away
  the paid answer instead of keeping it for `--attach`.
- `internal/app/review/review.go:1370` — the review's timeout sentence still
  attributes a silence-watchdog cut to the total deadline (0393's behavior; verify
  already prints the true cause).
- `odachi review --lens` top-up records the verdict's base as the literal `HEAD`,
  so a close whose review was completed in two runs cannot be matched to the
  document's base once `HEAD` moves. The run should keep the stored verdict's base
  or resolve the ref to a sha.

## Pending past this

- The lenses in parallel inside `exec()`: a single writer with a `WaitGroup`, one
  prompt and one budget per lens, merging what landed. The orchestrator model of
  gentle-ai needs a store lock first (`internal/app/lock` exists and the review
  does not use it).
- `review waive` writes the newest document rather than the one an older feature
  base selects (from 0372's close).
- The models section's failure notice is 104 cells wide and nothing wraps it.
- `internal/bench/bench.go:250` still runs a bare `git init`.
- `internal/app/lensprobe/probe.go` hardcodes 600 s and cannot take the caller's
  number.
- The `v0.67.0` notes omit 0378; the tradeoff 0378 left open (RemoteBase spends
  three git processes with an origin).
- 0363 (5 of 28 steps) and 0367 (2 of 8), on their own branches.
- The stash from 0364 remains. `feat/0390-finding-names-its-check` is superseded
  by this branch and can be deleted once this one lands.

## Lessons this session paid for

- **A rebased feature cannot be closed with another feature's documents in its
  tree**: the gate closes the newest doc, and the store cannot re-base a verdict.
- **A rule over prose has no floor.** Three verifier rounds produced three new
  phrasings; the proof became structural the moment the criterion became a
  reference the tool can measure.
- **The predicate has one definition.** A second hand-written copy of "blocks"
  refused a dismissed row with a message that lied.
- **A refutation's locator belongs to the finding**, not to the file that proves
  it wrong; the argument goes in the prose.
- **`--since` is the correction's price.** Four lenses over the whole candidate pay
  again for bytes nobody touched; the delta review paid one.
- **A ref recorded as a spelling ages into a lie.** `base: HEAD` was true when the
  review ran and false one commit later; the store must keep the sha, because the
  commit it judges moves the name.
- **The installed binary judges a commit.** Every commit of this close ran with the
  tree's binary first in `PATH`.
