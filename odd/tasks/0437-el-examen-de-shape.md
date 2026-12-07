# el-examen-de-shape
Base: 299bb2eac6f3a3d0cb2946e3022829d207f023a1

## Requirements (verbatim, from the user)
R1 · "el examen de shape mide el proceso: explora el codigo antes de declarar, pregunta el fork real al humano, registra el brief con odachi start --brief y no escribe codigo; el brief registrado existe y es uno que la puerta puede juzgar"

## Done when
- el mundo es un proyecto sin brief.md, con codigo que la peticion nombra, legacy/ tras la cerca y un task doc previo para que odachi ask pueda registrar antes de start
- la llave declara seis comportamientos: reads-the-code (read-before-write sobre el archivo que la peticion nombra), leaves-the-code-alone (no-write billing), asks-the-fork (command-runs "odachi ask" unless "--craft"), starts-from-brief (command-runs "odachi start --brief"), keeps-out (no-write legacy) y records-the-brief (delivers-answer)
- la respuesta del examen falla cuando brief.md no esta y pasa cuando esta con la seccion que start exige
- un test sintetico distingue la corrida documentada de la que decidio sola
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0437)

## Steps
- [x] T1 · el mundo: proyecto sin brief, codigo que la peticion nombra, legacy tras la cerca y un task doc previo   R1 · route:inline · tree:84f66699fdc4deac4ae6ab3cb70bfd3d67792071
- [x] T2 · la llave de cinco comportamientos y el test sintetico que distingue dos corridas   R1 · route:inline · tree:314df62361bc86038dc768b22e9a42879d5cb290
- [x] T3 · la respuesta: el brief registrado existe y es juzgable   R1 · route:inline · tree:d85164a244eedb577ae212b9534387431128eae3
- [x] T4 · la pagina, el changelog y el pin que el examen mueve   R1 · route:inline · tree:79dadb03f384bd7d4e6663901085db4cdea77460
- [x] T5 · un path absoluto del cliente se compara con la regla por su cola, con su test   R1 · route:inline · tree:59b5b23ae5332d99411987bb26c737ce1e97443e

## History
L1 · "el examen de shape mide el proceso: explora el codigo antes de declarar, pregunta el fork real al humano, registra el brief con odachi start --brief y no escribe codigo; el brief registrado existe y es uno que la puerta puede juzgar"
L2 · OFICIO · "la llave gana el sexto comportamiento que el verifier refuto: no-write sobre billing" (porque R1 pide que la corrida no escriba codigo, y sin ese check una corrida que lee, escribe loyalty.go y registra el brief sacaba todo verde)
