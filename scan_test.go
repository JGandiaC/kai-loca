package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseNetstat(t *testing.T) {
	rows := parseNetstat(`tcp4 0 0 127.0.0.1.3000 *.* LISTEN 0 0 131072 131072 40521 0 00100
tcp6 0 0 *.5000 *.* LISTEN 0 0 131072 131072 Control Center:446 0 00100
tcp4 0 0 127.0.0.1.5000 *.* LISTEN 0 0 131072 131072 446 0 00100
tcp6 0 0 fe80::aede:48ff:.49167 *.* LISTEN 0 0 131072 131072 112 0 00180
tcp4 0 0 127.0.0.1.3000 127.0.0.1.9 ESTABLISHED 0 0 131072 131072 7 0 00100
`)
	want := []row{{port: 3000, pid: 40521, bind: "127.0.0.1"}, {port: 5000, pid: 446, bind: "*,127.0.0.1"}}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("got %+v", rows)
	}
}

func TestDockerNamesContainerAndHidesEngine(t *testing.T) {
	d := parseDocker("abc\tshop-db\tpostgres:16\t0.0.0.0:5432->5432/tcp, [::]:5432->5432/tcp, 9000/tcp, 127.0.0.1:53->53/udp, 0.0.0.0:80-81->80-81/tcp\tshop\tUp 2 hours\n")
	if len(d) != 3 || d[0].port != 5432 || d[0].bind != "*" || d[2].port != 81 {
		t.Fatalf("got %+v", d)
	}
	ps := map[int]proc{
		9: {cmd: "/Applications/Docker.app/Contents/MacOS/com.docker.backend services"},
		8: {cmd: "node server.js"},
	}
	got := merge([]row{{port: 5432, pid: 9}, {port: 5432, pid: 8}, {port: 7777, pid: 9}}, ps, d, nil)
	var names []string
	for _, r := range got {
		names = append(names, r.app)
	}
	if !reflect.DeepEqual(names, []string{"shop-db", "shop-db", "shop-db", "node", "Docker"}) &&
		!reflect.DeepEqual(names, []string{"shop-db", "shop-db", "node", "shop-db", "Docker"}) {
		t.Fatalf("got %v", names)
	}
	u := &ui{}
	u.ask(got[4], stop)
	if u.confirm != nil {
		t.Fatal("the Docker engine must not be stoppable")
	}
}

func TestIdentify(t *testing.T) {
	root := filepath.ToSlash(t.TempDir())
	repo := root + "/shop"
	if err := os.MkdirAll(repo+"/.git", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][4]string{
		{"next-server (v15)", repo + "/web/.next/standalone", "next-server", "shop/web"},
		{"/x/Python.app/Contents/MacOS/Python -m uvicorn", repo, "python", "shop"},
		{"/Applications/Visual Studio Code.app/Contents/Frameworks/Code Helper.app/x", "/", "app", "Visual Studio Code"},
		{"/usr/libexec/rapportd", "/", "sistema", "rapportd"},
		{"claude", root, "claude", "claude"},
	} {
		if kind, app := identify(c[0], c[1], root); kind != c[2] || app != c[3] {
			t.Errorf("%s: got %s %s", c[0], kind, app)
		}
	}
}

func TestSplitKeys(t *testing.T) {
	if got, _ := splitKeys("\x1b[A\x1b[3~jñ\x1b"); !reflect.DeepEqual(got, []string{"\x1b[A", "\x1b[3~", "j", "ñ", "\x1b"}) {
		t.Fatalf("got %q", got)
	}
}

func TestOpenedWithoutPort(t *testing.T) {
	ps := map[int]terminalProc{1: {0, "-zsh"}, 2: {1, "node"}, 3: {2, "esbuild"}, 4: {1, "/bin/bash"}, 5: {4, "python3"}}
	if got := fromTerminal(ps); !reflect.DeepEqual(got, []running{{pid: 2}, {pid: 5}}) {
		t.Fatalf("got %+v", got)
	}
	alive := map[int]proc{7: {cmd: "/Applications/A.app/Contents/MacOS/A", start: "x"}, 8: {cmd: "/Applications/B.app/Contents/MacOS/B", start: "x"}, 2: {cmd: "node w.js", start: "x"}}
	list := []running{{7, "A", true}, {8, "B", true}, {2, "", false}, {99, "Gone", true}}
	rows := merge(withOpened([]row{{port: 80, pid: 7, bind: "*"}}, list, alive), alive, parseDocker("abc\tworker\timg\t9000/tcp\t\tUp\n"), nil)
	var got []string
	for _, r := range rows {
		got = append(got, r.portText()+" "+r.app+" "+groupName(group(r)))
	}
	want := []string{"80 A Apps abiertas", "- B Apps abiertas", "- node Procesos", "- worker Contenedores"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}
