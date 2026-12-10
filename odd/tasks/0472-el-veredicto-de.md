# el-veredicto-de
Base: bb78bc1637fd760264c9a34ba763478e0f37c8dd

## Requirements (verbatim, from the user)
R1 · "el veredicto de review y el registro de verify prueban que los bytes juzgados no se movieron durante la ejecucion: snapshot congelado con digest antes y despues, negativa si cambio, y digest sellado en el registro"

## Done when
- review --exec toma un digest del candidato congelado antes de pagar lentes y lo re-mide al terminar: si el arbol congelado se movio, la corrida se niega y no guarda veredicto
- el veredicto guarda el digest del snapshot (schema 14) y los veredictos viejos sin el campo siguen leyendo: odachi review --show imprime el digest
- verify --exec legacy corre sobre el arbol congelado, como review, con el mismo digest antes y despues sellado en su registro: si se mueve, no guarda registro
- go test ./... es verde y odachi check --run "go test ./..." es verde
- ## Unreleased nombra la feature, minor (0472)

## Steps
- [x] T1 · review: digest antes/despues del congelado, negativa si se movio, sello schema 14, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:831b7f764488277280db56153e81cc972e6c641d
- [x] T2 · verify legacy: congelar arbol, digest antes/despues sellado, negativa si se movio, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:744d82863da1e2c10ebdc869665cdf465bf50866
- [x] T3 · changelog: Unreleased nombra 0472, minor   R1 · route:inline · tree:293b050820cd36f9566436fe7c49478414acda2c

## History
L1 · "el veredicto de review y el registro de verify prueban que los bytes juzgados no se movieron durante la ejecucion: snapshot congelado con digest antes y despues, negativa si cambio, y digest sellado en el registro"
