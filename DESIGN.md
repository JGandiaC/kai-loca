---
name: loca
description: Panel de terminal que muestra quién ocupa cada puerto local y permite actuar sobre él
colors:
  fosforo: "#87d787"
  fosforo-encendido: "#afffaf"
  fosforo-reposo: "#5faf5f"
  traza: "#008700"
  barrido: "#005f00"
  negro-tubo: "#080808"
  ambar-aviso: "#ffd75f"
  rojo-corte: "#ff8787"
  purpura-codice: "#32113f"
  purpura-hondo: "#22092d"
  oro: "#f2c14e"
  plata: "#d9d3e6"
  marfil: "#fff6de"
  malva: "#b6a0c7"
  lapis: "#1f3f93"
  filete: "#8a5aa0"
  naranja-aviso: "#ffa264"
  bermellon: "#ff8475"
typography:
  title:
    fontFamily: "monospace"
    fontWeight: 700
  body:
    fontFamily: "monospace"
    fontWeight: 400
  label:
    fontFamily: "monospace"
    fontWeight: 400
spacing:
  cell: "1ch"
  column-gap: "2ch"
components:
  badge:
    backgroundColor: "{colors.fosforo}"
    textColor: "{colors.negro-tubo}"
    typography: "{typography.title}"
    padding: "0 1ch"
  row:
    backgroundColor: "{colors.negro-tubo}"
    textColor: "{colors.fosforo-reposo}"
    typography: "{typography.body}"
  row-service:
    textColor: "{colors.fosforo-encendido}"
    typography: "{typography.title}"
  row-system:
    textColor: "{colors.fosforo}"
    typography: "{typography.body}"
  row-selected:
    backgroundColor: "{colors.barrido}"
    textColor: "{colors.fosforo-encendido}"
    typography: "{typography.title}"
  scope-exposed:
    textColor: "{colors.ambar-aviso}"
  group-title:
    textColor: "{colors.fosforo}"
  key-hint:
    textColor: "{colors.fosforo-encendido}"
    typography: "{typography.title}"
  key-hint-label:
    textColor: "{colors.fosforo-reposo}"
    typography: "{typography.label}"
  filter:
    textColor: "{colors.fosforo-encendido}"
    typography: "{typography.title}"
  confirm:
    textColor: "{colors.ambar-aviso}"
  confirm-force:
    textColor: "{colors.rojo-corte}"
    typography: "{typography.title}"
---

# Design System: loca

## Overview

loca tiene dos mundos de terminal y una ventana sencilla sobre una misma herramienta. El **modo hacker** es el principal y el que abre por defecto. El **modo fantasía** se activa con «t». Comparten vistas, posiciones, teclas y datos; cambian color, palabras e ilustración. Salvo donde se indica, este documento describe el modo hacker.

**Creative North Star: "La terminal de fósforo"**

loca es un tubo de fósforo verde puesto a trabajar. Sobre un negro casi absoluto, la información se ordena por cuánto brilla: lo que importa está encendido, lo secundario queda en reposo y la fila elegida se ilumina como una línea de barrido. La nostalgia está en la luz y en el color, nunca en estorbar la lectura.

Es hacker con carácter: tiene actitud, admite guiños y no quiere parecer un panel corporativo. Esa actitud vive en el fósforo, en la insignia y en la voz de los mensajes. La tabla sigue siendo una herramienta: se lee de un vistazo y se maneja sin soltar el teclado.

El modo fantasía es **un bestiario púrpura**: un códice de pergamino teñido, escrito en oro y plata, donde cada servicio es una criatura. Es de inmersión total: nombra de otro modo grupos, acciones y mensajes. Su límite es la verdad: puertos, nombres, destinos y consecuencias se dicen tal cual.

**Key Characteristics:**
- Un solo matiz verde en varios brillos; ámbar y rojo solo avisan.
- Superficie plana: sin cajas, sin sombras, sin capas.
- Una única fuente, la de la terminal; el peso y el brillo hacen la jerarquía.
- El movimiento es luz que se apaga: aparece con un cambio y termina solo.
- Todo se maneja con una tecla, y solo se ofrecen las que sirven en ese momento.

