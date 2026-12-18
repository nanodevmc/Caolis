package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"testing"
)

type syntheticPCMStream struct {
	frame, limit int
}

func TestAdvanceStreamReadsOnlyRequestedPosition(t *testing.T) {
	p := syntheticPCM(3 * sampleRate)
	if err := p.advanceStream(context.Background(), 1.25); err != nil {
		t.Fatal(err)
	}
	position, _, _ := p.info()
	if math.Abs(position-1.25) > 1.0/sampleRate {
		t.Fatalf("position = %f", position)
	}
	buf := make([]byte, bytesPerFrame)
	if n, err := p.Read(buf); n != len(buf) || err != nil {
		t.Fatalf("resume read: n=%d err=%v", n, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := p.advanceStream(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled advance: %v", err)
	}
	for _, value := range []float64{-1, math.NaN(), math.Inf(1), 1e30} {
		if err := p.advanceStream(context.Background(), value); err == nil {
			t.Fatalf("accepted invalid position %v", value)
		}
	}
	if err := syntheticPCM(100).advanceStream(context.Background(), 1); !errors.Is(err, io.EOF) {
		t.Fatalf("advance past end: %v", err)
	}
}

func (s *syntheticPCMStream) Stream(dst [][2]float64) (int, bool) {
	n := len(dst)
	if s.limit > 0 {
		n = min(n, s.limit-s.frame)
	}
	for i := 0; i < n; i++ {
		v := math.Sin(float64(s.frame)*0.071) * 0.5
		dst[i] = [2]float64{v, -v}
		s.frame++
	}
	return n, s.limit == 0 || s.frame < s.limit
}

func (*syntheticPCMStream) Err() error { return nil }

func syntheticPCM(limit int) *pcmSource {
	p := &pcmSource{stream: &syntheticPCMStream{limit: limit}, length: int64(max(1, limit))}
	p.samplesTaken = true
	p.setVolume(1)
	return p
}

func TestPCMReadReusesBuffersAndPreservesPartialFrames(t *testing.T) {
	reference, err := io.ReadAll(syntheticPCM(100000))
	if err != nil {
		t.Fatal(err)
	}
	p := syntheticPCM(100000)
	first := make([]byte, 8192)
	if _, err := io.ReadFull(p, first); err != nil {
		t.Fatal(err)
	}
	scratch, pcm := &p.scratch[0], &p.pcmBuffer[0]
	var got bytes.Buffer
	got.Write(first)
	buf := make([]byte, 1237) // deliberately not a whole number of stereo frames
	for {
		n, err := p.Read(buf)
		got.Write(buf[:n])
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if scratch != &p.scratch[0] || pcm != &p.pcmBuffer[0] {
		t.Fatal("decoder buffers were reallocated")
	}
	if !bytes.Equal(got.Bytes(), reference) {
		t.Fatalf("partial reads changed PCM: got %d bytes, want %d", got.Len(), len(reference))
	}
}

func BenchmarkPCMRead(b *testing.B) {
	p := syntheticPCM(0)
	buf := make([]byte, 8192)
	_, _ = p.Read(buf)
	b.ReportAllocs()
	b.SetBytes(int64(len(buf)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = p.Read(buf)
	}
}
