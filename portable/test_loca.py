"""python3 -m unittest discover portable"""
import http.client, http.server, os, pathlib, subprocess, sys, tempfile, threading, unittest

sys.path.insert(0, str(pathlib.Path(__file__).parent))
import loca


class Datos(unittest.TestCase):
    def test_docker(self):
        r = loca.parse_docker("abc\tdb\tpostgres:16\t0.0.0.0:5432->5432/tcp, [::]:5432->5432/tcp, 9000/tcp, 127.0.0.1:80-81->90-91/tcp\ttienda\tUp\n"
                              "def\ttareas\timg\t\t\tUp\n")
        self.assertEqual([(x["port"], x["bind"], x["target"], x["app"]) for x in r],
                         [(5432, "*", "5432", "db"), (80, "127.0.0.1", "90", "db"), (81, "127.0.0.1", "91", "db"), (0, "", "", "tareas")])

    def test_tunel(self):
        for cmd, port, want in [("ssh -fNL 5432:db.interna:5432 bastion", 5432, ("ssh", "db.interna:5432")), ("ssh -L 127.0.0.1:80:a:8080 h", 80, ("ssh", "a:8080")),
                                ("ssh h", 9, ("ssh", "")), ("kubectl -n t port-forward svc/pagos 8081:80", 8081, ("kubectl", "svc/pagos:80")),
                                ("socat TCP-LISTEN:7000,fork TCP:10.0.0.5:22", 7000, ("socat", "10.0.0.5:22")), ("node a.js", 3000, ("", ""))]:
            self.assertEqual(loca.tunnel(cmd, port), want, cmd)

    def test_palabras(self):
        t = loca.things([loca.row(port=9000, pid=5, kind="node", app="web", cmd="node vite", start="x", bind="127.0.0.1"),
                         loca.row(port=9001, pid=5, kind="node", app="web", cmd="node vite", start="x", bind="*"),
                         loca.row(pid=6, kind="app", app="Firefox", start="x", open=True, host="/A/Firefox.app"),
                         loca.row(port=22, kind="?", app="de otro usuario", bind="*"),
                         loca.row(port=1, pid=7, kind="x", app="Docker", engine=True)])
        self.assertEqual([(x["area"], x["name"], x["stop"], x["url"]) for x in t],
                         [("mine", "web", True, "http://localhost:9000"), ("app", "Firefox", True, ""), ("system", "de otro usuario", False, "")])
        self.assertTrue(t[0]["shared"])

    def test_al_dia(self):
        """loca.py tiene que ser lo que construir.py genera."""
        aqui = pathlib.Path(loca.__file__).parent
        antes = (aqui / "loca.py").read_bytes()
        subprocess.run([sys.executable, str(aqui / "construir.py")], check=True, capture_output=True)
        self.assertEqual(antes.replace(b"\r\n", b"\n"), (aqui / "loca.py").read_bytes(), "ejecuta portable/construir.py")


class Real(unittest.TestCase):
    def test_encuentra_y_para(self):
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) if sys.version_info >= (3, 10) else tempfile.TemporaryDirectory() as d:
            carpeta = pathlib.Path(d, "mi-api")
            carpeta.mkdir()
            p = subprocess.Popen([sys.executable, "-c", "import socket;s=socket.create_server(('127.0.0.1',0));print(s.getsockname()[1],flush=True);s.accept()"],
                                 cwd=carpeta, stdout=subprocess.PIPE, text=True)
            try:
                port = int(p.stdout.readline())
                scan = loca.Scanner()
                r = next(x for x in scan.scan(True) if x["port"] == port)
                self.assertEqual((r["pid"], r["bind"]), (p.pid, "127.0.0.1"))
                if not loca.WIN:
                    self.assertEqual(r["app"], "mi-api")
                with self.assertRaises(loca.Problem):
                    loca.act(dict(r, start="otro"), "kill")
                loca.act(r, "kill")
                p.wait(5)
                self.assertFalse([x for x in scan.scan() if x["port"] == port])
            finally:
                p.kill()
                p.stdout.close()
                p.wait()


class Puerta(unittest.TestCase):
    def test_solo_obedece_a_su_ventana(self):
        w = loca.Window()
        s = http.server.ThreadingHTTPServer(("127.0.0.1", 0), http.server.BaseHTTPRequestHandler)
        s.RequestHandlerClass = loca.handler(w, s.server_address[1])
        threading.Thread(target=s.serve_forever, daemon=True).start()
        own, pase = "127.0.0.1:%d" % s.server_address[1], w.ticket
        w.publish(loca.things([loca.row(port=53, pid=9, kind="sistema", app="dns", start="x", bind="*")]), True)

        def pide(metodo, ruta, clave="", **h):
            c = http.client.HTTPConnection(own, timeout=5)
            c.request(metodo, ruta, headers={"X-Loca": clave, **{k.capitalize(): v for k, v in h.items()}})
            r = c.getresponse()
            cuerpo = r.read().decode(errors="replace")
            c.close()
            return r.status, cuerpo

        codigo, pagina = pide("GET", "/")
        self.assertEqual(codigo, 200)
        self.assertNotIn(w.token, pagina)
        self.assertEqual(pide("GET", "/art/0-0")[0], 200)
        self.assertEqual(pide("GET", "/art/../base.py")[0], 404)
        self.assertEqual(pide("POST", "/enter", "otro")[0], 403)
        self.assertEqual(pide("POST", "/enter", pase), (200, w.token))
        self.assertEqual(pide("POST", "/enter", pase)[0], 403)
        self.assertEqual(pide("POST", "/enter", "")[0], 403)
        for h in ({"clave": ""}, {"clave": w.token, "origin": "http://malo.example"}, {"clave": w.token, "host": "malo.example"}):
            self.assertEqual(pide("POST", "/do/stop?id=9", **h)[0], 403, h)
        self.assertEqual(pide("GET", "/live")[0], 403)
        self.assertEqual(pide("GET", "/logs?id=9")[0], 403)
        self.assertEqual(pide("POST", "/do/stop?id=9", w.token)[0], 409)
        self.assertEqual(pide("POST", "/do/stop?id=8", w.token)[0], 404)
        s.shutdown()
        s.server_close()


if __name__ == "__main__":
    unittest.main()
