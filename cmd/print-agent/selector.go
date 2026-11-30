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
	actionUninstall
	actionExit
)

// runInterfaceSelector menampilkan menu pilihan tampilan:
// ========================================
//   Choose Interface (v1.0.0)
//   🚀 Server: http://localhost:8080
// ========================================
//  > Terminal UI (Interactive CLI)
//     Hide to Tray (Background)
//     Uninstall
//     Exit
func runInterfaceSelector(ctx context.Context, versionStr string, port int, onTUI func(), onHide func(), onUninstall func(), onExit func()) {
	// Jika bukan terminal interaktif, langsung sembunyikan ke background
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		onHide()
		return
	}

	initConsoleVT()
	enterRawTerminal()
	defer leaveRawTerminal()

	options := []struct {
		title  string
		action menuAction
	}{
		{"Terminal UI (Interactive CLI)", actionTUI},
		{"Hide to Tray (Background)", actionHide},
		{"Uninstall", actionUninstall},
		{"Exit", actionExit},
	}

	selected := 0

	draw := func() {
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

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		key, isSpecial := readKeyPlatform()
		if key == 0 {
			time.Sleep(30 * time.Millisecond)
			continue
		}

		if isSpecial {
			switch key {
			case 72: // Panah Atas
				if selected > 0 {
					selected--
					draw()
				}
			case 80: // Panah Bawah
				if selected < len(options)-1 {
					selected++
					draw()
				}
			}
		} else {
			switch key {
			case 3: // Ctrl+C
				leaveRawTerminal()
				fmt.Print("\r\n")
				onExit()
				return
			case 13, 10: // Enter
				leaveRawTerminal()
				fmt.Print("\r\n")
				act := options[selected].action
				switch act {
				case actionTUI:
					onTUI()
				case actionHide:
					onHide()
				case actionUninstall:
					onUninstall()
				case actionExit:
					onExit()
				}
				return
			case 'k', 'K', 'w', 'W': // vim/wasd up
				if selected > 0 {
					selected--
					draw()
				}
			case 'j', 'J', 's', 'S': // vim/wasd down
				if selected < len(options)-1 {
					selected++
					draw()
				}
			}
		}
	}
}
