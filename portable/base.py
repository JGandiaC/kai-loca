#!/usr/bin/env python3
"""loca portátil: qué hay abierto en este equipo, en un solo archivo y sin compilar nada.

    python3 loca.py                 abre la ventana
    python3 loca.py --list          imprime la tabla
    python3 loca.py --stop 3000     para lo que ocupa un puerto (o --stop pid:1234)

Requiere Python 3.8 o posterior. Funciona en macOS, Linux y Windows.
https://github.com/JGandiaC/kai-loca  -  Licencia MIT
"""
import base64, hmac, http.server, json, os, platform, re, secrets, shutil, signal, subprocess, sys, threading, time
import urllib.parse, webbrowser

VERSION = "0.3.0"
# construir.py pone aquí la página, los dibujos y los guiones de macOS.
FILES = {}

MAC, WIN = sys.platform == "darwin", sys.platform == "win32"
LINUX = not MAC and not WIN
MACHINE = "el Mac" if MAC else "el PC"
HOME = os.path.expanduser("~").replace("\\", "/")
SCAN_EVERY = 5
COATS = [5, 4, 4, 5, 3]  # colores de cada especie, como en art.go


def run(*args, timeout=5, stdin=None):
    """Salida de una orden, o "" si no se puede. Nunca pasa por una shell."""
    try:
        p = subprocess.run(args, input=stdin, capture_output=True, timeout=timeout, encoding="utf-8", errors="replace",
                           env=dict(os.environ, LC_ALL="C"), creationflags=0x08000000 if WIN else 0)
        return p.stdout if p.returncode == 0 or p.stdout else ""
    except (OSError, subprocess.TimeoutExpired):
        return ""


def check(*args, timeout=60):
    """Como run, pero cuenta por qué ha fallado."""
    try:
        p = subprocess.run(args, capture_output=True, timeout=timeout, encoding="utf-8", errors="replace", creationflags=0x08000000 if WIN else 0)
    except subprocess.TimeoutExpired:
        raise Problem(args[0] + ": sin respuesta")
    except OSError as e:
        raise Problem(str(e))
    if p.returncode:
        raise Problem(clean(p.stderr.strip()) or "no se ha podido")


class Problem(Exception):
    pass


def clean(s):
    return "".join(c if c.isprintable() else " " if c in "\n\t" else "" for c in s)


def row(**k):
    r = dict(port=0, bind="", pid=0, cid="", app="", kind="", cmd="", start="", via="", target="", host="", project="", status="",
             open=False, engine=False, system=False)
    r.update(k)
    return r


# ---------------------------------------------------------------- cada sistema
# listeners()        [(puerto, dirección, pid)], con pid 0 si no se puede ver
# processes(pids)    {pid: dict(cmd, start, system)}
# folders(pids)      {pid: carpeta}
# opened()           [(pid, nombre de la app o "", ruta de la app)]
# started(pid)       hora de inicio, "" si ya no existe

SHELLS = {"sh", "bash", "zsh", "fish", "dash", "ksh", "tcsh", "csh", "nu", "login", "tmux", "screen", "pwsh", "sudo", "su", "script"}


def from_terminal(ps):
    """Lo lanzado a mano: programas cuyo padre es una shell, no los que ellos arrancan."""
    shell = lambda n: os.path.basename(n).lstrip("-") in SHELLS
    return [(p, "", "") for p, (parent, name) in sorted(ps.items()) if parent in ps and shell(ps[parent][1]) and not shell(name)]


if MAC:
    LISTEN = re.compile(r"^tcp\S*\s+\d+\s+\d+\s+(\S+)\.(\d+)\s+\S+\s+LISTEN\s+\d+\s+\d+\s+\d+\s+\d+\s+(?:.*?:)?(\d+)\s", re.M)

    def listeners():
        return [(int(p), a, int(pid)) for a, p, pid in LISTEN.findall(run("netstat", "-anv", "-p", "tcp")) if not a.startswith("fe80::aede:48ff")]

    def processes(pids):
        ps = {}
        for l in run("ps", "-ww", "-o", "pid=,lstart=,command=", "-p", ",".join(map(str, pids))).splitlines():
            f = l.split(None, 6)
            if len(f) == 7:
                ps[int(f[0])] = dict(start=" ".join(f[1:6]), cmd=clean(f[6]), system=f[6].startswith(("/System/Library/", "/usr/libexec/", "/usr/sbin/", "/sbin/")))
        return ps

    def folders(pids):
        found, pid = {}, 0
        for l in run("lsof", "-a", "-d", "cwd", "-p", ",".join(map(str, pids)), "-Fpn").splitlines():
            if l[0] == "p":
                pid = int(l[1:])
            elif l.startswith("n/"):
                found[pid] = l[1:]
        return found

    def opened():
        apps = []
        for rec in run("lsappinfo", "list").split("\n\n"):
            m = re.search(r'bundle path="([^"]+)"\n[^)]*?pid = (\d+) type="Foreground"', rec)
            if m and not m[1].startswith("/System/Library/"):
                apps.append((int(m[2]), os.path.basename(m[1])[:-4], m[1]))
        ps = {}
        for l in run("ps", "-axww", "-o", "pid=,ppid=,tty=,comm=").splitlines():
            f = l.split(None, 3)
            if len(f) == 4 and f[2] != "??":
                ps[int(f[0])] = (int(f[1]), f[3])
        return apps + from_terminal(ps)

    def started(pid):
        f = run("ps", "-o", "stat=,lstart=", "-p", str(pid)).split()
        return "" if len(f) < 6 or f[0].startswith("Z") else " ".join(f[1:])

