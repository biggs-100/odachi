# verify-private-modes
Base: 851be24ab5713cbdf2fa9a44385f74b058ac0739
Mirror: odd/0550-verify-private-modes/tasks
Authored: 660

## Requirements (verbatim, from the user)
R1 · "verify private modes (0o700/0o600) are honored on WSL DrvFS without metadata: probe the same filesystem and refuse with a typed error naming the metadata mount option or moving the repo to the Linux filesystem"

## Done when
- a private write whose chmod is ignored refuses before publishing and leaves no file behind under the final name
- fsx.WriteAtomic, fsx.PublishRecord, fsx.EnsureDir, the grant store and the run status folder refuse with fsx.ErrPrivateMode
- the error names the path, the observed and wanted modes, the WSL metadata mount option and moving the repository to the Linux filesystem
- non-private modes and Windows behavior are unchanged, and 0600/0700 work on a normal filesystem
- go test ./... is green and odachi check --run "go test ./..." is green

## Steps
- [x] T1 · Verify private modes in fsx writes and directories before publishing   R1 · S1 · route:inline · tree:1a039db5e93f573f10c247d74ad7ec8e7e597e89
- [x] T2 · Verify private grant and run-status writes and document the WSL DrvFS refusal   R1 · S1 · route:inline · tree:504d037ede5370cefbc8f7d170dd5377b5acd676

## History
L1 · "verify private modes (0o700/0o600) are honored on WSL DrvFS without metadata: probe the same filesystem and refuse with a typed error naming the metadata mount option or moving the repo to the Linux filesystem"
