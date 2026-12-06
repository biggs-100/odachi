# la-identidad-de
Base: 47d182c717445271007b2ff6f0bf21375b311210

## Requirements (verbatim, from the user)
R1 · "la identidad de un examen nombra tambien su mundo y su respuesta: un criterio que cambia en el fixture deja de ser el registro pagado"

## Done when
- la identidad hashea los archivos del mundo y de la respuesta ademas del texto de la skill, la tarea y la llave, y un cambio de un byte en cualquiera de los dos mapas cambia la identidad
- skills eval y la puerta de check calculan la misma identidad desde el mismo examen, con las mismas llaves de ruta
- un cambio solo en el mundo del fixture produce una identidad nueva ante la que el registro anterior no cuenta, sin --again ni edicion del registro
- los registros guardados con la identidad anterior quedan en el store sin reescribir: dejan de coincidir y no se borran
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0418)

## Steps
- [x] T1 · la identidad hashea el mundo y la respuesta del examen en eval y en check   R1 · route:inline · tree:d30e2a03eb4785a15b62a5d4f41dcc2c9fb3eb66
- [x] T2 · la pagina y el changelog nombran la identidad nueva sin reescribir la medicion anterior   R1 · route:inline · tree:228b49e9dbb0b8c393b5e15762c4a018f0de4472

## History
L1 · "la identidad de un examen nombra tambien su mundo y su respuesta: un criterio que cambia en el fixture deja de ser el registro pagado"
L2 · OFICIO · "la identidad hashea el mundo y la respuesta ademas del texto, la tarea y la llave" (porque un criterio cambiado solo en el fixture conservaba el nombre del registro pagado y la puerta aceptaba una respuesta que no midio esos bytes)
