# un-finding-que
Base: d3907e84d9ff1b5c8ccc81934e94602e52cc2ee6
Light: yes

## Requirements (verbatim, from the user)
R1 · "un finding que dice que un comando fallo nombra el check que lo midio, o no es causal"

## Done when

## Steps
- [x] T1 · un finding que dice que un comando fallo nombra el check que lo midio, o no es causal   R1 · tree:931a86655f4773fb874525aa6d0e0478d90942aa

## History
L1 · "un finding que dice que un comando fallo nombra el check que lo midio, o no es causal"
L2 · OFICIO · "La fila de check que escribe el reviewer se juzga contra la medicion antes de descartarse: un check que paso o que no corrio se rechaza con su nombre" (porque el prompt prohibe correr comandos, asi que la unica fuente de un comando es el check que el tool ya midio; descartar en silencio dejaba un approved detras de una afirmacion falsa)
L3 · OFICIO · "La validacion vive en los dos puntos donde una respuesta se acepta: el parse por lente y el save que usa --attach" (porque el camino exec descarta la fila antes del save, asi que validar solo en el save no la veia; el primer test siguio verde con el guard puesto en el lugar equivocado)
L4 · CAMBIO R1 · "un finding que pide cambios lleva su prueba: path:line del candidato o check:<nombre> de una fila medida, y una fila medida como pasada se rechaza"
L5 · OFICIO · "La prueba de un finding es estructural: path:line del candidato o check:<nombre> de una fila medida, y el vocabulario de prosa se retira" (porque adivinar ingles no tiene fondo: tres rondas del verifier trajeron tres frases nuevas, y un campo tipado si tiene borde; el costo es que un finding bloqueante sin prueba ya no se guarda)
L6 · OFICIO · "El R1 se cambio con ask --change a las palabras que describen la prueba estructural" (porque el verifier juzga contra las palabras del requisito, y las originales describian el enfoque por prosa que se descarto; el codigo no se fuerza para cumplir una frase que ya no se quiere)
L7 · OFICIO · "Agregar proof al veredicto mueve el schema a 12" (porque un binario que conoce el schema 11 aceptaria la cabecera y despues rechazaria la llave nueva como 'unknown field' en vez de pedir upgrade; el paquete schema existe exactamente para eso)
L8 · OFICIO · "La prueba se juzga en el save, despues de Earned, y no en el parse por lente" (porque Earned baja a WARNING un finding cuya linea no gana el floor, asi que juzgar antes hacia que la misma respuesta se rechazara por --exec y se guardara por --attach)
L9 · OFICIO · "La prueba path:line debe existir en el arbol del candidato, no solo tener forma" (porque el verifier mostro que una ruta vacia y una ruta inexistente pasaban; se exige que el path este entre los cambiados o exista en el arbol, y no que sea una ruta cambiada, porque un caller roto tambien es un finding)
L10 · OFICIO · "El cierre de un feature rebasado se hace en una rama nueva desde main con un solo commit" (porque el gate cierra el doc mas nuevo del arbol y el store guarda un veredicto por arbol; rebasar movia el doc y la base, y el arbol ya juzgado no se podia cerrar)
L11 · OFICIO · "La fila descartada no debe prueba: el predicado que decide es Finding.Blocks" (porque el review mostro que la pareja causal+severidad rechazaba con 'requests changes with no proof' una fila que el humano ya habia descartado, mientras Validate derivaba approved para esa misma lista)
L12 · OFICIO · "Una refutacion cita el path del finding, y el archivo que lo contradice va en la prosa" (porque el primer refutador mostro en schema.go que Current es 12 y la regla rechazo la cita por ser otro path; el localizador apunta al finding y el argumento se lee)
L13 · OFICIO · "La correccion se revisa con --since, no con las cuatro lentes sobre todo el candidato" (porque el delta eran dos archivos y --since pago una lente sobre lo que cambio, heredando las filas de los bytes que nadie toco)
