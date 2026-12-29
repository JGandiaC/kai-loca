package main

import (
	"strings"
	"testing"
	"time"
)

func TestEffectsStopByThemselves(t *testing.T) {
	now := time.Now()
	u := &ui{w: 80, h: 24, rows: []row{{port: 1}}, fx: effects{on: true, now: now, trail: map[string]time.Time{}, born: map[string]time.Time{}}}
	u.markBorn([]row{{port: 1}, {port: 2}})
	if len(u.fx.born) != 1 || !u.animating() {
		t.Fatal("a new service must glow")
	}
	u.fx.born, u.busy, u.msg = map[string]time.Time{}, 1, "Parando"
	u.fx.reveal = now.Add(-time.Minute)
	if !u.animating() || u.statusText() == " Parando" {
		t.Fatal("a running action must show progress")
	}
	u.busy = 0
	u.fx.born["x"] = now
	u.eco = true
	if u.animating() {
		t.Fatal("eco mode must not animate")
	}
	u.eco = false
	u.fx.now = now.Add(time.Minute)
	if u.animating() || len(u.fx.born) != 0 {
		t.Fatal("effects must end, or the panel never idles")
	}
}

func TestQuitHintAlwaysVisible(t *testing.T) {
	for w := 12; w < 120; w++ {
		if got := escapes.ReplaceAllString((&ui{w: w}).hints([]row{{cid: "abc"}}), ""); !strings.Contains(got, "q salir") || width(got) > w {
			t.Fatalf("%d: %q", w, got)
		}
	}
}
