package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// The window is for people who have never seen a terminal: a small page served only to itself.

//go:embed window/index.html window/app.css window/app.js
var windowFiles embed.FS

// thing is a service in plain words. Several ports of the same program are one thing.
type thing struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	What   string `json:"what"`
	State  string `json:"state"`
	Shared bool   `json:"shared"` // other computers may reach it
	Area   string `json:"area"`   // "mine", "app" or "system"
	Front  bool   `json:"front"`  // it can be brought to the front
	Stop   bool   `json:"stop"`   // it may be switched off from here
	Off    bool   `json:"off"`    // switched off from here, and can come back
	URL    string `json:"url"`
	Tech   string `json:"tech"`
	Box    bool   `json:"box"` // a container: it can be restarted and has a log
	Art    string `json:"art"`
	row    row
}

type window struct {
	addr, ticket, token string

	mu       sync.Mutex
	things   map[string]thing
	off      map[string]thing // containers stopped from the window
	state    []byte           // last message for the page
	changed  chan struct{}    // closed when state changes
	viewers  int
	seen     bool
	asked    chan struct{} // closed when a browser asks for the page
	once     sync.Once
	left     time.Time // when the last viewer went away
	awake    *vigil
	presence string  // what the person should know about being seen as active
	hidden   bool    // nobody is looking: look less often
	shown    []thing // last list sent
	docker   error
	again    chan struct{} // asks for a scan now
}

func secret() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func newWindow() *window {
	return &window{ticket: secret(), token: secret(), things: map[string]thing{}, off: map[string]thing{},
		changed: make(chan struct{}), asked: make(chan struct{}), left: time.Now(), again: make(chan struct{}, 1)}
}

var kinds = []struct {
	re   *regexp.Regexp
	what string
	web  bool
}{
	{regexp.MustCompile(`postgres|mysql|mariadb|mongo|mssql|oracle|cassandra|clickhouse|\bdb\b`), "Base de datos: guarda información para otros programas", false},
	{regexp.MustCompile(`redis|valkey|memcached|cache`), "Memoria rápida que usan otros programas", false},
	{regexp.MustCompile(`mailpit|mailhog|smtp`), "Buzón de correo de pruebas", true},
	{regexp.MustCompile(`kafka|rabbitmq|nats|mosquitto`), "Reparte mensajes entre programas", false},
	{regexp.MustCompile(`\b(vite|next|next-server|nuxt|astro|webpack|storybook|angular|react-scripts|gatsby|remix)\b`), "Página web en construcción", true},
	{regexp.MustCompile(`nginx|caddy|apache|httpd|traefik|http\.server`), "Página web", true},
	{regexp.MustCompile(`uvicorn|gunicorn|flask|django|rails|puma|spring|express|fastapi`), "Servidor de una aplicación", true},
	{regexp.MustCompile(`\bclaude\b|ollama|copilot`), "Asistente de inteligencia artificial", false},
}

// describe says what a service is to somebody who does not know what a port is.
func describe(r row) (what string, web bool) {
	if group(r) == 1 {
		return "Conexión con otro ordenador", false
	}
	about := strings.ToLower(r.kind + " " + r.app + " " + r.cmd)
	if r.open {
		return "Aplicación abierta", false
	}
	if group(r) != 4 {
		for _, k := range kinds {
			if k.re.MatchString(about) {
				return k.what, k.web
			}
		}
	}
	switch group(r) {
	case 0:
		return "Programa dentro de Docker", true
	case 4:
		if r.kind == "app" {
			return "Parte de una aplicación", false
		}
		return "Parte del sistema", false
	}
	return "Programa en marcha", true
}

var order = map[string]int{"mine": 0, "app": 1, "system": 2}

func area(r row) string {
	switch group(r) {
	case 3:
		return "app"
	case 4:
		return "system"
	}
	return "mine"
}

func plain(rows []row) []thing {
	var list []thing
	at := map[string]int{}
	apps := map[string]bool{}
	for _, r := range rows {
		if r.open {
			apps[r.host] = true
		}
	}
	for _, r := range rows {
		if !r.open && r.kind == "app" && apps[r.host] {
			continue // a helper of an application that is already there
		}
		if r.engine || r.pid == os.Getpid() {
			continue // Docker carries what is already listed, and loca is this very window
		}
		id := r.owner()
		if r.pid == 0 && r.cid == "" {
			id = "?" + strconv.Itoa(r.port)
		}
		if i, ok := at[id]; ok {
			if r.port != 0 {
				list[i].Tech += ", " + strconv.Itoa(r.port)
			}
			list[i].Shared = list[i].Shared || exposed(r)
			continue
		}
		at[id] = len(list)
		what, web := describe(r)
		t := thing{ID: id, Name: r.app, What: what, Shared: exposed(r), Area: area(r), Front: r.open && r.host != "",
			Art: fmt.Sprintf("%d-%d", group(r), seed(r.app)%len(coats[group(r)])), Box: r.cid != "", row: r}
		t.Stop = t.Area != "system" && (r.cid != "" || r.pid > 1 && r.start != "")
		if web && t.Area == "mine" && r.port != 0 {
			t.URL = url(r)
		}
		if strings.Contains(r.status, "(unhealthy)") {
			t.State = "Parece que tiene problemas"
		}
		t.Tech = strings.TrimSpace(r.kind + " " + routeText(r))
		if r.pid != 0 {
			t.Tech += ", PID " + strconv.Itoa(r.pid)
		}
		if r.port != 0 {
			t.Tech += ", puerto " + strconv.Itoa(r.port)
		}
		list = append(list, t)
	}
	sort.SliceStable(list, func(i, j int) bool { return order[list[i].Area] < order[list[j].Area] })
	return list
}

