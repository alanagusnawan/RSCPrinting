package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

type menuAction int

const (
	actionNone menuAction = iota
	actionTUI
	actionHide
	actionExit
)

// runInterfaceSelector menampilkan menu pilihan tampilan bergaya 9router:
// ========================================
//   Choose Interface (v0.5.123)
//   🚀 Server: http://localhost:8080
// ========================================
//  > Terminal UI (Interactive CLI)
//     Hide to Tray (Background)
//     Exit
func runInterfaceSelector(ctx context.Context, versionStr string, port int, onTUI func(), onHide func(), onExit func()) {
	// Jika bukan terminal interaktif (mis. dijalankan sebagai service tanpa stdin/stdout TTY), langsung hide
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		onHide()
		return
	}

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		onHide()
		return
	}
	defer func() {
		_ = term.Restore(int(os.Stdin.Fd()), oldState)
		fmt.Print("\r\n")
	}()

	options := []struct {
		title  string
		action menuAction
	}{
		{"Terminal UI (Interactive CLI)", actionTUI},
		{"Hide to Tray (Background)", actionHide},
		{"Exit", actionExit},
	}

	selected := 0

	draw := func() {
		// ANSI: Move to col 1, Clear Screen from cursor
		var b strings.Builder
		b.WriteString("\r\x1b[2J\x1b[H")
		b.WriteString("========================================\r\n")
		b.WriteString(fmt.Sprintf("  Choose Interface (%s)\r\n", versionStr))
		b.WriteString(fmt.Sprintf("  🚀 Server: http://localhost:%d\r\n", port))
		b.WriteString("========================================\r\n")
		for i, opt := range options {
			if i == selected {
				b.WriteString(fmt.Sprintf(" > %s\r\n", opt.title))
			} else {
				b.WriteString(fmt.Sprintf("    %s\r\n", opt.title))
			}
		}
		b.WriteString("\r\n(Gunakan panah Atas/Bawah dan tekan Enter)\r\n")
		os.Stdout.WriteString(b.String())
	}

	draw()

	buf := make([]byte, 3)
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			time.Sleep(50 * time.Millisecond)
			continue
		}

		if n == 1 {
			switch buf[0] {
			case 3: // Ctrl+C
				onExit()
				return
			case 13: // Enter
				act := options[selected].action
				_ = term.Restore(int(os.Stdin.Fd()), oldState)
				fmt.Print("\r\n")
				switch act {
				case actionTUI:
					onTUI()
				case actionHide:
					onHide()
				case actionExit:
					onExit()
				}
				return
			}
		} else if n == 3 && buf[0] == 27 && buf[1] == 91 { // Escape sequence [
			switch buf[2] {
			case 65: // Up
				if selected > 0 {
					selected--
					draw()
				}
			case 66: // Down
				if selected < len(options)-1 {
					selected++
					draw()
				}
			}
		}
	}
}
