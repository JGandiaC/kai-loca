package main

import (
	"regexp"
	"strings"
	"testing"
)

var escapes = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

func TestFrameFitsAndKeepsSelectionVisible(t *testing.T) {
	rows := []row{
		{port: 5432, kind: "docker", app: strings.Repeat("nombre-largo-", 8), cid: "abc", bind: "*", cmd: "postgres:16", status: "Up 2 hours"},
		{port: 9, kind: "app", app: "Docker", pid: 9, bind: "*", engine: true},
	}
	for p := 3000; p < 3040; p++ {
		rows = append(rows, row{port: p, kind: "node", app: "shop/web", pid: p, bind: "127.0.0.1", cmd: "node server.js"})
	}
	defer useTheme(false)
	for mode := 0; mode < 2*viewCount; mode++ {
		useTheme(mode >= viewCount)
		checkFrames(t, rows, mode%viewCount)
	}
}

func checkFrames(t *testing.T, rows []row, view int) {
	t.Helper()
	for _, size := range [][2]int{{20, 8}, {40, 12}, {80, 24}, {100, 30}, {160, 50}} {
		u := &ui{rows: rows, view: view, w: size[0], h: size[1], tone: muted}
		for i := range rows {
			u.idx, u.sel = i, u.visible()[i].key()
			lines := u.frame()
			if len(lines) != u.h {
				t.Fatalf("%v: %d lines", size, len(lines))
			}
			shown := false
			for _, z := range u.zones {
				shown = shown || z.row == u.sel
				if z.y < 0 || z.y >= u.h || z.x+z.w > u.w {
					t.Fatalf("%v: button off screen: %+v", size, z)
				}
			}
			if !shown {
				t.Fatalf("%v: selected row %d is off screen", size, i)
			}
			for _, l := range lines {
				if n := width(escapes.ReplaceAllString(l, "")); n > u.w {
					t.Fatalf("%v: line is %d wide: %q", size, n, l)
				}
			}
		}
	}
}

func TestHintsMatchRow(t *testing.T) {
	u := &ui{w: 100}
	docker := escapes.ReplaceAllString(u.hints([]row{{cid: "abc"}}), "")
	process := escapes.ReplaceAllString(u.hints([]row{{pid: 7}}), "")
	engine := escapes.ReplaceAllString(u.hints([]row{{pid: 9, engine: true}}), "")
	if !strings.Contains(docker, "reiniciar") || strings.Contains(process, "reiniciar") || strings.Contains(engine, "parar") {
		t.Fatalf("%q %q %q", docker, process, engine)
	}
}
