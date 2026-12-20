# continuidad-y-estado
Base: ae4ef0ce24ef0d4b4f3b7972233e88b8294aa871
Mirror: odd/continuidad-y-estado/tasks
Authored: 1115

## Requirements (verbatim, from the user)
R1 · "un documento de continuacion truthful generado desde el estado real del proyecto: la task doc y feature mas reciente, pasos hechos y abiertos, el tree del proof mas reciente, el veredicto y verificacion de ese tree, preguntas abiertas y la version instalada; no inventa hechos cuando falta un artefacto y nombra lo que falta"

## Done when
- `odachi resume` produce un resumen con los datos reales de un fixture (task doc, proof, verdict, verificacion, pregunta abierta y version) y con un fixture incompleto nombra los artefactos ausentes sin inventar valores
- `odachi resume --write` escribe el archivo canonico y `doctor` lo marca stale si cambia el tree del proof o el veredicto; vuelve a no-stale tras regenerarlo
- un fixture de run largo escribe, actualiza y limpia un estado atomico privado; symlinks y rutas fuera del store se rechazan; un estado huerfano o con heartbeat viejo es nombrado por `doctor` como huerfano o stuck y uno vivo se distingue
- las pruebas cubren redaccion de secretos en el estado, reemplazo atomico, limpieza al terminar y lectura tolerante de un estado corrupto; no se imprime el prompt completo ni credenciales
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0515)

## Steps
- [x] T1 · Resume truthful y doctor stale   R1 · S1 · route:inline · tree:2b63c0484636ab889dbb1378488dfbf22fdfc930
- [x] T2 · Estado privado atomico de runs largos y check de doctor   R1 · S2,S3 · route:inline · tree:2b63c0484636ab889dbb1378488dfbf22fdfc930
- [x] T3 · Pruebas de resume, doctor, estado, symlinks y limpieza   R1 · S4 · route:inline · tree:2b63c0484636ab889dbb1378488dfbf22fdfc930
- [x] T4 · Docs, guias y changelog minor de 0515   R1 · S5 · route:inline · tree:2b63c0484636ab889dbb1378488dfbf22fdfc930
- [x] T5 · anadir resume al bloque de uso fijado   R1 · correction · tree:05e3787baeaac5b01e5275626edb6f65ea4b8110
- [x] T6 · no ocultar errores de lectura en resume y doctor   R1 · correction · tree:d5493b741d5ecca0950030fcdaa199de9dfc416d
- [x] T7 · actualizar pin de doctor.go tras el fix   R1 · correction · tree:c85de9f0eca2720e2c0c7c081a60705b6ff4f1b3
- [x] T8 · marcar verdict unknown cuando el proof es ilegible   R1 · correction · tree:f7b5204d3ab66e70ca06a03a1ad8bc178f488d12
- [x] T9 · corregir liveness Windows, race del test y proof con tree vacio   R1 · correction · tree:1a69e3a87985c12449cbf1c88da90e9183cc719a

## History
L1 · "un documento de continuacion truthful generado desde el estado real del proyecto: la task doc y feature mas reciente, pasos hechos y abiertos, el tree del proof mas reciente, el veredicto y verificacion de ese tree, preguntas abiertas y la version instalada; no inventa hechos cuando falta un artefacto y nombra lo que falta"
