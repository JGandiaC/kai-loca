package main

import (
	"encoding/binary"
	"errors"
	"net/netip"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

// Everything comes from the Windows API: its commands are slow and their text depends on the language.

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	ntdll    = syscall.NewLazyDLL("ntdll.dll")
	iphlpapi = syscall.NewLazyDLL("iphlpapi.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")

	getTCPTable       = iphlpapi.NewProc("GetExtendedTcpTable")
	queryProcess      = ntdll.NewProc("NtQueryInformationProcess")
	readMemory        = kernel32.NewProc("ReadProcessMemory")
	imageName         = kernel32.NewProc("QueryFullProcessImageNameW")
	memoryInfo        = kernel32.NewProc("K32GetProcessMemoryInfo")
	setConsoleMode    = kernel32.NewProc("SetConsoleMode")
	screenBufferInfo  = kernel32.NewProc("GetConsoleScreenBufferInfo")
	consoleProcesses  = kernel32.NewProc("GetConsoleProcessList")
	freeConsole       = kernel32.NewProc("FreeConsole")
	tickCount         = kernel32.NewProc("GetTickCount")
	enumWindows       = user32.NewProc("EnumWindows")
	isVisible         = user32.NewProc("IsWindowVisible")
	titleLength       = user32.NewProc("GetWindowTextLengthW")
	ownerWindow       = user32.NewProc("GetWindow")
	windowProcess     = user32.NewProc("GetWindowThreadProcessId")
	windowAttribute   = dwmapi.NewProc("DwmGetWindowAttribute")
	lastInput         = user32.NewProc("GetLastInputInfo")
	sendInput         = user32.NewProc("SendInput")
	setExecutionState = kernel32.NewProc("SetThreadExecutionState")
)

func listeners() ([]row, error) {
	var rows []row
	seen := map[string]int{}
	for _, family := range []uintptr{syscall.AF_INET, syscall.AF_INET6} {
		table, err := tcpTable(family)
		if err != nil {
			return nil, err
		}
		for _, r := range parseTCPTable(table, family == syscall.AF_INET6) {
			rows = addRow(rows, seen, r)
		}
	}
	return rows, nil
}

func tcpTable(family uintptr) ([]byte, error) {
	const listenersWithPid, tooSmall = 3, 122
	buf := make([]byte, 16<<10)
	for {
		size := uint32(len(buf))
		code, _, _ := getTCPTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, family, listenersWithPid, 0)
		switch code {
		case 0:
			return buf, nil
		case tooSmall:
			buf = make([]byte, size+4096) // it may grow between calls
		default:
			return nil, syscall.Errno(code)
		}
	}
}

// parseTCPTable reads a MIB_TCPTABLE_OWNER_PID or its IPv6 twin.
func parseTCPTable(b []byte, v6 bool) []row {
	size, addr, port, pid := 24, 4, 8, 20
	if v6 {
		size, addr, port, pid = 56, 0, 20, 52
	}
	var rows []row
	for i := 0; i < int(binary.LittleEndian.Uint32(b)) && 4+(i+1)*size <= len(b); i++ {
		e := b[4+i*size:]
		ip := netip.AddrFrom4([4]byte(e[addr : addr+4]))
		if v6 {
			ip = netip.AddrFrom16([16]byte(e[addr : addr+16]))
		}
		rows = append(rows, row{bind: bindName(ip), port: int(binary.BigEndian.Uint16(e[port:])), pid: int(binary.LittleEndian.Uint32(e[pid:]))})
	}
	return rows
}

const (
	queryLimited = 0x1000
	queryFull    = 0x0400
	vmRead       = 0x0010
)

func open(pid int, access uint32) (syscall.Handle, error) {
	return syscall.OpenProcess(access, false, uint32(pid))
}

// times returns when a process started and the CPU it has used. It fails if it has exited.
func times(h syscall.Handle) (born time.Time, used time.Duration, ok bool) {
	var created, exited, kernel, user syscall.Filetime
	if syscall.GetProcessTimes(h, &created, &exited, &kernel, &user) != nil || exited.Nanoseconds() > 0 && exited.HighDateTime != 0 {
		return
	}
	span := func(f syscall.Filetime) time.Duration {
		return time.Duration(int64(f.HighDateTime)<<32|int64(f.LowDateTime)) * 100
	}
	return time.Unix(0, created.Nanoseconds()), span(kernel) + span(user), true
}

