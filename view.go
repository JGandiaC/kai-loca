package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// 256-colour greens on near-black: fixed values, so contrast does not depend on the terminal theme.
const (
	bg      = "48;5;232"
	bgSel   = "48;5;22"
	text    = "38;5;114"
	strong  = "1;38;5;157"
	muted   = "38;5;71"
	rule    = "38;5;28"
	warning = "38;5;221"
	danger  = "1;38;5;210"
	badge   = "\x1b[0;1;38;5;232;48;5;114m"
	base    = "\x1b[0;" + text + ";" + bg + "m"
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

var groups = []string{"Contenedores", "Procesos", "Apps y sistema"}

func group(r row) int {
	switch {
	case r.cid != "":
		return 0
	case r.engine || r.kind == "app" || r.kind == "sistema" || r.kind == "?":
		return 2
	}
	return 1
}

func grouped(rows []row) []row {
	out := append([]row(nil), rows...)
	sort.SliceStable(out, func(i, j int) bool { return group(out[i]) < group(out[j]) })
	return out
}

// exposed reports whether anything beyond this machine could reach the port.
func exposed(r row) bool {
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
	return filepath.Base(exe) + " " + args
}

type columns struct{ app, kind, pid, detail int }

func layout(rows []row, w int) columns {
	c := columns{app: 12}
	for _, r := range rows {
		c.app = max(c.app, width(r.app))
	}
	c.app = min(c.app, 32)
	left := w - 8 - 9 // margin and port, then scope
	if left >= 48 {
		c.kind, c.pid = 13, 8
	}
	c.app = max(1, min(c.app+2, left-c.kind-c.pid))
	if d := left - c.app - c.kind - c.pid; d >= 16 {
		c.detail = d
	}
	return c
}

func (c columns) render(w int, back string, fg [6]string, v [6]string) string {
	cell := func(s string, n int) string {
		if n < 2 {
			return fit(s, n)
		}
		return fit(s, n-1) + " "
	}
	return spans(w, back, span{fg[0], fmt.Sprintf(" %5s  ", v[0])}, span{fg[1], cell(v[1], c.app)}, span{fg[2], cell(v[2], c.kind)},
		span{fg[3], cell(v[3], 9)}, span{fg[4], cell(v[4], c.pid)}, span{fg[5], cell(v[5], c.detail)})
}

func (u *ui) rowLine(c columns, r row, selected bool) string {
	scope, pid := "local", "-"
	if r.pid != 0 {
		pid = strconv.Itoa(r.pid)
	}
	fg, back := [6]string{strong, strong, muted, muted, muted, muted}, u.glow(r.key())
	if group(r) == 2 {
		fg[0], fg[1] = text, text
	}
	if selected {
		back = bgSel
		fg = [6]string{strong, strong, strong, strong, strong, strong}
	}
	if exposed(r) {
		scope, fg[3] = "red", warning
	}
	return c.render(u.w, back, fg, [6]string{strconv.Itoa(r.port), r.app, r.kind, scope, pid, detail(r)})
}

func (u *ui) header(shown int) string {
	containers, open := map[string]bool{}, 0
	for _, r := range u.rows {
		if r.cid != "" {
			containers[r.cid] = true
		}
		if exposed(r) {
			open++
		}
	}
	parts := []span{}
	if u.filtering || u.filter != "" {
		cursor := ""
		if u.filtering {
			cursor = "█"
		}
		parts = append(parts, span{muted, "  Filtro: "}, span{strong, u.filter + cursor},
			span{muted, fmt.Sprintf("  %d de %d", shown, len(u.rows))})
	} else if !u.loading() {
		parts = append(parts, span{text, "  " + count(len(u.rows), "puerto", "puertos")},
			span{muted, "   " + count(len(containers), "contenedor", "contenedores")})
		if u.w < 84 { // leave room for the mode switches
			parts = parts[:1]
		}
		if open > 0 {
			parts = append(parts, span{warning, fmt.Sprintf("   %d en red", open)})
		}
	}
	if u.dockerErr != nil {
		parts = append(parts, span{danger, "   Docker no responde"})
	}
	used := 6
	for _, p := range parts {
		used += width(p.s)
	}
	modes, n := u.modes()
	if used+n+1 > u.w {
		modes, n = "", 0
	}
	return badge + fit(" loca ", min(6, u.w)) + spans(u.w-6-n, bg, parts...) + modes
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func (u *ui) loading() bool { return u.rows == nil && u.scanning }

// hints offers only the actions that work on the selected row.
func (u *ui) hints(rows []row) string {
	var keys [][2]string
	switch {
	case u.confirm != nil:
		keys = [][2]string{{"s", "confirmar"}, {"otra tecla", "cancelar"}}
	case u.info != nil:
		keys = [][2]string{{"cualquier tecla", "volver"}}
	case u.filtering:
		keys = [][2]string{{"Intro", "aplicar"}, {"Esc", "limpiar"}}
	default:
		if len(rows) > 0 {
			r := rows[u.idx]
			if !r.engine {
				keys = append(keys, [2]string{"x", "parar"}, [2]string{"K", "forzar"})
			}
			if r.cid != "" {
				keys = append(keys, [2]string{"r", "reiniciar"}, [2]string{"l", "logs"})
			}
			keys = append(keys, [2]string{"o", "abrir"}, [2]string{"i", "info"})
		}
		keys = append(keys, [2]string{"/", "filtrar"}, [2]string{"q", "salir"})
	}
	size := func() (n int) {
		for _, k := range keys {
			n += width(k[0]) + width(k[1]) + 3
		}
		return n
	}
	for len(keys) > 1 && size() > u.w { // the way out stays on screen
		keys = append(keys[:len(keys)-2], keys[len(keys)-1])
	}
	parts := []span{}
	for _, k := range keys {
		parts = append(parts, span{strong, " " + k[0]}, span{muted, " " + k[1] + " "})
	}
	return spans(u.w, bg, parts...)
}

func (u *ui) infoLines(r row) []string {
	reach := "solo este equipo"
	if exposed(r) {
		reach = "accesible desde la red"
	}
	fields := [][2]string{{"Dirección", url(r)}, {"Escucha en", strings.ReplaceAll(r.bind, ",", ", ") + " (" + reach + ")"}, {"Consumo", u.stats}, {}}
	if r.cid != "" {
		fields = append(fields, [2]string{"Contenedor", r.cid}, [2]string{"Imagen", r.cmd},
			[2]string{"Compose", r.project}, [2]string{"Estado", r.status})
	} else {
		fields = append(fields, [2]string{"PID", strconv.Itoa(r.pid)}, [2]string{"Inicio", r.start},
			[2]string{"Carpeta", clean(r.cwd)}, [2]string{"Comando", r.cmd})
	}
	out := []string{spans(u.w, bg, span{strong, " " + r.app}, span{muted, "  " + r.kind}), ""}
	for _, f := range fields {
		if f[0] == "" {
			out = append(out, "")
			continue
		}
		if f[1] == "" {
			continue
		}
		v, label := []rune(f[1]), f[0]
		for len(v) > 0 {
			n := min(max(1, u.w-15), len(v))
			out = append(out, spans(u.w, bg, span{muted, " " + fit(label, 13)}, span{text, string(v[:n])}))
			v, label = v[n:], ""
		}
	}
	return out
}

// tableLines returns every line of the table and which one is selected.
func (u *ui) tableLines(rows []row, c columns) (lines []string, selected int) {
	for i, r := range rows {
		if i == 0 || group(r) != group(rows[i-1]) {
			if i > 0 {
				lines = append(lines, "")
			}
			title := " " + groups[group(r)] + " "
			lines = append(lines, spans(u.w, bg, span{text, title}, span{rule, strings.Repeat("─", max(0, u.w-width(title)-1))}))
		}
		if i == u.idx {
			selected = len(lines)
		}
		lines = append(lines, u.rowLine(c, r, i == u.idx))
	}
	return lines, selected
}

func (u *ui) frame() []string {
	rows := u.visible()
	u.sync(rows)
	out := []string{u.header(len(rows)), ""}
	space := max(1, u.h-6)
	position := ""
	switch {
	case u.info != nil:
		out = append(out, u.infoLines(*u.info)...)
	case u.loading():
		out = append(out, u.loadingLine())
	case len(rows) == 0 && u.filter != "":
		out = append(out, spans(u.w, bg, span{text, " Nada coincide con «" + u.filter + "»."}, span{muted, " Esc limpia el filtro."}))
	case len(rows) == 0:
		out = append(out, spans(u.w, bg, span{text, " Ningún servicio escuchando."}, span{muted, " Arranca uno y aparecerá aquí."}))
	default:
		c := layout(rows, u.w)
		out = append(out, c.render(u.w, bg, [6]string{muted, muted, muted, muted, muted, muted},
			[6]string{"PORT", "SERVICIO", "TIPO", "ALCANCE", "PID", "DETALLE"}))
		lines, sel := u.tableLines(rows, c)
		if u.idx == 0 {
			sel = 0 // keep the first group title in view
		}
		u.top = max(0, min(u.top, len(lines)-space))
		if sel < u.top {
			u.top = sel
		} else if sel >= u.top+space {
			u.top = sel - space + 1
		}
		if len(lines) > space {
			position = fmt.Sprintf("%d de %d ", u.idx+1, len(rows))
		}
		out = append(out, u.beam(lines[u.top:min(len(lines), u.top+space)])...)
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