elif LINUX:
    def read(path, mode="r"):
        try:
            with open(path, mode, **({} if "b" in mode else dict(errors="replace"))) as f:
                return f.read()
        except OSError:
            return b"" if "b" in mode else ""

    def stat(pid):
        f = read(f"/proc/{pid}/stat").rpartition(")")[2].split()
        return f if len(f) > 21 and f[0] != "Z" else None

    def started(pid):
        f = stat(pid)
        return f[19] if f else ""  # en ticks desde el arranque: basta con que no cambie

    def address(h):
        import ipaddress
        raw = b"".join(int(h[i:i + 8], 16).to_bytes(4, sys.byteorder) for i in range(0, len(h), 8))
        a = ipaddress.ip_address(raw)
        a = getattr(a, "ipv4_mapped", None) or a
        return "*" if a.is_unspecified else str(a)

    OWNER = {}

    def listeners():
        global OWNER
        found = []
        for f in ("/proc/net/tcp", "/proc/net/tcp6"):
            for l in read(f).splitlines()[1:]:
                c = l.split()
                if len(c) > 9 and c[3] == "0A":
                    host, port = c[1].split(":")
                    found.append((int(port, 16), address(host), c[9]))
        inodes = {i for _, _, i in found}
        if any(i not in OWNER or OWNER[i] and not started(OWNER[i]) for i in inodes):
            OWNER = dict.fromkeys(inodes, 0)
            for pid in sorted(int(p) for p in os.listdir("/proc") if p.isdigit()):
                try:
                    for fd in os.listdir(f"/proc/{pid}/fd"):
                        link = os.readlink(f"/proc/{pid}/fd/{fd}")
                        if link.startswith("socket:[") and OWNER.get(link[8:-1]) == 0:
                            OWNER[link[8:-1]] = pid
                except OSError:
                    continue
        return [(p, a, OWNER.get(i, 0)) for p, a, i in found]

    def processes(pids):
        ps = {}
        for pid in pids:
            if start := started(pid):
                cmd = clean(read(f"/proc/{pid}/cmdline", "rb").replace(b"\0", b" ").decode(errors="replace")).strip() or read(f"/proc/{pid}/comm").strip()
                ps[pid] = dict(start=start, cmd=cmd, system=cmd.startswith(("/usr/lib/systemd/", "/lib/systemd/", "/usr/sbin/", "/sbin/", "/usr/libexec/")))
        return ps

    def folders(pids):
        found = {}
        for p in pids:
            try:
                found[p] = os.readlink(f"/proc/{p}/cwd")
            except OSError:
                pass
        return found

    SCOPE = re.compile(r"/app-(?:(?:gnome|KDE|kde|flatpak|dbus)-)?([^/]+?)(?:[-@][0-9a-f]+)?\.(?:scope|service)")

    def opened():
        ps, scopes = {}, {}
        for pid in sorted(int(p) for p in os.listdir("/proc") if p.isdigit()):
            try:
                if os.stat(f"/proc/{pid}").st_uid != os.getuid():
                    continue
            except OSError:
                continue
            f = stat(pid)
            if not f:
                continue
            if f[4] != "0":
                ps[pid] = (int(f[1]), read(f"/proc/{pid}/comm").strip())
            if m := SCOPE.search(read(f"/proc/{pid}/cgroup")):
                name = m[1].replace("\\x2d", "-")
                scopes.setdefault(m[0], (pid, name.rsplit(".", 1)[-1] if name.count(".") > 1 else name, ""))
        return list(scopes.values()) + from_terminal(ps)

