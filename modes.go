package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	frameTime  = 40 * time.Millisecond
	revealTime = 350 * time.Millisecond
	trailTime  = 220 * time.Millisecond
	routeTime  = 450 * time.Millisecond
	bornTime   = 1500 * time.Millisecond
	scanEvery  = 3 * time.Second
	ecoStale   = 5 * time.Second
)

var trueColor = os.Getenv("COLORTERM") == "truecolor" || os.Getenv("COLORTERM") == "24bit"

// effects holds what is glowing right now. Nothing here runs while the panel is idle.
type effects struct {
	on     bool
	now    time.Time
	reveal time.Time            // first data shown
	trail  map[string]time.Time // rows the selection has just left
	born   map[string]time.Time // services that have just appeared
	picked time.Time            // last change of selection
	input  time.Time            // last key or click
}

func (u *ui) animated() bool { return u.fx.on && !u.eco }

// animating also forgets finished effects, so the frame timer stops by itself.
func (u *ui) animating() bool {
	for k, t := range u.fx.trail {
		if u.fx.now.Sub(t) >= trailTime {
			delete(u.fx.trail, k)
		}
	}
	for k, t := range u.fx.born {
		if u.fx.now.Sub(t) >= bornTime {
			delete(u.fx.born, k)
		}
	}
	return u.animated() && (u.loading() || u.busy > 0 || u.fx.now.Sub(u.fx.reveal) < revealTime ||
		u.fx.now.Sub(u.fx.picked) < routeTime || len(u.fx.trail) > 0 || len(u.fx.born) > 0)
}

// markBorn lights up the services that were not in the previous scan.
func (u *ui) markBorn(rows []row) {
	now := time.Now()
	if u.rows == nil {
		u.fx.reveal = now
		return
	}
	old := map[string]bool{}
	for _, r := range u.rows {
		old[r.key()] = true
	}
	for _, r := range rows {
		if !old[r.key()] {
			u.fx.born[r.key()] = now
		}
	}
}

// glow is the background of a row whose light is fading, or bg when it has none.
func (u *ui) glow(key string) string {
	if !u.animated() {
		return bg
	}
	left := 0.0
	if t, ok := u.fx.trail[key]; ok {
		left = 0.8 * (1 - float64(u.fx.now.Sub(t))/float64(trailTime))
	}
	if t, ok := u.fx.born[key]; ok {
		left = max(left, 0.8*(1-float64(u.fx.now.Sub(t))/float64(bornTime)))
	}
	if left <= 0 {
		return bg
	}
	if !trueColor {
		if fantasy {
			return bg
		}
		return "48;5;" + strconv.Itoa(232+int(left*6))
	}
	mix := func(i int) int { return glowFrom[i] + int(left*float64(glowTo[i]-glowFrom[i])) }
	return fmt.Sprintf("48;2;%d;%d;%d", mix(0), mix(1), mix(2))
}

// beam draws the tube switching on: a bright line travels down, lighting the rows it passes.
func (u *ui) beam(lines []string, w int) []string {
	since := u.fx.now.Sub(u.fx.reveal)
	if !u.animated() || since >= revealTime {
		return lines
	}
	n := int(float64(len(lines)) * float64(since) / float64(revealTime))
	return append(append([]string(nil), lines[:n]...), paint(text, bgSel, strings.Repeat(" ", w)))
}

func (u *ui) phase(step time.Duration, n int) int {
	return int(u.fx.now.UnixMilli()/step.Milliseconds()) % n
}

func (u *ui) loadingLine() string {
	parts := []span{{muted, pick(" Buscando servicios…  ", " Despertando a las criaturas…  ")}}
	if u.animated() {
		const track, light = 24, 5
		at := u.phase(frameTime, track-light+1)
		parts = append(parts, span{rule, strings.Repeat("─", at)}, span{strong, strings.Repeat("━", light)},
			span{rule, strings.Repeat("─", track-light-at)})
	}
	return spans(u.w, bg, parts...)
}

