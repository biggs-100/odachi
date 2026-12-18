# vista-congelada-y-scratch-con-dependencias
Base: 7e847d1c6fe09b0dacc7b1d2bdbd8449bfa56335
Mirror: odd/vista-congelada-y-scratch-con-dependencias/tasks

## Requirements (verbatim, from the user)
R1 · "`odachi review` and `odachi verify` materialize the frozen candidate from Git objects as an immutable, read-only view (shared object clone/alternates, base and candidate trees, ordered changed-path manifest, tracked symlinks materialized, no source worktree registration, no filters or LFS smudge), instead of a mutable full copy confined only by prompt text; if read-only privacy or symlink materialization cannot be guaranteed, the run refuses with a typed reason before paying a reviewer or verifier"

## Done when
- a review/verify run over a fixture with staged, unstaged, untracked, symlink and filtered files sees exactly the candidate tree, the source index/refs/worktrees are unchanged, files in the view are read-only, a live edit during the run cannot change the view, and materializing an unsupported symlink/history case refuses before paying
- a verifier/check probe can import or execute from linked `node_modules`/`.venv`/`vendor` without copying them, an editable/workspace path resolves to the scratch copy, sensitive paths are absent from the scratch and listed in the receipt, and a missing dependency produces `unverified` with its command rather than a hang or a copied dependency tree
- cleanup refuses a symlink/foreign root and removes an owned scratch; linked-drive tests on Windows and POSIX prove no `unlinkat ... being used by another process` warning when no handle is held, and a stale sweep removes only dead-owned leftovers
- the snapshot digest stored by review and verify matches the materialized view, the live worktree is untouched, no model call is added, and the full test suite plus `odachi check --run` are green
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0509)

## Steps

## History
L1 · "`odachi review` and `odachi verify` materialize the frozen candidate from Git objects as an immutable, read-only view (shared object clone/alternates, base and candidate trees, ordered changed-path manifest, tracked symlinks materialized, no source worktree registration, no filters or LFS smudge), instead of a mutable full copy confined only by prompt text; if read-only privacy or symlink materialization cannot be guaranteed, the run refuses with a typed reason before paying a reviewer or verifier"