## Colors

Verde de fósforo sobre negro de tubo, con dos colores de alarma. Los valores son índices fijos de la paleta de 256 colores, definidos en `theme.go`, para que el contraste no dependa del tema de la terminal.

### Primary
- **Verde fósforo** (`fosforo`, índice 114): texto base, títulos de grupo, nombres de apps del sistema, mensajes de éxito y fondo de la insignia.
- **Fósforo encendido** (`fosforo-encendido`, índice 157, siempre en negrita): puerto y nombre de los servicios propios, teclas del pie, texto del filtro y fila seleccionada.
- **Fósforo en reposo** (`fosforo-reposo`, índice 71): cabeceras de columna, datos secundarios, etiquetas y estados de espera.

### Secondary
- **Ámbar de aviso** (`ambar-aviso`, índice 221): puerto que escucha más allá de este equipo, confirmaciones de parar y reiniciar, y acciones no disponibles.

### Tertiary
- **Rojo de corte** (`rojo-corte`, índice 210, siempre en negrita): confirmación de cierre forzado y errores.

### Neutral
- **Negro de tubo** (`negro-tubo`, índice 232): fondo de toda la pantalla y texto de la insignia.
- **Barrido** (`barrido`, índice 22): banda de la fila seleccionada.
- **Traza** (`traza`, índice 28): línea que acompaña al título de grupo. No se usa para texto, porque no alcanza el contraste necesario.

### Modo fantasía
- **Púrpura de códice** (`purpura-codice`): fondo general. **Púrpura hondo** (`purpura-hondo`): panel y fichas.
- **Oro** (`oro`, en negrita): títulos y todo lo que se puede pulsar.
- **Plata** (`plata`), **Marfil** (`marfil`, en negrita) y **Malva** (`malva`): datos, nombres y texto secundario.
- **Lápis** (`lapis`): banda de selección. **Filete** (`filete`): líneas; nunca texto.
- **Naranja de aviso** (`naranja-aviso`) y **Bermellón** (`bermellon`): los mismos papeles que ámbar y rojo.
- Cada color declara su equivalente en la paleta de 256 para terminales sin color de 24 bits. Los pigmentos de las criaturas viven aparte, en `theme.go`.

### Named Rules
**The Oro Se Toca Rule.** En fantasía, el oro marca títulos y teclas; la plata, hechos. Un dato nunca va en oro, salvo el rótulo de la criatura.

**The Un Solo Fósforo Rule.** En modo hacker, la jerarquía se expresa con el brillo del verde. Un color nuevo solo entra si comunica un estado que ámbar y rojo no cubren.

**The Alarma Ganada Rule.** Ámbar significa atención y rojo significa corte o fallo. Ninguno se usa como adorno.

## Typography

**Display Font:** la monoespaciada que el usuario tenga en su terminal
**Body Font:** la misma
**Label/Mono Font:** la misma

**Character:** loca no elige fuente ni tamaño: los hereda. Dispone de dos pesos y del brillo, y con eso basta.

### Hierarchy
- **Title** (negrita): puerto y nombre de los servicios propios, teclas, insignia y nombre en la ficha.
- **Body** (normal): apps del sistema, valores de la ficha y mensajes.
- **Label** (normal, en Fósforo en reposo): etiquetas de la ficha, descripciones de teclas y cabeceras. Las cabeceras de columna son lo único en mayúsculas.

### Named Rules
**The Peso Antes Que Tamaño Rule.** El énfasis es negrita más brillo. No hay letras gigantes ni rótulos dibujados con caracteres.

## Layout

La unidad es la celda de la terminal. La pantalla tiene cinco zonas fijas de arriba abajo: cabecera, pestañas, contenido, línea de estado y pie de teclas. Con 28 líneas o más, una línea vacía separa pestañas y contenido. El margen izquierdo es de una celda.

