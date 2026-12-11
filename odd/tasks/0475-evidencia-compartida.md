# evidencia-compartida
Base: ba993fc0b76974ca86da0bcb85bf773aca0a23c4

## Requirements (verbatim, from the user)
R1 · "un clon puede importar la evidencia de un arbol desde un bundle exportado por otro clon y la puerta la valida igual que la propia, sin ejecutar nada que el bundle traiga"

## Done when
- importar deposita veredicto, verificacion, prueba y sidecars que carguen votos o dispensas en las rutas exactas que la puerta lee, y un check del clon receptor sobre ese arbol pasa sin re-pagar review ni verificacion
- un bundle con sha256 que no coincide, arbol distinto o esquema futuro se niega nombrando la parte; unos bytes distintos ya presentes nunca se sobrescriben: se saltan y se nombran
- nada de lo importado se ejecuta ni se consiente al importar: checks.toml y el resto del estado operativo del clon emisor no viajan, y la aprobacion local de comandos sigue siendo un acto de este clon
- go test ./... es verde y odachi check --run "go test ./..." es verde
- ## Unreleased nombra la feature, minor (0475)

## Steps
- [x] T1 · export: el bundle suma sidecars de refutacion, dispensa, undo y mutacion con hashes, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:01f86e35b85a4a1afde5abc76809d0eca2f4f989
- [x] T2 · import: deposita cada parte en su ruta de lectura y niega sha, arbol o esquema distinto, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:a272d41f0a35466f1547652a18ab4054d21e7dd8
- [x] T3 · import: bytes distintos presentes se saltan y se nombran, nada ejecutable entra, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:cd1fb5517c062058dcc624f35a0cbf9d24a05b78
- [x] T4 · docs: changelog, impact-map y ADR 0056 nombran la importacion entre clones   R1 · route:inline · tree:8eeff3c106a54049c8788127033609aea48197fb

## History
L1 · "un clon puede importar la evidencia de un arbol desde un bundle exportado por otro clon y la puerta la valida igual que la propia, sin ejecutar nada que el bundle traiga"
L2 · PREGUNTA P1 · "al importar, el nombre del archivo de prueba se deriva en el receptor desde su task doc o viaja en el bundle?"
L3 · PREGUNTA P2 · "importar deja un registro de auditoria en el store del receptor o basta la linea de salida del comando?"
L4 · VOS P1 · "se deriva en el receptor con proofPathFor desde el task doc de la feature, igual que el check lo busca; el bundle no lleva nombres de archivo del emisor"
L5 · VOS P2 · "basta la salida del comando: las lineas nombran cada parte importada o saltada, y la puerta re-valida en cada check; sin registro nuevo en el store"
