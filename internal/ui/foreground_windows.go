//go:build windows

package ui

import (
	"image"
	"syscall"
	"unsafe"
)

var (
	procGetForegroundWin = user32.NewProc("GetForegroundWindow")
	procGetWindowTextW   = user32.NewProc("GetWindowTextW")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
)

// IsDotaForeground returns true when the active foreground window is Dota 2 (or the overlay itself).
func IsDotaForeground() bool {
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

// ForegroundRect returns the bounding rectangle of the active foreground window.
func ForegroundRect() (image.Rectangle, bool) {
	hwnd, _, _ := procGetForegroundWin.Call()
	if hwnd == 0 {
		return image.Rectangle{}, false
	}
	var r struct{ Left, Top, Right, Bottom int32 }
	ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ret == 0 || r.Right <= r.Left || r.Bottom <= r.Top {
		return image.Rectangle{}, false
	}
	return image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom)), true
}
