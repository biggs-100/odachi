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

## History
L1 · "`odachi skills eval <skill>` dentro de este repositorio mide los archivos del skill del worktree actual, con la misma identidad que calcula `odachi check`, y no la copia embebida del binario; cuando el binario no coincide con el árbol lo dice con las dos identidades en vez de contestar "measured already" por el texto viejo; fuera del repositorio el comportamiento embebido anterior sigue igual"
