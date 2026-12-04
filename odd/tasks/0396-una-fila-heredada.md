# una-fila-heredada
Base: 069179ad3e0593f3d1dec61e6d3181e45d0e22e1
Light: yes

## Requirements (verbatim, from the user)
R1 · "una fila heredada de un arbol refutado no bloquea el cierre: la refutacion viaja con el veredicto, no con el prompt"

## Done when

## Steps
- [x] T1 · una fila heredada de un arbol refutado no bloquea el cierre: la refutacion viaja con el veredicto, no con el prompt   R1 · tree:31718b3d7faeeed4ab5b629c2c7b0381d04a6ea0

## History
L1 · "una fila heredada de un arbol refutado no bloquea el cierre: la refutacion viaja con el veredicto, no con el prompt"
L2 · "waived the row db422ec303d9bc60: it claims schema.go:38 still says Current = 11 while the candidate reads Current = 12 at line 40; this row's refutation predates the evidence field, so its prompt was the only copy of the diff and the store pruned it; the next refutation of this row carries its evidence, by USER at 2026-12-03T23:52:05Z"
L3 · OFICIO · "La refutacion carga el diff que juzgo, y una fila heredada lo lee cuando el prompt ya no esta" (porque el prompt es la pregunta y no la evidencia; el store lo poda y la cita quedaba sin bytes contra los que medirse)
L4 · OFICIO · "El arreglo alcanza hacia adelante: una refutacion sellada antes del schema 13 no tiene evidencia y su fila sigue necesitando un waiver" (porque el campo es opcional y el archivo viejo no lo trae; el waiver sigue siendo la salida del humano)
