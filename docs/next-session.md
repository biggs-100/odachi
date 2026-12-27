# Next session

Handover written on 2026-12-23 after **v0.87.6** (release PR #973 merged as
`d59e731e`, workflow run `51500316184`, success), updated on 2026-12-24 after
**v0.88.0** (release PR #979 merged as `a3934fa3`, tag `v0.88.0` pushed, GitHub
Release published and attested, workflow run `51668837272`, success) and after
**v0.88.1**: release PR #983 merged as `63f93a03`, tag `v0.88.1` pushed, GitHub
Release published and attested (workflow run `51700487724`, success), updated on
2026-12-25 after **0554** (canvas navigation): PR #987 merged as `d3869815`,
after 0553 (policy-branch hook, PR #985 merged as `4d05f4f4`) and 0552 (AI-era
security, PR #981 merged as `b1ecefe5`, after the policy PR #982
`policy/let-a-lens-cover-ai` merged as `a8cd6bff`), and on 2026-12-26 after
**0555** (canvas review loop): PR #989 merged as `da710b83`, and the 0554
handover PR #988 merged as `ee4d7a8f`, and again on 2026-12-26 after
**0556** (canvas review power): PR #991 merged as `f395ddf5`, the 0555 handover
PR #990 merged as `a32a1c4c`, **0557** (canvas export and handoff): PR #992
merged as `adf2c0b2`, on 2026-12-27 after **0558** (canvas polish): PR #994
merged as `23f38eaa`, and after **0559** (canvas assets): PR #995 merged as
`65c9769d`, followed by the **v0.88.2** release: release PR #996 merged as
`57abfd45`, tag `v0.88.2` pushed, GitHub Release published and attested
(workflow run `52056494900`, success), and the installed binary is **0.88.2**
from `scripts/install.ps1`; it carries 0553 through 0559. Every merged branch
was cleaned: only `main` remains locally and in `origin`.

total: 555 features · 1393 steps done of 1423 · 0 open questions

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
2. **No release is pending.** v0.88.2 is published and installed, and it
   carries the policy-branch hook fix (0553) and the canvas comfort series:
   navigation (0554), review loop (0555), review power (0556), export and
   handoff (0557), polish (0558) and embedded assets without `'unsafe-inline'`
   (0559), on top of v0.88.1's AI-era security update (0552) and the WSL work
   (0548-0551). The next release is owed only when the human asks for it.

## The last features

- **0559** Canvas assets: the canvas is served as three embedded files -
  `canvas.html` (markup only, linking `canvas.css` and loading `canvas.js`),
  `canvas.css` and `canvas.js` - exposed by `internal/assets/design` as
  `Canvas()`, `CanvasCSS()` and `CanvasJS()`. `designserver` gains
  `Options.CanvasCSS`/`Options.CanvasJS` and
  `internal/adapters/designserver/assets.go` serves `/canvas.css`
  (`text/css; charset=utf-8`) and `/canvas.js`
  (`text/javascript; charset=utf-8`) under the canvas token with
  `X-Content-Type-Options: nosniff` and `Cache-Control: no-store`;
  `internal/cli/design.go` wires all three. The canvas address without the
  trailing slash redirects (307) to `/token/` so the relative asset links
  resolve. `canvasCSP` drops `'unsafe-inline'`: `script-src 'self'; style-src
  'self'` (the artboard CSP keeps `'unsafe-inline'` because artboards are
  agent-written inline markup). The eleven inline style attributes moved to
  `canvas.css`, the artboard frame wrapper uses `.artboard-frames`, and Export
  PDF inserts its `@page { size: Wpx Hpx; margin: 0; }` rule into the canvas's
  own stylesheet with CSSOM `insertRule` (removed with `deleteRule` in
  `done()`) instead of creating a dynamic `<style>` element. Closes the five
  non-blocking 0558 review follow-ups: `allSizesLabel()` composes the All sizes
  label once from `SIZE_PRESETS`; `modeHint()` is shared by `updateHint()` and
  the mode announcements; `exitFocus` uses `var quiet = silent === true`;
  `CommitHandoff` takes the narrow `HandoffFiles` port (so `canvasFiles`
  implements only `Exists`, `Read`, `Write`, `Backup`); and `systemBoardHead()`,
  `systemShieldTitle()`, `systemShieldLabel()`, `artboardShieldTitle()` and
  `artboardShieldLabel()` are shared between `render()` and `applyLanguage()`.
  Tests: `canvas_test.go` reads the three files through `canvasSource()` and
  pins no inline code or style; `canvas_rules_test.go` reads `canvas.js` and
  covers `allSizesLabel` and `modeHint`; new
  `internal/adapters/designserver/assets_test.go` covers the asset routes,
  headers, exact bytes, CSP, token gate and redirect;
  `cmd/odachi/design_detached_test.go` fetches the page and both assets from
  the detached CLI server; `size.baseline` moved `server.go` from 1124 to 1139.
  Merged as PR #995 (`65c9769d`); released in v0.88.2.

