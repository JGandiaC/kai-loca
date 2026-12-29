#!/usr/bin/env python3
"""Regenera las imágenes de docs/img con loca de verdad sobre un sistema ficticio.

Uso, desde la raíz del repo y con loca compilado:  python3 docs/demo/capturar.py [escena...]
Requiere ffmpeg y un Chrome sin ventana: chrome-headless-shell (lo instala Playwright) o el
ejecutable que indique la variable CHROME.
"""
import concurrent.futures, fcntl, html, os, pathlib, pty, re, select, struct, subprocess, sys, tempfile, termios, time

RAIZ = pathlib.Path(__file__).resolve().parents[2]
IMG = RAIZ / "docs/img"
CACHE = pathlib.Path.home() / "Library/Caches/ms-playwright"
CHROME = os.environ.get("CHROME") or next(map(str, CACHE.glob("chromium_headless_shell-*/*/chrome-headless-shell")), "chrome-headless-shell")
FILA, CH, MARGEN = 18, 9.03, 16


class Sesion:
    """loca en una terminal virtual; guarda cada pantalla con su instante."""

    def __init__(self, ancho, alto, *args):
        self.ancho, self.alto = ancho, alto
        self.estado = tempfile.TemporaryDirectory()
        self.pid, self.fd = pty.fork()
        if self.pid == 0:
            time.sleep(0.2)  # la ventana recibe su tamaño antes de arrancar
            env = dict(os.environ, HOME="/Users/dev", COLORTERM="truecolor", LOCA_DEMO=self.estado.name,
                       PATH=f"{RAIZ}/docs/demo/bin:{os.environ['PATH']}")
            os.execve(RAIZ / "loca", ["loca", *args], env)
        fcntl.ioctl(self.fd, termios.TIOCSWINSZ, struct.pack("HHHH", alto, ancho, 0, 0))
        self.crudo, self.tomas, self.raton = b"", [], None

    def esperar(self, segundos):
        fin = time.time() + segundos
        while (queda := fin - time.time()) > 0:
            if not select.select([self.fd], [], [], queda)[0]:
                break
            self.crudo += os.read(self.fd, 65536)
            partes = self.crudo.split(b"\x1b[H")
            # Una pantalla está completa cuando tiene todas sus líneas y no llega más.
            if len(partes) > 1 and partes[-1].count(b"\n") == self.alto - 1 and not select.select([self.fd], [], [], 0.004)[0]:
                self.toma(partes[-1].decode(errors="ignore").replace("\r", ""))
                self.crudo = b""

    def toma(self, pantalla):
        self.tomas.append((time.time(), pantalla, self.raton))

    def tecla(self, k, pausa=0.7):
        os.write(self.fd, k.encode())
        self.esperar(pausa)

    def buscar(self, texto):
        for y, l in enumerate(limpio(self.tomas[-1][1]).split("\n")):
            if texto in l:
                return l.index(texto) + 2, y
        raise SystemExit(f"no aparece {texto!r}")

    def mover(self, texto, pausa=0.4):
        x1, y1 = self.buscar(texto)
        x0, y0 = self.raton or (self.ancho * 0.6, self.alto * 0.7)
        for i in range(1, 13):
            t = 1 - (1 - i / 12) ** 3
            self.raton = (x0 + (x1 - x0) * t, y0 + (y1 - y0) * t)
            self.toma(self.tomas[-1][1])
            self.tecla(f"\x1b[<35;{int(self.raton[0]) + 1};{int(self.raton[1]) + 1}M", 0.04)
        self.esperar(pausa)

    def clic(self, texto, pausa=0.8):
        self.mover(texto)
        x, y = map(int, self.raton)
        self.tecla(f"\x1b[<0;{x + 1};{y + 1}M\x1b[<0;{x + 1};{y + 1}m", pausa)

    def sin_encendido(self):
        self.tomas = [(time.time(), *self.tomas[-1][1:])]
        self.esperar(0.5)

    def cerrar(self):
        self.fin = time.time()
        os.write(self.fd, b"\x03")
        try:
            while os.read(self.fd, 65536):
                pass
        except OSError:
            pass
        os.waitpid(self.pid, 0)


def limpio(s):
    return re.sub(r"\x1b\[[?0-9;]*[A-Za-z]", "", s)


