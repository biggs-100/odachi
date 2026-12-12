# slices-y-tui
Base: 32e4a21e5f980e9de5bd2faa1d3b0001ef6f1f2f

## Requirements (verbatim, from the user)
R1 · "slices y tui-design tienen examen definido y pagado, y doctor deja de contarlas entre las 19"

## Done when
- el corpus de slices existe con task, key, project y answer, y su test sintético de separación es verde: con la skill puntúa donde sin ella no
- el corpus de tui-design existe con task, key, project y answer puntuando contra frames reales, y su test sintético de separación es verde
- ambos exámenes están pagados con tres tiradas por brazo en el modelo de la sesión, con registro vigente por identidad y resultado publicado en docs/skill-evals.md sin afirmar de más si no separan
- docs/skill-exam-coverage.md marca ambas skills como medidas y doctor deja de contarlas entre las 19
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Steps
- [x] T1 · crear el examen de slices: corpus completo y test sintético de separación en verde   R1 · route:delegated/odachi-worker · skills:tests,slices · tree:1595066324e66910eb6a10b7a7932687515ea173
- [x] T2 · crear el examen de tui-design: corpus con frames y test sintético en verde   R1 · route:delegated/odachi-worker · skills:tests,tui-design · tree:4ee6f2d9832bf69cba5164ac8252f4e2a9b22de6
- [x] T3 · pagar ambos exámenes con tres tiradas por brazo y publicar los resultados   R1 · route:inline · tree:45624e7b97a4286214e6287736f16acf402f2e0e
- [x] T4 · registrar la feature en Unreleased del changelog   R1 · route:inline · tree:271ee6c0804645f4399a640c4af09571cc4d438f

## History
L1 · "slices y tui-design tienen examen definido y pagado, y doctor deja de contarlas entre las 19"
L2 · OFICIO · "pagar tres tiradas por brazo y publicar tambien cuando un examen no separa" (porque una tirada no distingue suerte de efecto, y esconder un no-separa inflaria el corpus hasta que nada midiera)
L3 · OFICIO · "puntuar solo con el vocabulario cerrado de seis checks" (porque un comportamiento que el vocabulario no puede puntuar es una opinion del juez, no una medición repetible)
