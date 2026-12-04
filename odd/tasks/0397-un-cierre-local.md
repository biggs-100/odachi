# un-cierre-local
Base: 1b005b619325be6c24baeb2cc2c024fb0dbf6d9c

## Requirements (verbatim, from the user)
R1 · "un cierre local no dice listo para un arbol que CI rechaza por formato, y un delta de solo formato conserva el veredicto y la verificacion"

## Done when
- un archivo sin formatear se rechaza nombrando el archivo antes de que la prueba diga lista
- un arbol que solo se diferencio por gofmt conserva el veredicto y la verificacion del arbol juzgado

## Steps
- [ ] T1 · un cierre local rechaza un arbol sin formatear antes de decir que la prueba esta lista   R1 · route:inline
- [x] T2 · un delta de solo gofmt conserva el veredicto y la verificacion del arbol juzgado   R1 · route:inline · tree:335a4999dcd953cff3af2db42cc99477953a6c87

## History
L1 · "un cierre local no dice listo para un arbol que CI rechaza por formato, y un delta de solo formato conserva el veredicto y la verificacion"
L2 · OFICIO · "El gate local corre la misma verdad de formato que CI: gofmt sobre el rango de la feature" (porque decia listo para un arbol que CI rechazaba y el cierre se pagaba dos veces: el formato se juzga sobre la base del doc al arbol, no sobre el worktree contra HEAD)
L3 · OFICIO · "Un delta de solo gofmt es papeleo solo si el veredicto juzgado aprueba: el waiver y la refutacion resuelven filas, y uno que pide cambios sigue pidiendo" (porque el review mostro que la exencion podia saltarse un blocker, y que leer el campo guardado en vez de la aprobacion efectiva cobraba un review de mas)
