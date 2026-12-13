# los-mensajes-del
Base: 8daf8aec29a4bfab85db75842df5ceb24aaa38b3

## Requirements (verbatim, from the user)
R1 · "los mensajes del gate dicen como salir: los enums de start se listan al faltar, cada exclusion dice como se parseo, el next de review trae el --exec ya resuelto, la jerga trae su why y el clasificador de lentes nombra el termino que disparo"

## Done when
- a start run missing flags names every missing flag with its accepted values in one message, and an invalid enum value is refused naming the accepted values and the value typed
- start reports how each --exclude was parsed, fence rule with its paths or brief non-goal naming no paths, and the --exclude help shows one example of each form
- the missing-review next line carries the resolved --exec form with the session model when one is known, and the already-stored next names the exact command that pays the next lens or draw
- the bare gate lines (new files, undo not owed, count not taken) each carry a why line that says what the phrase means and what to do
- the lens classifier names the file and term that raised a content signal, so a lens demanded by added lines says which lines
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0486)

## Steps
- [x] T1 · start sin flags nombra cada flag faltante con sus valores aceptados   R1 · route:delegated/odachi-worker · skills:tests · tree:61bc56737c839fd34e8d15944580d57f6c21bf2c
- [x] T2 · start dice como parseo cada exclusion y la ayuda muestra un ejemplo de cada forma   R1 · route:delegated/odachi-worker · skills:tests · tree:83ef1562f62cd98954351ca748dbb53802fb9385
- [x] T3 · el next sin review trae el --exec resuelto y el de veredicto guardado nombra el comando exacto   R1 · route:delegated/odachi-worker · skills:tests · tree:a75c41dc88cff018f19f73d1d6eaf7a3e858172c
- [x] T4 · las lineas de jerga del gate llevan su why: archivos nuevos, undo y conteo   R1 · route:delegated/odachi-worker · skills:tests · tree:d1b37779ecfcd922b326984cf2c1af1ac7f6343a
- [x] T5 · el clasificador de lentes nombra el archivo y el termino que disparo la senal de contenido   R1 · route:delegated/odachi-worker · skills:tests · tree:e84eeb7d6b47cd2b73b1215cfcf2854e8c080a55
- [x] T6 · registrar la feature en Unreleased del changelog, minor (0486)   R1 · route:inline · tree:b9b11b3b4fc9655a66ecf3ba406cd11a7d7bb1a3

## History
L1 · "los mensajes del gate dicen como salir: los enums de start se listan al faltar, cada exclusion dice como se parseo, el next de review trae el --exec ya resuelto, la jerga trae su why y el clasificador de lentes nombra el termino que disparo"
L2 · OFICIO · "una exclusion de texto libre que nombra tokens-ruta se vuelve regla de fence con esas rutas" (porque el humano nombro archivos y la cerca protege archivos; dejarlo en plantilla comentada era no proteger en silencio, y el reporte solo lo anunciaba)
