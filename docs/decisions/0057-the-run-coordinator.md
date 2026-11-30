# 0057 - The run coordinator is a thin sidecar

Status: accepted — Date: 2026-11-27 — Feature: 0365
Supersedes in part: [ADR 0007](0007-delegation-policy.md) (delegation is recorded, not only policy) and [ADR 0032](0032-organic-pdd.md) (a thin sidecar orchestrator may exist)

## Context

ADR 0007 refused an orchestrator: `slices` owns delegation, the parent owns the
work, and the binary only enforces the gate. ADR 0032 kept that refusal while
taking gentle-ai's discipline. Both decisions were right about the machinery
they saw: an always-on 180-line orchestrator, a second grammar of spec/task/log,
Engram mirrors, consent envelopes and a fleet of specialized agents would make
odachi a second gentle-ai, which is the opposite of the product.

What the refusals did not solve is that a managed attempt is invisible. When an
agent dispatches a worker, odachi cannot say which bytes were authorized, which
grant and session ran, which model answered, whether the candidate moved, or
whether a retry is the same intent or a second spawn. The grant, proof, verdict
and check authorities exist, but nothing joins them into one local record.

The human asked for orchestration like gentle-ai. The useful part is not the
router: it is the enforceable attempt. This ADR takes that part as a **thin
sidecar** around the authorities odachi already has.

## Decision

### Boundary

`internal/domain/run` is a pure domain. It reads no clock, disk or network and
starts no process; instants arrive as canonical strings, identities arrive
parsed, and applying a command returns a new value plus the event that explains
it. The domain never imports an adapter, and no adapter may reach into it except
through its exported values.

A run belongs to exactly one step of one task document: the canonical path, the
SHA-256 digest of the document, the step id (`T1`), the requirement it cites
(`R1`, empty when it cites none) and the opaque step identity. The digest is
stored and never recomputed: a document whose bytes moved invalidates the run
instead of silently rebasing it.

The run also holds the candidate (base and tree), the authorized edit surfaces,
the authorized verification commands, the policy revision in force, the
wall-clock bound one attempt may run (at most 24 hours; zero is refused) and the
authorization mode: `change` work may dispatch a writer, `read-only` work may
not. A run without a surface, a command, a digest, a policy revision or a mode
is not authorized work and never starts.

### Why a sidecar replaces the two refusals

ADR 0007 is superseded on one point only: delegation stops being policy with no
record and becomes a managed attempt when the human asks for one. The triggers,
the context economy, the bounded handoff and verification-proportional-to-risk
stay as ADR 0007 wrote them. ADR 0032 is superseded on the same point: organic
PDD keeps the shape/declare cycle, the growing plan, ceremony by blast radius
and the independent verifier; it loses only the sentence that says no
orchestrator may ever exist.

Both ADRs rejected machinery. This ADR adds the smallest thing that makes an
attempt enforceable and keeps every heavier idea out: no second task grammar,
no Engram mirror, no consent envelope, no lineage, no bench budget, no
specialized fleet. Run, step and attempt are three values, not a product.

### Organic delegation

The coordinator records ODD's phases and routing facts as values; it does not
run the router. Whether the work is understood, resumable or contained is a
prompt judgment written down as a fact, and the domain enforces only the
mechanical consequences of those facts.

| Phase | What the record says |
| --- | --- |
| `authorize` | the work is allowed to start |
| `explore` | enough code and requirements were read to decide |
| `resolve` | research was recommended or the one blocking question was asked |
| `classify` | small or substantial, and the route |
| `track` | the durable plan exists |
| `implement` | the work runs |
| `close` | evidence and the next step are reported |

The mechanical consequences:

- **Small stays inline.** Understood, contained risk and resumable, with no
  pending decision, is small. A routing that delegates small work is refused;
  the small run closes with `finish-inline`, writes no managed attempt, and the
  external gates remain its close evidence.
- **Tracking follows lost resumability.** A routing that is not resumable must
  record the `track` phase or later. A run that cannot be recovered owes the
  plan before it proceeds.
