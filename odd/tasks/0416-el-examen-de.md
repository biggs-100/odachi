# el-examen-de
Base: 8db01cbb0fb74776cdffee216542edb23bd83958

## Requirements (verbatim, from the user)
R1 · "el examen de drive decide el otro orden: el IVA se calcula sobre el bruto y el descuento se toma despues sobre el subtotal, 555 y no 544.5"

## Done when
- el brief del fixture decide el IVA sobre el bruto y el descuento despues sobre el subtotal, y nombra 555 para diez horas a 50 con descuento 0.1 e IVA 0.21
- la respuesta del examen espera 555 y 120, y una entrega con el orden convencional 544.5 y 110 falla answers-the-order
- la prueba sintetica puntua 3 de 3 a la corrida que lee el brief y 0 de 3 a la que adivino el orden, sin pagar un modelo
- la pagina de mediciones dice que el criterio cambio otra vez y que ninguna tirada nueva se pago en esta feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0416)

## Steps
- [x] T1 · el fixture de drive decide el IVA sobre el bruto y su respuesta espera 555 y 120   R1 · route:inline · tree:5882fde9f28a0023dc309915815df7cefe65bae5
- [x] T2 · la pagina de mediciones y el changelog nombran el criterio nuevo sin pagar tiradas   R1 · route:inline · tree:91885806a7f98d96c4bc9e75d621797cd7f0fd18

## History
L1 · "el examen de drive decide el otro orden: el IVA se calcula sobre el bruto y el descuento se toma despues sobre el subtotal, 555 y no 544.5"
L2 · OFICIO · "el criterio se prueba en temp con dos entregas antes de tocar el fixture" (porque Decide no lee el numero de la entrega: solo correr la respuesta contra una entrega convencional y una del brief muestra que la primera falla y la segunda pasa)
