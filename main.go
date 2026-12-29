// loca lists the TCP services listening on this machine and lets you act on them.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

const version = "0.4.0"

const help = `loca - servicios locales por puerto

  loca                 panel interactivo
  loca --window, -w    abre una ventana sencilla, para quien no usa la terminal
  loca --shortcut      crea un icono para abrir esa ventana
  loca --list, -l      imprime la tabla y sale
  loca --awake, -c     abre el panel sin dejar dormir al equipo
  loca --no-anim, -a   abre el panel sin efectos
  loca --fantasy, -f   abre el panel en modo fantasía
  loca --map, --cards  abre el panel en el mapa o en las fichas
  loca --default       abre el panel como la primera vez, sin tus preferencias
  loca --version       dice la versión
  loca --eco, -b       abre el panel en modo ahorro: sin efectos ni refresco automático

Teclas: flechas o j/k mover, / filtrar, x parar, K forzar, r reiniciar (docker),
        l logs (docker), o abrir en navegador, i info, q salir
        g ir a la app, c en vela, a efectos, b ahorro de batería, m ratón
        t modo hacker o fantasía, v o 1 2 3 cambiar de vista,
        w abrir la ventana sencilla

Ratón: clic elige, rueda mueve, y cada tecla del pie es un botón.
`

const (
	enter = "\x1b[?1049h\x1b[?25l"
	leave = mouseOff + "\x1b[0m\x1b[?25h\x1b[?1049l"
)

type ui struct {
	rows      []row
	sel       string // key of the selected row, so it survives refreshes
	idx, top  int
	filter    string
	view      int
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
	awake     *vigil // while the machine is kept awake
	tick      *time.Ticker
	scanned   time.Time
	zones     []zone
	settings  string   // file where the choices are kept, if any
	log       *logView // the log being read, if any
	infoTop   int      // first line shown of a service sheet
	infoMore  bool     // the sheet does not fit
	mouseOn   bool
	mx, my    int
	asked     time.Time // when the pending question was shown
	history   map[string][]float64
	scan      *scanner
	events    chan func()
	keys      chan string
}

func main() {
	u := &ui{scan: &scanner{}, events: make(chan func(), 16), keys: make(chan string, 64), tone: muted, mouseOn: true, history: map[string][]float64{},
		fx: effects{on: true, trail: map[string]time.Time{}, born: map[string]time.Time{}}}
	u.settings = settingsFile()
	kept := loadSettings(u.settings)
	useTheme(kept.Fantasy)
	u.view, u.fx.on, u.mouseOn = kept.View, !kept.Still, !kept.NoMouse
	awake, eco := false, kept.Eco
	args := os.Args[1:]
	if len(args) == 0 && insideApp() {
		args = []string{"--window"}
	}
	for _, arg := range args {
		switch arg {
		case "--list", "-l":
			list()
			return
		case "--version":
			fmt.Println("loca", version)
			return
		case "--help", "-h":
			fmt.Print(help)
			return
		case "--window", "-w":
			if err := runWindow(); err != nil {
				fatal(err)
			}
			return
		case "--shortcut":
			at, err := makeShortcut()
			if err != nil {
				fatal(err)
			}
			fmt.Println("Icono creado:", at)
			return
		case "--awake", "-c":
			awake = true
		case "--no-anim", "-a":
			u.fx.on = false
		case "--fantasy", "-f":
			useTheme(true)
		case "--default":
			useTheme(false)
			u.view, u.fx.on, u.mouseOn, eco = viewList, true, true, false
		case "--map":
			u.view = viewMap
		case "--cards":
			u.view = viewCards
		case "--eco", "-b":
			eco = true
		default:
			fmt.Fprint(os.Stderr, help)
			os.Exit(2)
		}
	}
	undo, err := rawTerminal()
	if err != nil {
		fatal(errors.New("necesita una terminal; usa loca --list"))
	}
	defer func() {
		fmt.Print(leave)
		undo()
	}()
	fmt.Print(enter)
	u.tick = time.NewTicker(scanEvery)
	if awake {
		u.toggleAwake()
	}
	defer u.stopAwake()
	if eco {
		u.setEco(true)
	}
	u.mouseMode()
	u.loop()
}

func list() {
	rows, err := (&scanner{}).scan(true)
	if err != nil {
		fatal(err)
	}
	for _, r := range append([]row{{kind: "TIPO"}}, rows...) {
		fmt.Println(strings.TrimRight(line(r, 200), " "))
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "loca:", err)
	os.Exit(1)
}

