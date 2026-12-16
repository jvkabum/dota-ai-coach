//go:build windows

package ui

import (
	"syscall"
	"unsafe"
)

var (
	user32                = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWin  = user32.NewProc("GetForegroundWindow")
	procGetWindowTextW    = user32.NewProc("GetWindowTextW")
)

// isDotaForeground returns true when the active foreground window is Dota 2 (or the overlay itself).
func isDotaForeground() bool {
	hwnd, _, _ := procGetForegroundWin.Call()
	if hwnd == 0 {
		return false
	}
	buf := make([]uint16, 256)
	n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return false
	}
	title := syscall.UTF16ToString(buf[:n])
	return title == "Dota 2" || title == "Dota AI Overlay"
}
