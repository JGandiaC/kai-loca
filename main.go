// loca lists the TCP services listening on this Mac and lets you act on them.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

const help = `loca - servicios locales por puerto

  loca          panel interactivo
  loca --list   imprime la tabla y sale

Teclas: flechas o j/k mover, / filtrar, x parar, K forzar, r reiniciar (docker),
        l logs (docker), o abrir en navegador, i info, q salir
`

const (
	base   = "\x1b[0;32;40m"
	bright = "\x1b[0;1;92;40m"
	dim    = "\x1b[0;2;32;40m"
	invert = "\x1b[0;30;42m"
	enter  = "\x1b[?1049h\x1b[?25l"
	leave  = "\x1b[0m\x1b[?25h\x1b[?1049l"
)

type ui struct {
	rows      []row
	sel       string // key of the selected row, so it survives refreshes
	idx, top  int
	filter    string
	filtering bool
	msg       string
	dockerErr error
	confirm   func()
	info      *row
	stats     string
	w, h      int
	last      string
	scanning  bool
	pending   bool
	quit      bool
	scan      *scanner
	events    chan func()
	keys      chan string
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--list", "-l":
			rows, err := (&scanner{}).scan(true)
			if err != nil {
				fatal(err)
			}
			for _, r := range append([]row{{}}, rows...) {
				fmt.Println(strings.TrimRight(line(r, 200), " "))
			}
		case "--help", "-h":
			fmt.Print(help)
		default:
			fmt.Fprint(os.Stderr, help)
			os.Exit(2)
		}
		return
	}
	saved, err := stty("-g")
	if err != nil {
		fatal(errors.New("necesita una terminal; usa loca --list"))
	}
	if _, err := stty("-icanon", "-echo", "-isig", "min", "1", "time", "0"); err != nil {
		fatal(err)
	}
	restore := func() {
		fmt.Print(leave)
		stty(strings.TrimSpace(saved))
	}
	defer restore()
	fmt.Print(enter)
	u := &ui{scan: &scanner{}, events: make(chan func(), 16), keys: make(chan string, 64), msg: "escaneando..."}
	u.loop()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "loca:", err)
	os.Exit(1)
}

func stty(args ...string) (string, error) {
	c := exec.Command("stty", args...)
	c.Stdin = os.Stdin
	out, err := c.Output()
	return string(out), err
}

func (u *ui) resize() {
	u.w, u.h = 80, 24
	out, _ := stty("size")
	var h, w int
	if n, _ := fmt.Sscan(out, &h, &w); n == 2 && h > 0 && w > 0 {
		u.w, u.h = w, h
	}
	u.last = ""
}

func (u *ui) loop() {
	go func() {
		buf := make([]byte, 256)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				u.keys <- "\x03"
				return
			}
			for _, k := range splitKeys(string(buf[:n])) {
				u.keys <- k
			}
		}
	}()
	term := make(chan os.Signal, 1)
	signal.Notify(term, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()

	u.resize()
	u.refresh(true)
	for !u.quit {
		u.draw()
		select {
		case k := <-u.keys:
			u.key(k)
		case f := <-u.events:
			f()
		case <-tick.C:
			u.refresh(false)
		case <-winch:
			u.resize()
		case <-term:
			return
		}
	}
}

func splitKeys(s string) []string {
	var keys []string
	for s != "" {
		n := 1
		if len(s) >= 3 && s[0] == 0x1b && (s[1] == '[' || s[1] == 'O') {
			n = 3
			for n < len(s) && (s[n-1] < '@' || s[n-1] > '~') {
				n++
			}
		} else {
			_, n = utf8.DecodeRuneInString(s)
		}
		keys = append(keys, s[:n])
		s = s[n:]
	}
	return keys
}

func (u *ui) refresh(force bool) {
	if u.scanning {
		u.pending = u.pending || force
		return
	}
	u.scanning = true
	go func() {
		rows, err := u.scan.scan(force)
		dockerErr := u.scan.dockerErr
		u.events <- func() {
			u.scanning = false
			if u.msg == "escaneando..." {
				u.msg = ""
			}
			if err != nil {
				u.msg = "error: " + err.Error()
			} else {
				u.rows, u.dockerErr = rows, dockerErr
			}
			if u.pending {
				u.pending = false
				u.refresh(true)
			}
		}
	}()
}

func (u *ui) visible() []row {
	if u.filter == "" {
		return u.rows
	}
	var out []row
	for _, r := range u.rows {
		text := strings.Join([]string{strconv.Itoa(r.port), r.kind, r.app, r.cmd, r.project}, " ")
		if strings.Contains(strings.ToLower(text), strings.ToLower(u.filter)) {
			out = append(out, r)
		}
	}
	return out
}

func (u *ui) move(rows []row, d int) {
	if len(rows) == 0 {
		return
	}
	u.idx = max(0, min(len(rows)-1, u.idx+d))
	u.sel = rows[u.idx].key()
}

