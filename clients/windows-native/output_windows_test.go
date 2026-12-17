//go:build windows

package main

import (
	"bytes"
	"testing"
)

func TestOutputMeterFollowsSentSamples(t *testing.T) {
	var out audioOutput
	pcm := []byte{0x00, 0x40, 0x00, 0xc0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	out.measure(pcm)
	if out.levels[0] != 0.5 || out.levelFrames != 4 {
		t.Fatalf("level=%v frames=%d", out.levels[0], out.levelFrames)
	}
}

func TestOutputPauseUnderrunAndEnd(t *testing.T) {
	p := &decodePipe{chunks: make(chan []byte, 2)}
	p.chunks <- []byte{1, 2, 3, 4}
	p.chunks <- []byte{5, 6, 7, 8}
	close(p.chunks)
	a := &audioOutput{pipe: p}
	out := bytes.Repeat([]byte{9}, 4)
	a.fill(out)
	if !bytes.Equal(out, make([]byte, 4)) || a.position != 0 {
		t.Fatal("pause advanced playback")
	}
	a.playing = true
	a.fill(out)
	if !bytes.Equal(out, []byte{1, 2, 3, 4}) || a.position != 4 {
		t.Fatal("first buffer")
	}
	out = make([]byte, 8)
	a.fill(out)
	if !bytes.Equal(out, []byte{5, 6, 7, 8, 0, 0, 0, 0}) || a.position != 8 || !a.ended {
		t.Fatal("end of stream")
	}
	p = &decodePipe{chunks: make(chan []byte)}
	a.pipe, a.ended = p, false
	a.fill(out)
	if a.position != 8 || a.ended {
		t.Fatal("underrun advanced playback")
	}
}

func TestDecodePipeCanCancel(t *testing.T) {
	source, err := openPCM(testWav(t, sampleRate*4))
	if err != nil {
		t.Fatal(err)
	}
	defer source.decoder.Close()
	p := newDecodePipe(source)
	p.close()
	if _, ok := <-p.chunks; ok {
		for range p.chunks {
		}
	}
}
