# What gentle-shell taught us

Read on 2026-12-18 from `C:\Users\USER\Desktop\herramientas\gentle-shell`, package
`gentle-pi` v5.4.0. Read-only: nothing there was run or changed. This page keeps the
comparison and the improvements it suggests; the next feature decides which one starts.

## What gentle-shell is

gentle-shell is a TypeScript coding-agent workspace built on Pi: an ODD harness, a large
desktop/terminal UI, RPC/voice surfaces, profiles, memory, permissions, and review
integration. It is much wider than odachi. Where it is stronger for odachi's method is
not breadth but **the engineering around frozen candidates, independent verification,
measured prompt budgets, and resumable session state**.

## What is genuinely strong

- **Frozen candidate views are real, not prompt policy.** Review materializes an immutable
  view from Git objects (`git clone --shared --no-checkout` plus checkout index), with a
  base tree, candidate tree, changed-path manifest, materialized tracked symlinks, no
  source worktree registration, and private permissions/ACLs. The reviewer reads bytes that
  cannot move (`review-integration.md`, `native-authority-architecture.md`).
- **Verifier scratch rebuilds a faithful workspace cheaply.** `scripts/prepare-verifier.mjs`
  holds HEAD/index/staged/unstaged tracked bytes, baseline, symlinks and submodules; links
  ignored dependency directories (`node_modules`, `.venv`, `vendor`) with Windows junctions
  and retargets workspace/editables; skips and lists sensitive paths; enforces file/byte/
  time limits and emits a receipt (`delegated-verification.md`).
- **Probes run in a bounded clean environment.** `scripts/run-probe.mjs` uses an explicit
  environment allowlist, toolchain locations and Windows system roots, watches output and
  process-tree CPU, kills/restarts a stalled command once, and returns an exit-124 receipt
  so a blocked probe becomes `unverified` instead of hanging.
- **Verification evidence depends on the kind of change.** External tools are reproduced;
  prompt/contract text is compared sentence-by-sentence to baseline; a user-reported fix is
  run with the exact failing command on baseline and candidate; setup/infra failure is
  distinct from a code finding and has its own bounded correction (`delegated-verification.md`).
- **Review and correction are bounded and fail closed.** The reviewer selection comes from
  user-owned routing with no silent model fallback, request intent can be frozen as a file
  and hashed into authority, non-blocking findings travel separately from correction
  findings, and correction scope is bounded (`min(200, ceil(original/2))`) with a targeted
  validator (`review-coordinator.md`, `review-request-context.md`).
- **Profiles and continuity survive sessions deliberately.** A session freezes its startup
  profile or records an explicit snapshot, replay is corroborated against disk, and full
  memory/document reads happen at recovery while intact continuations reuse settled state
  (`session-profile-format.md`, `work-continuity.md`).
- **Instruction cost is measured.** The prompt assembly has byte ceilings pinned by a fixed
  fixture, rarely used tools are hidden behind code mode, and context/exploration thresholds
  emit one bounded notice instead of silently becoming huge (`prompt-budget.md`,
  `readme-reference.md`).
- **Observability is read-only and private.** Interactive sessions publish a private
  per-session JSON heartbeat with atomic replacement, stale thresholds, title sanitization
  and symlink/permission refusal; connection health is distinguished from configured tool
  counts (`agent-status.md`, `mcp-status.md`).
- **Sensitive paths are a hard line.** A sensitive-path guard remains even in the most
  permissive mode; verifier preparation skips and lists those files, prompt request files
  reject them, and diagnostics redact credentials/URLs/home paths.

## What worries (and should not be copied)

- The product surface is huge: UI, desktop RPC, web Tower, voice, notifications, multiple
  runtimes and a large permission classifier. Odachi's value is one offline Go binary with
  a small gate; each surface adds failure modes.
- Auto-permission runs another model call per action and adds latency/cost; odachi's human
  gates and offline stance do not need that.
- Telemetry, provider fast tiers, cloud memory/Engram dependencies and a 30-root skill
  discovery engine conflict with odachi's no-network/no-daemon/plain-file design.
- "Review outcome is informational and delivery is ordinary policy" is right for a
  transport package but would dilute odachi: odachi **is** the review/proof gate.
- Engineered copy limits, sockets and carefully bounded claim payloads show rigor, but
  also show how much machinery a large harness needs; odachi should take the principles,
  not recreate the platform.

## What to take, in order

### 1. Frozen candidate view and dependency-aware verifier scratch (0509)

Odachi already has proof tied to an exact tree and frozen review/verify copies, but the
copy is a mutable temp archive policed by prompt text and it lacks installed dependencies.
Gentle-shell shows the stronger contract:

