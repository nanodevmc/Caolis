//go:build windows

package model

import testutil "github.com/nanodevmc/caolis/windows/internal/app/testutil"

import ()

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/gopxl/beep/v2"
)

func TestVolumeChangesAlreadyDecodedAudioImmediately(t *testing.T) {
	chunk := make([]byte, decodeChunkSize)
	for i := 0; i < len(chunk); i += 2 {
		binary.LittleEndian.PutUint16(chunk[i:], 12000)
	}
	p := &decodePipe{chunks: make(chan []byte, 2)}
	p.chunks <- chunk
	p.chunks <- chunk
	a := &AudioOutput{pipe: p, Playing: true}
	first := make([]byte, 512)
	a.setVolume(1)
	a.fill(first)
	if binary.LittleEndian.Uint16(first) != 12000 {
		t.Fatal("unity volume changed samples")
	}
	a.setVolume(0)
	second := make([]byte, 4096)
	a.fill(second)
	if binary.LittleEndian.Uint16(second) >= 12000 || !bytes.Equal(second[len(second)-4:], make([]byte, 4)) {
		t.Fatal("queued samples did not fade to silence in the next callback")
	}
	if binary.LittleEndian.Uint16(chunk) != 12000 {
		t.Fatal("volume modified the decode queue")
	}
}

func TestOutputMeterFollowsSentSamples(t *testing.T) {
	var out AudioOutput
	pcm := []byte{0x00, 0x40, 0x00, 0xc0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	out.Measure(pcm)
	if out.Levels[0] != 0.5 || out.levelFrames != 4 {
		t.Fatalf("level=%v frames=%d", out.Levels[0], out.levelFrames)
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
	source, err := OpenPCM(testutil.Wav(t, SampleRate*4, SampleRate))
	if err != nil {
		t.Fatal(err)
	}
	source.decoder = rejectingSeekDecoder{StreamSeekCloser: source.decoder, reject: SampleRate * 2}
	source.resetStream()
	a := &AudioOutput{}
	if err := a.start(source, 0, 1, true); err != nil {
		t.Fatal(err)
	}
	defer a.stop()
	a.fill(make([]byte, 4096))
	before := a.Position
	if err := a.seek(2); err == nil {
		t.Fatal("expected seek failure")
	}
	if a.pipe == nil || !a.Playing || a.Position != before {
		t.Fatalf("output was not restored: pipe=%v playing=%v position=%d want=%d", a.pipe != nil, a.Playing, a.Position, before)
	}
	// This exercises the callback buffer only. No audio device is opened.
}

func TestOutputPauseUnderrunAndEnd(t *testing.T) {
	p := &decodePipe{chunks: make(chan []byte, 2)}
	p.chunks <- []byte{1, 2, 3, 4}
	p.chunks <- []byte{5, 6, 7, 8}
	close(p.chunks)
	a := &AudioOutput{pipe: p}
	out := bytes.Repeat([]byte{9}, 4)
	a.fill(out)
	if !bytes.Equal(out, make([]byte, 4)) || a.Position != 0 {
		t.Fatal("pause advanced playback")
	}
	a.Playing = true
	a.fill(out)
	if !bytes.Equal(out, []byte{1, 2, 3, 4}) || a.Position != 4 {
		t.Fatal("first buffer")
	}
	out = make([]byte, 8)
	a.fill(out)
	if !bytes.Equal(out, []byte{5, 6, 7, 8, 0, 0, 0, 0}) || a.Position != 8 || !a.Ended {
		t.Fatal("end of stream")
	}
	p = &decodePipe{chunks: make(chan []byte)}
	a.pipe, a.Ended = p, false
	a.fill(out)
	if a.Position != 8 || a.Ended {
		t.Fatal("underrun advanced playback")
	}
}

func TestOutputWaitsForPrebufferAndDrainsAtEnd(t *testing.T) {
	p := &decodePipe{chunks: make(chan []byte, decodeQueueSize), done: make(chan struct{}), free: make(chan []byte, 2)}
	a := &AudioOutput{pipe: p, Playing: true, buffering: true}
	p.chunks <- []byte{1, 2, 3, 4}
	out := make([]byte, 4)
	a.fill(out)
	if a.Position != 0 || !bytes.Equal(out, make([]byte, 4)) {
		t.Fatal("played before prebuffer was ready")
	}
	for i := 1; i < prebufferChunks; i++ {
		p.chunks <- []byte{1, 2, 3, 4}
	}
	a.fill(out)
	if a.Position != 4 || !bytes.Equal(out, []byte{1, 2, 3, 4}) {
		t.Fatal("did not resume after prebuffer")
	}
	// A short final buffer must drain even when fewer chunks remain.
	close(p.chunks)
	close(p.done)
	a.buffering = true
	a.fill(make([]byte, 16))
	if a.Position != int64(prebufferChunks*4) || !a.Ended {
		t.Fatalf("final buffers not drained: position=%d ended=%v", a.Position, a.Ended)
	}
	buf := make([]byte, 7, decodeChunkSize)
	p.recycle(buf)
	if recycled := <-p.free; len(recycled) != decodeChunkSize {
		t.Fatal("buffer was not returned at full size")
	}
}

func TestOutputRecoversFromUnderrunWithLargerBuffer(t *testing.T) {
	p := &decodePipe{chunks: make(chan []byte, decodeQueueSize), done: make(chan struct{})}
	a := &AudioOutput{pipe: p, Playing: true}
	out := make([]byte, BytesPerFrame)
	a.fill(out)
	if !a.buffering || !a.rebuffering || a.underruns != 1 {
		t.Fatal("underrun did not enter recovery")
	}
	for i := 0; i < rebufferChunks-1; i++ {
		p.chunks <- []byte{1, 2, 3, 4}
	}
	a.fill(out)
	if a.Position != 0 || !bytes.Equal(out, make([]byte, BytesPerFrame)) {
		t.Fatal("recovery resumed too early")
	}
	p.chunks <- []byte{1, 2, 3, 4}
	a.fill(out)
	if a.buffering || a.rebuffering || a.Position != BytesPerFrame {
		t.Fatal("recovery did not resume after buffering")
	}
}

func TestDecodePipeCanCancel(t *testing.T) {
	source, err := OpenPCM(testutil.Wav(t, SampleRate*4, SampleRate))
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
	a := &AudioOutput{pipe: p, Playing: true}
	a.fill(make([]byte, 16))
	if got := a.takeFailure(); !errors.Is(got, want) {
		t.Fatalf("failure not propagated: %v", got)
	}
	if a.takeFailure() != nil {
		t.Fatal("failure was reported twice")
	}
}