- **A pending decision blocks implementation.** A routing with a pending human
  decision cannot sit in `implement` or `close`; a worker dispatch, an inline
  finish and a `Ready` run are refused until the decision is answered.
- **Read-only cannot write.** A read-only authority may plan, explore, review
  and verify; it may never dispatch a worker, and it never opens a correction.
  After a failed review or verification it can only block or cancel, so its
  candidate never moves.

The routing facts are a closed record, not free prose:

| Fact | Field | Decided by |
| --- | --- | --- |
| evidence spent | `Evidence{Calls, Lookups, Output, Context}` | policy; the domain bounds each count |
| understood | `Understood` | policy |
| contained risk | `ContainedRisk` | policy |
| resumable | `Resumable` | policy; the domain requires tracking when false |
| pending decision | `PendingDecision` | the human |
| named risks | `Risks` (data, security, contract, concurrency, delivery, no-test) | policy |
| route and evidence | `Route{Kind, Reason, Trigger}` | policy; the domain validates the rule |

The delegation reason is the named trigger, never a quantity:

| Reason | Actor | May write | Rule |
| --- | --- | --- | --- |
| `mapping-exploration` | explorer | no | launches a read-only explorer, never a writer |
| `independent-parallelism` | worker | yes | only for independent units with disjoint surfaces |
| `context-backstop` | worker | yes | only for the long-session context backstop |
| `per-action-verification-review` | reviewer or verifier | no | one read-only unit, its own grant and session |

A writer needs one of the two writer reasons. File count, changed-line count,
price and perceived complexity are not fields and never fire a trigger. Mapping
and per-action reasons launch a read-only role; a writer mission under either is
refused.

A delegated attempt carries a **mission**: the mechanical contract the actor
reads. Its role derives its permissions, so a caller cannot grant edit rights to
a read-only role and no role may delegate. The parent keeps git, the gate and
the seam.

| Mission part | Field | Rule |
| --- | --- | --- |
| role | `Role` | worker, explorer, reviewer or verifier |
| permissions | derived from the role | a worker edits and runs; the others read and run; none delegates |
| surfaces | `Surfaces` | at least one exact repository-relative path; no glob, root, absolute path or traversal |
| commands | `Commands` | at least one canonical verification command |
| skills | `Skills` | at least one resolved `SKILL.md` path |
| return bound | `ReturnBound` | 1..8192 approximate tokens |

The mission is not a second authorization. It narrows what the run already
authorized and gives the actor the exact paths, commands and skills it needs:
every mission surface and command must already appear in the run's authority,
and a mission that widens either is refused. `odachi delegate` refuses a mission
that does not satisfy it, and the leased worktree enforces the surfaces at the
point of writing (feature 0366 T6).

Each dispatched attempt records the mission it actually received, and the domain
derives it by role. A worker runs the recorded delegated mission verbatim; an
explorer, reviewer or verifier runs a role-correct mission over the authority's
surfaces and commands with the recorded resolved skills and return bound, so a
read-only actor can never inherit the writer's contract. A dispatch that carries
any other mission is refused, and a settlement cannot rebind one.

### State machine

```
Authorized ── plan ──▶ Planned
Planned ── dispatch(worker) ──▶ Running ── settle(succeeded) ──▶ Verifying
Verifying ── pass-verification ──▶ Reviewing
Planned ── dispatch(reviewer) ──▶ Reviewing
Reviewing ── dispatch(reviewer) ──▶ Reviewing ── settle(succeeded) ──▶ Validating
Planned ── dispatch(verifier) ──▶ Validating
Validating ── dispatch(verifier) ──▶ Validating ── settle(succeeded) ──▶ Ready
Planned ── dispatch(explorer) ──▶ Planned ── settle(explorer) ──▶ Planned
Planned ── reclassify(new routing) ──▶ Planned
Planned ── finish-inline ──▶ Ready
Running, Reviewing, Validating ── settle(failed) ──▶ CorrectionRequired
Running, Reviewing, Validating ── settle(failed after the one cycle) ──▶ Blocked
CorrectionRequired ── correct(new candidate) ──▶ Planned
```

