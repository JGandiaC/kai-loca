package main

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The window once showed its page but let no click through. This clicks its red button for real.
func TestWindowObeysTheMouse(t *testing.T) {
	page := httptest.NewServer(http.NotFoundHandler())
	defer page.Close()
	click := `if (!sent && Date.now() - began > 1500) {
      sent = true;
      const b = win.standardWindowButton(0), f = b.convertRectToView(b.bounds, $());
      for (const kind of [1, 2])
        app.postEventAtStart($.NSEvent.mouseEventWithTypeLocationModifierFlagsTimestampWindowNumberContextEventNumberClickCountPressure(
          kind, $.NSMakePoint(f.origin.x + 7, f.origin.y + 7), 0, $.NSProcessInfo.processInfo.systemUptime, win.windowNumber, $(), kind, 1, 1), false);
    }
    const event =`
	script := strings.Replace(windowScript, "const event =", click, 1)
	script = strings.Replace(script, "const anyEvent", "const began = Date.now(); let sent = false;\n  const anyEvent", 1)
	script = strings.Replace(script, "SinceNow(3)", "SinceNow(0.2)", 1)
	script = strings.Replace(script, "win.setFrameAutosaveName('Loca');", "", 1)
	c := exec.Command("osascript", "-l", "JavaScript", "-", page.URL, page.URL)
	c.Stdin = strings.NewReader(script)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(20 * time.Second):
		c.Process.Kill()
		t.Fatal("the window ignored a click on its close button")
	}
}

func TestParseApps(t *testing.T) {
	got := parseApps(`11) "Firefox" ASN:0x0-0x13013:
    bundleID="org.mozilla.firefox"
    bundle path="/Applications/Firefox.app"
    executable path="/Applications/Firefox.app/Contents/MacOS/firefox"
    pid = 441 type="Foreground" flavor=3 Version="1"

12) "Agente" ASN:0x0-0x14:
    bundle path="/Applications/Agente.app"
    pid = 442 type="UIElement" flavor=3

23) "Finder" ASN:0x0-0x21021:
    bundle path="/System/Library/CoreServices/Finder.app"
    pid = 500 type="Foreground" flavor=3
`)
	if len(got) != 1 || got[0] != (running{441, "Firefox", true}) {
		t.Fatalf("got %+v", got)
	}
}