func started(pid int) string {
	h, err := open(pid, queryLimited)
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	born, _, ok := times(h)
	if !ok {
		return ""
	}
	return born.Format(startLayout)
}

func processes(pids []int) map[int]proc {
	ps := map[int]proc{}
	windir := strings.ToLower(filepath.ToSlash(os.Getenv("SystemRoot"))) + "/"
	for _, pid := range pids {
		if p, ok := inspect(pid, windir); ok {
			ps[pid] = p
		}
	}
	if len(ps) < len(pids) {
		// Protected processes only tell their name.
		names := processNames()
		for _, pid := range pids {
			if _, ok := ps[pid]; !ok && names[pid] != "" {
				ps[pid] = proc{cmd: names[pid], system: true}
			}
		}
	}
	return ps
}

func inspect(pid int, windir string) (proc, bool) {
	h, err := open(pid, queryLimited)
	if err != nil {
		return proc{}, false
	}
	defer syscall.CloseHandle(h)
	born, used, ok := times(h)
	name := make([]uint16, 1024)
	n := uint32(len(name))
	if done, _, _ := imageName.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&n))); done == 0 || !ok {
		return proc{}, false
	}
	exe := filepath.ToSlash(syscall.UTF16ToString(name[:n]))
	start := born.Format(startLayout)
	p := proc{
		cpu:    cpuPercent(strconv.Itoa(pid)+"|"+start, used, born),
		start:  start,
		cmd:    clean(strings.TrimSpace(exeName(exe) + " " + arguments(commandLine(h)))),
		system: strings.HasPrefix(strings.ToLower(exe), windir),
	}
	var m struct {
		size, faults uint32
		peak, used   uintptr
		rest         [6]uintptr
	}
	m.size = uint32(unsafe.Sizeof(m))
	if done, _, _ := memoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&m)), uintptr(m.size)); done != 0 {
		p.mem = megabytes(uint64(m.used))
	}
	return p, true
}

func exeName(file string) string {
	name := path.Base(file)
	if strings.EqualFold(path.Ext(name), ".exe") {
		name = name[:len(name)-4]
	}
	return strings.ReplaceAll(name, " ", "-")
}

// arguments drops the program, quoted or not, from a command line.
func arguments(line string) string {
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, `"`) {
		_, rest, _ := strings.Cut(line[1:], `"`)
		return strings.TrimSpace(rest)
	}
	_, rest, _ := strings.Cut(line, " ")
	return strings.TrimSpace(rest)
}

func commandLine(h syscall.Handle) string {
	const info, header = 60, 16 // a UNICODE_STRING, followed by its text
	buf := make([]byte, 1<<16+header)
	var n uint32
	if status, _, _ := queryProcess.Call(uintptr(h), info, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n))); status != 0 {
		return ""
	}
	size := int(binary.LittleEndian.Uint16(buf))
	return decodeUTF16(buf[header:min(header+size, len(buf))])
}

func decodeUTF16(b []byte) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[2*i:])
	}
	return string(utf16.Decode(u))
}

func processNames() map[int]string {
	names := map[int]string{}
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return names
	}
	defer syscall.CloseHandle(snap)
	e := syscall.ProcessEntry32{}
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		names[int(e.ProcessID)] = clean(exeName(syscall.UTF16ToString(e.ExeFile[:])))
	}
	return names
}

// origins knows no app to bring to the front: Windows does not let a console program do it reliably.
func origins(pids []int) (cwd, host map[int]string) {
	cwd = map[int]string{}
	windir := strings.ToLower(filepath.ToSlash(os.Getenv("SystemRoot")))
	for _, pid := range pids {
		dir := strings.TrimSuffix(filepath.ToSlash(workingDir(pid)), "/")
		if dir != "" && !strings.HasPrefix(strings.ToLower(dir), windir) {
			cwd[pid] = dir
		}
	}
	return cwd, nil
}

