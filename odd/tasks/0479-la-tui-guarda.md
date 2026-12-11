# la-tui-guarda
Base: 3228849feffa759042812cb9d09f04505322ea9e

## Requirements (verbatim, from the user)
R1 · "la TUI guarda frames a varios anchos y se adapta al tamaño real de la terminal sin desbordar"

## Done when
- existen frames guardados de las pantallas del hub a 180x50, 120x30, 80x24 y 60x20, y el test falla si una línea supera el ancho
- a 60 columnas ninguna línea renderizada supera las 60 columnas, con rutas, ids y comandos truncados por el medio
- a 50 filas las listas usan más filas que a 24 y el footer sigue visible; a 20 filas ninguna pantalla pierde el footer ni el cursor
- j/k, enter, esc y la edición se comportan igual después de redimensionar la terminal
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Steps
- [x] T1 · guardar los frames actuales del hub a 180x50, 120x30, 80x24 y 60x20 como evidencia previa   R1 · route:delegated/odachi-worker · skills:tests,tui-design · tree:fc415b06ba86e6add05497299b99676f5cf5436e
- [x] T2 · adaptar la TUI al tamaño real: filas por alto y truncado por el medio sin desbordar   R1 · route:delegated/odachi-worker · skills:tests,tui-design · tree:0582b79223bfd028e5e6bbe52d03d57d8a77f2c8
- [x] T3 · registrar la feature en Unreleased del changelog   R1 · route:inline · tree:52d673e32ef14421fb625d12eeba039f4e3f47c0

## History
L1 · "la TUI guarda frames a varios anchos y se adapta al tamaño real de la terminal sin desbordar"
L2 · OFICIO · "medir la TUI con frames guardados antes de rediseñarla" (porque sin un frame guardado, la jerarquía y el contraste son una opinión sobre el código y no se pueden comparar entre cambios)
L3 · OFICIO · "anchos diseñados 180x50, 120x30, 80x24 y 60x20 con truncado por el medio" (porque un modo de una celda como el de gentle-ai compra ajuste a costa de contenido ilegible)