func (u *ui) sync(rows []row) {
	for i, r := range rows {
		if r.key() == u.sel {
			u.idx = i
			return
		}
	}
	u.move(rows, 0)
}

func (u *ui) key(k string) {
	if k == "\x03" {
		u.quit = true
		return
	}
	if u.confirm != nil {
		f := u.confirm
		u.confirm, u.msg = nil, "cancelado"
		if k == "s" || k == "y" {
			f()
		}
		return
	}
	if u.info != nil {
		u.info = nil
		return
	}
	rows := u.visible()
	u.sync(rows)
	switch k {
	case "\x1b[A", "\x1bOA":
		u.move(rows, -1)
		return
	case "\x1b[B", "\x1bOB":
		u.move(rows, 1)
		return
	}
	if u.filtering {
		switch {
		case k == "\r" || k == "\n":
			u.filtering = false
		case k == "\x1b":
			u.filtering, u.filter = false, ""
		case k == "\x7f" || k == "\b":
			if r := []rune(u.filter); len(r) > 0 {
				u.filter = string(r[:len(r)-1])
			}
		case !strings.HasPrefix(k, "\x1b"):
			u.filter += clean(k)
		}
		return
	}
	u.msg = ""
	switch k {
	case "q":
		u.quit = true
		return
	case "j":
		u.move(rows, 1)
		return
	case "k":
		u.move(rows, -1)
		return
	case "/":
		u.filtering = true
		return
	case "\x1b":
		u.filter = ""
		return
	}
	if len(rows) == 0 {
		return
	}
	r := rows[u.idx]
	switch k {
	case "x":
		u.ask(r, "parar", "stop")
	case "K":
		u.ask(r, "FORZAR cierre de", "kill")
	case "r":
		if r.cid == "" {
			u.msg = "reiniciar: solo contenedores docker"
			return
		}
		u.ask(r, "reiniciar", "restart")
	case "l":
		if r.cid == "" {
			u.msg = "logs: solo contenedores docker"
			return
		}
		u.logs(r)
	case "o":
		if err := exec.Command("open", url(r)).Run(); err != nil {
			u.msg = "no se pudo abrir: " + err.Error()
		} else {
			u.msg = "abierto " + url(r)
		}
	case "i", "\r", "\n":
		u.showInfo(r)
	}
}

func url(r row) string {
	host := "localhost"
	first, _, _ := strings.Cut(r.bind, ",")
	if !strings.Contains(first, ":") && first != "*" && !strings.HasPrefix(first, "127.") {
		host = first
	}
	return "http://" + host + ":" + strconv.Itoa(r.port)
}

// ask confirms against the row captured now, whatever the selection does meanwhile.
func (u *ui) ask(r row, label, verb string) {
	if r.engine {
		u.msg = "bloqueado: es el motor de Docker/VM y pararia todos los contenedores"
		return
	}
	var ports []string
	for _, o := range u.rows {
		if o.owner() == r.owner() {
			ports = append(ports, strconv.Itoa(o.port))
		}
	}
	id := "pid " + strconv.Itoa(r.pid)
	if r.cid != "" {
		id = "docker"
	}
	u.msg = fmt.Sprintf("%s %s (%s, puertos %s)? [s/N]", label, r.app, id, strings.Join(ports, " "))
	u.confirm = func() {
		u.msg = label + " " + r.app + "..."
		go func() {
			err := act(r, verb)
			u.events <- func() {
				u.msg = "ok: " + label + " " + r.app
				if err != nil {
					u.msg = "error: " + err.Error()
				}
				u.refresh(true)
			}
		}()
	}
}

func act(r row, verb string) error {
	if r.cid != "" {
		_, err := run(60*time.Second, "docker", verb, r.cid)
		return err
	}
	return killProcess(r, verb == "kill")
}

func killProcess(r row, force bool) error {
	if r.pid <= 1 || r.start == "" {
		return errors.New("proceso no identificado")
	}
	// The pid may have been reused since the last scan.
	out, _ := run(5*time.Second, "ps", "-o", "lstart=", "-p", strconv.Itoa(r.pid))
	if strings.Join(strings.Fields(out), " ") != r.start {
		return errors.New("el proceso ya no existe")
	}
	sig := syscall.SIGTERM
	if force {
		sig = syscall.SIGKILL
	}
	if err := syscall.Kill(r.pid, sig); err != nil {
		if err == syscall.EPERM {
			return errors.New("sin permisos; prueba con sudo loca")
		}
		return err
	}
	for i := 0; i < 30; i++ {
		time.Sleep(100 * time.Millisecond)
		// A zombie has already exited; only its parent has not collected it yet.
		if stat, err := run(time.Second, "ps", "-o", "stat=", "-p", strconv.Itoa(r.pid)); syscall.Kill(r.pid, 0) == syscall.ESRCH || err == nil && strings.HasPrefix(stat, "Z") {
			return nil
		}
	}
	return errors.New("sigue vivo tras 3 s; usa K para forzar")
}

