# el-proof-no
Base: 32734382029bfeedfdb12d211070112b84b63770
Light: yes

## Requirements (verbatim, from the user)
R1 · "el proof no paga el LookPath de cada git: el binario se resuelve una vez por PATH y el log de cache deja de pesar 53 MB"

## Done when

## Steps
- [x] T1 · el proof no paga el LookPath de cada git: el binario se resuelve una vez por PATH y el log de cache deja de pesar 53 MB   R1 · tree:f0d454909e565fee57298bbc33715b4e8ada7276

## History
L1 · "el proof no paga el LookPath de cada git: el binario se resuelve una vez por PATH y el log de cache deja de pesar 53 MB"
L2 · OFICIO · "El memo se indexa por PATH y PATHEXT, no por proceso, para que un fixture que pone un wrapper al frente siga corriendo su binario" (porque candidate_test.go instala un git.bat al frente del PATH y espera que el producto lo levante; un memo por proceso habria fijado el git real y roto esa prueba)
L3 · OFICIO · "Los fixtures preguntan gitx.Binary() en vez de resolver git por su cuenta" (porque cmd/odachi no llama a gitx en sus tests, asi que un memo solo en el borde del producto no habria tocado el log de 45.8 MB: el costo lo pagaban los fixtures)
