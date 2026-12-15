# el-codigo-generado
Base: 050729f29f0a8f39b8a9b551a079b643eacf6232

## Requirements (verbatim, from the user)
R1 · "el codigo generado por convencion incorporada no entra entero al prompt: cabecera estandar de generado, dist/, build/, *.min.* y lockfiles se resumen en pocas lineas que nombran la ruta, su tamaño y que es generado"

## Done when
- un diff con un bundle bajo dist/ o con cabecera de generado llega al prompt resumido nombrando ruta, tamaño y que es generado, sin su contenido entero
- una linea con token dentro de un archivo generado por convencion no levanta la senal de secretos ni sube la clase a Full
- la palabra token suelta en una linea de prosa no levanta Full, y token con asignacion o valor entre comillas si lo levanta
- un secreto con contexto en codigo normal sigue levantando Full y las cuatro lentes
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0494)

## Steps
- [x] T1 · el diff resume los archivos generados por convencion nombrando ruta y tamaño   R1 · route:delegated/odachi-worker · skills:tests · tree:9018e13341a654f2221a370ae66daa68ffd9072d
- [x] T2 · el piso ignora los archivos generados y la señal de secretos exige contexto de credencial   R1 · route:delegated/odachi-worker · skills:tests · tree:75582784ecd086213ab7f01a235fde5a22322a0a
- [x] T3 · registrar la feature en Unreleased del changelog, patch (0494)   R1 · route:inline · tree:ca355be96c0d39eb13291ee03a295dbf0d013c48

## History
L1 · "el codigo generado por convencion incorporada no entra entero al prompt: cabecera estandar de generado, dist/, build/, *.min.* y lockfiles se resumen en pocas lineas que nombran la ruta, su tamaño y que es generado"