else:
    import ctypes
    from ctypes import wintypes
    user32, kernel32 = ctypes.windll.user32, ctypes.windll.kernel32
    kernel32.OpenProcess.restype = wintypes.HANDLE
    KNOWN = {}

    def listeners():
        found = []
        for l in run("netstat", "-ano").splitlines():
            f = l.split()
            # El estado sale traducido; que escuche se sabe porque enfrente no hay nadie.
            if len(f) == 5 and f[0] == "TCP" and f[2] in ("0.0.0.0:0", "[::]:0"):
                host, port = f[1].rsplit(":", 1)
                host = host.strip("[]").split("%")[0]
                found.append((int(port), "*" if host in ("0.0.0.0", "::") else host, int(f[4])))
        return found

    def started(pid):
        h = kernel32.OpenProcess(0x1000, False, pid)
        if not h:
            return ""
        t = (wintypes.FILETIME * 4)()
        ok = kernel32.GetProcessTimes(wintypes.HANDLE(h), *(ctypes.byref(x) for x in t))
        kernel32.CloseHandle(wintypes.HANDLE(h))
        return "" if not ok or t[1].dwHighDateTime else str((t[0].dwHighDateTime << 32) + t[0].dwLowDateTime)

    def processes(pids):
        global KNOWN
        now = {p: started(p) for p in pids}
        if any(KNOWN.get(p, {}).get("start") != s for p, s in now.items()):  # PowerShell es lento: solo si hay algo nuevo
            out = run("powershell", "-NoProfile", "-NonInteractive", "-Command", "[Console]::OutputEncoding=[Text.Encoding]::UTF8;"
                      "Get-CimInstance Win32_Process | Select-Object ProcessId,Name,ExecutablePath,CommandLine | ConvertTo-Json -Compress", timeout=30)
            windir = os.environ.get("SystemRoot", "C:\\Windows").lower()
            KNOWN = {}
            for p in json.loads(out or "[]"):
                name = re.sub(r"\.exe$", "", p["Name"] or "", flags=re.I).replace(" ", "-")
                args = re.sub(r'^\s*("[^"]*"|\S+)\s*', "", p["CommandLine"] or "")
                path = (p["ExecutablePath"] or "").lower()
                KNOWN[p["ProcessId"]] = dict(start=now.get(p["ProcessId"], ""), cmd=clean(f"{name} {args}".strip()), system=not path or path.startswith(windir))
        return {p: dict(KNOWN[p], start=now[p]) for p in pids if p in KNOWN}

    def folders(pids):
        return {}  # Windows no lo dice sin leer la memoria de cada proceso

    def opened():
        owners = set()

        @ctypes.WINFUNCTYPE(wintypes.BOOL, wintypes.HWND, wintypes.LPARAM)
        def each(h, _):
            hidden, pid = ctypes.c_uint(0), wintypes.DWORD(0)
            if user32.IsWindowVisible(h) and user32.GetWindowTextLengthW(h) and not user32.GetWindow(h, 4):
                ctypes.windll.dwmapi.DwmGetWindowAttribute(h, 14, ctypes.byref(hidden), 4)
                user32.GetWindowThreadProcessId(h, ctypes.byref(pid))
                if not hidden.value:
                    owners.add(pid.value)
            return True

        user32.EnumWindows(each, 0)
        skip = {"explorer", "TextInputHost", "ApplicationFrameHost", "SystemSettings", "ShellExperienceHost"}
        names = {p: d["cmd"].split(" ")[0] for p, d in processes(owners).items()}
        return [(p, n, "") for p, n in names.items() if n not in skip]


def denied():
    return Problem("sin permisos; prueba " + ("a abrir la terminal como administrador" if WIN else "con sudo"))


def terminate(r, force):
    pid = r["pid"]
    if pid <= 1 or not r["start"]:
        raise denied()
    if started(pid) != r["start"]:
        raise Problem("el proceso ya no existe")
    if WIN:
        try:
            check("taskkill", "/PID", str(pid), *(["/F"] if force else []))
        except Problem:
            raise denied() if force else Problem("no admite un cierre limpio; usa K para forzar")
    elif MAC and r["open"] and not force:  # como desde su menú, para que ofrezca guardar
        run("osascript", "-l", "JavaScript", "-e", f"ObjC.import('AppKit');$.NSRunningApplication.runningApplicationWithProcessIdentifier({pid}).terminate", timeout=10)
    else:
        try:
            os.kill(pid, signal.SIGKILL if force else signal.SIGTERM)
        except PermissionError:
            raise denied()
        except ProcessLookupError:
            return
    for _ in range(30):
        time.sleep(0.1)
        if started(pid) != r["start"]:
            return
    raise Problem("sigue abierto; mira si te pregunta algo, o usa K para forzar")


