package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	viewList = iota
	viewMap
	viewCards
	viewCount
)

func viewName(v int) string {
	return [...]string{pick("Lista", "Códice"), pick("Mapa", "Sendas"), pick("Fichas", "Bestiario")}[v]
}

func (u *ui) setView(v int) {
	u.view, u.top = v, 0
	if u.animated() {
		u.fx.reveal = u.fx.now
	}
}

// tabs is the second line: how to look at the services, and the ways to the other modes.
func (u *ui) tabs() string {
	out, x := paint(keyTone, bg, " v")+paint(muted, bg, " "), 3
	for v := 0; v < viewCount; v++ {
		label := " " + viewName(v) + " "
		w := width(label)
		if x+w > u.w {
			break
		}
		fg, back := muted, bg
		if u.hover(x, 1, w) {
			fg = strong
		}
		if v == u.view {
			fg, back = strong, bgSel
		}
		u.zone(x, 1, w, strconv.Itoa(v+1), "")
		out += paint(fg, back, label)
		x += w
	}
	ways := [][2]string{{"t", pick("fantasía", "hacker")}, {"w", "ventana"}}
	w := 0
	for _, m := range ways {
		w += width(m[1]) + 4
	}
	if x+w+1 > u.w {
		return out + spans(u.w-x, bg)
	}
	out += spans(u.w-x-w, bg)
	x = u.w - w
	for _, m := range ways {
		n := width(m[1]) + 4
		fg := muted
		if u.hover(x, 1, n) {
			fg = strong
		}
		u.zone(x, 1, n, m[0], "")
		out += paint(keyTone, bg, " "+m[0]) + paint(fg, bg, " "+m[1]+" ")
		x += n
	}
	return out
}

// mainWidth is what the current view has once the side panel takes its part.
func (u *ui) mainWidth() int {
	if u.wide() {
		return u.w - min(64, u.w*2/5) - 1
	}
	return u.w
}

// scroll moves the view just enough to show lines from..to of a total, in h lines.
func (u *ui) scroll(from, to, total, h int) {
	u.top = max(0, min(u.top, total-h))
	if to >= u.top+h {
		u.top = to - h + 1
	}
	if from < u.top {
		u.top = from
	}
}

// byOrigin puts first what only this Mac can reach, as the map draws it.
func byOrigin(rows []row) []row {
	sort.SliceStable(rows, func(i, j int) bool { return !exposed(rows[i]) && exposed(rows[j]) })
	return rows
}

const (
	hubW  = 11
	wireW = 13
)

// routes draws every connection at once: where it comes from, its port, who carries it and who answers.
func (u *ui) routes(rows []row, y, w, h int) []string {
	out := []string{spans(w, bg, span{muted, fit(pick(" DESDE", " REINO"), hubW+3)}, span{muted, fit(pick("PUERTO", "PUERTA"), 7)},
		span{muted, fit(pick("POR", "SENDA"), wireW+1)}, span{muted, pick("RESPONDE", "CRIATURA")})}
	h = max(1, h-1)
	split := sort.Search(len(rows), func(i int) bool { return exposed(rows[i]) })
	gap := 0
	if split > 0 && split < len(rows) {
		gap = 1
	}
	at := u.idx
	if u.idx >= split {
		at += gap
	}
	u.scroll(at, at, len(rows)+gap, h)
	var lines []string
	for n := u.top; n < min(len(rows)+gap, u.top+h); n++ {
		i := n
		if n >= split {
			i -= gap
		}
		if gap == 1 && n == split {
			lines = append(lines, spans(w, bg))
			continue
		}
		first, last := i == 0 || i == split, i == len(rows)-1 || i == split-1
		u.zone(0, y+1+len(lines), w, "", rows[i].key())
		lines = append(lines, u.routeLine(rows[i], first, last, w, i == u.idx, u.hover(0, y+1+len(lines), w)))
	}
	return append(out, u.beam(lines, w)...)
}

