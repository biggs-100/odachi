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
- [x] T1 · Redactar diagnosticos en la frontera de presentacion   R1 · S1 · route:inline · tree:e07ff577144ea598085ef46baa3007502263081f
- [x] T2 · Dejar silencioso el candidato retenido para el sweep siguiente   R1 · S2 · route:inline · tree:e07ff577144ea598085ef46baa3007502263081f
- [x] T3 · Pruebas de redaccion y limpieza transitoria   R1 · S1,S2 · route:inline · tree:e07ff577144ea598085ef46baa3007502263081f
- [x] T4 · Docs y changelog minor de deudas   R1 · S3 · route:inline · tree:e07ff577144ea598085ef46baa3007502263081f
- [x] T5 · preservar paths accionables al redactar credenciales en CLI   R1 · tree:ddc8a94c21b9aac00cbba84dfc8c2658fbd495ae

## History
L1 · "las lineas de diagnostico y estado que odachi imprime en review, verify, evidence, doctor y summary redactan el home del usuario como `~` y valores con forma de credencial como `[redacted]`; el prompt de review, la salida cruda de un comando, el proof y el output del reviewer no se reescriben"
