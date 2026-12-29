# Cómo funciona loca

loca no instala servicios. Lo único que guarda son tus preferencias del panel, en un archivo `loca/settings.json` de tu carpeta de configuración. Pregunta a lo que ya trae el sistema, cruza las respuestas y dibuja el resultado.

## De un puerto a un nombre

```mermaid
flowchart TD
    N["Sistema<br>puertos y PID"] --> M{"¿Lo publica<br>Docker?"}
    D["docker ps<br>contenedores"] --> M
    M -- sí --> C["Contenedor"]
    M -- no --> P["Proceso<br>comando y consumo"]
    P --> T{"¿Es un túnel?"}
    T -- sí --> U["Túnel y destino"]
    T -- no --> L["Carpeta del proceso"]
    L --> R["Nombre del proyecto"]
```

1. El sistema lista los puertos TCP en escucha con su PID.
2. `docker ps` dice qué contenedor publica cada puerto. En esos puertos, loca muestra el contenedor y oculta el proceso interno de Docker.
3. De cada proceso se leen comando, CPU, memoria y hora de inicio.
4. Si el comando es un túnel conocido, loca lee en él el destino.
5. Si no lo es, se mira la carpeta del proceso. El nombre sale de su repositorio git, por ejemplo `tienda/web`, o de la propia carpeta si no hay repositorio.

Además, loca añade lo que tienes abierto aunque no escuche en ningún puerto. De una terminal toma solo lo que lanzaste tú, no los ayudantes que cada programa arranca por su cuenta.

### De dónde sale cada dato

| | macOS | Linux | Windows |
|---|---|---|---|
| Puertos y PID | `netstat` | `/proc/net/tcp` y `/proc/*/fd` | `GetExtendedTcpTable` |
| Comando y consumo | `ps` | `/proc/PID/stat` y `cmdline` | API de procesos |
| Carpeta | `lsof` | `/proc/PID/cwd` | memoria de parámetros del proceso |
| Contenedores | `docker ps` | `docker ps` | `docker ps` |
| Apps abiertas | `lsappinfo` | grupos de systemd | ventanas visibles |
| Programas de terminal | `ps` | `/proc/PID/stat` | no |

En Linux, un puerto de otro usuario aparece como «de otro usuario», porque el sistema no deja ver quién lo tiene. En Windows, loca lee la carpeta de los parámetros del propio proceso; no lee nada más de su memoria. El código de cada sistema está en `platform_darwin.go`, `platform_linux.go` y `platform_windows.go`.

Para `g`, que solo existe en macOS, loca sube de proceso padre en proceso padre hasta encontrar una app. Así, un `node` lanzado desde el editor abre el editor. No puede elegir la pestaña concreta.

### Qué túneles reconoce

| Herramienta | Destino |
|-------------|---------|
| `ssh -L`, `ssh -D` | sí, leído del comando |
| `kubectl port-forward`, `oc port-forward` | sí |
| `socat TCP-LISTEN` | sí |
| `ssh` con `LocalForward` en su configuración | «destino no visible» |
| AWS SSM, Cloud SQL Proxy | «destino no visible» |

Los puertos que reenvía Visual Studio Code aparecen como parte de la app, no como túnel.

## Qué ocurre al parar algo

```mermaid
sequenceDiagram
    actor Tú
    participant loca
    participant S as Proceso o Docker
    Tú->>loca: x
    loca-->>Tú: ¿Parar? Libera puerto 8025
    Tú->>loca: s
    alt Contenedor
        loca->>S: docker stop
    else Proceso
        loca->>loca: ¿El PID sigue siendo el mismo proceso?
        loca->>S: Termina, por favor
        loca->>S: ¿Ha terminado? (hasta 3 s)
    end
    loca-->>Tú: Parado, o el motivo del fallo
```