# ---------------------------------------------------------------- qué es cada cosa
ENGINE = re.compile(r"com\.docker|/Docker\.app/|vpnkit|OrbStack|limactl|colima|gvproxy|^\S*(docker-proxy|dockerd|containerd|rootlesskit|rootlessport|slirp4netns|wslrelay)\b", re.I)
BUNDLE = re.compile(r"^(/.*?/([^/]+)\.app)/")
DOCKER = "{{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Ports}}\t{{.Label \"com.docker.compose.project\"}}\t{{.Status}}"


def containers():
    """Contenedores en marcha, y si Docker responde."""
    if not shutil.which("docker"):
        return [], True
    try:
        p = subprocess.run(["docker", "ps", "--format", DOCKER], capture_output=True, timeout=4, encoding="utf-8", errors="replace", creationflags=0x08000000 if WIN else 0)
    except (OSError, subprocess.TimeoutExpired):
        return [], False
    return parse_docker(p.stdout), p.returncode == 0


def parse_docker(out):
    rows = []
    for l in out.splitlines():
        f = l.split("\t")
        if len(f) != 6:
            continue
        info = dict(kind="docker", cid=f[0], app=clean(f[1]), cmd=clean(f[2]), project=clean(f[4]), status=clean(f[5]))
        seen = {}
        for host, lo, hi, target in re.findall(r"(\S+):(\d+)(?:-(\d+))?->(\d+)(?:-\d+)?/tcp", f[3]):
            for n in range(int(hi or lo) - int(lo) + 1):
                bind = "*" if host in ("0.0.0.0", "[::]", "::") else host.strip("[]")
                r = seen.setdefault(int(lo) + n, row(port=int(lo) + n, bind=bind, via="docker", target=str(int(target) + n), **info))
                r["bind"] = "*" if bind == "*" else r["bind"]
        rows += seen.values() or [row(**info)]
    return rows


def tunnel(cmd, port):
    exe = os.path.basename(cmd.split(" ")[0]).rstrip(":")
    if exe in ("ssh", "autossh"):
        m = re.search(rf"-\w*L\s*(?:[^\s:]+:)?{port}:([^\s:]+:\d+)", cmd)
        return "ssh", m[1] if m else ""
    if exe in ("kubectl", "oc") and " port-forward" in cmd:
        m = re.search(rf"([\w./-]+)\s+(?:\S+:\S+\s+)*{port}(?::(\d+))?(?:\s|$)", cmd)
        return exe, f"{m[1]}:{m[2] or port}" if m else ""
    if exe == "socat":
        m = re.search(rf"(?i)LISTEN:{port}\b\S*\s.*?TCP[46]?(?:-CONNECT)?:([^\s,]+)", cmd)
        return ("socat", m[1]) if m else ("", "")
    return "", ""


def project(cwd):
    parts = cwd.replace("\\", "/").split("/")
    for i, p in enumerate(parts):
        if i and (p.startswith(".") or p == "node_modules"):
            parts = parts[:i]
            break
    path = "/".join(parts)
    if path in ("", "/", HOME) or path.endswith(":"):
        return ""
    d = path
    while d not in ("", "/", HOME):
        if os.path.exists(d + "/.git"):
            return clean(path[len(os.path.dirname(d)):].strip("/"))
        d = os.path.dirname(d)
    return clean(os.path.basename(path))


def exposed(r):
    return bool(r["port"]) and any(not b.startswith("127.") and b != "::1" for b in r["bind"].split(","))


