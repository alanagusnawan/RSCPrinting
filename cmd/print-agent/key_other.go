//go:build !windows

package main

import (
	"os"
	"time"

	"golang.org/x/term"
)

func initConsoleVT() {}

var unixTermOldState *term.State

func enterRawTerminal() {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		s, err := term.MakeRaw(int(os.Stdin.Fd()))
		if err == nil {
			unixTermOldState = s
		}
	}
}

func leaveRawTerminal() {
	if unixTermOldState != nil {
		_ = term.Restore(int(os.Stdin.Fd()), unixTermOldState)
		unixTermOldState = nil
	}
}

func readKeyPlatform() (int, bool) {
	buf := make([]byte, 3)
	n, err := os.Stdin.Read(buf)
	if err != nil || n == 0 {
		time.Sleep(50 * time.Millisecond)
		return 0, false
	}

	if n == 1 {
		return int(buf[0]), false
	}

	if n == 3 && buf[0] == 27 && buf[1] == 91 {
		switch buf[2] {
		case 65: // Up
			return 72, true
		case 66: // Down
			return 80, true
		}
	}
	return 0, false
}
