//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	modmsvcrt   = syscall.NewLazyDLL("msvcrt.dll")
	procGetch   = modmsvcrt.NewProc("_getch")
	procKbhit   = modmsvcrt.NewProc("_kbhit")
)

// readKeyPlatform membaca tombol di Windows console menggunakan _getch.
// Mengembalikan (key, isSpecial, ok).
// Untuk special key seperti panah:
// Up -> 72, Down -> 80, Left -> 75, Right -> 77
func readKeyPlatform() (int, bool) {
	ret, _, _ := procGetch.Call()
	ch := int(ret)
	if ch == 0 || ch == 0xE0 || ch == 224 {
		// Prefix untuk special / arrow key
		ret2, _, _ := procGetch.Call()
		return int(ret2), true
	}
	return ch, false
}

func initConsoleVT() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	procGetStdHandle := kernel32.NewProc("GetStdHandle")
	procGetConsoleMode := kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode := kernel32.NewProc("SetConsoleMode")

	const stdOutputHandle = ^uintptr(10) // -11
	const enableVirtualTerminalProcessing = 0x0004

	h, _, _ := procGetStdHandle.Call(stdOutputHandle)
	if h != 0 && h != ^uintptr(0) {
		var mode uint32
		r, _, _ := procGetConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode)))
		if r != 0 {
			_, _, _ = procSetConsoleMode.Call(h, uintptr(mode|enableVirtualTerminalProcessing))
		}
	}
}
