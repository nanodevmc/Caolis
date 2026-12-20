package streamcache

import (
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
	stream, err := New(reader, cancel, dir, path)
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
	stream, err := New(reader, cancel, dir, path)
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