// publish tells the page what there is. Nothing is sent while nothing changes.
func (w *window) publish(rows []row, dockerErr error) {
	list := plain(rows)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.things = map[string]thing{}
	for _, t := range list {
		w.things[t.ID] = t
		delete(w.off, t.ID)
	}
	for _, t := range w.off {
		list = append(list, t)
	}
	sort.SliceStable(list[len(list)-len(w.off):], func(i, j int) bool {
		tail := list[len(list)-len(w.off):]
		return tail[i].Name < tail[j].Name
	})
	w.send(list, dockerErr)
}

func (w *window) send(list []thing, dockerErr error) {
	if list == nil {
		list = []thing{}
	}
	w.shown, w.docker = list, dockerErr
	b, _ := json.Marshal(map[string]any{"things": list, "awake": w.awake != nil, "presence": w.presence, "machine": theMachine(), "docker": dockerErr == nil})
	if string(b) != string(w.state) {
		w.state = b
		close(w.changed)
		w.changed = make(chan struct{})
	}
}

func (w *window) watch(ctx context.Context) {
	s := &scanner{}
	for force := true; ; {
		if rows, err := s.scan(force); err == nil {
			w.publish(rows, s.dockerErr)
		}
		force = false
		select {
		case <-ctx.Done():
			return
		case <-w.again:
			force = true
		case <-time.After(w.pace()):
		}
	}
}

func (w *window) pace() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.hidden {
		return 30 * time.Second
	}
	return scanEvery
}

func (w *window) rescan() {
	select {
	case w.again <- struct{}{}:
	default:
	}
}

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// handler serves the page. Any web the person visits can send requests to this port, so everything
// but the empty page needs a token that only the window has, and names other than ours are refused.
func (w *window) handler() http.Handler {
	mux := http.NewServeMux()
	file := func(name, kind string) http.HandlerFunc {
		return func(rw http.ResponseWriter, _ *http.Request) {
			b, _ := windowFiles.ReadFile("window/" + name)
			rw.Header().Set("Content-Type", kind+"; charset=utf-8")
			rw.Write(b)
		}
	}
	page := file("index.html", "text/html")
	mux.HandleFunc("GET /{$}", func(rw http.ResponseWriter, r *http.Request) {
		w.once.Do(func() { close(w.asked) })
		page(rw, r)
	})
	mux.HandleFunc("GET /app.css", file("app.css", "text/css"))
	mux.HandleFunc("GET /app.js", file("app.js", "text/javascript"))
	mux.HandleFunc("GET /art/{name}", serveArt)
	// The ticket travels in the command line of the browser, where others may see it: it works once.
	mux.HandleFunc("POST /enter", func(rw http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		ok := w.ticket != "" && same(r.Header.Get("X-Loca"), w.ticket)
		if ok {
			w.ticket = ""
		}
		w.mu.Unlock()
		if !ok {
			http.Error(rw, "", http.StatusForbidden)
			return
		}
		rw.Write([]byte(w.token))
	})
	mux.HandleFunc("GET /live", w.guarded(w.live))
	mux.HandleFunc("POST /do/{verb}", w.guarded(w.do))
	mux.HandleFunc("GET /logs", w.guarded(w.logs))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); r.Host != w.addr || origin != "" && origin != "http://"+w.addr {
			http.Error(rw, "", http.StatusForbidden)
			return
		}
		h := rw.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		mux.ServeHTTP(rw, r)
	})
}

func (w *window) guarded(next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		if !same(r.Header.Get("X-Loca"), w.token) {
			http.Error(rw, "", http.StatusForbidden)
			return
		}
		next(rw, r)
	}
}

// live keeps the page up to date, one JSON per line, until the window closes.
func (w *window) live(rw http.ResponseWriter, r *http.Request) {
	w.mu.Lock()
	w.viewers++
	w.seen = true
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		w.viewers--
		w.left = time.Now()
		w.mu.Unlock()
	}()
	flush, _ := rw.(http.Flusher)
	rw.Header().Set("Content-Type", "application/x-ndjson")
	for {
		w.mu.Lock()
		state, changed := w.state, w.changed
		w.mu.Unlock()
		if state != nil {
			if _, err := rw.Write(append(state, '\n')); err != nil {
				return
			}
		}
		flush.Flush()
		select {
		case <-changed:
		case <-r.Context().Done():
			return
		}
	}
}

