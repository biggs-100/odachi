# verify-por-clase-de-cambio
Base: 794800d32dbd37c6fa47ca22b184483658e702d1
Mirror: odd/verify-por-clase-de-cambio/tasks

## Requirements (verbatim, from the user)
R1 · "`odachi verify` clasifica el cambio a partir de las rutas cambiadas y la frase del requisito: `prompt-contract` para skills, AGENTS, brief y documentos de tareas; `external-tool` para manifiestos, lockfiles, workflows y scripts de entorno; `user-fix` cuando el requisito habla de un fallo reportado; `code` en el resto"

## Done when
- `verify.ChangeKind` devuelve la clase esperada para fixtures de contrato, herramienta externa, arreglo reportado y codigo comun, y `verify.Prompt` incluye la seccion correspondiente
- un fixture con base y diff de `.env` muestra el path omitido y ninguna linea secreta; un fixture sin base no imprime seccion de baseline
- el prompt exige `unrun:` y `setup:` en las notas del verificador
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0513)

## Steps
- [x] T1 · Clasificar el tipo de cambio en domain verify   R1 · S1 · route:inline · tree:e8294b55bb5af4f9adae1df4c635940fc4da050b
- [x] T2 · Prompt con seccion por clase, baseline diff y contrato unrun/setup   R1 · S2 · route:inline · tree:e8294b55bb5af4f9adae1df4c635940fc4da050b
- [x] T3 · CLI verify pasa base, rutas y diff del documento   R1 · S3 · route:inline · tree:e8294b55bb5af4f9adae1df4c635940fc4da050b
- [x] T4 · Pruebas, docs y changelog minor de 0513   R1 · S4 · route:inline · tree:e8294b55bb5af4f9adae1df4c635940fc4da050b
- [x] T5 · ocultar task docs del baseline y estabilizar el umbral del probe   R1 · tree:c61f5644f52975b3257d97ab9485130b235cf634
- [x] T6 · corregir clasificacion mixed, frontera de palabra y error de baseline   R1 · tree:dd479ef0335d6634b83f64da118f66001b351501
- [x] T7 · clasificar brief o task doc solo como contrato sin mezclar codigo   R1 · tree:7f3fa54a81d5b60b8365c21a1d9725d31f25737d

## History
L1 · "`odachi verify` clasifica el cambio a partir de las rutas cambiadas y la frase del requisito: `prompt-contract` para skills, AGENTS, brief y documentos de tareas; `external-tool` para manifiestos, lockfiles, workflows y scripts de entorno; `user-fix` cuando el requisito habla de un fallo reportado; `code` en el resto"
