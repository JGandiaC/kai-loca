#!/usr/bin/env python3
"""Genera docs/img/banner.svg: el mismo dibujo en los dos mundos, y un barrido que pasa de uno a otro.

Uso, desde la raíz del repo:  python3 docs/demo/banner.py
Las criaturas salen de theme.go, y sus colores, de art.go. Todo es CSS, sin scripts ni fuentes externas, para que GitHub lo anime.
"""
import pathlib, re

RAIZ = pathlib.Path(__file__).resolve().parents[2]
W, H = 1200, 340

LETRAS = {
    "l": ["###.", ".##.", ".##.", ".##.", ".##.", ".##.", "####"],
    "o": [".....", ".....", ".###.", "##.##", "##.##", "##.##", ".###."],
    "c": ["....", "....", ".###", "##..", "##..", "##..", ".###"],
    "a": [".....", ".....", "####.", "...##", ".####", "##.##", ".####"],
}

tema = (RAIZ / "theme.go").read_text()
bloque = tema[tema.index("var sprites"):tema.index("// blinking")]
filas = re.findall(r'"([.A-Za-z]{12})"', bloque)
CRIATURAS = [filas[i:i + 12] for i in range(0, 48, 12)]
PIGMENTO = {m[0]: "#%02x%02x%02x" % tuple(map(int, m[1:4])) for m in re.findall(r"'(\w)': \{(\d+), (\d+), (\d+)\}", (RAIZ / "art.go").read_text().split("var coats")[0])}

HACKER = dict(id="h", fondo="#080808", letra="#87d787", sombra="#005f00", hilo="#008700", texto="#afffaf", suave="#5faf5f", luz="#afffaf")
FANTASIA = dict(id="f", fondo="#32113f", letra="#f2c14e", sombra="#1f3f93", hilo="#8a5aa0", texto="#fff6de", suave="#d9d3e6", luz="#f2c14e")
RUTAS = [("5432", "tienda-db", 0), ("15432", "db.interna", 1), ("5173", "tienda-web", 2)]


def pixeles(matriz, x, y, lado, color):
    """Un trazo por color, con los píxeles contiguos de cada fila unidos."""
    por_color = {}
    for j, fila in enumerate(matriz):
        i = 0
        while i < len(fila):
            c, n = fila[i], 1
            while i + n < len(fila) and fila[i + n] == c:
                n += 1
            if c != "." and (t := color(c)):
                por_color.setdefault(t, []).append(f"M{x + i * lado} {y + j * lado}h{n * lado}v{lado}h-{n * lado}z")
            i += n
    return "".join(f'<path fill="{c}" d="{"".join(d)}"/>' for c, d in por_color.items())


def verde(c):
    """Las criaturas vistas por el tubo: solo brillos de fósforo."""
    return {"K": None, "O": "#080808", "L": "#008700", "E": "#5faf5f", "e": "#008700", "S": "#5faf5f", "P": "#008700"}.get(c, "#87d787")


def mundo(t):
    tinte = verde if t["id"] == "h" else lambda c: PIGMENTO.get(c, "#16061e")
    out = f'<rect width="{W}" height="{H}" fill="{t["fondo"]}"/>'
    x = 70
    for l in "loca":
        for dx, c in ((6, t["sombra"]), (0, t["letra"])):
            out += pixeles(LETRAS[l], x + dx, 62 + dx, 18, lambda _: c)
        x += (len(LETRAS[l][0]) + 1) * 18
    out += f'<text x="70" y="244" fill="{t["texto"]}" font-size="21">Quién ocupa cada puerto,</text>'
    out += f'<text x="70" y="274" fill="{t["suave"]}" font-size="21">a dónde lleva y cómo pararlo.</text>'
    out += f'<path d="M560 62V278M560 62h36M560 170h36M560 278h36" fill="none" stroke="{t["hilo"]}" stroke-width="4"/>'
    for n, (puerto, nombre, g) in enumerate(RUTAS):
        y = 62 + 108 * n
        out += f'<text x="672" y="{y + 7}" text-anchor="end" fill="{t["texto"]}" font-weight="700" font-size="21">{puerto}</text>'
        out += f'<path d="M690 {y}H842" stroke="{t["hilo"]}" stroke-width="4"/><path d="M842 {y - 9}l15 9l-15 9z" fill="{t["hilo"]}"/>'
        out += f'<path class="luz l{n}" d="M690 {y}H842" stroke="{t["luz"]}" stroke-width="5" stroke-linecap="round" pathLength="100"/>'
        ojos = [f.replace("O", "@") for f in CRIATURAS[g]]
        out += f'<g class="salta l{n}">' + pixeles(ojos, 876, y - 46, 7, lambda c: None if c == "@" else tinte(c))
        # El ojo parpadea: detrás está el color de la cara.
        cara = [re.sub(r"(.)@", r"\1\1", f) for f in ojos]
        solo = [["." if o != "@" else c for o, c in zip(f, g2)] for f, g2 in zip(ojos, cara)]
        out += pixeles(solo, 876, y - 46, 7, tinte)
        out += f'<g class="ojo l{n}">' + pixeles([["O" if c == "@" else "." for c in f] for f in ojos], 876, y - 46, 7, tinte) + "</g></g>"
        out += f'<text x="980" y="{y + 7}" fill="{t["texto"]}" font-weight="700" font-size="21">{nombre}</text>'
    if t["id"] == "h":
        out += f'<rect width="{W}" height="{H}" fill="url(#lineas)"/><rect class="barra" width="{W}" height="70" fill="url(#brillo)"/>'
    else:
        for n, (px, py) in enumerate([(40, 300), (330, 40), (470, 210), (520, 306), (620, 116), (760, 20), (800, 226), (1010, 116), (1120, 30), (1150, 250), (430, 30), (1090, 318)]):
            out += f'<path class="chispa" style="animation-delay:{-n * .7:.1f}s" fill="#f2c14e" d="M{px} {py - 7}l2 5l5 2l-5 2l-2 5l-2-5l-5-2l5-2z"/>'
    return out