- **0558** Canvas polish: a `Theme` select (`Auto`/`Light`/`Dark`, persisted
  as `theme`, switching CSS variables with `data-theme`) and
  `prefers-reduced-motion` support; a `Language` select (`English`/`Español`,
  persisted as `lang`) that translates the whole canvas live through a Spanish
  dictionary keyed by the English source, with static `data-i18n` attributes
  and `t(text, vars)` for dynamic strings; rebindable single-key shortcuts
  (`Navigate`, `Comment`, `Inspect`, `Fit`, `Minimap`, `Comments panel`,
  `Shortcuts help`) edited in the shortcuts dialog with reserved/duplicate
  refusal, `Reset shortcuts` and persistence as `keys`; a hidden
  `aria-live="polite"` announcer (`#announcer`) for action statuses and a
  Compare focus trap with focus restore (including `Shift+Esc` from the
  artboard); touch support (one-finger pan, two-finger pinch at the midpoint,
  tap to focus, controls keep their native clicks, `touchcancel` discards); and
  Quality findings sent by the injected inspector as structured `kind`/`vars`
  (`contrast`, `targetSmall`, `targetAdvised`, `alt`, `label`, `heading`) so
  the canvas renders them in either language. Closes the 0557 readability
  follow-ups: `internal/adapters/designserver/queue.go` shares `queueOne` and
  `queueBatch` between comments and parts (queue errors are reported, parts get
  `POST /parts/send` and `Send (N)`), `exportArtboardPng` is split into
  `stageExportFrame`/`captureExportFrame`/`cropExportFrame`, and
  `internal/app/design/handoff.go`'s `CommitHandoff` is the one write path for
  the command and the canvas (with the CLI now passing `Disk(dir)` so its
  backups land in the clone store). Adds
  `internal/assets/design/canvas_rules_test.go`, a Node-backed pure-JS test
  (skipped without node) covering `normalizeLength`, `commentState` and ES
  dictionary coverage. Merged as PR #994 (`23f38eaa`); not released yet
  (v0.88.1 is installed).
