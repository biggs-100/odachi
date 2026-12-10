# que-la-ausencia
Base: e7d5914a7a95d56d129ef8f4948667c36489322c

## Requirements (verbatim, from the user)
R1 · "que la ausencia de odd/review.toml se vea: la puerta nombra en su reporte que la revision esta apagada por ausencia del archivo, y doctor suma un check de advertencia con su remedio, sin cambiar el default off ni tocar un off declarado"

## Done when
- con odd/review.toml ausente, odachi check en verde imprime una linea que nombra la ausencia como fuente del off; con off declarado por archivo no imprime esa linea
- odachi doctor suma el check 20: sin odd/review.toml reporta advertencia con el remedio odachi review mode on; con el archivo presente este check no reporta nada
- la semantica no cambia: sin archivo la revision sigue off y un cierre sin veredicto pasa igual que hoy (ADR 0010)
- go test ./... es verde y odachi check --run "go test ./..." es verde
- ## Unreleased nombra la feature, minor (0473)

## Steps
- [x] T1 · gate: linea en el reporte cuando review off por ausencia de odd/review.toml, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:7418a47e7f06bcffb081ab0b8fa9e1f6a17540ec
- [x] T2 · doctor: check 20 advertencia por ausencia de odd/review.toml con remedio, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:03aa56775184cb75bf71f49cc3e2d0ef9dc18c8f
- [x] T3 · docs: README, impact-map, ADR 0010 y changelog nombran la ausencia visible   R1 · route:inline · tree:d14a5bf4c59f5e340ffc70924a9dbd242faa5c97

## History
L1 · "que la ausencia de odd/review.toml se vea: la puerta nombra en su reporte que la revision esta apagada por ausencia del archivo, y doctor suma un check de advertencia con su remedio, sin cambiar el default off ni tocar un off declarado"
