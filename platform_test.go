package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain also plays the service that TestRealProcess looks for and stops.
func TestMain(m *testing.M) {
	if os.Getenv("LOCA_TEST_SERVICE") != "" {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			os.Exit(1)
		}
		fmt.Println(l.Addr().(*net.TCPAddr).Port)
		l.Accept()
	}
	os.Exit(m.Run())
}

func TestRealProcess(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mi-api")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(os.Args[0], "un argumento")
	c.Dir, c.Env = dir, append(os.Environ(), "LOCA_TEST_SERVICE=1")
	out, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	// Not collected until the end, so on Unix the process stays a zombie after the signal.
	defer c.Wait()
	defer c.Process.Kill()
	port := 0
	if line, _ := bufio.NewReader(out).ReadString('\n'); line != "" {
		fmt.Sscan(line, &port)
	}

	s := &scanner{}
	find := func() (row, bool) {
		rows, err := s.scan(false)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if r.port == port {
				return r, true
			}
		}
		return row{}, false
	}
	r, ok := find()
	if !ok {
		t.Fatalf("port %d not found", port)
	}
	if r.pid != c.Process.Pid || r.bind != "127.0.0.1" || r.app != "mi-api" || !strings.Contains(r.cmd, "un argumento") || r.start == "" || r.cpu == "" || r.mem == "" || startedAt(r.start) == r.start {
		t.Errorf("got %+v", r)
	}

	other := r
	other.start = "otro"
	if killProcess(other, true) == nil {
		t.Fatal("must refuse a reused pid")
	}
	if err := killProcess(r, true); err != nil {
		t.Fatal(err)
	}
	if _, ok := find(); ok {
		t.Error("still listed after being stopped")
	}
}

func TestStaysAwake(t *testing.T) {
	v, err := keepAwake()
	if err != nil {
		t.Skip("not available here:", err)
	}
	v.stop()
	if v.done != nil {
		<-v.done
	}
}
