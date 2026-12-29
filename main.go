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

  loca                 panel interactivo
  loca --list, -l      imprime la tabla y sale
  loca --awake, -c     abre el panel sin dejar dormir al Mac (caffeinate -d -i -m -u -s)
  loca --no-anim, -a   abre el panel sin efectos
  loca --eco, -b       abre el panel en modo ahorro: sin efectos ni refresco automático

Teclas: flechas o j/k mover, / filtrar, x parar, K forzar, r reiniciar (docker),
        l logs (docker), o abrir en navegador, i info, q salir
        c en vela, a efectos, b ahorro de batería
`

const (
	enter = "\x1b[?1049h\x1b[?25l"
	leave = "\x1b[0m\x1b[?25h\x1b[?1049l"
)

type ui struct {
	rows      []row
	sel       string // key of the selected row, so it survives refreshes
	idx, top  int
	filter    string
	filtering bool
	msg, tone string
	dockerErr error
	confirm   func()
	info      *row
	stats     string
	w, h      int
	last      string
	scanning  bool
	pending   bool
	quit      bool
	fx        effects
	busy      int // actions in progress
	eco       bool
	awake     *exec.Cmd // caffeinate while it runs
	tick      *time.Ticker
	scanned   time.Time
	scan      *scanner
	events    chan func()
	keys      chan string
}

func main() {
	u := &ui{scan: &scanner{}, events: make(chan func(), 16), keys: make(chan string, 64), tone: muted,
		fx: effects{on: true, trail: map[string]time.Time{}, born: map[string]time.Time{}}}
	awake, eco := false, false
	for _, arg := range os.Args[1:] {
		switch arg {
		case "--list", "-l":
			list()
			return
		case "--help", "-h":
			fmt.Print(help)
			return
		case "--awake", "-c":
			awake = true
		case "--no-anim", "-a":
			u.fx.on = false
		case "--eco", "-b":
			eco = true
		default:
			fmt.Fprint(os.Stderr, help)
			os.Exit(2)
		}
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
	u.tick = time.NewTicker(scanEvery)
	if awake {
		u.toggleAwake()
	}
	defer u.stopAwake()
	if eco {
		u.setEco(true)
	}
	u.loop()
}

func list() {
	rows, err := (&scanner{}).scan(true)
	if err != nil {
		fatal(err)
	}
	for _, r := range append([]row{{}}, rows...) {
		fmt.Println(strings.TrimRight(line(r, 200), " "))
	}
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

	u.resize()
	u.refresh(true)
	for !u.quit {
		u.fx.now = time.Now()
		u.draw()
		var frame <-chan time.Time
		if u.animating() {
			frame = time.After(frameTime)
		}
		select {
		case <-frame:
		case k := <-u.keys:
			u.key(k)
			if u.eco && time.Since(u.scanned) > ecoStale {
				u.refresh(true)
			}
		case f := <-u.events:
			f()
		case <-u.tick.C:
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
			if err != nil {
				u.say(danger, "No se pudieron leer los puertos: "+err.Error())
			} else {
				if rows == nil {
					rows = []row{}
				}
				u.markBorn(rows)
				u.rows, u.dockerErr, u.scanned = rows, dockerErr, time.Now()
			}
			if u.pending {
				u.pending = false
				u.refresh(true)
			}
		}
	}()
}

func (u *ui) say(tone, msg string) { u.tone, u.msg = tone, msg }

func (u *ui) visible() []row {
	if u.filter == "" {
		return grouped(u.rows)
	}
	var out []row
	for _, r := range u.rows {
		text := strings.Join([]string{strconv.Itoa(r.port), r.kind, r.app, r.cmd, r.project}, " ")
		if strings.Contains(strings.ToLower(text), strings.ToLower(u.filter)) {
			out = append(out, r)
		}
	}
	return grouped(out)
}

func (u *ui) move(rows []row, d int) {
	if len(rows) == 0 {
		return
	}
	if d != 0 && u.animated() {
		u.fx.trail[rows[u.idx].key()] = time.Now()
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
		u.confirm = nil
		u.say(muted, "Cancelado.")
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
	case "c":
		u.toggleAwake()
		return
	case "a":
		u.toggleEffects()
		return
	case "b":
		u.setEco(!u.eco)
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
		u.ask(r, stop)
	case "K":
		u.ask(r, kill)
	case "r":
		if r.cid == "" {
			u.say(warning, "Reiniciar solo funciona con contenedores Docker.")
			return
		}
		u.ask(r, restart)
	case "l":
		if r.cid == "" {
			u.say(warning, "Los logs solo están disponibles en contenedores Docker.")
			return
		}
		u.logs(r)
	case "o":
		if err := exec.Command("open", url(r)).Run(); err != nil {
			u.say(danger, "No se pudo abrir el navegador: "+err.Error())
		} else {
			u.say(text, "Abierto "+url(r)+" en el navegador.")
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

type action struct{ verb, question, doing, done, tone string }

var (
	stop    = action{"stop", "¿Parar", "Parando", "Parado", warning}
	kill    = action{"kill", "¿Forzar el cierre de", "Forzando el cierre de", "Cierre forzado de", danger}
	restart = action{"restart", "¿Reiniciar", "Reiniciando", "Reiniciado", warning}
)

// ask confirms against the row captured now, whatever the selection does meanwhile.
func (u *ui) ask(r row, a action) {
	if r.engine {
		u.say(warning, "Bloqueado: es el motor de Docker o su VM, y pararlo detendría todos los contenedores.")
		return
	}
	var ports []string
	for _, o := range u.rows {
		if o.owner() == r.owner() {
			ports = append(ports, strconv.Itoa(o.port))
		}
	}
	label := "puerto "
	if len(ports) > 1 {
		label = "puertos "
	}
	u.say(a.tone, a.question+" "+r.app+"? Libera "+label+strings.Join(ports, ", "))
	u.confirm = func() {
		u.busy++
		u.say(muted, a.doing+" "+r.app+"…")
		go func() {
			err := act(r, a.verb)
			u.events <- func() {
				u.busy--
				u.say(text, a.done+" "+r.app+".")
				if err != nil {
					u.say(danger, r.app+": "+err.Error())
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
		u.say(danger, "No se pudieron abrir los logs: "+err.Error())
	}
	fmt.Print(enter)
	u.resize()
}

func (u *ui) showInfo(r row) {
	u.info, u.stats = &r, r.cpu+" cpu, "+r.mem
	if r.cid == "" {
		return
	}
	u.stats = "midiendo…"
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

// line is the plain layout of --list.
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
