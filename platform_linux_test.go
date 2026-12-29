package main

import "testing"

func TestParseProcNet(t *testing.T) {
	got := parseProcNet(`  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:0BB8 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 41 1 0 100 0 0 10 0
   1: 0100007F:0BB8 0100007F:9999 01 00000000:00000000 00:00000000 00000000  1000        0 42 1 0 100 0 0 10 0
   0: 00000000000000000000000000000000:0050 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 43 1 0 100 0 0 10 0
   0: 0000000000000000FFFF00000100007F:1F90 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 44 1 0 100 0 0 10 0
`)
	want := []socket{{row{port: 3000, bind: "127.0.0.1"}, "41"}, {row{port: 80, bind: "*"}, "43"}, {row{port: 8080, bind: "127.0.0.1"}, "44"}}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %+v, want %+v", got[i], want[i])
		}
	}
}

func TestScopeName(t *testing.T) {
	for in, want := range map[string]string{
		"0::/user.slice/user-1000.slice/user@1000.service/app.slice/app-gnome-org.mozilla.firefox-4242.scope": "firefox",
		`0::/user.slice/app.slice/app-gnome-code-99.scope`:                                                    "code",
		"0::/user.slice/user-1000.slice/session-2.scope":                                                      "",
	} {
		if _, got := scopeName(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}
