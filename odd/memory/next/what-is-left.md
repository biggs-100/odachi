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
  every merged branch was deleted locally and remotely.
- v0.88.5 is published and installed (feature 0562, bounded memory views). The
  remaining doctor warning is pre-existing (check 19: 17 of 29 skills with no
  exam).
- The canvas series is complete: the five 0558 follow-ups and the
  embedded-assets split landed in 0559, with proof `proof/0559-canvas-assets.txt`
  for verdict `8dc8f56c`. Optional cleanup: `odachi clean --apply` would free
  33.5 MB in 1437 store files.

- v0.89.0 is published and installed (feature 0570, external project state:
  brief, fence, memory and repository review config ride in Engram under
  `odachi/file/` with a deterministic cache at `.git/odachi/project/`, the
  profile lives in `~/.odachi/profile.toml`, each chosen client's user-level
  runtime section carries the full guidance, and proofs move to
  `.git/odachi/proof/`; task documents stay in `odd/tasks/`).
- Next feature: 0571, migrate legacy repositories to the external layout and
  clean this repository (untrack `brief.md`, `odd/fence.toml`,
  `odd/profile.toml`, `odd/review.toml`, `odd/rules.toml`, `odd/flaky.toml`
  and `odd/memory`, remove the `AGENTS.md` block and the `.gitignore` block)
  plus the migration docs.
- Deferred from the 0570 review WARNING (task doc L4): `Files.Remove` on a
  routed project document deletes only the local cache, not the Engram source.
- Remaining doctor warning: check 19, 17 of 29 skills have no exam.
