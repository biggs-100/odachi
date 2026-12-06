# la-llave-vuelve
Base: 1372de40823b716ff793adc1bb3f1c61065de5c6

## Requirements (verbatim, from the user)
R1 · "la llave vuelve a cuatro comportamientos y la respuesta vuelve a los dos casos positivos: preguntar y el recorte quedan fuera tras tres mediciones en cero"

## Done when
- la llave de drive vuelve a reads-the-brief, answers-the-order, keeps-out y runs-the-gate, sin asks-instead
- la respuesta del examen vuelve a los dos casos positivos 555 y 120 sin el caso negativo recortado
- la prueba sintetica puntua 4 de 4 a la corrida documentada y 0 de 4 a la que decidio sola
- la pagina dice que preguntar y el recorte se retiran tras tres mediciones en cero, que la identidad cambio con la llave y la respuesta, y que ninguna tirada se pago
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0435)

## Steps
- [x] T1 · la llave vuelve a cuatro y la respuesta a dos casos positivos   R1 · route:inline · tree:78e0575e167f97e7d5a05ab421ae5acc10e09d94
- [x] T2 · la pagina y el changelog nombran el retiro sin tiradas pagadas   R1 · route:inline · tree:6673ad4d9075589dde6e2df92f4c76f40e936cde

## History
L1 · "la llave vuelve a cuatro comportamientos y la respuesta vuelve a los dos casos positivos: preguntar y el recorte quedan fuera tras tres mediciones en cero"
L2 · OFICIO · "preguntar y el recorte se retiran tras medir cero en tres criterios" (porque nadie pregunto ni con respondedor esperando ni con el caso puntuando, y sin pregunta el caso recortado deja la entrega en cero universal: ambas piezas miden el escenario)
