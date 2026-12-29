"""Prueba de humo: abre loca en una terminal virtual, cambia de modo y de vista, y sale."""
import os, sys, threading, time

EXE = os.path.abspath("loca.exe")
salida = []

if sys.platform == "win32":
    from winpty import PtyProcess

    p = PtyProcess.spawn([EXE, "--default"], dimensions=(30, 110))
    leer, escribir = lambda: p.read(65536), p.write
    terminado = lambda: None if p.isalive() else (p.exitstatus or 0)
else:
    import fcntl, pty, struct, termios

    pid, fd = pty.fork()
    if pid == 0:
        time.sleep(0.5)  # la ventana recibe su tamaño antes de arrancar
        os.execv(EXE, [EXE, "--default"])
    fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", 30, 110, 0, 0))
    leer, escribir = lambda: os.read(fd, 65536).decode(errors="ignore"), lambda s: os.write(fd, s.encode())

    def terminado():
        p, estado = os.waitpid(pid, os.WNOHANG)
        return os.waitstatus_to_exitcode(estado) if p else None


def lector():
    try:
        while trozo := leer():
            salida.append(trozo)
    except (EOFError, OSError):
        pass


def espera(que, condicion, limite=20):
    fin = time.time() + limite
    while time.time() < fin:
        if (r := condicion()) not in (None, False):
            print("ok:", que)
            return r
        time.sleep(0.05)
    print("".join(salida)[-3000:].encode("ascii", "backslashreplace").decode())
    sys.exit(f"no ocurre: {que}")


threading.Thread(target=lector, daemon=True).start()
texto = lambda t: lambda: t in "".join(salida)
espera("lista", texto("SERVICIO"))
escribir("t")
espera("modo fantasía", texto("CRIATURA"))
# Un clic en la pestaña del mapa: columna 14, línea 2.
escribir("\x1b[<0;14;2M\x1b[<0;14;2m")
espera("clic en el mapa", texto("REINO"))
escribir("q")
estado = espera("salida", lambda: (r,) if (r := terminado()) is not None else None)
sys.exit(estado[0])
