package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rscprinting/print-agent/internal/config"
	"github.com/rscprinting/print-agent/internal/printer"
	"github.com/rscprinting/print-agent/internal/wsclient"
	"golang.org/x/term"
)

// runTUI menjalankan Terminal UI interaktif yang menampilkan status printer, koneksi, dan log live.
func runTUI(ctx context.Context, cfg *config.Config, p printer.Printer, ws *wsclient.Client, onHide func()) {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return
	}

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err == nil {
		defer func() {
			_ = term.Restore(int(os.Stdin.Fd()), oldState)
			fmt.Print("\r\n")
		}()
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	buf := make([]byte, 1)

	render := func() {
		prList, _ := p.List(ctx)
		status := "Connecting..."
		if ws != nil {
			status = "Running"
		}

		var b strings.Builder
		b.WriteString("\r\x1b[2J\x1b[H")
		b.WriteString("====================================================\r\n")
		b.WriteString(fmt.Sprintf("  RSCPrinting Agent Dashboard - %s\r\n", cfg.Agent.DisplayName))
		b.WriteString(fmt.Sprintf("  🚀 Local Server: http://localhost:%d\r\n", cfg.Server.Port))
		b.WriteString(fmt.Sprintf("  🌐 Cloud Status: %s\r\n", status))
		b.WriteString("====================================================\r\n\r\n")
		b.WriteString("Daftar Printer Terhubung:\r\n")
		if len(prList) == 0 {
			b.WriteString("  (Tidak ada printer yang terdeteksi)\r\n")
		} else {
			for _, pr := range prList {
				def := ""
				if pr.IsDefault {
					def = " [DEFAULT]"
				}
				b.WriteString(fmt.Sprintf("  • %-30s [%s]%s\r\n", pr.Name, pr.Status, def))
			}
		}
		b.WriteString("\r\n----------------------------------------------------\r\n")
		b.WriteString("Tekan [H] Sembunyikan ke Tray | [Q] Keluar dari Agent\r\n")
		os.Stdout.WriteString(b.String())
	}

	render()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				render()
			}
		}
	}()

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

		switch buf[0] {
		case 'q', 'Q', 3: // 'q' atau Ctrl+C
			if oldState != nil {
				_ = term.Restore(int(os.Stdin.Fd()), oldState)
			}
			os.Exit(0)
		case 'h', 'H':
			if oldState != nil {
				_ = term.Restore(int(os.Stdin.Fd()), oldState)
			}
			onHide()
			return
		}
	}
}
