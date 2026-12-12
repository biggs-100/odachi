# la-tui-nombra
Base: 16b89d7427a87c3fe50e8a5b0982479d1b93602e

## Requirements (verbatim, from the user)
R1 · "la TUI nombra lo que no se puede tocar, muestra el progreso al aplicar y lista todas sus teclas con ?"

## Done when
- la severidad de un check se dibuja atenuada con su motivo en texto, nunca solo con color, y no se confunde con un campo editable
- al aplicar cada paso se marca en vivo como terminado, en curso o fallido con su error deteniendo el resto, y ni esc ni q abandonan a mitad de una aplicación
- con ? en navegación se abre la lista completa de teclas por contexto y esc vuelve conservando el cursor; dentro del editor y del filtro ? sigue escribiendo texto
- los footers de navegación nombran ? ayuda, los frames guardados se regeneran con ese cambio y ninguna línea supera su ancho a 60 columnas ni con la ayuda abierta
- el filtro del picker, el cursor del editor y las validaciones se comportan como en 0481
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Steps
- [x] T1 · nombrar lo inerte: la severidad del check atenuada con su motivo en texto   R1 · route:delegated/odachi-worker · skills:tests,tui-design · tree:06e455c153aebd2d4f8405fa2e94c84bea800e3c
- [x] T2 · mostrar el progreso al aplicar paso a paso sin abandonar a mitad de una aplicación   R1 · route:delegated/odachi-worker · skills:tests,tui-design · tree:6fbbe99a0d8116235d1e854d1840c57500c0bec1
- [x] T3 · listar todas las teclas con ? en navegación y nombrarlas en el footer   R1 · route:delegated/odachi-worker · skills:tests,tui-design · tree:781a105ef56ef07b3ac6ce673489dd2101fd903f
- [x] T4 · registrar la feature en Unreleased del changelog   R1 · route:inline · tree:225eefc621081d050a6544ce46039077304faa3d

## History
L1 · "la TUI nombra lo que no se puede tocar, muestra el progreso al aplicar y lista todas sus teclas con ?"
L2 · OFICIO · "el progreso al aplicar va por pasos discretos con comandos encadenados y sin animacion" (porque el paso en curso se puede dibujar con un glifo estatico y el movimiento nulo satisface el movimiento reducido sin medir duraciones)
L3 · OFICIO · "lo inerte se nombra en texto ademas de atenuarse" (porque el color solo no distingue un campo fijo de uno editable para quien no ve el tono ni recuerda la pantalla)
