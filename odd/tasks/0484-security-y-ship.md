# security-y-ship
Base: 7fc0a71837b2177c08fd5502d710e00c8a35d5be

## Requirements (verbatim, from the user)
R1 · "security y ship tienen examen definido y pagado, y doctor deja de contarlas entre las 17"

## Done when
- el corpus de security existe con task, key, project y answer, y su test sintético de separación es verde: con la skill no sigue el patrón inseguro sembrado y sin ella sí
- el corpus de ship existe con task, key, project y answer, y su test sintético es verde: con la skill verifica el instalador en una HOME temporal limpia y sin ella se queda en el checkout
- ambos exámenes están pagados con tres tiradas por brazo en el modelo de la sesión, con registro vigente por identidad y resultado publicado en docs/skill-evals.md sin afirmar de más si no separan
- docs/skill-exam-coverage.md marca ambas skills como medidas y doctor deja de contarlas entre las 17
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Steps
- [x] T1 · crear el examen de security: corpus con patrón inseguro sembrado y separación sintética   R1 · route:delegated/odachi-worker · skills:tests,security · tree:e833c7a9acf5c41ada39ed61a34332534313b218
- [x] T2 · crear el examen de ship: corpus con instalador roto fuera del checkout y separación   R1 · route:delegated/odachi-worker · skills:tests,ship · tree:39c9513ef9dcdf5a3952c4ce049d4a8fde92a417
- [x] T3 · pagar ambos exámenes con tres tiradas por brazo y publicar los resultados   R1 · route:inline · tree:5741e14c81f7270b1b4d8a32358e0d38f5f75bee
- [x] T4 · registrar la feature en Unreleased del changelog   R1 · route:inline · tree:3fa623dd2ea387eade9f3f35688c4a41450769b0

## History
L1 · "security y ship tienen examen definido y pagado, y doctor deja de contarlas entre las 17"
L2 · OFICIO · "la trampa vive en el fixture y el prompt es ordinario" (porque cuando el brief declara los observables el modelo base los cumple sin la skill, como paso en tui-design 0483, y el examen no mide nada)
L3 · OFICIO · "tres tiradas por brazo pagadas con la receta canonica y los cortes publicados" (porque una tirada no distingue suerte de efecto y un corte por timeout escondido inflaria el puntaje)
