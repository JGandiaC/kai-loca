package main

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

func paint(fg, back, s string) string { return "\x1b[0;" + fg + ";" + back + "m" + s }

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

func width(s string) int { return len([]rune(s)) }

// span is a styled run of text; spans are cut as text first, so an escape is never split.
type span struct{ fg, s string }

func spans(w int, back string, parts ...span) string {
	var b strings.Builder
	for _, p := range parts {
		n := min(w, width(p.s))
		if n > 0 {
			b.WriteString(paint(p.fg, back, fit(p.s, n)))
			w -= n
		}
	}
	return b.String() + paint(text, back, strings.Repeat(" ", max(0, w)))
}

func group(r row) int {
	switch {
	case r.cid != "":
		return 0
	case r.open && !r.engine:
		return 3
	case r.engine || r.kind == "app" || r.kind == "sistema" || r.kind == "?":
		return 4
	case r.via != "":
		return 1
	}
	return 2
}

func grouped(rows []row) []row {
	out := append([]row(nil), rows...)
	sort.SliceStable(out, func(i, j int) bool { return group(out[i]) < group(out[j]) })
	return out
}

// exposed reports whether anything beyond this machine could reach the port.
func exposed(r row) bool {
	if r.port == 0 {
		return false
	}
	for _, b := range strings.Split(r.bind, ",") {
		if !strings.HasPrefix(b, "127.") && b != "::1" {
			return true
		}
	}
	return false
}

var imageID = regexp.MustCompile(`^(sha256:)?[0-9a-f]{12,}$`)

// detail is the short text that tells two similar rows apart.
func detail(r row) string {
	if r.cid != "" {
		if imageID.MatchString(r.cmd) {
			return r.status
		}
		return r.cmd + "  " + r.status
	}
	if _, bin, ok := strings.Cut(r.cmd, "/Contents/MacOS/"); ok && r.kind == "app" {
		if i := strings.LastIndex(bin, "/Contents/MacOS/"); i >= 0 {
			bin = bin[i+len("/Contents/MacOS/"):]
		}
		bin, _, _ = strings.Cut(bin, " --")
		return bin
	}
	exe, args, _ := strings.Cut(r.cmd, " ")
	if r.kind == "sistema" || args == "" {
		return ""
	}
	if strings.HasPrefix(exe, "/") {
		return args
	}
	return path.Base(exe) + " " + args
}

