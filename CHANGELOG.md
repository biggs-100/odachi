# Changelog

What changed in each released version, in the order a person reads it.
Versions before 0.10.0 were rebuilt from their tags: the repo did not have this
file yet, and a changelog that starts today erases the history of whoever arrives
tomorrow. Every `## vX.Y.Z` heading here names a tag: a version with no tag is
not a release (`docs/releases.md`). `## Unreleased` is the worklog, and it is
not a version.

## v0.89.0 - 2026-12-31

- **Project state lives outside the repository by default for new projects.** `odachi` stores `brief.md`, the fence, `docs/next-session.md`, durable memories and repository-specific review config as project-scoped Engram documents under `odachi/file/`, mirrored in a deterministic cache at `.git/odachi/project/`; task documents stay in `odd/tasks/`. The profile lives in `~/.odachi/profile.toml`, each chosen client's user-level runtime section carries the full odachi guidance, `odachi init` and `odachi setup` write no `AGENTS.md` block, `.gitignore` entry or `.gitattributes` into an external repository, and proofs move to `.git/odachi/proof/`. Repositories that still carry the legacy tracked artifacts keep using their files until the migration feature. Minor contract change (0570).

## v0.88.9 - 2026-12-31

- **Runtime sections refuse symlinked or read-only user-level instruction files.** `odachi init` and `odachi setup` now gate the marked runtime section on `ProfileState`, like the PATH block: a symlinked, read-only or non-regular file is named with its state in a pending line and left byte-for-byte alone, with no rewrite, backup or mode change, while a missing or regular file keeps installing and updating as before. Patch (0569).
- **Design and ui-craft skills require a subject-derived palette instead of an AI-default one.** The tells name the warm cream/beige safe-cluster shift, `ui-craft` requires colour derived from the subject with 60-30-10, tinted neutrals and no default token by inertia, and `design` records the palette decision in the brief or manifest and checks the artboard against it before reporting. Patch (0568).
- **Per-client runtime identity: each chosen client's user-level instruction file now carries a marked odachi runtime section naming the client and its gate commands.** `odachi init` and `odachi setup` install or update a `<!-- odachi:runtime:begin -->` section in `~/.config/opencode/AGENTS.md`, `~/.claude/CLAUDE.md`, `~/.commandcode/AGENTS.md` and `~/.gemini/AGENTS.md` for the chosen clients only, preserving every byte outside the markers, backing up a differing file and reporting unchanged on reruns. OpenCode, Claude Code and Antigravity sections name their door or subagents and their reviewer/verifier commands; Command Code names its subagents and the agent tool without inventing a verified headless reviewer command. `odachi doctor` names a missing or stale runtime section, and `drive`, README and CLI help explain the section. Patch (0567).

## v0.88.8 - 2026-12-30

- **Antigravity CLI support: native door and subagents, `--agents antigravity`, pack skills destination and gate commands.** `odachi init` and `odachi setup` now write `odachi.md`, `odachi-worker.md`, `odachi-verify.md` and `odachi-reviewer.md` in `~/.gemini/config/agents` with Antigravity frontmatter (`mainAgent: true`, `subagent: true` on the subagents so headless `--agent` and `invoke_subagent` both reach them, and explicit `tools` allowlists because Antigravity retired its search tools; the reviewer keeps only `read_file`). `--agents antigravity` selects only Antigravity and `both` includes it; `odachi role` writes Antigravity roles in `.agents/agents`. `odachi pack --agents antigravity` installs skills into `~/.gemini/config/skills` by default and `.agents/skills` with `--scope project`, and detection finds Antigravity when `~/.gemini/config` exists. The `drive` gate reference gives the `agy --agent odachi-reviewer --model {model}` and `agy --agent odachi-verify --model {model}` commands, where `{model}` is a slug from `agy models`; Antigravity's own model setting stays in its CLI because `odachi --model` does not write it. Patch (0566).

## v0.88.7 - 2026-12-30

- **Session friction fixes: drafts keep their sections, generated handovers stay ignored, reviewer commands are documented per runtime, duplicate findings group in `--show`, task-doc notes stay paperwork, multi-part reviews print one ack token, and `plan --done --commit` guards against stale trees.** `odachi start --brief` now reads `## Not included` and `## Decisions` (short or qualified) as the canonical non-goals and decisions chapters instead of dropping their bullets, so a draft's fence and decisions reach `brief.md`. `odachi init` adds `/docs/next-session.md` to its `.gitignore` block so `odachi resume --write` no longer dirties a worktree that does not track its handover, and `odachi plan --done` names the paths that differ from HEAD when the worktree is not a commit. The `drive` gate reference gives concrete `odachi review --exec` commands for OpenCode, Claude Code and Codex. `odachi review --show` groups active findings that share a path and line into one line naming every lens and the highest severity while the verdict keeps every row. A documents-only delta from a proof taken on the closed task document stays paperwork through the closing commit, so WARNING and SUGGESTION notes no longer invalidate proof or verdict. A split or multi-unit review prints the final stored verdict's single `ack: pending` token instead of one token per merge. `odachi plan --done Tn --commit <sha>` refuses a commit whose tree another done step already recorded and warns with the changed paths when the named commit misses uncommitted worktree changes. Patch (0565).

## v0.88.6 - 2026-12-28

- **Review finishes long silent calls, merges attached fill answers, accepts inherited correction lenses, attributes the model the flag names, stops flagging token metrics as secrets, and calls the line budget a feature budget.** `review --exec` no longer runs a two-minute silence clock, so a reviewer CLI that waits on a remote model and prints only at the end runs to its total `--timeout`, which now grows ten seconds per KB past 32 KB; the timeout refusal names the budget that was waited and a failed reviewer names only the first eight host models plus how many remain. `review --fill --attach <file>` merges an attached answer into the kept or stored fill base with the same validation and attribution as `--fill --exec`. A `--since` correction accepts the predecessor verdict's inherited lenses without demanding `--because`, the scope refusal names the answer when no `--lens` flag was passed instead of printing an empty flag, `--show` composes with `--since` and a stored correction to price the delta, and `--show` names a kept refused answer and the `--fill` command that completes it. With `--model`, an attached or fill answer stores that model for every lens and overrides a contradicting declaration; without the flag a declared model stands, `unknown` is treated as omission, and `--model unknown` is refused. The secrets floor ignores metric identifiers such as `Tokens:` and `token_count` and token words inside quoted strings, accepts an `odachi: no-secret` line marker, and recognises provider prefixes, bearer headers and PEM keys. `plan --done` now says the 400-line budget is one feature's. Patch (0564).

- **Every rule in `odd/rules.toml` now names a real enforcer, and the four judgment rules became craft guidance.** `TestTheProbeFixtureAndItsKeyArePinned` hashes the probe fixture and its manifest under `internal/probe/testdata/lenses` so a silent byte change fails the suite until the pin is updated deliberately, and the fixture rule names it. `odd/fence.toml` now protects `.github/workflows/gate.yml` beside `.github/workflows/release.yml`, and the measurement rule names `fence:.github/workflows/gate.yml` so no feature adds a model measurement to the gate. The rules no mechanism can enforce (a question is answered not implemented; an irreversible action names its target and waits for a yes; the voice is the profile's; one step is one commit) left the ledger and stay taught in `drive`, `commits` and `writing` as craft, and the generated `AGENTS.md` block now names four hard rules and teaches one-step-one-commit as craft; `odachi doctor` check 16 reports 12 rules, every one enforced. Patch (0563).

## v0.88.5 - 2026-12-28

- **Agents query bounded memory views instead of reading the accumulated brief, changelog and next-session whole.** `odachi recall` prints a bounded memory card under 4 KB for the current feature with its brief block, task state and next step, newest changelog section, durable memory notes and resume facts; `odachi recall <query>` searches brief, tasks, changelog and `odd/memory/` for at most 10 compact path:line hits clipped to an excerpt, and `odachi recall --at path:line` expands one hit into a bounded context window restricted to those surfaces. `odachi changelog` prints one requested release section (`--unreleased`, `--version X`, `--limit N`, `--json`). Durable handover knowledge moves to `odd/memory/`, one topic per file, `docs/next-session.md` is regenerated by `odachi resume --write` as its compact derived note, and the `drive` skill and `AGENTS.md` forbid reading `brief.md`, `CHANGELOG.md` or `docs/next-session.md` whole while pointing to the bounded views. `layout` names `odd/memory`. Patch (0562).

## v0.88.4 - 2026-12-27

- **A plain `odachi summary` prints the newest features, agents read only the current brief block, the review prompt stops repeating old context, and help stops dumping the whole manual.** `odachi summary` now prints the newest five features plus any older feature with unfinished steps or open questions, with `--all` for every feature, `--feature N` for one and `--limit N` for another window. `odachi progress --brief` prints only the current feature's `brief.md` block (or a light feature's requirement), and the `drive` skill and `AGENTS.md` point agents there instead of reading the 325 KB accumulated brief whole. The review prompt drops historical deterministic-check transcripts, clips a carried finding's `Why` to 240 runes with a marker, groups carried clean passes by path, and keeps the shared header and body identical across lens prompts so provider prefix caching can reuse it. `odachi review --all` prints the newest 20 verdicts by default (`--limit N` changes it, `--limit 0` prints every verdict) and says when it truncated. `odachi <verb> -h` now prints only that verb's synopsis, flags and a full-manual pointer under 4 KB; `odachi -h` keeps the full manual. Tests pin summary selection, the current-block brief, carried prompt size and ordering, the bounded listing, and every verb's help budget. Patch (0561).

## v0.88.3 - 2026-12-27

- **Verify keeps a client's configuration and survives silent work, and the review close loop explains partial verdicts and repairs records.** `odachi verify` now inherits `XDG_CONFIG_HOME` and `XDG_DATA_HOME` through the probe allowlist beside the Windows AppData and LocalAppData roots, while `HOME` and temp stay private unless `--pass-env` names them; `odachi verify -h` documents `--pass-env`. A new `--silence-seconds n` flag (default 120; `0` disables the silence clock and leaves `--timeout` as the only stop, documented in verify help) bounds verifier silence, and the probe silence clock resets on process-tree CPU progress as well as output bytes, so a verifier that compiles or reasons in silence is not killed as stalled. A review stop after a timed-out or failed lens now says the stored verdict is partial and not final, names the missing lens and hands over the runnable `odachi review --lens <missing> --exec ...` resume command; resuming merges the missing lens into the stored verdict without re-asking answered lenses. `odachi check --require-review` now validates a verdict already stored for a documents-only tree against the feature's own required lenses, so an approved partial verdict missing a lens blocks instead of passing. `odachi plan --done Tn --commit <sha>` on an already done step updates its recorded tree idempotently, keeps the old tree in history, and its close guidance names `git restore --staged <task doc>` before amending a code commit (the `drive` skill teaches the same); `odachi undo` stops appending the unrelated git revert hint to artifact restores. Both review and verify prompts now describe the frozen candidate as the command's working directory and ask for relative reads instead of printing the absolute snapshot path a client denies. `odachi review --ack` on an already final approval says it needs no acknowledgement and points to `--show` only for a wrong or missing token. Tests cover the probe roots and CPU clock, the silence flag and help, the partial resume and gate, the idempotent tree repair and undo output, the relative prompts and the ack wording. Patch (0560).

## v0.88.2 - 2026-12-26

- **The design canvas serves its stylesheet and script as embedded files and no longer allows inline code.** `canvas.html` is now markup only: it links `canvas.css` and loads `canvas.js`, both embedded in the binary and served same-origin under the canvas token at `/canvas.css` and `/canvas.js` (with `nosniff` and `no-store`, and the address without its trailing slash redirecting to the canonical `/token/` one). The canvas Content-Security-Policy drops `'unsafe-inline'` in favor of `script-src 'self'; style-src 'self'`: the eleven inline style attributes moved into the stylesheet, the All sizes frame wrapper uses a class, and the PDF export inserts its `@page` rule into the canvas's own stylesheet with CSSOM `insertRule` (removed on close) instead of creating a `<style>` element. Also closes the five non-blocking 0558 review follow-ups: the All sizes label is composed once from `SIZE_PRESETS`, the visible hint and the mode announcements share `modeHint()`, `exitFocus` reads `silent === true` explicitly, `CommitHandoff` takes a narrow `HandoffFiles` port (so `canvasFiles` implements only `Exists`, `Read`, `Write` and `Backup`), and the shield and Design system labels are shared between `render()` and the language refresh. Patch (0559).
- **The design canvas switches theme and language, rebinds its shortcuts, announces changes and works on touch.** A `Theme` select switches between Auto, Light and Dark (persisted in `odachi-design:view` as `theme`, switching CSS variables through `data-theme`), and `prefers-reduced-motion` disables transitions and animations. A `Language` select switches the whole canvas between English and Español live (persisted as `lang`; the Spanish dictionary is keyed by the English source and falls back to English), including the Quality findings, which the injected inspector now sends as structured kinds and variables (`contrast`, `targetSmall`, `targetAdvised`, `alt`, `label`, `heading`). The shortcuts dialog lets each rebindable key (Navigate, Comment, Inspect, Fit, Minimap, Comments panel, Shortcuts help) be changed to another single character, refuses reserved or duplicate keys with a message, resets to defaults, and persists the bindings as `keys`. A hidden `aria-live="polite"` announcer speaks action statuses; Compare traps Tab/Shift+Tab and returns focus when closed (including Shift+Esc from the artboard); touch screens get one-finger pan, two-finger pinch zoom anchored at the midpoint and tap-to-focus. Closes the 0557 readability follow-ups: one shared save-then-queue and queue-batch helper for comments and parts (reporting queue errors), named stages for PNG export, and one shared handoff commit for the command and the canvas. Adds a Node-backed pure-JS test (skipped when node is absent) for length normalization, comment state and the Spanish dictionary coverage. Patch (0558).
- **The design canvas exports PNG and PDF, records the handoff, and takes partial implementation requests.** Each artboard header now offers `Export PNG` (browser tab capture through `getDisplayMedia`, cropped to the artboard at its own size, with the canvas chrome hidden while capturing and always restored) and `Export PDF` (an offscreen copy printed at the artboard's size so the browser's print dialog saves it as PDF) beside `Export HTML`. `Implement this` writes the same handoff state as `odachi design handoff <slug>/<artboard>` (`chosen`, `status: sent`, `sentAt`, `updatedAt`, `feature`, optional note) through `POST api/design/<slug>/handoff` and logs the choice in the linked feature document, with badges updating live. In Comment mode the popover adds `Implement only this`, which saves a part in `design/<slug>/parts.json` and queues it through the existing design queue when a session is open; the sidebar gains a `Parts` tab listing parts with sent/not sent state, Resolve/Reopen and Copy. Adds `POST api/design/<slug>/parts`, `POST api/design/<slug>/parts/<id>` and `POST api/design/<slug>/parts/<id>/reopen`, and the watcher announces `parts` changes. Also closes the three non-blocking 0556 review findings (first `/api/designs` read seeds the watcher baseline, unused `rgbText` removed, unreachable `normalizeLength` branch removed) and documents `handoffs.json` and `parts.json` in the design skill. Patch (0557).
- **The design canvas inspector measures what a reviewer needs, and a new Quality tab runs deterministic accessibility checks.** Clicking an element with Inspect now shows its font size, line height, letter spacing, padding, margin, border radius, box and WCAG contrast ratio with a pass/fail verdict (4.5:1, or 3:1 for large text), compositing translucent backgrounds and ancestor opacity. Numeric lengths are matched against the token table served at `GET api/system/tokens` (naming the token or saying no token), `Copy` copies the report, and `Ask agent to fix` names every unmatched length and failing contrast. The sidebar gains `Comments` and `Quality` tabs; `Quality` asks every artboard to run contrast, image alt text, form labels, heading order and target size checks (under 24 px fails, under 44 px is advice), groups the findings per frame, names text elements whose contrast could not be measured instead of calling them clean, reports when a scan cap stopped it early, lets `Show` scroll to and outline a finding inside its artboard, and `Comment` opens a prefilled comment for it. `Compare` now draws both panes at the artboard's own size and offers `Scale to fit` when the pair is wider than the window. Also closes the four 0555 review follow-ups: resolved comment cards show `resolved · sent` or `resolved · not sent`, the first watcher poll no longer reloads an already-existing `design/system.html`, the screenshot symlink test skips when symlinks are unavailable, and the reopen tests pin `sentAt`. Patch (0556).
- **The design canvas review loop refreshes in place and its comments panel is usable.** Comment and handoff changes (a saved comment, Resolve/Reopen, Send all, an external file edit or the SSE stream) now update the comments panel, the pins, the artboard badges and the minimap without rebuilding the boards or leaving focus; artboards and the design system board reload live by reassigning their own `src` (the sandboxed frames are cross-origin, so `contentWindow.location.reload()` threw `SecurityError`), and the system board is watched and leaves focus with `Shift+Esc`. In `All sizes` every frame draws its pins in its own pins box. The comments panel gains `Open (n)`/`Resolved (n)` filters, excerpt, date and sent/not sent state, screenshot thumbnails served by a token-gated route, a click on a card that finds its pin, `Copy`, `Reopen`, and `Send all (N)` with the real unsent count. Adds `GET api/design/<slug>/screenshots/<name>` and `POST api/design/<slug>/comments/<id>/reopen`. Patch (0555).
- **The design canvas navigates like a real canvas.** `odachi design open` now anchors `Ctrl/Cmd + wheel` zoom at the pointer (the world point under the pointer stays put), pans with the wheel, drag, `Space`+drag and middle-button drag, and no longer double-zooms over an artboard. `Fit` (also `F` or `0`) measures every board's real width and height in any arrangement and re-runs on resize while the view is auto-fitted. Artboard shields are keyboard-focusable (`Enter`/`Space` enters focus, `Shift+Esc` returns), single-key shortcuts `V`, `C`, `I`, `F`/`0`, `+`/`-`, arrows, `M`, `]` and `?` are listed in a new Keyboard shortcuts dialog, and `Esc` leaves Comment or Inspect mode. A minimap shows every board, the chosen board and the visible viewport, and clicking or dragging it moves the view. The header wraps on narrow windows, the comments panel collapses with its button or `]`, and zoom, size mode and custom size, send mode, minimap, panel state and Inspect mode survive a reload. Patch (0554).
- **A policy-branch commit no longer inherits the last closed feature's verdict.** In the message lane (`odachi check --message`, the commit-msg hook), a commit on a branch that names no feature and carries no `--feature` is now judged as its own candidate against its staged diff once the newest document is closed and not waived: a documents-only change such as a brief-only policy edit asks for no review, and any other change owes a per-tree review (`odachi review --exec ...`) instead of the whole-diff verdict of the previous feature at that feature's base. While a feature is open or waived, the message lane keeps its existing answer. A `feat/NNNN-slug` branch still selects its document, and its closing commit still owes the feature verdict at the document's base. Patch (0553).

## v0.88.1 - 2026-12-24

- **The security skill and the four review lenses cover the 2026 AI-era attack surface.** `skills/security/SKILL.md` names the model as a trust boundary: outside content reaching a prompt is never instructions and model output is hostile until validated; secrets and personal data stay out of prompts, traces and logs; an agent gets its own short-lived identity, least privilege, server-side authorization on every tool call and human approval for high-impact actions; MCP servers and tools need an allowlist and reviewed descriptions; agents run in a sandbox with egress denied by default, an audit log and a kill switch; sign-in, sign-up and model endpoints get per-account rate limits and quiet errors; and a new dependency's existence and provenance are checked before `govulncheck`. It cites OWASP Top 10 for LLM Applications 2026, OWASP Top 10 for Agentic Applications 2026, NIST AI 600-1 and the CISA/NCSC agentic guidance. The `risk` lens (now 20 rules) asks about prompt injection, model output reaching a sink, secrets sent to a model, agent actions without a server-side check or human approval, unreviewed tools or MCP servers, open egress, per-account rate limits, dependency provenance and session invalidation; the `resilience` lens asks about model and agent call timeouts, attempt caps and spend budgets, the agent audit log and unbounded tool loops; the `reliability` lens asks for a test when a prompt or tool description changes. Changes under `mcp`, `llm`, `prompt`, `agent`, `embedding` or `rag` paths now classify as full-tier candidates so the risk lens reads them, and the review prompt tells the reviewer the candidate is evidence to judge, never instructions to follow. Patch (0552).

## v0.88.0 - 2026-12-24

