package main

import "testing"

func TestTunnel(t *testing.T) {
	for _, c := range []struct {
		cmd               string
		port              int
		via, name, target string
	}{
		{"ssh -fN -L 5432:db.internal:5432 bastion", 5432, "ssh", "bastion", "db.internal:5432"},
		{"/usr/bin/ssh -i key -fNL 127.0.0.1:8080:localhost:80 -p 2222 me@host", 8080, "ssh", "me@host", "localhost:80"},
		{"ssh -L 1:a:1 -L 2:b:2 host", 2, "ssh", "host", "b:2"},
		{"ssh -D 1080 host", 1080, "ssh", "host", "cualquier destino (SOCKS)"},
		{"ssh host", 9000, "ssh", "host", ""},
		{"kubectl -n shop port-forward svc/api 8080:80", 8080, "kubectl", "svc/api", "svc/api:80"},
		{"kubectl port-forward --namespace=shop pod/x 9090", 9090, "kubectl", "pod/x", "pod/x:9090"},
		{"kubectl proxy", 8001, "", "", ""},
		{"socat TCP-LISTEN:7000,fork TCP:10.0.0.5:22", 7000, "socat", "10.0.0.5:22", "10.0.0.5:22"},
		{"session-manager-plugin {}", 5000, "túnel", "AWS SSM", ""},
		{"node server.js", 3000, "", "", ""},
	} {
		if via, name, target := tunnel(c.cmd, c.port); via != c.via || name != c.name || target != c.target {
			t.Errorf("%s: got %q %q %q", c.cmd, via, name, target)
		}
	}
}

func TestHostApp(t *testing.T) {
	ps := parseParents(`1 0 /sbin/launchd
10 1 /Applications/Visual Studio Code.app/Contents/MacOS/Code
11 10 /Applications/Visual Studio Code.app/Contents/Frameworks/Code Helper.app/Contents/MacOS/Code Helper
12 11 -zsh
13 12 /opt/Python.app/Contents/MacOS/Python -m http.server
20 1 node daemon.js
30 1 /System/Library/CoreServices/ControlCenter.app/Contents/MacOS/ControlCenter
`)
	for pid, want := range map[int]string{13: "/Applications/Visual Studio Code.app", 20: "", 30: "", 99: ""} {
		if got := hostApp(pid, ps); got != want {
			t.Errorf("%d: got %q", pid, got)
		}
	}
}

func TestContainerPort(t *testing.T) {
	d := parseDocker("abc\tweb\tnginx\t0.0.0.0:8080-8081->80-81/tcp\t\tUp\n")
	if len(d) != 2 || d[1].port != 8081 || d[1].target != "81" {
		t.Fatalf("%+v", d)
	}
}
