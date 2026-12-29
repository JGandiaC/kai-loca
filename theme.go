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
		pick("Procesos", "Lobos"), pick("Apps y sistema", "Gigantes dormidos")}[g]
}

func (u *ui) toggleTheme() {
	useTheme(!fantasy)
	u.fx.picked, u.fx.reveal = time.Now(), time.Now()
	u.say(text, pick("Modo hacker.", "Se abre el bestiario. Las teclas son las mismas."))
}

// Creatures are drawn pixel by pixel: each cell holds two, one above the other.
const spriteW, spriteH = 12, 6

var sprites = [4][]string{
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

func pigment(c byte) string {
	switch c {
	case 'G':
		return ink(242, 193, 78, 220)
	case 'g':
		return ink(176, 124, 38, 136)
	case 'S':
		return ink(190, 184, 210, 146)
	case 'P':
		return ink(132, 118, 160, 103)
	case 'W':
		return ink(255, 246, 222, 230)
	case 'V':
		return ink(236, 84, 68, 203)
	case 'L':
		return ink(74, 124, 220, 68)
	case 'E':
		return ink(104, 190, 140, 78)
	case 'e':
		return ink(58, 128, 96, 29)
	case 'M':
		return ink(158, 148, 178, 139)
	case 'm':
		return ink(112, 102, 136, 96)
	}
	return ink(22, 6, 30, 232) // eyes, mouths
}

// sprite draws line n of a creature. With the eyes shut, they take the colour beside them.
func sprite(g, n int, back string, blink bool) string {
	at := func(x, y int) string {
		c := sprites[g][y][x]
		if c == 'O' && blink {
			c = sprites[g][y][x-1]
		}
		if c == '.' {
			return strings.TrimPrefix(back, "48;")
		}
		return pigment(c)
	}
	var b strings.Builder
	last := ""
	for x := 0; x < spriteW; x++ {
		style := "\x1b[0;38;" + at(x, 2*n) + ";48;" + at(x, 2*n+1) + "m"
		if style != last {
			b.WriteString(style)
			last = style
		}
		b.WriteString("▀")
	}
	return b.String()
}

// blinking tells whether the creature just picked has its eyes shut.
func (u *ui) blinking() bool {
	since := u.fx.now.Sub(u.fx.picked)
	return u.animated() && since > 120*time.Millisecond && since < 270*time.Millisecond
}