| From | Command | To |
| --- | --- | --- |
| `authorized` | `plan` | `planned` |
| `planned` | `dispatch` (worker) | `running` |
| `planned` | `abort` | `blocked` |
| `planned` | `dispatch` (explorer) | `planned` |
| `planned` | `dispatch` (reviewer) | `reviewing` |
| `planned` | `dispatch` (verifier) | `validating` |
| `planned` | `settle` (explorer) | `planned` |
| `planned` | `reclassify` (validated routing) | `planned` |
| `planned` | `finish-inline` | `ready` |
| `running` | `settle` succeeded / failed | `verifying` / `correction-required` |
| `verifying` | `pass-verification` | `reviewing` |
| `reviewing` | `dispatch` (reviewer) | `reviewing` |
| `reviewing` | `settle` succeeded / failed | `validating` / `correction-required` |
| `validating` | `dispatch` (verifier) | `validating` |
| `validating` | `settle` succeeded / failed | `ready` / `correction-required` |
| `running`, `reviewing`, `validating` | `settle` failed after the one cycle | `blocked` |
| `correction-required` | `correct` | `planned` |
| any non-terminal | `block`, `cancel`, `invalidate` | `blocked`, `cancelled`, `invalidated` |
| any terminal | any command | refused |

- `Planned` dispatches the role its delegated mission names. A worker moves to
  `Running`; a reviewer or verifier starts its read-only state; an explorer
  stays in `Planned` and settles back there for re-classification. Read-only
  authority therefore reviews and verifies without ever dispatching a writer.
- `Planned` also accepts `finish-inline` for an inline route. It records the
  candidate the inline work produced: a change run promotes it, a read-only run
  must name the authorized candidate. It writes no attempt, grant, session or
  verifier, and reaches `Ready`. The external `odachi check`, proof, review and
  verification gates remain the close evidence for inline work.
- `Planned` accepts `reclassify`: the mapping explorer settled back for exactly
  this, and the command replaces the route with a validated new routing. The new
  mission must still sit inside the authority and a writer still needs its named
  reason, so re-classifying cannot widen what the run may touch. It is refused
  while an attempt is pending and keeps the CAS and idempotency rules every other
  command obeys.
- `Running` settles a worker: success moves to `Verifying`, failure to
  `CorrectionRequired`.
- `Reviewing` and `Validating` dispatch one reviewer or verifier and settle it.
  A succeeded reviewer moves to `Validating`; a succeeded verifier moves to
  `Ready`; either failure opens the correction cycle.
- `CorrectionRequired` accepts only `correct`, which takes a new candidate with
  the same base and a different tree, or a terminal command. A read-only run
  cannot correct; it blocks or cancels.
- A failure after the one cycle settles and blocks. The failed attempt, its
  observed model and its instants stay recorded, and the run carries the
  canonical correction-budget reason for the human; it never leaves a pending
  attempt behind and never opens a second cycle.
- `Ready`, `Blocked`, `Cancelled` and `Invalidated` are terminal. Terminal
  dominance is literal: every command on a terminal run is refused, including
  cancel and block, and no command reopens a completed grant.
- The transition table in `Allowed(state)` and its twin in `Apply` are the only
  definition of legality, together with the per-command guards: what payload each
  command must carry, which route and mode the run holds, and which mission a
  dispatch derives. `Apply` consults the table before the transition and the
  guards during it, so the documented table and the behavior cannot drift.

`Ready` is readiness for the existing odachi gates: proof, review, verification
and check. A delegated run reaches `Ready` only with a succeeded verifier
attempt on the current candidate; an inline run reaches `Ready` through
`finish-inline` and has no fabricated attempt. The command vocabulary contains
no deliver, commit, push, merge, tag, release or install kind, so the run cannot
express delivery authority even by mistake.

### CAS and idempotency

Every command carries the run identity, the expected revision and an
idempotency key. The store compares the expected revision before it appends; a
stale revision is refused, and the event records both the revision it applied to
and the revision it produced. A reader can therefore prove the log is one
contiguous chain, and a writer can never append over a revision it did not read.

