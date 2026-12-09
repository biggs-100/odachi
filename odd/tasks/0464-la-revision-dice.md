# la-revision-dice
Base: e0007cc6724a064bf727d3f9f2cecd88ecc64fb8

## Requirements (verbatim, from the user)
R1 · "la revision dice su costo antes de pagarla y la politica de PR se hace cumplir en CI con pull-request como unico dueno del corte en el payload"

## Done when
- odachi review --show nombra las lentes que esta tree exige, las tiradas por lente y el modelo que pagaria cada una, y sale sin ejecutar revisor ni verificador
- un PR con mas de 400 lineas entre altas y bajas falla el chequeo de CI de este repo salvo la label size:exception, y skills/pull-request declara ser el unico dueno del corte de PR en el payload
- go test ./... es verde y odachi check --run "go test ./..." es verde

## Steps
- [x] T1 · review --show pronostica el costo: lentes exigidas, tiradas por lente y modelo por lente, sin ejecutar revisores   R1 · route:delegated/odachi-worker · skills:tests · tree:4ec1065135340b166fc16793ac48660a00f8eb8c
- [x] T2 · CI falla PRs de mas de 400 lineas salvo size:exception y pull-request es el unico dueno del corte   R1 · route:delegated/odachi-worker · skills:pull-request · tree:b3002f26511eaff0149306282ea53e72cfa4c760

## History
L1 · "la revision dice su costo antes de pagarla y la politica de PR se hace cumplir en CI con pull-request como unico dueno del corte en el payload"
L2 · OFICIO · "pull-request es el unico dueno del corte de PR en el payload; branch-pr, chained-pr y work-unit-commits quedan como copias del home no vendorizadas" (porque tres duenos del mismo corte compiten en cada clon nuevo; el payload promete solo lo que trae)
L3 · OFICIO · "el pronostico de costo vive en review --show y no en un verbo nuevo" (porque show ya es la lectura sin costo del veredicto; un verbo nuevo pagaria superficie para decir lo mismo)
