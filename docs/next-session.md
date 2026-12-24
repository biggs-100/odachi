# Next session

Handover written on 2026-12-22, updated after **v0.87.4** (release PR #965 merged
as `c227c397`, tag `v0.87.4` pushed, GitHub Release published and attested) and
after feature 0545. The six features after v0.87.3 were 0539 through 0544;
0545 added the `data-analyst` skill on top of v0.87.4. The installed binary on
this machine is **0.87.4**, the released one: it does not carry 0545 yet, so the
next release (or building this tree) is what ships the skill.
No extra worktree remains, and the four old branches and three stashes were
pruned after reading their diffs: every change they carried is already on `main`.

total: 541 features · 1338 steps done of 1368 · 0 open questions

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

## The last features

- **0545** the bundled `data-analyst` skill: a 55-line door and seven references
  (method, the numbers, SQL, communication, tools, ethics, the failures), backed
  by `docs/data-analyst-research.md` with primary sources. A review of the first
  draft asked for changes (rules duplicated across pages, two conflicting
  small-denominator rules, test comments overstating); fixed and approved 4 of 4
  lenses.
- **0544** `odachi undo --artifact <path> --remove` deletes the artifact it
  names after saving its bytes as a version, so removing a document odachi
  created is itself undoable. With a version to restore, it refuses and names
  it. (A first design with an automatic "did not exist" record was reverted: it
  left a permanent version per artifact and broke seven tests.)
- **0543** the memory mirror topic is named after the task document
  (`odd/<NNNN>-<slug>/tasks`), so two features that open with the same three
  words never share one. Reused documents keep the topic their header records.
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
- **The probe on the improved fixture (free model, one draw then three):**
  clean arm 0 noise, seeded arm 6 of 6 planted defects matched, seeded noise 7
  (4..7). The 7 seeded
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
- **Peru AI norms, researched against official sources.** Ley 31814 (2023) and
  its Reglamento DS 115-2025-PCM (phased in force from January 2026) run the
  regime today: prohibited uses, high-risk uses under controls, and acceptable
  uses under principles, with algorithmic transparency (art. 25), entity duties
  (institutional AI policy, NTP-ISO/IEC 42001:2025, human oversight, impact
  assessment), the ENIA 2026-2030 plan, and Directiva 002-2026-PCM/SGTD
  creating the AI Officer (OIA) in each entity. Ley 32314 (2025) adds the penal
  side: AI use as an aggravating circumstance and deepfake offenses. Personal
  data duties run through Ley 29733 and DS 016-2024-JUS (in force 2025-03-31):
  no solely automated decisions with legal effects, a data protection officer,
  48-hour breach notice, fines up to 100 UIT. Still bills, not law: a
  digital-violence-with-AI dictamen approved in commission on 2026-12-01 and a
  transparency and algorithmic-impact bill from the 2026-2031 period; three
  2021-2026 bills were archived. No AI-specific ANPD sanction and no
  Contraloria guide for public servants were found; do not cite one.
- **The `office-peru` workflow, walked through with a printing office in
  mind.** The agent prepares the full evidence package (intent in the
  requester's words, draft, per-claim primary sources with excerpts and dates,
  version trail in a local notebook); a named human reviews with authority to
  stop, correct, or invalidate; only the approved version is printed, signed,
  and handed over with its cargo, and corrections after printing start a new
  reviewed version. Printing is the delivery, never the review.

## What is left

- The `data-analyst` skill is on `main` (PR #968) but not in the installed
  0.87.4 binary: release it, or run the skill from this tree.
- The batching line stopped after three slices (179 → 123 processes). What the
  map still names, if it is resumed: reading the names off the full diff instead
  of a second diff (~12 processes), and caching `merge-base` and the `go.mod`
  probe (~9). Diminishing returns: the snapshot itself now needs a design idea,
  not a tweak.
- The probe was re-measured on the improved clean arm (one draw and three
  draws): it holds, and still wants a per-row classification of its 7 seeded
  noise rows.
- Whether the 74% approval rate means the work arrives filtered or the lenses
  catch little: the probe says the lenses catch what is planted, not that a real
  tree's defects are the planted kind.