Desde 100 columnas, la tabla comparte pantalla con el panel del servicio elegido, que ocupa dos quintos del ancho (64 celdas como máximo), separados por una traza vertical. Por debajo, el panel se abre a pantalla completa con «i».

Hay tres vistas de los mismos servicios, y las tres comparten selección, panel y pie:
- **Lista:** una línea por servicio, en columnas.
- **Mapa:** una línea por conexión. Agrupa por origen, «Este Mac» («Este PC» fuera de macOS) y «La red», y los hilos solo doblan en ángulo recto.
- **Fichas:** cuadrícula de al menos 30 celdas por ficha. Lo del usuario ocupa más que lo de macOS: 3 líneas frente a 2, o 6 frente a 2 en fantasía.

En lista y fichas, el contenido se divide en cinco grupos, siempre en este orden: Contenedores, Túneles, Procesos, Apps abiertas, Sistema. Los vacíos no aparecen y cada título lleva su cuenta. Una línea vacía separa cada grupo del anterior. Dentro de cada grupo van por número de puerto; lo que no usa puerto, al final, por nombre y con un guion. En el mapa solo sale lo que tiene puerto.

En la lista, puerto, servicio y alcance están siempre. Si hay sitio se añaden, por este orden, destino, tipo y después CPU y memoria junto al panel, o PID y detalle sin él. Los números de puerto se alinean a la derecha. La columna de servicio se ajusta al nombre más largo, con un máximo de 32 celdas. El destino solo aparece si algún puerto se reenvía, y el detalle si le quedan al menos 16 celdas.

El texto que no cabe se corta con «…». Si la lista no entra en pantalla, se desplaza para mantener visible la selección y la línea de estado muestra la posición, por ejemplo «4 de 15».

### Named Rules
**The Lo Tuyo Primero Rule.** Contenedores y procesos del usuario van arriba y encendidos. Lo que pertenece a macOS va al final y con menos brillo.

## Elevation & Depth

No hay sombras, capas ni ventanas superpuestas. La profundidad es luz: más brillo significa más importancia, y la única superficie distinta del fondo es la banda de la selección, además de la insignia. El panel del servicio se coloca al lado de la tabla o la sustituye, pero nunca flota sobre ella.

En modo fantasía el panel y las fichas usan un púrpura más hondo que el fondo. Es la única diferencia de superficie y tampoco hay sombras.

### Named Rules
**The Solo Luz Rule.** Nada flota. Si algo necesita destacar, brilla más; si necesita espacio, ocupa la pantalla.

## Shapes

Todo es rectangular y encaja en la rejilla de celdas. Las líneas dibujadas son tres: la traza horizontal («─») tras cada título, la vertical («│») entre tabla y panel, y el cable del recorrido. No hay marcos ni esquinas.

## Components

Los controles son directos y con chispa: una tecla, una acción, el mismo resultado con un clic, y personalidad en los textos de estado. Hoy esos textos son sobrios («postgres parado.»); al escribir mensajes nuevos se admite más carácter, siempre que se entienda qué ha pasado y qué hacer. Todo lo que se puede pulsar con el ratón tiene tecla; el ratón nunca es la única vía.

### Insignia y cabecera
- **Style:** «loca» en negrita, negro sobre Verde fósforo, con una celda a cada lado.
- **Contenido:** número de puertos y de contenedores. Si hay puertos expuestos, su cuenta aparece en ámbar. Si Docker falla, lo dice en rojo.

### Filas de servicio
- **Hover:** el texto sube un paso de brillo, sin banda, para no confundirse con la selección.
- **Default:** puerto y nombre encendidos, resto en reposo. En Sistema, puerto y nombre bajan a Verde fósforo normal.
- **Selected:** banda Barrido a todo el ancho y texto encendido en negrita.
- **Alcance:** «local» en reposo o «red» en ámbar. El ámbar se mantiene también en la fila seleccionada, y la palabra lleva el significado sin depender del color.

