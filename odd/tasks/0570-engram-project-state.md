# engram-project-state
Base: 562b7d02f33ef704268e7af5b75018178f63df49
Mirror: odd/0570-engram-project-state/tasks
Authored: 2408

## Requirements (verbatim, from the user)
R1 · "odachi keeps project state in Engram and user settings in the user's home so a repository carries no odachi files and a collaborator never needs odachi installed"

## Done when
- brief, fence, next-session and durable memories of a project are stored as project-scoped Engram memories and read back from Engram; task documents stay in the repository's odd/tasks folder; Engram sync or Cloud shares the outside documents without any tracked odachi file, and a local cache under the clone's git store keeps odachi check deterministic and offline while writes report an unavailable Engram instead of diverging silently
- profile and review settings live in the user's odachi home instead of the repository, with review mode keeping a clone-local override under the clone's git store; repository-specific declared checks live with the project's Engram memories
- odachi init and odachi setup write the full odachi guidance into each chosen client's user-level instruction file and write no AGENTS.md block, gitignore entry, brief, proof or next-session into the repository; a collaborator without odachi can clone, edit and test the repository without installing it
- a repository that still carries the previous tracked artifacts keeps working through the old files until the human migrates it, so legacy projects and odachi's own development are not broken
- proof, verdicts, backups and run state live under the clone's git store or the user home, never in the worktree; a fresh repository started with odachi writes only odd/tasks in the worktree besides the code it already had
- go test ./... is green, odachi check --run "go test ./..." is green, and CHANGELOG ## Unreleased records the contract change as minor (0570) with superseding ADRs for the repo-owned artifact decisions

## Steps
- [x] T1 · Add an Engram project-document adapter with a fakeable CLI runner and isolated tests   R1 · route:inline · tree:03f0aa8e94043910c48490806905d70495f52787
- [x] T2 · Add a local project cache under the clone store synced with Engram documents   R1 · route:inline · tree:9330174f8a75871101f3401df41fd041de2013d8
- [x] T3 · Route start, plan, ask and tasks through the project-document store   R1 · route:inline · tree:4bed1a83552befe8fcbad4c08aced2b801adc07d
- [x] T4 · Route check, review, recall, resume, summary, doctor and clean through the project store   R1 · route:inline · tree:74434216cfbf4350c1827021953b60f62d4fea57
- [x] T5 · Move profile defaults to the user home and project review checks to Engram   R1 · route:inline · tree:7fa42f496a7dd071d67162221e768f912ad6db08
- [x] T6 · Install full odachi guidance globally and stop init and setup writing repo artifacts   R1 · route:inline · tree:32e28f4612bb65584a927d834e308878b3de3a5f
- [x] T7 · Move proof and evidence out of the worktree and keep legacy repo artifacts readable   R1 · route:inline · tree:496bc2cd97835ede8c380e8960cfee843fb0e221
- [x] T8 · Update docs, superseding ADRs and CHANGELOG, then close feature 0570   R1 · route:inline · tree:ebf4def01c119a788aa96f1d42c0f6035955b166
- [x] T9 · Fix external layout detection and cache refresh   R1 · correction · tree:ae8ef055ac02ca5f16fd67420668444e10915884

## History
L1 · "odachi keeps project state in Engram and user settings in the user's home so a repository carries no odachi files and a collaborator never needs odachi installed"
L2 · CAMBIO R1 · "the odd task documents may stay in the repository; brief, fence, memories, profile and review stay outside"
L3 · T8 corrected from tree:d516bbb to tree:ebf4def
L4 · OFICIO · "recorded review WARNING: Files.Remove on a routed project document deletes only the cache and not the Engram source; a later feature should delete the observation too" (porque a review WARNING earns no round; fixing it would rewrite the reviewed tree)
