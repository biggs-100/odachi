# verify-juzga-el
Base: 1ae19587ad484be83733708254166f8faede94ab

## Requirements (verbatim, from the user)
R1 · "verify juzga el paso que cierra y no la feature entera, el veredicto guardado estampa quien juzgo cada lente al guardarse, y una revision con filas de cobertura faltantes se completa repreguntando solo esas filas"

## Done when
- odachi verify --step T2 --exec command writes a prompt that names the T2 step and its requirement and no other step, and a verify without --step keeps the whole-feature words of today
- a refuted verify record blocks odachi check with its reason and next line, in every mode; a missing record keeps the mode rule of today
- odachi review --attach file stamps the model the run names (--model or the session) into every lens answer that omits it, and refuses at save time, when no model can be named, naming the stamp
- a verdict refused for missing coverage rows is completed by odachi review --fill --exec command, which re-asks only the missing rows and merges them into the kept answer with no hand JSON
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0485)

## Steps
- [x] T1 · verify --step Tn juzga solo ese paso y su requisito; sin --step, la feature de hoy   R1 · route:delegated/odachi-worker · skills:tests · tree:87b2153b96d22e7c574a889ac525e70139121b17
- [x] T2 · un verify refutado bloquea check en todo modo, con razon y next   R1 · route:delegated/odachi-worker · skills:tests · tree:e98a366774507815afd73690e4d30da5087d0cd6
- [x] T3 · review --attach estampa el modelo nombrado en cada lente que lo omite   R1 · route:delegated/odachi-worker · skills:tests · tree:90bc8073372ce60772fa051967a526a561734667
- [x] T4 · review --fill --exec completa solo las filas de cobertura faltantes   R1 · route:delegated/odachi-worker · skills:tests · tree:48e63cb1c29f4222bd1991bd6e9b436d7e53544f
- [x] T5 · registrar la feature en Unreleased del changelog, minor (0485)   R1 · route:inline · tree:0570335e118cdb47b5f343644e50d1b3d0b91b7d

## History
L1 · "verify juzga el paso que cierra y no la feature entera, el veredicto guardado estampa quien juzgo cada lente al guardarse, y una revision con filas de cobertura faltantes se completa repreguntando solo esas filas"
L2 · OFICIO · "partir el reporte de 15 fricciones en tres features: 0485 los graves de verify y review, despues mensajes y plataforma" (porque un solo feature seria un PR de miles de lineas sin corte revisable; tres conserva el orden sugerido del reporte y cada cierre se puede juzgar solo)
