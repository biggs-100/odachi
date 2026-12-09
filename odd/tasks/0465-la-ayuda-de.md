# la-ayuda-de
Base: 9fb3bd97b9e2db1a0470edfd68b009e508536eab

## Requirements (verbatim, from the user)
R1 · "la ayuda de init dice la verdad, el gate nombra la fuente del modo de review, el bench presupuesta el costo de cerrar y undo lista agrupado por tipo"

## Done when
- el usage de init no presenta --global como opt-in ni contradice el default de skills entre sus secciones, y un test fija las frases de semantica del alcance y del modo
- odachi review mode status nombra el modo efectivo y su fuente en proyecto nacido y en adoptado, y check nombra esa fuente cuando el gate de review decide
- odachi bench publica comandos y prompts humanos por journey de cierre de paso con un baseline que falla si el costo crece
- odachi undo --list agrupa por tipo de artefacto con conteo por grupo antes de la lista de entradas
- go test ./... es verde y odachi check --run "go test ./..." es verde

## Steps
- [x] T1 · usage de init veraz: --global sin opt-in, default de skills unico y frases fijadas por test   R1 · route:delegated/odachi-worker · skills:tests · tree:29f0deb231e3e43bf26eb8dcdcfc5747f38b0f60
- [x] T2 · review mode status y check nombran modo efectivo y fuente que lo decidio   R1 · route:delegated/odachi-worker · skills:tests · tree:5e9b07931c172eed08d672eb31fdb0f8735602a2
- [x] T3 · bench presupuesta el cierre: comandos y prompts humanos por journey con baseline   R1 · route:delegated/odachi-worker · skills:tests · tree:560f034575f1737c228009af39d9a345a6ec7d90
- [x] T4 · undo --list agrupa por tipo de artefacto con conteo por grupo   R1 · route:delegated/odachi-worker · skills:tests · tree:b18cae39240c317a6cac678a189acd3831550c0f

## History
L1 · "la ayuda de init dice la verdad, el gate nombra la fuente del modo de review, el bench presupuesta el costo de cerrar y undo lista agrupado por tipo"
L2 · OFICIO · "el default de skills es stored choice, luego copia existente, luego home; toda prosa dice eso" (porque es lo que el codigo ya hace segun la descripcion del flag y el impact-map; tres textos no pueden contar tres defaults)
L3 · OFICIO · "los defaults de modo no cambian; solo se nombra la fuente que decidio" (porque nacido on y adoptado off son dos historias distintas que el usuario debe poder ver, no un comportamiento a unificar por decreto)
