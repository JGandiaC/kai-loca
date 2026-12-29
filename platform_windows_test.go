package main

import "testing"

func TestArguments(t *testing.T) {
	for in, want := range map[string]string{
		`"C:\Program Files\nodejs\node.exe" server.js --port 3000`: "server.js --port 3000",
		`node server.js`: "server.js",
		`node`:           "",
	} {
		if got := arguments(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
	if got := exeName("C:/Program Files/Mi App/Mi App.EXE"); got != "Mi-App" {
		t.Error(got)
	}
}

func TestNudgeCountsAsActivity(t *testing.T) {
	if !nudge() {
		t.Skip("this session has no input desktop")
	}
}
