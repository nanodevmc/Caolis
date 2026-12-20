//go:build windows && cgo

package model

import testutil "github.com/nanodevmc/caolis/windows/internal/app/testutil"

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func testAIFF(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	write := func(v any) {
		if err := binary.Write(&b, binary.BigEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	const frames = 44100
	b.WriteString("FORM")
	write(uint32(4 + 8 + 18 + 8 + 8 + frames*4))
	b.WriteString("AIFFCOMM")
	write(uint32(18))
	write(uint16(2))
	write(uint32(frames))
	write(uint16(16))
	b.Write([]byte{0x40, 0x0e, 0xac, 0x44, 0, 0, 0, 0, 0, 0})
	b.WriteString("SSND")
	write(uint32(8 + frames*4))
	write(uint32(0))
	write(uint32(0))
	for i := 0; i < frames; i++ {
		write(int16(1000))
		write(int16(-1000))
	}
	path := filepath.Join(t.TempDir(), "synthetic.aiff")
	if err := os.WriteFile(path, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLocalAIFFDecodes(t *testing.T) {
	p, err := OpenPCM(testAIFF(t))
	if err != nil {
		t.Fatal(err)
	}
	defer p.decoder.Close()
	if n, err := io.ReadFull(p, make([]byte, 4096)); n != 4096 || err != nil {
		t.Fatalf("read AIFF: %d, %v", n, err)
	}
}

func TestMediaFoundationDecodesAndSeeksWithoutOutput(t *testing.T) {
	p, err := openMediaFoundationPCM(testutil.Wav(t, SampleRate*4, SampleRate))
	if err != nil {
		t.Fatal(err)
	}
	defer p.decoder.Close()
	_, duration, _ := p.info()
	if math.Abs(duration-4) > 0.02 {
		t.Fatalf("duration %f", duration)
	}
	buf := make([]byte, 4096)
	if n, err := p.Read(buf); n != len(buf) || err != nil {
		t.Fatalf("read %d, %v", n, err)
	}
	if _, err := p.Seek(2*SampleRate*BytesPerFrame, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	position, _, _ := p.info()
	if math.Abs(position-2) > 0.01 {
		t.Fatalf("seek position %f", position)
	}
	if _, err := io.Copy(io.Discard, p); err != nil {
		t.Fatal(err)
	}
	_, _, ended := p.info()
	if !ended {
		t.Fatal("expected end of decoded file")
	}
}

func TestMediaFoundationRejectsInvalidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.m4a")
	if err := os.WriteFile(path, []byte("not audio"), 0o600); err != nil {
		t.Fatal(err)
	}
	if p, err := openMediaFoundationPCM(path); err == nil {
		_ = p.decoder.Close()
		t.Fatal("invalid file accepted")
	}
}

func TestLocalAACFixtureUsesSystemDecoder(t *testing.T) {
	p, err := OpenPCM(filepath.Join("testdata", "synthetic.m4a"))
	if err != nil {
		t.Fatal(err)
	}
	defer p.decoder.Close()
	_, duration, _ := p.info()
	if duration < 0.9 || duration > 1.2 {
		t.Fatalf("unexpected AAC duration: %f", duration)
	}
	first, err := io.ReadAll(p)
	if err != nil || len(first) < SampleRate*BytesPerFrame/2 {
		t.Fatalf("decode: %d bytes, %v", len(first), err)
	}
	nonzero := false
	for _, b := range first {
		if b != 0 {
			nonzero = true
			break
		}
	}
	if !nonzero {
		t.Fatal("decoded AAC contains no signal")
	}
	if _, err := p.Seek(SampleRate*BytesPerFrame/2, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4096)
	if n, err := io.ReadFull(p, buf); n != len(buf) || err != nil {
		t.Fatalf("read after seek: %d, %v", n, err)
	}
	// The second half has a different frequency. Verify the decoder moved
	// to the requested region rather than restarting the file.
	crossings := func(data []byte) int {
		count, previous := 0, int16(0)
		for i := 0; i+3 < len(data); i += BytesPerFrame {
			value := int16(binary.LittleEndian.Uint16(data[i:]))
			if previous < 0 && value >= 0 {
				count++
			}
			previous = value
		}
		return count
	}
	if got := crossings(buf); got < 15 {
		t.Fatalf("seek returned the wrong region: %d positive crossings", got)
	}
}
