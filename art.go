package main

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// Pictures of the bestiary: a creature in its habitat, painted pixel by pixel.
// Each cell of the terminal shows two pixels, one above the other.

type rgb [3]int

const (
	sceneW, sceneH = 18, 7 // in cells
	pixelH         = 2 * sceneH
)

type picture [pixelH][sceneW]rgb

func mix(a, b rgb, t float64) rgb {
	var c rgb
	for i := range c {
		c[i] = a[i] + int(t*float64(b[i]-a[i]))
	}
	return c
}

// sgr writes a colour, or its neighbour in the 256 palette if the terminal has no more.
func (c rgb) sgr() string {
	step := func(v int) int { return (v + 25) / 51 }
	return ink(c[0], c[1], c[2], 16+36*step(c[0])+6*step(c[1])+step(c[2]))
}

func (c rgb) hex() string { return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2]) }

var pigments = map[byte]rgb{
	'G': {242, 193, 78}, 'g': {176, 124, 38}, 'S': {190, 184, 210}, 'P': {132, 118, 160},
	'W': {255, 246, 222}, 'V': {236, 84, 68}, 'L': {74, 124, 220}, 'E': {104, 190, 140},
	'e': {58, 128, 96}, 'B': {168, 112, 74}, 'b': {116, 72, 50}, 'M': {158, 148, 178}, 'm': {112, 102, 136}, 'K': {22, 6, 30}, 'O': {22, 6, 30},
}

// coats are the colours an individual may wear, so that two turtles are never confused.
var coats = [5][]map[byte]rgb{
	{{}, {'L': {214, 72, 84}}, {'L': {150, 92, 214}}, {'L': {224, 126, 52}, 'G': {255, 232, 170}}, {'L': {42, 150, 160}}},
	{{}, {'E': {222, 120, 84}, 'e': {160, 70, 60}}, {'E': {120, 156, 232}, 'e': {70, 92, 172}}, {'E': {206, 176, 74}, 'e': {148, 112, 40}, 'G': {120, 50, 60}}},
	{{}, {'S': {204, 158, 112}, 'P': {146, 98, 70}}, {'S': {112, 118, 150}, 'P': {70, 74, 108}}, {'S': {232, 226, 236}, 'P': {168, 170, 200}}},
	{{}, {'B': {120, 128, 168}, 'b': {78, 84, 122}}, {'B': {206, 164, 92}, 'b': {150, 108, 52}}, {'B': {150, 84, 112}, 'b': {102, 50, 78}}, {'B': {226, 220, 232}, 'b': {160, 152, 180}}},
	{{}, {'M': {170, 132, 120}, 'm': {122, 88, 84}}, {'M': {124, 148, 170}, 'm': {84, 104, 130}}},
}

func seed(name string) int {
	h := fnv.New32a()
	h.Write([]byte(name))
	return int(h.Sum32() >> 1)
}

