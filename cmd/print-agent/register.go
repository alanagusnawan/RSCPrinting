package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	agentsvc "github.com/rscprinting/print-agent/internal/service"
)

// ensureRegistered memastikan binary terpasang di PATH/folder standar dan auto-run terdaftar.
func ensureRegistered(configPath string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return
	}

	configAbs := ""
	if configPath != "" {
		if a, aerr := filepath.Abs(configPath); aerr == nil {
			configAbs = a
		}
	}

	switch runtime.GOOS {
	case "windows":
		registerWindows(exe, configAbs)
	case "linux":
		registerUnix(exe, "linux")
	case "darwin":
		registerUnix(exe, "darwin")
	}

	// Daftarkan juga autorun user jika belum & pastikan spooler running
	_ = agentsvc.EnsureSpoolerService()
	_ = agentsvc.InstallUserAutorun(configAbs, "")
}

// performUninstall mencabut registrasi PATH, autorun, dan binary terpasang.
func performUninstall() error {
	_ = agentsvc.UninstallUserAutorun()

	switch runtime.GOOS {
	case "windows":
		targetDir := filepath.Join(os.Getenv("LocalAppData"), "RSCPrinting")
		psCmd := fmt.Sprintf(`$p=[Environment]::GetEnvironmentVariable('Path', 'User'); $newP=($p.Split(';') | Where-Object { $_ -ne '%s' }) -join ';'; [Environment]::SetEnvironmentVariable('Path', $newP, 'User')`, targetDir)
		_ = execCommand("powershell", "-NoProfile", "-NonInteractive", "-Command", psCmd)
		_ = os.RemoveAll(targetDir)
	case "linux", "darwin":
		home, err := os.UserHomeDir()
		if err == nil {
			targetSymlink := filepath.Join(home, ".local", "bin", "rscprinting")
			_ = os.Remove(targetSymlink)
		}
	}
	return nil
}

func registerWindows(exe, configAbs string) {
	targetDir := filepath.Join(os.Getenv("LocalAppData"), "RSCPrinting")
	_ = os.MkdirAll(targetDir, 0755)

	targetExe := filepath.Join(targetDir, "rscprinting.exe")
	if !strings.EqualFold(exe, targetExe) {
		// Copy binary jika belum di lokasi target
		data, err := os.ReadFile(exe)
		if err == nil {
			_ = os.WriteFile(targetExe, data, 0755)
		}
	}

	// Daftarkan targetDir ke User PATH environment variable jika belum ada
	pathVal := os.Getenv("PATH")
	for _, p := range filepath.SplitList(pathVal) {
		if strings.EqualFold(filepath.Clean(p), filepath.Clean(targetDir)) {
			return
		}
	}

	// Gunakan powershell untuk menambahkan ke User PATH secara permanen
	psCmd := fmt.Sprintf(`[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ';%s', 'User')`, targetDir)
	_ = execCommand("powershell", "-NoProfile", "-NonInteractive", "-Command", psCmd)
}

func registerUnix(exe, goos string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	binDir := filepath.Join(home, ".local", "bin")
	_ = os.MkdirAll(binDir, 0755)

	targetSymlink := filepath.Join(binDir, "rscprinting")
	if fi, err := os.Lstat(targetSymlink); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			target, _ := os.Readlink(targetSymlink)
			if target == exe {
				return
			}
			_ = os.Remove(targetSymlink)
		}
	}
	_ = os.Symlink(exe, targetSymlink)

	// Pastikan ~/.local/bin masuk ke PATH di ~/.bashrc atau ~/.zshrc
	rcFiles := []string{filepath.Join(home, ".bashrc"), filepath.Join(home, ".zshrc")}
	for _, rc := range rcFiles {
		if content, err := os.ReadFile(rc); err == nil {
			str := string(content)
			if !strings.Contains(str, ".local/bin") {
				f, err := os.OpenFile(rc, os.O_APPEND|os.O_WRONLY, 0644)
				if err == nil {
					_, _ = f.WriteString("\nexport PATH=\"$HOME/.local/bin:$PATH\"\n")
					f.Close()
				}
			}
		}
	}
}

func execCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	return cmd.Run()
}
