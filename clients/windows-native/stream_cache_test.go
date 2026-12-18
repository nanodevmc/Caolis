package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStreamReadsBeforeDownloadFinishes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "track.mp3")
	reader, writer := io.Pipe()
	_, cancel := context.WithCancel(context.Background())
	stream, err := newCachedStream(reader, cancel, dir, path)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	go func() { _, _ = writer.Write([]byte("first")) }()
	buf := make([]byte, 5)
	if _, err := io.ReadFull(stream, buf); err != nil || string(buf) != "first" {
		t.Fatalf("read %q: %v", buf, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("partial download was published")
	}
	go func() { _, _ = writer.Write([]byte("second")); _ = writer.Close() }()
	rest, err := io.ReadAll(stream)
	if err != nil || string(rest) != "second" {
		t.Fatalf("read remainder %q: %v", rest, err)
	}
	<-stream.done
	_ = stream.Close()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "firstsecond" {
		t.Fatalf("cache %q: %v", data, err)
	}
}

func TestStreamAbortUnblocksAndDiscardsPartial(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "track.mp3")
	reader, writer := io.Pipe()
	defer writer.Close()
	_, cancel := context.WithCancel(context.Background())
	stream, err := newCachedStream(reader, cancel, dir, path)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _, _ = stream.Read(make([]byte, 10)); close(done) }()
	_ = stream.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("reader blocked after cancellation")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("aborted download was published")
	}
}

func TestStreamingMP3StartsBeforeEOF(t *testing.T) {
	// MPEG-1 Layer III, 128 kbit/s, 44.1 kHz, silent frames.
	frame := make([]byte, 417)
	copy(frame, []byte{0xff, 0xfb, 0x90, 0x00})
	// Provide more than the half-second fade tail, leaving the response open.
	frames := bytes.Repeat(frame, 64)
	reader, writer := io.Pipe()
	_, cancel := context.WithCancel(context.Background())
	stream, err := newCachedStream(reader, cancel, t.TempDir(), filepath.Join(t.TempDir(), "track.mp3"))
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
