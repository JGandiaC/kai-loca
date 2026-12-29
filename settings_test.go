package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSettingsAreRemembered(t *testing.T) {
	defer useTheme(false)
	at := filepath.Join(t.TempDir(), "loca", "settings.json")
	if loadSettings(at) != (settings{}) {
		t.Fatal("without a file, the defaults")
	}
	u := &ui{w: 100, h: 30, settings: at, fx: effects{on: true, trail: map[string]time.Time{}, born: map[string]time.Time{}}, mouseOn: true}
	for _, k := range []string{"t", "3", "a", "m"} {
		u.key(k)
	}
	if got, want := loadSettings(at), (settings{Fantasy: true, View: viewCards, Still: true, NoMouse: true}); got != want {
		t.Fatalf("got %+v", got)
	}
	for _, broken := range []string{"{", `{"view": 99, "fantasy": true}`} {
		os.WriteFile(at, []byte(broken), 0o600)
		if got := loadSettings(at); got != (settings{}) {
			t.Errorf("%s: %+v", broken, got)
		}
	}
}