The key is the caller's identity for the intent. The domain refuses a key the
run already used, which is what stops a retried dispatch from spawning a second
attempt. Reconciliation happens before the append, in the store: a repeated key
is looked up and its recorded attempt or event is returned. An outcome the store
cannot resolve is not replayed blindly; it blocks the run for a human decision.

The domain also refuses duplicate attempt identities and any command or attempt
that names another run. Evidence that names another candidate is refused at the
moment it is recorded, so a verdict, a receipt or a worker output can never be
attributed to bytes it did not read.

### The aborted dispatch

A managed dispatch creates its lease before it can append its attempt: the
grant, the session and the binding all happen first. A failure in that window
used to leave a lease the journal did not explain, so a retry could not tell
whether it was the same intent or a second spawn. The durable abort closes that
hole without weakening the attempt.

An `abort` command is one dedicated event, separate from `Attempts`. The domain
refuses an attempt without a grant and a session, and it keeps that invariant:
every `Attempt` in a run still names authority that existed. The abort is the
record of a dispatch that never reached authority, and it carries:

| Part | Field | Why |
| --- | --- | --- |
| run and key | `Run`, `Key` | the caller's intent, exactly as dispatched |
| attempt identity | `Attempt` | derived from the run and the key, never random |
| failure stage | `Stage` | `grant-issue`, `grant-claim`, `start-fresh`, `session`, `bind-session`, `dispatch-append` |
| reason | `Reason` | one bounded canonical line: the stage and the cause |
| lease identity | `Lease` | the canonical identity the lease domain derives from run and attempt |
| lease binding | `Owner`, `BaseCommit`, `BaseTree`, `Surfaces`, `CreatedAt` | the exact lease the cleanup must recognize |
| occurrence | `OccurredAt` | when the abort was recorded |
| optional authority | `Grant`, `Session` | present only when the failure happened after they existed |

The attempt identity is **deterministic**: `AttemptIDFor(run, key)` hashes a
domain tag, the run identity and the key, length-prefixed. The same run and key
therefore always name the same attempt and the same lease, so a retry meets the
lease's no-replace fence instead of allocating a second checkout. `NewAttemptID`
is reserved for callers that need an opaque identity with no intent behind it.

`abort` is accepted only from `Planned`, because that is where a worker
dispatch would have started. It leaves the candidate, the corrections and the
attempts exactly as they were, sets the block reason to the abort reason and
moves the run to `Blocked`. Terminal dominance applies: nothing reopens it.

#### Failure order

The order is the contract, and it is the same for every pre-append failure:

1. Append the abort while the journal is still the planned revision the dispatch
   read.
2. Fail the grant, best-effort, with a detached context.
3. Only after the abort is durable, close the exact lease the abort names.

| Situation | Journal | Lease | Result |
| --- | --- | --- | --- |
| pre-append failure, same Planned revision | exact abort appended | revoked, then closed | `Blocked` with the abort |
| abort append fails or its outcome is unknown | reconciled only | preserved | `Blocked`; a retry reconciles |
| initial append CAS conflict, key absent | foreign revision kept | preserved, no rebase | `Blocked`; never respawned |
| initial append I/O or unknown, same revision | one abort attempt | closed only if it lands | `Blocked` with or without the abort |
| initial append I/O or unknown, dispatch recorded | the recorded attempt | preserved, pending | `Blocked`; no respawn |
| initial append I/O or unknown, abort recorded | the recorded abort | closed on replay | `Blocked`, replayed |
| same key retried, lease held, key absent | reconciled only | preserved | `Blocked`; no second lease |
| same key retried, abort recorded | the recorded abort | cleanup retried only | `Blocked`, replayed |

A retry of the original key spends no lease, grant, session or prompt: it
reconciles the key, returns the durable abort and retries only the cleanup that
did not finish.

#### Schema compatibility

