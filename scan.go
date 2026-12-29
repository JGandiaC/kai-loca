package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type row struct {
	port                 int
	kind, app, bind, cmd string
	pid                  int // 0 for containers
	cid                  string
	start, cwd, cpu, mem string
	project, status      string
	via, target          string // port forwarding: tool and destination
	host                 string // path of the .app to open
	engine               bool   // Docker/VM backend: killing it would stop every container
}

func (r row) key() string { return strconv.Itoa(r.port) + "|" + strconv.Itoa(r.pid) + "|" + r.cid }

// owner identifies the thing an action hits; several ports can share it.
func (r row) owner() string { return strconv.Itoa(r.pid) + "|" + r.cid }

type proc struct{ cpu, mem, start, cmd, host string }

type scanner struct {
	cwd, host map[string]string // by pid|start
	listeners string
	docker    []row
	dockerErr error
	age       int
}

func run(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.Env = append(os.Environ(), "LC_ALL=C")
	c.WaitDelay = time.Second
	out, err := c.Output()
	if ctx.Err() != nil {
		return "", errors.New(name + ": sin respuesta")
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		if s := strings.TrimSpace(string(ee.Stderr)); s != "" {
			err = errors.New(clean(s))
		}
	}
	return string(out), err
}

// clean drops control characters so process or container names cannot inject terminal escapes.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return ' '
		}
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s)
}

// Newer macOS prints "name:pid" in the pid column, older ones only the pid.
var listenRe = regexp.MustCompile(`^tcp\S*\s+\d+\s+\d+\s+(\S+)\.(\d+)\s+\S+\s+LISTEN\s+\d+\s+\d+\s+\d+\s+\d+\s+(?:.*?:)?(\d+)\s`)

func parseNetstat(out string) []row {
	var rows []row
	seen := map[string]int{}
	for _, l := range strings.Split(out, "\n") {
		m := listenRe.FindStringSubmatch(l)
		// fe80::aede:48ff is the internal link to the T2 chip, not a real service.
		if m == nil || strings.HasPrefix(m[1], "fe80::aede:48ff") {
			continue
		}
		port, _ := strconv.Atoi(m[2])
		pid, _ := strconv.Atoi(m[3])
		r := row{port: port, pid: pid, bind: m[1]}
		rows = addRow(rows, seen, r)
	}
	return rows
}

func addRow(rows []row, seen map[string]int, r row) []row {
	i, ok := seen[r.key()]
	if !ok {
		seen[r.key()] = len(rows)
		return append(rows, r)
	}
	for _, b := range strings.Split(rows[i].bind, ",") {
		if b == r.bind {
			return rows
		}
	}
	rows[i].bind += "," + r.bind
	return rows
}

func parsePs(out string) map[int]proc {
	ps := map[int]proc{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 9 {
			continue
		}
		pid, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		kb, _ := strconv.Atoi(f[2])
		ps[pid] = proc{f[1] + "%", strconv.Itoa(kb/1024) + " MB", strings.Join(f[3:8], " "), clean(strings.Join(f[8:], " ")), ""}
	}
	return ps
}

const dockerFormat = "{{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Ports}}\t{{.Label \"com.docker.compose.project\"}}\t{{.Status}}"

func parseDocker(out string) []row {
	var rows []row
	seen := map[string]int{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Split(l, "\t")
		if len(f) != 6 {
			continue
		}
		for _, p := range strings.Split(f[3], ", ") {
			host, target, ok := strings.Cut(p, "->")
			i := strings.LastIndex(host, ":")
			if !ok || i < 0 || !strings.HasSuffix(target, "/tcp") {
				continue
			}
			bind := strings.Trim(host[:i], "[]")
			if bind == "0.0.0.0" || bind == "::" {
				bind = "*"
			}
			lo, hi, isRange := strings.Cut(host[i+1:], "-")
			a, err := strconv.Atoi(lo)
			if err != nil {
				continue
			}
			b := a
			if isRange {
				b, _ = strconv.Atoi(hi)
			}
			for port := a; port <= b; port++ {
				rows = addRow(rows, seen, row{port: port, via: "docker", target: containerPort(target, port-a), kind: "docker", app: clean(f[1]), bind: bind,
					cmd: clean(f[2]), cid: f[0], project: clean(f[4]), status: clean(f[5])})
			}
		}
	}
	return rows
}

// containerPort is the nth port of a target such as "5432/tcp" or "80-81/tcp".
func containerPort(target string, n int) string {
	first, _, _ := strings.Cut(strings.TrimSuffix(target, "/tcp"), "-")
	p, err := strconv.Atoi(first)
	if err != nil {
		return ""
	}
	return strconv.Itoa(p + n)
}

var (
	appRe    = regexp.MustCompile(`^/.*?/([^/]+)\.app/`)
	engineRe = regexp.MustCompile(`(?i)com\.docker|/Docker\.app/|vpnkit|OrbStack|limactl|colima|gvproxy`)
)

func isSystem(cmd string) bool {
	for _, p := range []string{"/System/", "/usr/libexec/", "/usr/sbin/", "/sbin/"} {
		if strings.HasPrefix(cmd, p) {
			return true
		}
	}
	return false
}

// identify turns a command line and its folder into a type and a recognisable name.
func identify(cmd, cwd, home string) (kind, app string) {
	exe, _, _ := strings.Cut(cmd, " ")
	kind = strings.ToLower(strings.Trim(filepath.Base(exe), "-:"))
	if m := appRe.FindStringSubmatch(cmd); m != nil && m[1] != "Python" && m[1] != "Electron" {
		if isSystem(cmd) {
			return "sistema", m[1]
		}
		return "app", m[1]
	}
	if isSystem(cmd) {
		return "sistema", filepath.Base(exe)
	}
	if name := projectName(cwd, home); name != "" {
		return kind, name
	}
	return kind, kind
}