func (u *ui) routeLine(r row, first, last bool, w int, selected, hovered bool) string {
	hub, hubTone := pick(" E"+thisMachine()[1:], " Este reino"), text
	if exposed(r) {
		hub, hubTone = pick(" La red", " Más allá"), warning
	}
	joint := "┣━ "
	switch {
	case first && last:
		joint = "━━ "
	case first:
		joint = "┳━ "
	case last:
		joint = "┗━ "
	}
	if !first {
		hub = ""
	}
	trunk := strings.Repeat(" ", hubW-width(hub))
	if first && trunk != "" {
		trunk = " " + strings.Repeat("━", len(trunk)-1)
	}

	wire, wireTone, name := strings.Repeat("─", wireW-1)+"▶", rule, strong
	if r.via != "" {
		label := r.via
		if r.cid != "" {
			label = "Docker"
		}
		wire, wireTone = "━━ "+fit(label, min(width(label), wireW-6))+" ", text
		wire += strings.Repeat("━", max(0, wireW-1-width(wire))) + "▶"
	}
	if group(r) == 3 {
		name = text
	}
	who, note := r.app, "  "+r.kind
	switch {
	case r.cid != "":
		who, note = r.app+":"+r.target, ""
	case r.via != "" && r.target == "":
		who, note = pick("destino no visible", "se pierde en la niebla"), " vía "+r.app
	case r.via != "":
		who, note = r.target, ""
		if !strings.HasPrefix(r.target, r.app) {
			note = " vía " + r.app
		}
	}
	rest, back := muted, u.glow(r.key())
	if hovered {
		wireTone, name, rest = strong, strong, text
	}
	if selected {
		back, wireTone, name, rest = bgSel, strong, strong, strong
	}
	parts := []span{{hubTone, hub}, {rule, trunk + joint}, {strong, fmt.Sprintf("%5d  ", r.port)}}
	if since := u.fx.now.Sub(u.fx.picked); selected && u.animated() && since < routeTime {
		// The light that travels along the chosen route.
		n := int(float64(wireW) * float64(since) / float64(routeTime))
		cells := []rune(wire)
		parts = append(parts, span{strong, string(cells[:n])}, span{keyTone, "●"}, span{muted, string(cells[n+1:])})
	} else {
		parts = append(parts, span{wireTone, wire})
	}
	return spans(w, back, append(parts, span{name, " " + who}, span{rest, note})...)
}

// card is where a service goes in the grid, in lines and columns of the whole view.
type card struct{ x, y, w, h int }

func (u *ui) cards(rows []row, w int) (cards []card, titles map[int]string, total int) {
	titles = map[int]string{}
	cols := max(1, w/30)
	cw := w / cols
	x, y, h := 0, 0, 0
	sizes := map[int]int{}
	for _, r := range rows {
		sizes[group(r)]++
	}
	for i, r := range rows {
		g := group(r)
		if i == 0 || g != group(rows[i-1]) {
			if i > 0 {
				y += h + 1
			}
			titles[y] = fmt.Sprintf(" %s %d ", groupName(g), sizes[g])
			x, y = 0, y+1
		} else if x++; x == cols {
			x, y = 0, y+h+1
		}
		// What belongs to the user takes more room than what macOS brings.
		h = 3
		if fantasy {
			h = sceneH + 2
		}
		if g == 3 {
			h = 2
		}
		cards = append(cards, card{x * cw, y, cw - 1, h})
	}
	return cards, titles, y + h
}

func usage(r row) string { return r.cpu + " " + pick("CPU", "furia") + ", " + r.mem }

func (u *ui) cardLine(r row, c card, n int, back string, lit, blink bool) string {
	soft := muted
	if lit {
		soft = text
	}
	id := span{strong, strconv.Itoa(r.port)}
	name := span{strong, r.app}
	if group(r) == 3 {
		id.fg, name.fg = text, text
	}
	reach := span{soft, scope(r)}
	if exposed(r) {
		reach.fg = warning
	}
	last := span{text, routeText(r)}
	if r.via == "" {
		last = span{soft, usage(r)}
	}
	if fantasy && c.h == sceneH+2 && c.w >= sceneW+11 {
		return u.framed(r, c.w, n, back, last, blink)
	}
	pad := span{text, fmt.Sprintf(" %5d  ", r.port)}
	pad.fg = id.fg
	gap := span{text, strings.Repeat(" ", portWidth)}
	lines := [][]span{{pad, name}, {gap, {soft, r.kind + "  "}, reach}, {gap, last}}
	if n >= len(lines) {
		return spans(c.w, back)
	}
	return spans(c.w, back, lines[n]...)
}

