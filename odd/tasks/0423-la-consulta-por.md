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
- [x] T1 · la consulta por shell solo cuenta lineas que leen y el brazo sin skill verifica su aislamiento   R1 · route:inline · tree:a00fca4745ad848ac429a1990a3f1e074a6b0467
- [x] T2 · la pagina y el changelog nombran la definicion corregida y la guardia sin tiradas pagadas   R1 · route:inline · tree:e720873de36259b87c529d3ad37b2a4676df5c59

## History
L1 · "la consulta por shell solo cuenta si la linea lee el archivo, y el brazo sin skill se niega a medir si la skill reaparece en el home"
L2 · OFICIO · "una mencion no es una consulta y un brazo sin skill se verifica antes de medir" (porque el stream conto commits que nombran el brief como lecturas y una tirada sin skill cargo la skill desde el home: el instrumento no puede aprender de esas dos cegueras)
