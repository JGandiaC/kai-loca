package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Everything comes from /proc, so not even ps is needed.

type socket struct {
	row
	inode string
}

func parseProcNet(out string) []socket {
	var list []socket
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 10 || f[3] != "0A" { // 0A is LISTEN
			continue
		}
		host, port, _ := strings.Cut(f[1], ":")
		raw, err := hex.DecodeString(host)
		n, err2 := strconv.ParseUint(port, 16, 16)
		if err != nil || err2 != nil {
			continue
		}
		// The kernel prints each 32-bit word of the address in host order.
		for i := 0; i+4 <= len(raw); i += 4 {
			binary.NativeEndian.PutUint32(raw[i:], binary.BigEndian.Uint32(raw[i:]))
		}
		addr, ok := netip.AddrFromSlice(raw)
		if ok {
			list = append(list, socket{row{port: int(n), bind: bindName(addr)}, f[9]})
		}
	}
	return list
}

var inodeOwner = map[string]int{} // 0 when it cannot be seen

func listeners() ([]row, error) {
	var found []socket
	var failed error
	for _, f := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		b, err := os.ReadFile(f)
		if err != nil && !errors.Is(err, os.ErrNotExist) { // no tcp6 without IPv6
			failed = err
		}
		found = append(found, parseProcNet(string(b))...)
	}
	if found == nil && failed != nil {
		return nil, failed
	}
	// Looking through every open file is the costly part: only when a socket is new or lost its owner.
	fresh, stale := map[string]int{}, false
	for _, s := range found {
		pid, known := inodeOwner[s.inode]
		if !known || pid != 0 && started(pid) == "" {
			stale = true
		}
		fresh[s.inode] = pid
	}
	if stale {
		for k := range fresh {
			fresh[k] = 0
		}
		findOwners(fresh)
	}
	inodeOwner = fresh
	var rows []row
	seen := map[string]int{}
	for _, s := range found {
		s.pid = fresh[s.inode]
		rows = addRow(rows, seen, s.row)
	}
	return rows, nil
}

func findOwners(owner map[string]int) {
	dirs, _ := filepath.Glob("/proc/[0-9]*")
	for _, d := range dirs {
		pid, _ := strconv.Atoi(filepath.Base(d))
		fds, err := os.ReadDir(d + "/fd")
		if err != nil {
			continue
		}
		for _, fd := range fds {
			link, _ := os.Readlink(d + "/fd/" + fd.Name())
			inode, ok := strings.CutPrefix(link, "socket:[")
			if !ok {
				continue
			}
			inode = strings.TrimSuffix(inode, "]")
			// Workers share the socket of their parent: the oldest is the one to act on.
			if p, wanted := owner[inode]; wanted && (p == 0 || pid < p) {
				owner[inode] = pid
			}
		}
	}
}

const ticks = 100 // USER_HZ, the same on every Linux architecture Go supports

var bootTime = sync.OnceValue(func() time.Time {
	b, _ := os.ReadFile("/proc/stat")
	_, after, _ := strings.Cut(string(b), "\nbtime ")
	line, _, _ := strings.Cut(after, "\n")
	s, _ := strconv.ParseInt(strings.TrimSpace(line), 10, 64)
	return time.Unix(s, 0)
})

// stat returns the fields of /proc/pid/stat after the name, which may contain spaces.
func stat(pid int) []string {
	b, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	i := bytes.LastIndexByte(b, ')')
	if i < 0 {
		return nil
	}
	if f := strings.Fields(string(b[i+1:])); len(f) > 21 && f[0] != "Z" {
		return f
	}
	return nil
}

func bornAt(f []string) time.Time {
	n, _ := strconv.ParseInt(f[19], 10, 64)
	return bootTime().Add(time.Duration(n) * time.Second / ticks)
}

func started(pid int) string {
	f := stat(pid)
	if f == nil {
		return ""
	}
	return bornAt(f).Format(startLayout)
}

func processes(pids []int) map[int]proc {
	ps := map[int]proc{}
	for _, pid := range pids {
		f := stat(pid)
		if f == nil {
			continue
		}
		dir := "/proc/" + strconv.Itoa(pid)
		cmd, _ := os.ReadFile(dir + "/cmdline")
		text := strings.TrimSpace(clean(string(bytes.ReplaceAll(cmd, []byte{0}, []byte{' '}))))
		if text == "" {
			name, _ := os.ReadFile(dir + "/comm")
			text = strings.TrimSpace(clean(string(name)))
		}
		user, _ := strconv.ParseInt(f[11], 10, 64)
		system, _ := strconv.ParseInt(f[12], 10, 64)
		pages, _ := strconv.ParseUint(f[21], 10, 64)
		born := bornAt(f)
		start := born.Format(startLayout)
		ps[pid] = proc{
			cpu:   cpuPercent(strconv.Itoa(pid)+"|"+start, time.Duration(user+system)*time.Second/ticks, born),
			mem:   megabytes(pages * uint64(os.Getpagesize())),
			start: start,
			cmd:   text,
		}
	}
	return ps
}

