package main

import (
	"strings"
	"testing"
)

func TestSpritesAreWhole(t *testing.T) {
	for g, s := range sprites {
		if len(s) != 2*spriteH {
			t.Errorf("creature %d has %d lines", g, len(s))
		}
		for n, l := range s {
			if len(l) != spriteW || strings.Trim(l, ".LGgEeOVSPWKMm") != "" {
				t.Errorf("creature %d line %d: %q", g, n, l)
			}
		}
	}
}

func TestFantasyStillSaysWhatWillHappen(t *testing.T) {
	useTheme(true)
	defer useTheme(false)
	r := row{port: 80, pid: 7, app: "web", bind: "127.0.0.1"}
	u := &ui{rows: []row{r}}
	for a, want := range map[string]string{stop.verb: "Se parará", kill.verb: "Se forzará su cierre", restart.verb: "Se reiniciará"} {
		u.ask(r, map[string]action{"stop": stop, "kill": kill, "restart": restart}[a])
		if !strings.Contains(u.msg, want) {
			t.Errorf("%s: %q", a, u.msg)
		}
	}
}

func TestGridMovesByRows(t *testing.T) {
	var rows []row
	for p := 1; p <= 5; p++ {
		rows = append(rows, row{port: p, pid: p, kind: "node", app: "a", bind: "127.0.0.1"})
	}
	u := &ui{w: 90, h: 40, view: viewCards, rows: rows} // three cards per line
	for _, step := range []struct {
		key  string
		want int
	}{{"\x1b[C", 1}, {"j", 4}, {"j", 4}, {"k", 1}, {"\x1b[D", 0}} {
		if u.key(step.key); u.idx != step.want {
			t.Fatalf("%q: at %d, want %d", step.key, u.idx, step.want)
		}
	}
}
