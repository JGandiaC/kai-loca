package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestLogsStayInsideThePanel(t *testing.T) {
	r := row{port: 1, cid: "abc", app: "db", kind: "docker", bind: "127.0.0.1"}
	u := &ui{w: 60, h: 20, rows: []row{r}, log: &logView{row: r, cancel: func() {}}}
	for i := 0; i < 100; i++ {
		u.log.lines = append(u.log.lines, fmt.Sprintf("línea %d %s", i, strings.Repeat("x", 80)))
	}
	see := func() string {
		lines := u.frame()
		if len(lines) != u.h {
			t.Fatalf("%d lines", len(lines))
		}
		for _, l := range lines {
			if n := width(escapes.ReplaceAllString(l, "")); n > u.w {
				t.Fatalf("%d wide", n)
			}
		}
		return escapes.ReplaceAllString(strings.Join(lines, "\n"), "")
	}
	if s := see(); !strings.Contains(s, "línea 99 ") || !strings.Contains(s, "en directo") {
		t.Fatal("must follow the end:\n" + s)
	}
	for i := 0; i < 50; i++ {
		u.key("k")
	}
	if s := see(); !strings.Contains(s, "línea 49 ") || strings.Contains(s, "línea 99 ") {
		t.Fatal("must scroll:\n" + s)
	}
	u.key("r")
	if u.confirm == nil || u.log == nil {
		t.Fatal("restarting must ask without leaving the logs")
	}
	u.key("n")
	u.key("q")
	if u.log != nil || u.quit {
		t.Fatal("q must go back to the panel")
	}
}

func TestLogColoursAreDropped(t *testing.T) {
	if got := clean(sgrRe.ReplaceAllString("\x1b[1;31merror\x1b[0m \x1b]0;titulo\x07fin", "")); got != "error fin" {
		t.Fatalf("%q", got)
	}
}
