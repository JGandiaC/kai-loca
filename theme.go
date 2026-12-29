package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Colours of the current theme, as SGR parameters. useTheme fills them.
var (
	bg, bgPanel, bgSel                 string
	text, strong, muted, rule, warning string
	danger, heading, keyTone           string
	badge, base                        string
	glowFrom, glowTo                   [3]int // a row's light fades from glowTo to glowFrom
	fantasy                            bool
)

func init() { useTheme(false) }

// ink is a colour with its closest entry in the 256 palette, for terminals without 24-bit colour.
func ink(r, g, b, index int) string {
	if trueColor {
		return fmt.Sprintf("2;%d;%d;%d", r, g, b)
	}
	return "5;" + strconv.Itoa(index)
}

func useTheme(f bool) {
	fantasy = f
	if f {
		// A purple codex: gold for headings and anything to press, silver for facts, lapis for the choice.
		bg, bgPanel, bgSel = "48;"+ink(50, 17, 63, 53), "48;"+ink(34, 9, 45, 53), "48;"+ink(31, 63, 147, 25)
		text, strong = "38;"+ink(217, 211, 230, 252), "1;38;"+ink(255, 246, 222, 230)
		muted, rule = "38;"+ink(182, 160, 199, 182), "38;"+ink(138, 90, 160, 97)
		warning, danger = "38;"+ink(255, 162, 100, 215), "1;38;"+ink(255, 132, 117, 210)
		heading, keyTone = "1;38;"+ink(242, 193, 78, 220), "1;38;"+ink(242, 193, 78, 220)
		badge = "\x1b[0;1;38;" + ink(34, 9, 45, 53) + ";48;" + ink(242, 193, 78, 220) + "m"
		glowFrom, glowTo = [3]int{50, 17, 63}, [3]int{31, 63, 147}
	} else {
		// Phosphor greens on near-black.
		bg, bgPanel, bgSel = "48;5;232", "48;5;232", "48;5;22"
		text, strong, muted, rule = "38;5;114", "1;38;5;157", "38;5;71", "38;5;28"
		warning, danger = "38;5;221", "1;38;5;210"
		heading, keyTone = text, strong
		badge = "\x1b[0;1;38;5;232;48;5;114m"
		glowFrom, glowTo = [3]int{8, 8, 8}, [3]int{0, 95, 0}
	}
	base = "\x1b[0;" + text + ";" + bg + "m"
	stop, kill, restart = actions()
}

// pick chooses the wording of the current theme.
func pick(hacker, tale string) string {
	if fantasy {
		return tale
	}
	return hacker
}

type action struct{ verb, question, effect, doing, done, tone string }

var stop, kill, restart action

// actions names what each key does. The effect is always literal, whatever the theme calls it.
func actions() (stop, kill, restart action) {
	if fantasy {
		return action{"stop", "¿Desterrar a", "Se parará y liberará", "Desterrando a", "Has desterrado a", warning},
			action{"kill", "¿Fulminar a", "Se forzará su cierre y liberará", "Fulminando a", "Has fulminado a", danger},
			action{"restart", "¿Hacer renacer a", "Se reiniciará, con", "Renace", "Ha renacido", warning}
	}
	return action{"stop", "¿Parar", "Libera", "Parando", "Parado", warning},
		action{"kill", "¿Forzar el cierre de", "Libera", "Forzando el cierre de", "Cierre forzado de", danger},
		action{"restart", "¿Reiniciar", "Afecta a", "Reiniciando", "Reiniciado", warning}
}

func groupName(g int) string {
	return [...]string{pick("Contenedores", "Tortugas"), pick("Túneles", "Serpientes"),
		pick("Procesos", "Lobos"), pick("Apps abiertas", "Búhos"), pick("Sistema", "Gigantes dormidos")}[g]
}

func (u *ui) toggleTheme() {
	useTheme(!fantasy)
	u.fx.picked, u.fx.reveal = time.Now(), time.Now()
	u.say(text, pick("Modo hacker.", "Se abre el bestiario. Las teclas son las mismas."))
}

