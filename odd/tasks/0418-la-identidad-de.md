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
- [ ] T1 · la identidad hashea el mundo y la respuesta del examen en eval y en check   R1 · route:inline
- [ ] T2 · la pagina y el changelog nombran la identidad nueva sin reescribir la medicion anterior   R1 · route:inline

## History
L1 · "la identidad de un examen nombra tambien su mundo y su respuesta: un criterio que cambia en el fixture deja de ser el registro pagado"