def color(n):
    if n >= 232:
        return "#" + "%02x" % (8 + (n - 232) * 10) * 3
    n -= 16
    return "#" + "".join("%02x" % (0 if c == 0 else 55 + 40 * c) for c in (n // 36, n // 6 % 6, n % 6))


def a_html(pantalla):
    out, estilo = "", ""
    for trozo in re.split(r"(\x1b\[[?0-9;]*[A-Za-z])", pantalla):
        if m := re.fullmatch(r"\x1b\[([0-9;]*)m", trozo):
            c, estilo = m[1].split(";"), ""
            while c:
                p = c.pop(0)
                if p == "1":
                    estilo += "font-weight:700;"
                elif p in ("38", "48"):
                    estilo += "color:" if p == "38" else "background:"
                    estilo += f"rgb({c[1]},{c[2]},{c[3]});" if c[0] == "2" else color(int(c[1])) + ";"
                    c = c[4:] if c[0] == "2" else c[2:]
        elif not trozo.startswith("\x1b"):
            for i, l in enumerate(trozo.split("\n")):
                if l and not l.strip("▀"):  # medio bloque: las terminales lo dibujan exacto, las fuentes no
                    fg, fondo = re.search(r"(?<![-\w])color:([^;]+)", estilo)[1], re.search(r"background:([^;]+)", estilo)[1]
                    out += f'<span style="width:{len(l)}ch;background:linear-gradient({fg} 50%,{fondo} 50%)"> </span>'
                    continue
                out += "\n" * (i > 0) + "".join(
                    # Las líneas en negrita cambian de ancho en el navegador; en una terminal, no.
                    f'<span style="{estilo}{"font-weight:400;" if "\u2500" <= t[0] <= "\u25ff" else ""}width:{len(t)}ch">{html.escape(t)}</span>'
                    for t in re.findall("[\u2500-\u25ff]+|[^\u2500-\u25ff]+", l))
    return out


PUNTERO = '<svg class="p" style="left:{}px;top:{}px" width="17" height="24" viewBox="0 0 17 24"><path d="M1 1v18l4.5-4 3 7 3-1.300-3-6.700h6z" fill="#fff" stroke="#000" stroke-width="1.300"/></svg>'
CSS = """*{margin:0}body{background:#080808}.c{position:relative;overflow:hidden;background:#080808}
pre{position:absolute;left:%dpx;top:%dpx;font:15px/%dpx Menlo,monospace}pre span{display:inline-block;height:%dpx;vertical-align:top}
.p{position:absolute}.tubo pre{text-shadow:0 0 7px rgb(135 215 135/.55)}
.tubo::after{content:"";position:absolute;inset:0;background:repeating-linear-gradient(0deg,rgb(0 0 0/.13) 0 1px,transparent 1px 3px)}
""" % (MARGEN, MARGEN, FILA, FILA)


def pintar(tomas, ancho, alto, tubo, carpeta):
    """Convierte pantallas en PNG: varias por página, porque arrancar Chrome es lo caro."""
    w, h = round(ancho * CH + 2 * MARGEN), alto * FILA + 2 * MARGEN
    w += w % 2
    lote = 15000 // (h * 2)

    def pagina(n):
        cuerpo = ""
        for _, p, r in tomas[n:n + lote]:
            puntero = PUNTERO.format(MARGEN + r[0] * CH, MARGEN + r[1] * FILA + 8) if r else ""
            cuerpo += f'<div class="c{" tubo" * tubo}" style="width:{w}px;height:{h}px"><pre>{a_html(p)}</pre>{puntero}</div>'
        doc, png = carpeta / f"{n}.html", carpeta / f"hoja{n}.png"
        doc.write_text(f"<!doctype html><meta charset=utf8><style>{CSS}</style>{cuerpo}")
        cuantas = len(tomas[n:n + lote])
        subprocess.run([CHROME, "--headless", "--disable-gpu", "--hide-scrollbars", "--force-device-scale-factor=2",
                        f"--window-size={w},{h * cuantas}", f"--screenshot={png}", doc.as_uri()],
                       check=True, stderr=subprocess.DEVNULL, timeout=60)
        subprocess.run(["ffmpeg", "-v", "error", "-i", png, "-vf", f"untile=1x{cuantas}", "-start_number", str(n), carpeta / "%04d.png"], check=True)

    with concurrent.futures.ThreadPoolExecutor(2) as pool:
        list(pool.map(pagina, range(0, len(tomas), lote)))


def guardar(nombre, s, tubo=False, fija=False):
    s.cerrar()
    with tempfile.TemporaryDirectory() as d:
        d = pathlib.Path(d)
        tomas = [s.tomas[-1]] if fija else s.tomas
        # Pantallas iguales o a menos de 40 ms de la siguiente no aportan nada a un GIF.
        utiles = [t for i, t in enumerate(tomas) if i + 1 == len(tomas) or tomas[i + 1][0] - t[0] >= 0.035]
        utiles = [t for i, t in enumerate(utiles) if i == 0 or t[1:] != utiles[i - 1][1:]]
        pintar(utiles, s.ancho, s.alto, tubo, d)
        if fija:
            (IMG / f"{nombre}.png").write_bytes((d / "0000.png").read_bytes())
            return
        finales = [t[0] for t in utiles[1:]] + [s.fin]
        lista = "".join(f"file '{d}/{i:04d}.png'\nduration {b - a[0]:.3f}\n" for i, (a, b) in enumerate(zip(utiles, finales)))
        (d / "lista").write_text(lista + f"file '{d}/{len(utiles) - 1:04d}.png'\n")
        subprocess.run(["ffmpeg", "-v", "error", "-y", "-f", "concat", "-safe", "0", "-i", d / "lista", "-fps_mode", "vfr", "-filter_complex",
                        "scale=iw*3/4:-1:flags=lanczos,split[a][b];[a]palettegen=max_colors=128:stats_mode=full[p];[b][p]paletteuse=dither=none:diff_mode=rectangle",
                        IMG / f"{nombre}.gif"], check=True)
        # Imagen fija para quien pide menos movimiento.
        (IMG / f"{nombre}.png").write_bytes((d / f"{len(utiles) - 1:04d}.png").read_bytes())
        print(nombre, len(utiles), "pantallas", (IMG / f"{nombre}.gif").stat().st_size // 1024, "KB")


def panel():
    s = Sesion(104, 31)
    s.esperar(2.2)
    for _ in range(3):
        s.tecla("j", 0.75)
    pathlib.Path(s.estado.name, "nuevo").touch()
    s.tecla("j", 0.9)
    s.tecla("j", 3.6)
    s.tecla("j", 1.6)
    guardar("panel", s, tubo=True)


def parar():
    s = Sesion(104, 28)
    s.esperar(1.6)
    s.sin_encendido()
    s.clic("tienda-correo", 0.8)
    s.clic("x parar", 1.0)
    s.clic("s confirmar", 3.0)
    guardar("parar", s)


def modos():
    s = Sesion(104, 28)
    s.esperar(1.6)
    s.sin_encendido()
    s.clic("c en vela", 1.5)
    s.clic("b ahorro", 1.7)
    s.clic("c en vela", 1.5)
    guardar("modos", s)


def fantasia():
    s = Sesion(104, 31)
    s.esperar(1.6)
    s.sin_encendido()
    s.clic("fantasía", 1.6)
    s.clic("bastion", 1.1)
    s.clic("tienda-web", 1.1)
    s.clic("Bestiario", 1.5)
    s.clic("tienda-api", 1.2)
    s.clic("Sendas", 1.5)
    s.clic("15432", 1.8)
    guardar("fantasia", s)


def vistas():
    """Mapa y fichas en los dos modos."""
    for nombre, args in (("mapa", ["--map"]), ("fichas", ["--cards"]), ("mapa-fantasia", ["--map", "--fantasy"]), ("fichas-fantasia", ["--cards", "--fantasy"])):
        s = Sesion(104, 31, "--no-anim", *args)
        s.esperar(1.6)
        s.tecla("\x1b[C" * 4, 0.6)
        guardar(nombre, s, fija=True)


def ventana():
    """La ventana sencilla, en claro y en oscuro. Un osascript falso entrega la dirección en vez de abrirla."""
    for nombre, extra in (("ventana", []), ("ventana-oscura", ["--blink-settings=preferredColorScheme=0"])):
        with tempfile.TemporaryDirectory() as d:
            falso = pathlib.Path(d, "osascript")
            falso.write_text(f'#!/bin/sh\necho "$4" > {d}/nueva && mv {d}/nueva {d}/url\nexec sleep 30\n')
            falso.chmod(0o755)
            env = dict(os.environ, HOME="/Users/dev", LOCA_DEMO=d, PATH=f"{d}:{RAIZ}/docs/demo/bin:{os.environ['PATH']}")
            p = subprocess.Popen([RAIZ / "loca", "--window"], env=env)
            while not (url := pathlib.Path(d, "url")).exists():
                time.sleep(0.05)
            time.sleep(1)
            subprocess.run([CHROME, "--headless", "--disable-gpu", "--hide-scrollbars", "--force-device-scale-factor=2", "--virtual-time-budget=4000", *extra,
                            "--window-size=720,800", f"--screenshot={IMG / nombre}.png", url.read_text().strip()], check=True, stderr=subprocess.DEVNULL, timeout=30)
            p.terminate()
            p.wait()


def estrecho():
    s = Sesion(80, 24, "--no-anim")
    s.esperar(1.8)
    s.tecla("j" * 3, 0.6)
    guardar("estrecho", s, fija=True)


def recorridos():
    """Los tres casos de la firma de loca, recortados del panel real."""
    for nombre, fila in (("docker", 0), ("tunel", 4), ("directo", 5)):
        s = Sesion(104, 28, "--no-anim")
        s.esperar(1.8)
        s.tecla("j" * fila or "\x1b", 0.6)
        guardar(f"recorrido-{nombre}", s, fija=True)
        f = IMG / f"recorrido-{nombre}.png"
        x, w = round((MARGEN + 63 * CH) * 2), round(41 * CH * 2)
        subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", f, "-vf", f"crop={w}:{round(9.6 * FILA) * 2}:{x}:{(MARGEN + 2 * FILA - 8) * 2}", f"{f}.tmp.png"], check=True)
        os.replace(f"{f}.tmp.png", f)


ESCENAS = dict(panel=panel, parar=parar, modos=modos, fantasia=fantasia, vistas=vistas, ventana=ventana, estrecho=estrecho, recorridos=recorridos)
if __name__ == "__main__":
    IMG.mkdir(exist_ok=True)
    for e in sys.argv[1:] or ESCENAS:
        ESCENAS[e]()
