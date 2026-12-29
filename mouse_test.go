package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func press(u *ui, z zone) { u.key(fmt.Sprintf("\x1b[<0;%d;%dM", z.x+1, z.y+1)) }

func find(t *testing.T, u *ui, key, row string) zone {
	t.Helper()
	u.frame()
	for _, z := range u.zones {
		if z.key == key && z.row == row {
			return z
		}
	}
	t.Fatalf("no button for %q %q", key, row)
	return zone{}
}

func TestMouse(t *testing.T) {
	rows := []row{{port: 1, pid: 11, kind: "node", app: "a", bind: "127.0.0.1"}, {port: 2, pid: 12, kind: "node", app: "b", bind: "127.0.0.1"}}
	u := &ui{w: 120, h: 30, rows: rows, mouseOn: true, history: map[string][]float64{}}
	press(u, find(t, u, "", rows[1].key()))
	if u.sel != rows[1].key() {
		t.Fatal("a click must select the row")
	}
	u.key("\x1b[<64;1;1M")
	if u.sel != rows[0].key() {
		t.Fatal("the wheel must move the selection")
	}

	confirmed := false
	press(u, find(t, u, "x", ""))
	if u.confirm == nil {
		t.Fatal("the button must ask first")
	}
	u.confirm = func() { confirmed = true }
	press(u, find(t, u, "s", ""))
	if confirmed || u.confirm == nil {
		t.Fatal("a double click must not confirm")
	}
	u.asked = time.Now().Add(-time.Second)
	press(u, zone{x: 50, y: 10})
	if u.confirm == nil {
		t.Fatal("a click elsewhere must not answer")
	}
	press(u, find(t, u, "s", ""))
	if !confirmed {
		t.Fatal("the button must confirm")
	}
}

func TestSheetScrollsToTheEnd(t *testing.T) {
	r := row{port: 1, pid: 11, kind: "node", app: "a", bind: "127.0.0.1", cwd: "/x", cmd: strings.Repeat("y", 300) + "FIN"}
	u := &ui{w: 40, h: 16, rows: []row{r}, info: &r}
	u.frame()
	for i := 0; i < 50; i++ {
		u.key("j")
	}
	if !strings.Contains(strings.Join(u.frame(), ""), "FIN") || u.info == nil {
		t.Fatal("the whole command must be reachable")
	}
}

func TestSplitMouseReport(t *testing.T) {
	keys, rest := splitKeys("j\x1b[<35;10")
	if len(keys) != 1 || rest != "\x1b[<35;10" {
		t.Fatalf("%q %q", keys, rest)
	}
	if keys, rest = splitKeys(rest + ";5M"); len(keys) != 1 || keys[0] != "\x1b[<35;10;5M" || rest != "" {
		t.Fatalf("%q %q", keys, rest)
	}
}
