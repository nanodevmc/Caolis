package audiostream

import (
	"errors"
	"io"
	"math"
	"testing"
)

type testFrameStream struct {
	frames [][2]float64
	last   bool
	stall  bool
	err    error
}

func (s *testFrameStream) Stream(dst [][2]float64) (int, bool) {
	if s.stall {
		return 0, true
	}
	n := copy(dst, s.frames)
	s.frames = s.frames[n:]
	return n, n > 0 && (len(s.frames) > 0 || !s.last)
}

func (s *testFrameStream) Err() error { return s.err }

func TestTailFaderUsesActualEndAcrossReadSizes(t *testing.T) {
	for _, last := range []bool{false, true} {
		for _, chunk := range []int{1, 2, 8, 2048} {
			for _, length := range []int{0, 1, 2, 3, 4, 7, 100} {
				frames := make([][2]float64, length)
				for i := range frames {
					frames[i] = [2]float64{float64(i + 1), -float64(i + 1)}
				}
				f := NewTailFader(&testFrameStream{frames: frames, last: last}, 3)
				buf := make([][2]float64, chunk)
				index := 0
				for {
					n, ok := f.Stream(buf)
					for _, frame := range buf[:n] {
						remaining := length - index
						gain := 1.0
						if remaining <= min(3, length) {
							gain = float64(remaining-1) / float64(max(1, min(3, length)-1))
						}
						want := float64(index+1) * gain
						if math.Abs(frame[0]-want) > 1e-9 || math.Abs(frame[1]+want) > 1e-9 {
							t.Fatalf("length=%d chunk=%d frame=%d: %v, want %v", length, chunk, index, frame, want)
						}
						index++
					}
					if !ok {
						break
					}
				}
				if index != length || f.Err() != nil {
					t.Fatalf("length=%d got=%d err=%v", length, index, f.Err())
				}
			}
		}
	}
}

func TestTailFaderReportsSourceErrorsAndStalls(t *testing.T) {
	want := errors.New("decoder failed")
	f := NewTailFader(&testFrameStream{frames: [][2]float64{{1, 1}}, last: true, err: want}, 3)
	buf := make([][2]float64, 4)
	f.Stream(buf)
	if !errors.Is(f.Err(), want) {
		t.Fatalf("source error: %v", f.Err())
	}
	f = NewTailFader(&testFrameStream{stall: true}, 3)
	if n, ok := f.Stream(buf); n != 0 || ok || !errors.Is(f.Err(), io.ErrNoProgress) {
		t.Fatalf("stalled source: n=%d ok=%v err=%v", n, ok, f.Err())
	}
}
