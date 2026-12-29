package main

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Tools that forward a port but do not say where on their command line.
var opaqueTunnels = map[string]string{
	"session-manager-plugin": "AWS SSM", "cloud-sql-proxy": "Cloud SQL", "cloud_sql_proxy": "Cloud SQL",
}

// tunnel tells whether a command forwards the port: with which tool, through what and where to.
// The target is empty when it cannot be known, e.g. ssh reading LocalForward from its config.
func tunnel(cmd string, port int) (via, name, target string) {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return
	}
	exe := strings.TrimSuffix(filepath.Base(f[0]), ":")
	switch exe {
	case "ssh", "autossh":
		name, target = sshForward(f[1:], port)
		return "ssh", name, target
	case "kubectl", "oc":
		if name, target = kubeForward(f[1:], port); name != "" {
			return exe, name, target
		}
	case "socat":
		if m := socatRe.FindStringSubmatch(cmd); m != nil && m[1] == strconv.Itoa(port) {
			return exe, m[2], m[2]
		}
	default:
		if name = opaqueTunnels[exe]; name != "" {
			return "túnel", name, ""
		}
	}
	return "", "", ""
}

var socatRe = regexp.MustCompile(`(?i)TCP[46]?-LISTEN:(\d+)\S*\s.*?TCP[46]?(?:-CONNECT)?:([^\s,]+)`)

func sshForward(args []string, port int) (host, target string) {
	host = "ssh"
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			return clean(a), target
		}
		// Short options can be joined: -fNL 5432:db:5432
		for j := 1; j < len(a); j++ {
			if !strings.ContainsRune("BbcDEeFIiJLlMmOopPQRSWw", rune(a[j])) || a[j] == 'M' {
				continue
			}
			val := a[j+1:]
			if val == "" && i+1 < len(args) {
				i++
				val = args[i]
			}
			p := strings.Split(val, ":")
			if a[j] == 'L' && len(p) >= 3 && p[len(p)-3] == strconv.Itoa(port) {
				target = clean(p[len(p)-2] + ":" + p[len(p)-1])
			} else if a[j] == 'D' && p[len(p)-1] == strconv.Itoa(port) {
				target = "cualquier destino (SOCKS)"
			}
			break
		}
	}
	return host, target
}

func kubeForward(args []string, port int) (name, target string) {
	found := false
	var rest []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "port-forward":
			found = true
		case strings.HasPrefix(a, "-"):
			if !strings.Contains(a, "=") {
				i++ // every option port-forward is used with takes a value
			}
		case found:
			rest = append(rest, a)
		}
	}
	if !found || len(rest) == 0 {
		return "", ""
	}
	for _, spec := range rest[1:] {
		local, remote, ok := strings.Cut(spec, ":")
		if !ok {
			remote = local
		}
		if local == strconv.Itoa(port) || local == "" {
			target = clean(rest[0] + ":" + remote)
		}
	}
	return clean(rest[0]), target
}

var bundleRe = regexp.MustCompile(`^(/.*?/([^/]+)\.app)/`)

// bundle is the outermost .app a command belongs to, if a person could open it.
func bundle(cmd string) string {
	m := bundleRe.FindStringSubmatch(cmd)
	if m == nil || m[2] == "Python" || m[2] == "Electron" || strings.HasPrefix(cmd, "/System/Library/") {
		return ""
	}
	return m[1]
}

type parent struct {
	ppid int
	cmd  string
}

func parseParents(out string) map[int]parent {
	ps := map[int]parent{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 3 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 == nil && err2 == nil {
			ps[pid] = parent{ppid, strings.Join(f[2:], " ")}
		}
	}
	return ps
}

// hostApp climbs from a process to the app it was started from: a terminal, an editor or itself.
func hostApp(pid int, ps map[int]parent) string {
	for i := 0; i < 64 && pid > 1; i++ {
		p, ok := ps[pid]
		if !ok {
			return ""
		}
		if b := bundle(p.cmd); b != "" {
			return b
		}
		pid = p.ppid
	}
	return ""
}

func appName(path string) string { return clean(strings.TrimSuffix(filepath.Base(path), ".app")) }