// Creatures are drawn pixel by pixel; art.go gives them colour and a place to live.
const spriteW = 12

var sprites = [5][]string{
	{ // a turtle carries its container on its back
		"............",
		"....LLLL....",
		"...LLGLLL...",
		"..LGLLLGLL..",
		"..LLLGLLLL..",
		".LGLLLLGLLEE",
		".LLLGLLLLEOE",
		".ggggggggEEE",
		"eEEEEEEEEEE.",
		"..EE...EE...",
		"..Ee...Ee...",
		"............",
	},
	{ // a snake goes in one place and comes out of another
		"............",
		"......EEEE..",
		".....EEOEEE.",
		".....EEEEEVV",
		"....EEe.....",
		"...EEe......",
		"...EEGEE....",
		"....eEEGEE..",
		".......eEEE.",
		".EEGEEGEEEE.",
		"EEEEEEEEEe..",
		"............",
	},
	{ // a wolf is awake and runs loose
		".S........S.",
		".SS......SS.",
		".SPS....SPS.",
		".SSSSSSSSSS.",
		".SSSSSSSSSS.",
		".SGOSSSSOGS.",
		".SSSSWWSSSS.",
		"..SSWWWWSS..",
		"..PSWKKWSP..",
		"...PWWWWP...",
		"....PWWP....",
		"............",
	},
	{ // an owl has its eyes on you: it is an open window
		"............",
		"..B......B..",
		"..BBBBBBBB..",
		".BBWWBBWWBB.",
		".BWOWBBWOWB.",
		".BWWWGGWWWB.",
		".BBBBGGBBBB.",
		".BbBWWWWBbB.",
		".BbWWbWWWbB.",
		".BbBWWbWBbB.",
		"..BBBBBBBB..",
		"...G....G...",
	},
	{ // a giant sleeps: better not to wake it
		"............",
		"...MMMMMM...",
		"..MMMMMMMM..",
		"..MMMMMMMM..",
		"..MKKMMKKM..",
		".MMMMmmMMMM.",
		".MMMMmmMMMM.",
		".MMMMMMMMMM.",
		".MEMKKKKMEM.",
		"..EEEMMEEE..",
		"...EEEEEE...",
		"....EEEE....",
	},
}

// blinking tells whether the creature just picked has its eyes shut.
func (u *ui) blinking() bool {
	since := u.fx.now.Sub(u.fx.picked)
	return u.animated() && since > 120*time.Millisecond && since < 270*time.Millisecond
}

// awakeFor is how long the bestiary keeps moving after the last key or click.
const awakeFor, ambientTime = 30 * time.Second, 250 * time.Millisecond

// lively tells whether creatures move by themselves: only while somebody seems to be looking.
func (u *ui) lively() bool {
	return fantasy && u.animated() && u.fx.now.Sub(u.fx.input) < awakeFor && u.log == nil && (u.view == viewCards || u.wide() || u.info != nil)
}

// moment is the step of the ambient movement, 0 when everything is still.
func (u *ui) moment() int {
	if !u.lively() {
		return 0
	}
	return 1 + u.phase(ambientTime, 240)
}

// gauge shows a reading as up to five gems.
func gauge(v float64, steps [5]float64) string {
	n := 0
	for _, s := range steps {
		if v >= s {
			n++
		}
	}
	return strings.Repeat("■", n) + strings.Repeat("□", 5-n)
}

func number(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimRight(s, "% MB"), 64)
	return v
}

func fury(r row) string   { return gauge(number(r.cpu), [5]float64{0.1, 5, 20, 50, 90}) }
func weight(r row) string { return gauge(number(r.mem), [5]float64{1, 50, 200, 600, 1500}) }

// health puts in words what Docker knows of a container.
func health(r row) string {
	switch {
	case strings.Contains(r.status, "(healthy)"):
		return "sana"
	case strings.Contains(r.status, "(unhealthy)"):
		return "enferma"
	}
	return ""
}

func species(g int) string {
	return [...]string{"Tortuga", "Serpiente", "Lobo", "Búho", "Gigante dormido"}[g]
}
