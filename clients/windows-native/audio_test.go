package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func testWav(t *testing.T, frames int) string {
	t.Helper()
	var b bytes.Buffer
	write := func(v any) {
		if err := binary.Write(&b, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	b.WriteString("RIFF")
	write(uint32(36 + frames*4))
	b.WriteString("WAVEfmt ")
	write(uint32(16))
	write(uint16(1))
	write(uint16(2))
	write(uint32(sampleRate))
	write(uint32(sampleRate * 4))
	write(uint16(4))
	write(uint16(16))
	b.WriteString("data")
	write(uint32(frames * 4))
	for i := 0; i < frames; i++ {
		v := int16(math.Sin(float64(i)*2*math.Pi*440/sampleRate) * 12000)
		write(v)
		write(v)
	}
	p := filepath.Join(t.TempDir(), "tone.wav")
	if err := os.WriteFile(p, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func TestPCMSeekAndEnd(t *testing.T) {
	p, err := openPCM(testWav(t, sampleRate*4))
	if err != nil {
		t.Fatal(err)
	}
	defer p.decoder.Close()
	buf := make([]byte, 4096)
	if n, err := p.Read(buf); n == 0 || err != nil {
		t.Fatalf("read %d %v", n, err)
	}
	if _, err = p.Seek(sampleRate*bytesPerFrame, io.SeekStart); err != nil {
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
	p, err := openPCM(testWav(t, sampleRate*4))
	if err != nil {
		t.Fatal(err)
	}
	defer p.decoder.Close()
	if _, err = io.Copy(io.Discard, p); err != nil {
		t.Fatal(err)
	}
	s := p.takeSamples()
	if len(s) != sampleRate*3 {
		t.Fatalf("samples: %d", len(s))
	}
	if p.takeSamples() != nil {
		t.Fatal("samples returned twice")
	}
}
