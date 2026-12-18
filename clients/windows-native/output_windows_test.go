//go:build windows

package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/gopxl/beep/v2"
)

func TestOutputMeterFollowsSentSamples(t *testing.T) {
	var out audioOutput
	pcm := []byte{0x00, 0x40, 0x00, 0xc0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	out.measure(pcm)
	if out.levels[0] != 0.5 || out.levelFrames != 4 {
		t.Fatalf("level=%v frames=%d", out.levels[0], out.levelFrames)
	}
}

type rejectingSeekDecoder struct {
	beep.StreamSeekCloser
	reject int
}

func (d rejectingSeekDecoder) Seek(frame int) error {
	if frame == d.reject {
		return errors.New("seek rejected")
	}
	return d.StreamSeekCloser.Seek(frame)
}

func TestRejectedSeekRestoresOutputPipe(t *testing.T) {
	source, err := openPCM(testWav(t, sampleRate*4))
	if err != nil {
		t.Fatal(err)
	}
	source.decoder = rejectingSeekDecoder{StreamSeekCloser: source.decoder, reject: sampleRate * 2}
	source.resetStream()
	a := &audioOutput{}
	if err := a.start(source, 0, 1, true); err != nil {
		t.Fatal(err)
	}
	defer a.stop()
	a.fill(make([]byte, 4096))
	before := a.position
	if err := a.seek(2); err == nil {
		t.Fatal("expected seek failure")
	}
	if a.pipe == nil || !a.playing || a.position != before {
		t.Fatalf("output was not restored: pipe=%v playing=%v position=%d want=%d", a.pipe != nil, a.playing, a.position, before)
	}
	// This exercises the callback buffer only. No audio device is opened.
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

type failedTestStream struct{ err error }

func (s failedTestStream) Stream(_ [][2]float64) (int, bool) { return 0, false }
func (s failedTestStream) Err() error                        { return s.err }

func TestDecodeFailureReachesOutputWithoutAudioDevice(t *testing.T) {
	want := errors.New("decode failed")
	source := &pcmSource{stream: failedTestStream{err: want}}
	p := newDecodePipe(source)
	<-p.done
	defer p.close()
	a := &audioOutput{pipe: p, playing: true}
	a.fill(make([]byte, 16))
	if got := a.takeFailure(); !errors.Is(got, want) {
		t.Fatalf("failure not propagated: %v", got)
	}
	if a.takeFailure() != nil {
		t.Fatal("failure was reported twice")
	}
}
