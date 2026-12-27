//go:build windows

package desktop

import (
	"bytes"
	"testing"
)

func TestSoundAssetsDecodeWithoutPlaying(t *testing.T) {
	s := newUISounds()
	defer s.pins.Unpin()
	for _, name := range []string{"welcome", "click", "open", "close", "confirm"} {
		b := s.clips[name]
		if len(b) < 44 || !bytes.Equal(b[:4], []byte("RIFF")) || !bytes.Equal(b[8:12], []byte("WAVE")) {
			t.Errorf("%s is not a PCM wave", name)
		}
	}
}