The run journal writes **schema 2** and reads **schema 1 and 2**, with no
migration and no rewrite. The abort is an optional field: a schema-1 document
re-encodes byte for byte because the field is absent, and a schema-1 document
that carries an abort is refused as corrupt instead of read as compatible.
Replay re-encodes each revision at the schema that revision was published with,
so a schema-1 journal still proves its own bytes. An older binary that speaks
only schema 1 refuses a schema-2 record as unknown, which is the intended
failure: it must not read new evidence as an older shape.

The abort participates in every proof the journal already has: it is part of the
snapshot, the link duplicates it, `crossCheck` requires the two halves to name
the same abort, and the link hash covers it.

#### Cleanup authority

Lease cleanup no longer accepts "the attempt settled" as its only proof. It
proves one durable record dead when either a terminal attempt outcome exists or
the journal recorded an abort whose **whole** lease binding matches the record it
inspected: run, attempt, lease identity, owner, base commit and tree, surfaces
and creation instant. `Close` and `Recover` preserve a foreign or changed
record; a boolean settlement check was not enough to tell an aborted lease from
a live one.

Because the abort is a `Blocked` run, status shows the block reason and the
abort with zero attempts, events carry the abort payload, and `next` names
`recover` — never a dispatch.

### Worker lease versus immutable candidate
A worker attempt is dispatched into a leased worktree: it may edit inside the
authorized surfaces and its output tree may differ from the candidate it was
handed. A successful settlement makes that output tree the run's candidate, and
its provenance is recorded as a successful worker output; a failed worker leaves
the candidate where it was. Only a successful worker or an explicit correction
may introduce a candidate, and validation refuses any other tree.

A reviewer or verifier is handed the current candidate and may not move it: at
dispatch and at settlement its attempt must name that candidate, and its output
tree must equal it, including when it fails. A settled review or verification
never omits the tree it read. Settlement must repeat the grant, session, runtime,
planned model and candidate of the dispatch, so a settlement cannot rebind an
attempt to other authority or to another tree; no two attempts in a run may
share a grant or a session.

A correction is bounded to one cycle. Entering `CorrectionRequired` consumes the
cycle; a failure after it settles, records its attempt and blocks the run with
the canonical correction-budget reason instead of opening a second cycle. The
corrected candidate keeps the authorized base, gets a different tree, and every
later attempt is fresh.

### Model policy

The planned model is optional: a human may omit `--model`, and OpenCode then
resolves its own default. The observed model is a fact the tool records when the
attempt settles, and a settled attempt must carry it. A planned and an observed
model that name different identities stay visible as a mismatch without changing
any verdict. The variant (`#high`, `#low`) is effort metadata, not identity, so
two variants of the same provider and model are the same actor. The one alphabet
is the review domain's: a model replaces `{model}` inside a command, so a space
or a semicolon is refused at the edge.

### Recovery

A run reconstructs from its events. An ambiguous dispatch is a run blocked with
its pending attempt preserved, the canonical reason it was blocked kept on the
run and in the event, and `odachi run status` naming the decision, never a silent
respawn. A foreign, truncated or hash-mismatched event fails closed before it can
be applied. Treating a blocked or invalidated run as history and starting a new
run is the recovery; reopening a terminal run is not.

## What this does not do

- It does not deliver anything. Commit, push, pull request, merge, tag, release
  and install remain human decisions under ordinary repository policy.
- It does not replace `odachi check`, the proof, the verdict, the sealed receipt
  or the grant journal. It reuses them.
- It does not add a second way to start a model, a remote execution path, an
  automatic retry loop or a background daemon.
- It does not make the domain impure. No disk, network, clock, CLI or adapter in
  T1; storage and leases arrive in later slices with their own evidence.

## Consequences

- A managed attempt has one local record that names its authorization, its
  bytes, its authority and its outcome. That is the part of gentle-ai's
  orchestration odachi can enforce without becoming gentle-ai.
- Legacy task documents, verdicts and `--exec` remain readable and explicitly
  unmanaged; nothing about an existing project changes until it starts a run.
- The cost is one more artifact to keep honest. The mitigation is the same as
  every other odachi store: expected-revision CAS, fail-closed recovery and a
  proof per step.