func (u *ui) resize() {
	if u.w, u.h = terminalSize(); u.w <= 0 || u.h <= 0 {
		u.w, u.h = 80, 24
	}
	u.last = ""
}

func (u *ui) loop() {
	go func() {
		buf := make([]byte, 1024)
		pending := ""
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				u.keys <- "\x03"
				return
			}
			var keys []string
			keys, pending = splitKeys(pending + string(buf[:n]))
			for _, k := range keys {
				u.keys <- k
			}
		}
	}()
	term := make(chan os.Signal, 1)
	signal.Notify(term, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	winch := resized()

	u.resize()
	u.fx.input = time.Now()
	u.refresh(true)
	skip := 0
	for !u.quit {
		u.fx.now = time.Now()
		u.draw()
		var frame <-chan time.Time
		if u.animating() {
			frame = time.After(frameTime)
		} else if u.lively() {
			frame = time.After(ambientTime)
		}
		select {
		case <-frame:
		case k := <-u.keys:
			u.fx.input = time.Now()
			u.key(k)
			if u.eco && time.Since(u.scanned) > ecoStale {
				u.refresh(true)
			}
		case f := <-u.events:
			f()
		case <-u.tick.C:
			// With nobody at the keyboard for a minute, one look out of five is enough.
			if skip++; time.Since(u.fx.input) < time.Minute || skip%5 == 0 {
				u.refresh(false)
			}
		case <-winch:
			u.resize()
		case <-term:
			return
		}
	}
}

// splitKeys separates keys and mouse reports; an unfinished report is returned to join the next read.
func splitKeys(s string) (keys []string, rest string) {
	for s != "" {
		n := 1
		if len(s) >= 3 && s[0] == 0x1b && (s[1] == '[' || s[1] == 'O') {
			n = 3
			for n < len(s) && (s[n-1] < '@' || s[n-1] > '~') {
				n++
			}
			if last := s[n-1]; last < '@' || last > '~' {
				return keys, s
			}
		} else {
			_, n = utf8.DecodeRuneInString(s)
		}
		keys = append(keys, s[:n])
		s = s[n:]
	}
	return keys, ""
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
				u.remember(rows)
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
		return u.ordered(u.rows)
	}
	var out []row
	for _, r := range u.rows {
		text := strings.Join([]string{r.portText(), r.kind, r.app, r.cmd, r.project}, " ")
		if strings.Contains(strings.ToLower(text), strings.ToLower(u.filter)) {
			out = append(out, r)
		}
	}
	return u.ordered(out)
}

// ordered sorts the services as the current view shows them.
func (u *ui) ordered(rows []row) []row {
	if rows = grouped(rows); u.view == viewMap {
		// Only what has a port has a way to draw.
		return byOrigin(slices.DeleteFunc(rows, func(r row) bool { return r.port == 0 }))
	}
	return rows
}

