"""Abre la ventana sencilla y comprueba que un navegador de verdad se conecta a ella."""
import os, re, subprocess, sys, time

exe = os.path.abspath("loca.exe")
# Con argumentos, prueba otro programa: python ventana.py python portable/loca.py
p = subprocess.Popen([*(sys.argv[1:] or [exe]), "--window"])
try:
    for _ in range(35):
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
    print(tabla, "\n".join(l for l in red.splitlines() if puerto in l) if fila else "sin fila")
    if sys.platform == "linux":
        os.system("ps -eo pid,stat,args | grep -iE 'chrom|edge' | cut -c1-200 | head; for b in chromium google-chrome microsoft-edge; do command -v $b; done")
        os.system(f"timeout 5 google-chrome --app=http://127.0.0.1:{puerto}/ 2>&1 | head -20")
    sys.exit("la ventana no se ha conectado")
finally:
    p.kill()
