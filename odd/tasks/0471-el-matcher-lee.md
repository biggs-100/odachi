# el-matcher-lee
Base: 725e2027a4055a4ed01c0b87e7433956b8030575

## Requirements (verbatim, from the user)
R1 · "el matcher lee hsl y oklch y compara el alfa en el mas cercano"

## Done when
- un token hsl casa exacto con su rgb medido y un token oklch casa exacto con su rgb medido
- un token translucido nunca es exacto de una medicion opaca y la distancia del mas cercano incluye el alfa
- go test ./... is green and odachi check --run is green

## Steps
- [x] T1 · parseColor lee hsl y oklch y los convierte a rgb con su alfa   R1 · route:inline · tree:d14489f5779ec000d7691da9250a940f7b9452f1
- [x] T2 · la distancia del mas cercano incluye el canal alfa contra tokens translucidos   R1 · route:inline · tree:d14489f5779ec000d7691da9250a940f7b9452f1

## History
L1 · "el matcher lee hsl y oklch y compara el alfa en el mas cercano"