func (u *ui) move(rows []row, d int) {
	if len(rows) == 0 {
		return
	}
	if d != 0 {
		u.fx.picked = time.Now()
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
	if isMouse(k) {
		u.mouse(k)
		return
	}
	if u.confirm != nil {
		f := u.confirm
		u.confirm = nil
		u.say(muted, pick("Cancelado.", "El conjuro se deshace."))
		if k == "s" || k == "y" {
			f()
		}
		return
	}
	if u.log != nil {
		u.logKey(k)
		return
	}
	if u.info != nil {
		switch k {
		case "j", "\x1b[B", "\x1bOB":
			u.infoTop++
			return
		case "k", "\x1b[A", "\x1bOA":
			u.infoTop--
			return
		}
		r := *u.info
		u.info = nil
		if k == "o" || k == "g" {
			u.open(r, k)
		}
		return
	}
	rows := u.visible()
	u.sync(rows)
	switch k {
	case "\x1b[A", "\x1bOA":
		u.vertical(rows, -1)
		return
	case "\x1b[B", "\x1bOB":
		u.vertical(rows, 1)
		return
	case "\x1b[D", "\x1bOD":
		u.move(rows, -1)
		return
	case "\x1b[C", "\x1bOC":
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
		u.vertical(rows, 1)
		return
	case "k":
		u.vertical(rows, -1)
		return
	case "w":
		if err := launchWindow(); err != nil {
			u.say(danger, "No se pudo abrir la ventana: "+err.Error())
		} else {
			u.say(text, pick("Abriendo la ventana sencilla…", "Se abre una ventana al mundo sencillo…"))
		}
		return
	case "v":
		u.setView((u.view + 1) % viewCount)
		u.rememberSettings()
		return
	case "1", "2", "3":
		u.setView(int(k[0] - '1'))
		u.rememberSettings()
		return
	case "/":
		u.filtering = true
		return
	case "a", "b", "c", "m", "t":
		u.modeKey(k)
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
		u.openLogs(r)
	case "o", "g":
		u.open(r, k)
	case "i", "\r", "\n":
		u.showInfo(r)
	}
}

func (u *ui) modeKey(k string) {
	switch k {
	case "a":
		u.toggleEffects()
	case "b":
		u.setEco(!u.eco)
		u.mouseMode()
	case "c":
		u.toggleAwake()
	case "m":
		u.mouseOn = !u.mouseOn
		u.mouseMode()
		if u.mouseOn {
			u.say(text, pick("Ratón listo: clic para elegir, rueda para moverte.", "Varita lista: clic para elegir, rueda para moverte."))
		} else {
			u.say(text, pick("Ratón suelto: ya puedes seleccionar y copiar texto.", "Varita guardada: ya puedes copiar texto."))
		}
	case "t":
		u.toggleTheme()
	}
	u.rememberSettings()
}

// open shows the service in the browser ("o") or brings its app to the front ("g").
func (u *ui) open(r row, k string) {
	if k == "o" && r.port == 0 {
		u.say(warning, r.app+" no usa ningún puerto: no hay web que abrir.")
		return
	}
	name, open := url(r), func() error { return openURL(url(r)) }
	if k == "g" {
		if r.host == "" {
			u.say(warning, r.app+" no tiene ninguna app que abrir.")
			return
		}
		name, open = appName(r.host), func() error { return openApp(r.host) }
	}
	u.busy++
	u.say(muted, "Abriendo "+name+"…")
	go func() {
		err := open()
		u.events <- func() {
			u.busy--
			u.say(text, "Abierto "+name+".")
			if err != nil {
				u.say(danger, "No se pudo abrir "+name+": "+err.Error())
			}
		}
	}()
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
func (u *ui) ask(r row, a action) {
	if r.engine {
		u.say(warning, "Bloqueado: es el motor de Docker o su VM, y pararlo detendría todos los contenedores.")
		return
	}
	var ports []string
	for _, o := range u.rows {
		if o.owner() == r.owner() {
			if o.port != 0 {
				ports = append(ports, strconv.Itoa(o.port))
			}
		}
	}
	label := pick("puerto ", "la puerta ")
	if len(ports) > 1 {
		label = pick("puertos ", "las puertas ")
	}
	effect := a.effect + " " + label + strings.Join(ports, ", ")
	switch {
	case r.open && a.verb == "stop":
		effect = "Se cerrará; si hay algo sin guardar, debería preguntarte"
	case r.open:
		effect = "Se perderá lo que no hayas guardado"
	case len(ports) == 0 && a.verb == "restart":
		effect = "Se reiniciará"
	case len(ports) == 0:
		effect = "Se parará"
	}
	u.say(a.tone, a.question+" "+r.app+"? "+effect)
	u.asked = time.Now()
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
				if u.log != nil && u.log.row.cid == r.cid && err == nil && a.verb == "restart" {
					u.follow()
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
		return errDenied
	}
	// The pid may have been reused since the last scan.
	if started(r.pid) != r.start {
		return errors.New("el proceso ya no existe")
	}
	ask := func() error { return terminate(r.pid, force) }
	if r.open && !force {
		ask = func() error { return closeApp(r.pid) }
	}
	if err := ask(); err != nil {
		return err
	}
	for i := 0; i < 30; i++ {
		time.Sleep(100 * time.Millisecond)
		if started(r.pid) != r.start {
			return nil
		}
	}
	if r.open && !force {
		return errors.New("sigue abierta; mira si te pregunta algo, o usa K para forzar")
	}
	return errors.New("sigue vivo tras 3 s; usa K para forzar")
}

func (u *ui) showInfo(r row) {
	u.infoTop, u.info, u.stats = 0, &r, r.cpu+" de CPU, "+r.mem
	if r.cid == "" {
		return
	}
	u.stats = "midiendo…"
	go func() {
		out, err := run(10*time.Second, "docker", "stats", "--no-stream", "--format", "{{.CPUPerc}} de CPU, {{.MemUsage}}", r.cid)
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
	port, pid := r.portText(), strconv.Itoa(r.pid)
	if r.kind == "TIPO" {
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