// workingDir reads the folder from the parameters block of a 64-bit process; there is no API for it.
func workingDir(pid int) string {
	const parameters, currentDir = 0x20, 0x38
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return ""
	}
	h, err := open(pid, queryFull|vmRead)
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	var basic [6]uintptr // the second is the address of the process block
	var n uint32
	if status, _, _ := queryProcess.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&basic[0])), unsafe.Sizeof(basic), uintptr(unsafe.Pointer(&n))); status != 0 {
		return ""
	}
	read := func(at uintptr, b []byte) bool {
		done, _, _ := readMemory.Call(uintptr(h), at, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0)
		return done != 0
	}
	ptr, str := make([]byte, 8), make([]byte, 16)
	if basic[1] == 0 || !read(basic[1]+parameters, ptr) {
		return ""
	}
	if !read(uintptr(binary.LittleEndian.Uint64(ptr))+currentDir, str) {
		return ""
	}
	text := make([]byte, binary.LittleEndian.Uint16(str))
	if len(text) == 0 || !read(uintptr(binary.LittleEndian.Uint64(str[8:])), text) {
		return ""
	}
	return decodeUTF16(text)
}

func terminate(pid int, force bool) error {
	if !force {
		// Without /F it asks the windows of the program to close. Console programs have none.
		if _, err := run(10*time.Second, "taskkill", "/PID", strconv.Itoa(pid)); err != nil {
			return errors.New("no admite un cierre limpio; usa K para forzar")
		}
		return nil
	}
	h, err := open(pid, syscall.PROCESS_TERMINATE)
	if err == nil {
		defer syscall.CloseHandle(h)
		err = syscall.TerminateProcess(h, 1)
	}
	if err == syscall.ERROR_ACCESS_DENIED {
		return errDenied
	}
	return err
}

func openURL(url string) error {
	_, err := run(10*time.Second, "rundll32", "url.dll,FileProtocolHandler", url)
	return err
}

func openApp(string) error { return errors.ErrUnsupported }

func keepAwake() (*vigil, error) {
	const continuous, system, display = 0x80000000, 1, 2
	stop, result := make(chan struct{}), make(chan error)
	go func() {
		// The request belongs to the thread that makes it, and ends with it.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if old, _, err := setExecutionState.Call(continuous | system | display); old == 0 {
			result <- err
			return
		}
		result <- nil
		<-stop
		setExecutionState.Call(continuous)
	}()
	if err := <-result; err != nil {
		return nil, err
	}
	return &vigil{func() { close(stop) }, nil, stayPresent(stop, idleTime, nudge), make(chan struct{})}, nil
}

// idleTime is how long the person has not touched the keyboard or the mouse.
func idleTime() time.Duration {
	info := struct{ size, tick uint32 }{size: 8}
	if ok, _, _ := lastInput.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		return nudgeAfter
	}
	now, _, _ := tickCount.Call()
	return time.Duration(uint32(now)-info.tick) * time.Millisecond
}

// nudge moves the pointer one pixel and back, and checks that Windows took it as activity.
func nudge() bool {
	type mouseInput struct {
		kind   uint32
		_      uint32
		dx, dy int32
		data   uint32
		flags  uint32
		time   uint32
		extra  uintptr
	}
	const moved = 1
	moves := [2]mouseInput{{dx: 1, flags: moved}, {dx: -1, flags: moved}}
	sent, _, _ := sendInput.Call(2, uintptr(unsafe.Pointer(&moves[0])), unsafe.Sizeof(moves[0]))
	return sent == 2 && idleTime() < 5*time.Second
}

func rawTerminal() (restore func(), err error) {
	const (
		processedOutput, vtOutput = 0x1, 0x4
		inputMode                 = 0x80 | 0x200 // extended flags without quick edit, which would take the mouse, and VT input
	)
	in, out := syscall.Handle(os.Stdin.Fd()), syscall.Handle(os.Stdout.Fd())
	var oldIn, oldOut uint32
	if err := syscall.GetConsoleMode(in, &oldIn); err != nil {
		return nil, err
	}
	if err := syscall.GetConsoleMode(out, &oldOut); err != nil {
		return nil, err
	}
	restore = func() {
		setConsoleMode.Call(uintptr(in), uintptr(oldIn))
		setConsoleMode.Call(uintptr(out), uintptr(oldOut))
	}
	if ok, _, err := setConsoleMode.Call(uintptr(in), inputMode); ok == 0 {
		return nil, err
	}
	if ok, _, err := setConsoleMode.Call(uintptr(out), uintptr(oldOut|processedOutput|vtOutput)); ok == 0 {
		restore()
		return nil, err
	}
	return restore, nil
}

