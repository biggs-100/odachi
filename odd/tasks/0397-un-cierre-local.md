# un-cierre-local
Base: 1b005b619325be6c24baeb2cc2c024fb0dbf6d9c

## Requirements (verbatim, from the user)
R1 · "un cierre local no dice listo para un arbol que CI rechaza por formato, y un delta de solo formato conserva el veredicto y la verificacion"

## Done when
- un archivo sin formatear se rechaza nombrando el archivo antes de que la prueba diga lista
- un arbol que solo se diferencio por gofmt conserva el veredicto y la verificacion del arbol juzgado

## Steps
- [ ] T1 · un cierre local rechaza un arbol sin formatear antes de decir que la prueba esta lista   R1 · route:inline
- [ ] T2 · un delta de solo gofmt conserva el veredicto y la verificacion del arbol juzgado   R1 · route:inline

## History
L1 · "un cierre local no dice listo para un arbol que CI rechaza por formato, y un delta de solo formato conserva el veredicto y la verificacion"