// origins knows no app to bring to the front: Linux desktops have no common way to do it.
func origins(pids []int) (cwd, host map[int]string) {
	cwd = map[int]string{}
	for _, pid := range pids {
		if dir, err := os.Readlink("/proc/" + strconv.Itoa(pid) + "/cwd"); err == nil {
			cwd[pid] = dir
		}
	}
	return cwd, nil
}

func openURL(url string) error {
	_, err := run(10*time.Second, "xdg-open", url)
	return err
}

func openApp(string) error { return errors.ErrUnsupported }

func keepAwake() (*vigil, error) {
	// cat waits on a pipe held by loca, so the lock ends with loca, even if loca is killed.
	c := exec.Command("systemd-inhibit", "--what=idle:sleep", "--who=loca", "--why=En vela", "cat")
	hold, err := c.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := c.Start(); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() { c.Wait(); close(done) }()
	stop := make(chan struct{})
	// Only X11 lets a program move the pointer; under Wayland there is no common way.
	nudge := func() bool {
		if os.Getenv("XDG_SESSION_TYPE") == "wayland" || os.Getenv("DISPLAY") == "" {
			return false
		}
		_, err := run(5*time.Second, "xdotool", "mousemove_relative", "--", "1", "0", "mousemove_relative", "--", "-1", "0")
		return err == nil
	}
	idle := func() time.Duration { return nudgeAfter } // unknown without another tool; one pixel does not bother
	return &vigil{func() { close(stop); hold.Close() }, done, stayPresent(stop, idle, nudge), make(chan struct{})}, nil
}

// openWindow asks a browser for a window without tabs or address bar; without one that can, any browser.
func openWindow(page string, asked <-chan struct{}) (closed <-chan struct{}, shut func(), err error) {
	for _, b := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "microsoft-edge", "brave-browser"} {
		if exe, err := exec.LookPath(b); err == nil {
			c := exec.Command(exe, "--app="+page, "--window-size=720,820", "--no-first-run", "--no-default-browser-check")
			detach(c)
			if opens(c, asked) {
				return nil, func() {}, nil
			}
		}
	}
	return nil, func() {}, openURL(page)
}

func widenPath() {}

// makeShortcut adds loca to the applications menu.
func makeShortcut() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		data = filepath.Join(home, ".local", "share")
	}
	icon := filepath.Join(data, "icons", "loca.png")
	quoted := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", "$", `\\$`, "%", "%%").Replace(exe)
	entry := "[Desktop Entry]\nType=Application\nName=Loca\nComment=Qué hay en marcha en este ordenador\n" +
		`Exec="` + quoted + `" --window` + "\nIcon=" + icon + "\nTerminal=false\nCategories=Utility;\n"
	return filepath.Join(data, "applications", "loca.desktop"), writeFiles(data, []file{
		{"icons/loca.png", icon256(), 0o644},
		{"applications/loca.desktop", []byte(entry), 0o644},
	})
}

func insideApp() bool { return false }

// scopeRe finds the application in the group systemd gives it: app-gnome-org.mozilla.firefox-1234.scope
var scopeRe = regexp.MustCompile(`/app-(?:(?:gnome|KDE|kde|flatpak|dbus)-)?([^/]+?)(?:[-@][0-9a-f]+)?\.(?:scope|service)`)

func scopeName(cgroup string) (id, name string) {
	m := scopeRe.FindStringSubmatch(cgroup)
	if m == nil {
		return "", ""
	}
	name = strings.ReplaceAll(m[1], `\x2d`, "-")
	if i := strings.LastIndex(name, "."); i >= 0 && strings.Count(name, ".") > 1 { // org.mozilla.firefox
		name = name[i+1:]
	}
	return m[0], clean(name)
}

// opened lists the applications of the desktop, where systemd tells them apart, and what was started from a terminal.
func opened() []running {
	dirs, _ := filepath.Glob("/proc/[0-9]*")
	me := uint32(os.Getuid())
	ps := map[int]terminalProc{}
	scopes := map[string]running{}
	for _, d := range dirs {
		info, err := os.Stat(d)
		if err != nil {
			continue
		}
		if owner, ok := info.Sys().(*syscall.Stat_t); !ok || owner.Uid != me {
			continue
		}
		pid, _ := strconv.Atoi(filepath.Base(d))
		f := stat(pid)
		if f == nil {
			continue
		}
		if f[4] != "0" { // it has a terminal
			ppid, _ := strconv.Atoi(f[1])
			name, _ := os.ReadFile(d + "/comm")
			ps[pid] = terminalProc{ppid, strings.TrimSpace(string(name))}
		}
		group, _ := os.ReadFile(d + "/cgroup")
		if id, name := scopeName(string(group)); id != "" {
			// The first process of the group is the application; the rest are its helpers.
			if first, ok := scopes[id]; !ok || pid < first.pid {
				scopes[id] = running{pid, name, true}
			}
		}
	}
	list := fromTerminal(ps)
	for _, r := range scopes {
		list = append(list, r)
	}
	return list
}

func closeApp(pid int) error { return terminate(pid, false) }
