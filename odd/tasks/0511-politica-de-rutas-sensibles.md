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

## History
L1 · "una politica compartida clasifica rutas sensibles (`.env`, `.env.*`, `.envrc`, `.netrc`, `auth.json`, credenciales, `*.pem`, `*.key`, `*.p12`, `*.pfx`, `.ssh`, `.aws`, `.gnupg`, `secrets`) y la aplican review, verify/declared checks, review --attach, start --brief y bundles de evidence, rechazando como input cualquier ruta sensible y listando lo omitido"
