package main

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Each platform_*.go answers the same questions with what its system offers:
//
//	listeners   ports being listened on, with their pid (0 if it may not be seen)
//	processes   command, usage and start time of some pids
//	origins     folder, and the app to open, of some pids
//	started     start time of one pid, "" if it is gone
//	terminate   ask a process to finish, or force it
//	openURL, openApp, keepAwake, rawTerminal, terminalSize, resized
//	openWindow, makeShortcut, and how to start other programs
//
// A start time only has to be stable: it tells a process from another that reused its pid.

const startLayout = "Mon Jan 2 15:04:05 2006"

var errDenied = errors.New("sin permisos; prueba " + map[bool]string{true: "a abrir la terminal como administrador", false: "con sudo loca"}[runtime.GOOS == "windows"])

// vigil keeps the machine awake until stop; done closes if it ends by itself.
type vigil struct {
	stop func()
	done <-chan struct{}
}

func thisMachine() string {
	if runtime.GOOS == "darwin" {
		return "este Mac"
	}
	return "este PC"
}

func theMachine() string { return "el " + strings.TrimPrefix(thisMachine(), "este ") }

// bindName writes an address as netstat does on a Mac: * for all of them.
func bindName(a netip.Addr) string {
	if a = a.Unmap(); a.IsUnspecified() {
		return "*"
	}
	return a.String()
}

type cpuReading struct {
	used time.Duration
	at   time.Time
}

var cpuSeen = map[string]cpuReading{}

// cpuPercent compares with the previous reading of the same process; the first time, with its whole life.
// Only the scanner calls it, and scans never overlap.
func cpuPercent(id string, used time.Duration, born time.Time) string {
	now := time.Now()
	last, ok := cpuSeen[id]
	if !ok {
		last = cpuReading{0, born}
	}
	if len(cpuSeen) > 1000 {
		cpuSeen = map[string]cpuReading{}
	}
	cpuSeen[id] = cpuReading{used, now}
	span := now.Sub(last.at)
	if span <= 0 {
		return "0.0%"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(used-last.used)/float64(span))
}

type file struct {
	name string
	data []byte
	mode os.FileMode
}

func writeFiles(dir string, files []file) error {
	for _, f := range files {
		at := filepath.Join(dir, f.name)
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(at, f.data, f.mode); err != nil {
			return err
		}
	}
	return nil
}

func megabytes(b uint64) string { return fmt.Sprintf("%d MB", b>>20) }
