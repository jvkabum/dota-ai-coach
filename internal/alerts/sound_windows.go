//go:build windows

package alerts

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	winmm      = syscall.NewLazyDLL("winmm.dll")
	playSoundW = winmm.NewProc("PlaySoundW")
)

const (
	sndAsync    = 0x0001
	sndFilename = 0x00020000
)

// PlaySound plays a WAV file asynchronously on Windows if it exists.
func PlaySound(path string) {
	if path == "" {
		return
	}
	if _, err := os.Stat(path); err != nil {
		return
	}
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	playSoundW.Call(uintptr(unsafe.Pointer(ptr)), 0, sndAsync|sndFilename)
}