var errProtected = errors.New("Esto no se puede apagar desde aquí.")

func (w *window) do(rw http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	w.mu.Lock()
	t, running := w.things[id]
	stopped, wasOff := w.off[id]
	w.mu.Unlock()
	var err error
	switch verb := r.PathValue("verb"); {
	case verb == "hide" || verb == "show":
		w.mu.Lock()
		w.hidden = verb == "hide"
		w.mu.Unlock()
		if verb == "hide" {
			return
		}
	case verb == "restart" && running && t.row.cid != "":
		err = act(t.row, verb)
	case verb == "awake":
		err = w.toggleAwake()
	case verb == "start" && wasOff:
		if _, err = run(60*time.Second, "docker", "start", stopped.row.cid); err == nil {
			w.mu.Lock()
			delete(w.off, id)
			w.mu.Unlock()
		}
	case (verb == "stop" || verb == "kill") && running:
		if !t.Stop {
			err = errProtected
			break
		}
		if err = act(t.row, verb); err == nil && t.row.cid != "" {
			t.Off, t.URL, t.State = true, "", ""
			w.mu.Lock()
			w.off[id] = t
			w.mu.Unlock()
		}
	case verb == "front" && running && t.Front:
		err = openApp(t.row.host)
	case verb == "open" && running && t.URL != "":
		err = openURL(t.URL)
	default:
		http.Error(rw, "Ya no está en marcha.", http.StatusNotFound)
		return
	}
	w.rescan()
	if err != nil {
		http.Error(rw, err.Error(), http.StatusConflict)
	}
}

// logs streams the log of a container as plain text until the page stops reading.
func (w *window) logs(rw http.ResponseWriter, r *http.Request) {
	w.mu.Lock()
	t, ok := w.things[r.URL.Query().Get("id")]
	w.mu.Unlock()
	if !ok || t.row.cid == "" {
		http.NotFound(rw, r)
		return
	}
	flush, _ := rw.(http.Flusher)
	rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
	flush.Flush()
	followLogs(r.Context(), t.row.cid, time.Time{}, func(lines []string) {
		rw.Write([]byte(strings.Join(lines, "\n") + "\n"))
		flush.Flush()
	})
}

func (w *window) toggleAwake() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.awake != nil {
		w.awake.end()
		w.awake, w.presence = nil, ""
		return nil
	}
	v, err := keepAwake()
	if err != nil {
		return err
	}
	w.awake = v
	go func() {
		for {
			select {
			case ok := <-v.present:
				w.mu.Lock()
				if w.awake == v {
					w.presence = "Teams te verá disponible."
					if !ok {
						w.presence = "Teams puede verte ausente. " + presenceHint(true)
					}
					w.send(w.shown, w.docker)
				}
				w.mu.Unlock()
			case <-v.done:
				w.mu.Lock()
				if w.awake == v {
					v.end()
					w.awake, w.presence = nil, ""
				}
				w.mu.Unlock()
				w.rescan()
				return
			case <-v.over:
				return
			}
		}
	}()
	return nil
}

// abandoned tells whether nobody is looking any more. The grace lets the page reload or the machine wake up.
func (w *window) abandoned() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	grace := 20 * time.Second
	if !w.seen {
		grace = 90 * time.Second // the browser may be slow to start
	}
	return w.viewers == 0 && time.Since(w.left) > grace
}

// runWindow opens the window and returns when it is closed.
func runWindow() error {
	widenPath()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	w := newWindow()
	w.addr = l.Addr().String()
	srv := &http.Server{Handler: w.handler(), ReadHeaderTimeout: 5 * time.Second}
	go srv.Serve(l)
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go w.watch(ctx)
	defer func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.awake != nil {
			w.awake.end()
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	closed, shut, err := openWindow("http://"+w.addr+"/#"+w.ticket, w.asked)
	if err != nil {
		return err
	}
	defer shut()
	for {
		select {
		case <-closed:
			return nil
		case <-stop:
			return nil
		case <-time.After(2 * time.Second):
			if w.abandoned() {
				return nil
			}
		}
	}
}

// opens starts a browser and tells whether it asked for the page. Being alive is not enough: one
// without its sandbox can hang there with nothing to show, and another should be tried.
func opens(c *exec.Cmd, asked <-chan struct{}) bool {
	if c.Start() != nil {
		return false
	}
	ended := make(chan error, 1)
	go func() { ended <- c.Wait() }()
	limit := time.After(10 * time.Second)
	for {
		select {
		case <-asked:
			return true
		case err := <-ended:
			if err != nil {
				return false
			}
			ended = nil // it handed the page over to the one already open
		case <-limit:
			c.Process.Kill()
			return false
		}
	}
}

// launchWindow opens the window from the panel, as a program of its own.
func launchWindow() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(exe, "--window")
	detach(c)
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait()
	return nil
}
