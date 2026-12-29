//go:build darwin || linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

func terminate(pid int, force bool) error {
	sig := syscall.SIGTERM
	if force {
		sig = syscall.SIGKILL
	}
	err := syscall.Kill(pid, sig)
	if err == syscall.EPERM {
		return errDenied
	}
	return err
}

func stty(args ...string) (string, error) {
	c := exec.Command("stty", args...)
	c.Stdin = os.Stdin
	out, err := c.Output()
	return string(out), err
}

// rawTerminal delivers every key as it is pressed, and returns how to undo it.
func rawTerminal() (restore func(), err error) {
	saved, err := stty("-g")
	if err != nil {
		return nil, err
	}
	if _, err := stty("-icanon", "-echo", "-isig", "min", "1", "time", "0"); err != nil {
		return nil, err
	}
	return func() { stty(strings.TrimSpace(saved)) }, nil
}

func terminalSize() (w, h int) {
	out, _ := stty("size")
	fmt.Sscan(out, &h, &w)
	return w, h
}

func resized() <-chan os.Signal {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGWINCH)
	return c
}

// detach lets a program outlive the terminal it was started from.
func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func quiet(*exec.Cmd) {}
