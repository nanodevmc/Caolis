//go:build windows

package main

import (
	"testing"
	"time"
)

func TestAudioBufferRecoveryUnderLoad(t *testing.T) {
	p := &decodePipe{chunks: make(chan []byte, decodeQueueSize), done: make(chan struct{})}
	a := &audioOutput{pipe: p, playing: true, buffering: true}
	chunk := make([]byte, decodeChunkSize)
	for i := 0; i < prebufferChunks; i++ {
		p.chunks <- chunk
	}
	output := make([]byte, decodeChunkSize)
	for i := 0; i < prebufferChunks+1; i++ {
		a.fill(output)
	}
	if d := a.diagnostics(); d.Underruns != 1 || d.MaxCallback <= 0 {
		t.Fatalf("diagnostics: %+v", d)
	}
	pos := a.position
	for i := 0; i < 1000; i++ {
		a.fill(output)
	}
	if a.position != pos || a.diagnostics().Underruns != 1 {
		t.Fatal("buffering advanced playback or counted duplicate underruns")
	}
	for i := 0; i < prebufferChunks; i++ {
		p.chunks <- chunk
	}
	a.fill(output)
	if a.position != pos+decodeChunkSize {
		t.Fatal("playback did not recover")
	}
	recordMaximum(&p.maxReadNS, int64(5*time.Millisecond))
	recordMaximum(&p.maxReadNS, int64(time.Millisecond))
	if a.diagnostics().MaxRead != 5*time.Millisecond {
		t.Fatal("maximum read time lost")
	}
}
