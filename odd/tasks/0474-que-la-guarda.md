# que-la-guarda
Base: 8b60490c86c17c7d1021c4a988278d35d446480e

## Requirements (verbatim, from the user)
R1 · "que la guarda del candidato que trae su propia regla exista una sola vez en domain/scope y la usen review y verify, que la validacion del snapshot en verify use el predicado que el paquete ya tiene, y que un fallo al limpiar el temporal congelado se nombre en vez de descartarse"

## Done when
- review y verify llaman la misma guarda compartida de domain/scope para rechazar un candidato que trae su opencode.json, sin cambiar el mensaje ni el resultado
- la validacion del snapshot del registro usa canonicalSnapshot del paquete verify: 64 hex minusculas pasa y cualquier otra forma se niega, igual que hoy
- si Discard falla al limpiar el candidato congelado, review y verify lo nombran en su resultado en vez de descartarlo; lo ya guardado no cambia
- go test ./... es verde y odachi check --run "go test ./..." es verde
- ## Unreleased nombra la feature, minor (0474)

## Steps
- [x] T1 · scope: predicado compartido de candidato con regla propia para review y verify, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:9cc4362d6c508a8b83801694a12639c41046cb6f
- [x] T2 · verify: la validacion del snapshot usa canonicalSnapshot del paquete, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:989719c9aa37c20e41dbb3780b45b4502827457f
- [x] T3 · review y verify nombran el fallo de Discard al limpiar el congelado, test rojo   R1 · route:delegated/odachi-worker · skills:tests · tree:8688a0afff61ff30bfc485e80b64d429865c81ee
- [x] T4 · docs: changelog e impact-map nombran la limpieza de la 0474   R1 · route:inline · tree:eceb425476a61cb905708beb13f09f5a62a0d576

## History
L1 · "que la guarda del candidato que trae su propia regla exista una sola vez en domain/scope y la usen review y verify, que la validacion del snapshot en verify use el predicado que el paquete ya tiene, y que un fallo al limpiar el temporal congelado se nombre en vez de descartarse"
