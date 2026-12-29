package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"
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
	u.ask(got[4], "parar", "stop")
	if u.confirm != nil {
		t.Fatal("the Docker engine must not be stoppable")
	}
}

func TestIdentify(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "shop")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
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
	if got := splitKeys("\x1b[A\x1b[3~jñ\x1b"); !reflect.DeepEqual(got, []string{"\x1b[A", "\x1b[3~", "j", "ñ", "\x1b"}) {
		t.Fatalf("got %q", got)
	}
}

func TestKillProcess(t *testing.T) {
	c := exec.Command("sleep", "60")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	// Not collected until the end, so the process stays a zombie after the signal.
	defer c.Wait()
	defer c.Process.Kill()
	if err := killProcess(row{pid: c.Process.Pid, start: "otro"}, false); err == nil {
		t.Fatal("must refuse a reused pid")
	}
	out, err := run(5*time.Second, "ps", "-o", "pid=,pcpu=,rss=,lstart=,command=", "-p", strconv.Itoa(c.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	if err := killProcess(row{pid: c.Process.Pid, start: parsePs(out)[c.Process.Pid].start}, false); err != nil {
		t.Fatal(err)
	}
}
