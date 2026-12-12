# el-picker-de
Base: 2108559f0588337420a01bf3ec67c463cfcb95d7

## Requirements (verbatim, from the user)
R1 · "el picker de modelos filtra al escribir y el editor de la TUI mueve un cursor real sobre el texto"

## Done when
- al escribir en el picker de modelos la lista del catálogo se filtra en vivo, backspace borra del filtro y ctrl+u lo limpia, con el cursor siempre visible
- sin coincidencias el picker muestra un estado vacío que nombra la salida de escribir el id a mano, y la entrada manual sigue alcanzable
- en el editor la flecha izquierda y la derecha mueven el cursor, Home y End van a los extremos, Delete borra en el cursor y el cursor se dibuja en su posición
- enter sigue validando como hoy con el rechazo manteniendo el editor abierto, y esc sigue cancelando el borrador
- a 60 columnas ninguna línea supera su ancho tampoco con el filtro o el editor abiertos
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Steps
- [x] T1 · filtrar el picker de modelos al escribir, con estado vacío y salida manual siempre alcanzable   R1 · route:delegated/odachi-worker · skills:tests,tui-design · tree:3f3b88eaf24bd15411aee86b2695886646c234ee
- [x] T2 · mover un cursor real en el editor: flechas, Home, End y Delete con el cursor dibujado   R1 · route:delegated/odachi-worker · skills:tests,tui-design · tree:b86d52cff6db5e32eb2598a7c19e9d1c65dfe4b3
- [x] T3 · registrar la feature en Unreleased del changelog   R1 · route:inline · tree:cd1351486c814da4f68d3f8f5726d627f42448a7

## History
L1 · "el picker de modelos filtra al escribir y el editor de la TUI mueve un cursor real sobre el texto"
L2 · OFICIO · "el filtro del picker tiene el teclado al abrirse y esc limpia antes de cerrar" (porque las letras que filtran son las mismas que navegan con j y k, y un esc de un solo tiempo destruiria el contexto de busqueda)
L3 · OFICIO · "extender el buffer propio del editor con cursor en vez de una dependencia nueva de inputs" (porque el editor actual ya valida en el dominio y una dependencia nueva compraria un segundo ciclo de vida por dos campos)