- La pregunta queda ligada al servicio que elegiste, aunque la lista cambie mientras respondes.
- Antes de enviar la señal, loca compara la hora de inicio del proceso. Si el sistema ha reutilizado el PID, no hace nada.
- Los clics del medio segundo posterior a la pregunta se ignoran.
- Si el proceso sigue vivo a los 3 segundos, loca lo dice y sugiere `K`. Nunca fuerza por su cuenta.
- Los nombres se limpian de caracteres de control antes de mostrarlos.

## La ventana sencilla

La ventana es una página que loca se sirve a sí misma en `127.0.0.1`, en un puerto al azar. En macOS se muestra en una ventana nativa mediante `osascript`; en Windows y Linux, en un navegador sin pestañas ni barra de direcciones.

Como desde ella se pueden apagar programas, loca no se fía de nadie más, ni siquiera de otras webs abiertas en el mismo equipo:

- Toda petición necesita una clave que solo tiene esa ventana. La dirección inicial lleva un pase de un solo uso, y la ventana lo cambia por la clave.
- Se rechazan las peticiones con otro nombre de equipo o de otro origen.
- Lo del sistema y el motor de Docker se protegen en loca, no solo escondiendo el botón.
- La página no carga nada de internet.

loca termina al cerrar la ventana, y la ventana se cierra si loca termina. En un navegador, a los 20 segundos de quedarse sin nadie conectado.

## En vela

En macOS, `caffeinate -d -i -m -u -s` impide que el equipo se duerma, pero no cuenta como actividad: Teams mira cuánto hace del último movimiento de ratón o teclado. Por eso hay un segundo ayudante que consulta ese tiempo una vez por minuto y, si pasa de dos, mueve el puntero un píxel y lo devuelve. Después comprueba que el contador ha vuelto a cero, y solo entonces loca dice que sigues disponible. Windows hace lo mismo con su propia API.

## Cuánto gasta

El coste está en preguntar, no en dibujar:

- Los puertos se consultan cada 3 segundos; tras un minuto sin tocar el panel, cada 15. La ventana, cada 30 si está oculta. Los procesos, solo si cambian los puertos o una de cada tres veces; Docker y las apps abiertas, una de cada cinco. Una app nueva puede tardar 15 segundos en salir.
- La carpeta y la app de un proceso se buscan una vez, cuando aparece.
- La pantalla solo se escribe si algo ha cambiado.
- Los logs se leen solo mientras están abiertos. Se dibujan como mucho diez veces por segundo y se guardan las últimas 2000 líneas.
- En modo ahorro no hay consultas automáticas. Al pulsar una tecla se actualizan los datos si tienen más de 5 segundos, y el pie muestra la hora de la última lectura.

## Los efectos

Cada efecto responde a algo que ha pasado y termina solo. Sin cambios, no hay movimiento, con una excepción: en modo fantasía las criaturas respiran cuatro veces por segundo mientras usas loca, y paran a los 30 segundos sin teclas ni clics.

| Efecto | Cuándo | Duración |
|--------|--------|----------|
| Encendido | llegan los primeros datos | 350 ms |
| Persistencia | una fila pierde la selección | 220 ms |
| Luz del recorrido | eliges otro servicio | 450 ms |
| Parpadeo de la criatura | eliges otro servicio en modo fantasía | 150 ms |
| Servicio nuevo | aparece un puerto | 1,5 s |
| Indicador giratorio | hay una acción en curso | lo que dure la acción |

Si la terminal no declara color de 24 bits, los apagados usan grises en modo hacker y no se muestran en modo fantasía. `a` los quita todos.

## Cómo se hacen las imágenes

Las capturas son loca de verdad, no un montaje. [`docs/demo/capturar.py`](demo/capturar.py) la ejecuta en una terminal virtual y graba cada pantalla. Delante de `netstat`, `ps`, `lsof` y `docker` pone [un sistema ficticio](demo/bin/sistema), de modo que no aparece ningún dato real. El puntero y el brillo de tubo de la portada se añaden al grabar.
