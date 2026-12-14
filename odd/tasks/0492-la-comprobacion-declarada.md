# la-comprobacion-declarada
Base: 37fb8045ff1b1ca7afebf9ac99ebde95a38da273

## Requirements (verbatim, from the user)
R1 · "la comprobacion declarada corre sobre el candidato congelado y nunca sobre el vivo, el aviso de 400 llega antes del commit y el prompt del candidato dice que no trae dependencias"

## Done when
- con comprobaciones declaradas, review las corre en el candidato congelado y ninguna fila se llena corriendo en el directorio vivo
- una comprobacion que no puede correr en el candidato deja su fila honesta en vez de leerse como pasada
- el prompt del candidato dice que no trae dependencias instaladas y que no debe correr compiladores dentro de el
- el aviso de slice sobre 400 aparece en el primer check --run de la feature, una sola vez por arbol, y no solo en plan --done
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, patch (0492)

## Steps
- [x] T1 · las comprobaciones declaradas corren en el candidato congelado y nunca en el vivo   R1 · route:delegated/odachi-worker · skills:tests · tree:d7d38efc11479a9b558711d304e62b6f862022d6
- [x] T2 · el prompt del candidato dice que no trae dependencias y que no se corren compiladores dentro   R1 · route:delegated/odachi-worker · skills:tests · tree:346fa2061ba922319b4d4454920eb6fc67ff934e
- [x] T3 · el aviso de slice sobre 400 aparece en el primer check --run y una vez por arbol   R1 · route:delegated/odachi-worker · skills:tests · tree:a83484441a93571508f2652b785b5656062a049f
- [x] T4 · registrar la feature en Unreleased del changelog, patch (0492)   R1 · route:inline · tree:a028ca888b4f0c9e9279cd5c178f5709ae19c969

## History
L1 · "la comprobacion declarada corre sobre el candidato congelado y nunca sobre el vivo, el aviso de 400 llega antes del commit y el prompt del candidato dice que no trae dependencias"
