# 0060 - A block names the command that resolves it

Status: accepted - Date: 2026-12 - Session: after v0.67.0

## Context

The gate required every refusal's `Next` to start with `odachi `
(`internal/domain/gate/gate_test.go`), and the ratchet in `internal/refusal` (0287)
requires every refusal to *name* a command. Together they allowed the worst answer:
`next: odachi check` printed by a `check` that had just refused. That command runs and
changes nothing, so the gate could refuse, point at itself, and refuse again.

The cost was paid in one session. A feature closed before its work was committed left
three refusals that pointed at each other: `check --run` wanted a commit declaring the
`Risk:`, `check --message` refused to run a command, and the hook wanted the proof. The
one command that resolved the first was `git commit --amend`, and the invariant
forbade naming it.

## Decision

- **A block names the command that resolves it, whoever owns it.** `git commit --amend`
  is a legitimate continuation; the message says what to change in it. The test asks
  for a non-empty command, not for an `odachi ` prefix.
- **`blocked` never invents a next.** A refusal whose fix is not a command this tool
  owns prints no `next:` line at all and says the fix in its sentence. Inventing the
  same verb back was the defect, not the guidance.
- **The same invocation is never the only thing a refusal names.** A sentence may end
  with *"and run odachi check again"* once it has named the fix that changes the state
  -save the file without the BOM, commit the `Risk:` line-; what it may not do is name
  only the verb that just refused. Same verb with different flags is a different
  state and stays legal.
- **The gate owns the state machine, not the tool boundary.** `run next` and the hook
  print whatever command resolves the block, and running it is the reader's step.

What this does not settle: the ratchet still asks a refusal to *name* a command, not
to name one that works. A sentence pointing at a command that runs and proves nothing
passes it, and measuring that is a feature of its own.