func (u *ui) statusText() string {
	if u.busy > 0 && u.animated() {
		return " " + string([]rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")[u.phase(2*frameTime, 10)]) + " " + u.msg
	}
	return " " + u.msg
}

// remember keeps the last CPU readings of each process for its trace.
func (u *ui) remember(rows []row) {
	fresh := map[string][]float64{}
	for _, r := range rows {
		if v, err := strconv.ParseFloat(strings.TrimSuffix(r.cpu, "%"), 64); err == nil {
			h := append(u.history[r.key()], v)
			fresh[r.key()] = h[max(0, len(h)-60):]
		}
	}
	u.history = fresh
}

// modes are the four switches in the header; active ones are lit.
func (u *ui) modes(room int) (string, int) {
	list := []struct {
		key, name string
		on        bool
	}{{"c", pick("en vela", "vigilia"), u.awake != nil}, {"a", pick("efectos", "magia"), u.animated()},
		{"b", pick("ahorro", "letargo"), u.eco}, {"m", pick("ratón", "varita"), u.mouseOn}}
	out, n := "", 0
	for _, m := range list {
		n += width(m.key) + width(m.name) + 3
	}
	if n > room {
		return "", 0
	}
	x := u.w - n
	for _, m := range list {
		fgKey, fgName, back := keyTone, muted, bg
		if m.on {
			fgName, back = strong, bgSel
		}
		w := width(m.key) + width(m.name) + 3
		if u.hover(x, 0, w) {
			fgName = strong
		}
		u.zone(x, 0, w, m.key, "")
		x += w
		out += paint(fgKey, back, " "+m.key) + paint(fgName, back, " "+m.name+" ")
	}
	return out, n
}

func (u *ui) toggleEffects() {
	if u.eco {
		u.say(warning, pick("El ahorro apaga los efectos: b lo quita.", "En letargo no hay magia: b lo quita."))
		return
	}
	u.fx.on = !u.fx.on
	if u.fx.on {
		u.fx.reveal = time.Now()
		u.say(text, pick("Fósforo caliente: efectos encendidos.", "Vuelve la magia: efectos encendidos."))
	} else {
		u.say(text, pick("Fósforo quieto: efectos apagados.", "La magia duerme: efectos apagados."))
	}
}

func (u *ui) setEco(on bool) {
	u.eco = on
	if !on {
		u.tick.Reset(scanEvery)
		u.say(text, pick("Fin del ahorro: vuelvo a mirar los puertos cada 3 s.", "Fin del letargo: vigilo las puertas cada 3 s."))
		u.refresh(true)
		return
	}
	u.tick.Stop()
	if u.awake != nil {
		u.say(warning, pick("Ahorro activado. En vela gastas batería: c lo quita.", "Letargo, pero la vigilia gasta batería: c la quita."))
	} else {
		u.say(text, pick("Ahorro activado: duermo hasta que pulses una tecla.", "Letargo: duermo hasta que pulses una tecla."))
	}
}

func (u *ui) toggleAwake() {
	if u.awake != nil {
		u.stopAwake()
		u.say(text, pick("Fin de la vela: ", "Fin de la vigilia: ")+theMachine()+" ya puede dormir.")
		return
	}
	v, err := keepAwake()
	if err != nil {
		u.say(danger, "No se pudo mantener despierto "+theMachine()+": "+err.Error())
		return
	}
	u.awake = v
	u.say(text, pick("En vela: ", "Vigilia: ")+theMachine()+" no se dormirá mientras loca siga abierto.")
	go func() {
		for {
			select {
			case ok := <-v.present:
				u.events <- func() {
					if u.awake == v {
						u.tellPresence(ok)
					}
				}
			case <-v.done: // never, where it cannot end by itself
				u.events <- func() {
					if u.awake == v {
						u.stopAwake()
						u.say(warning, "La vela se ha apagado: "+theMachine()+" ya puede dormir.")
					}
				}
				return
			case <-v.over:
				return
			}
		}
	}()
}

func (u *ui) tellPresence(ok bool) {
	if ok {
		u.say(text, pick("En vela: ", "Vigilia: ")+theMachine()+" no se dormirá y Teams te verá disponible.")
		return
	}
	u.say(warning, "En vela, pero Teams puede verte ausente. "+presenceHint(false))
}

func (u *ui) stopAwake() {
	if u.awake != nil {
		u.awake.end()
		u.awake = nil
	}
}
