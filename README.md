# loca

**L**ocaliza, **O**bserva, **C**ontrola, **A**paga.

![loca: quién ocupa cada puerto, a dónde lleva y cómo pararlo](docs/img/banner.svg)

Qué app o contenedor ocupa cada puerto de tu equipo, a dónde lleva y cómo pararlo. En una terminal, con teclado o ratón, o en una ventana sencilla para quien nunca ha visto una. Para macOS, Linux y Windows.

<picture>
  <source media="(prefers-reduced-motion: reduce)" srcset="docs/img/panel.png">
  <img src="docs/img/panel.gif" alt="El panel de loca se enciende, la selección recorre contenedores y túneles, y un servicio nuevo aparece iluminado en la lista">
</picture>

<sub>loca funcionando sobre un sistema de ejemplo. El brillo de tubo es de la grabación.</sub>

## Instalar

Descarga el ejecutable de tu sistema en [Releases](https://github.com/JGandiaC/kai-loca/releases/latest) o compílalo.

Los ejecutables no están firmados. En macOS y Linux hay que dar permiso al archivo la primera vez:

```sh
chmod +x loca-*
xattr -d com.apple.quarantine loca-*   # solo macOS
```

En Windows, si SmartScreen avisa: «Más información» y «Ejecutar de todas formas».

### Versión portátil, sin binario

Si no puedes o no quieres usar un ejecutable, [`loca.py`](portable/loca.py) es un solo archivo de texto que funciona con Python 3.8 o posterior, sin instalar nada más:

```sh
curl -LO https://github.com/JGandiaC/kai-loca/releases/latest/download/loca.py
python3 loca.py               # abre la ventana sencilla
python3 loca.py --list        # imprime la tabla
python3 loca.py --stop 3000   # para lo que ocupa un puerto
```

En Windows, con Python instalado, usa `python loca.py`.

Trae la ventana completa: abrir, apagar, reiniciar, registro de Docker y modo vela. No trae el panel de terminal, así que tampoco los modos hacker y fantasía ni las vistas de mapa y fichas.

### Compilar

Requiere Go 1.22 o posterior.

**macOS y Linux**

```sh
git clone https://github.com/JGandiaC/kai-loca.git
cd kai-loca
go build -ldflags='-s -w' -o loca .
sudo ln -s "$PWD/loca" /usr/local/bin/loca
```

**Windows 10 o posterior**, en PowerShell y mejor con Windows Terminal

```powershell
git clone https://github.com/JGandiaC/kai-loca.git
cd kai-loca
go build -ldflags="-s -w" -o loca.exe .
.\loca.exe
```

Es un solo binario sin dependencias. Al cerrarlo no deja nada en marcha. Para compilar desde otro sistema: `GOOS=windows GOARCH=amd64 go build -o loca.exe .`

### Un icono para quien no usa la terminal

```sh
./loca --shortcut
```

Crea una app en `~/Applications` en macOS, una entrada en el menú de aplicaciones en Linux o un acceso directo en el escritorio en Windows. Abre directamente la [ventana sencilla](#ventana-sencilla).

### Qué cambia en cada sistema

| | macOS | Linux | Windows |
|---|---|---|---|
| Ver puertos, contenedores y túneles | sí | sí | sí |
| `x` parar un proceso | SIGTERM | SIGTERM | solo programas con ventana; el resto, con `K` |
| `g` abrir la app del servicio | sí | no | no |
| Ventana sencilla | ventana propia | Chrome, Chromium, Edge o Brave sin pestañas; si no hay, el navegador | Edge o Chrome sin pestañas |
| `c` en vela | `caffeinate` | `systemd-inhibit` | API de Windows |
| `o` abrir la web | sí | con `xdg-open` | sí |
| Apps abiertas sin puerto | sí | en escritorios con systemd, como GNOME o KDE | sí |
| Programas de terminal sin puerto | sí | sí | no |
| Procesos de otros usuarios | se ven; pararlos pide `sudo` | se ve el puerto; el resto pide `sudo` | se ve el nombre; el resto pide administrador |

## Saber quién ocupa un puerto

La lista separa lo tuyo de lo que trae el sistema: contenedores, túneles, procesos, apps abiertas y sistema. Lo que no usa ningún puerto también sale, con un guion: aplicaciones con ventana, programas que lanzaste desde una terminal y contenedores sin puertos publicados. Un `node` aparece con el nombre de su proyecto y un contenedor con el suyo, no como «Docker».

`ALCANCE` dice si el puerto solo escucha en este equipo (`local`) o también para otros (`red`, en ámbar).

## Ver a dónde lleva

Al elegir un servicio, el panel dibuja el recorrido de una conexión. Un cable grueso es un reenvío; uno fino, un proceso que responde directamente.

| Contenedor | Túnel | Proceso |
|:--|:--|:--|
| <img src="docs/img/recorrido-docker.png" alt="127.0.0.1:5432, solo este Mac, reenvío de Docker, hasta tienda-db:5432"> | <img src="docs/img/recorrido-tunel.png" alt="127.0.0.1:15432, solo este Mac, reenvío por ssh vía bastion, hasta db.interna:5432"> | <img src="docs/img/recorrido-directo.png" alt="Puerto 5173 abierto a la red, directo, sin reenvío, hasta node con pid 3100"> |

Reconoce Docker, `ssh -L` y `-D`, `kubectl port-forward` y `socat`. Si un túnel no declara el destino en su comando, loca lo dice en vez de suponerlo.

## Elegir cómo verlo

`v` cambia de vista, y `1` `2` `3` van directas a cada una. La selección se conserva.

| Vista | Para qué |
|-------|----------|
| **Lista** | encontrar un puerto y comparar servicios |
| **Mapa** | ver todas las conexiones a la vez: qué solo alcanza tu equipo, qué está abierto a la red y por dónde pasa cada una |
| **Fichas** | reconocer cada servicio de un vistazo, con su destino o su consumo |

<img src="docs/img/mapa.png" alt="Vista de mapa: desde Este Mac y desde La red salen líneas hacia cada puerto, pasan por Docker, kubectl o ssh y llegan a quien responde">

En fichas, las flechas se mueven también en horizontal.

## Modo fantasía

<picture>
  <source media="(prefers-reduced-motion: reduce)" srcset="docs/img/fichas-fantasia.png">
  <img src="docs/img/fantasia.gif" alt="Al pulsar fantasía, el panel verde se convierte en un códice púrpura y dorado donde cada servicio es una criatura en píxeles">
</picture>

`t` cambia entre el modo hacker y un bestiario. `loca --fantasy` arranca en él.

| Criatura | Es | Porque |
|----------|----|--------|
| Tortuga | un contenedor | lleva la casa a cuestas |
| Serpiente | un túnel | entra por un sitio y sale por otro |
| Lobo | un proceso | anda despierto y por su cuenta |
| Búho | una app abierta | te mira desde su ventana |
| Gigante dormido | algo del sistema | mejor no despertarlo |

Cada servicio tiene su color y su paisaje: mar, cueva, bosque o montaña. En las fichas, las gemas de **furia** son CPU y las de **peso**, memoria. Las criaturas se mueven mientras usas loca y se quedan quietas a los 30 segundos sin tocar nada, para no gastar.

Cambian las palabras, pero **las teclas son las mismas** y los puertos, nombres y destinos no se tocan. Antes de actuar, la pregunta dice siempre lo que ocurrirá: «¿Desterrar a tienda-correo? Se parará y liberará la puerta 8025».

| Tecla | Hacker | Fantasía |
|-------|--------|----------|
| `x` | parar | desterrar |
| `K` | forzar | fulminar |
| `r` | reiniciar | renacer |
| `l` | logs | susurros |
| `o` | web | portal |
| `g` | app | amo |
| `i` | info | leyenda |
| `/` | filtrar | rastrear |

## Ventana sencilla

<img src="docs/img/ventana.png" width="560" alt="Ventana con el título Tienes 7 cosas en marcha y una lista: página web en construcción, base de datos, memoria rápida… cada una con botones Abrir y Apagar">

Para quien no sabe qué es un puerto, ni falta que le hace. `w` la abre desde el panel, y `loca --window`, directamente.

- Dice qué es cada cosa con palabras normales: «Base de datos: guarda información para otros programas».
- Solo tiene lo necesario: **Abrir**, **Apagar** y que el equipo no se duerma.
- En «Más opciones», los contenedores se pueden **reiniciar** y **ver su registro** en directo, sin salir de la ventana.
- Antes de apagar, explica qué pasará y si se podrá volver a encender. Los contenedores se encienden desde la misma ventana.
- Las aplicaciones abiertas tienen su apartado, con **Ver** (en macOS) y **Cerrar**.
- Lo del sistema va aparte y no se puede apagar.
- «Datos para quien te ayude» guarda el puerto y el PID, por si alguien los pide.

Puedes encogerla hasta dejarla en una esquina: se queda solo con nombres y botones. Al agrandarla vuelven las explicaciones y «Más opciones». En macOS recuerda tamaño y posición.

Sigue el modo claro u oscuro del equipo. Al cerrarla, loca termina.

## Parar, reiniciar y abrir

<picture>
  <source media="(prefers-reduced-motion: reduce)" srcset="docs/img/parar.png">
  <img src="docs/img/parar.gif" alt="Con el ratón se elige el contenedor tienda-correo, se pulsa parar, se confirma y desaparece de la lista">
</picture>

Parar, forzar y reiniciar preguntan antes y nombran los puertos que se liberan. Un doble clic no confirma.

| Tecla | Acción |
|-------|--------|
| `x` | parar: pide al proceso que termine, o `docker stop` |
| `K` | forzar: lo cierra sin más, o `docker kill` |
| `r` | reiniciar el contenedor |
| `l` | logs del contenedor en directo, dentro del panel: `j` `k` o la rueda para moverte, `G` para volver al final, `r` para reiniciar, `q` para volver |
| `o` | abrir en el navegador |
| `g` | en macOS, traer al frente la app del servicio, o la terminal o el editor desde el que se lanzó |
| `i` | ficha completa, con el consumo del contenedor |
| `/` | filtrar por puerto, nombre, tipo o comando (`Esc` limpia) |
| flechas, `j` `k` | mover la selección |
| `q` | salir |

Con el ratón, un clic elige, la rueda mueve, y las teclas del pie, los modos y los enlaces del panel son botones.

A las apps abiertas, `x` les pide que se cierren como desde su menú, para que puedan ofrecerte guardar. `K` no espera.

El motor de Docker no se puede parar desde aquí, porque detendría todos los contenedores. Para actuar sobre procesos de otros usuarios, usa `sudo loca` o, en Windows, una terminal de administrador.

## Mantener el equipo despierto o ahorrar batería

<picture>
  <source media="(prefers-reduced-motion: reduce)" srcset="docs/img/modos.png">
  <img src="docs/img/modos.gif" alt="Se activa en vela, después el modo ahorro, que avisa de que la vela gasta batería, y se quita la vela">
</picture>

| Tecla | Al arrancar | Modo |
|-------|-------------|------|
| `c` | `--awake` | **En vela:** el equipo no se duerme y sigues disponible en Teams hasta que cierres loca |
| `a` | `--no-anim` | **Efectos:** los enciende o apaga |
| `b` | `--eco` | **Ahorro:** sin efectos ni refresco automático; los datos se actualizan al pulsar una tecla |
| `t` | `--fantasy` | **Fantasía:** cambia de mundo |
| `w` | `--window` | **Ventana sencilla:** se abre aparte |
| `v` | `--map`, `--cards` | **Vista:** lista, mapa o fichas |
| `m` | | **Ratón:** suéltalo para seleccionar y copiar texto |

### En vela y Teams

En vela hace dos cosas: el equipo no se duerme, y apps como Teams te siguen viendo disponible. Para lo segundo, tras dos minutos sin que toques nada, loca mueve el puntero un píxel y lo devuelve a su sitio. Si estás usando el equipo, no hace nada.

loca comprueba si funciona y te lo dice al activarla:

- **macOS** pide permiso la primera vez: Ajustes > Privacidad y seguridad > Accesibilidad. Actívalo para **Loca** si usas la ventana, o para tu **terminal** si usas el panel. Al volver a crear el icono hay que darlo otra vez.
- **Windows** no pide nada.
- **Linux** necesita `xdotool` y una sesión X11. En Wayland no es posible.

Cerrar la tapa de un portátil o bloquear la pantalla sigue contando como ausencia. Antes de usarlo en un equipo de empresa, comprueba que sus normas lo permiten.

loca recuerda lo que elijas con las teclas: mundo, vista, efectos, ahorro y ratón. En vela no, hay que pedirlo cada vez. Las opciones de arranque valen solo para esa sesión, y `loca --default` abre el panel como la primera vez.

## En ventanas pequeñas y en scripts

Por debajo de 100 columnas la lista ocupa todo el ancho y el panel se abre con `i`.

<img src="docs/img/estrecho.png" width="640" alt="loca en una terminal de 80 columnas, con la lista a todo el ancho">

`loca --list` imprime una tabla de texto y termina:

```sh
loca --list | grep 5432
```

## Más

- [Cómo funciona por dentro](docs/funcionamiento.md): de dónde salen los datos, seguridad y consumo.
- [Sistema de diseño](DESIGN.md): colores, componentes y reglas de los efectos.

Para desarrollar, `go test ./...` pasa las pruebas, que GitHub repite en los tres sistemas. `python3 portable/construir.py` rehace la versión portátil al cambiar `portable/base.py` o la ventana. `python3 docs/demo/capturar.py` regenera las capturas y `python3 docs/demo/banner.py`, el banner. Las ramas siguen git flow: `main`, `develop` y `feature/*`.

## Licencia

[MIT](LICENSE). Puedes usarla, modificarla y distribuirla, también en productos comerciales, si conservas el aviso de copyright.
