# un-veredicto-aprobado
Base: 1a350c1ec571eda3f1689c9fcf040de798f4d424
Mirror: odd/un-veredicto-aprobado/tasks

## Requirements (verbatim, from the user)
R1 · "un veredicto aprobado nace pendiente con un token impreso, y solo un acuse exacto con `odachi review --ack` lo sella como final; reintentar el acuse devuelve el mismo resultado sin volver a quemar nada, y un acuse equivocado o viejo se rechaza sin mutar el store"

## Done when
- una corrida aprobada guarda el veredicto pendiente con token, y check bloquea nombrando `odachi review --ack <token>` hasta que se acuse
- el acuse exacto sella el veredicto, check lo cuenta como satisfecho, y un segundo acuse del mismo token responde lo mismo sin escribir de nuevo
- un acuse con token ajeno o de otro arbol se rechaza nombrando el token valido y no cambia ningun byte del store
- un capture con JSON roto, campos desconocidos o marcador de relleno en proof_refs se rechaza nombrando el campo, y el mismo lugar se re-ofrece en el siguiente intento
- un finding CRITICAL sin clase de evidencia o sin disposicion causal se rechaza nombrando el campo que falta, y un id con prefijo de otra lente se rechaza nombrando ambas
- una inspeccion completada que omite una ruta del manifest se rechaza nombrando la ruta, y una no disponible sin razon se rechaza nombrando la razon
- dos escrituras concurrentes al mismo nombre de veredicto dejan una sola, intacta
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, minor (0502)

## Steps
- [x] T1 · un veredicto aprobado nace pendiente y solo el acuse exacto lo sella; la compuerta no lo cuenta antes   R1 · route:delegated/odachi-worker · skills:tests · tree:6bd6766639878986996d48be7078a1649c2cc815
- [x] T2 · la admision del capture rechaza forma invalida, relleno en proof_refs y evidencia faltante antes de escribir   R1 · route:delegated/odachi-worker · skills:tests · tree:ec890ffaaf7d6c36f08dbe08b557bf57ccea352a
- [x] T3 · la publicacion del veredicto no reemplaza: dos escrituras dejan una sola intacta   R1 · route:delegated/odachi-worker · skills:tests · tree:4488e2fb692c4602658ca725d3c0b3174c5d8a7e
- [x] T4 · registrar la feature en Unreleased del changelog, minor (0502)   R1 · route:inline · tree:515ef04401064f234c79616085d39fdf946de36a

## History
L1 · "un veredicto aprobado nace pendiente con un token impreso, y solo un acuse exacto con `odachi review --ack` lo sella como final; reintentar el acuse devuelve el mismo resultado sin volver a quemar nada, y un acuse equivocado o viejo se rechaza sin mutar el store"
