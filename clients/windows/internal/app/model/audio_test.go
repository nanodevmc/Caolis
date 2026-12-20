package model

import testutil "github.com/nanodevmc/caolis/windows/internal/app/testutil"

import (
	"io"
	"math"
	"testing"
)

func TestPCMSeekAndEnd(t *testing.T) {
	p, err := OpenPCM(testutil.Wav(t, SampleRate*4, SampleRate))
	if err != nil {
		t.Fatal(err)
	}
	defer p.decoder.Close()
	buf := make([]byte, 4096)
	if n, err := p.Read(buf); n == 0 || err != nil {
		t.Fatalf("read %d %v", n, err)
	}
	if _, err = p.Seek(SampleRate*BytesPerFrame, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	pos, dur, _ := p.info()
	if math.Abs(pos-1) > 0.001 || math.Abs(dur-4) > 0.001 {
		t.Fatalf("%f %f", pos, dur)
	}
	if _, err = io.Copy(io.Discard, p); err != nil {
		t.Fatal(err)
	}
	_, _, done := p.info()
	if !done {
		t.Fatal("expected end")
	}
	if _, err = p.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if n, err := p.Read(buf[:7]); n != 7 || err != nil {
		t.Fatalf("unaligned read %d %v", n, err)
	}
}
func TestFeatureSamplesAreBounded(t *testing.T) {
	p, err := OpenPCM(testutil.Wav(t, SampleRate*4, SampleRate))
	if err != nil {
		t.Fatal(err)
	}
	defer p.decoder.Close()
	if _, err = io.Copy(io.Discard, p); err != nil {
		t.Fatal(err)
	}
	s := p.takeSamples()
	if len(s) != SampleRate*3 {
		t.Fatalf("samples: %d", len(s))
	}
	if p.takeSamples() != nil {
		t.Fatal("samples returned twice")
	}
}