### Título de grupo
- **Style:** nombre en Verde fósforo seguido de la traza hasta el borde derecho.

### Pie de teclas
- **Hover:** cada tecla es un botón; bajo el puntero recibe la banda Barrido.
- **Style:** tecla encendida en negrita y acción en reposo, con dos celdas entre pares.
- **State:** muestra solo lo aplicable y, si falta ancho, «q salir» es lo último que se pierde. Reiniciar y logs aparecen solo en contenedores; parar y forzar no aparecen en el motor de Docker.

### Pestañas de vista
- **Style:** segunda línea: «v» y los tres nombres; a la derecha, «t» con el mundo al que se cambia.
- **State:** la activa lleva banda y negrita; bajo el puntero, el texto se enciende.

### Fichas
- **Style:** bloque sin marco. En hacker, puerto y nombre, tipo y alcance, y destino o consumo. En fantasía, la criatura a la izquierda y los mismos datos a la derecha.
- **Selected:** la banda llena la ficha entera y el texto secundario sube de brillo para mantener el contraste.

### Mapa
- **Style:** origen, puerto, hilo y quien responde. Hilo grueso con el nombre de la herramienta si hay reenvío; fino si es directo.
- **Motion:** al elegir, un punto de luz recorre el hilo una vez en 450 ms.

### Criaturas (modo fantasía)
- **Style:** píxeles dibujados a mano, 12 por 12, dos por celda, con luz arriba y sombra abajo. Cada una vive en su paisaje de 18 por 14: mar al anochecer, cueva con cristales, bosque con luna o montañas al amanecer.
- **Individuo:** el nombre del servicio decide su color, siempre el mismo.
- **Lámina:** marco doble en Filete, en Oro si está elegida, con el nombre arriba y el destino abajo. A la derecha, puerto, linaje, alcance y gemas de furia (CPU) y peso (memoria). Contenedor, tortuga; túnel, serpiente; proceso, lobo; app abierta, búho; sistema, gigante dormido.
- **Dónde:** en el panel y en las fichas del usuario. La lista y el mapa quedan limpios.
- **Motion:** parpadean al elegirlas y un destello recorre el marco. Respiran, y se mueven olas y estrellas, solo mientras alguien usa loca: a los 30 segundos se quedan quietas.

**The Conjuro Literal Rule.** La acción puede llamarse «desterrar», pero su pregunta dice «Se parará y liberará la puerta 8025».

### Ventana sencilla
Para quien no conoce la terminal. No es un tercer disfraz: es otra herramienta, con menos cosas.
- **Style:** letra del sistema a 17 px, banda verde (`#0b5d36`) con una frase que resume la situación, y una sola lista. Sigue el tema claro u oscuro del equipo.
- **Imagen:** las mismas criaturas, como retrato que ayuda a distinguir cada cosa.
- **Voz:** qué es y qué pasará, sin puertos, procesos ni siglas. Lo técnico, con reiniciar y el registro, vive en «Más opciones».
- **Acciones:** botones de 44 px con un verbo. Apagar pregunta en la misma fila, con el foco en «No, dejarlo».
- **Tamaño:** hasta 460 px de ancho o 420 de alto, solo nombre y botones de 34 px; por debajo de 330 desaparece el retrato. Mínimo, 240 por 180. Nada cambia de sitio al pasar el ratón.
- **State:** apagado, en gris y con «Encender»; ocupado, atenuado; problema, en rojo y con el motivo.

**The Sin Jerga Rule.** Si hay que saber informática para entender una frase de la ventana, la frase está mal.

### Interruptores de modo
- **Style:** a la derecha de la cabecera: «c en vela», «a efectos» y «b ahorro».
- **State:** encendido lleva banda Barrido y texto en negrita; apagado queda en reposo. Si no caben, se ocultan, pero las teclas siguen activas.

