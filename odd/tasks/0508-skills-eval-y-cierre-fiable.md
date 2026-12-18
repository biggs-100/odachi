# skills-eval-y-cierre-fiable
Base: b4c7eb4a37d2082497879be8b830b04faf5b9eae
Mirror: odd/skills-eval-y-cierre-fiable/tasks

## Requirements (verbatim, from the user)
R1 · "`odachi skills eval <skill>` dentro de este repositorio mide los archivos del skill del worktree actual, con la misma identidad que calcula `odachi check`, y no la copia embebida del binario; cuando el binario no coincide con el árbol lo dice con las dos identidades en vez de contestar "measured already" por el texto viejo; fuera del repositorio el comportamiento embebido anterior sigue igual"

## Done when
- en un repo con `skills/<slug>` modificado en el worktree, `odachi skills eval <slug>` calcula la misma identidad que `odachi check` y nunca responde "measured already" por la identidad del binario; fuera de un repo sigue midiendo la copia embebida; una prueba fija la identidad del árbol
- un cambio solo documental de un skill medido puede cerrar con el waiver registrado en el task doc y su razón, o con el examen pagado; el rechazo sin waiver lista los brazos (`with`, `without`), los draws y el costo antes de ejecutar, y un test fija el mensaje
- `review --show` imprime tamaño del prompt y cantidad de paths antes de pagar; sobre el límite configurado el mensaje trae el tamaño y cómo partirlo; una `inspection` incompleta enumera todos los paths faltantes y el reintento de lentes faltantes conserva los ya aprobados
- después de aprobar 3 de 4 lentes, `review --show` no muestra `ack: pending`, `review --ack` rechaza con el motivo, y el comando siguiente incluye `--lens` con todos los lentes faltantes separados por coma
- el proof del repo y CI usan un timeout de Go explícito que aguanta la suite de Windows; un timeout de paquete Go produce un mensaje distinto del timeout del proof con el flag sugerido; la fila undo de un proof verde no vuelve a correr una suite completa cuando no cambió el código revertido, y no aparece el aviso de `unlinkat` al limpiar el candidato congelado
- una corrección de review posterior a todos los pasos cerrados tiene su propio commit de código, su proof y su review, y el commit `docs(Tn)` sigue separado; el tope de 400 líneas no bloquea esa corrección
- una prueba del hook con `ODACHI_BIN` fija que usa el binario indicado; con un veredicto de schema mayor que el binario instalado el mensaje nombra el binario actual de la rama
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0508)

## Steps
- [x] T1 · skills eval mide los archivos del skill del worktree, no los embebidos del binario   R1 · S1 · route:inline · tree:f31451b51a62f7475dc8bf46f53bf1580a29dfae
- [x] T2 · El examen de skill acepta waiver registrado y el rechazo nombra brazos, draws y costo   R1 · S2 · route:inline · tree:812e23108fee136ecfcc07ad8477dfbcbf174c39
- [x] T3 · review --show muestra tamano y paths del prompt y detalla la inspeccion incompleta   R1 · S3 · route:inline · tree:96bf4280735713527879823bf9b7847c4cb8de54
- [x] T4 · Un veredicto parcial no ofrece ack, ack lo rechaza y el next lista todos los lentes faltantes   R1 · S4 · route:inline · tree:3fc7027c1f7e1f1c25fd03b273a32a811f07cd75
- [x] T5 · El proof usa timeout explicito, distingue timeout de paquete y el undo liviano limpia candidatos   R1 · S5 · route:inline · tree:6e79dbede1e7dbf2745fe95deb1e1e0f384849b0
- [x] T6 · La correccion de review tras cerrar pasos tiene commit, proof y review propios sin mezclar docs   R1 · S6 · route:inline · tree:13a1f5d0105d1d89dfb4a31cf1fbf97db4913c7b
- [x] T7 · El hook usa ODACHI_BIN y explica el binario del arbol ante un schema mas nuevo   R1 · S7 · route:inline · tree:2732252b62ea1c30451ffd6f75b5d7b6e3cfc4f9
- [x] T8 · El changelog registra skills-eval y cierre fiable como minor (0508)   R1 · S1 · route:inline · tree:b1cdbc99023090a82328e37e5e2f8a96449dd48c
- [x] T9 · aprender el hook con ODACHI_BIN en doctor e init   R1 · tree:6444efb62645c3f884d88e512274ad7eacab0869
- [x] T10 · actualizar el pin de tamano de init.go   R1 · tree:429be51b819f2c85c4d9f35cb820bd07dfcae3cd
- [x] T11 · cerrar fail-open en review --ack cuando falla la lectura del worktree   R1 · tree:d675583d03ec465792b8a1ce1d3c054e888f0345

## History
L1 · "`odachi skills eval <skill>` dentro de este repositorio mide los archivos del skill del worktree actual, con la misma identidad que calcula `odachi check`, y no la copia embebida del binario; cuando el binario no coincide con el árbol lo dice con las dos identidades en vez de contestar "measured already" por el texto viejo; fuera del repositorio el comportamiento embebido anterior sigue igual"
