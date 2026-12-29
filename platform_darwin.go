package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func listeners() ([]row, error) {
	out, err := run(5*time.Second, "netstat", "-anv", "-p", "tcp")
	if err != nil {
		return nil, err
	}
	return parseNetstat(out), nil
}

func processes(pids []int) map[int]proc {
	// ps exits 1 if a pid has just died; the rest is still valid.
	out, _ := run(5*time.Second, "ps", "-ww", "-o", "pid=,pcpu=,rss=,lstart=,command=", "-p", joinPids(pids))
	return parsePs(out)
}

func origins(pids []int) (cwd, host map[int]string) {
	cwd, host = map[int]string{}, map[int]string{}
	if all, err := run(5*time.Second, "ps", "-axww", "-o", "pid=,ppid=,command="); err == nil {
		parents := parseParents(all)
		for _, pid := range pids {
			host[pid] = hostApp(pid, parents)
		}
	}
	// lsof exits 1 when it may not read some process; the rest is still valid.
	out, _ := run(5*time.Second, "lsof", "-a", "-d", "cwd", "-p", joinPids(pids), "-Fpn")
	pid := 0
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "p") {
			pid, _ = strconv.Atoi(l[1:])
		} else if strings.HasPrefix(l, "n/") {
			cwd[pid] = l[1:]
		}
	}
	return cwd, host
}

func joinPids(pids []int) string {
	var s []string
	for _, p := range pids {
		s = append(s, strconv.Itoa(p))
	}
	return strings.Join(s, ",")
}

func started(pid int) string {
	out, _ := run(5*time.Second, "ps", "-o", "stat=,lstart=", "-p", strconv.Itoa(pid))
	f := strings.Fields(out)
	// A zombie has already exited; only its parent has not collected it yet.
	if len(f) < 6 || strings.HasPrefix(f[0], "Z") {
		return ""
	}
	return strings.Join(f[1:], " ")
}

func openURL(url string) error {
	_, err := run(10*time.Second, "open", url)
	return err
}

func openApp(path string) error {
	_, err := run(10*time.Second, "open", "-a", path)
	return err
}

func keepAwake() (*vigil, error) {
	// -w ends caffeinate with loca, even if loca is killed.
	c := exec.Command("caffeinate", "-d", "-i", "-m", "-u", "-s", "-w", strconv.Itoa(os.Getpid()))
	if err := c.Start(); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() { c.Wait(); close(done) }()
	return &vigil{func() { c.Process.Kill() }, done}, nil
}
