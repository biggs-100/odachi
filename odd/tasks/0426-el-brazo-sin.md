# el-brazo-sin
Base: 0854aa01557dc34287406df95a84ef1d83004b5a

## Requirements (verbatim, from the user)
R1 · "el brazo sin skill mide de verdad aunque el cliente recree la copia del home: si es identica a la apartada se retira y la tirada corre"

## Done when
- el mover retira la copia reaparecida en el home solo cuando es byte a byte identica a la copia apartada, comparando ruta y hash de cada archivo
- una copia reaparecida distinta no se toca: la tirada queda como problema y ningun agente corre en ese brazo
- la pagina dice que la copia identica se retira antes de medir y que la identidad no cambia con el binario, sin tiradas pagadas
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0426)

## Steps
- [x] T1 · el mover retira la copia reaparecida identica y la guardia la usa antes de medir   R1 · route:inline · tree:8daeb7d9bb47d567aaf4f0bc0b94acbf69aec510
- [x] T2 · la pagina y el changelog nombran la copia retirada sin tiradas pagadas   R1 · route:inline · tree:ecb0e511be80270afca3cc1bc42ac9fc259e40a3

## History
L1 · "el brazo sin skill mide de verdad aunque el cliente recree la copia del home: si es identica a la apartada se retira y la tirada corre"
L2 · OFICIO · "la copia reaparecida identica se retira; la distinta queda como problema" (porque borrar sin comparar destruiria la copia del usuario y no borrar la identica dejaria el brazo sin skill sin poder medirse en esta maquina)
