# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

La superficie real es una interfaz de terminal para macOS, Linux y Windows. El valor `web` es el más cercano que admite el esquema.

## Users

Desarrolladores, sobre todo en Mac, y también en Linux y Windows. Conocen puertos, procesos y Docker, pero no loca. También personas que nunca han usado una terminal y a las que un desarrollador les deja loca instalada: usan la ventana sencilla, sin jerga.

Los desarrolladores tienen varios proyectos levantados a la vez y necesitan saber qué ocupa un puerto y liberarlo.

## Product Purpose

Muestra qué aplicación o contenedor ocupa cada puerto TCP local, a dónde lleva si se reenvía, y permite actuar sobre él: parar, forzar, reiniciar, ver logs, abrir la web o la app.

## Positioning

Identifica lo que hay detrás del puerto: el contenedor concreto en vez de «Docker», el proyecto en vez de «node», y el destino de un túnel en vez de «ssh».

## Operating Context

Se abre un momento desde la terminal, a menudo junto a un editor, y a veces se deja abierta para mantener el equipo despierto. Anchos habituales: 80 a 160 columnas.

## Capabilities and Constraints

- Un binario de Go sin dependencias, para macOS, Linux y Windows. Solo TCP.
- Abrir la app de un servicio solo existe en macOS. En Windows, los programas de consola no admiten un cierre limpio.
- Licencia MIT.
- Versión portátil en un solo archivo de Python, sin binario: la ventana sencilla y órdenes de terminal, sin el panel.
- Ligereza como requisito: sin trabajo en reposo y con un modo de ahorro de batería.
- Teclado y ratón; todo lo que se hace con el ratón tiene tecla.
- Tres vistas: lista, mapa de conexiones y fichas.
- Ventana sencilla aparte, con lenguaje llano y solo las acciones necesarias.
- Dos modos de terminal: hacker y fantasía. En fantasía cambian también los nombres de acciones y grupos; las teclas son las mismas en ambos.

## Brand Commitments

- Nombre: loca.
- Interfaz en español.
- El modo hacker es verde.

## Evidence on Hand

Capturas en `docs/img`, hechas con loca sobre un sistema ficticio (`docs/demo`). No hay usuarios, métricas ni testimonios que citar.

## Product Principles

- Nombrar lo que el usuario reconoce, no lo que ve el sistema operativo.
- Preguntar antes de parar algo y decir qué se va a liberar.
- No suponer: si un destino no se conoce, se dice.
- Gastar solo cuando pasa algo.
