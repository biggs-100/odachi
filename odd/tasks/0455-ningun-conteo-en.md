# ningun-conteo-en
Base: 8ae3da0e8fccbf7887bb2505a0eb27421225d795

## Requirements (verbatim, from the user)
R1 · "ningún conteo en prosa afirma lo que el árbol desmiente: el README deja de decir cuántas skills hay, la línea de doctor en usage deja de decir cuántos checks son, y un archtest falla cuando una afirmación numérica sobre esos conteos vuelve a discrepar del árbol"

## Done when
- un archtest cuenta los SKILL.md bajo skills/ y los checks que doctor declara, y falla nombrando el archivo cuando una afirmación numérica sobre esos conteos aparece en README.md, usage.go o los comentarios de doctor
- el README ya no afirma cuántas skills hay ni cómo se reparten entre proyecto y home
- la línea de doctor en usage y los comentarios de internal/domain/doctor e internal/app/doctor ya no afirman un conteo de checks
- el resumen que doctor imprime en runtime sigue contando y su prueba sigue fijándolo
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Steps
- [x] T1 · un archtest mide skills y checks y falla nombrando la afirmación numérica que discrepa   R1 · route:inline · tree:5edf5e08f46a488740da4c2b3b4993f0bb79c027
- [x] T2 · el README y la línea de doctor en usage dejan de afirmar conteos   R1 · route:inline · tree:5edf5e08f46a488740da4c2b3b4993f0bb79c027
- [x] T3 · los comentarios de los paquetes doctor dejan de afirmar un conteo   R1 · route:inline · tree:5edf5e08f46a488740da4c2b3b4993f0bb79c027
- [x] T4 · los tests fijan la forma sin número y el resumen en runtime sigue contando   R1 · route:inline · tree:5edf5e08f46a488740da4c2b3b4993f0bb79c027
- [x] T5 · ## Unreleased lo nombra y check --run cierra verde   R1 · route:inline · tree:0cd68298e9ee52a890c9bc8e938115a4b7579ee3

## History
L1 · "ningún conteo en prosa afirma lo que el árbol desmiente: el README deja de decir cuántas skills hay, la línea de doctor en usage deja de decir cuántos checks son, y un archtest falla cuando una afirmación numérica sobre esos conteos vuelve a discrepar del árbol"