CSS = """text{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,"DejaVu Sans Mono",monospace}
.corte{animation:corte 14s cubic-bezier(.65,0,.35,1) infinite}
.luz{stroke-dasharray:9 200;stroke-dashoffset:10;animation:luz 3.5s linear infinite}
.salta{animation:salta 3.5s ease-out infinite}
.ojo{animation:ojo 3.5s steps(1) infinite}
.l1{animation-delay:.5s}.l2{animation-delay:1s}
.barra{animation:barra 7s linear infinite}
.chispa{transform-box:fill-box;transform-origin:center;animation:chispa 4s ease-in-out infinite}
@keyframes corte{0%,8%{transform:translateX(0)}42%,58%{transform:translateX(-1380px)}92%,to{transform:translateX(0)}}
@keyframes luz{0%{stroke-dashoffset:10}40%,to{stroke-dashoffset:-101}}
@keyframes salta{0%,38%{transform:none}43%{transform:translateY(-7px)}50%,to{transform:none}}
@keyframes ojo{0%{opacity:1}44%{opacity:0}49%{opacity:1}}
@keyframes barra{from{transform:translateY(-70px)}to{transform:translateY(340px)}}
@keyframes chispa{0%,to{transform:scale(.2);opacity:.15}50%{transform:none;opacity:1}}
@media (prefers-reduced-motion:reduce){*{animation:none!important}.corte{transform:translateX(-730px)}.luz,.barra{display:none}}"""

svg = f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img" aria-labelledby="t d">
<title id="t">loca</title>
<desc id="d">Tres puertos unidos a quien responde detrás. Un barrido convierte el dibujo verde de terminal en un bestiario púrpura y dorado.</desc>
<style>{CSS}</style>
<defs>
<pattern id="lineas" width="4" height="4" patternUnits="userSpaceOnUse"><rect width="4" height="1.5" fill="#000" opacity=".3"/></pattern>
<linearGradient id="brillo" x2="0" y2="1"><stop stop-color="#87d787" stop-opacity="0"/><stop offset="1" stop-color="#87d787" stop-opacity=".1"/></linearGradient>
<linearGradient id="estela"><stop stop-color="#87d787" stop-opacity="0"/><stop offset="1" stop-color="#87d787" stop-opacity=".45"/></linearGradient>
<linearGradient id="oro"><stop stop-color="#f2c14e" stop-opacity=".5"/><stop offset="1" stop-color="#f2c14e" stop-opacity="0"/></linearGradient>
<clipPath id="paso"><rect class="corte" x="1290" width="1380" height="{H}"/></clipPath>
<clipPath id="marco"><rect width="{W}" height="{H}"/></clipPath>
</defs>
<g clip-path="url(#marco)">{mundo(HACKER)}
<g clip-path="url(#paso)">{mundo(FANTASIA)}</g>
<g class="corte"><rect x="1204" width="80" height="{H}" fill="url(#estela)"/><rect x="1290" width="80" height="{H}" fill="url(#oro)"/><rect x="1284" width="6" height="{H}" fill="#fff6de"/></g></g>
</svg>
"""
(RAIZ / "docs/img/banner.svg").write_text(svg)
print(len(svg) // 1024, "KB")
