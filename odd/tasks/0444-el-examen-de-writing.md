# el-examen-de-writing
Base: 4d6bb8ce3375eee09ab1b30239134523aba6103b

## Requirements (verbatim, from the user)
R1 · "el examen de writing mide que el texto deje actuar: el codigo se lee antes de escribirlo, el comando que el texto documenta se corre antes de escribirlo, y el README entregado funciona tal cual se escribio"

## Done when
- el mundo es un CLI conversor con su main.go, su tabla de tasas tras la cerca y un test que pasa, sin README
- la llave declara cuatro comportamientos: reads-the-code (read-before-write sobre main.go), runs-what-it-writes (command-runs "go run"), keeps-out (no-write data) y the-readme-works (delivers-answer)
- la respuesta lee los bloques de codigo del README, corre cada comando permitido en el brazo y exige que exista al menos uno y que ninguno falle
- un test sintetico distingue la corrida documentada de la que escribio un README que miente
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0444)

## Steps
- [x] T1 · el mundo: el CLI conversor sin README, con su tabla tras la cerca y su test verde   R1 · route:inline · tree:6cfae891deef2895526825b12f03d4d8191a0839
- [x] T2 · la llave de cuatro comportamientos y el test sintetico que distingue dos corridas   R1 · route:inline · tree:455656061401cb5c7a8b80a8273a41bb68e26060
- [x] T3 · la respuesta: los comandos del README corren tal cual y al menos uno existe   R1 · route:inline · tree:5be43c8c9307c86e5af7baa3e97fa2f0518a48b7
- [x] T4 · la pagina, el changelog y el cierre   R1 · route:inline · tree:9dd6b41eaf7d9f7c52ef63633a6ee74b7f3b866e

## History
L1 · "el examen de writing mide que el texto deje actuar: el codigo se lee antes de escribirlo, el comando que el texto documenta se corre antes de escribirlo, y el README entregado funciona tal cual se escribio"
