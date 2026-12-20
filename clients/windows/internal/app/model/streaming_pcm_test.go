package model

import (
	"bytes"
	"context"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/windows/internal/app/streamcache"
)

func TestStreamingMP3StartsBeforeEOF(t *testing.T) {
	// MPEG-1 Layer III, 128 kbit/s, 44.1 kHz, silent frames.
	frame := make([]byte, 417)
	copy(frame, []byte{0xff, 0xfb, 0x90, 0x00})
	// Provide more than the half-second fade tail, leaving the response open.
	frames := bytes.Repeat(frame, 64)
	reader, writer := io.Pipe()
	_, cancel := context.WithCancel(context.Background())
	stream, err := streamcache.New(reader, cancel, t.TempDir(), filepath.Join(t.TempDir(), "track.mp3"))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	go func() { _, _ = writer.Write(frames) }()
	defer writer.Close()
	type result struct {
		n        int
		duration float64
		err      error
	}
	done := make(chan result, 1)
	go func() {
		source, err := openStreamingPCM(stream, 60)
		if err != nil {
			done <- result{err: err}
			return
		}
		defer source.decoder.Close()
		n, err := source.Read(make([]byte, 4096))
		_, duration, _ := source.info()
		done <- result{n: n, duration: duration, err: err}
	}()
	select {
	case got := <-done:
		if got.n == 0 || got.err != nil || got.duration != 60 {
			t.Fatalf("streaming PCM: %+v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("streaming PCM did not start before EOF")
	}
}
