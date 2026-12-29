# loca

Panel de terminal para macOS que muestra qué aplicación o contenedor Docker ocupa cada puerto TCP local, y permite actuar sobre él.

## Instalar

Requiere Go 1.21 o posterior.

```sh
go build -ldflags='-s -w' -o loca .
ln -s "$PWD/loca" /usr/local/bin/loca
```

## Uso

| Comando | Resultado |
|---------|-----------|
| `loca` | abre el panel |
| `loca --list` | imprime la tabla y sale |
| `loca --awake` | abre el panel sin dejar dormir al Mac |
| `loca --no-anim` | abre el panel sin efectos |
| `loca --eco` | abre el panel en modo ahorro de batería |

Las tres últimas opciones se pueden combinar y también se cambian con una tecla dentro del panel. No se recuerdan entre sesiones.

Los servicios salen en cuatro grupos: contenedores, túneles, procesos y apps del sistema. `DESTINO` indica a dónde reenvía el puerto, si lo hace: el puerto interno de un contenedor o el destino de un túnel `ssh`, `kubectl port-forward` o `socat`. Si el túnel no lo declara en su comando, aparece como `remoto`. La columna `ALCANCE` indica si el puerto solo es accesible desde este equipo (`local`) o también desde otros (`red`).

Con 100 columnas o más, un panel lateral muestra el servicio elegido: recorrido del puerto, consumo, carpeta y comando. En ventanas más estrechas se abre con `i`.

Con el ratón, un clic elige una fila, la rueda mueve la selección y las teclas del pie, los modos y los enlaces del panel funcionan como botones. Para seleccionar texto, pulsa `m`.

| Tecla | Acción |
|-------|--------|
| flechas, `j` `k` | mover |
| `/` | filtrar (`Esc` limpia) |
| `x` | parar: SIGTERM o `docker stop` |
| `K` | forzar: SIGKILL o `docker kill` |
| `r` | reiniciar contenedor |
| `l` | logs del contenedor |
| `o` | abrir en el navegador |
| `g` | traer al frente la app del servicio: la propia, o la terminal o el editor desde el que se lanzó |
| `i` | información |
| `c` | en vela: ejecuta `caffeinate -d -i -m -u -s` mientras `loca` siga abierto |
| `a` | encender o apagar los efectos |
| `b` | modo ahorro: sin efectos ni refresco automático; los datos se actualizan al pulsar una tecla |
| `m` | activar o soltar el ratón |
| `q` | salir |

Parar, forzar y reiniciar piden confirmación. El motor de Docker no se puede parar desde aquí, porque detendría todos los contenedores.

Para actuar sobre procesos de otros usuarios: `sudo loca`.

## Desarrollo

`go test ./...`. Ramas con git flow: `main`, `develop`, `feature/*`.
