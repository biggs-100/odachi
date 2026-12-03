# un-finding-que

Base: d3907e84d9ff1b5c8ccc81934e94602e52cc2ee6
Light: yes

## Requirements (verbatim, from the user)
R1 · "un finding que dice que un comando fallo nombra el check que lo midio, o no es causal"

## Done when

## Steps
- [ ] T1 · un finding que dice que un comando fallo nombra el check que lo midio, o no es causal   R1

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