func terminalSize() (w, h int) {
	var info struct {
		size, cursor             [2]int16
		attributes               uint16
		left, top, right, bottom int16
		max                      [2]int16
	}
	if ok, _, _ := screenBufferInfo.Call(os.Stdout.Fd(), uintptr(unsafe.Pointer(&info))); ok == 0 {
		return 0, 0
	}
	return int(info.right-info.left) + 1, int(info.bottom-info.top) + 1
}

// resized checks the size twice a second: Windows has no signal for it.
func resized() <-chan os.Signal {
	c := make(chan os.Signal, 1)
	go func() {
		w, h := terminalSize()
		for range time.Tick(500 * time.Millisecond) {
			if nw, nh := terminalSize(); nw != w || nh != h {
				w, h = nw, nh
				c <- os.Interrupt
			}
		}
	}()
	return c
}

const noWindow = 0x08000000 // CREATE_NO_WINDOW

// quiet stops commands such as docker from flashing a console when loca has none.
func quiet(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: noWindow} }

func detach(c *exec.Cmd) { quiet(c) }

// openWindow uses Edge, which comes with Windows, or Chrome, without tabs or address bar.
func openWindow(page string, asked <-chan struct{}) (closed <-chan struct{}, shut func(), err error) {
	// Opened with a double click, loca is alone in its console: close it.
	var pids [2]uint32
	if n, _, _ := consoleProcesses.Call(uintptr(unsafe.Pointer(&pids[0])), 2); n == 1 {
		freeConsole.Call()
	}
	for _, dir := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
		for _, b := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			exe := filepath.Join(dir, b)
			if _, err := os.Stat(exe); dir == "" || err != nil {
				continue
			}
			if opens(exec.Command(exe, "--app="+page, "--window-size=720,820", "--no-first-run", "--no-default-browser-check"), asked) {
				return nil, func() {}, nil
			}
		}
	}
	return nil, func() {}, openURL(page)
}

func widenPath() {}

// makeShortcut leaves an icon on the desktop.
func makeShortcut() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "loca")
	if err := writeFiles(dir, []file{{"loca.ico", ico(), 0o644}}); err != nil {
		return "", err
	}
	// The paths travel as variables, so none of them can be read as code.
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command",
		`$ErrorActionPreference='Stop'; $p=[Environment]::GetFolderPath('Desktop')+'\Loca.lnk'; `+
			`$s=(New-Object -ComObject WScript.Shell).CreateShortcut($p); $s.TargetPath=$env:LOCA_EXE; `+
			`$s.Arguments='--window'; $s.IconLocation=$env:LOCA_ICO; $s.WindowStyle=7; $s.Save(); [Console]::Out.Write($p)`)
	c.Env = append(os.Environ(), "LOCA_EXE="+exe, "LOCA_ICO="+filepath.Join(dir, "loca.ico"))
	quiet(c)
	out, err := c.Output()
	return string(out), err
}

func insideApp() bool { return false }

// A callback lives as long as the program, so there is only one. Scans never overlap.
var (
	windowOwners map[int]bool
	eachWindow   = syscall.NewCallback(func(h, _ uintptr) uintptr {
		const owner, cloaked = 4, 14
		if visible, _, _ := isVisible.Call(h); visible == 0 {
			return 1
		}
		if n, _, _ := titleLength.Call(h); n == 0 {
			return 1
		}
		if parent, _, _ := ownerWindow.Call(h, owner); parent != 0 {
			return 1
		}
		// Store applications keep windows that nobody can see.
		var hidden uint32
		windowAttribute.Call(h, cloaked, uintptr(unsafe.Pointer(&hidden)), 4)
		var pid uint32
		windowProcess.Call(h, uintptr(unsafe.Pointer(&pid)))
		if hidden == 0 && pid != 0 {
			windowOwners[int(pid)] = true
		}
		return 1
	})
)

// opened lists the programs with a window of their own.
func opened() []running {
	windowOwners = map[int]bool{}
	enumWindows.Call(eachWindow, 0)
	names := processNames()
	var list []running
	for pid := range windowOwners {
		switch name := names[pid]; name {
		case "", "explorer", "TextInputHost", "ApplicationFrameHost", "SystemSettings", "ShellExperienceHost":
		default:
			list = append(list, running{pid, name, true})
		}
	}
	return list
}

// closeApp asks the windows of a program to close, so it can offer to save.
func closeApp(pid int) error { return terminate(pid, false) }
