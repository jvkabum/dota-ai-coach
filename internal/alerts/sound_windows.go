//go:build windows

package alerts

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var audioMuted atomic.Bool

// ToggleMute toggles audio alerts on/off and plays muted/unmuted feedback.
func ToggleMute() bool {
	next := !audioMuted.Load()
	audioMuted.Store(next)
	if next {
		playRaw("assets/audio/muted.wav")
	} else {
		playRaw("assets/audio/unmuted.wav")
	}
	return next
}

var (
	winmm      = syscall.NewLazyDLL("winmm.dll")
	playSoundW = winmm.NewProc("PlaySoundW")
)

const (
	sndAsync    = 0x0001
	sndMemory   = 0x0004
	sndNoStop   = 0x0010
	sndFilename = 0x00020000
	sndSync     = 0x0000
)

var audioQueue = make(chan func(), 16)

func init() {
	go func() {
		for fn := range audioQueue {
			fn()
		}
	}()
}

func enqueueAudio(fn func()) {
	select {
	case audioQueue <- fn:
	default:
	}
}

// PlayPCM24k plays raw 16-bit 24kHz mono PCM audio from Gemini Live API.
func PlayPCM24k(pcm []byte) {
	if audioMuted.Load() || len(pcm) == 0 {
		return
	}
	wav := make([]byte, 44+len(pcm))
	copy(wav[0:4], "RIFF")
	putLE32(wav[4:8], uint32(36+len(pcm)))
	copy(wav[8:12], "WAVE")
	copy(wav[12:16], "fmt ")
	putLE32(wav[16:20], 16)
	putLE16(wav[20:22], 1)     // PCM
	putLE16(wav[22:24], 1)     // Mono
	putLE32(wav[24:28], 24000) // 24kHz
	putLE32(wav[28:32], 48000) // ByteRate
	putLE16(wav[32:34], 2)     // BlockAlign
	putLE16(wav[34:36], 16)    // BitsPerSample
	copy(wav[36:40], "data")
	putLE32(wav[40:44], uint32(len(pcm)))
	copy(wav[44:], pcm)
	enqueueAudio(func() {
		playSoundW.Call(uintptr(unsafe.Pointer(&wav[0])), 0, sndSync|sndMemory)
	})
}

func putLE16(b []byte, v uint16) { b[0] = byte(v); b[1] = byte(v >> 8) }
func putLE32(b []byte, v uint32) {
	b[0] = byte(v)
	b[1] = byte(v >> 8)
	b[2] = byte(v >> 16)
	b[3] = byte(v >> 24)
}

// PlaySound plays a WAV file asynchronously on Windows if it exists and audio is not muted.
func PlaySound(path string) {
	if audioMuted.Load() {
		return
	}
	playRaw(path)
}

func playRaw(path string) {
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
	enqueueAudio(func() {
		playSoundW.Call(uintptr(unsafe.Pointer(ptr)), 0, sndSync|sndFilename)
	})
}

// SpeakText speaks a short Portuguese alert asynchronously using Edge TTS neural voice (fallback to Windows SAPI).
func SpeakText(text string) {
	if audioMuted.Load() {
		return
	}
	clean := strings.ReplaceAll(text, "'", "")
	clean = strings.ReplaceAll(clean, "\"", "")
	if clean == "" {
		return
	}

	id := time.Now().UnixNano()
	tmpWav := fmt.Sprintf(`%s\dota_coach_tts_%d.wav`, os.TempDir(), id)
	tmpMp3 := fmt.Sprintf(`%s\dota_coach_tts_%d.mp3`, os.TempDir(), id)
	py := exec.Command("edge-tts", "--voice", "pt-BR-AntonioNeural", "--text", clean, "--write-media", tmpMp3)
	py.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := py.Run(); err == nil {
		ff := exec.Command("ffmpeg", "-y", "-i", tmpMp3, "-acodec", "pcm_s16le", "-ar", "22050", "-ac", "1", tmpWav)
		ff.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := ff.Run(); err == nil {
			playRaw(tmpWav)
		}
		_ = os.Remove(tmpMp3)
	}
}
