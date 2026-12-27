//go:build windows

package desktop

import (
	"bytes"
	"embed"
	"encoding/binary"
	"io"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	mp3 "github.com/hajimehoshi/go-mp3"
)

//go:embed assets/*.wav assets/welcome.mp3
var soundAssets embed.FS

var playSound = syscall.NewLazyDLL("winmm.dll").NewProc("PlaySoundW")

// PlaySound retains the buffer after returning. Pin it until playback is
// stopped, and keep the backing array alive for the lifetime of the window.
type uiSounds struct {
	clips map[string][]byte
	pins  runtime.Pinner
	last  time.Time
}

func newUISounds() *uiSounds {
	s := &uiSounds{clips: make(map[string][]byte)}
	for _, name := range []string{"click", "open", "close", "confirm"} {
		if data, err := soundAssets.ReadFile("assets/" + name + ".wav"); err == nil && len(data) > 0 {
			s.clips[name] = data
		}
	}
	if data, err := soundAssets.ReadFile("assets/welcome.mp3"); err == nil {
		if decoder, err := mp3.NewDecoder(bytes.NewReader(data)); err == nil {
			if pcm, err := io.ReadAll(io.LimitReader(decoder, 2<<20)); err == nil && len(pcm) > 0 {
				// The greeting is deliberately quieter than program audio.
				for i := 0; i+1 < len(pcm); i += 2 {
					n := int16(binary.LittleEndian.Uint16(pcm[i:]))
					binary.LittleEndian.PutUint16(pcm[i:], uint16(int16(float64(n)*0.20)))
				}
				s.clips["welcome"] = pcmWave(pcm, decoder.SampleRate())
			}
		}
	}
	for _, data := range s.clips {
		s.pins.Pin(&data[0])
	}
	return s
}

func pcmWave(pcm []byte, rate int) []byte {
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+len(pcm)))
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, uint32(16))
	for _, n := range []any{uint16(1), uint16(2), uint32(rate), uint32(rate * 4), uint16(4), uint16(16)} {
		_ = binary.Write(&b, binary.LittleEndian, n)
	}
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(len(pcm)))
	b.Write(pcm)
	return b.Bytes()
}

// Called only on the UI thread. Rapid clicks and continuous controls are
// silent so that dragging and keyboard repeat cannot flood the audio device.
func (s *uiSounds) play(name string) {
	if s == nil || time.Since(s.last) < 120*time.Millisecond {
		return
	}
	data := s.clips[name]
	if len(data) == 0 {
		return
	}
	const flags = 0x0001 | 0x0002 | 0x0004 // ASYNC, NODEFAULT, MEMORY
	if ok, _, _ := playSound.Call(uintptr(unsafe.Pointer(&data[0])), 0, flags); ok != 0 {
		s.last = time.Now()
	}
}

func (s *uiSounds) action(action string) {
	switch {
	case action == "" || action == "seek" || action == "volume" || action == "toggle-ui-sounds":
		return
	case action == "back" || action == "close-mini":
		s.play("close")
	case action == "lyrics" || action == "toggle-lyrics" || action == "full" || action == "profile" ||
		action == "settings" || action == "queue" || strings.HasPrefix(action, "page:"):
		s.play("open")
	case strings.HasPrefix(action, "choice:") || strings.HasPrefix(action, "like:") ||
		strings.HasPrefix(action, "dislike:") || action == "like-current" || action == "dislike-current":
		s.play("confirm")
	case action == "focus-search":
		return
	default:
		s.play("click")
	}
}

func (s *uiSounds) close() {
	if s == nil {
		return
	}
	_, _, _ = playSound.Call(0, 0, 0)
	s.pins.Unpin()
}
