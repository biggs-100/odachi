## Measured this session, worth remembering

- **CI reads the fence from the PR base, never the candidate.** `gate.yml` runs
  `odachi check --fence-from "$BASE" --base "$BASE" --no-review --run "go test
  ./... -timeout 30m" --timeout 900`. A feature that edits fenced files
  (`internal/assets/review/*.md`) cannot loosen the fence in its own PR: a
  separate policy PR must remove the rule on `main` first (precedents: PR #248,
  PR #578, PR #982). The policy PR must also change the brief's non-goals, or
  the fence-loosening check blocks it.
- **The commit hook with review mode on judges the newest task document**, and
  since 0553 that is no longer true on an unnamed branch: when the newest
  document is closed and not waived, a branch that names no feature is judged
  on its own staged diff (documents only ask nothing, other changes owe a
  per-tree review with no `--base`). While a feature is open or waived, the
  message lane keeps its old answer, which is what `internal/journey` relies on
  when it commits on the default branch.
- **`internal/journey` builds the odachi binary as a subprocess**, so Go's test
  cache does not invalidate when only the binary's behavior changes: after a
  `check` change run `go test ./internal/journey -count=1`, or a cached green
  hides a failure that CI (a fresh run) reports.
- **Three archtest baselines pin lens and skill text:** `normative.baseline`
  (every normative line), `bytes.baseline` (bytes) and `contracts.baseline`
  (sha256). Any deliberate lens or skill edit must move all three with a `# why:`
  comment.
- **Merging lens rules can invert their meaning.** The first 0552 review found a
  CRITICAL: the merged dependency rule read "no justification or install script"
  instead of "one that runs a script on install". The exact phrases are now
  pinned in `internal/assets/review/lens_test.go`.
- **The review model can run out of credit:** `subq/subq-savant-1.5#high` failed
  mid-review with `Insufficient credit balance` and wrote nothing;
  `opencode/muse-ember-1.1-free` produced the approved verdict.
- **The canvas frontend has no JavaScript runtime test harness (0554).**
  `internal/assets/design/canvas_test.go` only asserts source substrings, so the
  three native review rounds caught defects it could not: missing click listeners
  on the Minimap and Comments buttons, `Shift+Esc` not closing Compare,
  `Space`+drag entering focus when a shield had focus, `preventDefault` leaving
  header controls focused (so `Space` activated them), and Space key-repeat
  resetting the drag mark. Real-browser verification against a temporary design
  project (Chrome through the browse tools, served by the branch binary) is what
  validated them end to end.
- **Sandboxed iframes are cross-origin (0555).** A frame with
  `sandbox="allow-scripts"` and no `allow-same-origin` throws `SecurityError`
  on `contentWindow.location.reload()`; assigning `frame.src = frame.src`
  reloads it.
- **A partial refresh must not capture design objects in iframe load handlers
  (0555).** Call `current()` at load time, or an artboard reloaded after a live
  comment loses the newly added pins.
- **A bundled skill rule has a 300-character limit (0556/0557).** A rule line
  over 300 characters fails `TestSkillsCheckIsGreenInThisRepo` and
  `TestEmbeddedSkillsAreStructurallyValid`; any skill edit also changes
  `skills:payload` in `internal/archtest/contracts.baseline`, which must be
  raised on purpose.
- **The canvas inspector's `backgroundOf` is not the element's own background
  (0556).** It falls back to the white page and composites ancestors, so it is
  for the contrast ratio only; token matching and the fix comment read
  `style.backgroundColor`.
- **A sandboxed iframe's `load` fires for error pages too (0557).** PNG export
  checks that the artboard URL answers `response.ok` before capturing.
- **Browser capture and print need timeouts and a track-ended race (0557).**
  `getDisplayMedia`, `video.play`, iframe load and `requestVideoFrameCallback`
  can never settle if the user stops sharing; `withTimeout` plus a `track`
  `ended` promise, with cleanup in both outcomes, keeps the canvas visible.
- **A Go test file named `*_js_test.go` is never built on normal platforms
  (0558).** `_js` is a GOOS suffix (GopherJS/JS target), so the Node-backed
  pure-JS test had to be named `canvas_rules_test.go`. It extracts the real
  `t`, `normalizeLength`, `commentState` and `ES` from the embedded page and
  skips when `node` is absent.
- **Never call `preventDefault()` on `touchstart` for touches on controls
  (0558).** It suppresses the browser's synthesized `click`, so taps on board
  header buttons and pins died. Only the artboard shield and empty canvas start
  a touch gesture; controls keep the native click. `touchcancel` must discard
  the gesture without focusing.
- **A keydown trap cannot see Tab pressed inside a cross-origin iframe (0558).**
  Compare traps Tab on the parent document and also listens to `focusin`,
  pulling focus back if it lands outside the dialog; `Shift+Esc` inside the
  sandboxed artboard arrives through the injected `odachi:blur` message, which
  closes Compare when it is open.
- **A modal `<dialog>` needs both `cancel` and keydown care (0558).** Escape in
  a shortcut input is a reserved-key refusal, so the input keydown stops
  propagation and the dialog's `cancel` listener prevents the native close while
  a shortcut input is focused; Escape elsewhere still closes the dialog.
- **`window.print` and `getDisplayMedia` cannot be driven from the browse
  tools (0558).** PDF wiring was verified by stubbing `window.print` in the page's
  main world; PNG was verified with a synthetic `canvas.captureStream()` stream
  and by stopping its track.
- **`style-src 'self'` refuses a `<style>` element created at runtime (0559).**
  Export PDF used to create one for `@page`; it now inserts the rule into the
  canvas's own same-origin stylesheet with `sheet.insertRule` and removes it
  with `deleteRule` in `done()`. CSSOM edits to a same-origin stylesheet and
  `element.style` changes are allowed under `style-src 'self'`; inline
  `style="..."` attributes and `<style>` elements are not, and the canvas
  markup has neither.
- **The canvas page loads its stylesheet and script relative to its own
  directory (0559).** `/token` without the trailing slash would resolve them to
  `/canvas.css` and `/canvas.js` and 404, so the middleware redirects (307) to
  `/token/` keeping the query.
- **`odachi review --exec` splits an oversized prompt into parts (0559).** A
  405 KB prompt over the 400 KB limit ran as two parts with all four lenses; a
  fix after review is re-judged with `odachi review --since <tree>`, and
  inherited missing rows are completed with `--fill --because "<why>"` (the
  fill names the extra lens and writes a scope record). A non-blocking causal
  WARNING stays in the sealed verdict; commit the fix and say so in the PR.
- **Do not truncate a proof command's output with `Select-Object -First`
  (0559).** Closing the pipe terminates `odachi check --run` before the undo row
  and leaves `.git/odachi/lock`; redirect the output to a file and let it
  finish.
- **`odachi doctor` check 14 matches the exact totals string.** Use the line
  `odachi summary` prints verbatim in this file; when it differs, the check
  warns and names both strings.
- **A canvas drag must clear focus explicitly.** `preventDefault()` on `mousedown`
  stops the shield from taking focus but also keeps the previously focused
  control focused; call `blurControl()` first and only then prevent the default.
- **Review model availability is flaky.** Two `subq/subq-savant-1.5#high` reviews
  timed out (1200 s and 3600 s); `opencode-go/deepseek-v4.1-flash` answered
  `Invalid credential` and `opencode/muse-ember-1.1-free` an expired API key;
  `subq/subq-savant-1.5` produced the approved verdict for 0554.
- **Release sequence that worked:** PR `release/v0.88.1` renaming `##
  Unreleased` to `## v0.88.1 - 2026-12-24`, merge, annotated tag `v0.88.1`,
  release workflow run `51700487724` (4m19s), then
  `ODACHI_VERSION=0.88.1 powershell -ExecutionPolicy Bypass -File
  scripts/install.ps1` (it also refreshed `~/.agents/skills/security/SKILL.md`,
  so doctor check 9 is ok again).
- **The canvas URL carries the raw `--slug`, so it is data, never shell code.**
  The WSL browser fallback gives PowerShell the URL base64-encoded and only
  uses `cmd.exe` when the URL is inside its literal alphabet; tests pin the
  skip and the encoding. The brief's fence keeps the canvas server, URL and
  token unchanged.
- **`cmd.exe` is not an argv program.** Embedding quotes in an argv element
  arrives backslash-escaped through the Windows command line (and WSL
  interop), so the URL is restricted to a literal-safe alphabet instead of
  quoted.
- **Windows PowerShell 5.1 reads the BOM-less `install.ps1` as ANSI**, so its
  Spanish accents arrive mojibake; the Windows installer tests assert ASCII
  fragments (`sesi`, `WSL`) for that reason.
- **A filesystem can accept `chmod` and store `0777`.** On WSL's DrvFS mounted
  without `metadata` (`/mnt/c`), `chmod 0600` returns no error and `stat` still
  reports `0777`. odachi verifies the mode on the temp/staging file after
  `chmod` and before `rename`/`link`, so the refusal happens before a private
  file takes its name. Real check: in WSL, running the fsx test with `TMPDIR` on
  `/mnt/c` printed `fsx: private permissions are not honored: ... has mode
  0777, wanted 0600`.
- **`odachi check --run` hashes the worktree, not just the index.** An unrelated
  uncommitted `docs/next-session.md` became part of the candidate tree and its
  diff. Save that file, restore `HEAD` while running the final proof and review,
  then restore the modified copy after the closing commit, so the proof tree
  equals the commit tree.
- **Test file modes created by `os.Mkdir` can be changed by umask.** Tests that
  simulate a widened mode call `os.Chmod` after creating the directory; without
  it, a `umask 077` turns `0755` into `0700` and the refusal test would not
  exercise what it claims.
- **The WSL pipeline was a stack of three PRs.** Each feature keeps its own
  proof and native verdict, and each PR targets the previous feature branch
  until the earlier one merges; retarget to `main` before merging the next.
- **A close on this repo runs the full suite twice.** `odachi check --run
  "go test ./... -timeout 30m"` runs it for the proof and again on the reverted
  copy for the undo row; on this machine `cmd/odachi` took ~304-405 s and the
  whole proof+undo run exceeded 10 minutes. A 600 s foreground timeout killed a
  run after the proof was written but before the undo row; run it in the
  background without a short timeout. Delete `.git/odachi/lock` by hand only
  when its pid is gone.
- **A message-lane rule must respect three gates in order (0553):** the
  review-mode guard first (`!RequireReview && !ReviewMode` returns nil), then
  the human waiver, then the open-feature check, and only then the unnamed-branch
  standalone rule; putting the standalone rule earlier broke `internal/journey`
  (open feature commits on the default branch) and a mode-off commit.
- **Correction declaration invariants (0547):** `storeIn` validates with
  `mustCover = work.paths` (the moved delta) and
  `allowed = correctionInspectionPaths(moved)` = root range ∪ moved delta ∪
  predecessor declaration. The correction fill prompt must keep
  `## The changed paths` as the full moved delta even when only rows are
  missing; a missing-rows subset contradicts the prompt's accepted-list
  sentence.
- **A review answer's `model` field is a normalized identifier**
  (`subq/subq-savant-1.5#high`); the display name is refused.
- **Managed verification needs the two access canary lines** from the frozen
  `--exec` prompt: `canary: # el-requisito-con-guion` and
  `canary: odd/.canary-absent is absent`. The bare `odachi verify` prompt does
  not show them.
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
  (4..7). The 7 seeded noise rows, read by hand, are real defects or one
  defect claimed by a second lens - `docs/probe-precision.md` has the table and
  the limits.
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
