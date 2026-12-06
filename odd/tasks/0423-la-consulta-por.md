# la-consulta-por
Base: a4e12bfdaad4523b624dd295da68eebb1c5307e7

## Requirements (verbatim, from the user)
R1 · "la consulta por shell solo cuenta si la linea lee el archivo, y el brazo sin skill se niega a medir si la skill reaparece en el home"

## Done when
- una linea de shell solo cuenta como consulta si su primer verbo lee archivos y nombra la ruta: un mensaje de commit o un add que menciona brief.md no cuenta
- antes de cada tirada sin skill se verifica que la skill sigue fuera del home: si reaparece, la tirada queda registrada como problema y ningun agente corre en ese brazo
- la pagina dice que la definicion se estrecho, que la identidad no cambia con el binario y que ninguna tirada se pago en esta feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0423)

## Steps
- [ ] T1 · la consulta por shell solo cuenta lineas que leen y el brazo sin skill verifica su aislamiento   R1 · route:inline
- [ ] T2 · la pagina y el changelog nombran la definicion corregida y la guardia sin tiradas pagadas   R1 · route:inline

## History
L1 · "la consulta por shell solo cuenta si la linea lee el archivo, y el brazo sin skill se niega a medir si la skill reaparece en el home"
