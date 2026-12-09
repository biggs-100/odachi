# el-canvas-de
Base: 4ffab8918c197571ba7526524ce9e3d84c9275d0

## Requirements (verbatim, from the user)
R1 · "el canvas de design se endurece: CSP en canvas y artboards, topes de tamano en cada ruta, y el adjunto de screenshot en comentarios terminado"

## Done when
- un GET al canvas y a un artboard trae Content-Security-Policy con default-src 'none', y un test lo fija en las dos superficies
- un POST cuyo body pasa el tope de su ruta es rechazado antes de decodificar, con el tope declarado junto a la ruta
- adjuntar un screenshot a un comentario en el canvas guarda el png en .screenshots/ y el campo screenshot llega a comments.json
- go test ./... is green and odachi check --run is green

## Steps
- [x] T1 · cada POST del canvas declara su tope de body junto a la ruta y lo que lo pasa se rechaza antes de decodificar   R1 · route:inline · tree:e12fbf378ab4ba06dd3b23e17edec84ee367e532
- [x] T2 · el canvas y los artboards servidos llevan CSP con default-src 'none', fijada por test en ambas superficies   R1 · route:inline · tree:f6d4ba7514c26049e0080cf23bf4b9dadf3ec71f
- [x] T3 · adjuntar un screenshot en el canvas guarda el png en .screenshots/ y screenshot llega a comments.json   R1 · route:inline · tree:5c89f979274c72cfd9ed4e48a6a92b1147f64574

## History
L1 · "el canvas de design se endurece: CSP en canvas y artboards, topes de tamano en cada ruta, y el adjunto de screenshot en comentarios terminado"
L2 · OFICIO · "subir el pin de tamano de server.go en cada paso revisado en vez de partir el fichero a media feature" (porque partir mezcla un refactor con el cambio de comportamiento; el pin que se mueve en un commit revisado es la deuda visible que el ratchet pide)
L3 · OFICIO · "corregir en el paso los WARNING causales del review sobre el codigo de ese paso" (porque eran regresiones de este diff: la cota de campos disuelta por el cap de 8 MiB y el loopback IPv6 fuera de la CSP; diferirlas era firmar deuda recien creada)
