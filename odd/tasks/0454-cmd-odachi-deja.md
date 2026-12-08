# cmd-odachi-deja
Base: f08568c0518b30bc9afecfcebf138408f0e25168

## Requirements (verbatim, from the user)
R1 · "cmd/odachi deja de ser un package main de 107 archivos: el dispatch y los handlers de los verbos viven en un paquete interno propio, usage tiene su archivo, la TUI su paquete, y un archtest congela el tamaño de cada archivo Go"

## Done when
- cmd/odachi/main.go queda como entrypoint corto: main y el dispatch, sin handlers de verbos ni el texto de usage
- el dispatch, los handlers de los verbos, el catálogo y usage viven en un paquete interno propio, y la TUI en el suyo
- los tres archivos gigantes de cmd/odachi (main.go, tui.go, tui_test.go) bajan del techo de 800 líneas; review_test.go queda pinneado en el baseline como excepción
- el archtest falla cuando un archivo del baseline crece una línea, cuando uno nuevo supera el techo, y cuando uno del baseline se achica sin bajar el pin
- la conducta no cambia: la suite existente pasa sin tocar sus aserciones
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Steps
- [x] T1 · un archtest pinea cada archivo Go: falla si crece, si uno nuevo pasa de 800 o si uno pinneado se achica   R1 · route:inline · tree:178284eaab751c40061cfaecd012e6c082857118
- [x] T2 · runtime.go y runtime_test.go se mudan a internal/runtimeproof, sin cambiar conducta   R1 · route:inline · tree:696853e91474f9dc38d7663144197507cea7bba2
- [x] T3 · files, profilechoice, craft, verbs, feature e interview se mudan a internal/cli con HomeDir exportado   R1 · route:inline · tree:e28be5651de61e5e4b49906ac9e8cbdce335da26
- [x] T4 · design (con detach unix/windows), doctor, bench, evidence y lock se mudan a sus paquetes de internal/app   R1 · route:inline · tree:831600a2999ee28710c02a517621ce2e2a1d8534
- [x] T5 · pack, skills, skills_eval, role, verify y reviewlenses se mudan a sus paquetes de internal/app   R1 · route:inline · tree:4680d2aa331eb7a87141bb218159bc0e0dbfbfe9
- [x] T6 · run y delegate se mudan a internal/app/runcli con sus bridges y el journal que sus tests siembran   R1 · route:inline · tree:9df4a6e1303f59682dddcdba384d8384c62d477f
- [x] T7 · los handlers restantes y usage se mudan a internal/cli y main.go queda como entrypoint y dispatch   R1 · route:inline · tree:d61f564f7c4356046e59a4738ea8f7034f26c93d
- [x] T8 · la TUI y sus tests se mudan a internal/app/tui y newTUIRunner recibe los cuatro handlers como parámetros   R1 · route:inline · tree:3b58a857934443aacd0593ca5aa18f6772c031ac
- [x] T9 · los tres gigantes salen del baseline, review_test queda pinneado, ## Unreleased lo nombra y check cierra   R1 · route:inline · tree:5da368f6ca931b54c3b6e4a19ad8d3f5eddea6a1

## History
L1 · "cmd/odachi deja de ser un package main de 107 archivos: el dispatch y los handlers de los verbos viven en un paquete interno propio, usage tiene su archivo, la TUI su paquete, y un archtest congela el tamaño de cada archivo Go"
L2 · OFICIO · "the CLI foundation moves to internal/cli first, with a temporary cli_bridge.go keeping the names the rest of cmd/odachi uses" (porque every handler that leaves package main must import its adapters from an internal package, and a bridge per step keeps each commit reviewable instead of one 26k-line move)
L3 · OFICIO · "detach_unix.go and detach_windows.go travel with design.go, not with the runtime harness" (porque detached() is the canvas child's process attribute at design.go:365, and the runtime proof never calls it; the map grouped them by folder, not by owner)
L4 · OFICIO · "the output layer moves with the verbs that read it: usage, the outcome printer and the voice translation are CLI text, not main's" (porque design, doctor, bench and evidence cannot leave package main while they call helpers only main defines, and every one of those helpers is a rendering concern of the CLI)
L5 · OFICIO · "Lock's heartbeat is part of its contract: Refresh restates the date and Stopped reports the refresher's channel" (porque lock_test observes both and stays in cmd/odachi, where the shared test helpers live; splitting the test or duplicating the helpers would cost more than two named methods)
L6 · OFICIO · "T8 starts by handing the four TUI actions to NewTUIRunner as parameters, then moves the TUI and its tests to internal/app/tui, duplicating withTempHome for the tests that stay in cmd/odachi" (porque the TUI is 5000 lines and its tests reach unexported model state; exporting the model instead would turn a private wizard into a public API)
L7 · OFICIO · "the TUI moves to internal/cli/tui instead of internal/app/tui, keeping its tests in the same package" (porque its tests reach 40+ unexported model identifiers, and a subpackage of the CLI layer needs no Deps struct nor exports: app/tui would have forced either an API for a private wizard or ten injected dependencies)