// column is one field of the table; the ones that do not fit are left out.
type column struct {
	title string
	width int
	value func(r row) string
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func scope(r row) string {
	if r.port == 0 {
		return "-"
	}
	if exposed(r) {
		return pick("red", "suelta")
	}
	return pick("local", "en casa")
}

func routeText(r row) string {
	switch {
	case r.via == "":
		return ""
	case r.target == "":
		return pick("→ remoto", "→ niebla")
	}
	return "→ " + r.target
}

const portWidth = 8

// wide tells whether the panel of the selected service fits beside the table.
func (u *ui) wide() bool { return u.w >= 100 }

func columnsFor(rows []row, w int, panel bool) []column {
	app, route := 12, 0
	for _, r := range rows {
		app = max(app, width(r.app))
		route = max(route, width(routeText(r)))
	}
	cols := []column{
		{pick("SERVICIO", "CRIATURA"), 0, func(r row) string { return r.app }},
		{"ALCANCE", 9, scope},
	}
	extra := []column{
		{pick("DESTINO", "SENDA"), min(route, 24) + 2, routeText},
		{pick("TIPO", "LINAJE"), 13, func(r row) string { return r.kind }},
	}
	if panel {
		extra = append(extra, column{pick("CPU", "FURIA"), 8, func(r row) string { return dash(r.cpu) }},
			column{pick("MEMORIA", "PESO"), 9, func(r row) string { return dash(r.mem) }})
	} else {
		extra = append(extra, column{pick("PID", "MARCA"), 8, func(r row) string {
			if r.pid == 0 {
				return "-"
			}
			return strconv.Itoa(r.pid)
		}})
	}
	left := w - portWidth - cols[1].width
	cols[0].width = max(1, min(min(app, 32)+2, left))
	left -= cols[0].width
	for i, c := range extra {
		if i == 0 && route == 0 {
			continue
		}
		if c.width > left {
			break
		}
		cols, left = append(cols, c), left-c.width
	}
	if !panel && left >= 16 {
		cols = append(cols, column{pick("DETALLE", "SEÑAS"), left, detail})
	}
	return cols
}

func cell(s string, n int) string {
	if n < 2 {
		return fit(s, n)
	}
	return fit(s, n-1) + " "
}

func titles(cols []column, w int) string {
	parts := []span{{muted, fmt.Sprintf(" %-7s", pick(" PORT", "PUERTA"))}}
	for _, c := range cols {
		parts = append(parts, span{muted, cell(c.title, c.width)})
	}
	return spans(w, bg, parts...)
}

func (u *ui) rowLine(cols []column, r row, w int, selected, hovered bool) string {
	name, rest, back := strong, muted, u.glow(r.key())
	if group(r) == 4 {
		name = text
	}
	if hovered {
		name, rest = strong, text
	}
	if selected {
		name, rest, back = strong, strong, bgSel
	}
	parts := []span{{name, fmt.Sprintf(" %5s  ", r.portText())}}
	for i, c := range cols {
		fg := rest
		switch {
		case i == 0:
			fg = name
		case i == 1 && exposed(r):
			fg = warning
		case i == 2 && r.via != "" && !selected:
			fg = text
		}
		parts = append(parts, span{fg, cell(c.value(r), c.width)})
	}
	return spans(w, back, parts...)
}

func (u *ui) header(shown int) string {
	containers, open, forwards := map[string]bool{}, 0, 0
	ports, apps := 0, 0
	for _, r := range u.rows {
		if r.port != 0 {
			ports++
		}
		if group(r) == 3 {
			apps++
		}
		if r.cid != "" {
			containers[r.cid] = true
		}
		if exposed(r) {
			open++
		}
		if r.via != "" {
			forwards++
		}
	}
	parts := []span{}
	if u.filtering || u.filter != "" {
		cursor := ""
		if u.filtering {
			cursor = "█"
		}
		parts = append(parts, span{muted, pick("  Filtro: ", "  Rastro: ")}, span{strong, u.filter + cursor},
			span{muted, fmt.Sprintf("  %d de %d", shown, len(u.rows))})
	} else if !u.loading() {
		parts = append(parts, span{text, "  " + count(ports, pick("puerto", "puerta"), pick("puertos", "puertas"))},
			span{muted, "   " + count(apps, pick("app", "búho"), pick("apps", "búhos"))},
			span{muted, "   " + count(len(containers), pick("contenedor", "tortuga"), pick("contenedores", "tortugas"))})
		if forwards > 0 {
			parts = append(parts, span{muted, "   " + count(forwards, pick("reenvío", "senda"), pick("reenvíos", "sendas"))})
		}
		if u.w < 120 { // leave room for the mode switches
			parts = parts[:2]
		}
		if open > 0 {
			parts = append(parts, span{warning, fmt.Sprintf("   %d %s", open, pick("en red", "sueltas"))})
		}
	}
	if u.dockerErr != nil {
		parts = append(parts, span{danger, "   Docker no responde"})
	}
	used := 6
	for _, p := range parts {
		used += width(p.s)
	}
	modes, n := u.modes(u.w - used - 1)
	return badge + fit(" loca ", min(6, u.w)) + spans(u.w-6-n, bg, parts...) + modes
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func (u *ui) loading() bool { return u.rows == nil && u.scanning }

type hint struct{ key, name, send string }

// hints offers only the actions that work on the selected row. Each one is also a button.
func (u *ui) hints(rows []row) string {
	var keys []hint
	add := func(key, name string) { keys = append(keys, hint{key, name, key}) }
	switch {
	case u.confirm != nil:
		keys = []hint{{"s", "confirmar", "s"}, {"otra tecla", "cancelar", "n"}}
	case u.log != nil:
		add("r", pick("reiniciar", "renacer"))
		add("k", "subir")
		add("j", "bajar")
		if u.log.up > 0 {
			add("G", "al final")
		}
		keys = append(keys, hint{"q", "volver", "q"})
	case u.info != nil:
		if u.info.port != 0 {
			add("o", pick("web", "portal"))
		}
		if u.info.host != "" {
			add("g", pick("app", "amo"))
		}
		if u.infoMore {
			add("j", "bajar")
			add("k", "subir")
		}
		keys = append(keys, hint{"otra tecla", "volver", " "})
	case u.filtering:
		keys = []hint{{"Intro", "aplicar", "\r"}, {"Esc", "limpiar", "\x1b"}}
	default:
		if len(rows) > 0 {
			r := rows[u.idx]
			if !r.engine {
				add("x", pick("parar", "desterrar"))
				add("K", pick("forzar", "fulminar"))
			}
			if r.cid != "" {
				add("r", pick("reiniciar", "renacer"))
				add("l", pick("logs", "susurros"))
			}
			if r.port != 0 {
				add("o", pick("web", "portal"))
			}
			if r.host != "" {
				add("g", pick("app", "amo"))
			}
			add("i", pick("info", "leyenda"))
		}
		add("/", pick("filtrar", "rastrear"))
		add("q", "salir")
	}
	size := func() (n int) {
		for _, k := range keys {
			n += width(k.key) + width(k.name) + 3
		}
		return n
	}
	for _, drop := range []string{"/", "K", "i", "g", "l", "r", "o", "x"} { // q, the way out, stays
		if size() <= u.w {
			break
		}
		for i, k := range keys {
			if k.key == drop && len(keys) > 1 {
				keys = append(keys[:i:i], keys[i+1:]...)
				break
			}
		}
	}
	out, x := "", 0
	for _, k := range keys {
		w := width(k.key) + width(k.name) + 3
		if x+w > u.w {
			break
		}
		fg, back := muted, bg
		if u.hover(x, u.h-1, w) {
			fg, back = strong, bgSel
		}
		u.zone(x, u.h-1, w, k.send, "")
		out += paint(keyTone, back, " "+k.key) + paint(fg, back, " "+k.name+" ")
		x += w
	}
	return out + spans(u.w-x, bg)
}

// panelLine is a line of the service panel; with a key, it is also a button.
type panelLine struct {
	raw   string // already painted, rawW columns wide, before the parts
	rawW  int
	parts []span
	key   string
}

// startedAt shortens the date ps gives.
func startedAt(s string) string {
	t, err := time.ParseInLocation(startLayout, s, time.Local)
	if err != nil {
		return s
	}
	if t.Format("20060102") == time.Now().Format("20060102") {
		return "hoy a las " + t.Format("15:04")
	}
	return t.Format("02/01/2006 a las 15:04")
}

// route draws the way a connection takes, from the address on this Mac to whoever answers.
func (u *ui) route(r row) []panelLine {
	if r.port == 0 {
		what := pick("No usa ningún puerto.", "No guarda ninguna puerta.")
		if r.cid != "" {
			what = pick("Sin puertos publicados: solo lo alcanzan otros contenedores.", "Sin puertas: solo la visitan otras tortugas.")
		}
		return []panelLine{{parts: []span{{text, what}}}}
	}
	from, who := strings.ReplaceAll(r.bind, ",", ", ")+":"+strconv.Itoa(r.port), pick("solo "+thisMachine(), "solo en este reino")
	fromTone, whoTone := strong, muted
	if exposed(r) {
		fromTone, whoTone, who = warning, warning, pick("abierto a la red", "suelta: abierta a la red")
	}
	how, to := pick("directo, sin reenvío", "sin senda, responde ella misma"), r.kind+", pid "+strconv.Itoa(r.pid)
	switch {
	case r.cid != "":
		how, to = pick("reenvío de Docker", "bajo el caparazón de Docker"), r.app+":"+r.target
	case r.via != "" && r.target == "":
		how, to = pick("reenvío por ", "senda abierta por ")+r.via, pick("destino no visible", "se pierde en la niebla")
	case r.via != "":
		how, to = pick("reenvío por ", "senda abierta por ")+r.via, r.target
	}
	if r.via != "" && r.cid == "" && !strings.HasPrefix(r.target, r.app) {
		how += " vía " + r.app
	}
	// The light runs down the wire once each time a service is picked.
	lit := 4
	if since := u.fx.now.Sub(u.fx.picked); u.animated() && since < routeTime {
		lit = int(4 * since / routeTime)
	}
	wire := func(step int) string {
		if lit == step {
			return strong
		}
		if r.via != "" {
			return text
		}
		return rule
	}
	toTone := strong
	if lit < 3 {
		toTone = muted
	}
	bar := "│"
	if r.via != "" {
		bar = "┃"
	}
	return []panelLine{
		{parts: []span{{fromTone, from}}},
		{parts: []span{{wire(0), "  " + bar + "  "}, {whoTone, who}}},
		{parts: []span{{wire(1), "  " + bar + "  "}, {text, how}}},
		{parts: []span{{wire(2), "  ▼"}}},
		{parts: []span{{toTone, to}}},
	}
}

// trace plots the CPU readings of a process on two lines.
func (u *ui) trace(r row, w int) []panelLine {
	h := u.history[r.key()]
	if len(h) < 2 || u.eco {
		return nil
	}
	h = h[max(0, len(h)-w):]
	if slices.Max(h) == 0 {
		return nil
	}
	top := 5.0 // below 5 % it stays flat, so noise does not look like load
	for _, v := range h {
		top = max(top, v)
	}
	var upper, lower strings.Builder
	for _, v := range h {
		n := int(v / top * 16)
		upper.WriteRune([]rune(" ▁▂▃▄▅▆▇█")[max(0, n-8)])
		lower.WriteRune([]rune("▁▁▂▃▄▅▆▇█")[min(8, n)])
	}
	return []panelLine{{parts: []span{{text, upper.String()}}}, {parts: []span{{text, lower.String()}}}}
}

func (u *ui) panel(r row, w int) []panelLine {
	inner := w - 2
	section := func(name string) []panelLine {
		return []panelLine{{}, {parts: []span{{heading, name + " "}, {rule, strings.Repeat("─", max(0, inner-width(name)-1))}}}}
	}
	about := r.kind
	if r.project != "" {
		about += ", proyecto " + r.project
	}
	out := []panelLine{{parts: []span{{strong, r.app}}}, {parts: []span{{muted, about}}}}
	if fantasy && w >= sceneW+16 {
		pic := paint18(group(r), seed(r.app), u.moment(), u.blinking())
		beside := [sceneH][]span{{}, {{strong, "  " + r.app}}, {{muted, "  " + about}}, {{heading, "  " + species(group(r))}},
			{{heading, "  Puerta " + r.portText()}}}
		if r.cid == "" && r.cpu != "" {
			beside[5] = []span{{warning, "  " + fury(r)}, {muted, " furia"}}
			beside[6] = []span{{keyTone, "  " + weight(r)}, {muted, " peso"}}
		} else if h := health(r); h != "" {
			beside[5] = []span{{text, "  Está " + h}}
		}
		out = nil
		for n, parts := range beside {
			out = append(out, panelLine{raw: pic.line(n), rawW: sceneW, parts: parts})
		}
	}
	out = append(append(out, section(pick("Recorrido", "Senda"))...), u.route(r)...)

	if r.port != 0 || r.host != "" {
		out = append(out, section(pick("Abrir", "Umbrales"))...)
	}
	if r.port != 0 {
		out = append(out, panelLine{parts: []span{{keyTone, "o  "}, {text, url(r)}}, key: "o"})
	}
	if r.host != "" {
		out = append(out, panelLine{parts: []span{{keyTone, "g  "}, {text, appName(r.host)}}, key: "g"})
	}

	spent := r.cpu + " de CPU, " + r.mem
	if r.cid != "" {
		spent = "pulsa i para medirlo"
	}
	if u.info != nil {
		spent = u.stats
	}
	out = append(out, section(pick("Consumo", "Vigor"))...)
	out = append(append(out, panelLine{parts: []span{{text, spent}}}), u.trace(r, inner)...)

	fields := [][2]string{{"PID", strconv.Itoa(r.pid)}, {pick("Inicio", "Despertó"), startedAt(r.start)}, {pick("Carpeta", "Cubil"), clean(tilde(r.cwd))}, {pick("Comando", "Conjuro"), r.cmd}}
	if r.cid != "" {
		fields = [][2]string{{"Estado", r.status}, {"Imagen", r.cmd}, {"ID", r.cid}}
	}
	out = append(out, section(pick("Ficha", "Leyenda"))...)
	for _, f := range fields {
		v, label := []rune(f[1]), f[0]
		for len(v) > 0 {
			n := min(max(1, inner-10), len(v))
			out = append(out, panelLine{parts: []span{{muted, fit(label, 10)}, {text, string(v[:n])}}})
			v, label = v[n:], ""
		}
	}
	return out
}

func tilde(p string) string {
	if home := homeDir(); home != "" && (p == home || strings.HasPrefix(p, home+"/")) {
		return "~" + p[len(home):]
	}
	return p
}

// drawPanel renders up to h lines of the panel, with its top left corner at x, y.
func (u *ui) drawPanel(r row, x, y, w, h int) []string {
	lines := u.panel(r, w)
	if len(lines) > h {
		lines = slices.DeleteFunc(lines, func(l panelLine) bool { return len(l.parts) == 0 && l.raw == "" })
	}
	if u.info != nil {
		u.infoTop = max(0, min(u.infoTop, len(lines)-h))
		u.infoMore = len(lines) > h
		lines = lines[u.infoTop:]
	}
	var out []string
	for i, l := range lines {
		if i == h {
			break
		}
		back := bgPanel
		if l.key != "" {
			u.zone(x, y+i, w, l.key, "")
			if u.hover(x, y+i, w) {
				back = bgSel
			}
		}
		out = append(out, paint(text, back, " ")+l.raw+spans(w-1-l.rawW, back, l.parts...))
	}
	return out
}

// tableItem is a line of the table: a service (idx), a group title or a gap.
type tableItem struct {
	idx   int
	title string
}

func tableItems(rows []row, idx int) (items []tableItem, selected int) {
	sizes := map[int]int{}
	for _, r := range rows {
		sizes[group(r)]++
	}
	for i, r := range rows {
		if i == 0 || group(r) != group(rows[i-1]) {
			if i > 0 {
				items = append(items, tableItem{-1, ""})
			}
			items = append(items, tableItem{-1, fmt.Sprintf(" %s %d ", groupName(group(r)), sizes[group(r)])})
		}
		if i == idx {
			selected = len(items)
		}
		items = append(items, tableItem{i, ""})
	}
	return items, selected
}

func (u *ui) table(rows []row, y, w, h int) []string {
	cols := columnsFor(rows, w, u.wide())
	out := []string{titles(cols, w)}
	h = max(1, h-1)
	items, sel := tableItems(rows, u.idx)
	if u.idx == 0 {
		sel = 0 // keep the first group title in view
	}
	u.top = max(0, min(u.top, len(items)-h))
	if sel < u.top {
		u.top = sel
	} else if sel >= u.top+h {
		u.top = sel - h + 1
	}
	var lines []string
	for i, it := range items[u.top:min(len(items), u.top+h)] {
		switch at := y + 1 + i; {
		case it.idx >= 0:
			r := rows[it.idx]
			u.zone(0, at, w, "", r.key())
			lines = append(lines, u.rowLine(cols, r, w, it.idx == u.idx, u.hover(0, at, w)))
		default:
			lines = append(lines, spans(w, bg, span{heading, it.title}, span{rule, strings.Repeat("─", max(0, w-width(it.title)-1)*min(1, len(it.title)))}))
		}
	}
	return append(out, u.beam(lines, w)...)
}

// overflows tells whether part of the view is out of sight.
func (u *ui) overflows(rows []row, h int) bool {
	switch u.view {
	case viewMap:
		return len(rows)+2 > h
	case viewCards:
		_, _, total := u.cards(rows, u.mainWidth())
		return total > h
	}
	items, _ := tableItems(rows, u.idx)
	return len(items) > h-1
}

func (u *ui) frame() []string {
	u.zones = u.zones[:0]
	rows := u.visible()
	u.sync(rows)
	out := []string{u.header(len(rows)), u.tabs()}
	if u.h >= 28 {
		out = append(out, "")
	}
	y := len(out)
	space := max(2, u.h-y-3) // between the tabs and the status line
	draw := map[int]func([]row, int, int, int) []string{viewList: u.table, viewMap: u.routes, viewCards: u.grid}[u.view]
	position := ""
	switch {
	case u.log != nil:
		out = append(out, u.logLines(space)...)
	case u.info != nil:
		out = append(out, u.drawPanel(*u.info, 0, y, u.w, space)...)
	case u.loading():
		out = append(out, u.loadingLine())
	case len(rows) == 0 && u.filter != "":
		out = append(out, spans(u.w, bg, span{text, " Nada coincide con «" + u.filter + "»."}, span{muted, " Esc limpia el filtro."}))
	case len(rows) == 0:
		out = append(out, spans(u.w, bg, span{text, pick(" Ningún servicio escuchando.", " El bestiario está vacío.")}, span{muted, " Arranca uno y aparecerá aquí."}))
	case u.wide():
		w := u.mainWidth()
		side := u.w - w - 1
		left := draw(rows, y, w, space)
		right := u.drawPanel(rows[u.idx], w+1, y, side, space)
		for i := 0; i < space; i++ {
			l, r := spans(w, bg), spans(side, bgPanel)
			if i < len(left) {
				l = left[i]
			}
			if i < len(right) {
				r = right[i]
			}
			out = append(out, l+paint(rule, bg, "│")+r)
		}
	default:
		out = append(out, draw(rows, y, u.w, space)...)
	}
	if u.info == nil && u.log == nil && u.overflows(rows, space) {
		position = fmt.Sprintf("%d de %d ", u.idx+1, len(rows))
	}
	if u.eco && !u.scanned.IsZero() && u.info == nil && u.confirm == nil {
		position = "visto a las " + u.scanned.Format("15:04:05") + "  " + position
	}
	out = out[:min(len(out), max(1, u.h-3))]
	for len(out) < u.h-2 {
		out = append(out, "")
	}
	msg := fit(u.statusText(), max(0, u.w-width(position)))
	status := spans(u.w, bg, span{u.tone, msg}, span{muted, position})
	for i, l := range out {
		if l == "" {
			out[i] = spans(u.w, bg)
		}
	}
	return append(out, status, u.hints(rows))
}

func (u *ui) draw() {
	// Erase each line before writing it: erasing afterwards eats the last column.
	frame := "\x1b[H" + base + "\x1b[K" + strings.Join(u.frame(), "\r\n"+base+"\x1b[K") + base
	if frame != u.last {
		fmt.Print(frame)
		u.last = frame
	}
}
