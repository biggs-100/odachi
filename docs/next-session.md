# Next session

Session closed on 2026-12-02. Four features and one release left `main` green,
the installed binary comes from the signed release, and the debts written below
carry the measurement that found them. Nothing here authorizes push, merge, tag,
release or install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`, on `main` at
  `af5f1a3` (the merge of #762).
- Installed binary: `odachi 0.68.0` from the release at
  `%LOCALAPPDATA%\odachi\bin\odachi.exe`, installed with `install.ps1` and its
  signature checked. It predates 0385 and 0386, so this clone keeps the old
  behaviour until the next release: a documents-only delta still asks for the
  undo row.
- Release `v0.68.0` is published: annotated tag on `570ce18`, the merge commit of
  #759. Four platforms, SBOM per archive, `checksums.txt`, sigstore signature and
  both installers attached; the release body is the changelog section verbatim.
- `main` carries 0379-0386 on top of `v0.67.0`, which tagged `9ab444e`.
- The stash from 0364 remains; decide whether to keep or discard it.

## What this session changed, measured

- **0384: a refusal never names its own invocation.** The gate's evaluation
  table judges every blocked reason against the invocation that produced the
  state, the check package's shared test helper (`run` in `check_test.go`) refuses
  any blocked result whose `Next` is the bare verb, and the unreadable-store block
  keeps its sentence and prints no `next:` line. `nextCheck` and `nextStore` are
  gone; a new end-to-end test runs the amend continuation and watches the block
  clear. Merged in #758.
- **The gate caught what the agent missed, twice.** The verifier refuted the first
  close: `check.go` still returned `next: odachi check` for a store nobody can
  probe, and two tests enshrined it. `golangci-lint` then refused the same tree
  for an unused variable in the new test, which was also why the reviewer could not
  store a verdict: the deterministic floor runs before any lens, and it was right
  both times.
- **0385: a documents-only delta owes no undo row.** The row reverts a change and
  reads what the suite says, so a paragraph cannot satisfy it. It is read as
  evidence for another tree when the feature's commit trees name the tree it judged
  and the review's classifier calls the delta passive; a recorded miss still
  speaks, and the note names the tree. Merged in #760.
- **0386: the frame is the view, and the probe is answered by the test.** The
  footer golden read the terminal's stream as if every repaint were a full frame;
  bubbletea repaints only the changed lines, so the host probe's late answer landed
  after the footer in the stream while the screen still drew it above, and the same
  tree passed or failed depending on the timing. The test now drives the model with
  the keys, hands it the `catalogMsg` the runtime delivers, and asserts `View()`.
  Merged in #762.
- **v0.68.0 released.** Six features written into the changelog (0379-0384), a
  minor bump because 0380, 0381, 0383 and 0384 change what a person or a script
  reads, and the tag on the merge commit publishes the signed bytes.

## The closing chain, as the tool now requires it

1. `odachi plan --done T1` writes the step's line **before** the proof; the verb
   stages the document, so the proof describes the tree the commit carries.
2. Any craft note goes **before** `check --run`, for the same reason.
3. `odachi verify --exec "<command>"` while the work is staged.
4. `odachi review --base <feature base> --model <another model> --exec "<command>"`.
5. `git commit` the work, with the `Risk:` line.
6. `odachi check --run "<the packages this change touched>"`.
7. `git commit` the documents, only if 1 and 2 already wrote them.

Measured cost of getting it wrong: twice this session a craft note written after
the proof voided it and cost another run -seconds in 0385, minutes in 0384-.

## What is pending

- **The next release is `0.69.0`** by the project's own versioning rule: 0384
  makes a `next` able to be empty, and 0385 stops a refusal that used to fire.
  Both are contract changes, so minor, not patch.
- **A full close no longer fits the proof's 900 s window.** `check.DefaultTimeout`
  is 900 s in code (`internal/app/check/check.go`), and a close with the undo row
  runs the proof command twice -once for the proof, once with the change reverted-.
  This session's first full attempt ended at 900 s; the retry with `--timeout 1800`
  succeeded. `check_timeout_s` in `odd/review.toml` is not that knob: it bounds one
  declared review check (`lint`, `govulncheck`), and `main.go` hands it to `review`,
  not to `check`. The decision is whether the default rises or every full close
  names the flag.
- **The PR check list was late because GitHub was down.** Actions went to
  `major_outage` around 16:50 UTC and pull requests degraded; between #760 and #762
  the `pull_request` check suite registered anywhere from an hour late to not at
  all, and `gh pr merge` refused with "the base branch policy prohibits the merge"
  even after a green `gh workflow run gate.yml --ref <branch>`. That dispatch is
  evidence for the commit, not for the pull request: the ruleset waits for the PR's
  own suite. Auto-merge is disabled in this repository, so the only paths are wait
  or `--admin`, and `--admin` on an outage is the wrong lesson.
- **The models section's failure notice is 104 cells wide.** `catalogFailedNote`
  ("no se pudo leer la lista de modelos del host: escribe el id a mano, o comprueba
  que el host responde") runs past an 80 column terminal and nothing wraps it. The
  old golden asserted a width budget but only ever read frames where the probe had
  succeeded, so the assertion was vacuous there. Found while writing 0386's test;
  it deserves its own feature, because wrapping needs a width the model does not
  have today.
- **The `v0.67.0` notes omit 0378.** Its bytes are in the tagged tree (the tag is
  the merge of #750) but the published body lists 0374-0377 only. A release note is
  written before its tag; correcting it means the changelog section and the GitHub
  body together, or leaving the gap and saying so in 0.69.0's notes.
- **The tradeoff 0378 left open:** with an origin, `RemoteBase` spends three git
  processes where it spent two, because `git remote` runs before the symref probe.
  Asking `git remote` only after the symref probe fails gives two and two.
- **`review waive` still writes the newest document** rather than the one an older
  feature base selects (from 0372's close).
- 0363 (5 of 28 steps) and 0367 (2 of 8), on their own branches.

## Lessons this session paid for

- **A document written after the proof voids it.** The rule was already in this
  file and the agent repeated the mistake twice; the fix is ordering, never
  `--no-verify`.
- **A guard that is not exercised is a comment.** 0384's first attempt passed the
  old invariant while the defect sat in `check.go`; the guard only became real when
  it was moved next to the helper every refusal goes through, and both layers were
  probed by injecting the defect.
- **The deterministic floor runs first for a reason.** Lint found an unused
  variable that made the reviewer's approved answer look contradictory; the review
  refused to store it, and the refusal was right.
- **A model that answers with a preamble breaks a strict JSON reader.** The
  verifier did it twice; the workaround was to run it with the prompt as a file and
  keep the JSON line. The prompt asks for one object and nothing else already.
- **A configuration key's name is not its effect.** `check_timeout_s` reads like the
  proof's limit and bounds the review's declared tools; the proof's default is a
  constant in code. Reading the file that consumes a key takes a minute and would
  have saved a wrong sentence in this one.
- **A golden that reads the renderer's stream measures the repaint, not the
  screen.** Bubbletea writes only the lines that changed, so a late answer appends
  after the footer and the tail stops being a frame. Drive the model and read its
  view; deliver async answers as the messages the runtime would.

## Verification and limits

- Every closed feature carries its verdict, its independent verification and its
  proof; `go test ./...` is green on each closing tree.
- `main` is `ready` locally at `af5f1a3` once the closing proof was taken for the
  documents tree; with the installed `0.68.0` binary that proof still needs
  `--timeout 1800`, because the binary predates 0385.
- The proofs live in `proof/`, which is ignored: evidence, not source.
- `cmd/odachi` is 250-330 s of `go test ./...`, and the undo row doubles the full
  suite; that is the cost the timeout note above is about.
