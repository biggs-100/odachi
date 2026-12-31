# 0062 - Project state lives outside the repository

Status: accepted - Date: 2026-12-31 - Session: feature 0570

## Context

Feature 0567 gave every chosen client a user-level runtime section, but the
project still carried `brief.md`, `odd/fence.toml`, `odd/profile.toml`,
`odd/review.toml`, `odd/memory/`, `docs/next-session.md` and a generated
`AGENTS.md` block in version control. A collaborator who did not install odachi
met files and rules for a tool they had not chosen, and a repository could not
be clean while odachi owned its state.

Engram already stores project-scoped memory and shares it through `engram sync`
or Cloud. The human asked for project memory, brief and fence in Engram, profile
and review preferences in the user home, and the task documents allowed to stay
in the repository.

## Decision

- **Engram project memory is the source of truth** for `brief.md`, the fence,
  `docs/next-session.md`, durable memories and repository-specific review
  config. Documents live under the `odachi/file/` topic prefix; a local cache in
  `.git/odachi/project/` serves deterministic offline reads and writes go to
  Engram first.
- **`odd/tasks/` stays in the repository** so the plan is readable without
  odachi and remains part of the project history.
- **The profile lives in `~/.odachi/profile.toml`** (the user's odachi home).
  `odd/profile.toml` in an external-store repository maps to that path; legacy
  repositories keep their tracked profile.
- **The full odachi guidance lives in each chosen client's user-level
  instruction file**, extending the marked runtime section. `odachi init` and
  `odachi setup` write no `AGENTS.md` block, `.gitignore` entry or
  `.gitattributes` into an external repository.
- **Evidence stays in the clone's store**: proofs in `.git/odachi/proof/`,
  verdicts, verification, backups and run state under `.git/odachi/`.
- **Legacy repositories stay readable**: a repository that still carries
  `brief.md` or `odd/` keeps using its tracked files until the migration feature
  (0571) moves them.
- This supersedes the repo-owned artifact decisions of ADRs 0006, 0008, 0031
  and 0032 for new projects; the proof-driven method and the fence stay the
  method, only their storage moved.

## Consequences

- A fresh repository started with odachi writes only `odd/tasks/` in the
  worktree; a collaborator without odachi clones and works with plain code.
- Team sharing of brief, fence and memory goes through `engram sync` or Engram
  Cloud; the repository itself is not the sharing channel.
- `odachi` needs the `engram` CLI available for a new repository's external
  store; an unavailable Engram is a named refusal, never a silent local-only
  write.
- `ODACHI_PROJECT_STORE=legacy|engram` selects the layout explicitly for tests
  and explicit runs.