class Scanner:
    def __init__(self):
        self.cwd, self.seen, self.age, self.docker, self.open = {}, None, 0, ([], True), []

    def scan(self, force=False):
        rows = {}
        for port, bind, pid in listeners():
            r = rows.setdefault((port, pid), row(port=port, bind=bind, pid=pid))
            if bind not in r["bind"].split(","):
                r["bind"] += "," + bind
        self.age += 1
        if force or self.seen != set(rows) or self.age >= 3:  # lo caro, solo si algo cambia o de vez en cuando
            self.seen, self.age = set(rows), 0
            self.docker, self.open = containers(), opened()
        apps = {pid: (name, path) for pid, name, path in self.open if name}
        for pid, _, _ in self.open:
            if not any(p == pid for _, p in rows):
                rows[(0, pid)] = row(pid=pid)
        ps = processes(sorted({p for _, p in rows if p}))
        new = [p for p, d in ps.items() if (p, d["start"]) not in self.cwd]
        found = folders(new) if new else {}
        self.cwd = {(p, d["start"]): self.cwd.get((p, d["start"]), found.get(p, "")) for p, d in ps.items()}
        published = {r["port"] for r in self.docker[0] if r["port"]}
        out = [dict(r) for r in self.docker[0]]
        for (port, pid), r in rows.items():
            p = ps.get(pid)
            if pid == os.getpid() or not port and not p:
                continue
            cmd = p["cmd"] if p else ""
            r["engine"] = bool(ENGINE.search(cmd))
            if port in published and (r["engine"] or not pid or os.path.basename(cmd.split(" ")[0]).startswith("ssh")):
                continue
            r.update(kind="?", app="de otro usuario", cmd=cmd, start=p["start"] if p else "")
            if cmd:
                self.identify(r, p, self.cwd.get((pid, p["start"]), ""))
            if pid in apps:
                r.update(open=True, kind="app", app=apps[pid][0], host=apps[pid][1])
            out.append(r)
        return sorted(out, key=lambda r: (not r["port"], r["port"], r["app"].lower()))

    @staticmethod
    def identify(r, p, cwd):
        exe = os.path.basename(p["cmd"].split(" ")[0]).strip("-:")
        b = BUNDLE.match(p["cmd"]) if MAC else None
        if b and b[2] not in ("Python", "Electron"):
            r.update(kind="sistema" if p["system"] else "app", app=b[2], host="" if p["system"] else b[1])
        elif p["system"]:
            r.update(kind="sistema", app=exe)
        else:
            r.update(kind=exe.lower(), app=project(cwd) or exe)
        via, target = tunnel(p["cmd"], r["port"]) if r["port"] else ("", "")
        if via:
            r.update(via=via, kind=via, target=target, app=target or via)


def group(r):
    if r["cid"]:
        return 0
    if r["via"]:
        return 1
    if r["open"] and not r["engine"]:
        return 3
    return 4 if r["engine"] or r["kind"] in ("app", "sistema", "?") else 2


KINDS = [
    (r"postgres|mysql|mariadb|mongo|mssql|oracle|cassandra|clickhouse|\bdb\b", "Base de datos: guarda información para otros programas", False),
    (r"redis|valkey|memcached|cache", "Memoria rápida que usan otros programas", False),
    (r"mailpit|mailhog|smtp", "Buzón de correo de pruebas", True),
    (r"kafka|rabbitmq|nats|mosquitto", "Reparte mensajes entre programas", False),
    (r"\b(vite|next|next-server|nuxt|astro|webpack|storybook|angular|react-scripts|gatsby|remix)\b", "Página web en construcción", True),
    (r"nginx|caddy|apache|httpd|traefik|http\.server", "Página web", True),
    (r"uvicorn|gunicorn|flask|django|rails|puma|spring|express|fastapi", "Servidor de una aplicación", True),
    (r"\bclaude\b|ollama|copilot", "Asistente de inteligencia artificial", False),
]


def describe(r):
    g = group(r)
    if g == 1:
        return "Conexión con otro ordenador", False
    if g == 3:
        return "Aplicación abierta", False
    if g == 4:
        return "Parte de una aplicación" if r["kind"] == "app" else "Parte del sistema", False
    about = f'{r["kind"]} {r["app"]} {r["cmd"]}'.lower()
    for pattern, what, web in KINDS:
        if re.search(pattern, about):
            return what, web
    return ("Programa dentro de Docker", True) if g == 0 else ("Programa en marcha", True)


def art(r):
    h = 2166136261
    for b in r["app"].encode():
        h = (h ^ b) * 16777619 & 0xFFFFFFFF
    return f"{group(r)}-{(h >> 1) % COATS[group(r)]}"


def things(rows):
    hosts, found = {r["host"] for r in rows if r["open"]}, {}
    for r in rows:
        if r["engine"] or r["kind"] == "app" and not r["open"] and r["host"] in hosts:
            continue
        id = r["cid"] or (f'{r["pid"]}' if r["pid"] else f'?{r["port"]}')
        if id in found:
            t = found[id]
            t["tech"] += f', {r["port"]}' if r["port"] else ""
            t["shared"] = t["shared"] or exposed(r)
            continue
        area = ("mine", "mine", "mine", "app", "system")[group(r)]
        what, web = describe(r)
        host = r["bind"].split(",")[0]
        host = "localhost" if ":" in host or host == "*" or host.startswith("127.") else host
        tech = [f'{r["kind"]}' + (f' → {r["target"]}' if r["target"] else "")]
        tech += [f'PID {r["pid"]}'] * bool(r["pid"]) + [f'puerto {r["port"]}'] * bool(r["port"])
        found[id] = dict(id=id, name=r["app"], what=what, area=area, shared=exposed(r), front=r["open"] and bool(r["host"]), box=bool(r["cid"]), off=False,
                         state="Parece que tiene problemas" if "(unhealthy)" in r["status"] else "", tech=", ".join(tech), art=art(r),
                         stop=area != "system" and bool(r["cid"] or r["pid"] > 1 and r["start"]),
                         url=f'http://{host}:{r["port"]}' if web and area == "mine" and r["port"] else "", row=r)
    return sorted(found.values(), key=lambda t: ("mine", "app", "system").index(t["area"]))