- materialize review/verify/checks from Git objects as a shared, read-only view with a
  manifest and tracked-symlink policy, not a full copy;
- build verifier/checks scratch with linked dependency directories (`node_modules`,
  `.venv`, `vendor`), workspace/editable retargeting, sensitive-path exclusion and a
  receipt of what is linked, skipped or missing;
- keep links read-only, refuse escapes/symlink roots/unsupported histories, and report
  missing prerequisites as `unverified` rather than pretending the candidate is complete;
- share one materializer so review, verify and declared checks cannot disagree about the
  candidate bytes;
- make cleanup safe and quiet: owned temp roots, process identity, no symlink following,
  no foreign directory removal, and a later sweep for leftovers.

Why it pays: no more prompt-only confinement, no more “cannot run a probe without a
compiler/package manager”, faster Windows runs, and less leftover-handle friction.

### 2. Clean probe runner with a real stall verdict

Add a bounded probe runner used by verify/check/undo: explicit environment allowlist plus
toolchain/system roots, output and process-tree CPU watchdog, one bounded restart, and a
typed receipt retained in the evidence. A probe that stalls reports `unverified` with its
command instead of consuming the whole verification budget, and user credentials in the
parent environment stop leaking into verifier subprocesses.

### 3. Sensitive-path policy for prompts, scratch and evidence

Adopt gentle-shell's concrete sensitive-path idea (`.env`, `.ssh`, keys, `auth.json`,
`secrets/`, cloud credential files): omit and name skipped files in candidate views and
verifier scratch; reject request/evidence files that resolve into those paths; redact
home paths and credential-shaped values from diagnostic/status lines. This is a boundary
around inputs, not a claim of a sandbox.

### 4. Verify by change kind, with a baseline and a receipt

Make `verify` evidence depend on what changed: external tool/environment changes reproduce
the real case; contract/skill/AGENTS text compares changed sentences against the base;
fixes for reported failures run the exact failing command on baseline and candidate. Keep
setup/prerequisite failure separate from code refutation, and require the answer to list
the exact checks left unrun. This turns the verifier from “focused probes” into a policy
that catches fixture mismatches.

### 5. Correction budget and targeted validation

Odachi already has two correction rounds and `--since`. Add the line-budget idea from
gentle-shell (`min(200, ceil(original/2))` authored lines for a correction) and a
targeted validation lane that rechecks the corrected findings plus what moved, while
preserving prior passes. Ask with `--because` when a correction needs more scope, rather
than paying a full re-review for a small correction or letting it sprawl.

### 6. Continuity and status that survive the chat

Generate a truthful resume document from the task doc, proof tree, verdict and open
question (today `docs/next-session.md` stayed at v0.78 while v0.81 was installed), and
have `doctor` flag it stale. Keep task-doc vs. brief structure: full reread on recovery,
targeted changed lines after a confirmed update. A private atomic status/heartbeat file
under `.git/odachi/` for long proof/review/verify runs would also let `doctor` name a dead
or stuck run without adding a daemon.

### 7. Prompt budgets and multi-client skill collisions

Pin a byte-budget regression for odachi's always-on AGENTS + skills block and review
prompt with a fixed fixture, as gentle-shell does. Extend `doctor` to report skills that
shadow each other across supported client roots (`.claude`, `.config/opencode`,
`.commandcode`, `.agents`, home roots) with precedence, while keeping odachi's shipped
skills as the source of truth. This is diagnostics, not a new discovery engine.

## What not to take

- Desktop RPC, web Tower, GPUI, voice, notifications and visual design surfaces.
- Telemetry, provider fast tiers, auto-update without consent, or a model-classifier
  permission runtime.
- Engram or any daemon/cloud memory dependency.
- A giant skill registry/watcher or a multi-runtime plan; odachi should keep one binary,
  plain-text artifacts and the gate as the authority.
- Weakening review outcomes to “informational” delivery advice.

## What was read

`README.md`, `package.json`, `docs/readme-reference.md`, `docs/review-coordinator.md`,
`docs/review-integration.md`, `docs/native-authority-architecture.md`,
`docs/delegated-verification.md`, `docs/permission-modes.md`,
`docs/session-profile-format.md`, `docs/work-continuity.md`,
`docs/odd-preparation-continuity.md`, `docs/prompt-budget.md`, `docs/agent-status.md`,
`docs/mcp-status.md`, `docs/review-request-context.md`, `docs/review-windows-acl.md`,
`docs/windows-enterprise-readiness.md`, `docs/fast-mode.md`, `docs/ci-performance.md`,
`docs/render-cache-performance.md`, `docs/rdd-odd-friction-triage-2026-11-07.md`, and the
odachi artifacts those map to. No command was run in gentle-shell and no file there was
changed.