// projectName is the folder relative to its git repo, e.g. "shop/web".
func projectName(cwd, home string) string {
	// Build output such as web/.next/standalone belongs to web.
	parts := strings.Split(cwd, "/")
	for i, p := range parts {
		if i > 0 && (strings.HasPrefix(p, ".") || p == "node_modules") {
			parts = parts[:i]
			break
		}
	}
	dir := strings.Join(parts, "/")
	if dir == "" || dir == "/" || dir == home {
		return ""
	}
	for d := dir; d != "/" && d != "." && d != home; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return clean(strings.TrimPrefix(dir, filepath.Dir(d)+"/"))
		}
	}
	return clean(filepath.Base(dir))
}

// loadOrigins finds the folder and the app of the processes not seen before.
func (s *scanner) loadOrigins(ps map[int]proc) {
	fresh, hosts := map[string]string{}, map[string]string{}
	var missing []string
	for pid, p := range ps {
		id := strconv.Itoa(pid)
		k := id + "|" + p.start
		if v, ok := s.cwd[k]; ok {
			fresh[k], hosts[k] = v, s.host[k]
		} else {
			fresh[k] = ""
			missing = append(missing, id)
		}
	}
	s.cwd, s.host = fresh, hosts
	if len(missing) == 0 {
		return
	}
	if all, err := run(5*time.Second, "ps", "-axww", "-o", "pid=,ppid=,command="); err == nil {
		parents := parseParents(all)
		for _, id := range missing {
			pid, _ := strconv.Atoi(id)
			s.host[id+"|"+ps[pid].start] = hostApp(pid, parents)
		}
	}
	// lsof exits 1 when it may not read some process; the rest is still valid.
	out, _ := run(5*time.Second, "lsof", "-a", "-d", "cwd", "-p", strings.Join(missing, ","), "-Fpn")
	pid := 0
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "p") {
			pid, _ = strconv.Atoi(l[1:])
		} else if strings.HasPrefix(l, "n/") {
			s.cwd[strconv.Itoa(pid)+"|"+ps[pid].start] = l[1:]
		}
	}
}

func (s *scanner) scan(force bool) ([]row, error) {
	out, err := run(5*time.Second, "netstat", "-anv", "-p", "tcp")
	if err != nil {
		return nil, err
	}
	rows := parseNetstat(out)
	var pids, sig []string
	for _, r := range rows {
		pids = append(pids, strconv.Itoa(r.pid))
		sig = append(sig, r.key())
	}
	sort.Strings(sig)

	// The docker CLI is the costly part: ask only when ports change, or every 5th pass.
	dockerDone := make(chan struct{})
	s.age++
	if now := strings.Join(sig, " "); force || now != s.listeners || s.age >= 5 {
		s.listeners, s.age = now, 0
		go func() {
			defer close(dockerDone)
			s.docker, s.dockerErr = nil, nil
			if _, err := exec.LookPath("docker"); err == nil {
				var d string
				d, s.dockerErr = run(4*time.Second, "docker", "ps", "--format", dockerFormat)
				if s.dockerErr == nil {
					s.docker = parseDocker(d)
				}
			}
		}()
	} else {
		close(dockerDone)
	}

	ps := map[int]proc{}
	if len(pids) > 0 {
		// ps exits 1 if a pid has just died; the rest is still valid.
		out, _ = run(5*time.Second, "ps", "-ww", "-o", "pid=,pcpu=,rss=,lstart=,command=", "-p", strings.Join(pids, ","))
		ps = parsePs(out)
	}
	s.loadOrigins(ps)
	for pid, p := range ps {
		p.host = s.host[strconv.Itoa(pid)+"|"+p.start]
		ps[pid] = p
	}
	<-dockerDone
	return merge(rows, ps, s.docker, s.cwd), nil
}

func merge(rows []row, ps map[int]proc, docker []row, cwds map[string]string) []row {
	home, _ := os.UserHomeDir()
	published := map[int]bool{}
	for _, d := range docker {
		published[d.port] = true
	}
	all := append([]row(nil), docker...)
	dockerApp := ""
	for _, p := range ps {
		if engineRe.MatchString(p.cmd) && p.host != "" {
			dockerApp = p.host
		}
	}
	for i := range all {
		all[i].host = dockerApp
	}
	for _, r := range rows {
		p := ps[r.pid]
		r.engine = engineRe.MatchString(p.cmd)
		// Colima and Lima forward container ports through ssh.
		if published[r.port] && (r.engine || strings.HasPrefix(filepath.Base(p.cmd), "ssh")) {
			continue
		}
		r.cpu, r.mem, r.start, r.cmd = p.cpu, p.mem, p.start, p.cmd
		r.cwd = cwds[strconv.Itoa(r.pid)+"|"+p.start]
		r.host = p.host
		r.kind, r.app = "?", "?"
		if p.cmd != "" {
			r.kind, r.app = identify(p.cmd, r.cwd, home)
			if via, name, target := tunnel(p.cmd, r.port); via != "" {
				r.via, r.kind, r.app, r.target = via, via, name, target
			}
		}
		all = append(all, r)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].port != all[j].port {
			return all[i].port < all[j].port
		}
		return all[i].key() < all[j].key()
	})
	return all
}
