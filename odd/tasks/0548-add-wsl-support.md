# add-wsl-support
Base: d59e731e35c80db073e13b66e47afde18c97ca86
Mirror: odd/0548-add-wsl-support/tasks
Authored: 196

## Requirements (verbatim, from the user)
R1 · "add WSL support documentation and an installer note for WSL"

## Done when
- the README documents how odachi runs on WSL: install.sh inside the distro, a separate home from Windows, the Linux filesystem over /mnt/c, and PATH in login vs non-interactive shells
- scripts/install.sh names WSL when it runs inside WSL: the binary and odachi setup live in the Linux home, not the Windows one, and where to add the PATH line
- a test pins the WSL note and install.sh still installs the verified binary on Linux
- go test ./... is green and odachi check --run "go test ./..." is green

## Steps
- [x] T1 · Document WSL in README and name WSL in scripts/install.sh   R1 · S1 · route:inline · tree:1836d66be32f8c1f3d5e67ccfc3d11353afb603c

## History
L1 · "add WSL support documentation and an installer note for WSL"
