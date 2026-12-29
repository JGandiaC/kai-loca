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

Los servicios salen en tres grupos: contenedores, procesos y apps del sistema. La columna `ALCANCE` indica si el puerto solo es accesible desde este equipo (`local`) o también desde otros (`red`).

| Tecla | Acción |
|-------|--------|
| flechas, `j` `k` | mover |
| `/` | filtrar (`Esc` limpia) |
| `x` | parar: SIGTERM o `docker stop` |
| `K` | forzar: SIGKILL o `docker kill` |
| `r` | reiniciar contenedor |
| `l` | logs del contenedor |
| `o` | abrir en el navegador |
| `i` | información |
| `c` | en vela: ejecuta `caffeinate -d -i -m -u -s` mientras `loca` siga abierto |
| `a` | encender o apagar los efectos |
| `b` | modo ahorro: sin efectos ni refresco automático; los datos se actualizan al pulsar una tecla |
| `q` | salir |

Parar, forzar y reiniciar piden confirmación. El motor de Docker no se puede parar desde aquí, porque detendría todos los contenedores.

Para actuar sobre procesos de otros usuarios: `sudo loca`.

## Desarrollo

`go test ./...`. Ramas con git flow: `main`, `develop`, `feature/*`.