func (u *ui) logs(r row) {
	fmt.Print(leave + "\n--- logs " + r.app + " | pulsa una tecla para volver ---\n")
	c := exec.Command("docker", "logs", "-f", "--tail", "200", r.cid)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	err := c.Start()
	if err == nil {
		k := <-u.keys
		c.Process.Kill()
		c.Wait()
		u.quit = k == "\x03"
	} else {
		u.msg = "error: " + err.Error()
	}
	fmt.Print(enter)
	u.resize()
}

func (u *ui) showInfo(r row) {
	u.info, u.stats = &r, r.cpu+" cpu, "+r.mem
	if r.cid == "" {
		return
	}
	u.stats = "midiendo..."
	go func() {
		out, err := run(10*time.Second, "docker", "stats", "--no-stream", "--format", "{{.CPUPerc}} cpu, {{.MemUsage}}", r.cid)
		if err != nil {
			out = "no disponible"
		}
		u.events <- func() {
			if u.info != nil && u.info.cid == r.cid {
				u.stats = clean(strings.TrimSpace(out))
			}
		}
	}()
}

// fit pads or cuts s to exactly n columns.
// shortcut: counts runes, wide glyphs (CJK, emoji) misalign; use a width table if that matters.
func fit(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s + strings.Repeat(" ", n-len(r))
}

func line(r row, w int) string {
	port, pid := strconv.Itoa(r.port), strconv.Itoa(r.pid)
	if r.port == 0 {
		r = row{kind: "TIPO", app: "APP", bind: "BIND", cmd: "COMANDO / IMAGEN"}
		port, pid = "PORT", "PID"
	} else if r.pid == 0 {
		pid = "-"
	}
	cmd := r.cmd
	if exe, rest, ok := strings.Cut(cmd, " "); ok && strings.HasPrefix(exe, "/") && r.kind != "app" && r.kind != "sistema" {
		cmd = rest
	}
	return fit(fmt.Sprintf(" %5s  %s %s %s %s %s", port, fit(r.kind, 11), fit(r.app, 28), fit(pid, 6), fit(r.bind, 15), cmd), w)
}

func (u *ui) draw() {
	rows := u.visible()
	u.sync(rows)
	owners := map[string]bool{}
	for _, r := range u.rows {
		if r.cid != "" {
			owners[r.cid] = true
		}
	}
	head := fmt.Sprintf(" LOCA ▓▒░ %d puertos · %d contenedores", len(u.rows), len(owners))
	if u.dockerErr != nil {
		head += " · docker no responde"
	}
	if u.filtering || u.filter != "" {
		head += "   /" + u.filter
		if u.filtering {
			head += "█"
		}
	}
	out := []string{bright + fit(head, u.w)}
	space := max(1, u.h-4)
	if r := u.info; r != nil {
		fields := [][2]string{{"app", r.app}, {"tipo", r.kind}, {"url", url(*r)}, {"bind", r.bind}, {"uso", u.stats}}
		if r.cid != "" {
			fields = append(fields, [2]string{"contenedor", r.cid}, [2]string{"imagen", r.cmd},
				[2]string{"compose", r.project}, [2]string{"estado", r.status})
		} else {
			fields = append(fields, [2]string{"pid", strconv.Itoa(r.pid)}, [2]string{"inicio", r.start},
				[2]string{"carpeta", clean(r.cwd)}, [2]string{"comando", r.cmd})
		}
		out = append(out, "")
		for _, f := range fields {
			v := []rune(f[1])
			label := f[0]
			for width := max(1, u.w-14); ; {
				n := min(width, len(v))
				out = append(out, dim+" "+fit(label, 12)+base+string(v[:n]))
				v, label = v[n:], ""
				if len(v) == 0 {
					break
				}
			}
		}
		out = out[:min(len(out), space+2)]
	} else {
		out = append(out, dim+line(row{}, u.w))
		u.top = max(0, min(u.top, len(rows)-space))
		if u.idx < u.top {
			u.top = u.idx
		} else if u.idx >= u.top+space {
			u.top = u.idx - space + 1
		}
		for i := u.top; i < min(len(rows), u.top+space); i++ {
			color := base
			if i == u.idx {
				color = invert
			} else if rows[i].cid != "" {
				color = bright
			}
			out = append(out, color+line(rows[i], u.w))
		}
	}
	for len(out) < u.h-2 {
		out = append(out, "")
	}
	keys := " [x]parar [K]forzar [r]reiniciar [l]logs [o]abrir [i]info [/]filtrar [q]salir"
	if u.info != nil {
		keys = " cualquier tecla: volver"
	}
	out = append(out, bright+fit(" "+u.msg, u.w), dim+fit(keys, u.w))
	frame := "\x1b[H" + strings.Join(out, base+"\x1b[K\r\n") + base + "\x1b[J"
	if frame != u.last {
		fmt.Print(frame)
		u.last = frame
	}
}