func (u *ui) grid(rows []row, y, w, h int) []string {
	cards, titles, total := u.cards(rows, w)
	sel := cards[u.idx]
	from := sel.y
	if u.idx == 0 {
		from = 0
	}
	u.scroll(from, min(sel.y+sel.h-1, from+h-1), total, h)
	var lines []string
	for n := u.top; n < min(total, u.top+h); n++ {
		if t, ok := titles[n]; ok {
			lines = append(lines, spans(w, bg, span{heading, t}, span{rule, strings.Repeat("─", max(0, w-width(t)-1))}))
			continue
		}
		line, x := "", 0
		for i, c := range cards {
			if n < c.y || n >= c.y+c.h {
				continue
			}
			at := y + n - u.top
			back := bgPanel
			if g := u.glow(rows[i].key()); g != bg {
				back = g
			}
			if i == u.idx {
				back = bgSel
			}
			top := y + c.y - u.top
			lit := i == u.idx || u.my >= max(y, top) && u.my < min(y+h, top+c.h) && u.hover(c.x, u.my, c.w)
			u.zone(c.x, at, c.w, "", rows[i].key())
			line += u.cardLine(rows[i], c, n-c.y, back, lit, i == u.idx && u.blinking()) + paint(text, bg, " ")
			x = c.x + c.w + 1
		}
		lines = append(lines, line+spans(max(0, w-x), bg))
	}
	return u.beam(lines, w)
}

// framed draws a creature as a plate of the codex: its name on the frame, its scene and its traits.
func (u *ui) framed(r row, w, n int, back string, target span, blink bool) string {
	frame, soft := rule, muted
	if back == bgSel {
		frame, soft = keyTone, text
	}
	if n == 0 || n == sceneH+1 {
		left, right, label := "╔═", "═╗", span{strong, " " + r.app + " "}
		if n > 0 {
			left, right, label = "╚═", "═╝", span{target.fg, " " + target.s + " "}
			if r.via == "" {
				label = span{frame, "═◆═"}
			}
		}
		label.s = fit(label.s, min(width(label.s), w-4))
		line := strings.Repeat("═", max(0, w-4-width(label.s)))
		parts := []span{{frame, left}, label, {frame, line + right}}
		// A glint runs along the frame once, when it is picked.
		if since := u.fx.now.Sub(u.fx.picked); back == bgSel && u.animated() && since < routeTime {
			if at := int(float64(len([]rune(line))) * float64(since) / float64(routeTime)); at < width(line) {
				parts = []span{{frame, left}, label, {frame, strings.Repeat("═", at)}, {strong, "◆"}, {frame, strings.Repeat("═", width(line)-at-1) + right}}
			}
		}
		return spans(w, bg, parts...)
	}
	reach := span{soft, scope(r)}
	if exposed(r) {
		reach.fg = warning
	}
	traits := [sceneH]span{{strong, strconv.Itoa(r.port)}, {soft, r.kind}, reach}
	if r.cid == "" && r.cpu != "" {
		traits[3], traits[4], traits[5], traits[6] = span{soft, "furia"}, span{warning, fury(r)}, span{soft, "peso"}, span{keyTone, weight(r)}
	} else if h := health(r); h != "" {
		traits[4] = span{text, h}
	}
	pic := paint18(group(r), seed(r.app), u.moment(), blink)
	return paint(frame, bg, "║") + pic.line(n-1) + spans(w-sceneW-2, back, span{text, " "}, traits[n-1]) + paint(frame, bg, "║")
}

// vertical moves the selection up or down; in the grid, to the closest card of the next line.
func (u *ui) vertical(rows []row, d int) {
	if u.view != viewCards || len(rows) == 0 {
		u.move(rows, d)
		return
	}
	cards, _, _ := u.cards(rows, u.mainWidth())
	cur, best := cards[u.idx], -1
	for i, c := range cards {
		if (c.y-cur.y)*d <= 0 {
			continue
		}
		if best < 0 || (c.y-cards[best].y)*d < 0 || c.y == cards[best].y && abs(c.x-cur.x) < abs(cards[best].x-cur.x) {
			best = i
		}
	}
	if best >= 0 {
		u.move(rows, best-u.idx)
	}
}

func abs(n int) int { return max(n, -n) }
