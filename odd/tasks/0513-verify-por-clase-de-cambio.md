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

## History
L1 · "`odachi verify` clasifica el cambio a partir de las rutas cambiadas y la frase del requisito: `prompt-contract` para skills, AGENTS, brief y documentos de tareas; `external-tool` para manifiestos, lockfiles, workflows y scripts de entorno; `user-fix` cuando el requisito habla de un fallo reportado; `code` en el resto"