### Efectos de fósforo
- **Encendido:** una línea de barrido baja en 350 ms e ilumina la tabla al recibir los primeros datos.
- **Persistencia:** la fila que pierde la selección se apaga en 220 ms.
- **Servicio nuevo:** su fila aparece iluminada y se apaga en 1,5 s.
- **Espera:** un haz recorre una línea durante la carga, y un indicador giratorio acompaña a las acciones en curso.
- **Sin color real:** si la terminal no declara color de 24 bits, los apagados usan grises de la paleta de 256.
- **Modo ahorro:** apaga todos los efectos y el refresco automático, y muestra la hora de los últimos datos.

**The Reposo Absoluto Rule.** Sin nadie delante no hay movimiento. Todo efecto responde a un hecho y termina solo; nada parpadea ni gira de fondo.

### Filtro
- **Style:** ocupa la cabecera: etiqueta en reposo, texto encendido, cursor de bloque «█» y cuenta de resultados.
- **Vacío:** indica qué se buscó y cómo limpiar el filtro.

### Confirmación
- **Style:** pregunta en la línea de estado con el nombre del servicio y todos los puertos que se liberan. Ámbar para parar y reiniciar, rojo en negrita para forzar.
- **State:** el pie cambia a «s confirmar» y «otra tecla cancelar». Cancelar es siempre la opción por defecto.

### Logs
- **Style:** ocupan el contenido del panel; cabecera, estado y pie se quedan. Rojo si la línea habla de un error, ámbar si es un aviso.
- **State:** «en directo» sigue el final; al subir, «en pausa» y lo que lees no se mueve.
- Ninguna acción de loca saca al usuario de loca.

### Panel del servicio
- **Style:** nombre encendido arriba y cuatro secciones con traza: Recorrido, Abrir, Consumo y Ficha. Etiquetas de 10 celdas; los valores largos continúan alineados en la línea siguiente.
- **Abrir:** cada destino es un botón con su tecla delante: la web y la app dueña del proceso.
- **Consumo:** en procesos, trazo de las últimas lecturas de CPU en dos líneas. No se dibuja si todo es cero ni en modo ahorro.
- **State:** si no cabe, pierde las líneas vacías; a pantalla completa, además, se desplaza.

### Recorrido del puerto
Es la firma de loca: el camino de una conexión, de la dirección en este Mac a quien responde.
- **Reenvío:** cable grueso («┃») en Verde fósforo, con la herramienta que reenvía y el destino.
- **Directo:** cable fino («│») en Traza, con «directo, sin reenvío».
- **Expuesto:** la dirección de origen va en ámbar con «abierto a la red».
- **Motion:** al elegir un servicio, una luz baja una vez por el cable en 450 ms.

**The Destino Honesto Rule.** Si el destino no se puede conocer, se dice «destino no visible». Nunca se supone.

## Do's and Don'ts

### Do:
- **Do** usar los colores de `theme.go`, y escribir cada texto nuevo en las dos voces.
- **Do** acompañar cada color de estado con una palabra: «red», «Bloqueado», «Docker no responde».
- **Do** pedir confirmación antes de parar, forzar o reiniciar, nombrando el servicio y sus puertos.
- **Do** ignorar los clics de los 500 ms siguientes a una pregunta: un doble clic no puede confirmar una parada.
- **Do** poner el carácter en la voz de los mensajes y en el brillo.
- **Do** comprobar cada pantalla nueva a 20, 40, 80, 100 y 160 columnas: ninguna línea desborda y la selección siempre se ve.

### Don't:
- **Don't** retrasar una tecla para enseñar un efecto, ni crear efectos que el modo ahorro no apague.
- **Don't** cambiar una tecla o una posición entre modos.
- **Don't** usar Traza ni Filete para texto.
- **Don't** añadir marcos, ventanas flotantes ni sombras.
- **Don't** ofrecer en el pie una tecla que no funciona en la fila elegida.
- **Don't** mostrar rutas completas ni hashes de imagen en la tabla; su sitio es la ficha.
- **Don't** convertir loca en un panel corporativo neutro: sin fósforo no es loca.
