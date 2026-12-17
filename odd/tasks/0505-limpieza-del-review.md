# limpieza-del-review
Base: 83dfec8bd3f20882160db6f1e95506dc8cdeb560
Mirror: odd/limpieza-del-review/tasks

## Requirements (verbatim, from the user)
R1 · "el reporte de `odachi init` dice la verdad sobre un cliente sin primario: `init --agents commandcode` nombra `~/.commandcode/agents` en el resumen, trae su fila en el payload `personas` con los tres archivos, nunca imprime "(nothing)" ni habla de una puerta que el cliente no tiene, y agrupa por directorio los archivos de agente de cada cliente (opencode suma su puerta y sus tres subagentes en una fila, Claude suma su directorio de subagentes y Command Code tiene la suya)"

## Done when
- `odachi init --agents commandcode --json` devuelve una fila `home|~/.commandcode/agents` con 3 archivos y el resumen nombra `~/.commandcode/agents`; no aparece "(nothing)" ni "the door in the home is the one that runs"; un segundo run deja los 3 archivos como unchanged
- `odachi init --json` por defecto reporta cuatro filas: `~/.config/opencode/agents` con 4 archivos, `~/.claude/output-styles` con 1, `~/.claude/agents` con 3 y `~/.commandcode/agents` con 3; Written+Unchanged coincide con len(Files) en cada una y el resumen usa los mismos directorios
- no existe el doble duplicado de rehearsal: las pruebas de setup usan el doble compartido y una escritura intentada durante el dry run hace fallar la prueba
- las pruebas renombradas y sus comentarios/mensajes coinciden con lo que afirman, y `doctor` usa el helper de union con la salida actual intacta
- una prueba fija `productionDispatchRuntime`: opencode construye `runFreshRuntime`, commandcode construye `runCommandCodeFreshRuntime`, y un runtime inventado devuelve error nombrando opencode y commandcode
- una respuesta ACP que supera el tope falla con `ErrMalformedOutput`, `Resolved` es el modelo de `session/new` y `Observed` es el modelo vigente tras `session/set_model`/`config_option_update`, y un `ExitError` envuelto se clasifica como `ErrExit`
- las pruebas del adaptador crean dos sesiones concurrentes sin carrera y ya no declaran campos muertos
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0505)

## Steps
- [x] T1 · init agrupa por directorio las filas de personas y reporta Command Code sin puerta ni (nothing)   R1 · S1 · route:inline · tree:eeaa8e46799fd1226e2621b88460557ec7193611
- [x] T2 · Las pruebas de init comparten un solo doble de rehearsal con intentos de escritura y nombres al dia   R1 · S2 · route:inline · tree:f1b798939bac69086125e52084cbf47d47a08b0f
- [x] T3 · doctor arma la nota de personas con un helper de union   R1 · S3 · route:inline · tree:123b38148905253729f94298f75719e4594e96cb
- [x] T4 · Una prueba fija productionDispatchRuntime para opencode, commandcode y el desconocido   R1 · S4 · route:inline · tree:5f1ea5c7d5270c9c28b9065de58c802fdf272576
- [x] T5 · El adaptador ACP limita la respuesta, quita done, separa Resolved de Observed y usa errors.As   R1 · S5 · route:inline · tree:c5edad64fb6a4e0a6bbea3a0e57739960331cf30
- [x] T6 · Las pruebas ACP limpian campos muertos, prueban el exit envuelto y crean sesiones en paralelo   R1 · S6 · route:inline · tree:7037432982050617b06fc4978ccde3fc9920d86a
- [x] T7 · El changelog registra la limpieza en Unreleased, patch (0505)   R1 · S1 · route:inline · tree:b6ebdd75ab3acf3ec45b02a35ab25cab88ab7759

## History
L1 · "el reporte de `odachi init` dice la verdad sobre un cliente sin primario: `init --agents commandcode` nombra `~/.commandcode/agents` en el resumen, trae su fila en el payload `personas` con los tres archivos, nunca imprime "(nothing)" ni habla de una puerta que el cliente no tiene, y agrupa por directorio los archivos de agente de cada cliente (opencode suma su puerta y sus tres subagentes en una fila, Claude suma su directorio de subagentes y Command Code tiene la suya)"
