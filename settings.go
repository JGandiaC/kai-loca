package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// settings are the choices made with a key in the panel, kept for the next time.
// Staying awake is not one of them: it has to be asked for each time.
type settings struct {
	Fantasy bool `json:"fantasy"`
	View    int  `json:"view"`
	Still   bool `json:"still"` // without effects
	Eco     bool `json:"eco"`
	NoMouse bool `json:"noMouse"`
}

func settingsFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "loca", "settings.json")
}

// loadSettings falls back to the defaults when there is nothing saved or it makes no sense.
func loadSettings(file string) settings {
	var s settings
	b, err := os.ReadFile(file)
	if err != nil || json.Unmarshal(b, &s) != nil || s.View < 0 || s.View >= viewCount {
		return settings{}
	}
	return s
}

// rememberSettings saves what the panel looks like now. Not being able to is no reason to interrupt.
func (u *ui) rememberSettings() {
	if u.settings == "" {
		return
	}
	b, _ := json.Marshal(settings{fantasy, u.view, !u.fx.on, u.eco, !u.mouseOn})
	writeFiles(filepath.Dir(u.settings), []file{{filepath.Base(u.settings), append(b, '\n'), 0o600}})
}