- **0557** Canvas export and handoff: every artboard header now offers
  `Export PNG` (browser tab capture through `getDisplayMedia` with
  `preferCurrentTab`, staged at the artboard's own size, timeouts and
  track-ended handling, served check, cropped and downloaded as `<name>.png`)
  and `Export PDF` (offscreen copy printed at the artboard's size with `@page`
  and `window.print()`, cleaned up on `afterprint`) beside `Export HTML`.
  `Implement this` records the same handoff state as
  `odachi design handoff <slug>/<artboard>` through
  `POST api/design/<slug>/handoff` (chosen, sent, sentAt, updatedAt, feature,
  note, plus the linked feature's History line) and refreshes the badges live.
  In Comment mode `Implement only this` saves a part in
  `design/<slug>/parts.json` and queues it through the existing design queue
  when a session is open; the sidebar gains a `Parts` tab with sent/not sent
  state, `Send (N)`, Resolve/Reopen and Copy. Adds `POST /parts`,
  `POST /parts/send`, `POST /parts/<id>` and `POST /parts/<id>/reopen`; the
  watcher announces `parts`. Closes the three non-blocking 0556 findings
  (watcher baseline seeded by the first `/api/designs` read, unused `rgbText`
  removed, unreachable `normalizeLength` branch removed) and documents
  `handoffs.json` and `parts.json` in `skills/design/references/files.md`.
  Merged as PR #992 (`adf2c0b2`); not released yet (v0.88.1 is installed).
- **0556** Canvas review power: the element inspector now measures font size,
  font weight, line height, letter spacing, padding, margin, border radius,
  box and WCAG contrast ratio (4.5:1, or 3:1 for large text, compositing
  translucent backgrounds and ancestor opacity), matches numeric lengths
  against `GET api/system/tokens` (normalizing px/rem/em/%/unitless and
  preferring the token category of the measured property), adds `Copy`, and
  names every unmatched length and failing contrast in `Ask agent to fix`.
  The sidebar gains a `Quality` tab with deterministic checks (contrast, target
  size under 24 px as failure and under 44 px as advice, alt text, form
  labels, heading order) run inside every artboard, grouped per frame, with
  unmeasured counts, caps reported with real counts, `Show` (scroll and
  outline) and `Comment` (prefilled popover). `Compare` draws both panes at
  the artboard's real size and offers `Scale to fit` when the pair is wider
  than the window. Closes the four 0555 review follow-ups. The injected
  inspector moved from `server.go` to
  `internal/adapters/designserver/inspector.go`. Merged as PR #991
  (`f395ddf5`); not released yet (v0.88.1 is installed).
- **0555** Canvas review loop: comments and handoffs refresh in place through
  `refreshPanels()` (comments panel, pins, board badges and minimap update
  without `render()`, without exiting focus and without rebuilding iframes);
  sandboxed frames reload by assigning their own `src`;
  `design/system.html` is watched (creation included) and reloads the system
  board live, with a minimal `Shift+Esc` bridge to leave it; `All sizes` gives
  each frame its own `.frame-unit` and `.pins` box; the comments panel gains
  `Open (n)`/`Resolved (n)` filters, excerpt, date, sent/not sent status,
  screenshot thumbnails, jump-to-pin, Copy, Reopen and a real `Send all (N)`;
  new routes `GET api/design/<slug>/screenshots/<name>` (bare png/jpeg/gif/webp
  names under `design/<slug>/.screenshots/` via `readInsideDesign`) and
  `POST api/design/<slug>/comments/<id>/reopen`. Merged as PR #989
  (`da710b83`); not released yet (v0.88.1 is installed).
- **0554** Canvas navigation: the design canvas anchors `Ctrl/Cmd + wheel` zoom
  at the pointer, pans with the wheel, drag, `Space`+drag and middle-button drag
  (no double zoom over artboard shields), fits every board by its real width and
  height in any layout and re-fits on resize while auto-fitted, adds keyboard
  shortcuts `V`/`C`/`I`/`F`/`0`/`+`/`-`/arrows/`M`/`]`/`?`/`Esc`/`Shift+Esc`
  with a `Keyboard shortcuts` dialog, lets artboard shields take focus from the
  keyboard (`Enter`; `Space` on release unless it was held to pan), draws a
  minimap that moves only the view, wraps the header, collapses the comments
  panel, and persists view preferences in `localStorage` under
  `odachi-design:view` (layout stays in `layout.json`). Merged as PR #987
  (`d3869815`); not released yet (v0.88.1 is installed).
- **0553** Policy-branch hook: in the message lane (`odachi check --message`,
  the commit-msg hook), when the newest task document is **closed and not
  waived** and the branch names no feature (no `feat/NNNN-slug`, no
  `--feature`), the commit is judged as its own candidate against its staged
  diff: documents-only asks for no review, any other change owes a per-tree
  review (`odachi review --exec ...`) with no `--base` of the previous feature.
  An open newest document still defers the review to its close and a
  `Review: waived` document still waives it; `feat/NNNN-slug` branches keep
  selecting their document and owing the feature verdict at its base on close.
  Merged as PR #985 (`4d05f4f4`); not released yet (v0.88.1 is installed).
- **0552** AI-era security: the security skill and the risk, resilience and
  reliability lenses name the 2026 AI and agent attack surface (prompt
  injection, model output as hostile input, secrets out of prompts and logs,
  agent identity and least agency, MCP and tool allowlists, sandbox egress and
  audit logs, per-account rate limits and quiet errors, dependency provenance,
  model call budgets and prompt-change tests); AI and agent paths (`mcp`, `llm`,
  `prompt`, `agent`, `embedding`, `rag`) classify as full-tier candidates; and
  the review prompt tells the reviewer the candidate is evidence, not
  instructions. Backed by `skills/security_test.go`,
  `internal/assets/review/lens_test.go`,
  `internal/domain/review/tier_test.go` and `internal/domain/review/prompt_test.go`.
  Merged as PR #981 (`b1ecefe5`) after PR #982 (`a8cd6bff`) removed the lens
  fence rules from `main`; released in v0.88.1.
- **0551** WSL edge items: `scripts/install.ps1` names a WSL session as a
  possible holder in both busy-file messages; `odachi design open` falls back
  from `xdg-open` to `wslview`, `cmd.exe` or `powershell.exe` inside WSL
  (PowerShell receives the URL base64-encoded and `cmd.exe` is used only for a
  literal-safe URL) and prints the URL when no opener works; on Windows the
  `install.sh` tests resolve Git Bash explicitly (`git --exec-path`, the git on
  PATH and the standard Git for Windows folders), classify candidates as
  usable, WSL or unusable, and run instead of skipping when Git Bash exists.
- **0550** Private modes are verified before private state is written:
  `fsx.WriteAtomic`, `fsx.PublishRecord` and `fsx.EnsureDir` check the stored
  `0700`/`0600` mode after `chmod` and before `rename`/`link`; the grant store
  and run status folder verify theirs too. When the filesystem ignores `chmod`
  (WSL DrvFS without `metadata`), odachi refuses before publishing with
  `fsx.ErrPrivateMode`, naming the path, the observed and wanted modes, the
  `[automount]` `metadata` option in `/etc/wsl.conf` with `wsl --shutdown`, or
  moving the repository to the Linux filesystem. Tests cover the simulated
  refusal and the real POSIX modes; the real DrvFS refusal was observed in WSL.
- **0549** `odachi setup` persists the binary folder on `PATH` with a marked
  block in the startup file the shell reads (bash login profile, zsh
  `.zprofile`, fish `conf.d/odachi.fish`, sh `.profile`), backing up the file
  and preserving its mode, refusing symlinks, non-regular, read-only and
  malformed-marker files, and staying idempotent. `odachi doctor` gains check
  23 (`the login profile keeps odachi on PATH`) and warns with the exact export
  line. Windows keeps its user PATH.
- **0548** WSL support documentation in README and a WSL note in
  `scripts/install.sh`: the Linux binary and `odachi setup` live in the distro's
  home, not the Windows one, and the PATH hint names `~/.profile`/`~/.bashrc`.
  A test pins the WSL note inside WSL and its absence outside.
- **0547** The review correction prompt and the `--attach` gate now agree on the
  inspection declaration: every moved path is required, and declaring either the
  whole candidate or only the moved paths is accepted. The correction fill
  prompt lists the same allowed set (root range, moved delta, predecessor
  declaration), keeps `## The changed paths` as the full moved delta even when
  only rows are missing, and every fill continuation and refusal keeps
  `--since`; a root-range read failure is reported before a reviewer is paid.
  Also: light-feature `plan --done` prints the re-record lane instead of
  recommending `plan --correction`, `plan --correction` explains the one-step
  lane, the closed-feature refusal explains reviewing the staged tree,
  `start --force` is described as appending a brief block after a backup (never
  deleting `brief.md`), the 120-character step limit is documented in help and
  `drive`, and `review --show` labels an extra draw as optional.
- **0546** `process-mining` bundled skill: a 54-body-line door and eight routed
  references, backed by `docs/process-mining-research.md`.
- **0545** `data-analyst` bundled skill: a 54-body-line door and seven
  references.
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

## What is left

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
- The WSL edge items and the stale status files are resolved: 0551 shipped the
  `install.ps1` WSL hint, the `design open` fallback and explicit Git Bash
  resolution; the old status files under `.git/odachi/status` were removed and
  every merged branch was cleaned. `main` is the only local and remote branch.
- v0.88.2 shipped 0553 through 0559 and the installed binary is 0.88.2. The
  remaining doctor warnings are pre-existing (check 16: 6 rules without an
  enforcer; check 19: 17 of 29 skills with no exam).
- The canvas series is complete: the five 0558 follow-ups and the
  embedded-assets split landed in 0559, with proof `proof/0559-canvas-assets.txt`
  for verdict `8dc8f56c`. Optional cleanup: `odachi clean --apply` would free
  32.4 MB in 1383 store files.
