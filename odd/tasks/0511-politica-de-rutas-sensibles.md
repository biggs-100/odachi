# politica-de-rutas-sensibles
Base: b5a3249e050f3a01c68baee50f25bbaf53452210
Mirror: odd/politica-de-rutas-sensibles/tasks

## Requirements (verbatim, from the user)
R1 · "una politica compartida clasifica rutas sensibles (`.env`, `.env.*`, `.envrc`, `.netrc`, `auth.json`, credenciales, `*.pem`, `*.key`, `*.p12`, `*.pfx`, `.ssh`, `.aws`, `.gnupg`, `secrets`) y la aplican review, verify/declared checks, review --attach, start --brief y bundles de evidence, rechazando como input cualquier ruta sensible y listando lo omitido"

## Done when
- la politica clasifica las rutas sensibles y rechaza `start --brief`, `review --attach` y destinos/fuentes de `evidence` que apunten a una ruta sensible antes de escribir o leer; una prueba cubre cada rechazo
- un fixture de review con `.env` cambiado no materializa ese archivo en la vista, lo lista como omitido y su prompt no contiene el valor secreto del diff; lo mismo para verify/checks con el mismo fixture
- un fixture de diagnostico con un home y un token/password en una linea de estado muestra el path con `~` y el valor redactado, mientras el output crudo del proof no cambia
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0511)

## Steps
- [x] T1 · Politica compartida de rutas sensibles y redaccion de diagnostico   R1 · S1 · route:inline · tree:89b16af47ee88a4a4585a005008fd7c5ce5aca72
- [x] T2 · Vista review y scratch omiten sensibles y el manifiesto lo nombra   R1 · S2 · route:inline · tree:89b16af47ee88a4a4585a005008fd7c5ce5aca72
- [x] T3 · El prompt de review omite el contenido de hunks sensibles   R1 · S2 · route:inline · tree:89b16af47ee88a4a4585a005008fd7c5ce5aca72
- [x] T4 · Guardas de entrada en start brief, review attach y evidence   R1 · S1,S2 · route:inline · tree:89b16af47ee88a4a4585a005008fd7c5ce5aca72
- [x] T5 · Pruebas de politica, vista, prompt, guardas y redaccion   R1 · S1,S2,S3 · route:inline · tree:89b16af47ee88a4a4585a005008fd7c5ce5aca72
- [x] T6 · Docs, guias y changelog registran la politica como minor (0511)   R1 · S3 · route:inline · tree:89b16af47ee88a4a4585a005008fd7c5ce5aca72
- [x] T7 · detener el watcher de stall antes de clasificar y estabilizar la prueba de recuperacion   R1 · tree:6edba21c2851a0a0c26612800a51182b7e531395
- [x] T8 · detener el watcher antes de clasificar el stall   R1 · tree:71c9d796bd1c3834aeb345b866dc35ac21ad94d5

## History
L1 · "una politica compartida clasifica rutas sensibles (`.env`, `.env.*`, `.envrc`, `.netrc`, `auth.json`, credenciales, `*.pem`, `*.key`, `*.p12`, `*.pfx`, `.ssh`, `.aws`, `.gnupg`, `secrets`) y la aplican review, verify/declared checks, review --attach, start --brief y bundles de evidence, rechazando como input cualquier ruta sensible y listando lo omitido"
