# review-y-proof-sin-ruido
Base: 1a5a2bf5b2da631cb4b06e64f25ffe41ebab64f5
Mirror: odd/review-y-proof-sin-ruido/tasks

## Requirements (verbatim, from the user)
R1 · "`odachi review --model <id> ...` usa ese modelo para cada lente en `--exec` vía `{model}` y el veredicto guardado y `odachi review --show` nombran el modelo que realmente se ejecutó y la capa que lo decidió (`from the flag`), nunca otro configurado; cada veredicto registra un modelo por lente y la fuente que lo resolvió"

## Done when
- una corrida de `review --exec` con `--model <id>` guarda ese id bajo cada lente en `models` del veredicto y `review --show` etiqueta su fuente como el flag; sin `--model` el modelo de cada lente resuelto por configuración sigue siendo el estampado; pruebas cubren ambos casos
- `review --show` sobre un veredicto aprobado con filas `CRITICAL` heredadas o descartadas no muestra ninguna en el resumen actual y las imprime bajo un encabezado separado explícito; un veredicto sin filas heredadas no muestra un encabezado vacío
- después de que un `check --run` fallido deja `.undone`, una corrida verde posterior del mismo árbol deja `check` en verde sin ninguna queja `undo:`; un segundo `check --run` concurrente espera al primero o sale con un rechazo claro, y ambos caminos dejan un solo archivo de proof por árbol
- un `check --run` largo emite al menos una línea de progreso visible antes de terminar, y cortarlo por timeout o cancelación no deja descendientes reteniendo el worktree ni el lock; el `.undone` nombra timeout y el siguiente comando sugiere un `--timeout` mayor
- la guía de drive/AGENTS y los mensajes del hook y `plan --done` enuncian la secuencia plan --done → check --run → review → review --ack → commit del task doc; pruebas fijan el mensaje de `plan --done` con worktree sucio nombrando `--commit` y el rechazo del hook nombrando el proof, veredicto o ack que falta
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0507)

## Steps
- [x] T1 · review registra el modelo ejecutado con --model y su fuente, y --show lo nombra   R1 · S1 · route:inline · tree:b7acf58ad428a83451e73fd1c2f2fe8555776ecf
- [x] T2 · review --show separa el resumen causal del arbol de las filas heredadas o descartadas   R1 · S2 · route:inline · tree:75d148d5096e3e14108eec645eed55bc7db7d6cf
- [x] T3 · Un proof verde retira el .undone viejo y check --run serializa corridas concurrentes   R1 · S3 · route:inline · tree:bbc1486f086fb380f48ace30adc196eb1b754891
- [x] T4 · check --run muestra progreso, corta el arbol de procesos al timeout y sugiere mayor --timeout   R1 · S4 · route:inline · tree:4a3e5315e938b9141d37135734dcecb2f8c570a4
- [x] T5 · Guias, hook y plan --done nombran el orden real de cierre y el --commit con worktree sucio   R1 · S5 · route:inline · tree:041ffab307e32a9f3a39d0b7a3b3fa0c3846fdf1
- [x] T6 · El changelog registra la fiabilidad de review y proof como minor (0507)   R1 · S1 · route:inline · tree:d779e1a16fd21410bee848091833a55b60aa293c

## History
L1 · "`odachi review --model <id> ...` usa ese modelo para cada lente en `--exec` vía `{model}` y el veredicto guardado y `odachi review --show` nombran el modelo que realmente se ejecutó y la capa que lo decidió (`from the flag`), nunca otro configurado; cada veredicto registra un modelo por lente y la fuente que lo resolvió"
