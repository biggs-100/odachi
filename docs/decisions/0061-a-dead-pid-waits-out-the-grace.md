# 0061 - A dead pid waits out the grace

Status: accepted - Date: 2026-12 - Feature: 0489
Supersedes in part: [ADR 0002](0002-write-lock.md) — the rejected pid-liveness
check below reverses that one bullet; the rest of 0002 stands.

## Context

ADR 0002 rejected a pid liveness check: portable process inspection did not
exist, a pid can be reused, and the file's age "is the same fact everywhere".
The age rule has one blind spot that cost a real incident (NEW-2 in 0489): a
review run killed by a server restart leaves a lock whose writer is gone. Its
mtime then ages on nobody's heartbeat, and every later command refused for ten
minutes with "another odachi run is writing … delete it by hand" — a human had
to verify the pid dead and delete the file before the project moved again.

Whether the lock should also record the writer's hostname was settled by the
human-confirmed criterion for this feature: a dead pid is named with pid and
registered host. The token buys message evidence only — hostname equality
never proved a shared pid namespace (WSL inherits the Windows computer name),
so it must never shorten the grace. Its compat cost is in the safe direction:
an older binary, whose reader requires exactly the three fields of 0002,
reads a four-token lock as content it cannot read and falls back to the full
age rule — it never takes a lock early on evidence it does not have. Newer
readers tolerate three or four fields; a fifth is not a lock line.

## Decision

- **A pid the probe cannot find is evidence, acted on only after the grace.**
  When the lock's pid is proven gone on this machine, the run refuses with a
  sentence that says exactly that — gone here, taken over once the lock is
  older than `GoneGrace` (StaleAfter/2, two heartbeats), or deletable by hand
  by a human who knows the writer is dead. Past the grace the lock is taken
  over, announcing the dead pid. The grace is the namespace-proof part: a
  writer alive in any namespace keeps beating its heartbeat through the
  filesystem, so its lock never outlives the grace while it lives.
- **Permission denied counts as alive.** The probe (signal 0 on Unix,
  `OpenProcess` with `PROCESS_QUERY_LIMITED_INFORMATION` on Windows) answers
  "gone" only on the one proof of death — ESRCH, resp. `ERROR_INVALID_PARAMETER`.
  EPERM and every unknown error read as alive: a lock is never stolen from a
  process this run cannot prove dead.
- **Pid reuse counts as alive, accepted.** A reused pid names a living process
  (somebody else's), the probe says alive, and the ordinary heartbeat/age rule
  is the backstop — the same answer 0002 wanted, now reached by evidence
  instead of by refusing to look.
- **No hostname shortcut, ever.** Hostname equality does not prove a shared
  pid namespace, so no recorded host shortens the grace or gates the takeover.
  The lock line is verb, pid and instant, plus the writer's hostname as a
  fourth token when it was readable (legacy three-field shape when it was
  not). The token is registered evidence the refusals and the takeover notice
  name; readers tolerate three or four fields, and an older binary that
  cannot read the fourth falls back to the full age rule.

## Consequences

- A killed run's lock blocks for at most `GoneGrace` (5 minutes, half the old
  wait) with an honest message, or until a human who knows the writer is dead
  deletes it by hand — never a silent takeover, never a claim the writer lives
  when only this namespace was asked.
- The suspended-process edge remains: a writer frozen mid-run (SIGSTOP, a
  stopped laptop, a wedged machine) stops beating, and its lock can be taken
  at the grace — or at StaleAfter, as before. The grace moves that edge from
  ten minutes to five for provably-gone pids only; a frozen-but-alive writer's
  pid still probes alive and keeps the full window.
- The probe is per-OS code beside the lock adapter, behind a test seam; the
  platform answers differ, the policy (gone only on proof) does not.
