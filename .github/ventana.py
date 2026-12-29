"""Abre la ventana sencilla y comprueba que un navegador de verdad se conecta a ella."""
import os, re, subprocess, sys, time

exe = os.path.abspath("loca.exe")
p = subprocess.Popen([exe, "--window"])
try:
    for _ in range(40):
        time.sleep(1)
        if p.poll() is not None:
            sys.exit(f"se ha cerrado sola: {p.returncode}")
        tabla = subprocess.run([exe, "--list"], capture_output=True, text=True, encoding="utf-8").stdout
        fila = next((l for l in tabla.splitlines() if f" {p.pid} " in l), "")
        if not fila:
            continue
        puerto = fila.split()[0]
        red = subprocess.run(["netstat", "-an"], capture_output=True, text=True, errors="ignore").stdout
        if re.search(rf"127\.0\.0\.1[.:]{puerto}\s.*ESTAB", red):
            print("ok: la ventana está conectada en el puerto", puerto)
            sys.exit(0)
    sys.exit("la ventana no se ha conectado")
finally:
    p.kill()