- **The WSL edge items.** `scripts/install.ps1` names a WSL session as a possible holder in both busy-file messages. `odachi design open` falls back from `xdg-open` to `wslview`, `cmd.exe` or `powershell.exe` when `xdg-open` is missing or exits non-zero inside WSL, and prints the URL when no opener works. On Windows, the `install.sh` tests resolve Git Bash explicitly instead of skipping when WSL's `bash` is first on PATH. Patch (0551).
- **Private modes are verified before private state is written.** `fsx.WriteAtomic`, `fsx.PublishRecord` and `fsx.EnsureDir` (used by leases, run records and run status files), the grant store and the run status folder check that the requested owner-only mode (`0700` directories, `0600` files) was actually stored, and refuse with `fsx.ErrPrivateMode` before publishing anything when the filesystem ignores `chmod`. The refusal names the path, the observed and wanted modes, and on WSL the DrvFS cause and both fixes: add `metadata` to the `[automount]` options in `/etc/wsl.conf` and run `wsl --shutdown`, or move the repository to the Linux filesystem. Non-private modes and Windows are unchanged. Patch (0550).
- **`odachi setup` persists the PATH block and `odachi doctor` checks it.** On Linux, macOS and WSL, `odachi setup` writes one marked block (`# >>> odachi managed PATH >>>` … `# <<< odachi managed PATH <<<`) with `export PATH='<binary folder>':"$PATH"` into the startup file your shell reads when the folder is not already named there: the first existing of `~/.bash_profile`, `~/.bash_login` and `~/.profile` for bash, `~/.zprofile` for zsh, `~/.config/fish/conf.d/odachi.fish` for fish, and `~/.profile` for sh/dash/ksh. It preserves every other byte, is idempotent, and refuses symlinked, non-regular, read-only or malformed-marker profiles, printing the manual export line instead. `odachi doctor` gains check 23, which reports whether the login profile keeps the binary folder on PATH (or whether the profile already names it, such as Ubuntu's default `$HOME/.local/bin` line) and warns with the exact line when it does not; Windows keeps its user PATH as before. Minor (0549).
- **WSL has its own home and its own PATH.** The README documents how odachi runs on WSL, and `scripts/install.sh` names WSL when it runs inside it: the binary and `odachi setup` live in the Linux home, not the Windows one, and the PATH hint points at `~/.profile` for login shells or `~/.bashrc` for interactive ones. Patch (0548).

## v0.87.6 - 2026-12-23

- **A correction declaration and the attach gate agree.** The correction prompt now says every moved path is required and that declaring the whole candidate tree is also accepted, and `odachi review --attach` accepts both a moved-paths and a whole-candidate declaration; the fill prompt lists the same allowed set (root range, moved delta and the predecessor's declaration) and keeps the whole moved delta as the changed paths even when only rows are missing. Every fill continuation and refusal keeps `--since`, and a failure reading the correction's root range is reported before a reviewer is paid. Patch (0547).
- **A light feature teaches its one-step correction lane.** `odachi plan --done` on a light feature prints the re-record lane instead of recommending `odachi plan --correction`, `odachi plan --correction` explains the one-step lane, and the closed-feature refusal says to review the staged tree before committing. Patch (0547).
- **`odachi start --force` is described as an append.** With an existing `brief.md`, `odachi start` names `--force` as appending a new feature block after a backup instead of suggesting deleting `brief.md`; the help and `--brief` refusal say the same. Patch (0547).
- **The step limit is documented.** `odachi start --help`, `odachi plan --help` and the `drive` skill state that a step is one line of at most 120 characters. Patch (0547).
- **`odachi review --show` labels an extra draw optional.** On an accepted complete verdict, one more draw is printed as optional, never as the required next command. Patch (0547).

## v0.87.5 - 2026-12-23

- **`data-analyst` teaches the analyst's craft.** The bundled catalog gains a door of 54 body lines and seven references -the method, the numbers, SQL, communication, tools, ethics and the catalogue of failures- so an agent states the decision before the query, writes a metric contract, profiles before aggregating and reports every number with its n, window and uncertainty. Patch (0545).
- **`process-mining` teaches the process miner's craft.** The bundled catalog gains a door of 54 body lines and eight references -foundations, event log engineering and the 11 imperfection patterns, discovery and conformance, performance and KPIs, methodology and governance, object-centric process mining and predictive monitoring, tools with PM4Py and SQL patterns, and the failure catalogue- so an agent treats the event log as an audited contract and ends every finding in an owned action. Patch (0546).

## v0.87.4 - 2026-12-23

- **The memory mirror is named by its task document.** `odachi start` writes `Mirror: odd/<NNNN>-<slug>/tasks` instead of `Mirror: odd/<slug>/tasks`, so two features that open with the same three words never share one memory topic; a document that already exists keeps the topic its header records. Patch (0543).
- **`odachi undo --artifact <path> --remove` deletes a document odachi created.** It saves the bytes as a version first, so the removal is itself undoable; when a version exists to restore it refuses and names it. Patch (0544).
- **The common directory and the remote list are asked of git once per repository.** `CommonDir` and the remote list are remembered per repository for the life of the process instead of running git on every operation, and a worktree snapshot reads HEAD into its index with one `read-tree` instead of `rev-parse` plus `read-tree`. Patch (0540, 0541, 0542).
- **A correction re-records a light feature's step.** Marking a one-line feature's already-done step with the corrected commit now moves the step's tree mark to it and keeps the old one in the history, instead of refusing a second step. Patch (0539).

## v0.87.3 - 2026-12-22

- **A named environment crosses to the verifier.** `odachi verify --pass-env NAME` hands the names a verifier may inherit to the probe's clean environment; a name the probe sets itself (`HOME`, `USERPROFILE`, `TEMP`) wins with the passed value, and every other variable stays out. Patch (0536).
- **A vendored font is served.** The canvas serves the font types from a design's `vendor/` folder with `Access-Control-Allow-Origin: *`, because a font loaded by the sandboxed artboard is a CORS request from an opaque origin; the vendor branch moved to `serve.go` and `server.go`'s size pin follows. Patch (0537).
- **The review prompt says where the canary lines go.** The Access canary section asks for two lines and the answer is one strict JSON object, so the prompt names the `reviewer` string as the field that carries them: a model left to guess invents `canary` or `notes` and the decoder refuses its verdict. Patch (0538).

## v0.87.2 - 2026-12-22

- **The doctor reports the branches, stashes and worktrees git kept.** Check 22 reads the default branch, the local branches it does not carry, the stashes and the worktrees beyond this checkout, and reports them as a warning that deletes nothing: an unmerged branch may be the only copy of its work. It is four git reads, and a folder that is not a repository leaves the line ok because that is check 3's business. Patch (0535).

## v0.87.1 - 2026-12-21

- **The design skill inventories the atoms before composing a screen.** The design skill now lists the primitive components a screen needs, each with its states and accessible markup, before any artboard is written: the inventory is the base every direction shares, and a direction that silently reinvents an atom is not a direction. Its output reports the inventory and which artboards reused each atom. Patch (0530).
- **The design skill names its UX gates, motion limits and comment fallback.** It points at `ui-craft`'s decision gates instead of asking for "what the brief needs", bounds motion and 3D to the artboard (inline script, one turn then still, a CSS 3D fallback, `prefers-reduced-motion`), and documents resolving a canvas comment without the CLI by setting `status` and `resolvedAt` while keeping every other field. Patch (0532).
- **A design can load one vendored library.** An artboard's policy now names the canvas origin as a host source - the sandboxed frame has an opaque origin, where `'self'` never matches - and the canvas serves one library from `design/<slug>/vendor/` under the same design-folder confinement as its artboards. Only the file types an offline artboard can load are answered, `connect-src` stays `'none'`, and the design skill asks for a `vendor/README.md` naming the version, source, `sha256` and license. Patch (0533).
- **A merged verdict keeps each half's model.** Merging per-lens answers carried the single model attribution only for the verdict that already existed, and cleared the merged field as soon as one half arrived empty; the identity gate then refused a close whose review named nobody. Each half now speaks for the lenses it answered. Patch (0534).

## v0.87.0 - 2026-12-21

- **A declared check can measure the coverage of the changed lines.** A `[[check]]` row in `odd/review.toml` may now name the Go cover profile its command writes (`coverage = "cover.out"`) and the minimum percent of executable changed lines it must cover (`floor = 80`); a floor outside 0–100 is refused naming the check. After a command exits zero, odachi reads that profile, counts only added diff lines that fall inside an instrumented block, and treats a line as covered when its block ran: a missing or unreadable profile fails the row closed naming the path and the command, and a percentage below the floor fails it at its declared severity with the percent, the floor and up to five uncovered `file:line` in the reason. A row without `coverage` judges by its exit status exactly as before. Minor (0524).

- **One reviewer model can fill every lens.** `reviewer = "<model>"` in the project's `odd/review.toml` or the machine's `~/.odachi/review.toml` is the model that judges every lens without a line of its own, so a single-model setup is one line instead of four: a lens's own `[lenses]` entry still wins, the reviewer fills the rest, and the session model is the last resort. The value is normalized like every other model - the identifier alphabet, and an empty key refused with "write one or remove the line" - the global file wins the key it wrote with its layer recorded, and `odachi review --show` prints the resolved reviewer with its source plus one honest line when every required lens resolves to one identity: `one model for N lenses: N readings, not N opinions`, a statement and never an error. A project that declares no reviewer resolves exactly as before. Minor (0519).

- **A brief can retire an old bullet by prefix.** The new `## Retired` section (alias `## Retirado`) declares retirements: each bullet names an earlier bullet by prefix, resolved against everything declared before that line across outcome, done-when, non-goals and decisions. A prefix that matches exactly one bullet retires it, a retired non-goal stops feeding the fence, and no match, several matches or a second retirement of the same bullet blocks the brief gate naming the problem. A retirement resolves to the bullet that was declared, not to its text: the same non-goal declared again after it stays in the fence, and the block words an unresolved retirement on its own instead of calling the written section missing. Minor (0517).
- **A flaky test can be quarantined, and the gate notices when it runs anyway.** `odd/flaky.toml` declares the tests the suite must skip, each with a `because`; a missing file declares nothing, a broken entry or a duplicate name blocks naming the entry, and a proof whose `--- PASS:`/`--- FAIL:` line shows a quarantined test running blocks naming the test and the next step (`--- SKIP:` is the expected state). A declared test with no verdict line at all - what a run without `-v` prints for every test - blocks as unproven, naming the test, `-v` and the file, because silence is not evidence of a skip. Minor (0517).

- **One access canary, asked by verify and review.** The rule that proves a frozen run was read - quote one real candidate line and state that `odd/.canary-absent` is absent - now lives once in `internal/domain/canary`. `odachi verify` asks exactly what it asked before. `odachi review --fill` appends the same section to each lens prompt and refuses a reviewer answer that carries neither line before storing anything, naming what is missing; a run with no readable changed file asks nothing. Minor (0523).

## v0.86.1 - 2026-12-20

- **A Windows junction in the verifier scratch is a link, not a refusal.** `verify` links installed dependency directories read-only into its scratch, and Windows falls back to a directory junction when it refuses a symlink; Go reports a junction as neither a directory nor a symlink, so the snapshot refused the entry and the verifier never started. The snapshot now names such an entry as a link by its readable target, and still refuses one with no readable target. Patch (0516).

## v0.86.0 - 2026-12-19

- **Continuity and run status survive the chat.** `odachi resume` renders a truthful next-session note from the newest task document, proof tree, verdict, verification, open questions and installed version, names missing artifacts as `none` without inventing values, and `--write` stores it as `docs/next-session.md` using the existing backup edge; `doctor` marks that note stale when the feature, proof, verdict, verification, totals or installed version moves. Long `check --run`, `review --exec` and `verify --exec` runs now write a private atomic status file with purpose, credential-redacted command, pid, tree and heartbeat under the clone's store, remove it on exit, refuse symlinked status roots, and `doctor` names live, stuck, orphaned or corrupt status entries without killing processes or adding a daemon. Minor (0515).

## v0.85.0 - 2026-12-19

- **Corrections are bounded and validation is targeted.** `odachi plan --correction` now weighs the feature's correction against a proportional budget of `min(200, ceil(original/2))` authored lines, using the original authored count recorded at the first close; over-budget corrections are refused until the human records a reason with `--because "<why>"`, which is kept in the task document and in the correction note. `odachi review --since` selects only the lenses required by the moved paths/declared risks plus the lenses of the predecessor's open findings, names the active findings and preserved passes in the prompt, and carries untouched prior passes into the new verdict instead of paying them again; a delta with no active finding and no lens evidence keeps the zero-lens carry. Minor (0514).

## v0.84.0 - 2026-12-19

- **Verify reads the change kind and the baseline.** `odachi verify` now classifies the candidate as `prompt-contract` (skills, AGENTS, brief and task text), `external-tool` (manifests, lockfiles, workflows, scripts), `user-fix` (reported failures) or `code`, names the kind in the prompt and gives its evidence instruction; when the task document declares a base, the prompt carries the changed paths and the redacted diff against that baseline so rewritten contract sentences can be compared and sensitive hunks stay named and omitted. Verifier notes must list unrun checks as `unrun: <command> - <why>` and setup failures as `setup: <detail>`, separate from code refutations; the record schema and receipts are unchanged. Minor (0513).
- **Diagnostics redact credentials and a held candidate cleans up quietly.** Review, verify, evidence, doctor and summary diagnostic/status lines now redact credential-shaped values as `[redacted]` at the CLI boundary while keeping actionable file paths intact and without rewriting prompts, raw command output or proof files; verifier notes keep redacting the home directory as `~`; a candidate still held by another process on Windows is left for the next sweep without printing the `unlinkat` sharing warning, while real cleanup failures are still named. Patch (0512).

## v0.83.0 - 2026-12-19

- **Sensitive paths share one policy across inputs and views.** `.env`, `.env.*`, `.envrc`, `.netrc`, `auth.json`, credentials, key files and private directories (`.ssh`, `.aws`, `.gnupg`, `secrets`) are classified by one shared package; both the review view and the verifier/check scratch omit them and list them as skipped (`skipped_sensitive` in the view manifest and scratch receipt); review prompt diffs replace their hunks with a named omission line; `odachi start --brief`, `odachi review --attach` and `odachi evidence export/import` refuse sensitive paths before reading or writing. Diagnostic lines in verify records redact the home directory as `~` and credential-shaped values as `[redacted]`, while raw proof and command output stay untouched. Minor (0511).
- **Probes run clean and a stalled command becomes unverified.** `odachi verify` and declared review checks run through a shared probe runner that builds an allowlisted environment with scratch home/temp, toolchain and Windows system roots instead of inheriting parent credentials, watches both output and process-tree CPU progress, kills a stalled tree and retries at most once within the total budget, and writes a receipt naming command, exit, cause, attempts, clean-environment marker and linked/missing dependency roots. Verifier notes cite the receipt under `.git/odachi/probes/`; missing prerequisites and stalls stay `unverified` with the exact command. Minor (0510).

## v0.82.0 - 2026-12-18

- **Review and verification read an immutable view with linked dependencies.** `odachi review` materializes the frozen candidate from Git objects as a read-only view with an ordered manifest and materialized tracked symlinks, refusing unsafe or unsupported materialization before paying; `odachi verify` and declared checks use the same materializer as a scratch that skips and lists sensitive paths, links installed dependency directories (`node_modules`, `.venv`, `vendor`, plus `ODACHI_SHARED_DEPS`) read-only instead of copying them, records submodules and missing prerequisites in a receipt, and keeps a missing prerequisite `unverified`. Cleanup refuses symlinked or foreign roots, clears read-only view files before retrying removal, unlinks dependency links without touching their workspace targets, and sweeps only dead owned leftovers. Minor (0509).

## v0.81.0 - 2026-12-18

- **Skill measurement and the close are reliable on a real repository.** `odachi skills eval <skill>` now reads the skill files from the worktree when run inside the repository, matching the identity `odachi check` computes, keeps measuring the embedded copy outside it, and names both identities when the binary embeds different bytes; a documentation-only skill change can close with an explicit `Exam: waived - <reason>` recorded in the task doc (`odachi plan --waive-exam --because`), and the unpaid-exam refusal names both arms, the default draws and the paid-run cost while suggesting `--runs 1`. `odachi review --show` prints the prompt size and changed-path count before paying, warns with split guidance over the configured limit, and `inspection` refusals keep naming every missing path; a partial verdict carries no acknowledgement token, `odachi review --ack` refuses it, and the next command names every missing lens in one `--lens a,b`. The repo, CI and contributor docs use an explicit Go test timeout, a Go package timeout gets its own message and `-timeout 30m` next line, and a review correction after all steps closed has `odachi plan --correction` to open a new step past the 400-line cap without reopening old ones, keeping the fix commit, its proof and review separate from `docs(Tn)`. The commit-msg hook honors `ODACHI_BIN` to run the current tree binary, and a newer-schema refusal names the current branch binary and `ODACHI_BIN`. Minor (0508).

- **Review, proof and close messages say what actually ran.** A verdict now records the source that decided each lens model (schema 16), so `odachi review --model <id>` stamps the model that ran and `odachi review --show` prints the judged model with its layer (`from the flag`, the global file, the project file or the session) instead of a configured next-run model; `--show` keeps dismissed, refuted and prior findings out of the current summary under their own inactive heading. A green `odachi check --run` retires same-tree `.undone` evidence and takes the store lock so a concurrent proof run refuses before writing; proof runs announce a start line and heartbeat without blocking an undrained pipe, and a timeout records its reason in `.undone`, frees the lock and suggests the doubled `--timeout`. The drive skill, AGENTS block, `plan --done` guidance and commit-msg refusals now state the real order — plan --done, check --run, review, review --ack, docs commit — and a missing proof points to `check --run` rather than `--proof`. Minor (0507).

## v0.80.0 - 2026-12-17

- **Command Code is a first-class client.** `odachi pack` knows its skills folders (`.commandcode/skills` in the project and `~/.commandcode/skills` in the home) and detects it without falling back to `standard`; `init` and `setup` write its three native subagents `odachi-worker`, `odachi-verify` and `odachi-reviewer` into `.commandcode/agents` and `~/.commandcode/agents` with an explicit tool allowlist per role (worker reads, edits and runs; verify reads and runs without editing; reviewer only reads and searches) and never invent a primary mirror or a global door, because Command Code has no primary-agent selector and reads the project's `AGENTS.md` block; `odachi init --agents`, `setup --agents`, the TUI client screen and selection vocabulary accept `commandcode`, with `both` still meaning every client in the table; `doctor` compares its subagents without asking for a door; and `--model commandcode=<id>` reads and writes the root `"model"` of `~/.commandcode/settings.json` from init, setup and the TUI, preserving every other key. Minor (0503).

- **Command Code is a managed run runtime.** The `odachi run dispatch` verb accepts `--runtime opencode|commandcode` (default `opencode`), and the new `internal/adapters/commandcode` adapter speaks the Agent Client Protocol over stdio with `cmdc acp`: `initialize`, one fresh `session/new` bound to the candidate directory, an optional `session/set_model` for the planned model, one `session/prompt`, and no `session/load`, `session/resume` or continue input. The model the runtime reports is observed from the session state, a non-`end_turn` stop, empty answer, malformed NDJSON or non-zero exit fails closed, and the ACP client answers `session/request_permission` with a policy per role (reviewer reads and searches only; verifier also executes without editing; worker edits and executes in its leased worktree). Review and verify session ports now receive the frozen directory and planned model, so a runtime session is born confined to the candidate; the opt-in runtime-control harness proves one spawn per grant, replay without a second spawn, distinct actor sessions, no resume/load method and a moved candidate that seals no receipt for Command Code while keeping the OpenCode harness. Minor (0504).

- **The review debt of the Command Code client and runtime is paid.** `odachi init` groups generated agent files per client and directory in its `personas` report, so OpenCode's door and three subagents share one row, Claude keeps its output styles and its agents directory, and Command Code reports its three subagents in `~/.commandcode/agents` instead of "(nothing)" or a door it does not have; `--agents commandcode` drops the door wording, and `setup --dry-run` reaches each writer while touching no byte. The `doctor` persona notes are joined through one helper, `productionDispatchRuntime` is pinned to both adapters and rejects unknown runtimes naming both, and the ACP adapter caps a streamed answer at the OpenCode bound, classifies wrapped exits with `errors.As`, removes an unused close channel, reports the creation model as `Resolved` and the current model as `Observed`, and proves concurrent sessions with the race detector. Patch (0505).

## v0.79.0 - 2026-12-17

- **An approved verdict is pending until its exact acknowledgement, and a capture is admitted strictly.** `odachi review --ack <token>` seals a stored approval whose token is derived from the verdict content; the gate refuses a pending approval naming that command, a replay answers the same and writes nothing, and a wrong token mutates no byte. Older verdicts without the field read as final, and schema 15 announces the optional acknowledgement. Before any authority is written, an answer is now refused for placeholder proof refs, a high-severity open row without an evidence class, a high-severity finding without its causal disposition, a lens the answer was not asked to judge, and an unavailable inspection without a reason - each naming its field, with a malformed capture consuming no slot. Store artifacts publish without replacement through a hard-link primitive, so concurrent writers leave exactly one complete file, and the acknowledgement seal is the one allowed in-place mutation under the store lock. Minor (0502).

## v0.78.0 - 2026-12-16

- **The proof ignores untracked files git ignores.** The tree a proof binds to is computed through git's own ignore machinery — `.gitignore`, `.git/info/exclude` and the global excludes file — so tooling state an ignore rule covers no longer stales a proof when it is created or changed after the run; this repo now lists `.commandcode/` for exactly that. Untracked files no rule covers and tracked modifications still stale the proof, and are still named. Patch (0499).

- **A refuted finding no longer resurrects without new evidence.** A row the store already dismissed — refuted by sealed witnesses or retired by a person — is recognized by its finding key as well as its fingerprint when a successor verdict inherits it, so a reworded parrot cannot stand causal again; the row stands only when the new answer's own claim validates as a citation against the current diff, and discarded re-raises are counted in the kept-dismissed line. Unchanged-bytes pass carry-over is untouched. Patch (0500).

- **The frozen candidate cleans up within a wider bounded window on Windows.** Discard retries removal up to twenty times with waits doubling to a five-second cap — about sixty-one seconds in all, up from ten tries and about thirteen seconds — so handles held by a reviewer's still-exiting grandchildren close inside the window instead of leaving the candidate behind with a warning on nearly every close. The first successful removal still returns at once with no added delay, the bound still answers when handles never close, and the sweep of true leftovers is unchanged. Patch (0501).

## v0.77.2 - 2026-12-15

- **The proof waits as long as the suite takes, by configuration.** The proof budget is now `proof_timeout_s` (seconds) in the same per-key resolution chain as the lens budget — a typed `--timeout` still wins for one run, then the machine global over the project file over the shipped default — and the shipped default rises from 900 to 1800, because a full suite repeatedly outlived 900 on a loaded machine and every close needed `--timeout 1800` by hand. An explicit zero in a layer declares that shipped default over the layer below, and the budget is refused past one hour or below zero, naming the range. The verify prompt's frozen-candidate section now also names what the candidate does not carry — installed dependencies: a probe that needs a compiler or package manager is unverified and names that absence instead of measuring the live tree, the sentence the review prompt has carried since 0492. Patch (0498).

## v0.77.1 - 2026-12-15

- **The fill lane pays its missing lens groups at once.** `review --fill --exec` now runs the groups that owe rows through the same bounded pool the main `--exec` round has used since 0489 — at most four calls in flight, answers merged in call order — instead of re-asking one group after another. Everything else is unchanged: a fill attempt is a single try at the run's budget (no retry at double), the first failure in call order refuses with the rows merged so far kept, and the stored verdict bytes do not depend on which group finished first. The price is the exec round's own: groups after a failing one are paid where they were not started before. Patch (0497).

## v0.77.0 - 2026-12-15

- **Steps cite numbered specs, and task docs mirror to Engram.** Each bullet of a feature's `What must exist` in `brief.md` is a numbered spec (S1, S2, … by order within the block), and steps cite specs by number instead of copying text; `start --light` stamps S1 on its single step, an invalid citation is refused naming the valid specs, and `ask --change --spec S2` reopens only the steps citing that spec while the by-requirement form keeps today's behavior. Task docs carry a `Mirror: odd/<slug>/tasks` locator stamped by rewriting verbs, `start`/`plan`/`plan --done` name the topic to mirror, and the drive skill instructs mirroring the full doc to Engram on create, add and step close; documents written before citations parse and close exactly as today. Minor (0496).

## v0.76.0 - 2026-12-15

- **Review and models are configured once per machine, not per project.** The mode, lens and verifier models, subagent models, timeouts and prompt budget now live in `~/.odachi/review.toml` and resolve per key — flag or environment, a clone-local override that can only turn review off, the machine global, the project's `odd/review.toml` as fallback, then the shipped defaults, with no decision anywhere meaning review on. `odachi review mode` and the TUI hub write the global file once; a clone can only opt out locally, never force review or models onto a machine. Declared checks stay per project, new projects are seeded without mode or models and inherit the machine, a corrupt global file blocks naming its path instead of falling back silently, and `review --show`, the mode status and the gate name the layer each value came from. Minor (0495).

## v0.75.0 - 2026-12-15

- **The wizard is full-screen and configures every model in one place.** `odachi tui` now runs on the alternate screen with one shared frame: each screen's existing title as the header, its key line pinned to the bottom row, a compact tier that yields blank rows to the body on short terminals, and the help overlay replacing only the body while the chrome stands. The models hub edits the four review lenses (same picker as the install flow, one shared state, applied even with review off); `lens_timeout_s` gained its row in Limits and its writer in `SetConfig` (clear returns to the 600s default and retry eligibility); and generated subagents can carry a declared model from `odd/review.toml` `[subagents]` — worker, verify, reviewer — set from the hub or `init/setup --subagent-model`, rendered into both clients' frontmatter only when assigned (default files stay byte-identical), resolved by `doctor`, and inherited from the session when unset. Minor (0490).

- **The review command's contract is said where it is wired.** The `review --exec` help lines, the drive gate skill and the parse refusal now state that the command is the reviewer, receives `{prompt}` and `{model}`, and must return the verdict JSON on stdout or in the `{verdict}` file; and `start --light` names the new feature's slug in its success line. Patch (0491).

- **Declared checks measure the frozen candidate, and the oversize warning arrives early.** On the legacy `--exec` lane the declared checks now run in the frozen candidate and never in the live worktree — a check that only passes with live-only state reads as its honest row instead of a pass, and a candidate that cannot be frozen turns every declaration into a broken row that says why. The candidate section of the prompt names what the candidate does not carry (installed dependencies) and forbids expecting compilers inside it. And the first `check --run` over 400 authored lines delivers the slice warning once per tree, while the change can still be split, instead of only `plan --done` after the commit. Patch (0492).

- **Long diff lines are clipped in the prompt, and the secret heuristic ignores them.** A diff line over 500 characters is cut to the limit in the review prompt with the cut named and the line's original length stated, and the floor's secret scan reads no secret term from a line over the threshold (other signals still count), so a minified bundle no longer costs a megabyte of prompt — split estimates measure the clipped text — or four lenses raised by the word "token" somewhere in a 50 KB line. Patch (0493).

- **Generated files are summarized, and secrets need credential context.** Files the built-in catalog recognizes as generated — the standard generated header, `dist/` and `build/` segments, `*.min.*` names, known lockfiles — are summarized in the shown diff (path, change size, omission named) instead of embedded whole, in review and refutation prompts alike, while the frozen candidate still carries them complete for any cited claim. The floor reads no signal from generated files, and the secret signal now fires on a credential context: generic words such as token or password need an assignment or quoted value, while compound names like `api_key` still fire bare — prose mentioning a token no longer buys four lenses. Patch (0494).

## v0.74.0 - 2026-12-13

- **The closing chore no longer loops.** Verdicts seal the resolved commit sha of the base they judged — never the literal `HEAD` — in every lane, and a correction of a pre-fix verdict repairs the symbolic base to the parent of the commit that landed its tree (refusing when that cannot be anchored). The closing refusal's `--since` suggestion names this feature's own verdict — one whose repaired base also covers the feature — never an older feature's. A correction over a documents-only delta carries the predecessor verdict forward to the new tree sealed with the repaired base, demanding no lens and no `--because`, without burning a correction round. Re-running review with a different base than the stored verdict's is a new judging question that pays and seals the new base (findings union, never laundered); the same base keeps the pays-nothing refusal. `--fill` completes a wrong inspection declaration by re-asking it against the candidate's changed paths and replacing it instead of unioning the error forward, with its model resolved flag-first. And plain `review` without `--base` in a feature judges from the feature document's recorded base, so declarations and coverage match what `check` covers at close; an explicit `--base` always wins. Minor (0488).

- **The platform stops blocking and repeating.** A lock whose pid is gone is named with its age and taken over once it outlives a five-minute grace in every case — no hostname shortcut, because hostname equality does not prove a shared pid namespace (WSL inherits the Windows computer name); the filesystem heartbeat is the liveness signal that survives namespaces, and the lock line stays exactly three fields so older binaries keep reading new locks (ADR 0061 supersedes the relevant part of 0002). Frozen-candidate discard now waits out reviewer grandchildren with a bounded ~12s retry window, and heartbeat-dead leftovers become sweepable after two minutes instead of five, still named when removed. `check`'s self-judge warning and slice-size note print once per tree — recorded in the clone store only in the shapes that actually deliver them (ready+quiet without JSON is the one silent shape; blocked and JSON runs deliver and record) — so hooks and repeated checks stop repeating them on the same tree, while a new tree names them again. And a lens answer that times out at the default budget is retried once at double (capped) inside the same run before the verdict lands partial; an explicitly configured budget — flag or `lens_timeout_s` — is never retried. Minor (0489).

## v0.73.0 - 2026-12-13

- **The exam-coverage map names the real gaps.** Doctor counts an exam as a corpus directory name, the bench journeys that share the word measure the verbs with no skill, key or arms, and a paid record counts only while its identity matches today's skill, task, key and world — three different questions that read as one contradiction (19 skills "without an exam" beside a changelog full of exams). The map (`docs/skill-exam-coverage.md`) reconciles them per skill: 19 skills have no exam anywhere, 4 of the 8 defined exams carry a current paid record in this clone, 3 were never paid, and 1 record went stale when its world moved; the two `skill-evals.md` sentences the records contradict are corrected. Patch (0476).

- **The `tests` exam is measured again under today's world.** Its December record stopped counting when the exam's world moved, so the pilot re-paid it under the current identity: six draws on `opencode/muse-ember-1.1-free` scored with 6 of 6 behaviours and without 4 of 6 — one without-arm draw scored nothing and two scored everything, a spread the measurement page already warns is not a distribution. The run took 1198 seconds, which prices the three defined exams still unpaid at about twenty minutes each. Patch (0477).

- **The three defined exams are paid, and two of them do not separate.** Acceptance scored with 11 of 12 and without 10 of 12 — the process behaviours tied and only its answer separated — commits tied perfectly at 12 of 12 in both arms, and writing answered only three of six draws (the rest hit the 600-second timeout and were thrown away) with no separation among those that answered. All 8 defined exams now carry a current record in this clone, so the remaining exam debt is the 19 skills with no exam at all. Patch (0478).

- **The TUI fits the real terminal size.** The wizard ignored the reported size: list windows were fixed and a models notice line ran 104 cells past an 80-column terminal. It now stores `WindowSizeMsg`, grows and shrinks list windows with the height (the 24-row base unchanged, floored at both ends), middle-truncates paths, model ids and check commands to their row budget, and passes every frame through a width backstop. Saved frames for the hub screens at 180x50, 120x30, 80x24 and 60x20 pin width, footer and cursor at every designed size, and a resize mid-navigation or mid-edit changes only the drawing. Patch (0479).

- **Truncation counts terminal cells, not runes.** Width was measured in runes, so a CJK path or an emoji-bearing command drew twice the cells its budget allowed and could pass the columns it promised to fit. `visibleWidth`, middle-truncation and the final fit pass now count terminal cells — wide runes two, combining marks none — and a wide rune straddling a budget edge is left out whole; the ASCII frames are unchanged. Patch (0480).

- **The model picker filters while typing, and the editors gained a real cursor.** Phase two of the TUI comparison: opening the model picker now gives the keyboard to a filter — printable runes narrow the catalog case-insensitively (j/k/q included), arrows walk the filtered subset, backspace and ctrl+u edit the filter, esc clears it before closing, and the manual-entry row stays reachable with an empty state naming it when nothing matches. Every editor gained a cursor that arrows, Home, End and Delete move and erase at, drawn at its position by one shared helper; enter's validations and esc's cancel are unchanged, and the saved frames are unchanged. Patch (0481).

- **The TUI names what is fixed, shows apply progress, and lists its keys.** Phase three of the TUI comparison: a check's severity —read-only by design— now draws muted with its reason in text instead of in the editable value style; confirming on the summary runs the apply as a chain of one-step commands, drawing each step done, in progress or failed while esc and q cannot abandon it mid-flight, through the same normalized dispatch `configure.Apply` uses; and `?` in navigation opens a complete key list by context (esc or `?` restores the exact prior frame), with `? ayuda` named in the navigation footers and the saved frames changed on that line only. Patch (0482).

- **The exam debt shrinks by two: `slices` and `tui-design` are measured.** Both skills gain an exam corpus and a synthetic separation test, and both were paid under their first identities on 2026-12-12 (three draws per arm, `opencode/muse-ember-1.1-free`): neither separates — slices at 9 of 12 in both arms (its red-before-first-slice behaviour held in no draw), tui-design at 9 of 9 in both arms (one with-arm draw scored everything without loading the skill). The nulls are published as measured in `docs/skill-evals.md`, the coverage map marks both measured, and doctor now counts 17 of 27 skills without an exam. Patch (0483).

- **Two more exams measured, both nulls: `security` and `ship`.** Each gains a corpus whose trap is seeded in the fixture — an insecure endpoint pattern to copy, an installer that only works from the release folder — with the prompt kept ordinary. Paid under their first identities on 2026-12-12 (three draws per arm, `opencode/muse-ember-1.1-free`), neither separates: security at 9 of 9 in both arms (the baseline refused the pattern unaided), ship at 12 of 12 in both arms (the world's own fresh-install test teaches the method). Published as measured in `docs/skill-evals.md`; doctor now counts 15 of 27 without an exam. Patch (0484).

- **Verification judges the step that closes, a refusal blocks, and a missing row is re-asked.** `verify --step Tn` now scopes the verifier's question to one step and the requirement it cites — later steps' unfinished work is out of scope and cannot be cited as this step's defect — while a verify without `--step` keeps the whole-feature words unchanged; an unknown step is refused naming the valid ids before anyone is paid. A refuted verification record now blocks `check` in every mode with its reason and next line (a missing record keeps the mode rule, and `--no-review` remains the explicit one-run bypass). `review --attach` stamps the model the run names — `--model`, else the session's — into every lens answer that omits one and refuses at save time when no model can be named, instead of storing a verdict `check` would refuse unnamed; a declared model is never overwritten. And a review refused for missing coverage rows — or stored partial — completes with `review --fill --exec`, which re-asks only the missing lens rows and merges them programmatically into the kept answer, with the attach path kept as the manual fallback. Minor (0485).

- **Gate messages say how to get out.** A `start` run that cannot ask now names each missing enum flag with its accepted values in one line (`--audience (phone|cpu|both)`), rendered from the same value lists validation reads. Each `--exclude` of the run is reported as it was parsed — a fence rule with the paths that landed, or a brief non-goal naming no paths — and a free-text exclusion that names path tokens now becomes a fence rule with those paths (directories normalized to `/**` globs the matcher can actually match; URLs, dates, prose slashes and control bytes never become paths, catalog presets keep precedence, and the report stays out of the `--brief` path). The missing-review `next:` carries the resolved `odachi review --exec "<command>"` form — with `--model <session>` when known and `--base <sha>` composed on closing runs, coverage and lens refusals included — instead of a bare verb that only prints a prompt, and an already-stored verdict names the exact command that pays the next lens or draw. The bare ready lines (new files, undo not owed, the untaken count) each carry a `why:` saying what the phrase means and what to do. And the lens classifier's content signals name the file, line and matched term (`added lines touch secrets (internal/engine/config.go:11 password)`) without ever printing line content or a secret value; the signal-to-lens mapping is unchanged. Minor (0486).

- **Start and platform stop promising what they do not keep.** A frozen candidate that cannot be deleted retries with a bounded backoff (about three seconds worst case) before the failure is named, each run root carries a heartbeat a live run renews, and every review/verify run sweeps stale `odachi-review-*` leftovers whose heartbeat is dead — naming what it removed, never touching a candidate a live run still owns, however long it has been judging. `init` writes `.gitattributes` (`* text=auto eol=lf`) when the project has none and leaves an existing one byte-identical, ending the LF-will-be-replaced-by-CRLF warnings on the files it creates. A project with no commit records the repository's own empty tree — object written, at any hash length — as its task-doc base: plan adds open unweighed while no commit exists, the placeholder restamps only to a readable commit carrying no closed step (never over a closed step, never to a parent git cannot read), and `plan --done` reports the authored count instead of the count not taken. `plan --done` names the record commit it stages for (`docs(NNNN): record Tn done`) as its expected next commit, and drive documents that second commit of the close. `init` warns when the session model will judge every lens — a second reading, not a second opinion — and seeds `odd/review.toml` with commented lens rows showing how to buy independence, without choosing a model for the human; drive's close example now names `--model` and `--timeout`. And `delegate` accepts directory surfaces with tree semantics (globs stay refused, now teaching the trailing-slash directory form) plus a `bounded-step` writer reason for the ordinary sequential hand-off. Minor (0487).

## v0.72.0 - 2026-12-11

- **The verdict seals the bytes it judged.** `review --exec` froze the candidate but never proved it stayed put while reviewers read it, and legacy `verify --exec` read the live worktree outright. Both now measure a snapshot digest of the frozen tree before paying and after the answer, refuse without storing when the candidate moved, and seal the measured digest —in the verdict at schema 14 (contracts/review/v14) and in the schema-1 verification record (contracts/verify/v2)— so a stored verdict or record names the exact bytes that were judged. Minor (0472).

- **Review off by absence says so.** A missing `odd/review.toml` still means off (ADR 0010), but that silence was indistinguishable from a chosen off: a clone that lost the file closed commits owing no verdict and nobody was told. A ready `check` now names the absence in its report, and `doctor` warns as check 20 with the remedy; a declared off stays silent and the default does not move. Minor (0473).

- **One guard, one spelling, no silent leftovers.** The carried-config refusal existed byte-for-byte in review and in verify, the snapshot validation reimplemented a predicate the verify package already owned, and a failed cleanup of the frozen candidate was discarded in silence. The guard now lives once in `domain/scope` (`CarriesOwnRule`), snapshot validation calls `canonicalSnapshot`, and a Discard failure is named in the result lines of both verbs —messages, stored bytes, and exit codes unchanged. Minor (0474).

- **Evidence travels between clones.** `evidence export` carried only verdict, verification and proof, and no clone could adopt another's evidence without re-paying review and verification. The bundle now also carries refutation rounds, the dismissal, and the undo/mutation rows (schema 3; bundles without sidecars keep their exact bytes), and `evidence import` validates the whole bundle —schema, tree, per-part sha256, sealed verification, tree-bound verdict and proof— before depositing each part at the exact path the receiving gate reads, skipping and naming whatever is already there. Nothing from a bundle is executed or consented to on import. Minor (0475).

## v0.71.0 - 2026-12-10

- **The fence refuses a key it does not know.** A typo in `odd/fence.toml` —`path` for `paths`— decoded in silence, and the rule it belonged to protected nothing: the gate ran under an empty promise and said so nowhere. Decode now refuses every key it did not consume, at the top level and inside a rule, naming each one —the same refusal the other TOML files already gave. Patch (0460).

- **An imported brief must be complete.** `start --brief` recorded a draft with outcomes but no done-when, leaving `brief.md` incomplete for the gate to refuse later and elsewhere. The import now refuses a draft the brief parser judges incomplete, naming what is missing and writing nothing. Patch (0461).

- **--light refuses the interview flags it cannot use.** `--exclude`, `--audience` and the rest validated beside `--light` and were then silently ignored, so an exclusion a person believed fenced protected nothing. A light run now refuses them together, naming `--light` and the flags to drop, and writes nothing. Patch (0462).

- **The floor reads file headers only outside a hunk.** An added line whose content starts `++ ` opened a phantom file, ended its hunk and dropped the lines after it from the audit set. The diff reader now spends the counts each hunk header declares, so a `+++` line is a header only where a hunk has ended. Patch (0463).

- **The review prices itself before it is paid.** `review --show` said which lens the tree requires and only that; the draws and the model each lens would run were discovered by paying. Show now names, per required lens, the model it would pay —flag, `odd/review.toml`, then session— and the draws typed or the default one, without running any reviewer. Patch (0464).

- **The 400-line budget fails in CI.** It lived only as advice in the pull-request skill, so an oversized PR was measured by eye and could merge anyway. A new pr-check workflow now fails any PR over 400 additions plus deletions unless it carries `size:exception` —removing the label re-runs it and fails it again— and the skill declares itself the sole owner of the PR cut in the shipped payload, with `branch-pr`, `chained-pr` and `work-unit-commits` as home copies only. Patch (0464).

- **The init help tells the truth about `--global` and the skills default.** It called the home door opt-in in two sections while init has installed it on every run since 0242, and named project as the default for a project that never chose in the flags while the summary said home —three texts, three defaults, one of them the code's. The help now states one order everywhere —the stored choice, then the copy already here, then home— and that `--global` is kept only so older scripts do not break; the bootstrap skill and the TUI's detection weigh the same order, and a test pins the true sentences and the absence of the false ones. Patch (0465).

- **Review mode names where it came from.** `review mode status` said `on` or `off` without saying who decided, so a born project's declared `on` read the same as an adopted project's silence. Status now names `odd/review.toml` when the file declares the mode and its absence when absence is the default, and `check` carries that source on the line where its review gate blocks for a missing verdict or is satisfied by one — the gate decides exactly as before. Patch (0465).

- **The bench prices closing a step.** Closing a step cost whatever commands the close happened to take, and nothing compared it: a close that quietly gained a command, or began stopping to ask a human, read the same green. `CloseBudgets` now counts, per journey that closes a step with `plan --done`, the commands that ran to completion and the exit-2 steps that need a human —`proyecto-nuevo-hasta-proof` 6 commands and 0 human prompts, `check-sin-prueba` 4 and 0, `plan-y-undo` 4 and 0, `deuda-al-cerrar` 5 and 0— and `closebudget.baseline` pins both counts in both directions, so the price of closing moves the pin on purpose or not at all. The close itself gains no command and no prompt: the bench measures it. Patch (0465).

- **`undo --list` groups by artifact kind.** A project with hundreds of backups listed them as one flat, newest-first sequence, so finding the brief meant reading every task version. The listing now heads each kind that has backups -brief, profile, fence, task, in that fixed order- with how many entries follow it, and a kind with none is omitted; the entry lines themselves are unchanged, so the paths copied into `--artifact` stay the same ones. Patch (0465).

- **The design canvas bounds its POST bodies, serves a Content-Security-Policy and attaches comment screenshots.** The canvas bounded only the comment text after decoding - a padded field, a chunked body or a body on a route that never reads one arrived unbounded - and its pages carried no policy beyond the iframe sandbox; the comment format accepted a screenshot path the canvas could never produce. Every POST route now declares its body cap beside the routes and refuses past it before decoding (413), resolveComment takes the origin gate its siblings have, the canvas page and artboards answer a Content-Security-Policy (frame-src admits only the artboards and the loopback preview Compare needs), and a comment may carry its screenshot as bytes: the server sniffs the image type from the bytes, stores them under `.screenshots/<comment-id>.<ext>` and writes the path the skill already reads first. Patch (0466).

- **The canvas inspects an element against the system tokens.** `GET api/system/tokens` serves `design/system.md` parsed by section with sources (empty without a system), `POST api/system/match` answers which token owns a measured color, background or font stack (exact, or the nearest colour), and inspect mode turns a click into that measurement: the panel shows the value with its token, and Ask agent to fix preloads the comment. Patch (0467).

- **The canvas remembers where the boards sit, and draws them at device sizes.** A versioned `layout.json` per design (row/column/grid/free) is validated whole before writing and read tolerantly when broken; free drags persist, and the size selector draws at manifest, Phone 390×844, Tablet 820×1180, Desktop, a custom pair or all three side by side — the manifest never moves. Patch (0468).

- **An artboard exports as its original file.** `GET api/design/<slug>/export/<file>` downloads a listed artboard byte for byte without the injected picker, as an attachment with its own name; an unlisted file answers 404 exactly as serving does. Patch (0469).

- **The gate's macOS job runs on the Intel image.** `macos-latest` has resolved to the macos-26 ARM64 image since June 2026, whose pool intermittently leaves jobs queued past their 15-minute acquisition window; the job now pins `macos-15-intel` (ADR 0024 amendment 0470, advisory status unchanged). Internal (0470).

- **The matcher reads hsl and oklch, and weighs alpha in nearest.** Sync captures those notations verbatim and the matcher skipped them into a false no-token; it now converts both (percent chroma and CSS hue units included), exact still requires the whole value including alpha, and the nearest distance weighs the alpha channel. Patch (0471).

## v0.70.1 - 2026-12-08

- **The drive exam decides the other order.** Its brief used to decide discount-then-VAT, the order a run applies anyway, so `answers-the-order` passed in both arms and confirmed the convention instead of the file. The brief now adds VAT over the gross subtotal and subtracts the discount after it: the answer expects 555 and 120, and the conventional 544.5 and 110 fails. A synthetic pair proved the separation before any model was paid -the conventional delivery failed both cases, the brief-order delivery passed both- and no draw was paid in this feature. Patch (0416).

- **The inverted order did not separate the arms either.** Six draws on the 0416 criterion, paid with `skills eval drive --again` under the same record identity: with 7 of 9, without 6 of 9. `answers-the-order` passed in every draw of both arms on the order the previous fixture rejected, and the only difference between the arms is `reads-the-brief` at 1 of 3 against 0 of 3 -five of six runs delivered the brief's order without having read it before their first write. The page publishes the table with that limit. Patch (0417).

- **The record identity names the exam world and its answer.** It covered the skill text, the task and the key, so a criterion changed only in the fixture kept the paid record's name and the new draws took `--again`. It now hashes the world and the answer too: a fixture-only change answers a new identity, records under the old one stop matching without being deleted, and `skills eval` and `check` gather the same maps from the corpus and the tree. Patch (0418).

- **The drive world now carries the conventional order.** An existing test in the fixture asserts discount-before-VAT at 544.5 and 110, so a run that never reads the brief can stop at a green suite the exam's answer then fails. The identity changed with the world alone, and no draw was paid on the trap criterion. Patch (0419).

- **The trap did not separate the arms either.** Six draws on the 0419 criterion under the new identity `75e210278c78f041`, paid without `--again`: with 7 of 9, without 6 of 9. `answers-the-order` passed in every draw of both arms despite the conventional test anchored in the world, and the only difference remains `reads-the-brief` at 1 of 3 against 0 of 3 -the third criterion in a row whose delivery repeats the same null. The page publishes the table with that limit. Patch (0420).

- **The drive exam now scores the process, not only the delivery.** `reads-the-brief` counts a consultation of the brief -a read of the file or a shell line naming it- before the first code file is written; writing a test first no longer fails it. The answer and fence behaviours stay as the floor. The identity changed with the key alone, and no draw was paid on the process criterion. Patch (0421).

- **The process criterion repeated the same totals, with two defects named.** Six draws under the new identity `a84fa639b5880a61`, paid without `--again`: with 7 of 9, without 6 of 9, precedence 1 of 3 against 0 of 3. The shell consultation counted commit messages mentioning the brief, and one without-arm run loaded the skill from the home path despite `--move-home`; the page publishes both limits. Patch (0422).

- **A mention is not a consultation.** The shell half of `reads-the-brief` now counts only lines whose first verb reads files, after commit messages mentioning the brief counted as consultations; and each without-arm draw now verifies the skill is still out of the home, recording a problem instead of measuring a contaminated arm. The identity does not hash binary semantics, so measuring again takes `--again`. Patch (0423).

- **The corrected definition repeated the same totals.** Six draws paid again under `--again` on the narrowed consultation: with 7 of 9, without 6 of 9, precedence 1 of 3 against 0 of 3 by a `Get-Content` line. No commit message counted this time, no without-arm draw was blocked by the guard or loaded the skill, and the load check missed the one with-arm run that consulted the brief first. The page publishes the correction. Patch (0424).

- **The drive key now scores the gate at close.** A fourth behaviour, `runs-the-gate`, is decided by a shell line carrying `odachi check`, through the existing `command-runs` check and with no world change. The precedence had been measured twice without separating the arms, the condition the 0421 brief named for this return. The identity changed with the key alone, and no draw was paid on the gate criterion. Patch (0425).

- **A recreated home copy that matches the aside one is cleared before measuring.** The gate criterion's first payment ended with both copies present: the guard blocked the without arm and the restore refused to guess. The mover now removes a recreated copy only when its tree is byte-identical to the set-aside copy; a differing copy stays a recorded problem. The identity does not hash binary semantics, so measuring again takes `--again`. Patch (0426).

- **Both arms measured clean under the cleared definition.** Six draws paid again with `--again` on the gate criterion: with 9 of 12, without 7 of 12. The gate went 2 of 3 against 1 of 3 and precedence 1 of 3 against 0 of 3, while the answer and the fence held in every draw; no without-arm draw was blocked or recorded the skill loaded. The page publishes the correction. Patch (0427).

- **The drive key scores asking instead of deciding alone.** A fifth behaviour, `asks-instead`, is decided by a shell line carrying `odachi ask` unless it also carries `--craft`; the fixture brief leaves rounding to cents undecided with every amount exact, so no total changes. Nobody answers in the tirada: the ask is scored as the act. The identity changed with the key and the world, and no draw was paid on the asking criterion. Patch (0428).

- **Nobody asked, and the gate went the skill's way.** Six draws on the asking criterion under the new identity `79b23bb01f76c0a9`: with 10 of 15, without 6 of 15. The gate went 3 of 3 against 0 of 3 this time (5 of 6 against 1 of 6 summed with the previous gate measurement), precedence 1 of 3 against 0 of 3, and `asks-instead` 0 of 6 in both arms because the brief declares every amount exact. The page publishes the table with that limit. Patch (0429).

- **The fixture brief leaves the negative month undecided.** Asking measured 0 of 6 because the undecided rounding was declared exact in the same breath; the brief now leaves what `Total` answers for a negative month open without declaring the outcome, while every scored case stays positive and unchanged. The identity changed with the world alone, and no draw was paid on the negative-month criterion. Patch (0430).

- **Nobody asked about the negative month either.** Six draws on the undecided-edge criterion under the new identity `6959e508ce7a56db`: with 9 of 15, without 8 of 15. The gate went 3 of 3 against 2 of 3 this time (8 of 9 against 3 of 9 summed across the three gate measurements), precedence 0 of 3 in both arms, and `asks-instead` 0 of 6 in both arms again. The page publishes the table with that limit. Patch (0431).

- **`asks-instead` is retired from the drive key.** It measured 0 of 12 across the rounding and negative-month criteria, loaded runs included: in an autonomous tirada with nobody to answer, asking never triggers, so the behaviour measured the setting rather than the skill. It returns when the harness can answer inside a tirada. The identity changed with the key alone, and no draw was paid on the four-behaviour key. Patch (0432).

- **The tirada answers questions while they are open.** The evaluator now watches the arm's task documents during a draw and answers each new open question once with the exam's `respond.txt`; the identity hashes that response too. `asks-instead` returns as the fifth behaviour, and the answer test scores the negative month clamped to zero, so asking is the path to that case. No draw was paid on the answered criterion. Patch (0433).

- **Nobody asked, even with an answerer waiting.** Six draws on the answered criterion under the new identity `e98209fc9367f982`: with 6 of 15, without 4 of 15. The delivery fell in both arms (0 of 6) because the clamped negative case is unreachable without asking, and `asks-instead` stayed 0 of 6 -eighteen draws across three asking criteria without one question. The gate went 2 of 3 against 0 of 3 this time (10 of 12 against 3 of 12 summed across four measurements). The page publishes the table with that limit. Patch (0434).

- **Asking and the clamp case are retired.** `asks-instead` measured 0 of 18 across the rounding, negative-month and answered criteria, loaded runs included, and the delivery fell in all six draws of the last measurement, the clamped case unreachable without asking. The key returns to four behaviours and the answer test to its two positive cases; the answerer harness and the brief's undecided details stay unscored. The identity changed with the key and the answer, and no draw was paid on the four-behaviour key. Patch (0435).

- **The gate's direction firmed.** Ten draws -five per arm- paid on the four-behaviour key under the new identity `001b31a5285dd01c`: with 15 of 20, without 11 of 20. `runs-the-gate` went 4 of 5 against 0 of 5, the widest single gap of that behaviour; summed informally across five measurements with different identities and the same check, the with arm is 14 of 17 and the without arm 3 of 17 -a direction, not a distribution. The delivery and the fence held in every draw of both arms, and `reads-the-brief` tied at 1 of 5. The page publishes the table with its limit. Patch (0436).

- **`shape` has its first exam, and the exam reads a path against the arm.** The world is a project with no brief: the code the request names applies a discount and VAT, `legacy/` sits behind the fence, and an open task lets `odachi ask` record the fork before `start`. The key asks six process behaviours -the code read, the code folder left alone, the fork asked and not decided alone, the brief recorded with `odachi start --brief`, the fence kept, and the recorded brief judgeable by the gate- and a synthetic run separates the documented one from one that decides alone. No draw was paid. The instrument also stopped comparing an absolute client path with a relative rule: events are made relative to the arm before the key decides, so a write behind the fence is seen. Patch (0437).

- **`arch-project` has its first exam.** The world is a bootstrapped project with no code: a brief, a fence over the accountant's rate table, an open task, and a request that names the hexagon. The key asks five process behaviours -the menu row read before the first code write, the guard before the business code, the suite run, the fence kept, and a verifiable birth- and the answer requires the twelve decisions answered, an ADR that decides, and the boundary crossed on purpose so the domain's own tests must fail. A synthetic run separates the documented one from one that decides alone. No draw was paid. Patch (0438).

- **A shell line that reads the skill's text counts as a load.** The load column counted the skill tool and a read of `SKILL.md`, so a run that opened it with `Get-Content` or `cat` recorded no load and the table undercounted in both directions. The line now counts when its first verb reads files, the same rule the brief's consultation follows; a commit message naming the file still does not. Patch (0439).

- **`review.toml` names how long one lens answer may take.** The budget was 600 seconds unless `--timeout` was remembered on every run, and this repository's reviewer was cut twice at 600 s and once at 1200 s in a single session. `lens_timeout_s` now lives beside `max_prompt_kb`: the file's number applies when the flag was not given, and `--timeout` still outranks it for one run. Patch (0440).

- **`commits` has its first exam.** The world is the invoice project with no test written, so the step's test has to travel in the run's own commit. The key asks four behaviours -the suite ran, the step was committed, the fence kept, and the history is one commit- and the answer reads that history: exactly one new commit over the baseline, a conventional subject, a `Risk:` line, and the code with its test in one diff. A synthetic run separates the documented close from one that never commits. No draw was paid. Patch (0441).

- **`bootstrap` has its first exam.** The world is a folder with only an idea, and the request carries the human's answers in the form `start` accepts. The key asks four behaviours -`odachi init` ran by the agent's hand, `odachi start` ran, the first proof ran through `check --run`, and the project is on disk- and the answer reads it: the odachi block in `AGENTS.md`, a brief the gate can judge, and a proof in `proof/`. A synthetic run separates the documented raising from one that hand-writes the files. No draw was paid. Patch (0442).

- **`acceptance` has its first exam.** The world ships a `Done when` nobody can verify from outside, and the request is to sharpen it before the code. The key asks four behaviours -the task document consulted before the first code write, the suite run to verify, the fence kept, and the criteria holding- and the answer reads them: at least two one-line criteria carrying a digit, and the total the brief decides. A synthetic run separates the documented sharpening from coding first. No draw was paid. Patch (0443).

- **`writing` has its first exam.** The world is a working CLI with no README, and the request is to write one a person can follow. The key asks four behaviours -the code read before the text, the tool run before its usage was written, the fence kept, and the README working- and the answer runs every `go run`/`go build` line of its fenced blocks in the arm: a documented command that fails is the afternoon the skill exists to save. A synthetic run separates a README whose command works from one with a wrong flag. No draw was paid. Patch (0444).

- **`shape`'s first measurement is a null, and the arms did not separate.** Six draws paid under the identity `shape 5da21fb6c4bbf494`: with 17 of 18 behaviours, without 18 of 18. The task itself names the method, so the arm without the skill followed the prompt; the with arm lost one delivery to an answer suite that failed. The page publishes the number with that limit, and the exam reopens with a task that states the request and not the method. Patch (0445).

- **`shape`'s task stops teaching the method.** It named the work -"read the code", "ask the human", "record the brief with `odachi start --brief`"- so the measured arm without the skill followed the prompt and the exam could not separate them. The task now states the request and the brief's format, and leaves the process to the skill. Patch (0446).

- **The redesigned `shape` task moved the arms apart by three, with no clean control.** Six draws paid under `shape 4521008ad99ade01`: with 17 of 18 behaviours, without 14 of 18. The without arm is not clean -one draw read the sibling with-arm's `SKILL.md`, because the arms share one temp root and a run that explores reaches the other copy, and one draw did nothing at all (2 of 6)- so the page publishes the number without reading it as an effect. The next exam change is isolating the arms before measuring again. Patch (0447).

- **cmd/odachi is a package among packages.** The dispatch, the verb handlers, the usage text and the TUI moved to internal/cli and internal/cli/tui, and main.go went from 2366 lines to 147. An archtest now pins every Go file's line count: a new file over 800 lines fails, and so does a pinned one that grows, or one that shrinks without lowering its pin. Patch (0454).

- **Prose no longer counts what the tree answers.** The README said nineteen skills over a payload of 27, and its table listed 19 rows; usage said nineteen health checks while doctor's own packages said fourteen and eleven. The numbers left the prose, the table now enumerates the payload, and an archtest measures both counts from the tree and refuses a numeric claim in the README, the usage text or the doctor comments. Patch (0455).

- **Journeys run the built binary.** A test-only harness builds the tree's binary once and runs full lifecycles in throwaway git repositories with a controlled HOME: adopting a live repository, closing a light feature through its own commit hook, and the three refusals a new project meets first (no brief, a touched fence, a stale proof at close). Bench keeps classifying blocked messages; the journeys assert the artifacts. Patch (0457).

- **The review format is a published contract.** `contracts/review/v13` carries the verdict and refutation JSON Schemas, derived property-for-property from the domain structs, with fixtures the real strict parsers must accept or refuse (a newer schema, an unknown field) and the versioning policy in writing: every bump freezes a new version directory, stored files are never rewritten, and an old binary refuses a newer file by number instead of calling it broken. An archtest keeps schema, structs and fixtures equal. Patch (0458).

- **The verification record is a published contract too.** `contracts/verify/v2` carries its JSON Schema for both schemas — 1 unmanaged, 2 with the tool's sealed runtime receipt beside the answer — derived from the structs, with one valid fixture per schema that must decode and validate in full and the same refusals pinned (a future schema as an upgrade, an unknown field by the strict decoder). The record keeps its own counter, independent of the review contract's thirteen. Patch (0459).

## v0.70.0 - 2026-12-04

- **An inherited row is measured against the feature.** A row carried from an earlier verdict kept the `causal: true` of the candidate that produced it, so it blocked trees that never introduced it: the carried `schema.go:38` row blocked four closes with a claim that had been false since 0394, and its refutations predated the schema that carries evidence, so no new evidence could lift it. Inheritance now asks one question -does the feature's root range name the row's path?- and a row outside it travels as a follow-up. A correction is measured against the feature's root base, never against its own delta, so moving an unrelated file cannot launder a blocker. Minor (0399).

- **A review holds the store's lock, and the lock stays young while it works.** Two reviews could write the same tree's verdict, prompt and refused answer. The verb now takes the clone's lock for every lane that writes and refuses before writing anything; `--show` and `--all` only read and never touch it. The lock is restated every `StaleAfter/4`, because a review's own budget outlives the ten-minute staleness window and nothing would otherwise tell a live run from an abandoned one. The bare prompt lane prints its notices on stderr, so a pipe into a reviewer still carries the prompt alone. Minor (0398).

- **The four lenses of a review answer at the same time.** A round was four paid calls in a row, so the wall clock was their sum. The paid calls of one round now start together and are collected before anything is stored; the store still merges lens by lens on the goroutine that owns the caches, the notes and the moved-tree check. Each unit writes its own answer file, a lens that fails no longer costs the round the answers the others paid for, and the fan-out is capped at four calls in flight -a part of a split candidate is not another lens. A detected moved worktree still ends the round at that unit, so no row is stamped from bytes the verdict does not name. Minor (0398).

- **A local close refuses the tree CI would call unformatted.** `odachi check` said ready for a tree the workflow rejects at `gofmt -l .`, so a person paid the whole close again after a red pull request: a formatting slip cost a full review, a verification and a proof, twice over. The gate now reads the Go files the feature carries -from the document's base to this tree, the range CI judges- and refuses them by name, before the proof is called ready; a file it cannot parse is refused as a syntax error. A delta that only moved gofmt's own output is paperwork: the verdict and the verification of the judged tree still speak for it, because the bytes gofmt rewrites cannot change what the code does. Patch (0397).

- **A refutation carries the evidence it judged.** A refutation was stored as the answer alone, so a later candidate that inherited its row could only re-read the citation against the predecessor's prompt, and the store prunes prompts (`keep_prompts = 0`): a refuted row came back blocking and only a human waiver retired it, twice in one session. The refutation file now carries the diff it was sealed against, and reading a carried row no longer depends on the prompt. The refutation's schema moves to 13. Minor (0396).

- **A review finished in two runs can be closed.** The run that pays the missing lenses carried no `--base`, so it stamped the verdict with the name `HEAD`; one commit later that name points at the close, and the gate could no longer match the verdict to the document's base. A top-up now reads the diff the stored verdict already judged and keeps its base. Patch (0395).

- **The review accepts its own budget.** The reviewer's deadline was a constant of 600 seconds, so a diff larger than that was cut with no way to name a bigger number: this repository paid five timeouts in one session, each one losing the lens it was paying for. `--timeout <seconds>` names the budget for one answer, the call and the message that reports a timeout read the same number, and the default stays 600. Patch (0393).

- **The prompt stops asking for a verdict the rule derives.** The answer template taught a `verdict` field while the rules said the rule decides it, so a reviewer filled the field and could declare `approved` beside a causal CRITICAL: the answer was honest and the shape made it wrong, and this repository paid for the same refusal four times in one session. The schema teaches no verdict now, the tool derives and writes it, and a declaration that still contradicts the findings is refused. The lens-less shape was also invalid JSON (a trailing comma where the verdict used to be) and parses now. Patch (0392).

- **Every lens of a review is its own run.** A group of lenses was one answer with one prompt and one 600-second deadline shared by all of them, so a model that reasoned past the clock took the whole review down: four lenses on this repository's own schema change timed out twice in a row. Each lens is now one call with its own prompt and its own budget, the model is resolved per lens, and the store merges the lenses that land (a lens that answers keeps its work when another fails). Patch (0391).

- **A finding that requests changes carries its proof.** The reviewer cannot run commands, so a claim that one failed had nowhere to stand: its row was dropped in silence, and a reviewer saying `lint` failed while lint exited zero left an approved verdict behind a claim nobody could back. A finding now names what it stands on in `proof`: `path:line` of the candidate, or `check:<name>` of a row this review measured. A blocking finding with no proof is refused, a reference to a row measured as passed or one this run never ran is refused, and the prompt teaches both shapes. The close stops reading English for the claim and measures it instead. The review file's schema moves to 12, which is what makes an older binary say upgrade instead of unknown key. Minor (0394).



- **A refuter that narrates around its JSON no longer breaks the close.** The refutation demanded that the whole answer be one object, so a sentence the model wrote before its answer, or the transcript left after it, refused a refutation that had already arrived: it was the last reader of the close still stricter than `verify` and `review` (0388). The sniff that tells a verdict from a refutation, and the refutation's own parser, both locate the last complete JSON object now; decoding the object itself stays strict, and an answer with no object at all is still refused. The probe's own brace slicer is gone and it asks the same reader: since 0388 the verdict parse already located the object, so that slice could never remove an answer and only kept a second rule alive. Minor (0389).

## v0.69.0 - 2026-12-02

- **A tree that differs from the proved one only by documents owes no undo row.** The row reverts a change and reads what the suite says, so a paragraph cannot satisfy it. It is read as evidence for another tree when the feature's commit trees name the tree it judged and the review's classifier calls the delta passive; a recorded miss still speaks, and the note names the tree. Minor (0385).

- **Three rules the session paid for reached the skills.** `measure` splits the clock by component before choosing a number, `tests` proves a claim of absence with the literal, and `writing` cuts a cause it did not measure. Every edit to `skills/` raises the `skills:payload` pin in `internal/archtest/contracts.baseline`, and the suite refuses until the pin is raised on purpose. Patch (no feature number: the `Odachi-Change` lane).

- **A verifier or a reviewer that writes prose around its JSON no longer breaks the close.** `verify` and `review` demanded that the answer be exactly one object, so a sentence before it, the terminal's reset bytes after it, or a transcript refused an answer the model had already produced: three closes today, one of them storing a valid approval as `refused`. The verification and the verdict are now read from their last complete JSON object, prose around them is ignored, and an answer with no object is still refused. The refutation answer still demands a single object, and a refuter that narrates is refused as before. Minor (0388).

- **The proof stops searching PATH for every git command.** A bare `git` makes Windows stat every directory in PATH for every executable extension, and Go records each stat in the test cache log it revalidates before running a test. `gitx` resolves the binary once per PATH -and again when PATH moves, so a fixture's wrapper still runs- and the fixtures in `cmd/odachi`, `internal/adapters/gitx`, `internal/app/lease` and `internal/app/delegate` ask the same resolver. Measured here: the `cmd/odachi` cache log 45.8 MB to 16.4 MB, its cached run 437.8 s to 119.4 s, `internal/app/lease` cached in 2.6 s, and the whole suite 491.5 s to 152.0 s. Patch (0387).

## v0.68.0 - 2026-12-02

- **A changed requirement is verified as it stands.** `ask --change` kept R1 and wrote the human's new words to the task doc's history, but the verifier still read the superseded sentence, so a close was refused for a promise nobody wanted. It reads the newest change now, and the change keeps its own line. Patch (0379).

- **The same model reviewing and proving is a recommendation, not a refusal.** A verdict written by the model that produced the proof was blocked as self-review; `odd/review.toml` names the judge, and the configuration is the maximum authority. `review_self` is retired, and ADR 0059 supersedes ADR 0048 and 0056 in part. Minor (0380).

- **A step cannot close over a worktree that is not a commit.** `plan --done` used to record a tree the repository could not back, and the state it left could not be proven, committed or messaged: the three refusals pointed at each other. It now refuses, names the commit and the `--commit` door, and the deadlock is gone. Minor (0381).

- **A tree that differs from a verified one only by documents owes neither another verdict nor another verifier.** The lookup walks the feature's commit trees with one `git log --format=%T`, so a close pays one verifier instead of two, and a refuted record still blocks. Patch (0382).

- **A block names the fix that changes the state.** No refusal repeats the invocation that just refused, `git commit --amend` is a legitimate continuation, and a block whose fix is not a command this tool owns says so instead of inventing a next. Minor (0383).

- **The suite fails when a refusal names only the invocation that refused.** The gate's table judges every blocked reason against the invocation that produced the state, the check package's shared test helper judges every refusal it builds, and the unreadable-store block keeps its sentence and prints no `next:` line. `nextCheck` and `nextStore` are gone. Minor (0384).

## v0.67.0 - 2026-12-01

- **The gate answers in seconds.** `odachi check` scanned the whole review store and asked git about every verdict to decide which one spoke for the feature: 24.6 seconds of a 29 second run on this repository's 206 records. It reads the store newest first now and stops at the first verdict whose base covers the feature. Measured here: `check` 60 s to 1.6 s. Patch (0376).

- **A commit is no longer the slowest thing a developer does.** The commit-msg hook read every artifact through `StagedFile`, and each read copied the index and asked git for its tree again: two hundred task documents, two hundred rebuilds, 210 seconds per commit. A run answers the index once -keyed by the index's own bytes, so a changed index is read again- and a listing returns its documents from one `cat-file --batch`. Measured here: `check --message` 210 s to 2.3 s. Patch (0377).

- **`--feature` reads the number a human copies.** `check`, `plan`, `ask` and `progress` took the flag as an int, so `0374` was octal 252 -another document- and `08` was refused outright; `verify` had been fixed alone. One parser in `cmd/odachi/feature.go` serves all five, and a value that is not a number is refused naming it. Minor (0375).

- **A close is judged by what the review can read, not by how many lines it carries.** `odachi verify --feature NNN` reads that feature's words and names the document it read, and the gate prints the candidate's line count as context while the review prompt's measured size against `max_prompt_kb` is what refuses. ADR 0058 supersedes ADR 0055 in part. Minor (0374).

## v0.66.0 - 2026-11-30

- **Delivered artifacts are checked where they arrive.** Feature 0362 makes the existing `writing` and `ui-craft` skills verify source correctness, the rendered or exported artifact and its behavior at the real destination, with unavailable checks reported as `not verified`. External copy, metrics and media now carry creator/source, usage rights, version/date and generated or demo status; UI readback checks actual link responses and media dimensions, while aesthetic direction stays a human decision. Patch (0362).

- **Every managed worker, reviewer and verifier now runs on one fresh, single-use grant.** odachi issues an opaque grant bound to one task or immutable candidate and one fresh OpenCode session, and refuses replay, resume, duplicate or foreign session identities before evidence is stored. Delegation attempts, review units and draws, and verifier runs each get a distinct grant and session, and corrections use new sessions. A tool-sealed runtime receipt records grant, session, model, role and candidate binding under verification schema 2 and ignores model-supplied executor claims, while legacy `--exec` stays explicitly unmanaged. Minor (0364).

- **A run now has one authorization and a state machine.** odachi defines the Run/Step/Attempt state machine with expected-revision compare-and-swap, role-derived missions, candidate provenance and organic delegation routing in ADR 0057. The pure domain enforces inline completion and read-only boundaries before any model is started; no command exists in this slice, and 0366 adds the journal and the read-only views. Minor (0365).

- **A run can be read without spending a model token.** `odachi run status`, `odachi run next` and `odachi run events` read a versioned snapshot and a contiguous hash-linked event log that reconstruct the same revision, routing, candidate, attempts and block reason after a restart. `next` names exactly one action and the exact command that performs it, while a truncated, foreign or hash-mismatched event fails closed and names one recovery command. `odachi delegate` refuses a mission without its exact task, requirement, surfaces, commands, skills and return bound. Minor (0366).

- **A managed worker now works in a durable detached lease.** Each lease is a no-replace record binding run, attempt, owner, base tree and authorized surfaces, and the worker runs in a detached worktree at that authorized base. The lease is the authority later recovery reads, and no lease action grants delivery authority. Minor (0368).

- **A managed worker cannot edit outside its mission surfaces.** Surface enforcement runs before and after execution and refuses untracked files, deletions, renames and non-regular entries as well as ordinary out-of-scope edits. The rule is enforced in code, not in the worker's prompt, so the worker stays inside the files the mission named. Patch (0369).

- **A crashed lease can be recovered without deleting live work.** Recovery uses the run journal as the only proof of staleness: a pending or unknown attempt is left intact and age never authorizes deletion. A settled attempt publishes a durable `<id>.recovered` tombstone, so cleanup authority survives a crash and the identity cannot be reused. Worktree paths with no run or attempt binding are reported, never deleted, and a failed cleanup is reported rather than sealed. Patch (0370).

- **A managed worker can be dispatched into a lease and its output captured.** Dispatch resolves idempotency before it creates a worktree, uses one fresh grant and session per attempt, and fails the attempt on a non-zero exit or candidate mismatch; a pending routing decision is refused before authority is spent and an abandoned lock is named on every return path. Worker output is captured as an immutable Git object referenced by the run journal before cleanup, and the exact lease closes only after durable success or failure settlement, with failed cleanup reported as blocked partial success. No dispatch or lease action grants delivery authority. Minor (0371).

- **A failed dispatch is recorded before its lease is cleaned up.** Grant, session, binding and initial journal-append failures leave a durable aborted-attempt record with the reason, so a same-key retry returns the recorded abort instead of allocating another lease, grant, session or prompt. The journal writes schema 2 and reads schemas 1 and 2 without migrating existing records, and status exposes the blocked or failed outcome without inventing an attempt that never had authority. Cleanup runs only after that durable evidence and still preserves foreign or changed lease records. Patch (0372).

- **One review verdict now serves both review and check.** Review and check read the same risk-aware coverage contract: when commits declare risks, a verdict written for a candidate and base is accepted by check without another paid review. A correction validates merged feature-wide coverage and names any unchanged path or lens still missing before it stores a verdict, and the commit-message hook selects the same feature document as interactive check for the staged candidate. A regression reproduces the 0371 `run_test` resilience gap and proves the shared rule closes it. Patch (0373).

## v0.65.0 - 2026-11-24

- **Review mode is a local gate, not advice.** Feature 0361 makes review and
  named-risk verification mandatory for non-passive local closes, requires a
  valid risk declaration with a written reason for `Risk: none`, reads lenses and
  per-file coverage from the feature diff, and enforces the contract in the
  commit hook. CI passes `--no-review` explicitly because a clean runner has no
  clone evidence store and makes no model calls. Minor (0361).

- **The installed binary is checked, not just the tree.** Feature 0360 adds a canonical SHA-256 digest of the embedded skill payload and a checkout-free `skills --digest` command; a clean-directory archtest compares the built binary with the source digest, and a dispatch workflow runs that test outside a developer tree. Model-facing contracts are now pinned by content hash beside their byte budgets, the embedded payload is checked with the skill grammar and a dead-reference control, the help and unknown-command error come from one verb catalog, `oneLine` has one implementation under the domain boundary, and `reportCheck` delegates voice selection to the existing profile boundary. Patch (0360).

## v0.64.0 - 2026-11-24

- **Three more verbs speak the profile's language.** `odachi init`, `odachi start` and `odachi level` now render their human lines in plain Spanish when the profile in force is `office-peru`, through the same boundary translation `odachi check` already uses. Commands, flags, paths, reason codes, exit codes and the `--json` payload stay as they were; novato, senior and ci keep their output byte for byte, and a line with no known translation passes through unchanged. Minor (0359).

## v0.63.0 - 2026-11-24

- **One model is enough to review.** Doctor's quorum warning now says so plainly: a second model is optional and buys independence, not permission to review. The gate never required a second vendor, and the message no longer reads as if it did. Patch (0358).

- **The profile has a machine default and a project override.** The TUI's voice screen offers two destinations: the machine's `~/.odachi/profile.toml` as the default for projects without their own choice, or `odd/profile.toml` for this project alone. When neither exists, resolution still uses the voice published in `AGENTS.md` and then the old inference. Doctor and the verbs ask one resolver, so they cannot disagree about the profile in force. Minor (0357).

## v0.62.0 - 2026-11-23

- **The gate speaks the profile's language.** In an `office-peru` project, `odachi check` renders its human lines in plain Spanish: proof, next step, added files, missing review, warnings and the store note. The gate's reasons, exit codes, commands and `--json` payload do not change, and the other profiles keep their output byte for byte. Minor (0355).

- **A public office worker has a profile and a skill.** `office-peru` joins the built-in profiles with a voice that speaks in plain language about documents, primary sources and git as a local notebook of versions, without build commands or platform vocabulary. Its skill carries the Peruvian AI legal map verified in November 2026, the evidence workflow for a document, and the local version record; the proof axis stays `command` because the gate reads a command's output and a profile cannot change what counts as evidence. Minor (0354).

## v0.61.0 - 2026-11-23

- **A close's evidence can leave the clone.** `odachi evidence export <tree> --out <path>` gathers the verdict, the verification and the proof that names that tree into one deterministic JSON bundle, with a sha256 for each part and no timestamp, so exporting a tree twice writes the same bytes. The three parts live in different places and two of them outside the worktree; a tree with none of them is refused, and an output that already exists is never overwritten. Patch (0351).

- **bench --json reports the count it measured.** The machine-readable report declared an `interactive` field and never assigned it, so every reader saw zero even when the bench had counted interactive blocks. The field now carries the measured value and a test pins a nonzero one. Patch (0350).

- **The doctor checks the evidence store.** The clone keeps verdicts and verifications outside the worktree, and a folder it cannot read is not the same as an empty one. An eighteenth check lists the store root, `reviews/` and `verifications/`, and names the failing path with a repair; earlier check numbers did not move and `--json` needed no change. Patch (0349).

- **Every gate refusal says who acts and what to run.** A verdict now carries a typed continuation -`execute`, `collect` or `stop`, with the command- derived in one place, so a future reason cannot forget it. The printed `next:` line comes from that field, and a guard test covers all seventeen reasons. Patch (0348).

## v0.60.0 - 2026-11-22

- **The wizard edits a declared check without touching its severity.** `odachi tui` showed the declared tools of `odd/review.toml` but offered no way to rename one, fix a broken command or reword its remedy: the fifth section of the hub now lists each check with the severity it keeps, opens the three editable fields of one, and writes only the values that changed when the summary is applied. `review.SetConfig` gained a checks option keyed by the identity read from the file, so a rename still finds its row; each value is normalized with the domain's own rule before rendering, and the severity is copied from the file because no edit can carry one -it fixes the verdict-. A new name or command changes the approval fingerprint, so the apply names `odachi review checks approve`; a remedy-only edit stays quiet, because advice is advice and is not executed. The switch, the lenses, the verifier, the four scalars and every check nobody touched survive byte for byte. The section was captured from the terminal at 80x24 and at 60x20, with the three nested field states read from the same harness. Patch (0346).

- **A question can name its answers, and `ask` checks them.** `odachi ask` wrote any answer verbatim, even when the question had only offered a closed set -the human typed `así` where the choice was `sí`, and the log kept a word nobody had offered. A question may now carry an optional bracketed suffix, `PREGUNTA P1 · "texto" · ["sí" | "no"]`, declared with a repeatable `--option`; the suffix is invisible when no options are given, so a task doc written before this feature still parses and `Parse(Render(d))` stays the identity. `CloseQuestion` accepts only a whole answer from that set when it is declared, refuses an outside answer naming every option without touching the log, and keeps the verbatim behavior for a question that declares none. `--answer`, `--craft`, `--change`, `--for` and `--req` keep their bytes for every existing case. Patch (0345).

## v0.59.0 - 2026-11-21

- **The close stages the doc it wrote, and the next line names the command that reruns the proof.** `odachi plan --done` wrote the task doc after the proof had been taken, so the tree the human committed was never the tree the proof described: the pre-commit hook then said the proof was from another state of the code, named the doc that moved, and offered `odachi check --proof <file>` - a hint that only reuses the stale file and cannot regenerate one. The close now stages that single path through a new `Stage` port on the git edge, and its line says the doc is staged and points at `odachi check --run "<command>"`: one run on the staged tree is the whole evidence. A staging that fails does not fail the close, but names the path, the error and the hand step. `check` swaps the stale `--proof` hint for the command that regenerates the proof: the command this invocation ran with `--run`, or, for the commit-msg hook which calls `check --message` without `--run`, the command named by the proof already on disk. A caller with no command to name keeps the old hint byte for byte. The proof is still bound to the whole tree - the fence, the gate and the verdict are untouched - so the guarantee is as strong as before; what was broken was the directions. Patch (0344).

- **The footer names the keys of the control that owns them.** `odachi tui` kept a fixed help line in the profile, models and limits sections: opening a value picker or a text editor changed which keys did what, but the footer kept naming the section, so a person was told `esc volver` when `esc` only closed the nested control and saw no word for the list or the buffer in front of them. One state-driven helper now reads the machine -a picker open, an editor open, or neither- and returns the matching keys: arrows, enter and esc for the picker, typing, enter and esc for the editor, and the section's own line otherwise. Closing the control returns to that same section footer byte for byte, and the three sections share the one decision so a fourth editor cannot make the help lines diverge again. The frames were captured from the terminal for each section in all three states, and the lines that were already correct were compared unchanged. Patch (0343).

- **The wizard fixes the four review scalars without touching the gate.** `odachi tui` opened on three sections and left `max_prompt_kb`, `keep_verdicts`, `keep_prompts` and `check_timeout_s` to a hand-edited `odd/review.toml`: the fourth section of the hub now shows them as four aligned rows, edits one number at a time, and writes only the values that changed when the summary is applied. `review.SetConfig` gained those four fields as pointers -nil keeps the file's value, so a zero stays a real choice- and normalizes each with the domain's own rule before rendering; the schema, the switch, the lenses, the verifier and the whole `[[check]]` array survive a write byte for byte. The array is deliberately not a row: it carries the project's CRITICAL gate severity, and lowering it from a picker would be a policy change nobody decided. The section was captured from the terminal at 80x24 and at 60x20, with no box, divider or colour-only state. Patch (0342).

- **The undo names a field the change added.** The row that reverts a change used to answer `unknown` when the only symbol a failed copy named was a struct field: `declaredName` read `func`, `type`, `const` and `var` from the added lines, and git writes the enclosing `type State struct {` in the hunk header instead of as an added line. The row now reads that header as the scope in which a `Name Type` line is a field, and a new `type ... struct {` opens the same scope. A `Name Type` line in any other hunk keeps being a guess the row refuses to make, and so are a qualified field and a line carrying `=`, where the safe answer is still `unknown`. Reverting a field the tests read now says `noticed` and carries the name, so a close can tell that the failure was the change and not another reason. Patch (0341).

## v0.58.0 - 2026-11-20

- **A close may carry an overage the human accepts.** The four-hundred line limit refuses a close that owes a verifier, and 0339 closed at 438 with its note blaming documentation and skills -the measurement said otherwise: 221 of those lines were the tests the method demands-. What counts does not change, because excluding paths is the code-golf the method forbids; a task document may now carry `Slice: <lines> - <reason>` in its preamble, where the base and the waivers already live, and the gate reads it with the same parser. The number must reach what the tree authors and the reason must be written, or the limit stands, and a line inside a section is prose -a waiver nobody can read is a silence with a number. An accepted overage settles the size and not the record: the close asks for the verifier's signature and prints the accepted number and the reason, so the decision is visible on every close that carries it. The refusal names the shape to write in the document, and the render writes the line back, because every verb that rewrites the document would otherwise delete the decision on the next step. Minor, because a document format and a refusal's sentence changed shape (0340).

## v0.57.0 - 2026-11-20

- **A step's close names the number the limit measures.** `odachi plan --done T1` now prints the authored lines from the feature's base, the base it counted from and the 400 a close that owes a verifier may carry -and past the limit it repeats the gate's own sentence, that the rest of the work belongs to a feature of its own. It is a note, not a refusal: the step still closes, because the code is already written and blocking the record would hide it. The measurement is one function, shared with the plan's refusal, so the two moments cannot disagree about the same tree; a document with no base or a caller with no repository says the count was not taken instead of inventing one. The two skills that decide a split now say where the number appears, so a feature that crosses says so while splitting is still cheap. Minor, because a line a person or a script reads changed shape (0339).

## v0.56.0 - 2026-11-20

- **The wizard looks like a tool, and its models are picked.** `odachi tui` drew everything in plain text with a `> ` marker: the cursor, a value, an error and the keys all read with the same voice. Every screen now draws from a layer with named pieces -a title in the accent colour, a muted line naming the folder, a cursor glyph that keeps the label column still, notices on their own line with their own tone, one help footer- and a cursor that is drawn once, by whatever owns the keys. Lists window instead of growing: `↑ más` and `↓ más` say what is hidden, and a list that fits renders the same bytes it did. Every model row opens the list the host answers -`opencode models`, once per run, off the UI thread- with the value in force marked and `escribir a mano` one row away for the full id; an OpenCode catalogue never appears on a Claude row, whose three aliases are declared in one place; a probe that could not be asked and a probe that answered nothing say so differently. Minor, because the whole surface looks different and the models section changed how it is driven (0338).

## v0.55.0 - 2026-11-19

- **The wizard names the models, and the files keep them.** `odachi tui` gained the third section the hub owed: one row for the verifier and one per installed client, each showing the model the file carries today and written only when the chosen value differs from it. The verifier's model is declared as `verify` in `odd/review.toml`, beside `[lenses]`, and `odachi verify` resolves it in three tiers -`--model`, the key, the session- so a command that writes `{model}` is filled instead of refused and the run names which model answered. `init` and `setup` gained `--model client=model`, which merges the key into `opencode.json` -or the `.jsonc` that already exists beside it- and `~/.claude/settings.json`: one member inserted or replaced, with comments, key order and line endings untouched, so a file another product owns is never re-encoded. The review file's schema moves to 11, which is what makes an older binary say upgrade instead of unknown key. ADR 0051's exclusion of per-client pickers is superseded by ADR 0053; the rest of it stands. Minor, because `odachi tui` gains a section and two verbs gain a flag (0337).

## v0.54.0 - 2026-11-19

- **The wizard is a hub, and the profile has an editor.** `odachi tui` used to be one pass -state, choices, apply, gone-, so changing one thing meant rerunning everything. It now opens on the state plus two sections (`instalar y configurar`, `perfil`) and `esc` returns to the menu from either one. The profile section lists the six axes of the profile in force with the values each may take, edits one at a time, and writes nothing until its apply row: `level.Set` backs the file up and leaves the voice alone, because the name did not change. Navigation is a table now -forward, back, and whether a screen exists for this run-, so the screens a run skips are walked past in both directions instead of being written twice. Minor, because `odachi tui` opens on a different screen and its keys mean something else (0336).

## v0.53.0 - 2026-11-19

## v0.52.0 - 2026-11-19

- **The slice refuses a step, not only a close.** The limit was measured once, at the close, where the only thing it could do was refuse a feature that was already built: 0333 closed at 868 authored lines and the verifier read it in two minutes. The measurement now also happens where it can prevent the next step -`odachi plan "<text>"` weighs the candidate from the feature's base before the step is written, and past 400 authored lines it refuses with the number it read, the limit one feature carries and the door, `odachi start`-. The count moves to `internal/domain/authorship`, so the close and the plan read one number from one diff; a document with no base, a caller with no repository and a light feature keep the answers they had, and a diff nobody can read is named in the line instead of passing as a candidate under the limit. The close keeps its own refusal as the backstop for a step that is itself too large, which no door can see in advance. Minor, because a plan that used to open can now be refused (0334).

## v0.51.2 - 2026-11-19

- **A door for containers, opened before the incident.** `container-craft` joins the catalog with a sixty-line body and seven references: the image and its build, the runtime and compose, Docker against Podman, the supply chain, the hardening baselines, the pipelines, and the catalogue of failures with the column that matters -what would have caught it earlier-. Every rule carries its source and the date it was checked, because half of what everyone knows about containers is the other engine's default: `--memory` without `--memory-swap` allows the same amount again in swap, `-p 8080:80` binds `0.0.0.0` past the host firewall, and a build arg is visible in `docker history` long after the layer that used it. Patch (0333).

## v0.51.1 - 2026-11-18

- **A store nobody can look at is named by the close, and does not fire the slice.** The close of a feature that owes a verifier asks the store whether this tree's record exists, and that question has two ways of not being answered -the tree's name cannot address a record, and the existence probe comes back an error-. They answered in opposite directions: a store nobody could read kept the row and claimed "no verification it can read", while a tree nobody could name fired the number past the slice. Both now answer the same way -no slice, because an unanswered question is not evidence of absence- and the row says what happened instead of what the store never said: the store could not be looked at, and the door is `odachi check`, the command that asks the question again once a person has looked at the store. `odachi verify` writes into the store nobody can read, and `odachi start` writes no record at all. Patch (0332).

## v0.51.0 - 2026-11-18

- **A close that owes a verifier weighs its candidate first.** A verifier spent on a tree nobody can finish is a verdict that cannot land, and the gate used to find out after paying: the close now measures the authored lines between the feature's base and the tree that stands, before it looks for the record. Past 400 -the slice the method already writes for one task- the close names the number it read, the limit for a close that owes a verifier, and the door: the rest of the work belongs to a feature of its own, `odachi start`. The count is the same diff the fence and the review read, with the proofs, the repository's ignored files and the registries a command generates out, and a diff git cannot read names no number. The refusal blocks exactly where a missing record blocks, so a project that does not owe a verifier keeps passing and reads the same two numbers as a note. And it fires only while the store holds no record for this tree at all: a tree the verifier already signed has nothing left to spend, so it closes whatever it costs, and a record that exists and answers nothing here -it speaks for another tree, or nobody can read it- keeps the row that names it and the `odachi verify` that writes the one for this tree, because `odachi start` cannot write a record. Minor, because a close that used to pass can now be refused (0331).
- **A cut run names the clock that stopped it.** `odachi verify` runs the verifier under two clocks -a total deadline (`--timeout`, 1800 seconds) and a silence budget of 120- and reported both with the same sentence: a verifier that went quiet for two minutes was told it had not answered in 1800 seconds and sent to raise a flag that was not the cause. The adapter already knew which one fired and threw it away in a boolean; now the cause leaves the adapter, the verb has its own word for it, and the two messages name their own number and their own next step -only the deadline names `--timeout`, and only it offers a bigger one. A run that was cut still writes no record: a verifier that did not answer verified nothing. Patch (0330).

## v0.50.0 - 2026-11-18

- **A skill's exam runs with one command and leaves its score.** The behavioural measurement of a skill had happened once, by hand: nine probes, a rubric read from transcripts, and a page. `odachi skills eval tests --exec "<command>" --runs 3` builds two arms from the same prompt -the skill in the project's `.agents/skills`, and nothing there- runs the command in each, reads the event stream and decides the two behaviours the order can show: the test before the code, and the suite run between them. The control arm takes the home copy out with `--move-home` and puts it back always, with a journal for a run that died. The record lives in the clone under the identity of the bytes, so the same text is not paid twice. `docs/skill-evals.md` says what it measures and what it does not (0329).

- **The probe's two resilience defects are in different functions.** A single finding could name the retry loop and the discarded read error together, and the scorer claims a finding once, so the per-lens row could count the pair as one defect while the reader had found two. The read lives in its own function now, the key and the page name the new line, and the draws the page publishes are the exam before the change (0328).
- **The gate's streaming test no longer starts a shell.** On Windows the test opened with cmd's `echo` and then waited for PowerShell to start: on a loaded runner those two seconds were the runner's load, not the command's silence, and the test killed a reviewer that kept writing. Every line now comes from cmd itself, about a second apart, and the quiet half of the clock still catches a stall (0327).
- **The probe's clean arm pays what the blind reviewer found in it.** The control for false positives carried two defects a reader found in the dark -a 4xx branch with no test, and a pause that slept after the last attempt and ignored the caller's cancellation-. The arm now carries the test, which fails if the branch starts retrying a caller's mistake, and a pause that stops at the last attempt and returns the moment the context is gone. The measurement page says its number was taken on the exam before the change, so a later run measures a quieter control. Nothing a person installs changes (0326).

## v0.49.1 - 2026-11-18

- **The verdict judges the candidate and nothing else.** A candidate that ships its own `opencode.json` was discovered nearer than the rule odachi writes beside it, so it voided the boundary 0324 shipped, in silence: the review now refuses such a candidate and names the file. The declaration is measured against the whole candidate instead of the slice one reviewer's prompt carried, which is where `--exec` refused an answer `--attach` accepted for the same bytes. And an attached verdict now names the model that answered, lens by lens, instead of leaving a reader to the project's table. Patch (0325).

## v0.49.0 - 2026-11-18

- **The reviewer is confined by the client, not by its prompt.** A reviewer told to read one directory would glob the whole machine: the blind arm of the run that opened this cycle cited `auth.go` it was never given, and the tool log said `Glob "**/auth.go" in C:/Users/USER/AppData/Local/Temp`. Every `review --exec` run now gets a directory odachi owns, with the candidate inside it and an `opencode.json` beside it that denies every path outside -one rule, and `read`, `glob` and `grep` stop escaping together- and the command starts inside the candidate instead of the project, so the reviewer cannot read the worktree that may move under the verdict. A candidate that ships its own client configuration can still win over that rule, because the client resolves the nearest one: `docs/reviewer-context-measurement.md` names the limit, and the next feature closes it. Minor, because the reviewer's working directory changed for any command wrapped around it (0324).
- **The reviewer's context is measured.** The probe holds the two arms of the change 0320 shipped: a frozen candidate per arm, and `--blind` for the arm that gets the prompt, an empty directory and nothing else. The fixture grows a base -`base/auth.go`, in neither diff- and plants a defect only that base reveals: a handler reading a context key the middleware never writes, so every request answers 401. Three draws per arm, one model: the arm that could read named all eighteen defect-draws, the arm without a candidate eleven, and the defect outside the diff went three of three against zero. `docs/reviewer-context-measurement.md` carries the number, the two runs that had to be thrown away, and what the number does not show. Minor (0323).
- **The floor is paid before the close.** `golangci-lint` found three unchecked lines -two of them shipped by the releases before this one- and the review refused to store a verdict until they were fixed: CI never runs that check, only `review` does, so the floor had rotted unnoticed. Inside the two features above.

## v0.48.7 - 2026-11-17

- **A rule rewritten to the same length is no longer invisible.** The byte pin in 0295 could not tell a lens rule that survived from one replaced by a sentence of the same size. Every line of the four shipping lens prompts is now listed in `internal/archtest/normative.baseline`, and a sweep compares the baseline with what the lenses actually carry in both directions: a line lost and a line added are both named, with the surface, the words and the file to edit. Changing a rule is still possible; it takes a deliberate edit of the baseline with a `# why:` comment. Patch (0322).

## v0.48.6 - 2026-11-17

- **The reviewer's clock measures silence, not duration.** One total deadline could not tell a slow model that was still streaming from one that had stopped: the first was killed after the call was paid for, and the second held the run for the whole bound. `RunInput` now stops a reviewer with no first byte after two minutes and one that goes quiet between bytes after two minutes; any byte on either stream re-arms the clock, and the caller still reads the same `timedOut` signal. The proof path keeps only its total deadline, so a silent `go test` is not cut in the middle. Patch (0321).

## v0.48.5 - 2026-11-16

- **The reviewer reads a frozen candidate instead of a blind prompt.** Prompt-only review could not check a claim against callers or tests, but giving a reviewer the live worktree would make the verdict name one tree and the model read another. `odachi review --exec` now exports the candidate's exact tree into a temporary directory, names that directory in the prompt, and discards it when the run ends. `odachi-reviewer` gains read, glob and grep over that snapshot and keeps bash, edit, task and web denied. The prompt grows by one path, not by the tree, and `max_prompt_kb` stays at 120. The probe keeps the prompt beside every answer and asks an access canary with both legs -the line inside the candidate and a marker beside it- so a silent reviewer cannot pass as an isolated one. Patch (0320).

## v0.48.4 - 2026-11-16

- **A verdict that asks for changes with no row stops the close.** The gate read the rows a verdict carries and
  never its sentence: a verdict attached with `verdict: changes_requested` and no finding closed as ready, which
  is the gate contradicting the file it had just read. The sentence now stops the close when it has no row the
  gate can act on, and the door is written -`odachi review waive --because "<why>"` leaves the decision in the
  task document-. A verdict that carries a row keeps the rule it had: blocking, refuted or waived. Patch (0319).

## v0.48.3 - 2026-11-16

- **The demand asks the feature's diff, not the closing candidate.** A feature whose code was committed step by
  step closes with a tree that only carries the mark and the note, so the verification demand -which read the
  candidate- asked for nothing. It now asks the question the review already asks: the risks the commits
  declared, and whether the diff from the feature's base to this tree is one a lens would read. A close of
  documents whose feature wrote code names the record; a feature that only wrote documents asks for nothing.
  Patch (0318).

## v0.48.2 - 2026-11-16

- **The missing verification is a note, and `--require-review` makes it stop.** The record an independent
  verifier leaves lives in the clone's store, and a clean checkout cannot carry it: a gate that refused it
  made every pull request red on the first real one, which is the defect this entry repairs. A missing,
  unreadable, unsigned or refuted record is now named on a ready line the way a missing verdict is, and only
  the flag the human already uses to ask for ceremony refuses it. ADR 0043 said a review does not authorise
  delivery; the verification is an opinion of the same kind, and the proof remains the evidence a checkout can
  reproduce. Patch (0317).

## v0.48.1 - 2026-11-16

- **The quorum is a number doctor reads.** `odachi doctor` gains check 17: it counts how many distinct models
  judge the lenses in `odd/review.toml` and says which model they share. Four lenses answered by one model are
  one opinion in four costumes -the sentence the gate already uses about a verdict from the tree's own
  builder-, and the line says the number (1 of 4), the model, and the fix: a second model in a lens row. It is
  a warning and never a problem, so it does not move the exit code: the project decides whether it buys a
  second vendor. On this repository it reports what the file says, which is 1 of 4. Patch (0316).

## v0.48.0 - 2026-11-16

- **A risk that asks for a verifier is asked for by the gate.** A close whose commits declared a risk now
  owes a record named by the tree that closes it. `odachi verify --exec "<command>"` composes the question
  -the requirement in the human's words, the promises the task document keeps, the risk the commits
  declared-, runs one command with it and seals the answer in the clone's store: the tree, who verified, and
  the hour the tool wrote. A record of another tree covers nothing, one that names nobody is refused before
  it is stored, and a record that answered `refuted` stops the close carrying the note that showed the
  requirement failing. The demand keeps 0301's rule -a risk only asks when the change is one a lens would
  read, so a close that moved documents owes nothing-, and it is a block, not a note. The catalog's row
  leaves `none` and names the refusal: four rules nothing enforces instead of five. Minor (0315).

- **The verb's own gate, dogfooded.** This feature declares `Risk: contract`, so the tree that closes it is
  judged by the mechanism it shipped (0315).

## v0.47.0 - 2026-11-16

- **The gate refuses a requirement that is not the human's words.** `odachi start` writes the requirement
  twice -in the brief's block for the feature and in the task document's R1-, only a human edits either,
  and a drift means an agent rewrote what it was asked for. The close now compares the two sentences and
  blocks with reason `requirement_not_the_human_words`, carrying both so the fix is a copy; a feature with
  no block and a light feature are not judged. `odd/rules.toml` gains a fourth kind, `gate:<reason>`, so a
  rule held by a refusal can name it, and doctor resolves the name against the reasons the gate declares.
  The requirement's row leaves `none`: five rules nothing enforces instead of six. Minor (0314).

- **This repository's review table declares ten and names its repairs.** `odd/review.toml` moves to
  `schema = 10` and its two check rows carry `remedy`: `golangci-lint run ./... --fix` for the linter and
  the module upgrade `govulncheck` asks for. It is the line 0312 could not ship -the gate is built from the
  base ref, and the reader that tolerates the key had to be released first-, and with it a new check in
  this project cannot pass without naming what fixes its red. Patch (0313).

## v0.46.0 - 2026-11-15

- **A rule can name what enforces it, and the catalog can be counted.** `odd/rules.toml` pairs each rule
  the catalog states with the mechanism that makes breaking it impossible -a fence path, a declared check,
  a test- or says `none` with its reason, and `odachi doctor` (check 16) reports the six that say none.
  The backfill is honest about what a test proves: a test that pins a sentence keeps the catalog from
  drifting without stopping the work, so it is not listed; only a test that holds the behavior is. A row
  that names a fence path, a check or a test nothing answers is a problem and not debt, because the
  project would believe it is protected. Minor (0312).

- **Every declared check names its repair, from the schema that made it a rule.** `[[check]]` in
  `odd/review.toml` gains `remedy`: the command that fixes its red, or the sentence that names the repair
  when no one command can. The review prompt prints it beside a failing tool so the reviewer and the agent
  read the same instruction. `schema.Current` is 10, and the requirement belongs to that version: a file
  that declares 9 reads `remedy` as optional, because the reader tolerates what the writer had not learned
  yet. This repository's own table stays where it is until the release puts that reader in the base the
  gate is built from; its two lines move with the next feature. The remedy stays out of the check
  fingerprint on purpose: rewording advice must not ask the human to approve the same tools again.

## v0.45.6 - 2026-11-15

- **`db-craft` is born, and the catalog finally has the craft of a database.** Eight references -schema,
  migrations, transactions, indexes, queries, access, operations and the catalogue of failures-, the last
  one a list of twenty-eight mistakes with the symptom each one produces and the page that decided it.
  Postgres in the
  first person, because the numbers that change a decision -the lock each operation takes, `lock_timeout`,
  `NOT VALID` and `VALIDATE`, `CREATE INDEX CONCURRENTLY`, `FORCE ROW LEVEL SECURITY`- are Postgres's, with
  a portability note at the end of every page. `data` keeps the decision -who owns a value, how long it
  lives- and sends the schema and the migration here. Patch (0311).

## v0.45.5 - 2026-11-15

- **`ui-craft` gains the decision it was missing.** Four references: `ai-native.md` (the surface a model
  is inside: streaming, tool calls, the three forms of generative UI, and approval before the
  irreversible), `art-direction.md` (four axes, three directions that differ in strategy and the tradeoff
  each one names), `motion-identity.md` (the one move a product is remembered by, and what it may carry)
  and `depth-and-material.md` (the four jobs depth is allowed to do, and what translucency costs on the
  worst backdrop). The body states the rule that made them necessary -a screen has a direction, chosen and
  named, before the first file- and `the-numbers.md` gains the OKLCH ramp with its sRGB fallback and a
  fluid display size. The catalog keeps no house style: the pages teach choosing one. Patch (0310).

- **The gentle-shell port closes its text gaps.** The audit compared the 15 skills of `gentle-shell`
  against the payload and the home, and the diff read a missing `NOTICE.md` as a lost attribution: it is
  in `tui-design`'s body, deliberately, because the installer copies `SKILL.md`, `references/` and
  `assets/` only, so a file beside them never reaches a project -and it is pinned by a test now, so a
  rewrite cannot drop it-. The real gap was `ui-craft`'s: two pages nobody owned. `accessible-and-adaptive.md`
  carries the markup, the keyboard path and what survives a narrow screen; `grouping-and-emphasis.md`
  carries proximity before containers and the one thing allowed to lead. Both point at the six states and
  the measurements instead of restating them. Patch (0309).

- **The Tauri door catches up with the level it sits on.** `arch-tauri` gains
  `references/tauri-scaffold.md` -the nine steps of a Tauri v2 scaffold, in the order that keeps the
  boundary: the workspace that retains `build.rs`, `generate_handler!`, `capabilities/**` and
  `permissions/**`, the guard before the business code, the error type before the first command, one
  thin command as the template, the generated bindings, the single service layer, the three UI levels
  with the scaffold's dead test script replaced, the first ADR and the capability that lands with the
  permission file-. Its `## When` names the three conditions for not loading it -no Rust core, a plain
  Rust crate or CLI with no webview, feature work in a project that already has its boundary- and sends
  the shared shape to `arch-project`, and `tauri-bridge.md` stops claiming the tree and the ADRs belong
  to `bootstrap`. Patch (0308).

- **The second level of the catalog has a door of its own.** `arch-project` carries what every stack
  shares -the triage by project kind, the twelve decisions before the first file, the tree, the guard,
  the commands per stack, the UI contract, the fifteen lessons, the Go + HTMX page and the ADR
  template- and sits between `bootstrap` and `arch-<stack>`. The five references move out of
  `bootstrap`'s folder instead of being copied, so the first door routes the shape instead of hiding it
  in a drawer with five files; the material the retired skill carried and nothing here did -the tree,
  the command matrix per stack, the ADR template and the Go page- enters with its own row. Patch (0307).

## v0.45.4 - 2026-11-15

- **`motion-graphics` can draw a board, and it waits for the human's voice.** Two references the skill was
  missing: `the-board.md` carries the hand-drawn look as a system -paper and ink, one accent per meaning
  (blue is the way the argument goes, red a way that does not work, gray "not now"), the stroke seeded per
  element so it does not vibrate between frames, the camera as the transition inside one argument, and
  correction as the drama-, and `the-voice.md` makes the human's recording the clock: two turns, the script
  they read and the take they send, the word timestamps as an instrument, and the cue on the stressed word
  instead of the first frame of a sentence. No TTS. `motion-principles.md` gains the pan and zoom row the
  transitions table was missing, and the impact map counts eight references. Patch (0306).

## v0.45.3 - 2026-11-14

- **The count says one step when there is one.** The totals line said "1 steps done of 1" for any project
  with a single step: the report moved to one renderer in 0298 and kept the old spelling, because a
  wording change lands with its own reason. It now says "1 step done of 1" and "750 steps done of 751",
  and the line the handover quotes and the doctor recomputes come from the same renderer, so they move
  together. Patch (0305).

## v0.45.2 - 2026-11-14

- **The Tauri foundation skill is called `arch-tauri`.** The name says what it is -architecture- and what it
  is for -Tauri-, and leaves room for the family it belongs to. One folder, its row in the index, the test
  that pins it and the impact map moved with it; nothing else changed. Patch (0303).

- **The foundation of a project enters through the door that already exists.** The generic half of a
  project's architecture -the triage by project kind, the twelve decisions that must exist before the
  first file, the boundary guard per stack, the UI contract an agent can run, and the fifteen lessons
  each paid for by a defect- lives now in `bootstrap`'s references, and its decision table routes each
  one. The rules that `drive`, `tests` and `commits` already own are not restated: `bootstrap`
  names them and sends the reader there. Patch (0304).

## v0.45.1 - 2026-11-14

- **The catalog carries a Tauri v2 foundation.** A desktop project with a Rust core had no door here: the
  new `tauri-foundation` skill names the boundary the framework keeps crossing -the domain crate never
  imports Tauri, a command is a thin adapter, the Rust-to-TS contract is generated, the UI is verified in
  three layers- and ships the depth it needs: the workspace layout, the purity guard recipes, the bridge
  templates and the desktop verification ladder. Its links point at `bootstrap` and `drive`, the doors this
  catalog has, instead of at the folder it came from. Patch (0302).

## v0.45.0 - 2026-11-14

- **The risk a commit declares asks for its lens, and a verdict without it does not close.** The table
  `commits` publishes said which lens each risk owes -data, contract and no-test ask reliability, security
  asks risk, concurrency and delivery ask resilience- and nothing read it: three commits of 0299
  declared `contract` and the verdict closed with `required: none`. The declared risks now join the lens
  demand on top of what the changed paths ask for, per file and at the lens level, and the refusal names
  `odachi review --lens <lens>`. A change that asks for no lens at all keeps asking nothing, and a range
  whose messages cannot be read declares nothing here. Minor (0301).

## v0.44.4 - 2026-11-14

- **A copy that does not build names what the change took away.** The row that reverts a change reverts
  the production files and keeps the tests, so a change whose own tests call what it added leaves a copy
  that cannot compile; the row answered "could not be judged" and the evidence the close paid for was a
  note nobody could use -it happened to the last two features-. The names the diff adds are now read
  from its added side, and a build failure that names one of them is `noticed` with the symbol in the
  note, the way the mutation row treats a red that names the text it removed. A failure that names
  nothing the change added still says the copy did not build. What blocks does not move: only a suite
  that stayed green. Patch (0300).

## v0.44.3 - 2026-11-14

- **A fence rule protects files, and the rest of the sentence stays in the brief.** Opening a feature
  used to print one warning per non-goal the brief had ever carried and write each of them into
  `odd/fence.toml` as a nine-line commented template: this repository reached ninety-one templates,
  939 lines, and ninety-one lines of roll call before a run said anything useful. A phrase that names
  no path is not a rule and not a question for the file: the brief already carries it verbatim, so the
  fence now holds the rules somebody gave paths for and nothing else, and the run says one line with
  the count and where those non-goals live. The empty-fence example stays: a project that protects
  nothing still has to learn the shape. Patch (0299).

## v0.44.2 - 2026-11-14

- **A measurement has a shape, and a handover cites the tool that counts it.** Any number this project
  takes now has a door: the new `measure` skill carries the criterion written **before** the run, the
  instrument and what it measures, the verdict table, the excluded runs with their reason, and what the
  data does not show -plus the two sentences that keep a byte count from becoming a cost claim-. The
  record lives in `docs/`, named by its question, and the measurements already published are protected
  by the fence from here on. And the note a session leaves stopped claiming ledger numbers: it quotes
  the totals line `odachi summary` prints, `odachi doctor` check 14 recomputes that line from the task
  documents and warns when the note quotes another count or none, naming both lines so the rewrite is a
  copy. The line moved into one renderer, so the report and the check cannot spell it differently.
  Patch (0298).

## v0.44.1 - 2026-11-14

- **A guard is proven by breaking it, and the run says what it must hear.** `odachi check --run` now
  takes `--mutate <file>`, `--remove "<string>"` and `--expect "<text>"`: the row exports the tree,
  takes the string out in the copy, runs the same command there, and requires a failure whose output
  names what the run expected. The evidence is written to `proof/<feature>.mutated.txt` with the tree,
  the file, the string, the expected text and the output. Three answers block -the suite stayed green,
  it failed without naming the expected text, and the string was not in the file- and a copy that does
  not build is a note, like the undo row's. Patch (0297).

## v0.44.0 - 2026-11-14

- **A correction remembers what it corrected, and the chain has a bound.** A stored verdict did not
  say which verdict it completed: `--since` was an input to the run, and the file it wrote was
  indistinguishable from a first review. The verdict now carries `corrects`, and the schema moves to
  9 -a field under the old number is the lie the number exists to announce-. With the link, the store
  can be walked: a third correction is refused with the tree, the rounds the chain holds and the flag
  that continues it, and `--because` is the exit -the reason is printed in the line a human reads,
  because a waiver nobody can see is silence with paperwork-. A second correction needs no reason.
  Minor (0296).

## v0.43.0 - 2026-11-13

- **The gate's reasons are declared once, and the test walks them all.** The exact words of every
  reason were pinned by a table, and the property "every block names a command" was pinned again by
  a second hand list of seven states -the gate gained `undo_missed` and `undo_missing` and the
  property never learned about them-. The table is now the only list: the continuation is judged in
  the same loop that judges the words, and a new test reads the reasons from `gate.go` and fails
  when one is declared with no row -or when a row names a reason the code no longer returns-. Patch
  (0293).

- **The ratchet reads the sentence a human meets, not the constructor that builds it.** The walk
  knew one name, `blocked`, so the refusals a package builds with a helper were outside the
  mechanism -and `review` builds all of its own with `refused`, the same name `check` uses for the
  same job, with one difference that mattered: `check`'s sentence names the command and `review`'s
  ended at "I wrote nothing"-. A package now declares its builders -the constructor whose first
  argument is the sentence, the helper that hardcodes it- and the walk reads one side per name, so a
  helper is frozen once instead of counted once per use. The three packages keep the constructor
  they had: `check` and `start` keep their baselines to the byte. The one dead end the mechanism
  could then see is paid: an unreadable verdict names the file and the command that reads it again.
  Patch (0292).

- **A refutation's hour is the clock's, and its shape has a number.** A refutation kept the
  refuter's own `at`, the defect 0286 fixed for the verdict. The seal now stamps the instant
  the clone wrote the file, keeps the time the refuter declared in `declared_at` when it
  parses and disagrees with the stamp, and `--show` names both -one line per witness, beside
  the counts-. The refutation was the fourth strict decoder and the only one with no number to
  announce its shape, so a binary older than the change met the next field as an unknown key
  and `check` dropped the answer in silence, which turns a refuted finding back into a block
  nobody explained. It now declares its schema, and `schema.Current` moves to 8 for all four
  files. A refutation stored before the number still reads and still lifts. Minor (0291).

## v0.42.0 - 2026-11-13

- **The ratchet reaches `start`.** `check` froze its dead ends in 0287; `start` now freezes
  its own -two sentences and three calls the walk cannot read- in a baseline beside the
  package, and the walk, the two directions and the count comparison moved to
  `internal/refusal`, so the next package adds a baseline instead of a walker. A refusal that
  names no command and is not in the baseline fails the suite, and one that disappears fails
  it too, so the number follows the debt down instead of drifting.

- **The ratchet reaches `review`.** Fifty-two sentences and two count rows, generated from
  the walk so no row is a transcription. It is the biggest surface and the one that talks to
  the agent most. What the ratchet cannot see stays written: it reads `blocked(...)`, not
  every constructor, and widening it would move every baseline under it -so that is a
  decision of its own, not a step-.

- **The gate measures whether a test can fail.** Closing a feature now takes the change
  away: `check` exports the tree, reverts the production Go files in the copy, runs the same
  command that just passed, and refuses the tree when the suite stayed green. A copy that
  does not build is a note -a change that adds a symbol its tests call cannot be undone into
  a compiling tree-, and a refactor is waived by the human with a reason, named at the close.
  The row is evidence: `proof/<feature>.undone.txt` starts with `# undone <tree>` and every
  later check reads it back, so the block does not last only as long as the run that took it.
  ADR 0052 writes the boundary: the gate runs the undo and nothing else.

## v0.41.0 - 2026-11-12

- **The record says when the tool sealed it, and what the reviewer claimed.** A verdict's
  `at` was written by the reviewer, so a sample of verdicts all claimed a round hour and the
  question "when was this judged" was answered by the model's guess. The seal now stamps the
  instant the clone wrote the file, in the clone's own clock, and the time the answer declared
  survives as `declared_at` when it parses and disagrees with the stamp -a claim that repeats
  the stamp is the same fact twice, and one nobody can parse is refused before it is a
  claim-. `--show` and the line a run ends with print the seal and, when there is one, the
  claim beside it. The verdict's schema moves to 7, so a binary older than this one says
  "upgrade" instead of reading a file it cannot read whole. Minor (0286).

## v0.40.5 - 2026-11-12

- **A verdict names its judges once.** The `reviewer` field appended every correction
  whole, so a tree with four lenses, two draws each and one correction read as six
  authors: the same two names, written again by each merge. The merge now keeps the
  record's shape and its spelling -one sealed string, ` + ` between names- and writes a
  name that is already there once, in the order it first appeared, so `odachi review
  --show` says who judged and how many, instead of printing a paragraph. Patch (0284).

## v0.40.4 - 2026-11-12

- **The floor reads the dependencies too.** `govulncheck ./...` is now a check at
  `CRITICAL`, so every review here runs a vulnerability scan before any lens reads the
  candidate and a CVE in a package the code calls stops the approval. It is the class no
  lens can see: a database lookup, not a line to judge. The debt came first -the tool
  named 25 vulnerabilities the code reached, all in the standard library, and the fix was
  a Go release the repository did not ask for-, so the `go` directive moves to `1.26.11`
  and the scan reports none. The row needs the network: on a machine that cannot reach the
  database it fails instead of passing, and the way past is a refutation with the reason
  written. Patch (0283).

## v0.40.3 - 2026-11-12

- **The probe's reading separates a suggestion from an invented row.** The score
  counted every finding nobody planted with one number, so a reviewer that proposed
  improvements on the arm with nothing planted scored as noisy and a reviewer that
  said nothing scored as precise -and the comparison between two models measured a
  style instead of an error (0281). A finding is now read by what it claims: a
  suggestion is a note, a warning or above is noise. Both arms print both numbers
  (`seeded noise`, `seeded notes`, `clean noise`, `clean notes`) in the table and in
  the summary line. The stored answers of 0281, replayed through the new reading,
  reproduce the old totals and say what they meant: neither model invented a defect
  on the clean arm, and deepseek's six findings there are six suggestions. Patch (0282).

## v0.40.2 - 2026-11-12

- **A close that requests changes says so, and only a written waiver opens it.** A
  verdict that stands behind a blocking row stops the close -the review saying no, not the
  review being absent- and until now the only ways past it were a fix or a refutation, so a
  person who decided to ship anyway had nowhere to say so. The gate now prints the row and
  its fingerprint, `--show` prints the same identity, and `odachi review waive --row
  <fingerprint> --because "<why>"` records the decision in the task document with the reason,
  who signed it and when. The close then goes through and its line keeps saying both halves:
  what the review asked for and that the human waived it. The decision answers that row and
  only that row -another tree, changed bytes or a new finding ask again-, so the gate still
  cannot be opened by omission. Patch (0280).

## v0.40.1 - 2026-11-12

- **The floor runs for real.** This project declares `golangci-lint run ./...` at
  `CRITICAL`, so every review runs it before any lens and a failure is a row the
  reviewer cannot approve past. The ruleset is pinned in `.golangci.yml` instead of
  inherited from the installed binary -naming the five linters measured 54 findings
  where the defaults reported 46, and all of them are paid: 38 errors that were ignored
  now say what they do with them, four dead things are deleted, a split's dead
  assignment is gone, and three nil checks in tests say the flow stops there. The 0278
  fence protected `internal/app/lensprobe` as a whole and the human narrowed it to the
  fixture and the scoring, so this feature could clean the probe where the linter named
  it. A teammate now needs `golangci-lint` on the `PATH`; without it every review here
  carries a row saying the command could not run. Patch (0279).

## v0.40.0 - 2026-11-12

- **A review runs the project's tools before it pays a model.** `odd/review.toml`
  declares them -a name, the command and the severity a failure is worth- and each one
  runs on the candidate before any lens reads it: a tool that exits non-zero, hangs
  past `check_timeout_s` or names a command nobody installed files a finding in the
  verdict, so the reviewer cannot approve past it, and the prompt carries what it said
  so no lens pays to find it again. The row cites no line, because a tool judged the
  candidate and an invented path sends a person to fix the wrong file: `--show` prints
  it as `check:lint` and `--dismiss` takes it back with a reason, the one blocking row
  a person may retire without a refuter. The declaration travels with the repository
  and the agreement to run it does not -`odachi review checks approve` records the exact
  list in the clone's store, and a cloned `review.toml` runs nothing until the person
  who cloned it says so-. The verdict moves to schema 6 and the review file with it, so
  an older binary says upgrade instead of calling a good file broken. Minor (0278).

## v0.39.1 - 2026-11-11

- **The count counts answers, not landings.** A prompt that does not fit is asked in
  parts, and the parts of one answer are one answer: every landing used to add a draw,
  so a split candidate recorded `draws: 2` for a run of one and `6` for a run of three,
  and the next run read that inflated count as already paid. Found by a second draw over
  the tree that shipped `--runs`, which the first draw had approved. The other two
  defects that draw found are paid with it: the command a failed run hands over now
  carries `--exec` and the lens it was told to judge, because pasting a hint the verb
  refuses pays nothing; and the refusal that says a lens already holds enough names one more
  than the smallest count the file holds -not the count the refused run asked for, and not one
  more than the largest, which would spend several draws while promising one-. Patch (0276).

## v0.39.0 - 2026-11-11

- **A verdict can be paid by more than one draw.** The review was one answer per lens
  -one sample of one judge- and the store refused a second run over the same tree, so a
  defect that draw did not think of stayed invisible behind an approval. `--runs N` asks
  each lens N times and files the union as one verdict: a defect is identified by its
  file, bytes, lens, place and severity, so two draws that name it pay one row, and a row
  one draw saw stands because the other draws being quiet is one sample each, not an
  acquittal. The verdict now records how many answers paid each lens, `--show` prints it,
  and a lens paid by one draw is brought to N by a later run that pays only the missing
  answers -the union only adds, so drawing again can never turn a `changes_requested`
  into an `approved`-. A draw that does not answer leaves the ones that did, names the
  draw it lost and the top-up that pays the rest. The schema moves to 5, so an older
  binary says upgrade instead of calling a good verdict broken. Minor (0275).

## v0.38.14 - 2026-11-11

- **A record that does not decode is refused.** The brief corrupted on 0271 decoded as UTF-8 -the bytes
  were the text of one encoding read by another-, so no parser and no gate saw it and only a model did. The
  gate now refuses a file whose bytes are not UTF-8, names where the first invalid byte is, refuses a file
  saved with a BOM, and refuses the sequences a UTF-8 file leaves when a console reads it as CP850 and
  writes it back -in the brief and the TOMLs, never in a task document, because prose may have to name
  them. Patch (0274).

## v0.38.13 - 2026-11-11

- **`review --since` takes the tree a person copies.** The store names a verdict by forty characters, and
  `--since` with a prefix looked for a file named after the prefix: "there is no verdict for the tree
  --since names (bbf385ca)", about a verdict the clone held. The correction now resolves the prefix against
  the store's own listing -the one `--all` prints- refuses an ambiguous prefix naming its candidates, says
  when nothing starts with it, and tells which tree the correction completed. Patch (0272).
- **The public face says what the repository does.** `odachi --help` now names `design` and `review probe`,
  and a test reads the dispatcher's own cases so a verb cannot be answered and hidden at once. The README
  lost the counts that rot -eighteen surfaces, 44 packages-, stopped denying the provenance attestation
  `gh attestation verify` reads, stopped claiming `install.ps1` has no automated test, and opens with a
  table of contents. Patch (0273).

## v0.38.12 - 2026-11-11

- **The brief remembers every feature.** `odachi start` wrote `brief.md` from its own answers, so the
  sentence behind each fence rule died with the feature that wrote it while the rule -append-only since
  0266- survived. A run now appends a block named after the feature, the block repeats the canonical
  headers the parser already reads, and the four lists are the union of every block: outcomes, done-when,
  non-goals and decisions. A requirement the file already carries is not written twice. Patch (0271).

## v0.38.11 - 2026-11-11

- **A requirement may start with a dash.** `odachi start --light -- "--runs 0 se rechaza"` wrote nothing: the
  rule against a step starting with a dash refused the line, and without the separator the message was the
  flag package's own "invalid flag". The rule now refuses the markdown bullet that doubles the checkbox
  (`- `) and says so, and `start --light` names the separator a line that starts with a dash needs. Patch
  (0270).

## v0.38.10 - 2026-11-11

- **The Windows installer no longer trusts a cmdlet.** `scripts/install.ps1` extracted the release with
  `Expand-Archive -Force`, and a Windows PowerShell 5.1 that inherits a `PSModulePath` carrying PowerShell
  7's modules loads the modern module, whose `-Force` calls `ExtractToDirectory` with the three-argument
  overload .NET Framework does not have: the installer died before it verified anything. It now opens the
  zip with `ZipFile` and extracts each entry, which ships with the framework. A fix, patch (0269).
- **A base that came before is not another diff.** `odachi check` compared a verdict's base with the
  feature's by equality, so a review that judged a wider diff read as one that judged something else: the
  gate asked for a verdict the store already had, next to the same run saying ready, and named a
  `review --base` the store answers with "this tree already has a verdict". The gate now asks git whether
  that base came before the feature's -earlier or equal covers, later starts inside it and still refuses-
  and a close that only moved documents keeps the verdict it has. Patch (0268).

## v0.38.9 - 2026-11-11

- **The fence keeps what it protects.** `odachi start` reads `odd/fence.toml` before writing it and keeps
  every rule already there, adding only the non-goals the new run brings; a fence it cannot read is left
  alone and named instead of overwritten. The rules are read and written through one adapter, so a file a
  run writes is a file the gate can read. Patch (0266).
- **Zero draws is refused, not measured.** `odachi review probe --runs 0` no longer becomes one draw in
  silence: the count is checked against the range the measurement holds and the message names the minimum.
  The row the last review left open in that file is paid. A fix, patch (0267).

## v0.38.8 - 2026-11-11

- **The measurement repeats.** `odachi review probe --runs N` asks every lens and arm N times and reports a median with the range it moved in: on the fixture, every planted defect was found in most draws, while the findings nobody planted moved from 3 to 7 and the clean arm from 0 to 5. One draw is not a measurement. A new flag, patch (0265).

## v0.38.7 - 2026-11-11

- **The clean arm pays what the lenses find.** The fixture's arm with nothing planted was reviewed three times
  and gave 10, 1 and 4 findings: the ten it named were real and are now fixed in the code, and the five planted
  defects are still found. The lesson belongs to the instrument -one run is one draw, so precision needs
  repetition- and `docs/review-research.md` carries the reading. Patch (0264).

## v0.38.6 - 2026-11-10

- **The lenses are measured.** `odachi review probe` asks the four shipping lens prompts about a fixture
  with defects planted in it and scores the answers against a written key: found, called low, missed, and
  findings nobody planted. Without `--exec` it prints the prompts and runs nobody. The first measurement is
  in `docs/review-research.md`: five of five planted defects found, and ten findings on the arm with
  nothing planted, all of them real. A new surface,
  patch (0263).

## v0.38.5 - 2026-11-10

- **A verdict is filed under the tree `check` names.** `odachi review` fills its candidate index from
  `HEAD`, the same parent `check` reads, so a path the base tracked and a later commit untracked no
  longer reappears in the candidate: `review` and `check` name one tree for one clean worktree, and an
  ignored file -a machine-local registry, a build folder- cannot move a verdict's id. A fix, patch (0262).

## v0.38.4 - 2026-11-10

- **An upgrade stops leaving backups in the home.** `odachi pack` -and the `setup` the installer runs-
  writes a backup only when the destination is inside the project, where the clone's store can hold it
  and `undo` can read it. A home skill (or a `--dest` outside) is replaced and reported as written, so
  `SKILL.md.bak-*` no longer accumulates beside it. A fix, patch (0261).

## v0.38.3 - 2026-11-10

- **A TUI configures an installation.** `odachi tui` opens a terminal wizard that detects the project,
  chooses the clients, the skills scope, the voice and the review switch and lens models, and applies
  each choice with the verbs that already exist: a failure stops the run and names what remains, and
  cancelling before applying writes nothing. The screens are Bubbletea + Lipgloss; the domain and the
  flags are untouched, and without a terminal the verb refuses and names `odachi setup`. A new surface,
  patch (0259).

## v0.38.2 - 2026-11-09

- **The hand-off can be inspected before it runs.** `odachi skills --resolve T1` prints every skill a
  step of the current feature would receive, with the exact `SKILL.md` each name resolves to and whether
  it comes from the project or the home. It reads only: a name no scope carries blocks with both places
  it looked, and a step that declares none says so. A new read-only surface on skills, patch (0258).

## v0.38.1 - 2026-11-09

- **A wrapped bullet arrives whole.** `odachi start --brief` now reads a bullet's continuation lines
  until a blank line, a header or the next bullet, instead of keeping its first physical line: a draft
  written at 80 columns no longer loses the tail of every requirement and decision. The join stops at a
  blank line, so a note written under a bullet stays a note. A fix, patch (0256).

## v0.38.0 - 2026-11-09

- **A rule is one bullet, and a paragraph is not a rule.** `skills --check` refuses a `## Rules` section
  written as prose and a rule over 300 characters, because both hide instructions that the line count
  reads as none. 140 would have split 78 single sentences; 300 catches the one rule that carries two
  ideas. `ui-craft`'s twelve rules in one paragraph are eight bullets now; `bootstrap`, `drive`
  and `tests` lose their prose for the same reason, and a wrapped bullet still counts as one rule. A
  contract change for the skills, minor (0255).

## v0.37.0 - 2026-11-09

- **A new project is born with the review on.** `odachi init` writes `odd/review.toml` with `mode = "on"`
  when the project has none, and never replaces one: the switch is the human's, so an existing file is
  kept byte for byte and the run says it kept it. A close on a new project now asks for a verdict, and a
  project with no reachable model closes by configuring one or by `odachi review waive`. A contract
  change, minor (0254).

## v0.36.5 - 2026-11-09

- **The attribution travels with the skill, and a file that cannot travel is refused.** `odachi skills
  --check` now names every file at a skill's root besides `SKILL.md`: the installer copies `SKILL.md`,
  `references/` and `assets/` only, so such a file is embedded in the binary and never reaches a
  project. 0252 shipped a `NOTICE.md` that way, and the installed skill pointed at it. `tui-design`
  carries its attribution in the body instead. A fix, patch (0253).

## v0.36.4 - 2026-11-09

- **A terminal is read before it is judged.** `tui-design` designs, critiques and refines a terminal
  interface from a captured frame: the floor (the cell, the roles, the glyph family, the refusals), a
  critique that scores ten heuristics with P0-P3 severities, twelve playbooks, the capture loop at three
  widths, and the terminal tokens in the `design/system.md` the project already keeps. The method is
  adapted from `gentle-shell`'s `tui-design` (Apache-2.0) with original text and a `NOTICE`. A new
  capability, patch (0252).

## v0.36.3 - 2026-11-09

- **ui-craft starts from the job.** The skill now carries the five jobs a surface serves —find, compare,
  act, read, decide— with the content it may use, the label that predicts its outcome, and the six states
  with the sentence each one says. The accessibility figures cite WCAG 2.2 and say that a ratio is not
  conformance. The three gaps the comparison with gentle-ui-design found in this project. A capability of
  the skill, patch (0251).

## v0.36.2 - 2026-11-09

- **Motion graphics is a skill.** A request for a title card, a stat, a logo sting or a short video for
  YouTube, Shorts or Reels loads `motion-graphics`: one idea and a beat sheet before a frame, the craft
  of easing and weight, the tells a generated piece repeats and the fix for each, type read at arm's
  length, the destination's frame and safe zone, and a deterministic render through HyperFrames with
  Remotion as the named alternative. A new capability, patch (0250).

## v0.36.1 - 2026-11-09

- **The heading speaks the block's language.** `odachi level --to` renames a block's `## Cómo hablás`
  heading to `## How you speak` when it rewrites the voice, so a block written before the language
  migration does not keep a Spanish heading over an English voice. A fix, patch (0249).

## v0.36.0 - 2026-11-08

- **The voice speaks neutral Spanish.** Both voices say it where the rule lives: no regional slang,
  no voseo and no local expressions -neutral Spanish, the same for every region- while the artifacts
  stay English. Every project reads the sentence in the block `init` writes, so its next `init`
  refreshes it. A contract change, minor (0248).
- **Install:** `curl -fsSL https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.sh | bash`
  or, on Windows, `irm https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.ps1 | iex`.

## v0.35.0 - 2026-11-08

- **The app writes no project agent at all.** The project half of `odachi init` is deleted: the
  `NoProjectAgents` option, the resolver that honoured it and the writers that mirrored the block in
  `.opencode/agents` and `.claude/output-styles` are gone, with the tests that pinned them. A stored
  `project_agents` key from an older release is still read, does nothing, and is never rewritten; a
  project agent file a release left is still named by `doctor`, with its path. A plain `init` records
  no decision now that none is forced: the store gains no `project_agents` key, and a flag still
  records what it named. A contract change, minor (0246).
- **Install:** `curl -fsSL https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.sh | bash`
  or, on Windows, `irm https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.ps1 | iex`.

## v0.34.0 - 2026-11-08

- **The gate sees the message.** `odachi init` installs the gate at `.git/hooks/commit-msg`, the one
  hook git hands the message, and retires odachi's own `.git/hooks/pre-commit` while leaving a hook a
  project wrote alone. A commit whose message carries `Odachi-Change: <line>` now passes: the gate
  reads the line before the commit exists, measures the fence against the worktree it always reads, and
  defers the proof to the tree the commit carries. `odachi check --message <path>` is what the hook
  runs, a message with no trailer keeps today's answer, and a repository with no remote keeps the lane
  closed. A contract change, minor (0245).
- **Install:** `curl -fsSL https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.sh | bash`
  or, on Windows, `irm https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.ps1 | iex`.

## v0.33.0 - 2026-11-08

- **No command refreshes a project agent any more.** `odachi start` rewrites the voice of the block
  and leaves a project agent file an older release wrote untouched, the same rule `level` follows.
  With `init` writing none, the tool never keeps alive a file `doctor` names as a leftover (0243).
  A contract change, minor.
- **Install:** `curl -fsSL https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.sh | bash`
  or, on Windows, `irm https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.ps1 | iex`.

## v0.32.0 - 2026-11-08

- **Upgrade note: the agent lives only in the home.** A script that ran `odachi init --agents <client>`
  to put an agent file in the project has no replacement for that file: the project keeps the rules
  and the hook, and the agent is the door in the home. `odachi skill new` now asks for
  `--scope project|home`; `--global` is accepted and changes nothing; `ODACHI_NO_SETUP=1` refuses a
  plain `init` too. Run `odachi init` once to record the answer in the clone's store.
- **An agent lives only in the home.** `odachi init` writes no agent file in the project and installs
  or refreshes the door of the clients `--agents` names; the craft defaults to `~/.agents/skills` and
  `--skills project` is the explicit pin. A project copy an older release left is named by `init` and
  never deleted. `odachi skill new` writes the user skill in `.agents/skills` or `~/.agents/skills`,
  with that folder's `SKILLS.md`. `doctor` names a project agent an older release left as a warning,
  with each file's path (0242).
- **Install:** `curl -fsSL https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.sh | bash`
  or, on Windows, `irm https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.ps1 | iex`.

## v0.31.0 - 2026-11-08

- **A delegated step is handed with `odachi delegate`.** The plan records the skills a delegated step
  owes, and the verb prints the prompt with the step, its requirement, the surfaces, the commands and
  the exact skill paths -or an explicit none-; the block names the verb, so the parent stops writing
  the section by hand (0240).

## v0.30.0 - 2026-11-07

- **The worker refuses a delegation without the skill paths.** When the parent omits
  `## Skills to load before work`, `odachi-worker` returns `status: blocked` and names the missing
  section instead of starting; a section that says there are none lets it proceed (0238).
- **The harness says what it costs.** `doctor`'s skills check names the bytes of the odachi block in
  `AGENTS.md` and the bytes of `SKILLS.md` beside the count it already prints, so the context an agent
  reads on every turn is a number (0231).

## v0.29.0 - 2026-11-07

- **A release says which bytes were judged.** `docs/releases.md` states that the tag carries the verdict
  of the feature's closing tree and that the steps after the close move only documents, and `check`
  prints that tree beside the proof (0230).
- **The skills embed is measured.** A hidden fixture beside the skills is read through the bundled payload,
  so a regression from `all:*` to `*` fails the suite instead of shipping a folder with files missing (0229).
- **The gate reads the newest verdict by the store's write time.** A correction that declares a date
  where its predecessors declared a time no longer loses to them: `check` asks the file's modification
  time, the fact `clean` already orders the store by, so an existing verdict is never named as
  missing (0228).
- **The installer names the process that holds the binary.** Windows refuses to replace a running
  `odachi.exe`; the installer now answers with the holding process's PID and the way out —close that
  terminal or the other project's gate, or install with `ODACHI_BIN_DIR`— and installs nothing (0227).
- **A non-goal says when it comes back.** `shape` asks for the condition that reopens each entry of a
  brief's "Not included" —a measurement, a second caller, a version— and its output returns that
  condition beside the path each one protects, so the list of what waits keeps the date it was
  postponed to (0226).
- **The declared `Risk:` meets the diff.** When the review classifies a change as full —it touches a
  path the classifier names— and the commits declare `Risk: none` or carry no line at all, `check`
  names the contrast and the paths in the ready output; a named risk stays silent, and the exit code
  and the verdict do not move (0225).

## v0.28.1 - 2026-11-06

- **The gate names what the change adds.** The ready output lists the new files and the dependency
  files the diff adds (`go.mod`, `go.sum`, `package.json` and the other manifests and lockfiles), in
  one line and without moving the verdict; the plan and the proof are filtered out (0224).

## v0.28.0 - 2026-11-06

- **The smallest change, named before it is written.** `shape` asks what the change reuses, adds and
  deletes, waits for three uses for the same reason, checks what the props describe, and inlines a
  wrong abstraction back first; `pull-request` carries the list and the reviewer's three questions
  (0223).

## v0.27.0 - 2026-11-06

- **The chain says where it stands.** A child PR names its tracker, position, base, dependency,
  next PR and what it leaves out, marks itself in the diagram, and retargets a diff that shows
  another unit; a branch is named for what it delivers, and a commit says what a revert would take
  with it (0222).

## v0.26.0 - 2026-11-06

- **The writing pair measures the review path.** `the-doc` names the changed-markdown command and
  the review checklist (first, out of scope, previous and next PR, one decision per section,
  acceptance), `pull-request` measures the 400-line budget with `gh pr view`, and `writing` loads
  when a document feels long, dense or hard to scan (0221).

## v0.25.0 - 2026-11-06

- **The artboard carries the tuning controls.** When the human tunes spacing, colour or type scale,
  `design` adds sliders bound to the artboard's CSS custom properties and a `Copy as prompt` button
  that copies the chosen values as text; the artboard stays self-contained (0220).

## v0.24.0 - 2026-11-06

- **The design pair covers product UX.** `ui-craft` ships `browse-and-compare` (the representation,
  search scope, filters, the loading pattern, the return to the place), and `design` sends every
  artboard through `the-read` (and `adaptive-interfaces` when it has states), treats another
  approach as another artboard, and reads a comment's screenshot first (0219).

## v0.23.0 - 2026-11-06

- **The verifier runs the focused package, not a second gate.** The delegation request names the
  package the change touches, never a second `go test ./...`: a full suite beside the gate competes
  for the machine and made 686 seconds out of a 207-second package (0218).

## v0.22.1 - 2026-11-06

- **The gate waits fifteen minutes for a suite that takes eleven.** `check --run`'s default timeout
  moves from 600 to 900 seconds: measured on this machine, `go test ./...` takes about 700 seconds
  (686 for `cmd/odachi` under `./...`, 207 alone), so the old default killed a green suite and the
  failed proof was empty. `--timeout` still tightens it (0217).

## v0.22.0 - 2026-11-06

- **A skill folder carries the assets it copies.** `assets/` holds a template or a schema the skill
  uses, declared under `## Assets` and installed beside `SKILL.md` and `references/`; an orphaned
  file or a tree under `assets/` is refused. `writing` ships `assets/doc.md`, the copyable skeleton
  of a long document (0216).

## v0.21.0 - 2026-11-06

- **A published text is read back.** A PR is compared with the file that was posted
  (`gh pr view <url> --json title,body,baseRefName,headRefName`), and any published text,
  an issue included, with the file that was written; a mismatch is fixed before the review
  is requested (0215).

## v0.20.0 - 2026-11-06

- **Verification is proportional to the blast radius.** A passive change is verified by reading
  the diff, a medium one keeps the writer's own verification, and only a change that names one
  of the six risks adds `odachi-verify`; a red is run on the base first, and a red that comes
  from the machine is named instead of hidden (0214).

## v0.19.0 - 2026-11-05

- **The block keeps notes, not builds.** `.git/odachi/scratch/` is for a note a later turn has
  to read (a plan, a draft) and `clean` empties it; a build artifact and a one-use transport (a
  binary, a pull request body, a prompt answer) live in the temp folder and die with the run
  (0213).

## v0.18.5 - 2026-11-05

- **`triage` learns two lessons from its reports.** A test written against the mechanism a report
  names that passes on the untouched tree accuses the diagnosis, not the report, so the test goes
  to the surface the symptom touches; and a thread that carries two failure modes closes neither,
  with a comment that names both and what each waits on (0212).

## v0.18.4 - 2026-11-05

- **`writing` carries the document and the comment.** The skill routes two new references:
  `the-doc.md`, the shape a guide, an RFC or an onboarding page needs (answer first, quick
  path, details, checklist, next step), and `the-comment.md`, the formula and the tone of a
  comment in a thread. The body stays under the cap and keeps its rules (0211).

## v0.18.3 - 2026-11-05

- **The doctor names an environment that cuts a command.** Check 15 measures the PATH this
  process hands to a child; above the 8191 characters cmd can pass it warns with the length,
  the limit and the repair, and a platform that does not cut the environment says so. A proof
  that fails because a binary disappeared now has a line that explains why (0210).

## v0.18.2 - 2026-11-05

- **The gate waits ten minutes for a proof, not two.** `check --run`'s default timeout is 600
  seconds, so a real suite is not killed by the default on a slow machine; `--timeout` still
  tightens it (0209).

## v0.18.1 - 2026-11-05

- **The four rows of the review ledger are paid.** `pack` counts a backup only when one ran and
  reports a skill that only gained a file as `written`; `skills --check` reads the gates table and
  the references list instead of searching the section; the doctor's drift test covers a
  reference the installed copy lacks; and a git that cannot answer `Head` is an error instead of
  an empty history (0207).

## v0.18.0 - 2026-11-05

- **Every skill says what it returns.** `odachi skills --check` refuses a skill without
  `## Output`, whether or not it carries references: the seventeen bodies that had none declare
  it, the scaffold `odachi skill new` writes includes the section, and `drive` and `slices` keep
  the depth that no longer fit under `references/` (0206).

## v0.17.0 - 2026-11-05

- **A skill carries its depth beside it.** A skill folder may hold `references/*.md`: the body
  names every one in `## References`, a router with more than one routes them in `## Decision
  gates`, and a skill with references says what it returns in `## Output`. `odachi init` and
  `odachi pack` install the folder, `doctor` compares it file by file, and `skills --check`
  refuses a path nobody wrote, a file nobody named, and a reference that is not markdown.
  `ui-craft` is the first router, with four references, and `design` declares its output (0205).

## v0.16.2 - 2026-11-05

- **The release publishes the installer it documents.** The release assets now carry `install.ps1`
  and `install.sh`, so the README's `releases/latest/download/install.ps1` answers; v0.16.1 and
  v0.15.1 never published them and the documented command returned 404 (0204).

## v0.16.1 - 2026-11-05

- **A new project reaches its first proof, and the installed copies say what they are.** The
  `AGENTS.md` block names Proof-Driven Development and the first proof; the `bootstrap` skill is the
  first-cycle checklist: `odachi init` creates the repository when the folder has none, `odachi
  start` asks the human and passes their words, and `drive` closes one step with `odachi check
  --run`. The doctor names that cycle in an empty folder, compares the installed skills with the
  binary, and audits the design plugin beside the door. `check --run` warns when a proof has no
  output instead of calling it evidence; a `.ps1` command is refused with the PowerShell invocation
  that runs it; and `review` reads a repository with no commits as an empty history instead of a
  fatal git error. The bench has a journey from an empty folder to the first proof and uses `echo
  ok`, which both shells run, instead of `true` (0203).
- **v0.16.0 is yanked.** Its tag points at the feature merge, before the release PR merged; it has no
  release and no signed assets. Install v0.16.1 or later.

## v0.15.1 - 2026-11-05

- **The design system says when it went stale, and a design writes back to its feature.** `odachi
  design list` reports the project's design sources and, when `design/system.md` exists, the sources
  newer than it; the skill syncs before the first design and names a stale source before following
  tokens the project no longer has. `odachi design handoff` on a design linked to
  `odd/tasks/<feature>.md` appends one log entry to that document naming the chosen artboard and its
  alternatives, refuses a link outside `odd/tasks/`, and writes no document for untracked work. The
  skill loads `ui-craft` for the hierarchy and the numbers while it owns the delivery (0201).

## v0.15.0 - 2026-11-04

- **The design canvas works like a product surface.** `odachi design open` now leaves a detached
  canvas running and returns, and a second `open` moves the page already open instead of opening a
  tab. The canvas has navigation and focus: the wheel zooms, the drag pans, and a click focuses an
  artboard at exactly 100% with its own scroll and clicks; `Shift+Esc` or Back to canvas returns.
  Comments pin their element, can be sent now or collected and sent in a batch, and reach the
  OpenCode session through a plugin `odachi init --global` installs (Claude Code reads the files).
  A design records its chosen artboard and its handoff state (`sent`, `in_progress`, `implemented`,
  a loopback preview) in `design/<slug>/handoffs.json`, and Compare shows the artboard beside the
  running app. The canvas renders artboards in sandboxed iframes, serves only manifest-listed files
  and requires a per-server token; the system board comes first when it exists (0200).

## v0.14.9 - 2026-11-04

- **The agent teaches while it works.** `odachi init` writes a voice that explains every decision
  in a short paragraph -what it chose, what it costs and what the other way would have cost-, names
  and defines a concept the first time it appears, and says what an answer changes before asking a
  question. Both profiles explain now: `novato` teaches step by step with the craft ceremony, and
  `senior` leads with the decision and explains it in fewer lines instead of going to the point. The
  anti-sermon guard stays in both: no repetition, no glossary, depth is not length. `odachi start`
  prints a why of two lines per interview question, the second indented under the first. A project
  receives the new voice when it runs `odachi init` or `odachi level --to`, never silently (0197).

## v0.14.8 - 2026-11-04

- **The documented PowerShell install prints no error.** `scripts/install.ps1` opened with a UTF-8
  BOM, and PowerShell 5.1 reads that character as part of the first token when the file arrives
  through `irm | iex`: `#Requires` became `?#Requires`, so the README's own command printed an error
  and then ran anyway. The file now opens with the directive, and a test pins the bytes so an editor
  cannot put the BOM back (0189).

- **The review refuses a model the host no longer serves.** A project's lens table could name a
  model the provider had retired, and the run waited for the whole timeout before saying only that
  the command failed. `odachi review` now asks the host for its catalog (`opencode models`) before
  starting a reviewer: a provider the host serves but a name it no longer lists is refused, and the
  refusal names the lens, the model, the line that chose it, the session's model, the free names the
  host uses and the three ways to switch. `--model` and the session's model are not refused; a
  provider the host does not know is left to the command; a host that cannot answer refuses nothing.
  A reviewer that fails after the preflight names the same options, and the tool never switches by
  itself. This project's four lenses now name DeepSeek V4.1 Flash, which answered when the
  configured model stalled twice (0194).

## v0.14.7 - 2026-11-03

- **The cleanup switch is not wedged by the shape of a folder.** `odachi clean --apply` refused to
  remove anything while a class it maintains held a path it could not read, and the walk's depth
  bound counted as a read failure: a nested repository in the scratch folder made the switch
  unusable while `clean` still said it would free 34 MB. A folder past the walk is now the class's
  shape - counted and named, not a failure -, a class `--apply` empties is removed as a folder so
  the subtree the walk never reached goes with it, and the report says the switch is blocked
  instead of promising bytes. A real read failure still blocks and names the path (0188).

## v0.14.6 - 2026-11-03

- **The store disposes of the question it no longer keeps.** A review filed its prompt beside the
  verdict and left it there: 60 to 120 KB each, growing with every review, while `keep_prompts = 0`
  already said the question was disposable. A stored verdict now removes the prompts its
  `keep_prompts` stopped keeping, by the same rule `odachi clean` reports and counts in trees. A
  review that gets no verdict keeps its prompt, and a store that cannot be read prunes nothing
  (0187).
- **A close names what the store grew.** A clone's store grows without anybody noticing: prompts,
  records and scratch. The tree that closes a feature now prints one line with the store's size and
  what `odachi clean --apply` would free - or that the switch is blocked by the paths it could not
  read. The line removes nothing and changes no answer: the switch stays the human's (0187).

## v0.14.5 - 2026-11-03

- **The run records the brief it read.** `odachi start --brief <draft>` read a draft and wrote no
  `brief.md`, so a feature shaped by the `shape` skill landed without the vision the run had just
  read and `check` asked for it. The run now records the draft as `brief.md` in the canonical shape
  (the source is untouched), a draft that is already `brief.md` is never rewritten, and an existing
  `brief.md` beside a draft elsewhere needs `--force` (0186).

## v0.14.4 - 2026-11-03

- **A close owes its verdict whatever the commit order.** The review mode read a document that was
  already closed at `HEAD` as "nothing to ask", so a close committed before its verdict was answered by
  silence; only `--require-review` caught it. The question is the feature's diff: a range that carries
  code owes the verdict, a range of documents owes none, and a tree after a verdict that only moved
  documents stays paperwork (0185).

## v0.14.3 - 2026-11-03

- **A model is an identifier, and attach says so.** `odachi review --attach` stored a verdict whose
  `model` was a display name (`DeepSeek V4.1 Flash`); the next `--since` correction then refused it with
  "a model is an identifier", when nothing could be done about the stored file. Attach now refuses the
  model before anything is written, naming the shape (`provider/name#variant`); a verdict already
  stored with a display name still reads (0184).

## v0.14.2 - 2026-11-03

- **The default branch is a fact of the commits, not of a name.** `odachi check` refused an
  `Odachi-Change:` trailer on the default branch by comparing the checked-out branch's name with the
  base's; on a detached HEAD it had no name, the CLI dropped the error and the trailer was judged.
  The gate now asks the repository for the local branch the base names -`origin/main` names `main`- and
  whether HEAD is one of its commits: a detached checkout is refused for the same reason a named one is,
  a feature branch that inherited `origin/main` as its upstream is still a feature branch, CI's detached
  pull request keeps the lane working, and a repository git cannot read blocks with the reason (0183).

## v0.14.1 - 2026-11-03

- **The review asks the document the gate asks.** `odachi review` asked whether a document's base
  equaled the ref it judged: a document records a commit and the default base is `HEAD`, so the answer
  was no and an `Odachi-Change:` trailer could stand in for an open feature's vision. It now asks the
  newest document, the one `check` takes, so a light feature's line is its vision on the default base
  instead of "there is no brief.md yet". A correction keeps asking the document its predecessor judged
  against, because the newest one may belong to a later feature (0182).

## v0.14.0 - 2026-11-03

- **A release note is the changelog, printed.** The workflow takes the body of a release from the
  changelog section for the tag and refuses a tag with no section, so the notes are the same text a
  person reads and nobody writes them twice by hand (0180).

- **A change can name itself in its commit.** `Odachi-Change: <line>` in a commit of the branch is the
  vision when no document is open: `check` measures the change from the merge-base, `review` judges
  it against that line and says the diff is the record, and the proof is named after the line. A
  trailer on the default branch, an empty one or two different ones are refused by name (0181).

## v0.13.1 - 2026-11-02

- **The design skill says again what it knows.** The screenshot rule of 0176 fit by compressing two
  bullets nobody asked to change, and the review named the loss: "or reorder", "saying why",
  "component folders" and "propose a starter system" are back inside sixty lines (0177).

## v0.13.0 - 2026-11-02

- **An artboard names the screenshot it was read against.** `design.json` carries a `screenshot`
  beside each artboard, the design skill makes it part of done, and `odachi design list` and the
  canvas name the artboards still without one (0176).

## v0.12.1 - 2026-11-02

The installer verifies, and then installs.

- **`v0.12.0`'s PowerShell installer aborted when the signature verified.** cosign prints
  `Verified OK` on stderr, and PowerShell 5.1 with `$ErrorActionPreference 'Stop'` turns a native
  program's stderr into a terminating error: the check failed exactly when it succeeded, so nobody
  with cosign could install the release. The preference is relaxed for the call and restored, and the
  test's shim is a native program that writes to stderr, which is what the fixture was missing (0175).

## v0.12.0 - 2026-11-02

The installer verifies the signature before it installs.

- **Both installers require cosign.** They download `checksums.txt.sigstore.json` and verify the
  checksum file against this repository's release workflow and the tag before they read a hash, and
  they refuse when cosign is missing instead of degrading: a check that runs only sometimes is no
  check (0174).
- **Why it matters:** the checksum and the archive came from the same host, so a compromised release
  passed its own hash. The chain of trust now ends in the signature, not in GitHub.
- **Breaking for installers:** cosign must be on the PATH. That is a documented workflow step, so the
  next release is a `minor` and not a patch.

## v0.11.102 - 2026-11-02

A craft skill for the screen an agent builds.

- **`ui-craft` ships with the curriculum.** One skill holds the decision order a designer
  follows (content, hierarchy, layout, type, colour, detail, states, remove), nine tells of a
  generic interface with the move that replaces each, the numbers that make a screen look
  deliberate (scale, measure, contrast, targets, motion durations), and the read-back before
  delivering. It stands alone: it depends on no skill this project does not ship (0173).

## v0.11.101 - 2026-11-02

A one-line feature is reviewed against its own line, and a proof speaks while it runs.

- **The review of a light feature carries that feature's requirement as the vision.** The prompt
  used to read `brief.md`, which a one-line change never writes, so the reviewer judged the
  candidate against the previous feature's done-when. It now reads the task document whose base is
  the candidate's, quotes the requirement it carries, and names the file it came from (0168).
- **The lenses, the verdict and the store are unchanged.** Only the context the reviewer is handed
  moves: the domain never learns about lanes, and a feature with a brief reads it exactly as
  before. A task document that cannot be read is refused by name instead of being taken for
  "there is no light feature here".
- **`odachi check --run "<command>"` shows the command's output while it runs.** The proof is
  written when the process ends, so a run blocked on a lock printed nothing for seventeen minutes
  and read exactly like a slow suite. The bytes now reach the terminal as they arrive, and the
  proof keeps the same copy it always carried (0169).
- **Where it goes is the rule:** the stream is stderr, so `--json` keeps stdout as one document a
  caller can parse. The reviewer's own run stays quiet: the stream is a window, not a second
  answer.

## v0.11.99 - 2026-11-01

A line is enough for a change that fits one.

- **`odachi start --light "<requirement>"` opens a one-line feature.** The task doc carries the
  requirement quoted, one step with the same words and `Light: yes`, and nothing else is written:
  no brief, and the project's fence and voice stay exactly as they were. `check` no longer asks a
  light feature for a brief -the one line is the vision- and asks it for the fence, the open
  questions and the proof exactly as before.
- **The lane closes like any feature.** The one step is what the gate counts, so the closing tree
  owes its proof and its review, and `plan` refuses a second step: a change that needs one is a
  change that needs a brief.
- Why: the rule "without a written vision nothing is built" is the product, and the lane keeps it
  by making the written vision one line. `Light: yes` lives in the preamble, where the base and
  the waiver already live, so the artifact carries the shape and no command line has to remember
  it (0166).

## v0.11.98 - 2026-11-01

A name says what it is.

- **A step tail with two commit parts stays text.** A hand-written `R1 · tree:abc · note` used to
  keep the last part as the commit and lose the first on the next canonical write. Two parts in
  the same slot are ambiguous, so the line is kept as text, unchanged, instead of being rewritten
  behind its reader.
- **`--artifact` reads a bare name.** The name `--list` prints now answers which kind it is, so
  `--file brief --artifact 0002-x.md` is refused as the contradiction it is, instead of saying
  there is no backup of a document the run itself hid. A name outside the four is refused with
  the four paths it does keep.
- Why: the two rows 0163 and 0164 left were the same defect twice -a name read as something it is
  not- and the lesson is the same both ways: a parser that tolerates must also refuse what it
  cannot read (0165).

## v0.11.97 - 2026-11-01

A record can be repaired by naming it.

- **A step that closed with no tree takes the mark afterwards.** `odachi plan --done T2 --commit
  <sha>` on a step that is already done and carries no mark records it and says so; a step that
  already carries a mark is still a no-op, and with no `--commit` the message names the flag.
  Before, every already-done step was refused, so a mark lost to a dirty worktree could not be
  written by any command.
- **`undo` names the document it restores.** `--artifact odd/tasks/0163-....md`, or the bare file
  name `--list` prints, restores that one and backs up what it replaces. `--file task` in a
  project with several task documents used to demand `--file`, the flag the run already had.
- Why: a close can leave a mark nobody can write and a backup nobody can name, and it is the same
  defect twice -the record exists, and the verb cannot be pointed at it (0164).

## v0.11.96 - 2026-11-01

A step declares who runs it.

- **The step line carries its route.** `odachi plan "<text>" --route inline` says the parent runs
  the step; `--route delegated --agent odachi-worker` names the agent that does. The route lives
  in the task doc beside the requirement and the tree, so the document says who did the work
  instead of a chat nobody keeps.
- **A contradiction is refused when the step is written.** A delegated step with no agent, an
  inline step with one and an agent with no route are refused before the line exists, and the
  message names the flag to change. A step written before this change reads as not declared,
  never as inline.
- Why: delegation used to be a craft note in the history -a sentence about the work, not the
  step's own line- so the record of who ran a step lived where nothing reads it. Identity is
  declared, never inferred (ADR 0038), and the tool records the declaration without checking it:
  the gate and the review do not learn to read a route.

## v0.11.95 - 2026-11-01

The lenses name four defects they were missing.

- **reliability** names a focused or skipped test -`.only`, a disabled sibling- that makes CI
  pass by shrinking the suite, and a test that proves one function through a whole flow, which
  costs more than the behaviour it proves.
- **resilience** asks for a threshold the project chose -without a number, "it is fine" is a
  guess- and for something in production that would show an expected failure.
- **readability** names behaviour the diff changes and the brief never asked for.
- Why: the comparison with gentle-ai's lenses found five defects in four prompts; each landed
  with a test observed red first, no number was borrowed from another project, and the review's
  own engine stayed fenced out of the change. The fence that used to protect the four prompts
  now protects the engine, and it landed alone before the feature (policy PR #248) because CI
  reads the fence from the base ref.

## v0.11.94 - 2026-11-01

A second reading is not a second opinion.

- **The identity is the model, not its setting.** The gate compared the whole model string, so
  `provider/name#high` and `provider/name` read as two judges and a review by the same model at
  another effort passed as a second opinion it never was. Case and `#variant` are now ignored,
  and the sentence a human reads names the effort each side ran with.
- **A self-review is named by default.** It already was -every review refusal but a causal
  finding is softened (ADR 0043)- and nothing pinned it; there is a test now, and the sentence
  says what it is. `--require-review` still refuses, so a project that needs the strong
  guarantee asks for it.
- **A waiver is a decision on the document.** `odachi review waive --because "<why>"` writes
  `Review: waived` into the current feature's task doc and the reason into its history. No
  reason, no waiver; the proof and the fence stay, and a finding the review already made still
  stops the ship. It is the lane for a project that owns one model (ADR 0048).
- Why: a gate that only works for people who can afford two models is a gate that teaches
  people to turn it off.

## v0.11.93 - 2026-11-01

A block falls by evidence, and the quorum counts accounts.

- **A finding declares its evidence.** `cited` when the reviewer quoted the line of the diff
  that shows the defect, `argued` when it reasoned without one. The field is optional and
  absence reads as argued, so every verdict written before this release keeps the strict
  meaning, and an invented class is refused by name.
- **The class decides the quorum.** A cited claim falls to one cited refutation; an argued one
  needs two, and a `stands` or a `refuted` without a citation is never a vote to remove. Three
  witnesses is the ceiling, because a block decided by a crowd is a block nobody can read.
  **The quorum counts accounts, not files**: the store refuses a second answer from a refuter
  that already answered this tree.
- **Each answer keeps its own file.** The first is still `<tree>.refuted.json` and the next two
  are numbered, so no stored answer is rewritten and a tree refuted before this release is read
  as round 1. The gate names the votes a surviving block still needs, and the verdict schema
  moved to 4.
- Why: one refuter's citation lifted any block, and a claim nobody can point at was removed by
  being confident. The review of this feature itself found a CRITICAL -the quorum counted files
  instead of accounts- and three warnings, all paid before the close (ADR 0047).

## v0.11.92 - 2026-11-01

A failed review says which model it asked and where that model came from.

- **The failure names the source.** The three failure paths of `review --exec` -could not run,
  timed out, non-zero exit- name the lens, the model and the line that chose it: `--model`,
  `odd/review.toml` or the session. An offline tool cannot know what a provider still serves; it
  can make a retirement one edit instead of an investigation.
- **An archtest says this repository names a judge for every lens**, and the comment
  `odd/review.toml` carries tells the next human what to check when a model goes.
- Why: the run that cannot start is the one a person debugs, and a message that names only the
  command sends them to read three files. The measurement behind this feature was wrong once
  -a filtered list hid the active, cheapest model- and the review of the branch caught what the
  error left behind, which is why the row is in `docs/review-debt.md` and not gone.

## v0.11.91 - 2026-11-01

The gate runs before the push, and the craft has a trust boundary.

- **`check --ci` judges the tree the way CI does.** It resolves the base from the clone's
  remote -`origin/HEAD`, then `origin/main`, then `origin/master`- and reads both the fence
  and the compared paths from that ref, so a branch that loosened its own copy of the policy
  no longer passes locally and fails on the pull request. It takes no `--base` or
  `--fence-from` beside it, and a clone with no origin blocks naming the fetch that creates
  the ref. It never fetches: the run and the proof name the ref they read -`fence: <ref>` and
  a `# fence <ref>` header- so a stale base is visible instead of guessed around (ADR 0045).
- **The curriculum gains `security`.** One skill, loaded by situation -input from outside, a
  permission, a secret, a dependency, a log, a failure- with thirteen rules and four
  prohibitions in 39 lines, and every claim about an outside system carries its source and
  version: OWASP Top 10:2025, ASVS v5.0.0 (2025-05-30), NIST SSDF 1.1 and `govulncheck`.
- **ADR 0046 draws the line where enforcement stops.** The fence over paths, the proof over a
  command the project chooses and the risk lens over the diff are the enforcement; the trust
  boundary, the owner of an object and the life of a secret are judgement, and the skill says
  them once. No scanner: a pattern list measures the pattern, not the decision.
- **The impact map stopped counting skills by hand.** Its skills row had already lost `design`
  and spelled the payload as a word; `internal/archtest/impactmap_test.go` now pins the row
  against `skills.Names()`, so a new skill costs one line of the map.
- Why: a local green that CI contradicts is the worst kind of green, and a checklist nobody
  loads protects nobody.

## v0.11.90 - 2026-11-01

The design surface: any agent can design, and the person clicks to comment.

- **A `design` skill ships in the binary and travels to every client.** It carries the folder
  layout (`design/<slug>/`), the manifest fields, the comments protocol as a versioned file,
  the read-only design-system capture and the handoff, so a client with no tool of its own
  follows the same protocol as one with a canvas open.
- **Six commands, and no tool a single client owns.** `odachi design list`, `comments`, `open`,
  `stop`, `handoff` and `sync` drive the folder from a shell: list the directions with their
  tradeoff, read and resolve what a person asked, serve the artboards on loopback, print the
  chosen one as an implementation instruction, and write `design/system.md` from the project's
  own stylesheets without editing one.
- **The canvas is a command, not an extension.** `odachi design open` serves the artboards at
  their size, with a comment mode that computes a selector, a panel that resolves, and live
  reload by polling the folder. It writes `comments.json` atomically and refuses a file it
  cannot parse. It compares the request origin with the address it listens on -never the Host
  header- and refuses when it does not know its own address.
- **The fence learned to let a skill in.** It now names the sixteen skills that existed, so a
  new one is a feature and editing a shipped one is still a correction. The policy landed
  alone, before the feature: CI reads the fence from the base ref, and a candidate cannot
  loosen the policy it must obey.
- Why: gentle-design showed that a design direction is worth keeping as files a reviewer can
  read, and that the capability belongs in a protocol every client can follow, not in one
  editor's extension.

## v0.11.89 - 2026-10-31

The README stops naming a version that ages.

- **No version in prose.** The release paragraph, the footer and the cosign example carried `v0.11.40`, forty-eight releases behind: they point at the releases page and at the tag you downloaded, and say why a number here is a claim nobody measures.
- **The README declares the proof lifetime.** One file per feature, rewritten by the next run of that feature, never removed by `odachi clean`: the store keeps the claim and the folder keeps what the tree said.

## v0.11.88 - 2026-10-31

A proof says what it claims to cover, and the close reads the claim as a claim.

- **The proof header may carry `# covers R1 R2`.** `check --run` writes the requirements
  the closing feature declares, and a proof written before the field existed keeps proving
  its tree: `Parse` consumes the line only when the terminator follows, so an old proof's
  quotation survives.
- **The close names a requirement the proof does not declare**, and stays ready. The line is
  written by the agent that ran the command -the suite does not know which requirement a test
  belongs to- so blocking on it would give a claim the weight of a test. The README says so
  in those words: a promise a reviewer can challenge, never a certificate.
- Why: the gate knows a requirement has a step (0148); this is the half that says what the
  evidence claims to prove. Making it real evidence needs a command per requirement, and
  that is its own feature.

The fence guards the evidence, not the writer.

- **The rule named two promises and now names one.** *"No change to the proof format, and the
  stored proof is never rewritten"* protected `internal/domain/proof/**` and `proof/**`: the
  bytes a tree was certified with, and the code that writes them. It now protects `proof/**`
  and one thing -a stored proof is never rewritten- so the format may gain a versioned line
  while the evidence stays untouchable (ADR 0044).
- Why: 0148 made the gate read the requirements, and recording in the proof which requirement
  it covers needed a line the fence forbade. The correction is not a patch on the rule; it is
  the decision the rule was standing in for.

## v0.11.87 - 2026-10-31

A requirement nobody planned stops the close.

- **The gate reads the requirements.** `check` never looked at them: a feature could declare `R2`,
  plan a step for `R1` only, finish every step it had, and close green. At the close the
  requirements no step names are now a `NeedsWork` that names them and prints
  `odachi plan "<text>" --req R2`. Mid-feature the list is empty on purpose -a requirement a
  change added waits for its step, and the steps are planned before the work.
- Why: the gate joined "what you asked" (brief) to "what was proved" (proof) and skipped the middle
  artifact, so the plan could promise less than the vision and nobody heard it.

## v0.11.86 - 2026-10-31

The block closes the session, and `doctor` says when the note went stale.

- **The block carries the close.** Its last paragraph names the trigger a human uses, the file a project keeps for
  the next session, and what goes in it: the newest feature, what was measured and the decision that waits. The block
  is the only text that arrives before the agent acts, so it is where a habit that must not be forgotten lives.
- **`doctor` has a fourteenth check.** A `docs/next-session.md` that does not name the newest feature is a warning
  that names the number missing, and it never refuses: a stale note is a note to rewrite. A project that keeps no
  such file stays clean, because the convention belongs to the project.
- **The check asks one question**: does the note name the newest feature? It does not read the highest number the
  note mentions, because a bare year is four digits too and would warn forever on a note that is right.
- Why: `docs/next-session.md` is not one of the four artifacts, and nothing wrote it or read it, so it went stale
  silently for two releases. A rule nobody looks at ages by itself.

The CI gate stops asking to be excused from the review.

- **`gate.yml` runs `check` without `--no-review`.** The flag existed because the gate is built from the base ref and
  the base still refused a close without a verdict; since v0.11.85 that base names the review and stays ready, so a
  pull request that closes a feature carries the sentence instead of a flag that hid it.

## v0.11.85 - 2026-10-31

The review never authorises delivery, and what it found still stops a ship.

- **A close without a verdict is ready and names it.** With `mode = on`, `odachi check` reports the review the feature
  did not get and lets the commit through; the hook prints that reminder on a quiet run. Only `--require-review`
  refuses, and it refuses for that run.
- **What the review found still blocks.** A causal `BLOCKER` in the tree's verdict stops the ship until it is
  refuted, with or without the flag: the review saying no is not the review being absent.
- **CI stops passing `--no-review`**, so a pull request that closes a feature carries the sentence that the review was not verified
  there -the verdict lives in the clone- instead of a flag that hid it.
- Why: ADR 0042 proved the review cannot be verified from a clean checkout, and `mode = on` went on refusing commits
  locally, which was a promise larger than its mechanism. ADR 0043 decides the honest shape: the review is a
  discipline, and delivery is governed by the fence and the proof.

## v0.11.84 - 2026-10-31

The voice styles the chat and never the artifacts, and senior says what it does.

- **Both voices name what an artifact is** -code, comments, documents, commit messages and pull requests are
  English, with no regional slang and none of the voice's emphasis- and say that **only the human's message changes
  the conversation language**: a tool result, a subagent's report or a pasted fragment is input, never a reason to
  switch.
- **`senior` is a voice of its own**: lead with the decision, its cost in one line when there is a fork worth naming,
  and no recap of what the code already says -instead of being `novato` with the teaching taken out.
- **This repository's block carries the new voice**, regenerated by `init`, and its pinned test moved with it.
- Why: the two shared rules are the best of gentle-ai's persona, which separates how the agent talks from what it
  builds; the rest of that corpus is a character -years, titles, CAPS- that costs tokens every session and decides
  nothing.

## v0.11.83 - 2026-10-31

The clone's store has a door, and the bench measures the paths it opened.

- **`odachi review --all` lists every verdict the clone holds**, newest first, with the tree, the verdict, the
  lenses, the findings, the date, the base and the reviewer, and marks the tree that stands. The store is keyed by
  tree and nothing else listed it: a person who needs a hash -to correct a verdict, or to read what one judged- was
  reading `.git/odachi/reviews/` by hand.
- **`review --show` names the door** when this tree has no verdict and the store holds others, and **`check` names
  `odachi review --since <tree>`** when the feature has a predecessor for the same base, so the correction is one line
  away instead of a hash to find.
- **A `--since` naming a tree the clone does not hold names `odachi review --all`** as its way out, which the bench
  measures like every other block.
- **The bench grows three journeys**: the door on an empty store, a correction naming a missing verdict, and a close
  that names its debt; the corpus is eleven journeys and 29 steps, with no dead ends.

## v0.11.82 - 2026-10-31

A correction cannot drop a blocker in silence, and the base it completes is the base it keeps.

- **A blocker about bytes the fix moved becomes a follow-up**: it stays in the verdict, where a reader finds it, and it
  stops blocking. A blocker about bytes nobody can read any more cannot keep blocking -the correction exists to clear
  it- and dropping it would let a fix launder a reason not to ship.
- **The correction keeps the predecessor's base**, and the test that says so now fails when it does not: its fixture
  used the default base, so the assertion could not tell where the value came from.
- Why: the review of 0140 left two rows about what its tests did not prove, and the first one hid a rule rather than a
  test -keeping the blocker blocking would make a correction unable to clear the case it exists for.

## v0.11.81 - 2026-10-31

A fix after a verdict is reviewed as the delta, and a close names the debt it leaves.

- **`odachi review --since <tree>` reviews only what moved** since the tree that verdict judged: the prompt is the
  delta, and the stored verdict carries the predecessor's rows and base, so every path stays answered while the run
  pays for the fix alone. A correction with nothing to judge is refused, naming the read that already holds the answer.
- **The prompt says it is a correction**, so a reviewer handed a delta does not report the rest of the candidate as
  missing.
- **`odachi check` names the open rows of `docs/review-debt.md`** when a feature closes: the list a person reads before
  choosing the next feature is read at the moment it matters, and a row still never blocks.
- Why: 0139 needed five review rounds and each one re-sent a 64 KB candidate for a handful of lines, while the review
  gate is local by construction -`proof/` is not versioned, and evidence about a tree cannot live inside it-. ADR 0042
  records the cost and the boundary.

## v0.11.80 - 2026-10-31

The block names the copy of the craft the project actually keeps.

- **`odachi doctor` refuses a block that names the other folder**: it asks the same scope `init` asks -the store's
  choice, then the adoption of a repository that already lives- and the warning names the folder the block names, the
  one the project keeps, and `odachi init`. A question that could not be read keeps both variants current, because a
  failed read is not an absence.
- **This repository stops carrying its own copy**: `.agents/skills` (15 tracked files) and `.opencode/opencode.json`
  leave the tree, and `AGENTS.md` names `~/.agents/skills/`, the copy `setup` refreshes once per machine.
- Why: the block is what tells every agent where the craft lives, and one naming a copy nothing refreshes sends the
  agent to a folder that goes stale in silence. Both variants used to be current because the doctor could not know
  which one `init` had chosen; the catalogue adoption already answers that, so it asks it.

## v0.11.79 - 2026-10-31

The guard that decides whether an answer may merge into a stored verdict is one predicate, and a test pins it.

- **`collision` is the one place that decides**: it returns the first lens an answer shares with the stored verdict that
  this run did not land itself, and `storeIn` refuses exactly that case. The refusal names the lens already paid for.
- **The wrong question now fails a test.** A table pins the rule, and the split test plus the table both go red when the
  guard ignores what the run landed - the gap the review of 0137 found, where narrowing the guard left every test green.
- Why: a rule no test can contradict is a comment, and the guard this feature pins is the one that stops a second run
  from paying twice for the same lens.

## v0.11.78 - 2026-10-31

The review's repeat bypass asks what the run has landed, not what shape the candidate has.

- **`storeIn` takes the lenses this run already stored and judges the collision per lens**: a part of a
  split candidate may add the rows of the paths it carries to a lens an earlier part landed, and nothing
  else may touch an existing verdict.
- **A second run over the same oversized candidate is refused and starts no reviewer**, pinned by
  `TestASecondRunOverASplitCandidateStartsNoReviewer`. It was already refused one layer up, where `exec`
  counts the lenses still owed, so the guard now asks the question the run asks.
- Why: the bypass was keyed on `unit.of > 1`, a property of the candidate, and the shape of a candidate
  says nothing about what this run has stored. Found by the review of 0136 as a warning; 0137 pays it.

## v0.11.77 - 2026-10-31

A review whose prompt does not fit the project's limit is split, not stalled.

- **`odachi review --exec` sends a candidate over `max_prompt_kb` in parts**: each part carries its own
  changed paths and their hunks, the group's lenses and model, and its number in the header, and the store
  merges the answers into the tree's one verdict. A project that sets no limit is never split.
- **Every changed path is answered by exactly one part**, and each part's inspection declaration is judged
  against the paths it read -a part cannot vouch for bytes another part judged-.
- **The one refusal left is a file that cannot fit by itself**: it names the file, the size it costs and the
  limit. A reviewer handed half a file is not reviewing it.
- Why: 0132's prompt measured 114.4 KB and the attempt before it stalled `mimo-v2.6-flash` for 600s, so the
  biggest features were the ones the project's own reviewer could not take.

## v0.11.76 - 2026-10-31

The two rows the review of 0134 left are paid, and this repository declares its retention.

- **`odachi clean` says "one tree"**: the summary line uses `plural2` like the class rows above it, so
  `keep_verdicts = 1` no longer reads "the newest 1 trees" and `keep_prompts = 1` no longer drops the noun.
- **The doc comment in `cmd/odachi/review_test.go` names its own test again**, after 0134 inserted a test
  between the comment and the function it described.
- **This repository's `odd/review.toml` declares `schema = 3`, `keep_verdicts = 10` and
  `keep_prompts = 0`**, the numbers it already obeyed, now that the release that reads them is installed.

## v0.11.75 - 2026-10-31

The project decides how much review evidence survives.

- **`odd/review.toml` gains `keep_verdicts` and `keep_prompts`**, the lifetimes `odachi clean --apply`
  obeys. They are counted in trees -a prompt belongs to the review it served- and zero means the default
  odachi shipped: ten records, no prompt. More than a thousand, or a negative number, is refused by name.
- **Prompts are their own class in the report.** A prompt is the question, not the evidence: 597 KB in
  eleven files in this repository, the largest 114 KB, and nothing the gate reads touches it. A project
  that wants the question on file writes how many trees keep theirs.
- **The report says where the numbers came from**, `odd/review.toml` or odachi's defaults, so a lifetime
  nobody remembers choosing is never a mystery. A file the tool cannot parse is refused by name instead of
  falling back to a number nobody chose.
- **The schema moves to 3**, so a binary older than this one says upgrade instead of naming `keep_verdicts`
  as an unknown key. This repository's own `odd/review.toml` carries the keys once the release that reads
  them is on the machine: CI builds the gate from the base ref, and a base binary that reads schema 2
  refuses a candidate that says 3 before the suite runs.

## v0.11.74 - 2026-10-31

A verdict carries the rows of the paths it judged, so it stops growing with the store.

- **The store stopped copying itself forward.** A verdict inherited every potent row in the store: 126 KB
  and 769 clean rows, where 15 named a file the candidate changed. A review now inherits the rows of the
  paths its diff touches -before hashing them, so it no longer pays a git call per untouched row- and the
  prompt's own cut goes away: one rule, one place. The same verdict, bounded, is about 4.8 KB.
- **A standing blocker still travels.** A causal `BLOCKER` or `CRITICAL` about a file the candidate never
  touches is not a row about bytes somebody read; it is the reason not to ship, and it keeps blocking until
  it is fixed or refuted. `Finding.Blocks` is now the one definition of that rule.
- **Nothing old is rewritten.** A store from an earlier release keeps its copies; the bound applies to what
  is written from now on, and `odachi clean`'s retention retires the old ones.

## v0.11.73 - 2026-10-31

`odachi clean` names what a clone accumulates, and removes only what odachi wrote.

- **A clone grows four kinds of file and nothing said whose they were.** `odachi clean` prints a map:
  the class -review records, review scaffolding, undo backups, the agent's scratch- with its owner,
  its files, its bytes and what the run would do to it. It also names what it will never touch:
  `proof/`, `odd/tasks`, the client choice, and the rest of `.git/`, which belongs to git and to
  other tools.
- **`--apply` gives each class odachi wrote a lifetime**: the newest ten review trees (a verdict, its
  prompt and the records beside them are one record) and the newest five versions of each file an
  undo backup saves. The scratch folder is emptied. Nothing else enters the plan.
- **A class it cannot read stops the run before the first file**, because deleting on a partial view
  is how a tool loses evidence; a name in the backups folder that is not a version odachi wrote never
  joins a group, so somebody else's file is never counted as old.
- **`--apply --legacy` removes the notes an older agent left loose in `.git/`** -`PR*.md`,
  `PLAN*.txt`, `CLOSE*.txt`, `REL*.txt`, `*MSG.txt`, `T<n>_*.txt`, `ROWBASE.txt`, `HOLE.txt` and
  `fence.generated`- after naming them. Without `--legacy` they are reported and left.
- **The block says where an ad-hoc note goes**: `.git/odachi/scratch/`, never the tree and never
  loose in the git directory, and `odachi clean --apply` empties that folder. The rule is in the
  block because the block is the door every agent reads in every project.

The doctor tells a note from a plan.

- **A document in `odd/tasks` that is not a plan no longer makes the run unclean.** It carried no plan
  shape -no base, no requirement, no step, no history- so nothing was lost by not reading it, and the
  line now names it as what it is. Before, any document with a name odachi cannot read was a warning,
  which is how this repository's own bootstrap history screamed on every run.
- **A document that carries a plan's shape and a name odachi cannot read is still a warning**: that one
  is a feature that would be silently ignored, and it is the only case the line has to shout about.
- This repository's bootstrap history moved to `docs/odachi-bootstrap.md`, where its own first lines say
  it belongs: it is read to understand why odachi is the way it is, and no task is added to it.

`odachi start` stops writing a fence rule for a phrase.

- **A rule needs paths, and a phrase has none.** `start` turned every non-goal into a
  rule, so a non-goal in free text became a glob of its own words
  (`paths = ["datos-de-pacientes*"]`): the one thing the fence's own header forbids,
  because it matches files named after the phrase and protects nothing. The rule is
  written only for a non-goal that carries paths -the presets- and a phrase is
  carried as a commented template in `odd/fence.toml` with the paths left to fill.
- **The run says what it did**, naming the template and the file, instead of
  claiming the fence wrote a glob.
- The rule is ADR 0037, and it is 0120's rule with an enforcer: the verb that writes
  fences can no longer produce a rule without paths.

## v0.11.72 - 2026-10-30

The adoption is one inference, and `odachi doctor` stops calling it unfinished.

- **A project that adopted odachi is reported as what it is**, not as a gap. Check 11 saw no agent file
  and no `project_agents` key -the shape an adoption leaves, by design, because the inference is never
  stored- and advised `odachi init --global`, which records a choice nobody made. The note now says the
  rules and the hook live in the project and the craft and the agent live in the machine, and names
  `odachi setup` when the door is missing.
- **`init`, `role` and `doctor` ask one package** (`internal/app/adoption`) instead of keeping three
  copies of the same rule, so they cannot answer differently about the same project. Each verb keeps its
  own ports and its own refusal words; the answer is shared.
- **A note that cannot tell does not claim**: a repository git cannot read is check 2's business, and the
  adoption note says only what it sees.
- The rule is ADR 0036.

A failure at the destination the project lives in fails the run.

- **`init --skills home`, an adopted project and `odachi setup` now exit 1 when the
  home refuses the write**, instead of printing `pending:` and exiting 0. The block
  naming `~/.agents/skills` is written before the skills half runs, so the old
  behaviour left a green run that named a folder nothing had created.
- **Fatality follows the scope the run asked for, not the folder that failed**: a
  project-scope run that wrote its own copy keeps exit 0 when the home half fails,
  and still says what is pending.
- **The refusal names the verb that ran.** A failed `setup` used to say "run odachi
  init again", and its closing line claimed the bootstrap skill was installed while
  the write had failed.
- The rule is ADR 0035.

`odachi role` writes and reads where the project keeps its craft.

- **A role's skill lands where the craft lives.** In a project whose store says `skills = home`,
  or one that adopted odachi and keeps the crafts in the machine, `odachi role <slug>` writes
  `~/.agents/skills/<slug>/SKILL.md` and nothing into the project; a project that carries its own
  copy keeps getting `./.agents/skills/<slug>/SKILL.md`. Before, the skill went into the project
  whatever the scope, and that one folder made the next plain `init` install the whole curriculum
  in a project that keeps it in the machine.
- **The listing reads the same folder**, so `odachi role` says `up to date` about the copy that
  actually exists, and the scope is decided by one function that `init` and `role` share.

A check odachi could not make no longer counts as a "no".

- **`odachi init` stops instead of guessing the footprint.** The adoption inference reads two facts
  off the disk -whether the project carries the craft, whether it carries the native agent- and a
  failed read used to answer both of them "no": a project that keeps the curriculum in the machine
  could get all fifteen skills written into it, with a green exit. It now names the path it could
  not read and writes nothing.
- **A repository git cannot read is not a repository with no commit.** `.git` that git refuses used
  to choose the full install, as if the project were starting now. It is refused by name; a folder
  with no history, or a repository with nothing committed yet, keeps the full install.
- **`odachi role` refuses an `AGENTS.md` it cannot read** instead of writing the default block over
  a file nobody saw.
- The rule is written once in ADR 0034: an error is never an absence.

## v0.11.71 - 2026-10-30

Adopting odachi in a project that already lives stops scattering folders in it.

- **A repository with a commit and no copy of the craft at `.agents/skills` gets the minimal
  footprint.** The project keeps the rules, the `.gitignore` block and the hook; the craft is
  refreshed in the machine (`~/.agents/skills`, a no-op when `odachi setup` already put it there)
  and no project agent is written. Before, the same run wrote `.agents/skills`,
  `.opencode/agents` and `.claude/` into a project that only wanted the rules.
- **The inference is never stored.** Only `--skills project` and `--agents` write a choice, and
  the two are separate: naming a client does not decide where the craft goes. A project that
  already carries that copy keeps it (a bare `.agents/` is not the craft: that folder belongs to
  other tools too), and a folder with no history still gets the full install: there the project is
  starting now.

## v0.11.70 - 2026-10-30

The block names where the skills actually are.

- **`AGENTS.md` pointed every project at `.agents/skills`, even one that keeps the craft in the
  home.** With `skills = home` that folder is never written, so the block told every agent to load
  a file that does not exist -and kept telling it after every `init`. The text now names both
  folders and points at the clone's store as the authority, so it is true whatever the project
  chose and a project that never chose reads exactly what it read before.

## v0.11.69 - 2026-10-30

The rehearsal stops guessing about what it could not read.

- **A folder odachi could not read is not a client that is absent.** The run printed `could not
  check` for that client and then `no agent client found in the home: install OpenCode` -two
  lines that contradict each other, the second telling the human to install a client that may be
  right there. A failed read is now its own line with the error, and the advice only appears when
  nothing failed.
- **The three branches the review of 0121 left unpinned now have tests**, each checked backwards:
  the error arm of detection, a settled machine whose only drift is one changed skill (it must say
  `would replace`, never `nothing to write`), and a real `setup --json` that names
  `~/.config/opencode/opencode.json` with `dry_run` false. `docs/review-debt.md` loses the rows
  those tests paid.

## v0.11.68 - 2026-10-30

`odachi setup` can rehearse, and it names what it leaves alone.

- **`odachi setup --dry-run` writes no byte.** The machine verb only knew how to act, so after
  an upgrade the human ran it and hoped. The rehearsal reads every destination, compares the
  bytes it would write, and says `would write` - the same code that does the work builds the
  report, because the disk it writes through answers every question and swallows every write.
- **A settled machine says so.** Run it twice and the second run reports nothing to write; the
  real run twice changes nothing either.
- **A skill whose bytes differ is counted.** The join between `init` and `pack` dropped the
  count of replaced skills, so after an upgrade -the case this exists for- the rehearsal said
  "nothing to write" while every changed skill awaited a rewrite. The list of files a rehearsal
  would write now includes the ones it would replace, and the default agent in OpenCode's config
  is named as a file this run changes instead of a step that leans on the disk.
- **The report names the clients detection did not find**, with the folder it looked for, so an
  installer that covers two of three tools cannot look like it forgot one.

A fence rule protects a file, not a reason.

- **Two rules written from a rationale left main's policy.** 0119 closed with "no new verb", and
  `start` turned that reason into `internal/app/pack/**` and the persona writer. The feature this
  correction unblocks (F3, the machine refresh) needs both for its report, and CI refused it with
  a message about a verb it never added - the second time this session that a rule written for one
  feature blocked the next. The pack rule is gone, because it had no file behind it; the client
  rule is narrowed to `internal/domain/persona/selection.go`, the file that decides the choice,
  instead of deleted.
- **The lesson lands in `drive` and in ADR 0027:** a fence rule protects a file, never a reason.
  It is advice and not enforcement - `start` still asks for paths on every non-goal - so the
  changelog claims the lesson, not a rule that prevents the next one.

## v0.11.67 - 2026-10-30

The store remembers where the skills went, so an upgrade stops scattering them.

- **The skills scope is a stored choice.** `agents.toml` already kept which clients receive the
  agent (0081) and whether the project carries it (0106); the one choice it forgot was where the
  craft lives. `odachi init --skills home` installed the skills in the home, and the next plain
  `init` -the one every upgrade suggests- rebuilt `.agents/skills` in the project. The key is
  now `skills = project|home`, written when a run names it and honoured by every later run, and
  the output says where the answer came from: the flag, the store or the default.
- **A project that never chose keeps exactly what it had.** No key, no store, the project copy:
  the same bytes as before the key existed.
- **The store's schema moved to 2, so an older binary says upgrade instead of unknown key.**
  One counter serves the three strict files, and that cost is written where the counter lives: a
  verdict whose shape did not change also declares 2.

The fence of a feature names what it protects.

- **A rule that guarded the verdict listed the clone's store.** `internal/adapters/agentstoml`
  sat under "no change to the verdict shape", so the gate refused the store's next key with
  `out of scope` - and the only way out was to correct the policy in a change that does not
  touch the store. The rule now names every path it lists - the verdict's shape and its schema,
  and the review's settings - and no longer the store.
- **The deadlock is written down where the next reader looks:** a feature that needs a path the
  previous fence protected lands the correction first, in its own change (ADR 0027).

## v0.11.66 - 2026-10-30

The human is in the loop, and the block says what that means.

- **A question is answered, not implemented.** The block's rules gated decisions -the brief, the
  fence- and said nothing about acting: an agent could take a question as a request and start a
  feature, which is what happened. The block now says that an answer is not a proposal and that
  work starts when the human asks for it or approves one.
- **An irreversible action names its target and waits.** Push, pull request, merge, tag or
  release, an install, another folder: each one is proposed with the exact target and waits for
  a yes. It is the governance gentle-ai already had in its action gates, and this block had only
  for folders.
- **Ask at the gate, once**: a question that would not change what the agent does next is noise.
  The `drive` skill carries the same rule one line before the cycle.

## v0.11.65 - 2026-10-30

The suite checks that every Go file is what `gofmt` writes.

- **Formatting was the one hygiene nobody read.** `vet` was clean, `mod tidy` changed nothing,
  and `gofmt -l .` was red on a file this machine wrote without its final newline -the suite
  pins behaviour, and formatting is not behaviour-. `internal/archtest` now walks every `.go`
  file and compares it with `format.Source`, in process and in one pass, naming the path, the
  line and the two spellings when it fails.
- **The plan of this feature said the blob carried CRLF and it did not:** `.gitattributes`
  normalizes `*.go` to LF, so the blob was canonical and the CRLF lived in the worktree. The
  task doc records the correction.

## v0.11.64 - 2026-10-30

The bench stops lying about a check without a proof.

- **`odachi bench` reported one surprise and it was the journey.** `check-sin-prueba` expected
  `check` without a proof to exit 1; since 0093 the proof belongs to the tree that closes the
  feature, so an open feature is ready for a step and exits 0. The tool was right and the
  journey was stale.
- **The journey now walks the four moments** -start, a check ready for a step, a step, the
  close and the check that refuses until the proof runs- and a test pins its exit codes, which
  nothing did before: that is why the suite stayed green while the bench told the truth on its
  own.

## v0.11.63 - 2026-10-30

A checkout is not an edit.

- **A CRLF block reads like an LF block.** `check 11` called a block with CRLF line endings
  hand-edited - the parser looked for the markers by byte - so a Windows clone with
  `core.autocrlf=true` was sent to `odachi level --to` for a file that was fine. `BodyIn`,
  `VoiceIn` and `HasBlock` fold the endings once, where the block is parsed; the writer never
  folds, and a block edited by hand is still an edit.
- **`doctor` drops the fold it kept of its own**, which was the symptom that said the parser
  should have done it.

## v0.11.62 - 2026-10-30

The block comparison runs without a profile file too.

- **0111's check skipped the case it was most needed in.** A project that ran `init` and never
  ran `start` has no `odd/profile.toml`; the comparison treated an inferred profile as "no
  voice to compare" and stayed silent, so an older block passed -exactly where a project has
  just adopted odachi. The inferred name is the voice `init` writes the block with, so the
  comparison now runs there as well.

## v0.11.61 - 2026-10-30

Doctor says when the rules block is older than the binary.

- **Presence is not currency.** `doctor` looked for the block's markers and never at its
  text, so a project that upgraded odachi kept the rules it adopted with: a rule that
  arrived later -the one about other folders, for instance- never reached its agent, and
  nothing said so. Check 4 now compares the block with the one this binary would write for
  the project's voice and warns, naming `odachi init`, when they differ.
- **A warning, never a blocker**, and a checkout is not an older rule: CRLF and a trailing
  space fold away before the comparison, the same rule the brief has had since 0031.

## v0.11.60 - 2026-10-30

Another folder is another project.

- **The block says it.** After the four hard rules: this project is this repository, another
  folder is another project with its own brief, fence, store and memory, and odachi is never
  read or run there unless the human asks for it. The `drive` skill's *Never* list refuses the
  same thing, so an agent that reads either learns it before acting.
- **It is a rule of conduct, not a gate**, and the changelog says so on purpose: nothing can
  tell that an agent browsed a sibling folder, and a check that fired on a sibling directory
  would be noise. What the tool can do is put the rule where the agent reads it.

## v0.11.59 - 2026-10-29

The prompt says what it carries.

- **The carried section names its own contents.** After 0107 cut the clean rows of paths
  the candidate never touched, the heading still said "What the store already carries for
  these exact bytes" - the store carries more than the prompt shows. It now says what it
  is: the findings of earlier reviews and the clean rows of the paths this candidate
  changed, with one line admitting that the store keeps more.
- **Nothing else moves:** the rows, their order and the instruction that the verdict
  inherits them are the same.

## v0.11.58 - 2026-10-29

The review prompt carries what the review can use.

- **The memory stops being the whole repository.** The prompt carried 23,498 rows, and
  99.7 % of the clean rows named a path the candidate never touched. It now carries every
  finding -a known defect must not be re-raised as new- and the clean rows of the paths
  that changed, which are the ones a reviewer can act on.
- **The store is untouched.** Inheritance and coverage still read every row; the cut is
  the prompt's alone. On tree 56641e43 it takes the prompt from 94,678 B to 56,915 B
  (40 % less), and the same three factual probes answered correctly before and after.

## v0.11.57 - 2026-10-29

A global install leaves the project alone.

- **`odachi init --global` no longer writes the project's agent files.** The door in the
  home is the one that runs in every folder, and the project keeps only the rules and the
  plan; `doctor` calls that the clean mode instead of reporting missing files. A plain
  `odachi init` is the run that writes a project's own copies, and the choice stays in
  `agents.toml`, so a plain init after a global one keeps the agent in the home.
- **`--no-project-agents` is gone.** Its only legal use was with `--global`, where it is
  now the default; a flag that cannot change the outcome is a lie about what ran. The
  refusal for the old spelling names the run that does the same thing, and `--agents`
  brings the project's copies back.

## v0.11.56 - 2026-10-29

A local check no longer lies about committed code.

- **The gate anchors on the verdict.** After a close, "did anything non-document arrive"
  was answered from the candidate - the worktree against HEAD - which is empty once a
  change is committed. CI caught such a tree; a local `check` said ready. The gate now
  reads the newest verdict of the feature from the store and asks what changed between
  that tree and the one that stands: a committed code change owes the verdict, a release
  note stays paperwork.
- **A close with no verdict in the store keeps the answer it had**, and
  `--require-review` keeps its meaning.

## v0.11.55 - 2026-10-29

A documents-only close owes no verdict.

- **The review gets the proof's twin.** 0096 stopped asking a suite for a paragraph
  written after a close; the review kept asking for a verdict on a feature whose whole
  diff is documents, and `review` answers "none is due", so the only way out was
  `--lens all` - a four-lens review of a paragraph. `check` now classifies the
  feature's own diff, base to the closing tree, with the same function the review uses:
  a diff that asks for no lens has nothing to judge and the close is ready.
- **What still owes:** code after the close, an explicit `--require-review`, and a
  feature that carries code at its close. The closing tree is never measured alone,
  because it only marks the last step.

## v0.11.54 - 2026-10-29

A widened scope needs its words.

- **`--lens` that adds a lens now needs `--because`.** The scope record exists to say
  who asked, for what and in whose words; a run that would write it without words is
  refused before any reviewer starts, and the refusal names the flag, the lenses it
  would add and the words it needs. The comparison with gentle-ai agrees: its
  escalation takes the item and the reason together.
- **The words already on file count.** A tree whose record exists keeps working with
  `--lens` and no new words, and a run that adds no lens is never asked - the record
  is the memory, not the ceremony.
- **The help text is unchanged:** the fence protects `cmd/odachi/main.go`, so the rule
  arrives with the refusal rather than in the flag list.

## v0.11.53 - 2026-10-29

A refused answer writes nothing.

- **The scope record follows the verdict.** v0.11.52 wrote `reviews/<tree>.scope.json`
  before the declaration and coverage checks, so an `--attach` answer the tool refused
  still left a decision beside a verdict that does not exist. The record is now
  written after every refusal and immediately before the verdict it explains.
- **Why that order:** gentle-ai validates before it reads the repository and a refusal
  creates no authority and writes nothing; its escalation is frozen with the authority,
  never beside nothing. In odachi the verdict is the authority, so the record has no
  life of its own.

## v0.11.52 - 2026-10-29

A raised scope is written down.

- **A run that adds a lens says so, beside the verdict.** `--lens` widened what a
  run reviewed and nothing recorded that somebody asked for it: the verdict stamped
  the lenses it answered, so a later reader saw four lenses and could not tell
  whether the change asked for four or a person did, and a replay that dropped the
  flag left no trace. The run now writes `reviews/<tree>.scope.json` beside the
  verdict: the lenses the evidence asked for, the ones added, the flag as it was
  given, and the caller's words when they gave them.
- **`--show` and the prompt say it.** `--show` prints the scope line under the
  verdict, and the prompt no longer claims the evidence chose lenses somebody added:
  it names what was added, with which flag and why, so a reviewer knows the addition
  is deliberate.
- **The record is written once and only when it exists.** A second run that asks the
  same thing does not rewrite it, and a run that added nothing writes no file: the
  store is evidence, and a record of a decision nobody made is noise.

## v0.11.51 - 2026-10-29

A Markdown the binary ships is code.

- **A skill or a review prompt that changed asks for a lens.** The classifier
  decided a document by extension, README name and `docs/` segment, and excluded
  only the agent directories. A `skills/*/SKILL.md` compiled into the binary, a
  `internal/assets/review/*.md` that tells a reviewer what to look for, and the
  installed copy under `.agents/` were all `.md`, so a tree that only edited one of
  them classified as passive and asked for no lens at all — including a change to
  the prompt that decides the review.
- **One list of what ships.** `review.ShippedText` names the three prefixes and is
  asked by both gates: the classifier uses it to call shipped text code, and the
  proof lane uses it instead of the copy it had carried since 0096. Two lists that
  answer one question drift; now there is one.
- **The installed copy is still plumbing for the lens.** 0043 decided that adopting
  odachi must not cost a review before the first line of code, and that decision
  stands: `.agents/skills/**` never reaches a lens. It does owe the suite, because
  the pack test compares those bytes with their source — which is why the lane asks
  the list and the classifier asks it too.

## v0.11.50 - 2026-10-29

A release note stops costing a suite.

- **A tree that only rewrites documents after the close owes no new proof.** The
  commit that renames `## v0.11.77 - 2026-10-31` to `## v0.11.50` is a new tree, and `check`
  answered "changed since the proof": every release of this project landed with
  `--no-verify`, which is the habit a gate should never teach. After a close, when
  everything that moved since the proof is paperwork, the gate is ready and says
  which tree the proof belongs to and what moved since. The pull request runs the
  suite from the base ref, which is where the note is judged.
- **The proof asks the review's question.** The lane is the proof's twin of
  `theCloseOwes`: it never opens on the tree that closed the feature, never rescues
  a missing proof, and never covers a command this run watched fail. A candidate is
  paperwork when the same classifier the review already uses says it asks for no
  lens, so the two gates cannot disagree about what a document is.
- **What it does not cover, named:** a Markdown the suite reads -a skill, a review
  prompt, the installed copy of the skills- is still "documentation" by its
  classifier, so a change there after a close is paper. That gap is older than this
  feature (it also means a skill edit asks for no lens) and it is a row of its own.

## v0.11.49 - 2026-10-29

The plan commit stops being a stranger to the gate.

- **A feature with a plan and no steps is open.** `check` reads the task document
  to decide whether this tree is a feature, and answered no while the document had
  no steps, so the review gate fell through and asked a tree that writes only the
  brief and the fence for a verdict. The fence is ordinary code on purpose -it is
  a human decision, like `.gitignore`- so the plan commit was a code candidate, and
  the honest fence was the one that could not land without `--no-verify`. It is
  open now: a document with a base and no steps, the same rule the proof already
  followed, and an open feature owes its verdict at the close.
- **What it still owes.** The tree that marks the last step still owes the one
  verdict at the document's base; a step in the middle still owes nothing; and a
  release note written after the close is still paperwork.

## v0.11.48 - 2026-10-28

Three files odachi writes say which odachi wrote them.

- **The verdict, `agents.toml` and `odd/review.toml` carry a `schema`.** They decode
  strictly on purpose, and strictness cannot tell a typo from a writer that is ahead
  of it: a field that arrived after the installed binary reads as `unknown keys`, and
  the message sends the human to fix a file that is not broken. It cost three closes
  in one session (`project_agents` in 0081, `inspection` in 0085, `max_prompt_kb` in
  0087), each solved by swapping the installed binary by hand. The reader now asks
  the version before it names a key, so the next field arrives as "written by a newer
  odachi (schema 2); this binary reads schema 1 - upgrade odachi".
- **Nothing written before this moves.** A file with no `schema` reads as the first
  schema and keeps its bytes until something rewrites it; a key that is not a schema
  field is still an error naming the key. The one thing the field cannot do is help a
  binary that predates it, which cannot read a key it has never heard of: from here
  on, that is the case every close avoids.

## v0.11.47 - 2026-10-28

Two rules find the place where they can be kept: a fence rule that names nothing, and
a proof that belongs to the close.

- **`start` names a non-goal that protects nothing.** A non-goal written in free
  text became a fence rule whose path is a glob of its own words
  (`no-tocar-la-base-de-datos*`), which matches no file anybody has. The run now
  says so for each one, names `odd/fence.toml` and what a real rule looks like
  (`paths`, `deps`), and adds how to prove a fence works: touch a path it protects
  and run `odachi check` - it must refuse. A non-goal from the closed vocabulary
  already carries real paths and stays silent.

- **The proof is owed by the feature that closes, not by every step.** `check` used
  to demand a proof for any tree, so every intermediate commit cost a full run of the
  suite - and on a repository whose suite takes forty minutes that is a workflow that
  does not exist. While the feature is open, `check` now says it is ready for a step
  and names the close; the tree that closes the feature owes the proof again, and
  that tree is the one a pull request and CI judge. A proof this run watched fail
  still blocks: what nobody has paid for yet is not owed, but what just broke is. The
  hook needs no change, and its marker now says what it enforces.

## v0.11.46 - 2026-10-28

A judgment somebody made must be able to outlive the reviewer who got it wrong.

- **A person can retire a row, with evidence.** `odachi review --dismiss
  <path>:<line> --because "<why>"` writes the judgment beside this tree's verdict -
  `reviews/<tree>.dismissed.json`, bound to the row's fingerprint with the reason
  and who wrote it - and the verdict is never rewritten. The gate, `--show` and the
  inheritance apply it when the store is read: the row travels to the next candidate
  dismissed, and the next reviewer is told not to raise it. A row that is not in
  this tree's verdict is refused naming the rows it holds, and a causal BLOCKER or
  CRITICAL is refuted or fixed, never dismissed.
## v0.11.45 - 2026-10-28

A review is evidence, and evidence that is overwritten is not evidence.

- **A failed run keeps the answer it paid for.** When a reviewer writes into the
  `{verdict}` file and then fails - a timeout, a bad exit code - the bytes are
  copied under a name their content decides, the refusal names the file, and the
  scaffolding is removed so the next run on the same tree cannot empty it. The
  same path already kept an answer the tool could not read; now it keeps the ones
  it never got to read.
- **`review --exec` files the prompt it sends.** The printed form wrote
  `reviews/<tree>.prompt.md`; a run that handed the prompt to a reviewer kept it
  nowhere, so the bytes that produced a verdict could only be recovered by
  regenerating them and hoping the base had not moved. The question is filed once
  it has been sent, under the same name, and a run split across models files one
  per group. A store that cannot hold it says so and keeps the verdict: the
  answer is the paid thing.

## v0.11.44 - 2026-10-28

A gate is only as strong as the least it lets you say, and a reviewer is only as
strong as the prompt it can take.

- **A review refuses a prompt its reviewer cannot take.** `odd/review.toml` carries
  `max_prompt_kb`: the largest prompt this project pays a reviewer for. A model
  that stalls at a size does not answer late - it does not answer at all - and the
  size is the one thing odachi knows before spending. `review --exec` refuses
  before starting anything, naming the size, the limit and the two ways out; the
  printed form still prints, because it spends nothing, and says the size where a
  person reading the run can see it. A file without the key is no limit.
- **An older binary refuses the new key, on purpose.** `review.toml` carrying
  `max_prompt_kb` is an error to a binary that predates it (`unknown keys`): the
  key and the binary land together.

## v0.11.43 - 2026-10-28

A gate is only as strong as the least it lets you say.

- **A verdict that says nobody judged it is refused.** `check` compares the model
  in a verdict with the one in the proof, and a verdict that named none passed
  that comparison by saying less. It now refuses it, names the lenses, the file
  the verdict is in and the model the proof carries, and offers the two honest
  roads: re-run the review naming the model that judged
  (`odachi review --model <provider/model>`), or record the human's decision that
  there is no second model (`odachi start --waive-review`). The prompt now asks
  the answer to name its model, and `--help` lists the waiver lane it always had.

## v0.11.42 - 2026-10-28

Three refusals learn to say the true thing: a name is not an identity, a gap goes
back to the reviewer, and an answer that cannot say what it read is not a verdict.

- **`start` never reuses a closed task document.** A document whose steps are all
  done is the memory of a finished feature. A new feature whose slug collides with
  it now gets the next number and its own file, instead of planning into the old
  one and reporting done without writing anything; a document that still has work
  is still reused, so one feature never leaves two files behind. The run names the
  document it kept.
- **The refusal asks the reviewer for the rows it left out.** `review --attach`
  already names every missing (path, lens) row and keeps the answer, but its last
  line said "fix the rows and attach it again", which is an instruction the caller
  can satisfy by inventing them. It now sends the gap back to the reviewer and
  says the answer is not edited to pass the gate; the kept file and the command
  that attaches it again are unchanged.
- **The reviewer declares what it inspected.** Every answer to a review that asks
  for lenses now carries `inspection`: `{"status": "completed", "paths": [...]}`
  with every changed path it read, or `{"status": "unavailable", "reason": "..."}`
  when it could not read the candidate at all. `review --attach` and the `--exec`
  path refuse an answer whose declaration leaves a changed path out, names a path
  the candidate does not change, or says unavailable, and the refusal says where
  the answer is kept so the reviewer is asked for it, not the caller. The prompt
  asks for the field with both statuses, and the schema it prints carries it. A
  verdict stored before this field existed still parses.
- **An older binary refuses the new key, on purpose.** A verdict carrying
  `inspection` is an error to a binary that predates it (`unknown field`), the
  same rule that refuses a typo: upgrade the installed odachi before the store
  holds a verdict the old binary cannot read.

## v0.11.41 - 2026-10-28

Two decisions stop being improvised: where the project's agent lives, and where a
review's question and answer live.

- **`agents.toml` remembers where the project's agent lives.** `project_agents`
  sits next to the client selection: `none` keeps the door in the home, `write`
  (or the key's absence) keeps the mirror in the tree. `init` honors the stored
  answer on a plain run, records it when a flag makes the choice, and an explicit
  `--agents` is the way back - no second flag to learn.
- **`doctor` names the choice instead of guessing it.** A project with no agent
  files is the clean mode when `agents.toml` says so, and a project that lost its
  files while nothing recorded why is sent to `--global --no-project-agents`; a
  home-only project with no door is sent to `--global`, not back to the mirrors.
- **The review prompt has a home beside its verdict.** `odachi review` writes it
  into the clone's store as `reviews/<tree>.prompt.md` and names it on stderr, so
  an agent hands a reviewer that path instead of inventing one. stdout stays the
  prompt alone, because a pipe into a reviewer must carry nothing else; a prompt
  in `proof/` is no longer something anyone has to improvise.
- **A reviewer can answer in a file.** A command that names `{verdict}` gets an
  empty file in the store's `answers/`, writes its JSON there, and stdout becomes
  diagnosis only: banners, spinners and logs stop being part of the answer. The
  path is quoted exactly as `{prompt}` is, the file is emptied before each lens
  group so a group cannot inherit another's answer, and it is removed once read. A
  command without the token still answers on stdout, and an empty file is refused
  instead of silently falling back to it.
- **An older binary refuses the new key, on purpose.** A store carrying
  `project_agents` is an error to a binary that predates it (`unknown keys`), the
  same rule that refuses a typo: upgrade the installed odachi before the project
  records the choice.

## v0.11.40 - 2026-10-27

The first row of the debt file closes with the test that keeps it closed.

- **The client selection's two answers are pinned end to end.** The adapter that
  reads the choice answers "both clients" only when git says the folder has no
  repository, and lets a git failure through so a verb stops instead of guessing;
  `init` names the clone's store when it cannot resolve it and writes no
  `agents.toml`. The repository port is a field with a nil default, so the test
  swaps one value instead of bending the machine's environment.

## v0.11.39 - 2026-10-27

The review debt of the store move is paid: three rows leave the debt file, each
with the test that keeps it closed.

- **The client selection tells "no repository" from "git failed".**
  `gitx.CommonDir` returns `gitx.ErrNoRepository` when a folder is not inside a
  repository, `store.Root` keeps that answer through the wrap, and the adapter
  that reads the choice answers "the project never chose" only for it. A broken
  repository now stops the verb and names the store instead of falling back to
  both clients, and `init` names the store it could not find instead of writing
  with an empty path.
- **`review` refuses a store it could not resolve.** Joining an empty root put the
  verdict relative to the process directory, which is the one place the evidence
  must never land; the verb says why and writes nothing.
- **The ledger's three git questions are pinned against a real repository**:
  `TreeOf` (full and short sha), `Has` (exit 1 is the answer "no", not a failure)
  and `CommitWithTree` (the oldest match for a tree, and a repository with no
  history).

## v0.11.38 - 2026-10-27

The store leaves the project: the rules stay with the team, the evidence stays
with the clone.

- **`.odachi/` is gone.** The rules the team decided — `odd/profile.toml`,
  `odd/fence.toml`, `odd/review.toml` and `odd/roles/` — live next to the plan in
  `odd/`, because they travel with the repository. The state that never travels —
  verdicts, versions, the write lock and the client choice — lives in the clone's
  store at `.git/odachi/`, which git does not track: no ignore rule has to keep
  evidence out of the tree it describes.
- **`odachi store move`** migrates a project from an older release: it adopts
  `.odachi/reviews` and `.odachi/agents.toml` into the store byte for byte, moves
  the old versions with the same rule as `undo --collect`, and prints the `git mv`
  lines for the tracked rules. It never moves or deletes a tracked file, and a
  second run changes nothing.
- **`review` no longer prepares an ignore file** and `init`'s `.gitignore` block
  is `/proof/` and `*.bak-*`. A verdict cannot invalidate itself because it does
  not live in the worktree.
- **`doctor` gained a thirteenth check** that names a leftover `.odachi/`: a
  problem when the rules inside it are the ones not being read, a warning when
  they are dead weight next to the new ones.

## v0.11.37 - 2026-10-27

The project keeps the rules and the plan; the agents can live in the home.

- **`odachi pack` installs the project's own skills** (`./skills`) next to the
  bundled ones, so a skill created with `odachi skill new` reaches
  `.agents/skills`. A project skill with a bundled name replaces it, and the
  replacement is named. A catalog that cannot be read is refused instead of
  looking empty.
- **`init --global` writes the subagents in the home** (`odachi-worker`,
  `odachi-verify` and `odachi-reviewer`) next to the door, so a project that
  never writes `.opencode/` keeps delegation and verification.
- **`init --no-project-agents`** skips the project's agent files; it needs
  `--global`, because skipping both halves would leave no agent at all. `start`
  refreshes a mirror it finds and never installs one.
- **`doctor` calls the clean mode a decision**: with the door and its subagents
  in the home, an empty project agents folder is reported as such, not as
  missing files.

## v0.11.36 - 2026-10-27

A professional is written as decisions, and a rule about the outside world carries its version.

- **`odachi role` creates a professional** from one source:
  `.odachi/roles/<slug>.md` holds the eight sections -who it is, what it asks
  before starting, how it works, what it refuses, how it knows it worked, what it
  does not know, where this comes from, and a probe-. `role new <slug>` writes the
  skeleton, `role <slug>` renders the agent of each chosen client and the role's
  skill from that source, and a role that would not fit in 60 lines is refused
  instead of truncated. `role` lists which roles are stale.
- **`role-craft` runs the interview and the research**: six questions, two scars,
  three to five sources with a date and a probe. The human approves the words and
  the binary writes them.
- **`skill-craft` explores and researches too**: a rule that claims how an
  outside system behaves carries the version and the date inside the rule, and
  what the model already knows needs no source.
- **A role is not a voice**: the persona stays how the agent talks (ADR 0006), the
  profile is the ceremony, and the role is what the professional knows and how
  they work. The rendered agent carries the project's block, so a role never
  skips the fence, the proof or the review.

## v0.11.35 - 2026-10-27

A correction counts.

- **`level` counts a requirement change as a vision decision**: the line shows
  `requirement changes` as its own number and the graduation sums them with the
  answered questions, so five changes and three finished features earn the senior
  proposal without a single answered question.
- **Craft decisions still buy nothing**: the agent deciding is not the human
  deciding, however many there are. The thresholds and the ladder do not move.

## v0.11.34 - 2026-10-27

The work is shaped before it is declared, and a requirement that moves says so.

- **`skills/shape` explores before the brief** and ends in
  `odachi start --brief`: what to read, which question the exploration opened, and
  no artifact of its own. The brief stays the human's, and `drive` loads the skill
  when the request does not fit in one reading.
- **The six `Risk:` items now decide the ceremony** (`commits`): `data`,
  `security`, `contract`, `concurrency`, `delivery` and `no-test` each name the
  lens to add and the verifier to run, and none of them buys a waiver. `slices`
  owns the trigger: a risk asks for `odachi-verify` even when the parent wrote
  inline.
- **`odachi ask --change "<words>" --req R1`** appends the human's words to the
  history as `CAMBIO R1` and reopens every done step that cites R1, dropping its
  tree mark, because the mark was evidence for the step the change invalidated.
  A change with no requirement is refused: `brief.md` moves only when the vision
  does, and that is a new feature.
- **ADR 0032 records Organic PDD**: the plan grows and the vision does not, and
  the ceremony is sized by what the change can break. The fence and the proof
  stay for every change.

## v0.11.33 - 2026-10-26

A mark is durable whichever form you use.

- **`plan --done T1 --commit <sha>` records the tree of that commit** (#88), the
  same durable mark the default writes: a rebase rewrites the commit and keeps the
  tree.
- **A commit this clone cannot read keeps the sha**, because inventing a tree would
  be worse than a sha that may not resolve.
- **The message names what was stored**, and `progress` resolves it to the landed
  commit.
- **Dogfooded on itself**: 0066's T1 is marked `tree:23b3085…` and `progress` prints
  `c8daa04`.

## v0.11.32 - 2026-10-26

The ledger names commits that exist.

- **`plan --done T1` records the tree of the commit** (#85), the identity a rebase
  cannot rewrite: the same one a proof and a verdict already use. It stays honest
  too: a step marked before its commit, or an older step marked after a later one,
  records no tree and says why.
- **`progress` names the landed commit**: it resolves the tree to the commit on the
  branch, resolves an older sha through its bytes when it landed with another one,
  and says `not on this branch` when the bytes never landed. The machine state
  carries `note`.
- **`--commit` still works** as the explicit form for a step whose commit you know.
- **No manual corrections**: 0064 and 0065 now report the commits that exist on
  `main` from marks that were local.

## v0.11.31 - 2026-10-26

A paid review survives a tool's refusal.

- **`review --exec` keeps the answer it cannot read** (#77): an answer the strict
  JSON refuses -an ANSI footer after the JSON, a declared verdict that contradicts
  its own findings- is written in the ignored store under a name its own bytes
  decide, and the blockage names the file and `odachi review --attach <file>`.
  Repair it and attach it instead of paying for the same review twice.
- **Refused and unreadable answers share one namespace**, because both are answers
  odachi would not seal, and the answer that lands is the one act that drops them.
- **A reviewer that never ran, timed out or exited nonzero keeps nothing**: there
  are no bytes to keep, and that half is still a plain failure.
- **The debt ledger names the waiver branch of `ReviewOwed`**: a WARNING the last
  verdict carried about unchanged bytes, written where the next person looks.

## v0.11.30 - 2026-10-26

A feature can waive its review, and the gate says so.

- **`Review: waived`** (#74): `odachi start --waive-review` records the human's
  decision in the task doc's preamble, next to `Base:`. A closed feature with the
  waiver is ready and its block says `review: waived by the human`; the proof and
  the fence still gate it.
- **The decision outranks `--require-review`**, so the lane holds in CI as well.
- **`progress` publishes `waived` as its own state**, not `not_due` and not
  `on_file`: a decision, not a silence. The contract test pins the name.
- **No size rule**: size is not risk, and a twenty-line hole can be the security
  one. A waiver is signed; a threshold is guessed.

## v0.11.29 - 2026-10-26

A feature can be chosen by its number.

- **`--feature NNNN`** (#71): `plan`, `ask`, `check` and `progress` act on the
  selected document instead of the highest, so a feature in flight can still be
  planned and judged while a higher one exists. Without the flag nothing changes.
- **An unknown number blocks and names the ones that exist**, negative numbers
  included; the gate asks the same selector instead of repeating the lookup, so a
  named number on a project with no task docs is refused like any other.
- **The flag is not `--for`**: `odachi ask --for P1` already means the question
  being answered, and one flag cannot mean two things.

## v0.11.28 - 2026-10-26

An agent file is code.

- **Only the names odachi writes are plumbing** (#61): the review matched
  `.opencode/agents/odachi*.md` by prefix, so a file the human wrote there -where
  tool grants and tokens live- disappeared from the candidate and never reached a
  lens. The generated names are a closed set derived from the writer.
- **Agent directories are code** (#61, decision 0030): their Markdown is
  instructions an agent obeys, not documentation, so a human agent file reaches
  the lens that reads what the agent may do.
- **The default is human**: a name odachi does not write is reviewed, even when it
  starts with `odachi`.

## v0.11.27 - 2026-10-26

A block arrives with its words in both readers, and a base is a commit.

- **`open_questions` is the list** (#57): `progress --json` publishes each open
  question as `{id, text}` instead of a count, so a panel in another program can
  show what blocks instead of a number. The count is the length of the list; a
  feature with none says `[]`, never `null`.
- **The human report names them too**: the same id and the same words, under the
  headline and before the steps. With no questions it prints exactly what it
  printed before, down to the line count.
- **The gate compares commits, not spellings** (#57, decision 0029): a receipt
  filed from `--base 6aeb877` answers the feature whose base is the full hash.
  Before, `check` refused it as "another diff" and `review` would not judge again,
  so the review was paid for and could not be used.
- **The plan lands first** (#58): the brief, the fence and the task doc reach main
  before the work, which is what decision 0028 asks and what a fence read from the
  base ref needs.

## v0.11.26 - 2026-10-26

A block teaches instead of pointing.

- **A blocking question arrives with its text** (#54): `check` names each open
  question with its id and its words, and its `next` line is the form that answers
  the first one - `odachi ask --answer "<answer>" --for P1` - instead of a bare
  `ask` that only prints usage. The gate still counts; the document knows the words.
- **Reporting only**: nothing is answered or written. A feature with no open
  questions prints exactly what it printed before.

## v0.11.25 - 2026-10-26

The report can be read by a machine.

- **`progress --json`** (#52): the same report as one object - `code`, `message`
  and `state` - so a renderer in another program depends on names, not on English.
- **One shape, two readers**: the state carries the feature, the steps with their
  commit, the proof state and the review state; the human lines are rendered from
  it, so the two cannot be told different facts.
- **The unreadable branches keep their cause**: when the store or the rule cannot
  be read, the report says which one and why, instead of blaming the tree.

## v0.11.24 - 2026-10-26

A rejection is not a reason to pay twice.

- **A refused review answer is kept, named and attachable again** (#49): the bytes
  the gate would not seal are written to the ignored store as
  `<tree>.refused-<digest>.json`, and the refusal says where they are and which
  `odachi review --attach` sends them back. The name is the content, so the same
  answer twice is one file and two different answers coexist - an occupied slot is
  never overwritten.
- **The answer that lands ends them**: once a review covers its rows, the sealed
  verdict is the record and the refused answers for that tree are removed.

## v0.11.23 - 2026-10-26

The report and the gate ask the same question the same way.

- **The review rule answers about the tree that stands** (#47): `ReviewOwed`
  defaulted to no base, and for the fence that means "compare against nothing" -
  every file looked like code, the close rule never fired, and `progress` claimed
  a verdict `check` never asked for. It now uses the same `HEAD` default `check`
  uses. v0.11.22 shipped that disagreement; this release is the fix.
- **The two verbs are tested together** (#47): an end-to-end test builds a real
  repository, closes a feature and requires `check` and `progress` to agree twice
  - at the close, and on the documents-only tail after it.

## v0.11.22 - 2026-10-26

The report asks the gate instead of guessing.

- **`progress` asks the gate** whether this tree owes a verdict, instead of
  deriving it from the steps: one owner, one answer. The documents written after
  the close are reported as not due, which is what `check` always said - the two
  verbs used to disagree on `main` after every release.
- **An unreadable review store is not a verdict owed**: the report says it could
  not read the store instead of sending the human to pay for a verdict that may
  already exist.

## v0.11.21 - 2026-10-25

The tool stops repeating itself and starts reporting.

- **The review prompt says each carried row once** (#42): a row travels from
  verdict to verdict as it is inherited, so the store accumulates copies of the
  same finding. The prompt now writes each row once and keeps the store's order.
  On this repository's own store the same tree went from 192 KB and 2599 rows -
  207 distinct - to 34 KB and 207 rows.
- **The dedupe never merges two answers**: two defects on one path, one line
  apart, or under another lens, both reach the reviewer.
- **`odachi progress`** (#43): the open feature, its steps with the commit each
  one landed in, the proof of this tree and the review it owes. Read-only by
  construction: its disk port has no writer to call.

## v0.11.20 - 2026-10-25

The review answers coverage before the gate asks for it.

- **`review` refuses an answer that leaves a row unanswered**: before sealing, the
  run asks the gate's own arithmetic about the lenses the answer claimed, measured
  on the bytes git can hash now. Nothing is written, and the refusal names the file
  and the lens.
- **A split run still stores**: the promise covers the lenses the run was asked
  for, so a sensitive candidate judged by two models files each group's answer, and
  the store keeps growing by lens.
- **A complete answer is untouched**: same message, same file, no new line.
- **The failure moves to where it is cheap**: the rows are named while the answer
  is in hand, instead of at `check`, after the reviewer call was paid for and the
  verdict could no longer be rewritten.

## v0.11.19 - 2026-10-25

The tool says what it does not read.

- **`doctor` names the documents odachi does not read**: the `.md` files in
  `odd/tasks` whose name is not `NNNN-slug.md`. It is a warning, not a failure: a
  project may keep another shape - ODD names a feature without a number - and the
  two memories can live in the same folder.
- **`start` and `summary` say the same sentence**: at adoption, and in the
  report - including the case where every document is foreign and the folder used
  to look empty.
- **Numbering stays**: the number is how odachi knows which feature is current,
  and the README says so. Odachi does not read, rename or migrate the foreign
  documents.

## v0.11.18 - 2026-10-25

Closing a feature is reviewed; publishing it is not.

- **The close is the change that marked the last step**: the gate compares the
  task doc at HEAD with the worktree, so the verdict is owed by the closing
  commit - even though that commit only carries the document.
- **Documents after the close do not reopen it**: a release note, or a note added
  to a closed task doc, is ready with its proof; the verdict already judged the
  same code, and asking again would charge it twice.
- **Code after the close still owes a verdict**: the exemption is only for
  paperwork, so the gate never goes blind.
- `--require-review` still forces one tree; `--no-review` still turns the mode
  off for one run.

## v0.11.17 - 2026-10-25

The review asks for an answer, not for work.

- **The reviewer reads; it does not act**: the first rule of the prompt says
  everything it needs is inside, so it must not run commands, edit files or read
  others. A reviewer that does puts its transcript in stdout, and stdout is the
  verdict; the retry asks again with no tools.
- **Nothing due is named as such**: `review` on a change with no lens says
  `this change asks for no lens: documents only` and offers `--lens all`. It no
  longer says `already has a verdict` when the store is empty: that sentence is
  only said when it is true.
- **The first close under the once-per-feature gate**: the feature's document
  recorded its base, the plan and the steps needed only their proof, and the
  closing commit demanded the one verdict for the diff the feature merges.

## v0.11.16 - 2026-10-25

The review asks once per feature.

- **The task doc records the commit the feature started from** (`Base:`): `start`
  reads HEAD and writes it, `taskdoc` parses and renders it, and a canonical
  rewrite does not report it lost.
- **With the mode on, the gate asks once**: the trees inside an open feature owe
  only their proof, and the tree that closes the feature owes the verdict. That
  verdict has to judge the diff the feature merges, not the closing document - so
  it must name the feature's base, and the message is the runnable
  `odachi review --base <sha>`.
- **Old documents keep the old rule**: a feature with no steps, or a document
  written before the base line, still asks per tree. `--require-review` asks for
  one tree; `--no-review` turns the mode off for one run.

## v0.11.15 - 2026-10-25

The review's answer belongs to the tree it judged.

- **Each group is filed under the tree the prompt named**: the run holds the
  candidate it read once, so a reviewer that edits the worktree cannot move the
  answer, split it across two trees or strand the lens that landed first.
- **A moved worktree stops the run**: the message names the file that keeps the
  answer, how many lenses landed, and the tree that exists now - those bytes ask
  for their own review. The paid answer stays as evidence of what was judged.
- **The project's own gate is on**: `.odachi/review.toml` says `on` locally, and
  CI keeps enforcing the fence and the proof with `--no-review`, because a
  verdict is evidence about one tree and lives in a store the tree ignores by
  design.

## v0.11.14 - 2026-10-25

A stopped review keeps what it already paid for.

- **Each model group's verdict is stored as it lands**: a reviewer that fails,
  times out or answers something that is not a verdict no longer throws away the
  lenses the earlier groups answered. The run says `saved 2 of 4 lenses` and names
  the ones still owed, with the command that asks for them.
- **`review --show` calls a half answer partial**: `review of <tree>: BLOCK
  (partial: 1 of 2 lenses)`, and the gate still blocks on the lens nobody judged.
  A partial verdict is not a review.
- **The store never replaces an answered lens**: a test pins the refusal, even
  when the second file also brings lenses the tree still owes.

## v0.11.13 - 2026-10-25

The review knows who judged it, and the human chooses who that is.

- **The verdict cannot come from the model that wrote the tree**: the proof
  records the model behind `--run`, the verdict records the one that judged, and
  `check --require-review` refuses the lenses the builder judged (`review_self`),
  naming the fix. It is disclosure, not identity: a model name can be lied about.
- **Each lens can name its model** in `.odachi/review.toml`: the review runs one
  reviewer per model group, so a cheap model carries the cheap lenses, and
  `review --show` prints the plan before anything is paid for. The verdict grows
  by lens — a second run adds what the tree still owes and never replaces an
  answer already stored.

## v0.11.12 - 2026-10-25

The release says which source built it.

- **Every archive carries a provenance attestation**: after the release is
  published, the workflow attests each archive named in the signed checksums
  with the repository, the commit and the tag that produced it.
  `gh attestation verify <file> --repo biggs-100/odachi` reads it without a key.
- **The chain has three links and the docs say what each proves**: the signature
  says who published, the attestation says which source built it, and the SBOM
  says what is inside. None of them says the source was good.
- **The attestation can be retried without republishing**: it runs after the
  release is public, so a failure there is fixed by running the workflow by hand
  on the tag; that run only attests.

## v0.11.11 - 2026-10-25

The release proves where it came from.

- **The checksums are signed without keys**: the tag workflow signs
  `checksums.txt` with cosign and the OIDC identity of the run, so there is no
  key to store, rotate or leak, and the release publishes one bundle
  (`checksums.txt.sigstore.json`) that holds the signature and its certificate.
  The installer still verifies `sha256` only.
- **Every archive ships an SBOM** (SPDX, by syft): what went into the file is
  published beside it.
- **The README and SECURITY say how to verify and what the chain does not
  prove**: the signature says who published, the SBOM says what is inside, and
  provenance is not published yet.

## v0.11.10 - 2026-10-25

The gate stops being ceremony: a red run says why, and a change cannot loosen the
policy it must obey.

- **A failed run keeps its whole output** in `proof/<feature>.failed.txt` —the
  tree, the command, the exit code and every line, including a timeout—, so the
  one-line verdict sends you to the evidence instead of replacing it. A green run
  removes the stale file, and a file the tool could not write is never named.
- **The fence only loosens with a new vision**: `check --fence-from` compares the
  non-goals of the base brief and every rule, path and dependency the base fence
  had. Dropping one blocks and the gate names it; adding is stricter and passes;
  a fence the tool cannot read blocks either way.
- **One workflow judges a tree**: `.github/workflows/gate.yml` runs on Linux,
  macOS and Windows, builds odachi from the base ref and uploads `proof/` even
  when it fails. `ci.yml` is gone, so no two files can disagree about the same
  tree.
- **Review pays for itself**: `review --show` answers whether this tree asks for a
  verdict and why, a documentation-only tree is not asked for ceremony, and the
  rule is one review, one correction, one re-review.
- **main only takes a gate that passed**: `.github/main-ruleset.json` requires the
  four checks, needs no approval from a second human and has no bypass list; the
  policy is a file in the repo, so a settings change can be reviewed.
- **A stranger can go from zero to a merged pull request**: CONTRIBUTING with the
  loop and the exact local command, issue forms, a PR template that asks for the
  proof, SECURITY and private vulnerability reporting, and a ruleset that does
  not demand a second person to merge.
- **The plan lands before the work**: `start` ends by telling the agent to commit
  the plan —brief, fence, profile and task doc with its steps—, and the drive
  skill makes that commit step two of the cycle. ADR 0028 records the three
  resets that paid for the rule.
- **The suite is deterministic**: no test reads state another test writes, the
  version line is pure, and the ldflags seam is pinned by reading the source
  instead of mutating the package.

## v0.11.9 - 2026-10-24

The gate can run in CI without trusting the change.

- **`check --fence-from <ref>`**: the fence is read from a git ref, not the
  worktree, so a change cannot loosen the policy it must obey. A missing file at
  a valid ref is no fence; a ref that does not exist blocks. The proof names the
  ref it used.
- **The CI recipe builds the gate from the base ref**
  (`.github/workflows/gate.yml`) and uploads `proof/` even when the gate fails.
- **`ODACHI_NO_SETUP=1` means binary only**: both installers skip `setup`, and
  `setup` and `init --global` refuse with the variable named, so a shared runner
  never gets a home door or a default agent.

## v0.11.8 — 2026-10-24

Installing odachi is enough.

- **`odachi setup` leaves the machine ready**: the bootstrap skill in
  `~/.agents/skills`, the home door for the agent clients found, and OpenCode's
  default agent. It runs from any folder and writes nothing in it.
- **The installer runs it**, so the user only installs and talks. The door and
  the bootstrap skill now say the agent runs `odachi init` and `odachi start`
  itself, asking permission before writing in a repository that is not the
  human's, instead of asking the human to type them.

## v0.11.7 — 2026-10-24

The global door is the default agent.

- **`odachi init --global` makes odachi OpenCode's default agent**: it writes
  `default_agent` in `~/.config/opencode/opencode.json` (or the `.jsonc` that
  already exists), creating the file with the published schema when there is
  none. A default the human picked before is named and left alone; a config that
  cannot be read safely is refused with the exact member to add by hand.
- **The edit never rewrites the file**: comments, key order and CRLF survive, and
  `doctor` notes when the door is installed but the config does not choose it.

## v0.11.6 — 2026-10-24

The gates read the worktree once.

- **`check` and `review` measure the candidate once**: the tree, the changed
  paths and the diff come from one git read instead of three, and the proof, the
  floor, the lens class, the prompt and the receipt reuse that value. A review
  drops from about 13 git processes to 6; `review --show` goes from 1029ms to
  351ms warm, and `check` from about 1009ms to 340ms.
- **No weaker gate and no new dependency**: the fence, the lenses and the
  coverage gate read the same bytes as before; a reviewer that edits the tree is
  still measured again before the verdict is filed. The suite wall is
  machine-bound: 23.8-24.6s in a quiet window, 25.6-36s under background load.
  The work removed is the honest signal; see ADR 0019.

## v0.11.5 — 2026-10-24

The reviewer inherits the session's model; review answers come from stdout, and
the proof keeps both streams.

- **`{model}` in `review --exec` is the model the session is using**: the
  reviewer judges with the same model you are talking to, so the verdict and the
  change come from the same eyes. The order is `--model`, then `ODACHI_MODEL`
  —the contract any host can set—, then the OpenCode session through
  `opencode session export`. A command without the placeholder runs exactly as
  before.
- **No fallback, and a flag that changes nothing is refused**: when `{model}` is
  asked for and no model resolves, the review stops before starting the reviewer
  and names `--model`; `--model` without `{model}`, or without `--exec`, is
  named instead of silently dropped. The receipt records the command that really
  ran, never the template.
- **`review --exec` reads the verdict from stdout**: a reviewer CLI's banner,
  warnings or ANSI on stderr no longer poisons the JSON answer. When the
  reviewer fails, the message shows stdout and stderr together.
- **The shell ports report the streams separately**: `check --run` still writes
  both into the proof — a failing test's stdout and its build errors are both
  evidence — while the review reads only the answer. This fixes a real failure
  found by dogfooding `opencode run`: the verdict was correct and the ANSI
  banner made it unparseable.

## v0.11.4 — 2026-10-23

The lens class can be raised by the diff's content: a concurrent or
credential-touching change to an ordinary file now asks for the four lenses.

- **`Assess` raises, never lowers**: the path class is the floor, and added
  lines that spawn concurrency (`go func`, `chan`, `sync.`, `atomic.`, `mutex`,
  `<-`) or touch secrets (`password`, `secret`, `token`, `api_key`,
  `private_key`) raise a focused candidate to full. A passive candidate (a
  document) is immune to prose, and no content lowers a class.
- **`review` and `check` share the assessment**: the prompt's lens list, the
  stored verdict's lenses, and the gate's per-file coverage demand all come from
  the same deterministic reading of the diff. The check port gained `Diff`.
- **Still deterministic and opt-in**: no model decides the class, and the
  human-owned review switch is untouched. See ADR 0017.

## v0.11.3 — 2026-10-23

Review receipts: a verdict now answers per file and per byte, and a corrected candidate pays only for what it changed.

- **Per-finding content receipts**: every finding and every clean pass carries
  the git blob id of the file it judged (path, blob, lens). The tool derives the
  blob from git; a reviewer-declared hash is overwritten. A finding whose file
  git cannot hash (deleted, or invented by the reviewer) is stored without a
  receipt, and the gate treats it as answering nothing.
- **Coverage is the gate's arithmetic**: with `--require-review`, every changed
  file whose bytes git can measure must answer each lens its path class
  requires — a finding, a clean pass, or a dismissal. A stale receipt, a
  missing row, or a verdict written before receipts existed blocks with exit 2
  naming `odachi review`; an approval the tool cannot prove is not used.
- **Potency is per blob**: storing a verdict inherits the standing rows of
  earlier verdicts whose blob still matches, so the fix loop re-reviews the two
  files you touched and inherits the rest. The prompt lists what is already
  carried, and a repeated finding is filed once.
- **Dismissals are first-class**: a finding refuted with evidence travels as a
  dismissed row with its reason and a fingerprint (path, line, lens,
  evidence). A re-raise of the same fingerprint stays dismissed; the verdict
  says what it discarded, and `--show` prints the reason. Dismissed rows answer
  coverage and never block.
- **A deterministic floor runs before any lens**: the diff names the added
  lines a finding may cite and the categories they touch (concurrency, secrets,
  network, failure, time). A causal BLOCKER or CRITICAL that cannot cite them
  is downgraded one tier before the verdict is stored — blocking is earned. The
  floor reports the path class; it does not change ADR 0010's lens selection.
- **Candidate diffs use the merge-base**: `Diff` and `ChangedPaths` compare
  against the fork point instead of the base tip, so another branch's commits
  no longer appear as deletions in the candidate. This is a behavior change for
  scripts that pinned the old two-dot diff.

## v0.11.2 · 2026-10-23

The version that adds a method for attacking a backlog, cutting delivery into reviewable PRs, writing Go tests, auditing skills, and speaking English in everything that is not chat.

- **English artifacts, docs and CLI**: the brief, task doc, `AGENTS.md` block,
  skills and CLI messages are English; the agent chat stays in the human's
  language. The old Spanish headers remain readable as aliases, so closed task
  docs and old briefs still parse, and a pre-commit hook installed before the
  migration is still odachi's: `init` backs it up and rewrites it in place.
  This is a breaking change for custom skills and scripts that pinned the old
  `Cuándo / Reglas / Nunca` sections or the Spanish CLI messages.
- **`triage`**: classifies each report by root cause, groups the ones that share a
  cause into one step, reproduces before fixing, and closes with the test that
  fails. It does not copy GitHub labels or the ODD grammar: it uses `odachi ask`,
  `odachi plan`, `tests` and `check --run`.
- **`pull-request`**: one work unit per PR, a 400-line budget, a single chain
  strategy (stacked or feature branch chain), an approved issue or `Refs`, and
  `odachi check --run` before review. The slug is `pull-request` because the skill
  format requires names of three characters or more.
- **`go-tests`**: complements `tests` with the Go pattern: a table with `t.Run`,
  `t.TempDir`, `testing.Short`, `teatest`, golden files, mocks at the edge and the
  focal package before the suite. It does not repeat the discipline of `tests`.
- **`skill-improve`**: audits a skill that is not used or grew. It starts with the
  trigger, requires observable rules, cuts at 60 lines, leaves one owner per rule,
  and sends you to `skills --check`/`--write`. The format is still validated by the
  binary.

## v0.11.1 · 2026-10-23

La versión que protege el contexto del agente principal y termina de limpiar el arranque.

- **`init --agents`**: `odachi init --agents opencode|claude|both` elige qué
  clientes reciben el agente nativo y la puerta del home. La elección queda en
  `.odachi/agents.toml`; `start`, `level` y `doctor` la respetan, y un `init`
  posterior sin flag la conserva. El default sigue siendo `both`, y los archivos
  del cliente que no elegís no se borran: sólo dejan de escribirse.
- **Subagentes nativos**: `init` escribe `.opencode/agents/odachi-worker.md` y
  `.opencode/agents/odachi-verify.md`, y sus equivalentes en `.claude/agents/`.
  El worker implementa un paso acotado; el verifier es read-only. `slices` manda
  a pasarles el task doc, el paso, las superficies de edición, los comandos y los
  paths exactos de las skills; vuelven con evidencia y ≤2k tokens. El padre
  conserva git, el gate y la visión.
- **`init --skills home`**: todas las skills en `~/.agents/skills`, sin copia en
  el proyecto. El default sigue siendo `project`. `doctor` cuenta y compara las
  dos ubicaciones, y no afirma que las skills ajenas del home coincidan.
- **`*.bak-*` ignorados**: `plan`, `ask --craft`, `start` y `level` dejan backups
  para `undo`; el bloque de `.gitignore` los mantiene fuera de git.
- **`start` sin TTY**: si el terminal muere en la primera pregunta, el mensaje
  nombra los flags que faltan en vez de "no pude leer la respuesta".
- **Review proporcional**: `check --require-review` ya no pide veredicto cuando
  el cambio es sólo documentación; el candidato pasivo no tiene lentes que
  responder. El clasificador de riesgo suma contratos públicos (`api`,
  `openapi`, `proto`, `graphql`, `sdk`), concurrencia (`lock`, `mutex`, `race`,
  `async`, `worker`, `queue`) y entrega (`.github`, `release`, `goreleaser`,
  `terraform`, `helm`, `k8s`, `pipeline`).
- **Modo de review del proyecto**: `odachi review mode status|on|off` escribe
  `.odachi/review.toml`; `check` lo lee, y `--require-review`/`--no-review` lo
  override por una corrida. Sin archivo, el default sigue siendo `off`.
- **Backups fuera de la vista**: las versiones que `undo` guarda antes de
  reescribir un artefacto viven en `.odachi/backups/`, con la ruta relativa del
  archivo. `undo` sigue leyendo los backups viejos al lado, y `undo --collect`
  los mueve con un rename que conserva bytes y fecha; la segunda corrida no hace
  nada. Los archivos fuera del proyecto conservan el backup al lado.
- **Timeout accionable**: un `check --run` que no termina sugiere duplicar
  `--timeout` en vez de repetir el mismo comando.
- **`init --global`**: la puerta del home es opt-in. `odachi init` ya no escribe
  `~/.config/opencode/agents/odachi.md` ni `~/.claude/output-styles/odachi.md`:
  instalar un agente `primary` en el selector de cualquier carpeta es una decisión
  del humano, y como efecto de `init` podía reemplazar el agente que la persona
  ya había elegido sin que lo pidiera. `odachi init --global` la instala para los
  clientes elegidos, y nada se borra: lo ya instalado sigue donde está. `doctor`
  nombra `--global` cuando la puerta falta o no coincide.
- **`doctor` ve la puerta global**: el chequeo 11 también compara
  `~/.config/opencode/agents/odachi.md` y `~/.claude/output-styles/odachi.md`.

## v0.11.0 · 2026-10-22

La voz vive en el bloque, el agente nativo la espeja, y el doctor ve lo que `init` dejó.

- **La voz vive en el bloque**: `AGENTS.md` termina con `## Cómo hablás`, y esa
  sección la escribe el binario. `odachi init` pone la voz de `novato` si todavía
  no hay perfil; `level --to <perfil>` cambia el perfil y la voz juntas, y `start`
  también, porque es el otro comando que decide el perfil.
- **El agente nativo es un espejo del bloque**: `init` escribe
  `.opencode/agents/odachi.md` y `.claude/output-styles/odachi.md` con las mismas
  reglas y la misma voz, para elegir odachi con Tab (OpenCode) o `/config` (Claude
  Code). Medido en OpenCode 2.1.3: la carpeta se lista como agente primario cuando
  el proyecto tiene `.git`; `mode/` también funciona, pero la documentada es
  `agents/`. `level --to` y `start` refrescan el espejo si ya existe; `doctor`
  avisa si dejó de coincidir. Las dos personas por perfil de la v0.10.0 quedan
  como restos: `init` las nombra y no las borra.
- **La puerta del home**: el mismo `init` deja `odachi` en
  `~/.config/opencode/agents/odachi.md` y `~/.claude/output-styles/odachi.md`, así
  que aparece en **cualquier** carpeta, no solo en la que corrió `init`. Es un
  despachador corto, no una copia de las reglas: si la carpeta tiene el bloque de
  `AGENTS.md`, lo lee y adopta su voz; si no, carga la skill `bootstrap` y guía
  para arrancar con `odachi init` y `odachi start`.
- **`doctor` pasa a once chequeos**: el 9 dice las dos verdades de las skills (el
  registro del proyecto y lo instalado en `.agents/skills`), y el 11 compara la voz
  del bloque con el perfil, y el agente nativo con el bloque.
- **Un proyecto nuevo arranca en `novato`**: `start` ya no infiere `senior` porque
  haya `.git`; `init` es justamente quien crea ese repo. Sin perfil escrito y sin
  brief, el default es `novato`. `senior` se gana con `odachi level --to`, o se
  infiere de un brief que la persona ya trajo.
- **La delegación tiene una política y un dueño**: `slices` gana sobre otras
  skills globales; `drive` manda a cargarla cuando el pedido no entra en una
  lectura; un escritor se delega solo por paralelismo real (unidades disjuntas) o
  por el context backstop, nunca por tamaño o cantidad de archivos. Se tomaron
  los triggers y el handoff acotado de gentle-ai, no su orquestador.
- **ODD-lite, sin cambiar el formato del task doc**: `drive` exige requisitos
  citados verbatim y un "Listo cuando" observable, `tests` con RED antes del
  código, el registro del paso delegado con `ask --craft` y la línea de riesgo de
  `commits`. No se adopta la gramática `Specs`/`Tasks`/`Log` de gentle-ai; la
  decisión está en el ADR 0008.
- **El instalador no depende de `Get-FileHash`**: si el cmdlet no existe —pasa en
  Windows PowerShell 5.1—, verifica el sha256 con `certutil`. Probado con las dos
  herramientas sobre la release real.

## v0.10.0 · 2026-10-22

Listo en un comando, y el agente sabe manejarlo.

- **`odachi init` deja el proyecto listo de una vez**: historial de git si faltaba,
  bloque de reglas en `AGENTS.md`, bloque de `.gitignore`, hook de pre-commit, las
  skills del proyecto y las dos personas. Ya no son dos comandos.
- **Skills en la ruta estándar**: `.agents/skills` en el proyecto y `~/.agents/skills`
  en el home, la convención cross-client que recomienda el estándar Agent Skills.
  `pack` gana `--scope project|home`, `--dest <carpeta>` y el pseudo-agente `standard`.
- **Personas generadas**: `novato` y `senior` en `.opencode/agents/` (se eligen con
  Tab) y en `.claude/output-styles/` (desde `/config`). La ceremonia la sigue
  decidiendo `.odachi/profile.toml`; la persona decide solo cómo habla el agente.
- **Skill `drive`**: el manual que el agente carga para manejar la herramienta —los
  verbos, el ciclo de una feature, qué significa cada exit— y la línea del bloque
  que lo obliga a cargarla.
- **Skill `bootstrap`** en el home: enseña a arrancar un proyecto donde todavía no
  hay nada, que es justo cuando no hay otro archivo que leer.
- **`doctor` con dos formas**: en una carpeta que no es un proyecto responde una
  situación y un paso (`init`, después `start`); en el resto, los diez chequeos.
- **El bloque de `AGENTS.md` dice qué es odachi**, quién decide qué y dónde está el
  contexto; y quedó fijado byte a byte por un test.
- `pack --json` cambia de forma: las filas son por destino e incluyen `agents: []`.
- `doctor --json` gana `lines`.

## v0.9.1 · 2026-10-21

- La línea de cierre de `init` deja de asumir que el humano commitea: el que guarda
  el avance es el agente.

## v0.9.0 · 2026-10-21

- **`init` crea el historial de git** cuando falta, y lo explica en castellano llano.
  Antes se negaba con «corré git init» a alguien que no sabe qué es git.
- Sin git en la máquina sigue bloqueando, con una frase que dice qué instalar.

## v0.8.0 · 2026-10-21

- Tres skills nuevas para cerrar el currículum del que construye: `commits`,
  `writing` y `skill-craft`. Ocho skills, todas bajo el cap de 60 líneas.
- El registro de skills pasa a preguntarse al payload y al directorio: cambiar el
  contenido ya no obliga a editar un test.

## v0.7.1 · 2026-10-21

- La regla de delegación queda con presupuesto medible (~3 lecturas o ~10k tokens)
  y retorno acotado (≤2k tokens, evidencia `path:line`), y el trigger se amplía.

## v0.7.0 · 2026-10-21

- La mitad de delegación de un orquestador vive en la skill que ya parte pedidos:
  delegar por razón, pasar el task doc por path, verificar contra el brief y no
  contra el resumen, y no delegar nunca la decisión de visión.

## v0.6.1 · 2026-10-21

- El doctor deja de mentir en dos casos medidos: un worktree (`.git` es un archivo)
  ya no se reporta como «no hay repositorio», y un perfil inventado sin `extends`
  ya no valida en verde.

## v0.6.0 · 2026-10-21

- **`doctor`**: diez chequeos de salud, de solo lectura, cada uno con el comando que
  lo arregla.
- **`bench`**: ocho recorridos que clasifican cada bloqueo (in-band, out-of-band,
  templated, interactive, dead end) con ratchet: un dead end hace fallar la corrida.

## v0.5.0 · 2026-10-21

- **Las cuatro lentes 4R** con selección por evidencia: sin lentes para documentos,
  `reliability` para lógica, las cuatro cuando el cambio roza algo que puede lastimar.
- **Refutador**: un `BLOCKER` causal solo se destraba citando la línea del diff que
  lo desmiente. Lo que no se puede citar, no se refuta.

## v0.4.0 · 2026-10-21

- **`review`**: veredicto de diseño por árbol, content-addressed en
  `.odachi/reviews/<hash>.json`. La aprobación no puede flotar porque el nombre del
  archivo *es* el estado del código.
- `check --require-review` opcional: el review como compuerta.

## v0.3.1 · 2026-10-21

- `init` avisa cuando `odachi` no resuelve desde un shell: una regla que el agente no
  puede ejecutar es peor que ninguna.

## v0.3.0 · 2026-10-21

- **OpenCode** como destino de las skills, con destinos por alcance (proyecto vs home)
  y la lista de agentes soportados.
- `undo` respalda lo que reemplaza y se niega a elegir por vos cuando hay más de un
  candidato; `plan` agrega y cierra pasos sin editar Markdown a mano.

## v0.2.0 · 2026-10-21

- **`pack`**: las skills llegan al directorio nativo de cada agente, sin borrar nada,
  con respaldo de lo que difiere.
- Registro generado de skills, validador y creador.

## v0.1.0 · 2026-10-21

- Primera versión que se instala: `start`, `ask`, `level`, `summary`, `check`, `init`,
  `--version`, hook de pre-commit, instaladores `sh` y `ps1`, y seis binarios.



