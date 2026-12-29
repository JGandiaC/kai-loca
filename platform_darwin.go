package main

import (
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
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

func openURL(address string) error {
	_, err := run(10*time.Second, "open", address)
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

//go:embed window_darwin.js
var windowScript string

// openWindow uses the scripting that comes with macOS to show the page in a window of its own.
func openWindow(page string, _ <-chan struct{}) (closed <-chan struct{}, err error) {
	home, _, _ := strings.Cut(page, "#")
	c := exec.Command("osascript", "-l", "JavaScript", "-", page, home+"art/0-0")
	c.Stdin = strings.NewReader(windowScript)
	if err := c.Start(); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() {
		// It fails at once if the system does not allow it: any browser will do then.
		began := time.Now()
		if c.Wait() != nil && time.Since(began) < 3*time.Second && openURL(page) == nil {
			return
		}
		close(done)
	}()
	return done, nil
}

// widenPath looks for docker where an app opened from the Finder would not.
func widenPath() {
	home, _ := os.UserHomeDir()
	os.Setenv("PATH", os.Getenv("PATH")+":/usr/local/bin:/opt/homebrew/bin:"+home+"/.docker/bin")
}

// makeShortcut builds an app with a copy of loca inside, so it works wherever it is moved.
func makeShortcut() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	binary, err := os.ReadFile(exe)
	if err != nil {
		return "", err
	}
	app := filepath.Join(home, "Applications", "Loca.app")
	info := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Loca</string>
<key>CFBundleIdentifier</key><string>com.github.jgandiac.loca</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleExecutable</key><string>abrir</string>
<key>CFBundleIconFile</key><string>loca</string>
<key>LSUIElement</key><true/>
</dict></plist>
`
	return app, writeFiles(app+"/Contents", []file{
		{"Info.plist", []byte(info), 0o644},
		{"Resources/loca.icns", icns(), 0o644},
		{"MacOS/abrir", []byte("#!/bin/sh\nexec \"$(dirname \"$0\")/loca\" --window\n"), 0o755},
		{"MacOS/loca", binary, 0o755},
	})
}