// habitat paints where each kind lives. The moment t moves waves, stars and embers.
func habitat(g, t int, p *picture) {
	at := func(x, y int, c rgb) {
		if x >= 0 && x < sceneW && y >= 0 && y < pixelH {
			p[y][x] = c
		}
	}
	sky := [5][2]rgb{
		{{30, 40, 104}, {96, 92, 190}},  // dusk over the sea
		{{16, 22, 34}, {34, 58, 62}},    // a cave
		{{18, 14, 58}, {72, 44, 116}},   // night in the forest
		{{16, 26, 72}, {70, 92, 156}},   // a branch at nightfall
		{{74, 36, 96}, {232, 138, 104}}, // dawn in the mountains
	}[g]
	for y := range p {
		for x := range p[y] {
			p[y][x] = mix(sky[0], sky[1], float64(y)/(pixelH-1))
		}
	}
	stars := func(points ...[2]int) {
		for i, s := range points {
			c := rgb{255, 246, 222}
			if (t+i)%5 == 0 {
				c = mix(c, sky[0], .7)
			}
			at(s[0], s[1], c)
		}
	}
	switch g {
	case 0:
		stars([2]int{1, 1}, [2]int{16, 2}, [2]int{13, 0})
		for x := 0; x < sceneW; x++ {
			at(x, 11, rgb{52, 120, 190})
			if (x+t)%6 < 2 {
				at(x, 11, rgb{150, 208, 236})
			}
			at(x, 12, rgb{226, 190, 120})
			at(x, 13, rgb{196, 152, 88})
		}
	case 1:
		for _, x := range []int{0, 1, 4, 11, 12, 15, 16, 17} { // stalactites
			at(x, 0, rgb{62, 74, 88})
		}
		at(1, 1, rgb{62, 74, 88})
		at(16, 1, rgb{62, 74, 88})
		at(16, 2, rgb{62, 74, 88})
		for i, s := range [][2]int{{1, 9}, {16, 8}, {15, 10}} { // crystals
			c := rgb{120, 226, 210}
			if (t+i)%4 == 0 {
				c = rgb{214, 255, 246}
			}
			at(s[0], s[1], c)
			at(s[0], s[1]+1, rgb{52, 140, 140})
		}
		for x := 0; x < sceneW; x++ {
			at(x, 12, rgb{70, 104, 74})
			at(x, 13, rgb{44, 66, 58})
		}
	case 2:
		stars([2]int{1, 2}, [2]int{6, 0}, [2]int{0, 6}, [2]int{11, 1})
		for _, s := range [][2]int{{15, 0}, {16, 0}, {14, 1}, {15, 1}, {16, 1}, {17, 1}, {14, 2}, {15, 2}, {16, 2}, {17, 2}, {15, 3}, {16, 3}} {
			at(s[0], s[1], rgb{255, 240, 190})
		}
		at(16, 1, rgb{226, 204, 150})
		for _, x := range []int{0, 17} { // firs
			for y := 6; y < pixelH; y++ {
				at(x, y, rgb{26, 62, 66})
				if y%3 != 0 {
					at(x+1-2*(x/17), y, rgb{34, 80, 78})
				}
			}
		}
		for x := 0; x < sceneW; x++ {
			at(x, 13, rgb{30, 66, 62})
		}
	case 3:
		stars([2]int{1, 3}, [2]int{16, 1}, [2]int{8, 0}, [2]int{0, 8})
		for x := 0; x < sceneW; x++ {
			at(x, 12, rgb{104, 70, 52})
			at(x, 13, rgb{70, 44, 40})
		}
		for i, s := range [][2]int{{0, 11}, {1, 10}, {16, 11}, {17, 10}, {17, 11}, {2, 11}} { // leaves
			c := rgb{72, 150, 96}
			if (t+i)%6 == 0 {
				c = rgb{120, 196, 120}
			}
			at(s[0], s[1], c)
		}
	case 4:
		for x := 0; x < sceneW; x++ {
			peak := []int{9, 8, 7, 8, 9, 10, 10, 9, 10, 10, 9, 8, 7, 6, 5, 6, 7, 8}[x]
			for y := peak; y < pixelH; y++ {
				at(x, y, mix(rgb{112, 72, 122}, rgb{58, 34, 82}, float64(y-peak)/6))
			}
			if peak < 8 {
				at(x, peak, rgb{255, 236, 226})
			}
		}
		if t%6 < 4 { // it snores
			at(15, 2, rgb{255, 246, 222})
			at(16, 1, rgb{255, 246, 222})
		}
	}
}

// paint puts a creature in its habitat, with light from above and shade below.
func paint18(g, individual, t int, blink bool) *picture {
	p := &picture{}
	habitat(g, t, p)
	const left, top = 3, 1
	coat := coats[g][individual%len(coats[g])]
	// It breathes by sinking one pixel; the sleeping giant, slower.
	sink := 0
	if every := 4 + 4*(g/4); t%every >= every/2 && t > 0 {
		sink = 1
	}
	s := sprites[g]
	empty := func(x, y int) bool { return x < 0 || y < 0 || x >= spriteW || y >= len(s) || s[y][x] == '.' }
	for y := range s {
		for x := 0; x < spriteW; x++ {
			c := s[y][x]
			if c == '.' {
				continue
			}
			if c == 'O' && blink {
				c = s[y][x-1]
			}
			col, ok := coat[c]
			if !ok {
				col = pigments[c]
			}
			if c != 'O' && c != 'K' {
				switch {
				case empty(x, y-1):
					col = mix(col, rgb{255, 255, 255}, .28)
				case empty(x, y+1):
					col = mix(col, rgb{20, 6, 40}, .35)
				case empty(x+1, y):
					col = mix(col, rgb{20, 6, 40}, .18)
				}
			}
			if at := y + top + sink; at < pixelH {
				p[at][x+left] = col
			}
		}
	}
	return p
}

// line writes one line of cells of the picture.
func (p *picture) line(n int) string {
	var b strings.Builder
	last := ""
	for x := 0; x < sceneW; x++ {
		style := "\x1b[0;38;" + p[2*n][x].sgr() + ";48;" + p[2*n+1][x].sgr() + "m"
		if style != last {
			b.WriteString(style)
			last = style
		}
		b.WriteString("▀")
	}
	return b.String()
}
