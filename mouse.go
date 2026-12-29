package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	mouseOff = "\x1b[?1003l\x1b[?1000l\x1b[?1006l"
	// A second click this soon belongs to the click that asked, not to the answer.
	confirmGuard = 500 * time.Millisecond
)

// zone is a clickable stretch of one line: it selects a row or presses a key.
type zone struct {
	x, y, w  int
	key, row string
}

func (u *ui) zone(x, y, w int, key, row string) { u.zones = append(u.zones, zone{x, y, w, key, row}) }

func (u *ui) hover(x, y, w int) bool {
	return u.mouseOn && y == u.my && x <= u.mx && u.mx < x+w
}

// mouseMode asks for clicks, and for movement only when it is worth waking up for.
func (u *ui) mouseMode() {
	seq := mouseOff
	if u.mouseOn {
		seq += "\x1b[?1000h\x1b[?1006h"
		if !u.eco {
			seq += "\x1b[?1003h"
		}
	}
	u.mx, u.my = -1, -1
	fmt.Print(seq)
}

func isMouse(k string) bool { return strings.HasPrefix(k, "\x1b[<") }

func (u *ui) mouse(k string) {
	f := strings.Split(k[3:len(k)-1], ";")
	if len(f) != 3 {
		return
	}
	button, _ := strconv.Atoi(f[0])
	x, _ := strconv.Atoi(f[1])
	y, _ := strconv.Atoi(f[2])
	u.mx, u.my = x-1, y-1
	press := k[len(k)-1] == 'M'
	browsing := u.confirm == nil && u.info == nil && u.log == nil
	switch {
	case button == 64 && u.log != nil:
		for i := 0; i < 3; i++ {
			u.logKey("k")
		}
	case button == 65 && u.log != nil:
		for i := 0; i < 3; i++ {
			u.logKey("j")
		}
	case button == 64 && u.info != nil:
		u.infoTop--
	case button == 65 && u.info != nil:
		u.infoTop++
	case button == 64 && browsing:
		u.step(-1)
	case button == 65 && browsing:
		u.step(1)
	case button == 0 && press:
		u.click()
	}
}

func (u *ui) step(d int) {
	rows := u.visible()
	u.sync(rows)
	u.vertical(rows, d)
}

func (u *ui) click() {
	for _, z := range u.zones {
		if !u.hover(z.x, z.y, z.w) {
			continue
		}
		if u.confirm != nil && time.Since(u.asked) < confirmGuard {
			return
		}
		if z.row == "" {
			if u.filtering && z.key != "\r" && z.key != "\x1b" {
				u.filtering = false
			}
			u.key(z.key)
			return
		}
		u.filtering = false
		rows := u.visible()
		u.sync(rows)
		again := z.row == u.sel
		for i, r := range rows {
			if r.key() == z.row {
				u.move(rows, i-u.idx)
			}
		}
		if again && !u.wide() { // the side panel already shows it when there is room
			u.key("i")
		}
		return
	}
	if u.info != nil {
		u.info = nil
	}
}
