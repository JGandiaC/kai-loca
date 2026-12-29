package main

import (
	"bufio"
	_ "embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

var appRecord = regexp.MustCompile(`(?s)bundle path="([^"]*)"\n[^)]*?pid = (\d+) type="Foreground"`)

func parseApps(out string) []running {
	var list []running
	for _, record := range strings.Split(out, "\n\n") {
		m := appRecord.FindStringSubmatch(record)
		if m == nil || strings.HasPrefix(m[1], "/System/Library/") || m[1] == "" {
			continue // the Finder is always there; without a bundle, it is a window of loca
		}
		pid, _ := strconv.Atoi(m[2])
		list = append(list, running{pid, appName(m[1]), true})
	}
	return list
}

// opened lists the applications in the Dock and what was started from a terminal.
func opened() []running {
	apps := make(chan []running)
	go func() {
		out, _ := run(5*time.Second, "lsappinfo", "list")
		apps <- parseApps(out)
	}()
	out, _ := run(5*time.Second, "ps", "-axww", "-o", "pid=,ppid=,tty=,comm=")
	ps := map[int]terminalProc{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 4 || f[2] == "??" {
			continue
		}
		pid, _ := strconv.Atoi(f[0])
		ppid, _ := strconv.Atoi(f[1])
		ps[pid] = terminalProc{ppid, strings.Join(f[3:], " ")}
	}
	return append(<-apps, fromTerminal(ps)...)
}

// closeApp asks an application to quit as its menu does, so it can offer to save.
func closeApp(pid int) error {
	out, err := run(10*time.Second, "osascript", "-l", "JavaScript", "-e",
		"ObjC.import('AppKit'); const a = $.NSRunningApplication.runningApplicationWithProcessIdentifier("+strconv.Itoa(pid)+"); a.isNil() ? 'no' : String(a.terminate)")
	if err == nil && strings.TrimSpace(out) == "no" {
		err = errors.New("ya no está abierta")
	}
	return err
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

	present := make(chan bool, 1)
	n := exec.Command("osascript", "-l", "JavaScript", "-")
	n.Stdin = strings.NewReader(nudgeScript)
	out, err := n.StdoutPipe()
	if err == nil {
		err = n.Start()
	}
	if err != nil {
		present <- false
		return &vigil{func() { c.Process.Kill() }, done, present, make(chan struct{})}, nil
	}
	go func() {
		last := ""
		for lines := bufio.NewScanner(out); lines.Scan(); {
			if s := lines.Text(); s != last {
				last = s
				select {
				case present <- s == "yes":
				case <-done:
				}
			}
		}
		n.Wait()
	}()
	return &vigil{func() { c.Process.Kill(); n.Process.Kill() }, done, present, make(chan struct{})}, nil
}

//go:embed vigil_darwin.js
var nudgeScript string

//go:embed window_darwin.js
var windowScript string

// openWindow uses the scripting that comes with macOS to show the page in a window of its own.
func openWindow(page string, _ <-chan struct{}) (closed <-chan struct{}, shut func(), err error) {
	home, _, _ := strings.Cut(page, "#")
	c := exec.Command("osascript", "-l", "JavaScript", "-", page, home+"art/0-0")
	c.Stdin = strings.NewReader(windowScript)
	if err := c.Start(); err != nil {
		return nil, nil, err
	}
	done := make(chan struct{})
	go func() {
		began := time.Now()
		// It fails at once if the system does not allow it: any browser will do then.
		if c.Wait() != nil && time.Since(began) < 3*time.Second && openURL(page) == nil {
			return
		}
		close(done)
	}()
	return done, func() { c.Process.Kill() }, nil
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
<key>CFBundleExecutable</key><string>loca</string>
<key>CFBundleIconFile</key><string>loca</string>
<key>LSUIElement</key><true/>
</dict></plist>
`
	// An older copy may be running: replacing the file, not writing on it, leaves that one alone.
	os.Remove(app + "/Contents/MacOS/loca")
	err = writeFiles(app+"/Contents", []file{
		{"Info.plist", []byte(info), 0o644},
		{"Resources/loca.icns", icns(), 0o644},
		{"MacOS/loca", binary, 0o755},
	})
	if err == nil {
		// Signed for this Mac only: it lets macOS remember the permissions given to the app.
		_, err = run(30*time.Second, "codesign", "--force", "--sign", "-", app)
	}
	return app, err
}

// insideApp tells whether loca was opened as an app, with no terminal around.
func insideApp() bool {
	exe, _ := os.Executable()
	return strings.HasSuffix(filepath.Dir(exe), ".app/Contents/MacOS")
}