def act(r, verb):
    if r["engine"]:
        raise Problem("es el motor de Docker y pararía todos los contenedores")
    if r["cid"]:
        check("docker", verb, r["cid"])
    else:
        terminate(r, verb == "kill")


# ---------------------------------------------------------------- en vela
class Vigil:
    """Mantiene el equipo despierto y a la persona visible como activa hasta stop()."""

    def __init__(self, tell):
        self.over, self.children = threading.Event(), []
        if MAC:
            self.children = [subprocess.Popen(["caffeinate", "-d", "-i", "-m", "-u", "-s", "-w", str(os.getpid())])]
            p = subprocess.Popen(["osascript", "-l", "JavaScript", "-"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
            p.stdin.write(asset("vigil_darwin.js").decode())
            p.stdin.close()
            self.children.append(p)
            threading.Thread(target=lambda: [tell(l.strip() == "yes") for l in p.stdout], daemon=True).start()
            return
        if LINUX:
            if not shutil.which("systemd-inhibit"):
                raise Problem("hace falta systemd-inhibit")
            # cat espera en una tubería: el bloqueo acaba con loca aunque la maten.
            self.children = [subprocess.Popen(["systemd-inhibit", "--what=idle:sleep", "--who=loca", "--why=En vela", "cat"], stdin=subprocess.PIPE)]
        threading.Thread(target=self.watch, args=(tell,), daemon=True).start()

    def watch(self, tell):
        if WIN:
            kernel32.SetThreadExecutionState(ctypes.c_uint(0x80000003))
        tell(self.nudge())
        while not self.over.wait(60):
            if not WIN or self.idle() > 120:
                tell(self.nudge())
        if WIN:
            kernel32.SetThreadExecutionState(ctypes.c_uint(0x80000000))

    @staticmethod
    def idle():
        info = (ctypes.c_uint * 2)(8, 0)
        user32.GetLastInputInfo(info)
        return ((kernel32.GetTickCount() - info[1]) & 0xFFFFFFFF) / 1000

    def nudge(self):
        if WIN:
            user32.mouse_event(1, 1, 0, 0, 0)
            user32.mouse_event(1, ctypes.c_uint(-1 & 0xFFFFFFFF), 0, 0, 0)
            return self.idle() < 5
        if os.environ.get("XDG_SESSION_TYPE") == "wayland" or not os.environ.get("DISPLAY") or not shutil.which("xdotool"):
            return False
        move = ["mousemove_relative", "--"]
        return subprocess.run(["xdotool", *move, "1", "0", *move, "-1", "0"], capture_output=True).returncode == 0

    def stop(self):
        self.over.set()
        for c in self.children:
            c.terminate()


HINT = ("Activa la app desde la que has abierto loca en Ajustes > Privacidad y seguridad > Accesibilidad." if MAC
        else "Hace falta xdotool y una sesión X11." if LINUX else "Windows no ha aceptado el movimiento del ratón.")


# ---------------------------------------------------------------- la ventana
def asset(name):
    return base64.b64decode(FILES[name])


class Window:
    def __init__(self):
        self.ticket, self.token = secrets.token_hex(24), secrets.token_hex(24)
        self.news = threading.Condition()
        self.state, self.version, self.list, self.off, self.docker = "", 0, {}, {}, True
        self.vigil, self.presence, self.hidden = None, "", False
        self.viewers, self.left, self.asked = 0, time.time(), threading.Event()
        self.again, self.seen = threading.Event(), False

    def publish(self, found=None, docker=None):
        with self.news:
            if found is not None:
                self.list, self.docker = {t["id"]: t for t in found}, docker
                self.off = {i: t for i, t in self.off.items() if i not in self.list}
            shown = [{k: v for k, v in t.items() if k != "row"} for t in [*self.list.values(), *sorted(self.off.values(), key=lambda t: t["name"])]]
            state = json.dumps(dict(things=shown, awake=bool(self.vigil), presence=self.presence, machine=MACHINE, docker=self.docker), ensure_ascii=False)
            if state != self.state:
                self.state, self.version = state, self.version + 1
                self.news.notify_all()

    def watch(self):
        scanner, force = Scanner(), True
        while True:
            try:
                rows = scanner.scan(force)
                self.publish(things(rows), scanner.docker[1])
            except Exception as e:  # una mirada fallida no debe apagar la ventana
                print("loca:", e, file=sys.stderr)
            force = self.again.wait(30 if self.hidden else SCAN_EVERY)
            self.again.clear()

    def tell(self, ok):
        self.presence = "Teams te verá disponible." if ok else "Teams puede verte ausente. " + HINT
        self.publish()

    def do(self, verb, id):
        t, off = self.list.get(id), self.off.get(id)
        if verb in ("hide", "show"):
            self.hidden = verb == "hide"
            if self.hidden:
                return
        elif verb == "awake":
            if self.vigil:
                self.vigil.stop()
                self.vigil, self.presence = None, ""
            else:
                self.vigil = Vigil(self.tell)
            self.publish()
        elif verb == "start" and off:
            check("docker", "start", off["row"]["cid"])
            self.off.pop(id, None)
        elif verb == "restart" and t and t["box"]:
            act(t["row"], verb)
        elif verb in ("stop", "kill") and t:
            if not t["stop"]:
                raise Problem("Esto no se puede apagar desde aquí.")
            act(t["row"], verb)
            if t["box"]:
                self.off[id] = dict(t, off=True, url="", state="")
        elif verb == "front" and t and t["front"]:
            check("open", "-a", t["row"]["host"])
        elif verb == "open" and t and t["url"]:
            webbrowser.open(t["url"])
        else:
            raise LookupError
        self.again.set()

    def abandoned(self):
        return not self.viewers and time.time() - self.left > (20 if self.seen else 90)


def handler(w, port):
    own = f"127.0.0.1:{port}"
    pages = {"/": ("index.html", "text/html"), "/app.css": ("app.css", "text/css"), "/app.js": ("app.js", "text/javascript")}

    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, *_):
            pass

        def reply(self, code, body=b"", kind="text/plain", length=True):
            self.send_response(code)
            for k, v in {"Content-Type": kind + ("" if kind.startswith("image") else "; charset=utf-8"), "Cache-Control": "no-store",
                         "Content-Security-Policy": "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'",
                         "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer"}.items():
                self.send_header(k, v)
            if length:
                self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        # Cualquier web abierta puede enviar peticiones a este puerto: todo, salvo la página vacía, pide la clave de la ventana.
        def allowed(self, secret=None):
            if self.headers.get("Host") != own or self.headers.get("Origin", "http://" + own) != "http://" + own:
                return False
            return secret is None or bool(secret) and hmac.compare_digest(self.headers.get("X-Loca", "").encode(), secret.encode())

        def do_GET(self):
            url = urllib.parse.urlsplit(self.path)
            if not self.allowed():
                return self.reply(403)
            if url.path in pages:
                w.asked.set()
                return self.reply(200, asset(pages[url.path][0]), pages[url.path][1])
            if url.path.startswith("/art/") and url.path[5:] + ".png" in FILES:
                return self.reply(200, asset(url.path[5:] + ".png"), "image/png")
            if url.path not in ("/live", "/logs"):
                return self.reply(404)
            if not self.allowed(w.token):
                return self.reply(403)
            try:
                self.live() if url.path == "/live" else self.logs(urllib.parse.parse_qs(url.query).get("id", [""])[0])
            except OSError:
                pass  # la ventana se ha cerrado

        def live(self):
            self.reply(200, kind="application/x-ndjson", length=False)
            with w.news:
                w.viewers, w.seen = w.viewers + 1, True
            sent = 0
            try:
                while True:
                    with w.news:
                        w.news.wait_for(lambda: w.version != sent, timeout=15)
                        state, sent = w.state, w.version
                    if state:  # repetirlo cada poco también descubre que ya no hay nadie
                        self.wfile.write(state.encode() + b"\n")
            finally:
                with w.news:
                    w.viewers, w.left = w.viewers - 1, time.time()

        def logs(self, id):
            t = w.list.get(id)
            if not t or not t["box"]:
                return self.reply(404)
            self.reply(200, length=False)
            p = subprocess.Popen(["docker", "logs", "-f", "--tail", "300", t["row"]["cid"]], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, creationflags=0x08000000 if WIN else 0)
            try:
                for line in p.stdout:
                    line = re.sub(r"\x1b\[[0-9;?]*[ -/]*[@-~]", "", line.decode(errors="replace"))
                    self.wfile.write(clean(line.rstrip()).encode() + b"\n")
            finally:
                p.kill()
                p.wait()

        def do_POST(self):
            url = urllib.parse.urlsplit(self.path)
            if url.path == "/enter":
                with w.news:
                    ok = self.allowed(w.ticket)
                    if ok:
                        w.ticket = ""  # un solo uso: viaja en la orden del navegador, donde otros pueden verlo
                return self.reply(200, w.token.encode()) if ok else self.reply(403)
            if not self.allowed(w.token):
                return self.reply(403)
            try:
                w.do(url.path[len("/do/"):], urllib.parse.parse_qs(url.query).get("id", [""])[0])
                self.reply(200)
            except LookupError:
                self.reply(404, "Ya no está en marcha.".encode())
            except Problem as e:
                w.again.set()
                self.reply(409, str(e).encode())

    return Handler


def browsers():
    if WIN:
        for d in ("ProgramFiles(x86)", "ProgramFiles", "LocalAppData"):
            for b in ("Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"):
                yield os.path.join(os.environ.get(d, ""), b)
    else:
        for b in ("chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "microsoft-edge", "brave-browser"):
            yield shutil.which(b) or ""


def show(url, w):
    """Abre la ventana. Devuelve su proceso si termina con ella."""
    if MAC:
        p = subprocess.Popen(["osascript", "-l", "JavaScript", "-", url, url.split("#")[0] + "art/0-0"], stdin=subprocess.PIPE)
        p.stdin.write(asset("window_darwin.js"))
        p.stdin.close()
        return p
    for exe in browsers():
        if not os.path.isfile(exe):
            continue
        p = subprocess.Popen([exe, "--app=" + url, "--window-size=720,820", "--no-first-run", "--no-default-browser-check"],
                             stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        # Que arranque no basta: solo vale si llega a pedir la página.
        if w.asked.wait(10):
            return None
        p.kill()
    webbrowser.open(url)


def window():
    if MAC:  # abierto desde el Finder, docker no está a la vista
        os.environ["PATH"] += f":/usr/local/bin:/opt/homebrew/bin:{HOME}/.docker/bin"
    w = Window()
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), http.server.BaseHTTPRequestHandler)
    server.daemon_threads = True
    port = server.server_address[1]
    server.RequestHandlerClass = handler(w, port)
    for job in (server.serve_forever, w.watch):
        threading.Thread(target=job, daemon=True).start()
    signal.signal(signal.SIGTERM, lambda *_: sys.exit())
    p = None
    try:
        p = show(f"http://127.0.0.1:{port}/#{w.ticket}", w)
        while not w.abandoned() and (p is None or p.poll() is None):
            time.sleep(1)
    except KeyboardInterrupt:
        pass
    finally:
        if w.vigil:
            w.vigil.stop()
        if p and p.poll() is None:
            p.terminate()


def main(args):
    for s in (sys.stdout, sys.stderr):
        if s:  # con pythonw no hay consola
            s.reconfigure(encoding="utf-8", errors="replace")
    if not args or args == ["--window"]:
        return window()
    if args == ["--version"]:
        return print("loca portátil", VERSION)
    if args == ["--list"]:
        print(f'{"PORT":>6}  {"TIPO":11} {"APP":28} {"PID":7} BIND')
        for r in Scanner().scan(True):
            print(f'{r["port"] or "-":>6}  {r["kind"][:11]:11} {r["app"][:28]:28} {r["pid"] or "-":<7} {r["bind"]}')
        return None
    if len(args) == 2 and args[0] in ("--stop", "--kill") and re.fullmatch(r"(pid:)?\d+", args[1]):
        key, n = ("pid", int(args[1][4:])) if args[1].startswith("pid:") else ("port", int(args[1]))
        found = {r["cid"] or r["pid"]: r for r in Scanner().scan(True) if n and r[key] == n}
        if len(found) != 1:
            return "No hay nada ahí." if not found else "Hay varios: usa pid: con el de la lista."
        r = next(iter(found.values()))
        if sys.stdin.isatty() and input(f'¿Parar {r["app"]} ({r["kind"]})? [s/N] ').strip().lower() not in ("s", "si", "sí", "y"):
            return "Cancelado."
        try:
            act(r, args[0][2:])
        except Problem as e:
            return f'{r["app"]}: {str(e).replace("usa K para forzar", "usa --kill")}'
        return print(f'{r["app"]} parado.')
    print(__doc__)
    return None if args in (["-h"], ["--help"]) else 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
