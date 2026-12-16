//go:build windows

package alerts

import (
	"os"
	"os/exec"
	"strings"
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

// SpeakText speaks a short Portuguese alert asynchronously using Windows TTS.
func SpeakText(text string) {
	clean := strings.ReplaceAll(text, "'", "")
	clean = strings.ReplaceAll(clean, "\"", "")
	if clean == "" {
		return
	}
	ps := `Add-Type -AssemblyName System.Speech; $s = New-Object System.Speech.Synthesis.SpeechSynthesizer; $v = $s.GetInstalledVoices() | Where-Object { $_.VoiceInfo.Culture.Name -like 'pt-*' } | Select-Object -First 1; if ($v) { $s.SelectVoice($v.VoiceInfo.Name) }; $s.Rate = 2; $s.Speak('` + clean + `')`
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Run()
}
