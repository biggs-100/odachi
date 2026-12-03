# un-review-completado
Base: 92eff77d75c27a1325436c2c39d0526c16a77e4f
Light: yes

## Requirements (verbatim, from the user)
R1 · "un review completado en dos corridas se puede cerrar aunque HEAD se haya movido"

## Done when

## Steps
- [x] T1 · un review completado en dos corridas se puede cerrar aunque HEAD se haya movido   R1 · tree:5fc12e93d794c6b615a46b2edf088a9958b36dc3

## History
L1 · "un review completado en dos corridas se puede cerrar aunque HEAD se haya movido"
L2 · "waived the row db422ec303d9bc60: it claims schema.go:38 still says Current = 11 while the candidate reads Current = 12 at line 40; its refutation cannot be carried because the predecessor prompt was pruned, and the refuter can only cite the candidate diff, which does not touch that file, by USER at 2026-12-03T22:47:19Z"
L3 · OFICIO · "Un top-up hereda la base del veredicto que completa, y lee el diff con esa base" (porque el default HEAD es un nombre que el commit de cierre mueve, y las dos corridas deben juzgar el mismo candidato)
L4 · OFICIO · "La fila heredada de un veredicto refutado revive cuando el prompt del predecesor ya no esta en el store" (porque sin prompt, la refutacion del arbol viejo es ilegible y el refutador solo cita el diff del candidato, que puede no tocar el archivo de la fila; solo el waiver del humano la retira)
