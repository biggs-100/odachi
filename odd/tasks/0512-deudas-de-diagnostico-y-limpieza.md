# deudas-de-diagnostico-y-limpieza
Base: 64a3c6360efde3f9b6d8558b7e49baf9ab6bb231
Mirror: odd/deudas-de-diagnostico-y-limpieza/tasks

## Requirements (verbatim, from the user)
R1 · "las lineas de diagnostico y estado que odachi imprime en review, verify, evidence, doctor y summary redactan el home del usuario como `~` y valores con forma de credencial como `[redacted]`; el prompt de review, la salida cruda de un comando, el proof y el output del reviewer no se reescriben"

## Done when
- `odachi review`, `odachi verify`, `odachi evidence`, `odachi doctor` y `odachi summary` redactan home y credenciales en sus lineas humanas y JSON de diagnostico; el output crudo de un comando y el proof no cambian
- un fake de Git cuyo Discard devuelve un error de proceso en uso no añade la linea del candidato retenido en verify/review, mientras un error de mirar/permisos si se nombra
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0512)

## Steps

## History
L1 · "las lineas de diagnostico y estado que odachi imprime en review, verify, evidence, doctor y summary redactan el home del usuario como `~` y valores con forma de credencial como `[redacted]`; el prompt de review, la salida cruda de un comando, el proof y el output del reviewer no se reescriben"
