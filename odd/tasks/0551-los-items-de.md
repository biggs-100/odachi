# los-items-de
Base: 64bc9c58c203079a01d5247dea34b972a91b4ccc
Mirror: odd/0551-los-items-de/tasks
Authored: 588

## Requirements (verbatim, from the user)
R1 · "los ítems de borde de WSL (aviso de sesión WSL en install.ps1, fallback de odachi design open sin xdg-open, resolución explícita de Git Bash en tests de Windows)"

## Done when
- scripts/install.ps1 names a WSL session as a possible holder in both busy-file messages, and the Windows installer tests assert it
- odachi design open falls back from xdg-open to wslview, cmd.exe or powershell.exe when xdg-open is missing or fails, and prints the URL when no opener works; tests pin the order and the fallback
- on Windows the install.sh tests resolve Git Bash explicitly (git --exec-path and standard install folders), never WSL bash, and run instead of skipping when Git Bash exists
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0551)

## Steps
- [x] T1 · Name a WSL session in the install.ps1 busy-file message   R1 · S1 · route:inline · tree:69add817f4e1d7c8ac163a9c61df4ccf81ac365c
- [x] T2 · Fall back to Windows openers for design open without xdg-open   R1 · S1 · route:inline · tree:e84d80833ef3d4f6dbe3b68c3654c084d9aecb5e
- [x] T3 · Resolve Git Bash explicitly in the Windows install tests   R1 · S1 · route:inline · tree:b6a4be03a828487bc8676df9a4b8645614ac4785

## History
L1 · "los ítems de borde de WSL (aviso de sesión WSL en install.ps1, fallback de odachi design open sin xdg-open, resolución explícita de Git Bash en tests de Windows)"
