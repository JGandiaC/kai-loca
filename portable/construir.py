#!/usr/bin/env python3
"""Une base.py con la página, los dibujos y los guiones de macOS en un solo archivo: portable/loca.py"""
import base64, json, pathlib

AQUI = pathlib.Path(__file__).resolve().parent
RAIZ = AQUI.parent
archivos = {n: (RAIZ / "window" / n).read_bytes() for n in ("index.html", "app.css", "app.js")}
archivos.update({n: (RAIZ / n).read_bytes() for n in ("window_darwin.js", "vigil_darwin.js")})
dentro = {n: base64.b64encode(b.replace(b"\r\n", b"\n")).decode() for n, b in archivos.items()}
dentro.update(json.loads((AQUI / "dibujos.json").read_text()))
base = (AQUI / "base.py").read_text(encoding="utf-8")
assert base.count("\nFILES = {}\n") == 1
texto = base.replace("\nFILES = {}\n", "\nFILES = " + json.dumps(dentro, indent=0) + "\n")
(AQUI / "loca.py").write_bytes(texto.encode())
print(len(texto) // 1024, "KB")
