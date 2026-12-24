# path-persistence-odachi
Base: 455fbae7bfde41ece00c984cc751c05fac18e5bf
Mirror: odd/0549-path-persistence-odachi/tasks
Authored: 1404

## Requirements (verbatim, from the user)
R1 · "PATH persistence: odachi setup writes a managed PATH block in the login profile and doctor verifies it"

## Done when
- odachi setup writes a marked PATH block into the startup file the shell reads (bash login profile, zsh .zprofile, fish conf.d, sh .profile), only when the folder is not already named there, preserving every other byte and staying idempotent
- unsafe profiles or edited markers are left untouched and setup names the export line by hand; unsupported shells and Windows are handled without breaking setup
- odachi doctor reports whether the login profile keeps the binary folder on PATH, warning with the exact line when it does not
- tests pin bash, zsh, fish and sh profile selection, marker safety, idempotence and the doctor statuses
- go test ./... is green and odachi check --run "go test ./..." is green

## Steps
- [x] T1 · Write the managed PATH block from setup   R1 · S1 · route:inline · tree:0371302e4ccd21641dcb3b6c140fb36e484defa5
- [x] T2 · Report the PATH block in doctor as check 23   R1 · S1 · route:inline · tree:fe36c7cd94a3b7f72c8c61e21af0ba4b59f7fe10

## History
L1 · "PATH persistence: odachi setup writes a managed PATH block in the login profile and doctor verifies it"
