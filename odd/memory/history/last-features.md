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
