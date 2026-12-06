# una-tirada-con
Base: e600c7028ef0bfba75bc361e3ff8ee3ebafa5dac

## Requirements (verbatim, from the user)
R1 · "una tirada con una pregunta abierta recibe la respuesta del examen: el evaluador contesta lo que el fixture deja sin decidir"

## Done when
- el corpus carga respond.txt como la respuesta del examen y un examen sin ese archivo se comporta como hoy
- durante la corrida el evaluador vigila los task docs del brazo y contesta cada pregunta abierta nueva una vez con odachi ask --answer
- la llave de drive vuelve a cinco comportamientos con asks-instead y la respuesta suma el caso negativo clamped a cero
- la pagina dice que el respondedor existe, que la identidad cambio con la llave, el mundo y la respuesta, y que ninguna tirada se pago
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0433)

## Steps
- [x] T1 · el corpus carga la respuesta y el evaluador contesta preguntas durante la corrida   R1 · route:inline · tree:912c77ca81febef625f2fa80bd6fcbfe56b125f8
- [x] T2 · la llave vuelve a preguntar y la respuesta suma el caso negativo   R1 · route:inline · tree:fd4dadcb7d6e890b6ea238cdf2c5c7e3f1dee2b4
- [x] T3 · la pagina y el changelog nombran el respondedor sin tiradas pagadas   R1 · route:inline · tree:3ae5ae8b3d568e3fd50e0564065a35fa34e7b45e

## History
L1 · "una tirada con una pregunta abierta recibe la respuesta del examen: el evaluador contesta lo que el fixture deja sin decidir"
L2 · OFICIO · "el respondedor contesta en la tirada y el caso negativo puntua usar la respuesta" (porque preguntar sin respondedor midio cero en doce tiradas: el acto necesita respuesta y una consecuencia en la entrega para ser el camino, no un gesto)
