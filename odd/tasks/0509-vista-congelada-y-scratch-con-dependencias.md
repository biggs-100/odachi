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
- [x] T1 · Vista congelada inmutable desde objetos Git con manifest y symlinks   R1 · S1 · route:inline · tree:4bf9cfb36868f574aa9e9f757edbe6b4a55f7eac
- [x] T2 · Scratch de verify/checks con dependencias enlazadas, sensibles excluidas y receipt   R1 · S2 · route:inline · tree:4bf9cfb36868f574aa9e9f757edbe6b4a55f7eac
- [x] T3 · Review, verify y checks usan el materializador y prompts de dependencias enlazadas   R1 · S3 · route:inline · tree:4bf9cfb36868f574aa9e9f757edbe6b4a55f7eac
- [x] T4 · Limpieza segura rechaza symlink/ajena/escape y el sweep barre solo restos muertos   R1 · S3 · route:inline · tree:70cf306a041c3860f2842fc4011c8d8a07aa2cef
- [x] T5 · Pruebas fijan staged/untracked/symlink/edit en vivo, deps, sensibles, receipt y limpieza   R1 · S1,S2,S3 · route:inline · tree:4bf9cfb36868f574aa9e9f757edbe6b4a55f7eac
- [x] T6 · Docs y drive explican vista congelada, scratch con deps y receipt   R1 · S1,S2,S3 · route:inline · tree:1025a0c7ed266eaa71745f0a444d078548c742bb
- [x] T7 · Changelog registra vista congelada y scratch con deps como minor (0509)   R1 · S2 · route:inline · tree:16b8dc5b1c2fa28f4f1c40e5a67b463e84d362d4
- [x] T8 · acotar bytes de vista y tolerar receipt corrupto en limpieza   R1 · tree:c84d08e813fe49adf71295c847abcf432777f8da

## History
L1 · "`odachi review` and `odachi verify` materialize the frozen candidate from Git objects as an immutable, read-only view (shared object clone/alternates, base and candidate trees, ordered changed-path manifest, tracked symlinks materialized, no source worktree registration, no filters or LFS smudge), instead of a mutable full copy confined only by prompt text; if read-only privacy or symlink materialization cannot be guaranteed, the run refuses with a typed reason before paying a reviewer or verifier"
